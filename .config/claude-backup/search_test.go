package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestReadSession(t *testing.T) {
	longGroup := "é€é"
	tests := []struct {
		name       string
		lines      string
		cwd        string
		lastActive string
		snippet    string
	}{
		{
			name: "claude",
			lines: `{"type":"user","isMeta":true,"cwd":"/Users/me/repo","timestamp":"2026-12-01T10:00:00Z","message":{"role":"user","content":"needle in meta"}}
{"type":"user","timestamp":"2026-12-01T10:01:00Z","message":{"role":"user","content":[{"type":"tool_result","content":"needle in tool result"}]}}
{"type":"assistant","isSidechain":true,"message":{"role":"assistant","content":[{"type":"text","text":"needle in subagent"}]}}
{"type":"api-request-blob","message":{"role":"user","content":"needle in request"}}
{"type":"assistant","timestamp":"2026-12-01T10:02:00.5Z","message":{"role":"assistant","content":[{"type":"thinking","thinking":"needle in thinking"},{"type":"text","text":"found the\n\tNeedle here"}]}}
{"type":"user","timestamp":"2026-12-01T10:03:00Z","message":{"role":"user","content":"needle again"}}
{"type":"user","timestamp":"2026-12-01T10:09:00Z","message":{"role":"user","content":"half-wri`,
			cwd:        "/Users/me/repo",
			lastActive: "2026-12-01T10:03:00Z",
			snippet:    "found the Needle here",
		},
		{
			name: "pi",
			lines: `{"type":"session","version":3,"id":"abc","timestamp":"2026-12-02T09:00:00Z","cwd":"/home/me/repo"}
{"type":"message","timestamp":"2026-12-02T09:00:01Z","message":{"role":"system","content":"needle in system prompt"}}
{"type":"message","timestamp":"2026-12-02T09:00:02Z","message":{"role":"toolResult","content":[{"type":"text","text":"needle in tool output"}]}}
{"type":"message","timestamp":"2026-12-02T09:00:03Z","message":{"role":"user","content":"where is the needle?","timestamp":1733234401000}}
`,
			cwd:        "/home/me/repo",
			lastActive: "2026-12-02T09:00:03Z",
			snippet:    "where is the needle?",
		},
		{
			name:       "long reply",
			lines:      `{"type":"assistant","cwd":"/x","timestamp":"2026-12-03T00:00:00Z","message":{"role":"assistant","content":[{"type":"text","text":"` + strings.Repeat(longGroup, 20) + "needle" + strings.Repeat(longGroup, 20) + `"}]}}`,
			cwd:        "/x",
			lastActive: "2026-12-03T00:00:00Z",
			snippet:    "€é" + strings.Repeat(longGroup, 8) + "needle" + strings.Repeat(longGroup, 8) + "é€",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "session.jsonl")
			if err := os.WriteFile(path, []byte(test.lines), 0o600); err != nil {
				t.Fatal(err)
			}
			got := readSession(session{path: path}, regexp.MustCompile("(?i)needle"))
			lastActive, _ := time.Parse(time.RFC3339, test.lastActive)
			if !got.matched || got.snippet != test.snippet || got.cwd != test.cwd || !got.lastActive.Equal(lastActive) {
				t.Fatalf("got matched=%v snippet=%q cwd=%q lastActive=%v", got.matched, got.snippet, got.cwd, got.lastActive)
			}
		})
	}
}

func TestRestore(t *testing.T) {
	cacheDir, claudeDir, home = t.TempDir(), t.TempDir(), "/Users/me"
	write := func(path, content string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) string {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	session := `{"type":"user","cwd":"/home/me/repo","message":{"role":"user","content":"hi"}}` + "\n"
	cached := filepath.Join(cacheDir, "linux-box/home/me/.claude/projects/-home-me-repo")
	write(filepath.Join(cached, "abc.jsonl"), session)
	write(filepath.Join(cached, "abc/subagents/agent-1.jsonl"), "{}\n")
	write(filepath.Join(cacheDir, "mac/Users/me/.claude/projects/-Users-me-repo/abc.jsonl"), "{}\n")

	if code := restore("abc", ""); code != 0 {
		t.Fatalf("restore exited %d", code)
	}
	restored := filepath.Join(claudeDir, "projects/-Users-me-repo")
	if got := read(filepath.Join(restored, "abc.jsonl")); got != session {
		t.Fatalf("restored %q, want %q", got, session)
	}
	read(filepath.Join(restored, "abc/subagents/agent-1.jsonl"))

	write(filepath.Join(restored, "abc.jsonl"), "local")
	if code := restore("abc", ""); code != 0 {
		t.Fatalf("second restore exited %d", code)
	}
	if got := read(filepath.Join(restored, "abc.jsonl")); got != "local" {
		t.Fatalf("overwrote the local copy with %q", got)
	}

	if code := restore("abc", "/work/my.repo_x"); code != 0 {
		t.Fatalf("restore into a dir exited %d", code)
	}
	read(filepath.Join(claudeDir, "projects/-work-my-repo-x/abc.jsonl"))

	write(filepath.Join(cacheDir, "linux-box/home/me/.claude/projects/-home-meow-x/def.jsonl"), `{"type":"user","cwd":"/home/meow/x"}`+"\n")
	if code := restore("def", ""); code != 0 {
		t.Fatalf("restore outside the host's home exited %d", code)
	}
	read(filepath.Join(claudeDir, "projects/-home-meow-x/def.jsonl"))

	if code := restore("missing", ""); code != 1 {
		t.Fatalf("restore of a missing session exited %d", code)
	}
}

func TestParseAge(t *testing.T) {
	valid := map[string]time.Duration{"36h": 36 * time.Hour, "7d": 7 * 24 * time.Hour, "2w": 14 * 24 * time.Hour, "90m": 90 * time.Minute}
	for text, want := range valid {
		if got, err := parseAge(text); err != nil || got != want {
			t.Fatalf("parseAge(%q) = %v, %v, want %v", text, got, err, want)
		}
	}
	for _, text := range []string{"d", "7", "x7d", "-2w", "-3h", "week"} {
		if _, err := parseAge(text); err == nil {
			t.Fatalf("parseAge(%q) accepted invalid input", text)
		}
	}
}
