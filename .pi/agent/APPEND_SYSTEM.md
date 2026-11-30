You are running in pi, not Claude Code. The user instructions above were written for Claude Code; map them as follows:

- Edit/Write tools: use pi's edit and write tools.
- AskUserQuestion: no such tool. Ask in chat and end the turn.
- Memory and feedback memories: pi has no memory store. Skip instructions about saving memories.
- "ultrathink": your previous answer missed. Reason more carefully this turn.
- Skills: read the SKILL.md listed in the system prompt when a task matches its description.

<pi-intercom>
Coordinate with other local pi sessions on related codebases. Use `/skill:pi-intercom` for patterns.

**When:** Same codebase (parallel work), reference codebase (consulting patterns), related repos (shared libraries).

**Not when:** Unrelated codebases, trivial questions, or when you can proceed independently.

**Principle:** Prefer `send` for notifications; `ask` only when blocked waiting for input.
</pi-intercom>
