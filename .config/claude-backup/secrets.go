package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

var (
	identity         = filepath.Join(stateDir, "hw-identity.txt")
	secretsFile      = filepath.Join(home, ".config/claude-backup/secrets.age")
	plainSecretsFile = filepath.Join(home, ".config/claude-backup/secrets.env")
)

var errLocked = errors.New("the Mac is locked, unlock it and retry")

func loadSecrets(ctx context.Context) (string, []string, error) {
	out, err := readSecrets(ctx)
	if err != nil {
		return "", nil, err
	}
	secrets := parseKeyValues(string(out))
	for _, key := range []string{"RESTIC_PASSWORD", "AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "R2_ACCOUNT_ID"} {
		if secrets[key] == "" {
			return "", nil, fmt.Errorf("the secrets do not set %s", key)
		}
	}
	env := append(os.Environ(), "AWS_DEFAULT_REGION=auto")
	for key, value := range secrets {
		env = append(env, key+"="+value)
	}
	return "s3:https://" + secrets["R2_ACCOUNT_ID"] + ".r2.cloudflarestorage.com/claude-backups", env, nil
}

func readSecrets(ctx context.Context) ([]byte, error) {
	if _, err := os.Stat("/dev/tpmrm0"); err != nil && runtime.GOOS != "darwin" {
		return os.ReadFile(plainSecretsFile)
	}
	var stderr strings.Builder
	cmd := exec.CommandContext(ctx, "age", "-d", "-i", identity, secretsFile)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	// errSecInteractionNotAllowed: the Secure Enclave won't use the key until the Mac has been unlocked once since boot.
	if strings.Contains(stderr.String(), "OSStatus error -25308") {
		return nil, errLocked
	}
	io.WriteString(logOut, stderr.String())
	if err != nil {
		return nil, errors.New("could not decrypt the secrets, run yadm decrypt to bind them to this machine")
	}
	return out, nil
}

func parseKeyValues(text string) map[string]string {
	values := map[string]string{}
	for line := range strings.SplitSeq(text, "\n") {
		key, value, found := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "export "), "=")
		if found {
			values[key] = strings.Trim(value, `"'`)
		}
	}
	return values
}

func restic(ctx context.Context, env []string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "restic", args...)
	cmd.Env = env
	cmd.Stderr = logOut
	// SIGINT instead of SIGKILL so restic removes its lock from the repo.
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 30 * time.Second
	return cmd.Output()
}
