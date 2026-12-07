#!/bin/sh

MISE="$HOME/.local/bin/mise"

if ! [ -x "$MISE" ]; then
  echo "[.files] - Installing mise"
  curl -fsSL https://mise.run | sh
fi

if ! [ -x "$HOME/.bun/bin/bun" ]; then
  echo "[.files] - Installing bun"
  curl -fsSL https://bun.sh/install | PATH="$HOME/.bun/bin:$PATH" bash
fi

echo "[.files] - Installing mise tools"
"$MISE" install

echo "[.files] - Installing npm packages..."
"$MISE" exec -- npm install -g @todoist/cli cf npm-check-updates
