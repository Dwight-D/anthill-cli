# Changelog

Release notes for the Anthill CLI. Newest first.

## 0.8.0 — 2026-12-07

- Template at anthill-fw c15b186 (ANT-57): `autonomous` carries a Reporting section (one delivery per report, a 12-line format, detail in a report file) and a file-lock rule for shared files; `supervisor` carries a Turn budget, territory-is-files guidance and compaction within the session; `tools/supervise.*` start the session with `--autocompact 200k` and `ANTHILL_SUPERVISOR=1`; the brief template and the supervisor bindings template name a report file, standing worker rules, direct delivery and repeated procedures.
- `sync` reconciles `tools/filelock.sh` (new in the template: a self-serve edit lock for shared files) verbatim like the launchers.

## 0.7.0 — 2026-12-03

- `work --json` and `work --start --json` report `acceptanceLines`: one string per top-level list item of `## Acceptance` (`[]` when empty).
- Template at anthill-fw f7ab4ef: Acceptance lines starting `[controller]` or `[user]` are recorded pending for that owner by the task loop; `delegate` settles pending lines before `close --done` (triage, expedite, backlog README and bindings state the tags).

## 0.6.0 — 2026-11-30

### Added - review queue

- `backlog list --review` lists every item waiting for a human (status `validation` or `blocked`, or stage `research-review`, `spec-review`, `escalated`) with default columns `id,review-reason,review-file,title`. `review-reason` and `review-file` are listing fields (`--fields`, `--json`); `Item.NeedsReview()` is the predicate.
- TUI Now board: a "Needs review" block with one row per such item (reason and file); gate-stopped and escalated items leave the running rows; blocked items get rows.
- Bindings: a `Path-bound:` value `none` or an unfilled `<...>` placeholder is not an entry. `attach --help` names where spec/research and the other slots are stored.

### Added - item plan (schema 5)

- Item fields `research` (`none` | `needed` | a path), `spec` (`brief` | `full` | a path) and `test` (flow list of test modes) with the `## Plan` body section; `show`, `list --fields` and the item JSON carry them. `set` refuses them (exit 3) and names `plan`.
- `backlog plan <id>`: fill-only field flags (exit 5 on a different decided value, `--force` overwrites), `--clear`, `--plan-file` (appends a `## Plan` entry), `--acceptance-file` (only into an empty `## Acceptance`), one Log line per call.
- `attach` / `--detach` for `spec` and `research` store the path in the item's field; the other attachable slots keep pointer files. `validate` gains `plan-value`; `attach-target` and `slot-conflict` cover the field paths.
- `work --json` reports `plan` and `acceptance`. `work --start --json [--placement current|branch|worktree --branch --checkout --worktree]` is the task loop's preflight: it claims as `task-loop:<KEY>`, verifies the placement with read-only git and reads the bindings file; problems are data (exit 0).
- Schema 5: `anthill backlog migrate` moves `spec.attach` / `research.attach` pointer files into the item fields and stamps `schema: 5`.

### Changed

- Embedded template at anthill-fw `4bfc1fe`: the `delegate` skill plans on the item, starts with `work --start` and launches with the start state; `triage` sets the plan fields that are evident from an item's text; the backlog and task-loop bindings templates describe the plan fields, `list --review` and the lines the CLI reads. Consumer steps: upgrade the CLI, `anthill backlog migrate`, `anthill sync`, update the `anthill-claude` plugin.

## 0.5.0 — 2026-11-30

### Changed — embedded template at anthill-fw 75f5ca3

Intake asks for a title, a value and a description of what was observed
(`submit`, the backlog README and bindings, `CLAUDE.template.md`); `triage`
keeps the submitter's observation and marks an unexplained item `open`;
`delegate`, `dispatch`, `dispatch-receive` and `expedite` carry a description
for the items they file. The skills pass no `--reporter` on `new`; `supervisor`
marks its session with `anthill session role supervisor`.

### Changed — agents must describe what they file

`backlog new` exits 2 when an agent files an item without a description. A
filing is an agent filing when `CLAUDECODE` is set (the command runs inside a
Claude Code session, whatever `--reporter` it passes) or the resolved reporter
is `supervisor` or `worker`. The error and `backlog new --help` list what the
description holds: what the submitter was doing, what happened (exact command,
error text or output), what was expected, and where. A human filing from a
plain terminal may still omit it.

