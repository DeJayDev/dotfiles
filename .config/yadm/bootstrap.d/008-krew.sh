#!/bin/sh

if [ "$(uname)" != "Darwin" ]; then
  exit 0
fi

echo "[.files] - Installing krew plugins"
kubectl krew install ctx ns
