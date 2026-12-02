<!-- AI agents: read AGENTS.md in this folder instead of this file. -->

# dotfiles

My macOS setup, managed with [yadm](https://yadm.io): zsh, the apps and command-line tools I install with [Homebrew](https://brew.sh), app settings, and the setup for my coding agents, Claude Code and pi.

On a new Mac, install Homebrew, then:

    brew install yadm
    yadm clone https://github.com/DeJayDev/dotfiles.git
    yadm bootstrap
    yadm decrypt

Some files, like my SSH and AWS config, are encrypted with [age](https://github.com/FiloSottile/age). yadm does not have native support for age, so it is called through [`yadm-age`](../.local/bin/yadm-age).

Additionally, I run [`claude-backup`](../.config/claude-backup) to back up my Claude Code and pi sessions to Cloudflare R2 with restic.

For an always-on Mac I only reach over SSH, run `yadm config local.class headless` before `yadm bootstrap`.
