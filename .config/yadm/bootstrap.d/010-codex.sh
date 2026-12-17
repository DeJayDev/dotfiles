#!/bin/sh
echo "[.files] - Installing Codex..."

# The installer appends ~/.local/bin to .zprofile unless it's already on PATH, which .zshrc does after the first login.
export PATH="$HOME/.local/bin:$PATH"
curl -fsSL https://chatgpt.com/codex/install.sh | CODEX_NON_INTERACTIVE=1 sh
