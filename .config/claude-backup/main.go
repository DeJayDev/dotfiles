package main

import (
	"cmp"
	"io"
	"log"
	"os"
	"path/filepath"
)

var (
	home, _   = os.UserHomeDir()
	claudeDir = cmp.Or(os.Getenv("CLAUDE_CONFIG_DIR"), filepath.Join(home, ".claude"))
	piDir     = cmp.Or(os.Getenv("PI_CODING_AGENT_DIR"), filepath.Join(home, ".pi/agent"))
	stateDir  = filepath.Join(cmp.Or(os.Getenv("XDG_STATE_HOME"), filepath.Join(home, ".local/state")), "claude-backup")

	logFile *os.File
	logOut  io.Writer
	logger  *log.Logger
)

func main() {
	os.Exit(run())
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
