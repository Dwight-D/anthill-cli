# Backlog — how to submit

Anyone (user, agent mid-task, outside submitter) can raise work here. Provide
the three things only a submitter knows:

- **title** — one line.
- **value** — one sentence: the pain it removes or the potential it unlocks.
- **description** — what you observed, for a reader who never saw your
  session: what you were doing, what happened (the exact command, error text
  or output), what you expected, and where (files, item keys, how to trigger
  it again). For an idea: the situation that prompted it and what it would
  change. An item is good when that reader understands it from the item
  alone.

Optionally: a **summary** (one or two sentences: what the change is),
**source** (where it came up), and a **workstream hint** — the hint is
non-binding and a wrong or missing one costs nothing; triage assigns the
workstream authoritatively. (This project's workstreams are defined in
`workstreams.md`.) The **reporter** — `user`, `supervisor`, or `worker` —
records who filed it; the CLI resolves it from the session, and
`--reporter <who>` overrides it.

Intake command:
`anthill backlog new --title "…" --value "…" --description "…" [--summary "…"] [--source "…"] [--hint <ws>]`
(`--description-file <path>` reads the description from a file, `-` from
stdin). The CLI refuses an agent's filing that has no description.
It lands the item in `intake/` as `status: new`, `dispatch: proposed` and
prints the item's **key** (`created ANT-74`) — the key is how the item is
referred to from then on, in every verb and in prose. If the `anthill` CLI
is not installed yet, write the file directly into `intake/` as
`NNNN-<slug>.md` (the next unused number, zero-padded to four digits, then
the title lowercased and dash-separated) following the schema in `bindings.md` —
frontmatter with `title`, `value`, `reporter`, optional
`summary`/`source`/`hint`, `status: new`, `dispatch: proposed`, and the
description under `## Description`.

The ask is facts, not judgment. You do NOT decide risk, disposition, acceptance
tests, or approval — triage proposes and the user approves. Before adding, glance across the workstream directories for an
obvious duplicate on the same subsystem.

Everything else — workstream definitions and triage profiles
(`workstreams.md`), schema/commands (`bindings.md`) — is read by the
`triage`, `dispatch`, and `expedite` skills; submitters can ignore it.
Item files keep the slug from their creation: a later title change does not
rename the file. The CLI moves items between directories (triage, close,
discard) and stages nothing; commit the moves with
`git add -A .anthill/backlog`, which git records as renames.
Finished items are archived in `done/`; discarded ones in `discarded/`.

**Scope:** items here improve or produce this project's work. If it fits
nowhere, triage will discard it with a reason rather than let it rot.
