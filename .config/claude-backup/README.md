# claude-backup

Backs up Claude Code transcripts (`~/.claude/projects/` and `history.jsonl`) and pi sessions (`~/.pi/agent/sessions/`) with restic to the R2 bucket `claude-backups`, and also to a local repo at `~/.local/share/claude-backup` when one exists there. SessionStart and SessionEnd hooks run it when a repo's last success is over 12h old, and launchd (macOS) or a systemd user timer (Linux) runs it every 12h regardless. Snapshots are never pruned.

The restic password and R2 token live in `secrets.age` next to this file, encrypted to a key held by this machine's Secure Enclave or TPM (`~/.local/state/claude-backup/hw-identity.txt`). On macOS, `age-plugin-se keygen` only makes keys that work while the screen is unlocked, so `se-keygen.swift` makes a post-quantum one in the same format that works whenever the Mac has been unlocked once since boot. age-plugin-se still does the decrypting. On a host with neither chip, such as WSL, they stay in `secrets.env`, readable only by your user. Everywhere else that plaintext only exists inside the yadm archive, so the yadm passphrase is the root of everything. The archive itself is encrypted with age's passphrase mode through `~/.local/bin/yadm-age`, which refuses any yadm call it doesn't recognize. The log and the status file behind the statusline badge are in `~/.local/state/claude-backup/`. Run from a terminal, it also prints the log to stdout; under an agent (`AI_AGENT`, `CLAUDECODE=1`, `CODEX_THREAD_ID` or `OPENCODE=1` set) it only writes the file.

The source is the Go files next to this file. The bootstrap builds them into `~/.local/bin/claude-backup`; after pulling a change to it, rebuild with `go build -C ~/.config/claude-backup -o ~/.local/bin/claude-backup .`

## Load the secrets into a shell

    set -a
    eval "$(age -d -i ~/.local/state/claude-backup/hw-identity.txt ~/.config/claude-backup/secrets.age)"
    set +a
    export AWS_DEFAULT_REGION=auto
    r2="s3:https://$R2_ACCOUNT_ID.r2.cloudflarestorage.com/claude-backups"

## Restore on a new machine

1. `yadm clone`, run the bootstrap, then `yadm decrypt`. The post_decrypt hook binds the secrets to this machine's chip, if it has one.
2. Load the secrets, then `restic -r "$r2" snapshots --host <old-host>`.
3. `restic -r "$r2" restore latest --host <old-host> --target ~/claude-restore`. Snapshots keep absolute paths, so move `projects/` and `history.jsonl` from `~/claude-restore/<old home>/.claude/` into `~/.claude`, and `sessions/` from `~/claude-restore/<old home>/.pi/agent/` into `~/.pi/agent`.
4. If R2 is unreachable, run the same commands with `-r` pointing at a local repo or any copy of one.

## Search and restore a session

    claude-backup search [--within 7d] '<regexp>'
    claude-backup restore <session id> [dir]

`search` refreshes `~/.cache/claude-backup` from every host's latest snapshot, then matches the regexp, ignoring case, against the prompts and assistant replies in Claude Code and pi sessions. It prints one tab-separated line per session, newest first: last activity in local time, `claude` or `pi`, host, session id, project directory and the first match. `--within` takes `h`, `d` or `w` (`36h`, `7d`, `2w`) and skips sessions whose file wasn't written in that window. Run inside Claude Code, it leaves out the session it's running in (`CLAUDE_CODE_SESSION_ID`) and says so on a last line when that session matched. It needs the secrets, so it fails until the Mac has been unlocked once since boot. The next claude-backup run after the last search is an hour old deletes the cache.

`restore` only reads that cache, so it works while locked. A Claude Code session goes into `~/.claude/projects/` under its own project, with the other host's home swapped for this one's, or under `dir` when one is given. An existing copy there is left alone. It then prints the `claude --resume` command to run. For a pi session it prints a `pi --fork` command instead, which copies the session into the directory you run it from.

Sessions that only exist in older snapshots don't show up in `search`. Use the recipe below for those.

## Restore one session the cleanup deleted

    restic -r "$r2" find '<uuid>*'
    restic -r "$r2" restore <snapshot> --target ~/claude-restore --include '**/<uuid>.jsonl' --include '**/<uuid>/'

## Change a secret

    (umask 077 && age -d -i ~/.local/state/claude-backup/hw-identity.txt -o ~/.config/claude-backup/secrets.env ~/.config/claude-backup/secrets.age)
    $EDITOR ~/.config/claude-backup/secrets.env
    yadm encrypt

post_encrypt re-encrypts the edited file to the chip and deletes the plaintext. Commit the new archive. Without a chip, just edit `secrets.env` and run `yadm encrypt`.

## When the badge shows up

Yellow `bk <repo> 14h` means that repo's last success is over 13h old. Red `bk <repo> fail` means over 26h, or the last backup or check against it failed. The reason is in `~/.local/state/claude-backup/log`. If it says the secrets couldn't be decrypted (the plugin broke, or the chip changed), delete `hw-identity.txt` and run `yadm decrypt` to bind the secrets to a new key.

## First-time setup (once, ever)

1. Create the R2 bucket `claude-backups` and an API token scoped to Object Read & Write on that bucket only.
2. With `umask 077`, write `~/.config/claude-backup/secrets.env` as four `export` lines: `RESTIC_PASSWORD` (from `openssl rand -base64 32`), `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` and `R2_ACCOUNT_ID`.
3. `yadm encrypt` binds them to the chip; commit the archive. Load the secrets, then `restic init -r "$r2"`.
4. Optionally, add a local repo with `RESTIC_FROM_PASSWORD="$RESTIC_PASSWORD" restic init -r ~/.local/share/claude-backup --from-repo "$r2" --copy-chunker-params`, so it chunks identically to R2. claude-backup uses it from then on.
5. Other machines don't initialize anything. They back up to the same R2 repo under their own `--host`.
