#!/bin/sh

if [ "$(uname)" != "Darwin" ]; then
  exit 0
fi

echo "[.files] - Routing psdb.cloud DNS through Tailscale"
sudo mkdir -p /etc/resolver
echo "nameserver 100.100.100.100" | sudo tee /etc/resolver/psdb.cloud >/dev/null
