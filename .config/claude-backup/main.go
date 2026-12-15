package main

import (
	"cmp"
	"io"
	"os"
	"path/filepath"
	"time"
)

var (
	home, _   = os.UserHomeDir()
	claudeDir = cmp.Or(os.Getenv("CLAUDE_CONFIG_DIR"), filepath.Join(home, ".claude"))
	piDir     = cmp.Or(os.Getenv("PI_CODING_AGENT_DIR"), filepath.Join(home, ".pi/agent"))
	stateDir  = filepath.Join(cmp.Or(os.Getenv("XDG_STATE_HOME"), filepath.Join(home, ".local/state")), "claude-backup")

	logOut io.Writer
)

func main() {
	// search touches cacheDir, so any run deletes it once the last search is an hour old.
	if info, err := os.Stat(cacheDir); err == nil && time.Since(info.ModTime()) > time.Hour {
		must(os.RemoveAll(cacheDir))
	}
	args := os.Args[1:]
	switch {
	case len(args) == 2 && args[0] == "search":
		os.Exit(search(args[1], ""))
	case len(args) == 4 && args[0] == "search" && args[1] == "--within":
		os.Exit(search(args[3], args[2]))
	case len(args) == 2 && args[0] == "restore":
		os.Exit(restore(args[1], ""))
	case len(args) == 3 && args[0] == "restore":
		os.Exit(restore(args[1], args[2]))
	}
	os.Exit(run())
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
