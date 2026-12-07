#!/bin/sh
echo "[.files] - Installing uv..."

curl -LsSf https://astral.sh/uv/install.sh | sh

UV="$HOME/.local/bin/uv"

echo "[.files] - Installing uv tools"
"$UV" tool install basedpyright
"$UV" tool install it2
"$UV" tool install semgrep