### Added — `--description-file -` reads stdin

`backlog new --description-file -` takes a multi-line description from stdin.

### Added — `validate` warning `description-missing`

`validate` and `doctor` warn on a `new` item with no text under
`## Description`; `validate --strict` fails on it.

### Added — the reporter is resolved from the session tier

`ANTHILL_TIER=main|subagent` names which part of a harness session ran a
command; a harness hook sets it (the anthill-claude plugin does). Reporter
precedence: `--reporter`, `ANTHILL_TIER=subagent` → `worker`,
`ANTHILL_REPORTER`, `ANTHILL_TIER=main` → the session's role mark else
`user`, then `CLAUDECODE` → `worker`, else `user`.

- `anthill session role supervisor|worker|user` marks the calling session's
  role (`--clear` removes it; no argument prints the reporter a filing would
  record).
- `anthill backlog reporter <id>` re-resolves the reporter of an item still
  `new` and logs the change; the hook runs it after `backlog new`.
- `anthill session link` without `--role` resolves the role the same way when
  `ANTHILL_TIER` is set.

## 0.4.0 — 2026-11-30

### Changed — embedded template at anthill-fw a5a108d

The delegate skill covers placement (current / branch / worktree, prepared by
the controller), controller-run delivery, re-entry by slot clearing, follow-up
filing and escalate-gate authority; the task-loop bindings template gains
per-recipe `Arguments` / `Preflight` / `Output` and `Path-bound` fields; the
backlog README states that item files keep their creation slug.

### Added — `work --json` reports absolute paths (ANT-39)

`backlog work <id> --json` adds `root` (absolute installation root) and, per
slot with a path, `abs-path`. Existing fields are unchanged.

### Changed — `set title=` keeps the item filename (ANT-34)

`backlog set title=…` rewrites the frontmatter title in place. The file keeps
its creation slug (`NNNN-<slug>.md`); the key identifies the item. No `rename`
Log line is written and `renamed …` is no longer printed.

### Changed — illegal enum values name the legal set (ANT-33)

Exit-3 rejections from `backlog set`, `triage` and `new` now read
`illegal disposition "build" (legal: auto, design, interactive, open)`: key,
rejected value and the full sorted legal set. Applies to status, stage,
dispatch, disposition, priority, reporter and risk; a workstream outside the
configured set lists the configured workstreams. `backlog validate` enum
violations carry the same legal set.

### Added — `backlog set --acceptance` / `--acceptance-file` (ANT-32)

`anthill backlog set <id> --acceptance "<text>"` or `--acceptance-file <path|->`
(`-` reads stdin) replaces the body of the item's `## Acceptance` section and
logs the change. The flags combine with `key=value` pairs. Both flags together,
or empty text, exit 3 and leave the file untouched.

## 0.3.4 — 2026-11-30

### Changed — embedded template re-vendored at anthill-fw `93a5f3a`

The `supervisor` skill maps each brief ROLE to an `anthill-claude` worker
agent type (`coder`, `thinker`, `researcher`; discovery through `explore`),
with `general-purpose` as the fallback for briefs that need a tool no lean
type has. The task-loop bindings template's work-branch example is
`task-loop-<KEY>`. Consumers adopt both with `anthill sync`; the worker types
need `anthill-claude` 0.10.0 or newer.

## 0.3.3 — 2026-11-29

### Fixed — parallel `backlog new` is reliable on Windows (ANT-14)

Key allocation in `Store.New` is serialized with a cross-process lock, and
atomic writes retry the rename under contention (40 attempts, backoff capped at
50 ms), so concurrent `anthill backlog new` processes each get a distinct key.

### Fixed — `tools/vendor.ps1` runs from any shell (ANT-15)

The script calls the Windows `tar.exe` by full path (`%SystemRoot%\System32`),
so a Git Bash `tar` earlier on PATH does not break it.

### Changed — embedded template re-vendored at anthill-fw `3f9bf8c`

The `delegate` skill documents the task loop's `models` and `efforts` launch
arguments. Consumer action: `anthill sync`.

