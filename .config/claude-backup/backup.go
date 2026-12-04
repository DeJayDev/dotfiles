package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var (
	localRepo  = filepath.Join(cmp.Or(os.Getenv("XDG_DATA_HOME"), filepath.Join(home, ".local/share")), "claude-backup")
	statusFile = filepath.Join(stateDir, "status")
	lockDir    = filepath.Join(stateDir, "lock")

	statusDefaults = map[string]string{"success_": "0", "result_": "none", "check_": "0", "check_result_": "none"}
)

type repo struct {
	name       string
	url        string
	checkEvery time.Duration
	checkArgs  []string
}

func run() int {
	minAge := time.Duration(0)
	switch strings.Join(os.Args[1:], " ") {
	case "":
	case "--if-older 12h":
		minAge = 12 * time.Hour
	default:
		fmt.Fprintln(os.Stderr, "usage: claude-backup [--if-older 12h]")
		return 2
	}

	must(os.MkdirAll(stateDir, 0o700))
	var err error
	logFile, err = os.OpenFile(filepath.Join(stateDir, "log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	must(err)
	logOut = logFile
	if !agentContext() {
		logOut = io.MultiWriter(logFile, os.Stdout)
	}
	logger = log.New(logOut, "", log.LUTC|log.Ldate|log.Ltime)

	if info, err := os.Stat(lockDir); err == nil && time.Since(info.ModTime()) > 2*time.Hour {
		logger.Print("removing stale lock older than 2h")
		must(os.Remove(lockDir))
	}
	err = os.Mkdir(lockDir, 0o700)
	if errors.Is(err, os.ErrExist) {
		return 0
	}
	must(err)

	r2 := &repo{name: "r2", checkEvery: 30 * 24 * time.Hour, checkArgs: []string{"--read-data-subset=5%"}}
	repos := []*repo{r2}
	if _, err := os.Stat(filepath.Join(localRepo, "config")); err == nil {
		repos = []*repo{{name: "local", url: localRepo, checkEvery: 7 * 24 * time.Hour}, r2}
	}

	status := readStatus(repos)
	defer func() {
		writeStatus(status)
		os.Remove(lockDir)
	}()

	stale := slices.ContainsFunc(repos, func(repo *repo) bool { return since(status, "success_"+repo.name) >= minAge })
	if !stale {
		return 0
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	secrets, err := loadSecrets(ctx)
	if errors.Is(err, errLocked) {
		logger.Print("skipped: the Mac is locked, so the Secure Enclave can't decrypt the secrets")
		return 0
	}
	if err != nil {
		logger.Printf("secrets: %v", err)
		for _, repo := range repos {
			status["result_"+repo.name] = "fail"
		}
		return 1
	}
	r2.url = "s3:https://" + secrets["R2_ACCOUNT_ID"] + ".r2.cloudflarestorage.com/claude-backups"
	env := append(os.Environ(), "AWS_DEFAULT_REGION=auto")
	for key, value := range secrets {
		env = append(env, key+"="+value)
	}

	hostname, err := os.Hostname()
	must(err)
	host, _, _ := strings.Cut(strings.ToLower(hostname), ".")
	now := strconv.FormatInt(time.Now().Unix(), 10)

	failed := false
	for _, repo := range repos {
		err := restic(ctx, env, "-r", repo.url, "backup", "--quiet", "--host", host, "--tag", "claude",
			filepath.Join(claudeDir, "projects"), filepath.Join(claudeDir, "history.jsonl"), filepath.Join(piDir, "sessions"))
		if ctx.Err() != nil {
			logger.Print("interrupted, leaving status as it was")
			return 1
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 3 {
			logger.Printf("backup %s warning: some files could not be read, snapshot saved without them", repo.name)
			err = nil
		}
		if err != nil {
			status["result_"+repo.name] = "fail"
			failed = true
			logger.Printf("backup %s failed", repo.name)
			continue
		}
		status["success_"+repo.name] = now
		status["result_"+repo.name] = "ok"
		logger.Printf("backup %s ok", repo.name)

		if since(status, "check_"+repo.name) < repo.checkEvery {
			continue
		}
		err = restic(ctx, env, append([]string{"-r", repo.url, "check", "--quiet"}, repo.checkArgs...)...)
		if ctx.Err() != nil {
			logger.Print("interrupted, leaving status as it was")
			return 1
		}
		status["check_"+repo.name] = now
		if err != nil {
			status["check_result_"+repo.name] = "fail"
			failed = true
			logger.Printf("check %s failed", repo.name)
			continue
		}
		status["check_result_"+repo.name] = "ok"
		logger.Printf("check %s ok", repo.name)
	}

	if failed {
		return 1
	}
	return 0
}

func readStatus(repos []*repo) map[string]string {
	saved := map[string]string{}
	data, err := os.ReadFile(statusFile)
	if !errors.Is(err, os.ErrNotExist) {
		must(err)
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			if key, value, found := strings.Cut(line, "="); found {
				saved[key] = value
			}
		}
	}

	status := map[string]string{}
	for _, repo := range repos {
		for prefix, fallback := range statusDefaults {
			status[prefix+repo.name] = cmp.Or(saved[prefix+repo.name], fallback)
		}
	}
	return status
}

func writeStatus(status map[string]string) {
	var lines []string
	for key, value := range status {
		lines = append(lines, key+"="+value)
	}
	slices.Sort(lines)
	must(os.WriteFile(statusFile+".tmp", []byte(strings.Join(lines, "\n")+"\n"), 0o600))
	must(os.Rename(statusFile+".tmp", statusFile))
}

func since(status map[string]string, key string) time.Duration {
	seconds, _ := strconv.ParseInt(status[key], 10, 64)
	return time.Since(time.Unix(seconds, 0))
}

func agentContext() bool {
	return os.Getenv("AI_AGENT") != "" ||
		os.Getenv("CLAUDECODE") == "1" ||
		os.Getenv("CODEX_THREAD_ID") != "" ||
		os.Getenv("OPENCODE") == "1"
}
