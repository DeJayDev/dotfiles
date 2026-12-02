#!/bin/sh

if [ "$(uname)" != "Darwin" ] || [ "$(yadm config local.class)" = headless ]; then
  exit 0
fi

echo "[.files] - Setting up the bridge for headless machines"

mkdir -p "$HOME/.bridge" "$HOME/Library/LaunchAgents"

cat >"$HOME/Library/LaunchAgents/com.dejaydev.bridge-dispatch.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>com.dejaydev.bridge-dispatch</string>
  <key>ProgramArguments</key>
  <array>
    <string>$HOME/.config/bridge/dispatch</string>
  </array>
  <key>inetdCompatibility</key>
  <dict>
    <key>Wait</key>
    <false/>
  </dict>
  <key>Sockets</key>
  <dict>
    <key>Listeners</key>
    <dict>
      <key>SockPathName</key>
      <string>$HOME/.bridge/dispatch.sock</string>
      <!-- 0600 in decimal -->
      <key>SockPathMode</key>
      <integer>384</integer>
    </dict>
  </dict>
</dict>
</plist>
EOF

launchctl bootout "gui/$(id -u)/com.dejaydev.bridge-dispatch" 2>/dev/null || true
launchctl bootstrap "gui/$(id -u)" "$HOME/Library/LaunchAgents/com.dejaydev.bridge-dispatch.plist"