## 0.3.2 — 2026-11-29

### Changed — embedded template re-vendored at anthill-fw `08b7743`

The template drops the `wake-up`, `dispatch-loop` and `escalate` skills and the
`.anthill/dispatch/control.md` and `ledger.md` files, and shortens
`.anthill/escalations/README.md`. The escalation commands are unchanged.
`anthill sync` neither removes nor flags skill directories the template no longer
carries; consumer action: `anthill sync`, then delete the retired skill
directories and dispatch files by hand.

## 0.3.1 — 2026-11-29

### Changed — embedded template re-vendored at anthill-fw `8032d12`

Updates the `supervisor` skill. Consumer action: `anthill sync`.

## 0.3.0 — 2026-11-29

### Added — task-loop stage and work directory, schema 4 (ANT-11)

- Item frontmatter gains the optional `stage` (`plan`, `research`,
  `research-review`, `explore`, `spec`, `spec-review`, `implement`,
  `write-tests`, `run-tests`, `deliver`, `escalated`), written only by
  `anthill backlog stage <id> <stage> [--clear] [--by h]` (any status, any
  claimant). `set stage=` is refused. The
  stage is cleared by `release`, `unblock --release`, `park`, `unpark`,
  `close --done` and `close --discard`.
- `anthill backlog attach <id> <slot> <path> [--replace|--detach]` and
  `anthill backlog work <id> [--init] [--clear <slot>]... [--json]` manage the
  per-item work directory `.anthill/backlog/work/<KEY>/`; `work/` is reserved
  (never a workstream).
- `show`, `list --stage`, `--fields stage` and the TUI Now mode (status cell
  shows the stage) display it; `validate` gains the warning
  `stage-coherence`, `slot-conflict`, `attach-target` and the warning `work-orphan`.
- **Schema 4.** Run `anthill backlog migrate` (stamps `schema: 4`; refused if
  `work/` holds item files, i.e. a workstream named `work`). A schema-3 CLI
  reads a schema-4 tree as needing migration, and its `migrate` would
  re-stamp `schema: 3`: do not run an older CLI's `migrate` on a migrated
  tree. A tree stamped newer than the CLI is refused by every verb (exit 6).

### Changed — status verbs never refuse on status (ANT-12)

Backlog items record actual status; the CLI no longer enforces an order of
steps. `claim`, `deliver`, `block`, `unblock`, `release`, `park`, `unpark`
and `close --done/--reject/--discard/--remove` succeed from any current
status and set the status the verb means, filling fields an earlier skipped
step would have written and clearing fields that no longer apply.

- `claim` needs no `--force`: it works on non-ready, `new`, and archived
  items, and takes over an item held by another handle. `--force` on
  `claim`, `deliver` and `close --done` is accepted and ignored.
- A claimed untriaged item stays in `intake/`; `validate` accepts
  `in-progress`/`validation`/`blocked` there and skips the triaged-field
  requirement for them.
- The `## Log` line records non-conventional jumps (`claim (from new)`,
  `claim (taken over from <handle>)`); the `(forced)` marker is gone.
- Unchanged: `list --ready`, `next`, `claim --next`, `approve`,
  `fast-track`, `unapprove`, and the refusal of `set status=`/`set dispatch=`.

### Changed — embedded template re-vendored at anthill-fw `73c8ad0`

The template carries the task-loop framework: the `delegate` skill, the
`.anthill/task-loop/bindings.md` project-config file, backlog schema 4 in
`workstreams.md`, and updated `dispatch` and `supervisor` skills. `anthill sync`
installs the new skill and creates `.anthill/task-loop/bindings.md` when absent
(never overwriting it afterwards). `doctor` expects the `.anthill/task-loop`
directory. Consumer action: `anthill sync`, `anthill backlog migrate`, then
derive `.anthill/task-loop/bindings.md`.

## 0.2.0 — 2026-11-17

### Changed — embedded template re-vendored at anthill-fw `bd91df4`

Skills, templates and adoption docs refer to backlog items by key
(`ANT-74`); the scaffolded `workstreams.md` ships `schema: 3` and a
`key-prefix: <PREFIX>` placeholder that `anthill init [--key-prefix]` fills.
Consumer action: `anthill backlog migrate --key-prefix XXX`, then
`anthill sync`.

