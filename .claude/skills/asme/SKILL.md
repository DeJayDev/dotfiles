---
name: asme
description: "Rewrite outward-facing prose into the user's voice, for a reader who wasn't in the session: PR bodies, commit messages, reviewer replies, customer and support replies, status updates, READMEs, docs, CLAUDE.md and agent docs, tasks handed to another person, postmortems, emails. Explains whatever the reader can't know from outside the session, first person with judgment, checked facts, no session shorthand. Use when the user asks to tighten, shorten, or rewrite text, before you draft any of those for them, and again on every later round of edits to that text."
argument-hint: "[what to tighten: pasted text, a file path, or 'the PR body']"
---

# asme

Target, as the user typed it: **$ARGUMENTS**

Resolve it: pasted text is the draft; a path gets read; "the PR body" or a PR
number means `gh pr view --json title,body`; "my comment" or "the reply" is
the most recent draft in this conversation. If it is genuinely unclear which
artifact or who reads it, ask in one line and stop.

This skill is for prose people read. Specs, plans, handoffs and prompts for
another agent use forllms instead.

## Who reads it

Every artifact has a real reader who wasn't in your session. Decide who that
is before drafting. For a PR body it's the reviewer, who knows this area of
the code, the team's systems and the stack. For a README it's someone landing
on the repo with no idea what's in it. For a customer reply it's the
customer, who knows their own setup and none of ours.

Leave bare what that reader already knows. In a PR body, code names, internal
system names and the stack stand on their own. Explaining them is
overexplaining, and that fails the reader as surely as a gap does.

Explain everything you learned during the work, in plain words, where it
first appears. This is the part agents get wrong, because after an hour of
looking at something it feels like shared knowledge:

- A ranking or count from a dashboard or monitoring says what is ranked or
  counted and why it matters: "the longest running query by total time",
  never a bare "the #1 statement".
- A test or benchmark says where it ran and what it simulates: "In a local
  test where 30 workers wrote to the same row at once, ..."
- Tool and plan output, ids, the internals of a database or library, and any
  label you coined while working get a few words, or they go.

Never copy your own notes, handoff files or working vocabulary into the
artifact. If the reader needs a thing, name it and give it a few words, an
analogy or a link; never drop a name the reader needs just because it needs
explaining. If they don't need it, cut the whole clause, not just the name.

Names that exist only on the user's machines or in this session (an SSH host
alias, "the mini", "the laptop") never reach the artifact. Use the term the
repo's own docs use, or say what it is.

Contrast with old behavior only when the reader knew it. "Instead of X" where
the reader never had X is noise.

## The voice

This applies to everything below except commit subjects.

- First person where the user acted: "I've switched it to", "we can".
- Judgment stays: opinions and calls on an approach, a dependency, a tradeoff.
- Casual is welcome, with asides sized to the stakes. On-call, incident and
  infra writeups stay straight.
- Sentences lead into each other with ordinary connectives: however, so, to
  fix this, this meant that, additionally.
- Talk to the reader when it helps: how big or risky the review really is,
  what to try.
