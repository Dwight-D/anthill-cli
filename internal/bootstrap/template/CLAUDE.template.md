# <YOUR PROJECT> — agent instructions (TEMPLATE)

> **Rename to `CLAUDE.md` and derive with the user.** This is the always-on
> instruction file — it loads into every session, so keep it small. Reference
> material belongs in scoped homes (skills, `.anthill/` config, docs), not
> here. Only the Anthill-relevant minimum is templated below; add your
> project's own always-on content around it. Delete this quote block once done.

## Safety invariants (ask first / never)

The small always-on set that binds in EVERY mode, including autonomous and
supervised work. Derive per project — the categories:

- **Destructive / irreversible actions** — <e.g. deleting data, force-push,
  dropping/altering a database, publishing/releasing, sending outward-facing
  communication>: stop and ask, with a recommendation.
- **Config-file ownership** — <which files only the user edits: CI config,
  permission settings, this file, release manifests>.
- **Backlog schema and key prefix** — changing the item frontmatter schema
  or the `key-prefix` in `.anthill/backlog/workstreams.md` once items exist:
  stop and ask. Keys (`ANT-74`) written in briefs, records, and prose resolve
  only under the prefix they were written with.
- **<Domain-specific irreversibles>** — <anything in this project that can't
  be cheaply undone>.

Ask rules interrupt even under bypass permissions; these are the tier that
always stops.

## Modes are entered via skills, never ambient

Interactive, one-request-at-a-time behavior is the baseline. Elevated modes —
autonomy (`autonomous`), supervision (`supervisor`), dispatching
(`dispatch`) — are opt-in contracts entered ONLY by invoking
the skill. Never assume autonomy or spawn a team uninvited. Controllers own
closing, approving, and releasing backlog items; a worker may only advance
the item it holds (claim when its brief hands it one, deliver, block).

## Improvement flagging is always-on

Whenever you hit friction — a missing tool, a rough process, a recurring
papercut — file it to the backlog immediately. Submission is facts, not
judgment: a **title**, a **value** (the pain it removes or potential it
unlocks) and a **description** of what you observed — what you were doing,
what happened, what you expected, where — that a reader who never saw your
session can act on; triage decides the rest. Flagging is always-on in every
mode; *implementing* is opt-in via `triage`/`dispatch`. The `submit` skill is
the reach-for handle (it points at the intake command); or file directly per
`.anthill/backlog/README.md`.

## Backlog scope

Work intake lives in `.anthill/backlog/`. Improvements and defects route to
the tool/process/bug workstreams; artifacts the project produces route to the
product (or a dedicated authoring) workstream. If it fits nowhere, triage
discards it with a reason.
