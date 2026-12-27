#!/bin/sh

echo "[.files] - Installing rust via rustup"
curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh -s -- -y

# shellcheck source=/dev/null
. "$HOME/.cargo/env"

echo "[.files] - Installing rust packages (1/2)"
cargo install cargo-binstall

echo "[.files] - Installing rust packages (2/2)"
cargo binstall -y cargo-update fnm hunt mermaid-rs-renderer ripgrep topgrade tealdeer zoxide

if [ "$(uname)" != "Darwin" ]; then
  cargo binstall -y fd-find git-twig hyperfine
fi
