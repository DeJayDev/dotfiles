---
name: forllms
description: "Write text an LLM agent will execute: specs, implementation plans, PRDs, handoff docs, and briefs for subagents, Capy, ask-fable, and workflow agents. Maximum information for a reader with zero session context: decisions with rejected paths, verbatim evidence, verified/inferred tags, the user's relevant coding rules, explicit permissions. No length budget, no voice rules. Use before drafting any of those, including prompts you write on your own for the Agent tool or capy_delegate, and on every later round of edits to that text."
argument-hint: "[what to write: a spec, a plan, a handoff, or the brief for a named agent]"
---

# forllms

Target, as the user typed it: **$ARGUMENTS**

Empty when you loaded this on your own; then the target is the LLM-bound text
you are about to write.

The reader is an agent that starts with nothing: not this conversation, not
your memory of it, often not this machine. It does what the text says and
guesses at everything the text leaves out. Every guess is a place it can go
wrong. Length is free here, and so are looks and tone. A missing fact costs
a wrong implementation.

## Rules

- No word budget. Never cut a fact, constraint, failed attempt, or piece of
  evidence to make the text shorter. Repeat a constraint next to every step
  it governs if that keeps it from being missed.
- Any format that carries the information: headings, tables, nested lists,
  key: value lines, code blocks. asme's voice rules (word budgets, plain
  bullets, no headings, stripped hedges) do not apply.
- No session shorthand. Anything named during the session ("option B", "the
  flaky test", "the new limiter", "what we discussed") gets spelled out at
  first use. No pronoun whose referent exists only in the conversation.
- Exact over approximate: full paths with line numbers and function names,
  commands with every flag, versions, branch names and the PR's actual base,
  env var names, table and column names.
- When the user cuts something from the doc between rounds, it stays gone.
  Every other fact survives every round of edits.

## What every doc carries

Cover each of these, in whatever order reads best. A section with nothing in
it says "none", so the executor knows it wasn't forgotten.

- Goal: the outcome, and the reason behind it whenever the reason affects how
  to build it.
- Done when: concrete acceptance checks, each with the exact command or
  observation that proves it.
- Current state: repo, branch, base, what is committed, what is uncommitted
  and whose it is, what is live vs only local, what already works.
- Files: every path that matters, with line numbers, what is there now, and
  what changes.
- The user's instructions: quoted word for word, including every correction
  they made during the session. Paraphrase loses the part that mattered.
- Decisions: every decision made in the session, with its reason.
- Rejected paths: every approach tried or considered and dropped, what
  happened (the exact error), and why it lost, so the executor doesn't retry
  it.
- Evidence: verbatim error output, logs, query results, benchmark numbers,
  and the commands that produced them. Paste, don't paraphrase. Trim only
  pure noise (hundreds of identical lines), and say what was trimmed.
- Constraints: what not to touch, conventions to follow, non-goals.
- Coding rules: restate in full the rules from `~/.claude/CLAUDE.md` that bear
  on the task whenever the executor won't load that file: Capy and other cloud
  agents, other people's agents, non-Claude tools. When unsure whether it
  loads it, restate.
- Permissions: exactly what the executor may do without asking, and what
  waits for the user (commits, pushes, PRs, comments, deploys, anything
  outside local files). Carry the user's actual authorization, never broader.
  Default when the user said nothing: local edits and read-only commands.
- Assumptions: for each question the session didn't settle, a default the
  executor proceeds with, tagged `[assumed]`, plus the evidence that would
  change it.
- Suggested skills: skills the executor should load, if any.

## Verified vs inferred

Tag every factual claim:

- `[verified: <how>]`: this session observed it. Name the command run, the
  file and line read, or the query result seen.
- `[inferred: <from what>]`: reasoned, not observed.
- `[assumed]`: a default picked to proceed; say what would change it.

Before tagging a claim inferred, check whether one cheap tool call would
verify it. If so, run it and tag it verified. Confident phrasing never
upgrades an inferred claim.

## Copy or link

Link what the executor can open itself: committed files in a repo it will
have, public URLs, PRs and issues it can access. Copy in what it can't reach:
this conversation, uncommitted changes, local files a cloud agent won't have,
scratchpad files, private URLs, MCP and tool output it has no tool for. When
unsure whether it can reach something, copy it and link it.

## Where it goes

- Specs, plans, PRDs, handoff docs: a file. Use the path the user names;
  otherwise `mktemp -t <kind>-XXXXXX.md` (`gmktemp` on macOS, since BSD
  `mktemp -t` differs). Print the absolute path.
- Briefs for Agent, capy_delegate, capy_handoff, capy_reply, ask-fable, and
  workflow agents: straight into that tool call's prompt, no file.

## Before handing it off

Reread it as the executor: dropped into the repo with only this text. At
each step, could it act without asking or guessing? Wherever it couldn't,
add what's missing. Then hand over the file path plus one line on what it
covers, or make the tool call.
