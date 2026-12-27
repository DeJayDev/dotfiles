#!/bin/sh
echo "[.files] - Installing Claude Code..."

# Native installer, drops the binary in ~/.local/bin (already on PATH) and self-updates.
curl -fsSL https://claude.ai/install.sh | bash

# Point the agent skills dir at Claude's yadm-tracked skills so both stay in sync.
mkdir -p "$HOME/.agents"
ln -sfn "$HOME/.claude/skills" "$HOME/.agents/skills"

# Point pi's global instructions at Claude's yadm-tracked CLAUDE.md.
mkdir -p "$HOME/.pi/agent"
ln -sfn "$HOME/.claude/CLAUDE.md" "$HOME/.pi/agent/AGENTS.md"

# Install git twig's own agent instructions as the /twig skill.
export PATH="$HOME/.cargo/bin:$PATH"
if skill=$(git twig skill); then
  mkdir -p "$HOME/.claude/skills/twig"
  printf '%s\n' "$skill" | sed 's/^name: git-twig$/name: twig/' > "$HOME/.claude/skills/twig/SKILL.md"
fi
