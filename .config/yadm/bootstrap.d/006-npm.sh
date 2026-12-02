#!/bin/sh

MISE="$HOME/.local/bin/mise"

if ! [ -x "$MISE" ]; then
  echo "[.files] - Installing mise"
  curl -fsSL https://mise.run | sh
fi

echo "[.files] - Installing mise tools"
"$MISE" install

echo "[.files] - Installing npm packages..."
"$MISE" exec -- npm install -g @todoist/cli cf npm-check-updates