### Changed — item keys, backlog schema 3 (breaking)

Items are identified by a key `PREFIX-N` (`ANT-74`) per
`docs/ITEM_KEYS_SPEC.md` §1–§3; `docs/BACKLOG_V2_SPEC.md` §1.1, §1.3, §6.1,
§6.6, §9 and `docs/CLI_INTERFACE_SPEC.md` §4 point there.

- **Key.** `key-prefix` (2–5 uppercase letters) lives in
  `.anthill/backlog/workstreams.md`; numbers are allocated sequentially
  (highest number in any item dir or the `sequence` high-water mark, plus
  one) with an exclusive file create, so concurrent `new` calls never share
  a number and removed/pruned numbers are never reused. Files are
  `NNNN-<slug>.md`; the slug tail is fixed at creation.
- **Resolution.** Every `<id>` argument (`show`, `set`, `claim`, …,
  `session link --item`, `session list --item`, `escalation raise --item`)
  accepts the key case-insensitively (`ant-74`), the bare number (`74`), or
  a migrated item's `former-id`; output, JSON `id`, Log and CHANGELOG lines
  and the sessions ledger always carry the canonical key. Malformed input
  exits 2; unknown references exit 4. `list --sort id` and the rank
  tie-break compare numerically.
- **New verbs/flags.** `backlog renumber <id> [--to N]` (branch-merge
  collision repair; rewrites ledger and escalation references),
  `backlog migrate --key-prefix XXX`, `init --key-prefix XXX` (default:
  the first three letters of the root directory name; fills the template's
  `<PREFIX>` placeholder in place). `init` writes `schema: 3`.
- **Validation.** New rules `key-prefix-missing`, `key-prefix-invalid`,
  `filename-form`, `former-id-unique`; `id-unique` is keyed on the number
  across every directory. `validate`/`doctor` (and now `new`) refuse a tree
  holding items under an earlier schema until migrated (exit 6).
- **Migration.** `migrate` chains v2 → v3 after v1 → v2: items are
  numbered in `created-at` order, renamed in place, stamped with
  `former-id` and a Log line, `sequence` is written, `schema: 3` and
  `key-prefix` are stamped, and every sessions-ledger `item` and escalation
  `item:` naming an old id is rewritten; `--dry-run` lists
  `old-id → ANT-N` and the reference rewrites. Idempotent at schema 3.
- **TUI.** Backlog mode shows a title column after the key.
- `show --json` / `--fields` expose `former-id` when present.

Consumer action after upgrading: `anthill backlog migrate --key-prefix XXX`
(the flag is required until `workstreams.md` carries `key-prefix`), then
`anthill sync` for the skills. Prose, ledger records and escalations written
under the old slug ids keep resolving through `former-id`.

## 0.1.0 — 2026-11-17

- Embedded framework template re-vendored at anthill-fw `f10dbcf` (backlog v2 skills and templates; supervisor reporting/agenda hygiene). Consumer action: `anthill backlog migrate`, then `anthill sync`, then re-derive `.anthill/backlog/bindings.md` and `.anthill/supervisor/brief-template.md`.

### Changed — backlog schema 2 (breaking)

The backlog follows `docs/BACKLOG_V2_SPEC.md`.

