package main

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"
)

var (
	cacheDir = filepath.Join(cmp.Or(os.Getenv("XDG_CACHE_HOME"), filepath.Join(home, ".cache")), "claude-backup")

	toolBySessionsDir = map[string]string{"projects": "claude", "sessions": "pi"}
	sessionsUnderHome = map[string]string{"claude": "/.claude/projects/", "pi": "/.pi/agent/sessions/"}
	// Claude Code names a project's session dir after its path with every non-alphanumeric character as "-".
	// shortcut: ignores how Claude Code shortens very long paths, handle it if a deep path fails to resume.
	notAlphanumeric = regexp.MustCompile(`[^A-Za-z0-9]`)
)

type session struct {
	tool       string
	host       string
	id         string
	path       string
	size       int64
	modified   time.Time
	cwd        string
	lastActive time.Time
	matched    bool
	snippet    string
}

type entry struct {
	Type        string `json:"type"`
	Timestamp   string `json:"timestamp"`
	Cwd         string `json:"cwd"`
	IsMeta      bool   `json:"isMeta"`
	IsSidechain bool   `json:"isSidechain"`
	Message     struct {
		Role    string         `json:"role"`
		Content jsontext.Value `json:"content"`
	} `json:"message"`
}

func search(query, within string) int {
	pattern, err := regexp.Compile("(?i)" + query)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	var cutoff time.Time
	if within != "" {
		age, err := parseAge(within)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		cutoff = time.Now().Add(-age)
	}

	logOut = os.Stderr
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	url, env, err := loadSecrets(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	out, err := restic(ctx, env, "-r", url, "--no-lock", "snapshots", "--json")
	if err != nil {
		fmt.Fprintln(os.Stderr, "listing snapshots in r2 failed")
		return 1
	}
	type snapshot struct {
		ID       string    `json:"id"`
		Hostname string    `json:"hostname"`
		Time     time.Time `json:"time"`
	}
	var snapshots []snapshot
	must(json.Unmarshal(out, &snapshots))
	// Binaries from before backup.go lowercased hostnames back up as "Djs-Mac-Mini", and macOS folder names ignore case.
	latest := map[string]snapshot{}
	for _, found := range snapshots {
		host := strings.ToLower(found.Hostname)
		if found.Time.After(latest[host].Time) {
			latest[host] = found
		}
	}
	must(os.MkdirAll(cacheDir, 0o700))
	must(os.Chtimes(cacheDir, time.Now(), time.Now()))
	// shortcut: no lock on the cache, so two searches at once can interleave writes; add one if that ever happens.
	var failed atomic.Bool
	var running sync.WaitGroup
	for host, newest := range latest {
		running.Add(1)
		go func() {
			defer running.Done()
			_, err := restic(ctx, env, "-r", url, "--no-lock", "restore", newest.ID, "--target", filepath.Join(cacheDir, host),
				"--overwrite", "if-changed", "--delete", "--quiet")
			if err != nil {
				fmt.Fprintf(os.Stderr, "refreshing %s from r2 failed\n", host)
				failed.Store(true)
			}
		}()
	}
	running.Wait()
	if failed.Load() {
		return 1
	}

	matches := matchingSessions(pattern, cutoff)
	found := len(matches)
	currentSession := os.Getenv("CLAUDE_CODE_SESSION_ID")
	matches = slices.DeleteFunc(matches, func(match session) bool { return match.id == currentSession })
	slices.SortFunc(matches, func(a, b session) int { return b.lastActive.Compare(a.lastActive) })
	for _, match := range matches[:min(20, len(matches))] {
		fmt.Printf("%s\t%s\t%s\t%s\t%s\t%s\n", match.lastActive.Local().Format("2006-01-02 15:04"), match.tool, match.host, match.id, match.cwd, match.snippet)
	}
	if len(matches) > 20 {
		fmt.Printf("%d more sessions match, narrow the query\n", len(matches)-20)
	}
	if len(matches) < found {
		fmt.Println("The session running this search also matches, so it was left out.")
	}
	if len(matches) == 0 {
		return 1
	}
	return 0
}

func restore(id, dir string) int {
	must(os.MkdirAll(cacheDir, 0o700))
	cached, found := cachedSessions()[id]
	if !found {
		fmt.Fprintf(os.Stderr, "%s is not in the cache, run claude-backup search first\n", id)
		return 1
	}
	read := readSession(cached, nil)

	target := read.cwd
	// The cache keeps absolute paths, so the session sits at <cache>/<host>/<that host's home>/.claude/projects/...
	hostHome, _, _ := strings.Cut(strings.TrimPrefix(read.path, filepath.Join(cacheDir, read.host)), sessionsUnderHome[read.tool])
	if read.cwd == hostHome || strings.HasPrefix(read.cwd, hostHome+"/") {
		target = home + strings.TrimPrefix(read.cwd, hostHome)
	}
	if dir != "" {
		var err error
		target, err = filepath.Abs(dir)
		must(err)
	}
	if _, err := os.Stat(target); err != nil {
		fmt.Fprintf(os.Stderr, "%s doesn't exist on this machine, pass a directory to restore into another one\n", target)
	}

	if read.tool == "pi" {
		fmt.Printf("cd %s && pi --fork %s\n", shellQuote(target), shellQuote(read.path))
		return 0
	}

	projectDir := filepath.Join(claudeDir, "projects", notAlphanumeric.ReplaceAllLiteralString(target, "-"))
	destination := filepath.Join(projectDir, id+".jsonl")
	if _, err := os.Stat(destination); err == nil {
		fmt.Fprintf(os.Stderr, "kept the existing %s\n", destination)
	} else {
		copySession(read.path, projectDir)
	}
	fmt.Printf("cd %s && claude --resume %s\n", shellQuote(target), id)
	return 0
}

func cachedSessions() map[string]session {
	sessions := map[string]session{}
	must(filepath.WalkDir(cacheDir, func(path string, dirEntry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		tool := toolBySessionsDir[filepath.Base(filepath.Dir(filepath.Dir(path)))]
		if dirEntry.IsDir() || tool == "" || filepath.Ext(path) != ".jsonl" {
			return nil
		}
		info, err := dirEntry.Info()
		if err != nil {
			return err
		}
		host, _, _ := strings.Cut(strings.TrimPrefix(path, cacheDir+"/"), "/")
		id := strings.TrimSuffix(dirEntry.Name(), ".jsonl")
		if tool == "pi" {
			_, id, _ = strings.Cut(id, "_")
		}
		// A session restored on another host gets backed up under that host too; the larger file is the newer one.
		if info.Size() > sessions[id].size {
			sessions[id] = session{tool: tool, host: host, id: id, path: path, size: info.Size(), modified: info.ModTime()}
		}
		return nil
	}))
	return sessions
}

func matchingSessions(pattern *regexp.Regexp, cutoff time.Time) []session {
	var matches []session
	var lock sync.Mutex
	var running sync.WaitGroup
	slots := make(chan struct{}, runtime.NumCPU())
	for _, cached := range cachedSessions() {
		if cached.modified.Before(cutoff) {
			continue
		}
		running.Add(1)
		slots <- struct{}{}
		go func() {
			defer running.Done()
			if read := readSession(cached, pattern); read.matched {
				lock.Lock()
				matches = append(matches, read)
				lock.Unlock()
			}
			<-slots
		}()
	}
	running.Wait()
	return matches
}

func readSession(cached session, pattern *regexp.Regexp) session {
	file, err := os.Open(cached.path)
	must(err)
	defer file.Close()

	read := cached
	scanner := bufio.NewScanner(file)
	// api-request lines outgrow Scanner's default 64 KB limit.
	scanner.Buffer(nil, 1<<30)
	for scanner.Scan() {
		var line entry
		// The last line may be half-written.
		if json.Unmarshal(scanner.Bytes(), &line) != nil {
			continue
		}
		read.cwd = cmp.Or(read.cwd, line.Cwd)
		if timestamp, err := time.Parse(time.RFC3339, line.Timestamp); err == nil && timestamp.After(read.lastActive) {
			read.lastActive = timestamp
		}
		if pattern == nil || read.matched {
			continue
		}
		for _, text := range conversationText(line) {
			if location := pattern.FindStringIndex(text); location != nil {
				read.matched, read.snippet = true, snippet(text, location)
				break
			}
		}
	}
	must(scanner.Err())
	return read
}

func parseAge(text string) (time.Duration, error) {
	invalid := fmt.Errorf("invalid --within %q, use something like 36h, 7d or 2w", text)
	daysPerUnit := map[string]int{"d": 1, "w": 7}
	if days, found := daysPerUnit[text[len(text)-1:]]; found {
		count, err := strconv.Atoi(text[:len(text)-1])
		if err != nil || count < 0 {
			return 0, invalid
		}
		return time.Duration(count*days) * 24 * time.Hour, nil
	}
	age, err := time.ParseDuration(text)
	if err != nil || age < 0 {
		return 0, invalid
	}
	return age, nil
}

func conversationText(line entry) []string {
	if !slices.Contains([]string{"user", "assistant", "message"}, line.Type) || line.IsMeta || line.IsSidechain {
		return nil
	}
	if !slices.Contains([]string{"user", "assistant"}, line.Message.Role) {
		return nil
	}
	var text string
	if line.Message.Content.Kind() == '"' && json.Unmarshal(line.Message.Content, &text) == nil {
		return []string{text}
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	json.Unmarshal(line.Message.Content, &blocks)
	var texts []string
	for _, block := range blocks {
		if block.Type == "text" {
			texts = append(texts, block.Text)
		}
	}
	return texts
}

func snippet(text string, location []int) string {
	start, end := max(0, location[0]-60), min(len(text), location[1]+60)
	for start > 0 && !utf8.RuneStart(text[start]) {
		start--
	}
	for end < len(text) && !utf8.RuneStart(text[end]) {
		end++
	}
	return strings.Join(strings.Fields(text[start:end]), " ")
}

func copySession(path, projectDir string) {
	must(os.MkdirAll(projectDir, 0o700))
	data, err := os.ReadFile(path)
	must(err)
	must(os.WriteFile(filepath.Join(projectDir, filepath.Base(path)), data, 0o600))

	sessionDir := strings.TrimSuffix(path, ".jsonl")
	if _, err := os.Stat(sessionDir); err == nil {
		must(os.CopyFS(filepath.Join(projectDir, filepath.Base(sessionDir)), os.DirFS(sessionDir)))
	}
}

func shellQuote(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}
