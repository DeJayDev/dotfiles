#!/bin/sh

if ! gh auth status >/dev/null 2>&1; then
  echo "[.files] - WARNING: gh isn't installed or logged in, skipping gh extensions"
  echo "[.files] - Run 'gh auth login', then re-run this script"
  exit 0
fi

echo "[.files] - Installing gh extensions"
gh extension install github/gh-stack