- **Item schema.** New fields `summary`, `dispatch`
  (`proposed|approved|fast-tracked`), `reporter` (`user|supervisor|worker`),
  `created-at`, `triaged-at`, `claimed-by`, `session`, `delivered-at`,
  `closed-at`. `status` is `new|triaged|in-progress|validation|done|blocked|
  parked|discarded`; `disposition` is `auto|design|interactive|open`;
  `priority` gains `low`. `value-verdict` is dropped (its rationale lives in
  the body's `## Triage`). `ready` = triaged + dispatch approved/fast-tracked
  + disposition auto + a real verify; `active` = in-progress or validation.
- **Body sections.** New items get `## Description`, `## Acceptance`,
  `## Triage`, `## Evidence`, `## Log`; every transition appends a `## Log`
  line, `deliver` appends to `## Evidence`.
- **Lifecycle verbs.** `triage`, `deliver`, `block`/`unblock [--release]`,
  `release`, `park`/`unpark`, `fast-track`, `unapprove`; `approve` sets
  dispatch and takes several ids (no `--yes`); `claim` stamps `claimed-by`
  (`--by`, `ANTHILL_ACTOR`, role:session, OS user) and `session`
  (`--session`, `CLAUDE_CODE_SESSION_ID`); `close` takes
  `--done|--reject|--discard|--remove` (`--block` moved to `block`). Done
  items are archived in `backlog/done/`, discarded items in
  `backlog/discarded/`; `anthill backlog prune` purges `discarded/`.
- **`set`** accepts only the free fields; `status=` and `dispatch=` are
  refused (exit 3).
- **`new`** gains `--summary`, `--description`/`--description-file`,
  `--reporter`, and `--priority low`.
- **`list`** gains filters for every axis, `--search`, the `--active` and
  `--all` presets, `--sort rank|priority|age|updated|id`, `--reverse`,
  `--limit`, `--fields`. `next` and `claim --next` pick by rank.
- **`validate` / `doctor`** share one rule set and list every violation as
  `<id>: <rule>: <message>` (`--json`: a `violations` array). `--strict`
  promotes the change-type vocabulary warning to a violation.

**Consumer action:** after upgrading the CLI, run `anthill backlog migrate`
(preview with `--dry-run`). It rewrites every item to schema 2 in place,
idempotently, and stamps `schema: 2` into `backlog/workstreams.md`; until
then `validate` refuses the tree and points at `migrate`. Then run
`anthill backlog validate` and complete the triage fields it lists.

### Added — sessions ledger and the Now board

- **`anthill session link|touch|list|prune`** maintain the runtime-only
  ledger `.anthill/sessions/<session>[.<agent>].json` (untracked; the first
  write adds a `.gitignore`) correlating harness sessions with the items they
  work. `link --session --item [--agent --handle --role --transcript --cwd
  --verb]` creates or updates a record and stamps `last-seen` (an unknown
  item exits 4); `touch` bumps `last-seen`; `list [--item] [--active]`
  shows session, agent, handle, item, role, last-seen age, and transcript;
  `prune [--older-than <dur|Nd>] [--dry-run]` deletes records not seen
  within the threshold (default `7d`). Every verb honours `--json`.
- **`backlog claim` writes the ledger record itself** when a session is known
  (`--session` or `CLAUDE_CODE_SESSION_ID`), so correlation needs no hook;
  `deliver`, `close`, `block`, and `release` bump the caller's record for the
  item when one exists.
- **TUI Now mode** (`3`): a single-pane board of active items (id, summary,
  status, claimed-by, session, last-seen age, workstream) refreshed every 2 s,
  a block of `validation` items awaiting a controller, and ready / proposed /
  blocked counts. `enter` shows the item, `d` closes it as done, `j` rejects
  it with a reason, `r` releases it, `o` shows the transcript path.

## 0.0.10 — 2026-11-16

### Changed

- **Re-embed the framework template at upstream ref `dec42bb`.** The pinned
  `supervisor` skill's delegation gate judges whether work belongs on one
  worker by the information it shares (the same artifacts, one judgment over
  a shared set of items, or output chained to input), counts tasks by result
  rather than step, and rejects a missing `BATCH REASON` only when the brief
  shows no shared information. `.anthill/supervisor/brief-template.md` states
  the `BATCH REASON` format. `anthill sync` re-copies both files, plus the
  `dispatch` and `triage` skill cleanups at the same ref.

### Added

- **`tools/vendor.ps1`** re-vendors `internal/bootstrap/template/` from the
  sibling `anthill-fw` checkout (HEAD or `-Ref <sha>`) and pins `TemplateRef`;
  it refuses a commit not yet pushed to the framework's origin.

### Fixed

- **`tools/release.ps1` reads `CHANGELOG.md` as UTF-8.** Windows PowerShell
  read it as ANSI and re-encoded every non-ASCII character on each release;
  the corrupted dashes and symbols in earlier entries are restored.

## 0.0.9 — 2026-11-15

### Changed

- **Re-embed the framework template at upstream ref `40393e8`.** The pinned
  `supervisor` skill carries the role-split and distilled-context delegation
  rules and a 150k-token worker recycle threshold; `supervisor` and
  `rehydrate` make recycling the supervisor session user-initiated.
  `anthill sync` re-copies both skills.

## 0.0.8 — 2026-11-15

### Added

- **TUI: answer open escalations in place.** A free-text overlay in the
  Escalations mode records the answer on the selected open escalation.
- **TUI: word-wrapped detail pane.** Record content wraps to the pane width.

### Changed

- **Re-embed the framework template at upstream ref `ae961d6`.** The pinned
  template now carries the supervisor delegation gate: the `supervisor`
  skill's frontmatter registers a `PreToolUse` prompt hook on
  `Agent|SendMessage` that rejects briefs and messages handing a worker
  unrelated tasks, and `.anthill/supervisor/brief-template.md` names one
  task in `GOAL` and gains a `BATCH REASON` section. `anthill sync` re-copies
  both files.

## 0.0.7 — 2026-08-29

### Added

- **`anthill tui` — interactive full-screen browser** over the harness's
  durable state (Bubble Tea + Lip Gloss). Layout: mode tabs and `[key] action`
  hints in a top header, the selected record's frontmatter + body in a
  scrollable left content pane, the record list in a right nav pane, and a
  one-line status bar. `tab` switches pane focus; `↑↓` move; destructive
  actions are y/n-confirm-gated in the status line.
- **Switchable TUI modes.** The TUI is organised as top-level modes behind a
  registry seam (`[m]` / number keys to switch). Two ship now:
  - **Backlog** — browse items; `a` approve, `d` close done, `x` discard,
    `X` remove. Actions map 1:1 to the backlog verbs and reload the list in
    place, preserving selection.
  - **Escalations** — browse records; `a` apply, `x` close, `X` remove.
    Free-text answering/raising stays on the scriptable verbs for now.
  The mode seam is documented in `docs/CLI_INTERFACE_SPEC.md` §5; adding a
  mode is one struct plus one registry append.
- **`escalation close <id> ["reason"]` and `escalation remove <id>
  ["reason"]`.** An unanswered (stale) escalation can now be closed, and any
  record removed, without going through `answer`/`apply`. Both write a LOG.md
  audit line before deleting the record; the reason defaults to the record's
  question. No frontmatter schema change.

### Changed

- **Bare `anthill` opens the TUI.** With no subcommand, an interactive
  terminal inside an installation launches `anthill tui`; non-TTY invocations
  and invocations outside any `.anthill` root print help with exit 0.
  `--help`, `help`, `--version`, and unknown-command handling are unchanged.
- Backlog approve/close transitions and sweep ordering moved from the command
  layer into the `internal/backlog` domain package so the CLI and TUI share
  one transition path. Command output and exit codes are unchanged.

### Fixed

- **`backlog close` disposition flags no longer swallow the item id.**
  `--done`/`--discard`/`--remove`/`--block` were string flags requiring a
  value, so `close <id> --remove` failed and `close --remove <id>` misread
  the id as the reason. Dispositions are now pure boolean flags with the
  reason as an optional second positional (`close <id> --discard ["reason"]`,
  either argument order), with regression tests. Spec §3.7 updated to match.

## 0.0.6 — 2026-08-14

### Added

- **Re-embed the framework template at upstream ref `17a0ea2`.** The pinned
  template now carries:
  - the new `rehydrate` general-tier skill (supervisor session handoff via a
    task-board snapshot at `.anthill/supervisor/board.md`) — general-tier
    skill count is now **twelve**;
  - the rewritten `wake-up`, `supervisor`, and `dispatch-loop` skills
    (concision pass; yield-by-cause rule; no-destructive-orphan-recovery;
    a missing control flag reads as `run`) and the updated `autonomous`
    skill (branch discipline deferred to project config);
  - the updated `supervisor/brief-template.md` (spawner-injected reply
    handle, durable-state-before-signal) and `dispatch/README.md`;
  - the `.anthill/` template updates that shipped upstream alongside the
    project-owned change-type vocabulary (declared `change-types` /
    `never-auto-change-types` frontmatter in `workstreams.md`), previously
    missing from the vendored payload.

  Payload files are normalized to LF line endings.

## 0.0.5 — 2026-07-21

### Changed

- **`change-type` vocabulary is now project-owned, not a hardcoded enum.** The
  CLI no longer ships a fixed accepted set and no longer rejects an unknown
  `change-type` on write. A project declares its vocabulary in `workstreams.md`
  frontmatter (`change-types`); an item using a value outside the declared set
  is a **warning** at `validate`/`doctor` (a new advisory `change-type-vocab`
  check that never fails), never a hard violation. With no declared vocabulary,
  any `change-type` is accepted. The AUTO-forbidden subset moves to
  `never-auto-change-types` in the same frontmatter, so disposition-coherence is
  project-declared too. `validate` gains a `warnings` array in `--json`.
- **`sync` scope widened beyond skills.** In addition to the general-tier
  skills, `sync` now reconciles the **framework-invariant** non-skill files (the
  `.anthill/` reference READMEs, the supervisor brief template, and the `tools/`
  launchers) byte-identical to the embedded template. It also **creates any
  payload file absent from the install** (`created` in `--json`) — a
  non-destructive write that carries new upstream scaffold files and whole
  subtrees (e.g. a newly added `.anthill/` mechanism or required structural dir)
  to a sync-upgraded install without a re-scaffold. Existing project-derived
  config and runtime state are never overwritten; `.gitignore`, the disposable
  `CLAUDE.template.md` starter, and per-workstream files are excluded from
  creation. This closes the gap where new upstream scaffold content could only
  arrive via a re-scaffold.

### Added

- **Re-embed the framework template at upstream ref `8fa21a2`.** The pinned
  template now carries:
  - the new `sync` general-tier skill — general-tier skill count is now
    **eleven**;
  - the updated `dispatch-loop`, `supervisor`, and `wake-up` skills;
  - the new `.anthill/dispatch/` subtree (`README.md`, plus the seed-on-first-use
    runtime artifacts `control.md` and `ledger.md`) that the dispatcher tier
    (`dispatch-loop`) reads. `anthill scaffold` therefore writes eleven skills
    and the `.anthill/dispatch/` tree; `doctor`'s structure check requires the
    `.anthill/dispatch/` directory.

## 0.0.4 — 2026-07-20

### Changed

- **Retire the `autonomous` skill's adaptation-region handling in `doctor` and
  `sync`.** The general tier is now byte-identical to upstream with no
  exceptions. `doctor` Section A checks every installed `.claude/skills/*` file
  byte-for-byte — the previous carve-out that exempted the `autonomous`
  proceed-list and decisions-log path is gone. `sync` is a plain verbatim
  re-copy: a changed skill is overwritten, and the only conflict class is a
  skill with an unexpected local edit (reported and left unchanged at exit 3
  unless `--force`). There is no longer any per-skill merge or
  adaptation-conflict class.

### Added

- **Re-embed the framework template at upstream ref `3797138`.** The pinned
  template now carries:
  - the new `submit` general-tier skill — general-tier skill count is now
    **ten**;
  - the refactored `autonomous` skill, which loads its project inputs from
    `.anthill/autonomy.md` at invocation instead of holding in-place adaptation
    regions;
  - the new `.anthill/autonomy.md` placeholder in the scaffold tree.

  `anthill scaffold` therefore writes ten skills and the `autonomy.md`
  placeholder; `anthill doctor` reports `autonomy.md` as an un-derived
  `.anthill/` file until the consumer fills it in, like other config
  placeholders.

### Migration — existing installs

On the first `anthill sync` after this CLI adopts the new ref, an install's
locally-derived `autonomous` skill (its old proceed-list) reconciles against the
refactored upstream skill:

1. Move your proceed-list and decisions-log path out of the old
   `.claude/skills/autonomous/SKILL.md` into a new `.anthill/autonomy.md`
   (derive it from the scaffolded placeholder).
2. Run `anthill sync` to add the `submit` skill and re-copy the `autonomous`
   skill verbatim. If your install already reports as current, the skill shows
   as an unexpected local edit — re-run with `--force` to overwrite it.

This is a relocation of configuration, not data loss: the proceed-list now lives
in the specific tier where it is upgrade-safe.
