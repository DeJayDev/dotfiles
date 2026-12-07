#!/bin/sh

if [ "$(uname)" != "Darwin" ]; then
  exit 0
fi

echo '[.files] - Setting Preferences'

# Smart Quotes and Dashes
defaults write NSGlobalDomain NSAutomaticQuoteSubstitutionEnabled -bool false
defaults write NSGlobalDomain NSAutomaticDashSubstitutionEnabled -bool false

# Smart Quotes in Messages
defaults write com.apple.messageshelper.MessageController SOInputLineSettings -dict-add "automaticQuoteSubstitutionEnabled" -bool false

# Show hidden files in Finder
defaults write com.apple.finder AppleShowAllFiles -bool true

# Turn off natural scrolling
defaults write NSGlobalDomain com.apple.swipescrolldirection -bool false

# Enable Web Dev Tools in Safari (Useful!)
defaults write com.apple.Safari.SandboxBroker ShowDevelopMenu -bool true
defaults write com.apple.Safari IncludeDevelopMenu -bool true
defaults write com.apple.Safari WebKitPreferences.developerExtrasEnabled -bool true
defaults write com.apple.Safari WebKitDeveloperExtrasEnabledPreferenceKey -bool true
defaults write com.apple.Safari IncludeInternalDebugMenu -bool true
defaults write NSGlobalDomain WebKitDeveloperExtras -bool true

# Dark mode
defaults write NSGlobalDomain AppleInterfaceStyle -string Dark

# Open Finder windows in list view
defaults write com.apple.finder FXPreferredViewStyle -string Nlsv

# Screenshots: copy to the clipboard instead of saving a file
defaults write com.apple.screencapture target -string clipboard
defaults write com.apple.screencapture target-screenshot -string clipboard

# Screen recordings: show mouse clicks, don't capture system audio
defaults write com.apple.screencapture showsClicks -bool true
defaults write com.apple.screencapture captureSystemAudio -bool false

# Turn off AirPlay Receiver
defaults -currentHost write com.apple.controlcenter AirplayReceiverEnabled -bool false

# Don't reopen windows when logging back in
defaults write com.apple.loginwindow TALLogoutSavesState -bool false

# Dock: minimize windows into their app's icon, 64pt icons
defaults write com.apple.dock minimize-to-application -bool true
defaults write com.apple.dock tilesize -int 64

# Dock: pinned apps, in order
dockutil --no-restart --remove all
for app in \
  /System/Applications/Apps.app \
  /Applications/Firefox.app \
  /System/Applications/Messages.app \
  /Applications/Notion.app \
  /Applications/Spotify.app \
  /Applications/Slack.app \
  /Applications/vesktop.app \
  "/Applications/Visual Studio Code.app" \
  /Applications/iTerm.app \
  /Applications/TablePlus.app \
  "/System/Applications/Utilities/Screen Sharing.app"
do
  dockutil --no-restart --add "$app" --label "$(mdls -raw -name kMDItemDisplayName "$app")" >/dev/null
done
killall Dock

echo "[.files] - Setting App Specific Preferences..."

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
