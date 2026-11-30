---
name: submit
description: File one item into the project backlog — a friction point, missing
  tool, defect, or improvement idea — as a report a stranger can act on. Use
  whenever you hit a papercut mid-task, spot a bug, or want to park an idea
  for later. The submitter supplies the facts (title, value, and a description
  of what was observed); triage decides workstream, risk, and disposition.
  Never triages, approves, or implements.
---

# submit

Raise one piece of work into the backlog and move on. This is the intake side
of the backlog — the front door any agent (or the user) uses to capture work
without stopping to design it. It is always available, in every mode, and
requires no elevated permission.

Submission carries **facts, not judgment**. The submitter is the only one who
saw the problem happen; once the session ends, whatever the item does not say
is gone. Triage can decide workstream, risk and approach later — it cannot
recover what you observed.

Read `.anthill/backlog/README.md` (the submission contract) and
`.anthill/backlog/bindings.md` (the schema and commands for this environment).
If `bindings.md` is missing the project isn't onboarded — surface that to the
user.

## The ask

- **title** — one line naming the problem or the idea.
- **value** — one sentence: the pain it removes or the potential it unlocks.
  The value is the *why*, not the report; details go in the description.
- **description** — what you observed, written for a reader with no access to
  your session:
  - **What you were doing** — the task, the item key, the command or skill.
  - **What happened** — the exact command, error text or output, quoted, not
    paraphrased.
  - **What you expected** instead.
  - **Where** — files, item keys, versions, and how to trigger it again.

  For an idea rather than a defect: the situation that prompted it and what
  it would change.

**The test:** someone who never saw your session reads the item alone and
knows what happened, where, and how to see it again. "X is broken" or "Y
should be better" fails the test; so does a name or event the reader cannot
look up ("the earlier failure", "as discussed").

Report what you saw. A cause you verified is a fact and belongs in the
description; a cause you suspect is marked as a guess. Candidate fixes are
welcome when marked as candidates — triage and the implementer choose.

Optionally: a **summary** (one or two sentences: what the change is), a
**source** (where it came up), and a non-binding **hint** at a workstream. A
wrong or missing hint costs nothing — triage assigns the workstream
authoritatively, and writes the summary when the submitter cannot.

The **reporter** — `user`, `supervisor` or `worker` — is recorded by the CLI,
not by you: a subagent's filing is `worker`, a supervisor session's is
`supervisor`, any other session's is `user`. Pass `--reporter <tier>` only
to correct it — when `anthill session role` prints a tier that is not yours.

## Procedure

1. **Dedup-glance.** Scan the workstream directories under
   `.anthill/backlog/` and the recent CHANGELOG for an obvious duplicate on
   the same subsystem. Found one → add your observation to that item's
   `## Description` instead of a new one, or skip.
2. **Submit** via the intake command, passing the description on stdin so it
   keeps its line breaks:

   ```
   anthill backlog new --title "…" --value "…" --description-file - [--summary "…"] [--source "…"] [--hint <ws>] <<'EOF'
   Doing: …
   Happened: …
   Expected: …
   Where: …
   EOF
   ```

   A short description fits `--description "…"`. The CLI refuses an agent's
   filing that has no description. The item lands in `intake/` with
   `status: new`, `dispatch: proposed`, and the body skeleton. No `anthill`
   installed → write the file directly into `intake/` following the schema in
   `bindings.md` (`title`, `value`, `reporter` per the tiers above, optional
   `summary`/`source`/`hint`, `status: new`, `dispatch: proposed`), with the
   description under `## Description`.
3. **Report** the created key (e.g. `ANT-74`), as the CLI printed it, in
   one line and continue the original task. A
   mid-task submission is a capture, not a context switch.

## Boundaries

- **Submit only.** You do NOT set risk, `change-type`, `verify`,
  `disposition`, workstream, or dispatch approval — those are `triage`'s job,
  and approval is the user's. Filling them in here fabricates decisions the
  pipeline exists to make.
- **Intake only.** Never move an item's state — no `claim`, `deliver`,
  `close`, `set`, or any other transition. Item state belongs to the
  controllers (`dispatch`, `supervisor`) and to the worker
  holding a claimed item.
- **One item per distinct thing.** A bundle of unrelated friction is several
  submissions; triage will split a bundle anyway, so file them apart.
- If it fits no workstream, submit it regardless — triage discards with a
  reason rather than let it rot. Scope is "improves or produces this
  project's work."
