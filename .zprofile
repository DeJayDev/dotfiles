# This file is read on each login. Set things that you won't change very much in here. 
# But not PATH! 

# Homebrew
if [ -f /opt/homebrew/bin/brew ]; then
	eval "$(/opt/homebrew/bin/brew shellenv)"
	export HOMEBREW_AUTO_UPDATE_SECS=604800
fi

# iTerm
if [ -f ~/.iterm2_shell_integration.zsh ]; then
	source ~/.iterm2_shell_integration.zsh
	export AUTOSWITCH_DEFAULT_PYTHON="/opt/homebrew/bin/python3"
fi

# OrbStack: command-line tools and integration
if [ -f ~/.orbstack/shell/init.zsh ]; then
	source ~/.orbstack/shell/init.zsh 2>/dev/null || :
fi

export EDITOR=code
export GOPATH=$HOME/.go
export QT_BEARER_POLL_TIMEOUT=-1
export AWS_PROFILE=staging
export INFISICAL_DOMAIN="https://app.infisical.com"
export PYENV_ROOT="$HOME/.pyenv"

if [[ "$(uname)" == "Darwin" ]]; then
  export PNPM_HOME="$HOME/Library/pnpm"
else
  export PNPM_HOME="$HOME/.local/share/pnpm"
fi

if [[ -n "$WSL_DISTRO_NAME" ]]; then
  # Skip compaudit security scan of completion dirs (slow on WSL 9p filesystem).
  export ZSH_DISABLE_COMPFIX="true"
fi
