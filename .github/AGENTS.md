# Notes for agents

This is my public dotfiles repo, managed with [yadm](https://yadm.io), and its work tree is `$HOME`. Use `yadm` in place of `git`, and read the [yadm docs](https://yadm.io/docs) for alternates, encryption and bootstrap. The rest of this file is what those docs and the files here won't tell you.

- `.gitignore` ignores every dot-folder except `.config/`, `.agent/`, `.github/` and `.claude/skills/`, so a new file anywhere else, such as `.local/bin/`, needs `yadm add -f`. `yadm status` hides untracked files, so a new file never shows up there.
- `.gitconfig` and `.wakatime.cfg` are marked assume-unchanged. `yadm status` and `yadm diff` hide local edits to them, and a pull that changes either one fails until the flag is cleared.
- The files listed in `.config/yadm/encrypt` are in the repo only inside `.local/share/yadm/archive`. An edit to one reaches the repo only when I run `yadm encrypt`, which asks me for a passphrase through [`yadm-age`](../.local/bin/yadm-age). Ask me to run it, and never add those files themselves. `.config/claude-backup/secrets.age` also stays untracked: the `post_decrypt` hook encrypts it to each machine's own Secure Enclave or TPM key, so it differs on every machine.
- `.config/iterm2/DynamicProfiles/dotfiles.json` must not set `"Rewritable"`. With it set, iTerm rewrote the file and dropped most of the default profile. iTerm reads the file through a symlink in `~/Library/Application Support/iTerm2/DynamicProfiles/` and only reloads it when that symlink is touched.

Commit messages are a conventional-commit subject line with no body. Strangers on GitHub read them, along with every comment and doc here, so write for someone who has never seen my machines: no "your laptop" or "the server".