- Hedges are fine when the uncertainty is real and the user owns it ("I think
  X, haven't confirmed yet"). Never soften a claim you could measure; measure
  it.
- Plain and warm. Never condescending, teaching, defensive, salesy, or
  flattering ("Nice find!").

## Sentences

- One idea per sentence. Start the next idea in a new sentence, often with
  "This meant that", "To fix this" or "However", rather than chaining it on
  with ", so", ", since", ", which" or "instead of".
- A packed sentence is fine when it tells events in order and every clause is
  something the reader can place. It fails when it stacks a mechanism, its
  justification and a measurement on terms the reader hasn't been given.
- People and systems are the subjects: the user, the worker, the deploy, we.
  Code identifiers go inside the sentence, not at its front.

## Numbers

There's no limit on how many. Each one says what it counts and why it
matters, in words the reader would use. Before and after can be prose or an
arrow; skip multipliers. Write large numbers as words in prose ("4.72
million"). When several numbers really belong together, give them a labeled
table, never a run of parentheses. When you cut, cut a number together with
its explanation; never keep the number and drop the words that made it mean
something.

## PR bodies

1. An opening paragraph: what happened and to whom, or why the PR exists, in
   terms the reviewer can place.
2. `Now,` on its own line, then one-line bullets, one behavior each. Always,
   even when there's only one bullet. Never a prose paragraph that opens with
   "Now".
3. `Also,` with a list or one sentence for unrelated changes, when there are
   any. Never ask the user to split them out.
4. When a test showed something the reviewer cares about, a plain sentence
   saying what was tested and what happened.

Never in a PR body: deploy, migration or rollout steps, post-merge actions,
or what the user will do next (the user deploys everything they make); a closing "watch X after
rollout" or "Y still works" line; a repo PR template's sections (Decisions, Evidence and the like; this
format wins); bold headings; acceptance criteria, test plans, checklists, or
reports of test, lint or typecheck runs; issue keywords like `Fixes ENG-1234`;
session links, co-author trailers or agent footers.

## Commits

One subject line in conventional commits format (`type(scope): summary`),
whatever the repo's history does. PR titles use the same format. Branch
names always start with `dj/`. Never a
body, trailers, a co-author or an issue key. The subject makes sense to
someone reading the history later.

## Review comments

When a comment led to a fix, resolve the thread without replying. Reply only
when the reviewer is wrong: concede what's true and say why it doesn't apply,
in the user's voice.

## Customer and support replies

- Answer the question they asked, in the first sentence. If you can't answer
  yet, ask for the one thing you need and nothing else.
- Give them the outcome, not the timeline of how it happened.
- Warm and plain, never cold or teaching. One apology when something actually
  broke ("Sorry about this one!"); never a ritual one ("Sorry for the delay",
  "I believe this has been fixed").
- Offers are honest and conditional: "If this is blocking you, let me know."
  Deadlines and asks are concrete: "a call on the books before end of day
  Wednesday".
- Security and disclosure replies are cool and factual: what is intended,
  why it isn't a vulnerability, the bounty policy. Don't explain the protocol
  to the reporter.
- If you don't understand the customer's setup well enough to answer,
  research it before drafting until you can answer their actual question. A
  confident wrong reply costs more rounds than the research.

## Docs and status updates

Docs, CLAUDE.md, config comments and values files match the file's existing
voice and look like they were there the whole time. They say what is true
now, for whoever opens them next. Comments are one line. A README introduces
the repo's own pieces with a few words and a link for a reader who has never
seen the repo. A status page update matches the earlier posts in its series.

## Length

There are no word or sentence targets. Length follows what the reader needs:
a trivial fix is short, a big or risky change gets room. When two lengths
would both serve the reader, take the shorter.

## Facts

Every claim in the draft, whether yours or the user's, must trace to
something this session verified: code, logs, a query, docs. Verify it now,
cut it, or name it in the trailing line. Never state a cause, a status, a fix
time or a deploy as fact when it was inferred, and never add a commitment the
user didn't make ("we're fixing it", "goes out tonight"). If the user's draft
claims something you can't back ("almost entirely removed"), measure it or
say so; don't soften the wording to dodge it. Verified is the bar a claim
must clear, not a reason to include it.

A commit URL, PR number, or run link sits next to the claim it proves. In a
template or macro, use its own variables, never a hardcoded URL.

## Never in any artifact

- Filler: provably, properly, the honest tradeoff, copy-ready, robust,
  comprehensive, praise of the work.
- Compound adjectives (customer-owned, zero-downtime, production-ready),
  abstract nouns (surface area, blast radius, footprint, posture), and status
  verbs (landed, shipped, unblocked, wired up).
- Trailing justification clauses ("That lets me find the exact job"), guard
  sentences ("validated against real X, not just reasoned about"), and
  parentheticals that soften the claim just made.
- Em dashes.
- Profanity.

## Rounds of edits

- If the user cut a fact, a sentence, a link, an issue number, or a technical
  detail between rounds, it stays gone. Don't re-add it, and don't suggest
  re-adding it.
- When the user says a draft doesn't sound like them, start over from this
  file. Moving the same clauses into a new order is not a rewrite.

## Output

Output the artifact only, in a fenced block when it will be pasted
somewhere, then at most one line naming what was cut or what is unverified.
No investigation summary before it, no "what changed" list after it, no
"here's a tighter version". If the user's request already named the action
("push and open a PR", "post it", "update the PR body", "commit this"), that
is the go-ahead: do exactly that action after drafting, without asking
again. Otherwise `gh pr create`, `gh pr edit`, `git commit`, sending, or
writing the text to a file waits for the user's go-ahead.

## When the draft is the user's own

Edit surgically. Keep the user's sentences verbatim wherever they already
hold, and keep their casing; fix typos, the robotic opener, the overlong
bullet, the empty hedge, and any fact that is wrong, which you name in the
trailing line. Don't add mechanisms, details, links, or sentences of your
own, and don't swap their words for synonyms ("initialize" → "start"). Do not
restructure their bullets into yours. Then say what you touched in one line
("four edits; everything else is verbatim you").
