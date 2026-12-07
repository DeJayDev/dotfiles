---
name: search-sessions
description: "Find a past Claude Code or pi session from any of my machines by what was asked or answered in it, and restore it so it can be resumed here. Use when the user asks to find, look up or resume an earlier session or conversation, or asks what was said or decided in one."
argument-hint: "[what the session was about]"
---

# Search sessions

`claude-backup search '<regexp>'` refreshes a local copy of every host's latest backup snapshot from R2, then matches the regexp, ignoring case, against the user's prompts and the assistant's replies. Tool calls and their output are not searched.

Each result is one tab-separated line, newest first:

    <last activity, local time>	<claude or pi>	<host>	<session id>	<project dir>	<first match>

No output and exit 1 means nothing matched. After 20 lines it prints how many more sessions matched.

1. Turn what the user remembers into a regexp of distinctive words, like `restic.*r2|r2.*restic`. Start specific. Broaden it when nothing matches, and narrow it when it reports more matches.
2. Show the user the likely sessions: date, host, project and the matching text.
3. To resume one, run `claude-backup restore <session id>`. Add a directory after the id to file it under a different project. It prints a `cd ... && claude --resume ...` or `pi --fork` command. Give that command to the user rather than running it, since it starts an interactive session.

If search prints `the Mac is locked, unlock it and retry`, tell the user to unlock the Mac and stop. `restore` reads only the local copy, so it works while the Mac is locked.
