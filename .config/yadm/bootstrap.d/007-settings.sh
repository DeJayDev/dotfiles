#!/bin/sh

echo "[.files] Setting App Specific Preferences..."

if [ "$(uname)" != "Darwin" ]; then
  exit 0
fi

defaults write com.raycast.macos emojiPicker_skinTone medium

# iTerm2: install dynamic profile (font + ligatures + left option key as Esc+)
ITERM_PROFILES_DIR="$HOME/Library/Application Support/iTerm2/DynamicProfiles"
mkdir -p "$ITERM_PROFILES_DIR"
ln -sf "$HOME/.config/iterm2/DynamicProfiles/dotfiles.json" "$ITERM_PROFILES_DIR/dotfiles.json"

# iTerm2: Profiles > Other Actions > Set as Default
defaults write com.googlecode.iterm2 "Default Bookmark Guid" -string dotfiles-default-profile

# iTerm2: Appearance > Dimming > "Dim inactive split panes"
defaults write com.googlecode.iterm2 DimInactiveSplitPanes -bool false

# iTerm2: General > tmux > "When attaching, restore windows as" > "Tabs in the attaching window"
defaults write com.googlecode.iterm2 OpenTmuxWindowsIn -int 2

# iTerm2: General > tmux > "Automatically bury the tmux client session after connecting"
defaults write com.googlecode.iterm2 AutoHideTmuxClientSession -bool true

# iTerm2: General > tmux > "Use 'tmux' profile rather than profile of the connecting session" (off)
defaults write com.googlecode.iterm2 TmuxUsesDedicatedProfile -bool false

# iTerm2: General > Selection > "Applications in terminal may access clipboard"
defaults write com.googlecode.iterm2 AllowClipboardAccess -bool true

# iTerm2: "A session ended very soon after starting" > "Suppress this message permanently", for the Mini profile
defaults write com.googlecode.iterm2 NeverWarnAboutShortLivedSessions_dotfiles-headless-profile -bool true

# iTerm2: Keys > Key Bindings > Shift+Cmd+T > "New Tab with Profile" > Mini
# A missing GlobalKeyMap means iTerm's built-in bindings, so seed them before adding to it
if ! defaults read com.googlecode.iterm2 GlobalKeyMap >/dev/null 2>&1; then
  defaults write com.googlecode.iterm2 GlobalKeyMap "$(cat /Applications/iTerm.app/Contents/Resources/DefaultGlobalKeyMap.plist)"
fi
defaults write com.googlecode.iterm2 GlobalKeyMap -dict-add 0x54-0x120000-0x11-0x1 '<dict><key>Action</key><integer>27</integer><key>Apply Mode</key><integer>0</integer><key>Escaping</key><integer>2</integer><key>Text</key><string>dotfiles-headless-profile</string><key>Version</key><integer>2</integer></dict>'

# System Settings > Notifications > iTerm2 > "Allow notifications", shown as banners
# iTerm's entry appears after its first notification, and usernoted only rereads it when restarted
notification_prefs="$HOME/Library/Group Containers/group.com.apple.usernoted/Library/Preferences/group.com.apple.usernoted"
notification_export=$(mktemp)
defaults export "$notification_prefs" "$notification_export"
i=0
while app=$(plutil -extract "apps.$i.bundle-id" raw "$notification_export" 2>/dev/null); do
  if [ "$app" = com.googlecode.iterm2 ] && [ "$(plutil -extract "apps.$i.flags" raw "$notification_export")" != 310390860 ]; then
    plutil -replace "apps.$i.flags" -integer 310390860 "$notification_export"
    defaults import "$notification_prefs" "$notification_export"
    killall usernoted
  fi
  i=$((i + 1))
done
rm "$notification_export"

# check if these are redundant:
# defaults write com.raycast.macos raycastPreferredWindowMode compact
# defaults write com.raycast.macos raycastShouldFollowSystemAppearance -bool true
# defaults write com.raycast.macos raycastUI_preferredTextSize medium
# defaults write com.raycast.macos showFavoritseInCompactMode -bool false
