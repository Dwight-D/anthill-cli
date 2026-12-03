# Backlog v2 — task model, lifecycle, and CLI contract

Status: **ACCEPTED 2026-11-17** (decisions recorded in §10). This document is
the backlog contract that `anthill` (schema owner) enforces and the framework
skills (`submit`, `triage`, `expedite`, `dispatch`, `dispatch-receive`,
`dispatch-loop`, `escalate`, `supervisor`, `autonomous`, `rehydrate`) follow.
It supersedes `CLI_INTERFACE_SPEC.md` §3–4 for backlog verbs and schema. The
bootstrap contract (`anthill-fw/CLI_SPEC.md`) and the escalation record
contract (`CLI_INTERFACE_SPEC.md` §5) are unaffected.

Design goals, in the user's words: work goes through the item with an
accurate state; items are rich enough to differ from one another; the queue
is queryable along several independent axes (who filed it, has the user
approved or fast-tracked it, can an agent one-shot it, what is live right
now); every state change goes through the CLI so it is typed and stamped;
and the stamps are enough to build a "what is being worked on, by which
session" dashboard.

---

## 1. The item

One markdown file per item. YAML frontmatter is the typed record, owned and
written only by the CLI. The body is structured markdown with named sections;
humans and agents may edit the body freely, the CLI edits only the sections
it owns.

### 1.1 Frontmatter

| key | type | set by | meaning |
|---|---|---|---|
| `title` | string, required | submitter | One line. The id is the item's key (`ANT-74`, [`ITEM_KEYS_SPEC.md`](ITEM_KEYS_SPEC.md) §1), not the title; the filename's slug is the title slug at creation and stays fixed across title edits. |
| `former-id` | string | CLI on `migrate` | The pre-key slug id an item was filed under before the key scheme; accepted as a reference by every verb. Never set by `set`. |
| `summary` | string | submitter or triage | One or two sentences: what the change is. Shown in every list view. Required from `triaged` onward. |
| `value` | string, required | submitter | The pain it removes or the potential it unlocks. The triage currency. |
| `workstream` | enum (project dirs) | triage | Absent while in `intake/`; equals the containing directory afterwards. |
| `status` | enum §2 | CLI transitions | Where the item is in its lifecycle. |
| `stage` | enum §2.2 | `stage` verb | Where a task-loop run on an `in-progress` item currently is. Absent when no loop is running; cleared with the claim. Never set by `set`. |
| `dispatch` | `proposed` \| `approved` \| `fast-tracked` | user-gated verbs | The user's go/no-go, independent of status. `fast-tracked` = approved *and* pinned to the top of every queue. |
| `disposition` | `auto` \| `design` \| `interactive` \| `open` | triage (user may override) | How we expect to implement it — §3. |
| `priority` | `high` \| `normal` \| `low` | triage / user | Ordering within equal dispatch tier. Default `normal`. |
| `reporter` | `user` \| `supervisor` \| `worker` | submitter | Who filed it — §4. |
| `change-type` | project vocabulary (`workstreams.md`) | triage | What kind of change; out-of-vocabulary values warn. |
| `risk` | `additive` \| `reversible` \| `behavior-change` \| `subjective` | triage | Reversibility class. |
| `verify` | string | triage / refined by worker | Headless acceptance test, or `none`. Required for `disposition: auto`. |
| `research` | `none` \| `needed` \| a root-relative path | `plan` verb; `attach` (path) | Whether the item needs research before a spec: `none`, `needed`, or the path of existing research. Absent = undecided. |
| `spec` | `brief` \| `full` \| a root-relative path | `plan` verb; `attach` (path) | How the spec is produced: a 10-30 line `brief` spec, a `full` spec, or the path of an existing spec. Absent = undecided. |
| `test` | flow list of `none`, `build`, `manual`, `unit`, `http`, `unity-play`, `ui-flow` | `plan` verb | How the change is tested. Any of `unit`, `http`, `unity-play`, `ui-flow` is a tested mode. `none` appears only alone. Absent = undecided. |
| `source` | string | submitter | Free text: where it came up (a session, a doc, a conversation). |
| `hint` | string | submitter | Non-binding workstream hint; stripped when the item leaves `intake/`. |
| `note` | string | anyone via `set` | Free text. Carries no machine semantics. |
| `created-at` | RFC3339 UTC | CLI on `new` | |
| `triaged-at` | RFC3339 UTC | CLI on `triage` | |
| `claimed-at` | RFC3339 UTC | CLI on `claim` | Cleared on release. |
| `claimed-by` | string | CLI on `claim` | Handle of the claimant — §5. Cleared on release. |
| `session` | string | CLI on `claim` | Harness session id of the claimant, when known — §5. |
| `delivered-at` | RFC3339 UTC | CLI on `deliver` | |
| `closed-at` | RFC3339 UTC | CLI on `close` | |

`id`, `path`, `body`, and the derived booleans below are never serialised.

Derived:
- **ready** — `status == triaged && dispatch != proposed && disposition == auto && verify not in ("", "none")`. The only definition of "an agent may pick this up unattended".
- **active** — `status in (in-progress, validation)`.
- **needs-review** — `status in (validation, blocked)` or `stage in (research-review, spec-review, escalated)`: the item waits for a human.
- **review-reason** (string, listing field) — `escalated`, `research-review`, `spec-review`, `blocked` or `validation` for a needs-review item (`escalated` wins over `blocked`), else empty.
- **review-file** (string, listing field) — root-relative file to read: the resolved `research` slot path for `research-review`, the resolved `spec` slot path for `spec-review` (an attached document's own path), else the item file.

### 1.2 Body sections

The body is markdown under fixed `##` headings. Unknown headings are preserved
verbatim. The CLI creates the skeleton on `new` and appends to `## Plan`, `## Evidence`
and `## Log`; it never rewrites prose.

```
## Description
<full description: context, what to change, constraints, pointers. The
 self-contained brief a cold worker implements from.>

## Acceptance
<what "done" looks like, expanding `verify`; the evidence a controller will
 check.>

## Triage
<triage's reasoning: why this workstream / disposition / priority; the
 value verdict in prose.>

## Plan
<dated entries appended by `plan --plan-file`: `**<RFC3339 UTC>** - <actor>`
 then the planner's text (approach, files to read, validation, open
 questions).>

## Evidence
<appended by `deliver --evidence`: what was run, exit codes, artifacts.>

## Log
<one line per CLI transition, appended by the CLI:
 `- 2026-11-17T10:03:12Z claim by supervisor:worker-cli (session 2f1c…)`>
```

### 1.3 Layout

```
.anthill/backlog/
  workstreams.md          project vocabulary (frontmatter: schema: 5, key-prefix: ANT, …) + stream profiles
  bindings.md             how this project runs the mechanism
  CHANGELOG.md            one line per closed item
  sequence                highest item number ever allocated (one integer)
  intake/                 status new, no workstream
  <workstream>/           triaged … validation, blocked, parked
  done/                   status done; kept permanently (the project's history)
  discarded/              status discarded; kept until purged by hand
  work/                   task-loop work directories, work/<KEY>/ (§2.2); never a workstream, never holds items
```

Item files are named `NNNN-<slug>.md` inside those directories: the
zero-padded key number (`0074`) followed by the title slug. The id is the key
`<key-prefix>-N` (`ANT-74`); the number is allocated sequentially, never
reused, and parsed from the filename; the slug tail is fixed at creation. Every verb
accepts the key (case-insensitive), the bare number, or a former id. The
full contract — allocation, resolution, `renumber`, validation rules — is
[`ITEM_KEYS_SPEC.md`](ITEM_KEYS_SPEC.md) §1–§3.

`done/` is never pruned. `discarded/` is purged only by an explicit
`anthill backlog prune [--older-than <duration>] [--dry-run]`, which deletes
discarded items (default: all of them) and writes one CHANGELOG line per
deletion. `--remove` (filed in error) deletes immediately and never archives.

---

## 2. Lifecycle (`status`)

```
            triage                 claim              deliver            close --done
  new ─────────────► triaged ─────────► in-progress ─────► validation ─────────► done
                       ▲   ▲               │ ▲               │
                       │   │   block       │ │ release       │ close --reject
                       │   └───────────────┘ └───────────────┘ (back to in-progress)
                       │          blocked ──── unblock ───┘
                       └──── park / unpark ──── parked
  any ─── close --discard ───► discarded      any ─── close --remove ───► (file deleted)
```

| from | to | verb | effect |
|---|---|---|---|
| `new` | `triaged` | `triage <id> workstream=… …` | required triage fields present (§6.3); moves the file into the workstream dir; stamps `triaged-at` |
| any | `in-progress` | `claim` | stamps `claimed-at`, `claimed-by`, `session` (taking over any existing claim); clears `closed-at` |
| any | `validation` | `deliver --evidence "…"` | stamps `delivered-at`; fills `claimed-at`/`claimed-by` when empty; appends Evidence |
| any | `done` | `close --done ["…"]` | moves to `done/`; stamps `closed-at`; CHANGELOG line |
| any | `in-progress` | `close --reject "…"` | reason required; keeps the claim (filling `claimed-at`/`claimed-by` when empty); appends Log |
| any | `blocked` | `block "<reason>"` | reason appended to Log, `note` untouched; fills claim fields when empty |
| any | `in-progress` | `unblock` | keeps the claim (filling it when empty) |
| any | unclaimed | `unblock --release` | drops claim fields; status is `triaged` (workstream item) or `new` (intake item) |
| any | unclaimed | `release` | drops claim fields; status is `triaged` (workstream item) or `new` (intake item) |
| any | `parked` | `park "<reason>"` | drops claim fields |
| any | unclaimed | `unpark` | status is `triaged` (workstream item) or `new` (intake item) |
| any | `discarded` | `close --discard "…"` | moves to `discarded/`; stamps `closed-at`; CHANGELOG line |
| any | — | `close --remove "…"` | filed in error; file deleted; CHANGELOG line |

Rules:
- The status is a record of what is happening, not a gate. Every status verb
  succeeds from any current status and sets the status the verb means. No
  verb refuses because of the item's current status, its readiness
  (`dispatch`, `disposition`, `verify`), or who holds the claim: claiming an
  item that another handle holds takes it over, claiming a `new` item works
  and leaves the file in `intake/`, and closing or claiming an archived item
  moves the file out of (or into) `done/`/`discarded/` to match.
- Each verb writes every field it normally writes, filling from its own
  flags when an earlier step was skipped, and clears fields that no longer
  apply (`closed-at` when an item becomes live again; claim fields on
  `release`, `park`, `unpark`).
- When the jump is not the conventional one, the `## Log` line records it:
  `claim (from new)`, `deliver (from triaged)`, `close --done (from
  in-progress)`, `claim (taken over from <handle>)`. The conventional
  predecessors are `triaged` for `claim`, `in-progress` for `deliver`,
  `block` and `release`, `blocked` for `unblock`, `validation` for
  `close --done` and `--reject`, `parked` for `unpark`, and `new`/`triaged`
  for `park`.
- An intake item (no workstream) that is claimed, delivered or blocked stays
  in `intake/`; `validate` does not require the triaged field set of it.
- `--force` on `claim`, `deliver` and `close --done` is accepted and has no
  effect.
- Selection stays strict: `list --ready`, `next` and `claim --next` pick only
  `ready` items.
- `set status=…` is refused. Status moves only through the verbs above.
- `set dispatch=…` is refused. Dispatch moves only through `approve`,
  `fast-track`, `unapprove`.
- Workstream changes after triage go through `set workstream=…` (moves the
  file) as today.

### 2.1 `dispatch` is orthogonal

`dispatch` answers "has the user said go?"; `status` answers "where is it?".
A `new` item can be `fast-tracked` (the user wants it badly before triage
even looks); a `triaged` item can sit `proposed` for months. `approve` and
`fast-track` are user-gated: the `expedite` skill may call them only because
the user's invocation is the approval; no agent self-approves.

### 2.2 `stage` and the work directory

`stage` records where a task-loop run on a claimed item is. It is optional
and orthogonal to `status`: only the `stage` verb writes it, and `set
stage=…` is refused (exit 3). Values: `plan`, `research`, `research-review`,
`explore`, `spec`, `spec-review`, `implement`, `write-tests`, `run-tests`,
`deliver`, `escalated`.

How each verb treats `stage`:

| verb | `stage` |
|---|---|
| `claim`, `deliver`, `block`, `unblock` | unchanged |
| `close --reject` | unchanged |
| `unblock --release`, `release`, `park`, `unpark` | cleared, with the claim |
| `close --done`, `close --discard` | cleared |
| `close --remove` | file deleted |

Every path that drops the claim clears the stage in one place. `validate`
reports a stage on an item whose status is not `in-progress`, `blocked` or
`validation` (the warning `stage-coherence`; no verb refuses a status jump).

The work directory of an item is `.anthill/backlog/work/<KEY>/`, holding
slot files `<slot>.md` for the slots `instructions`, `requirements`,
`research`, `context`, `spec`, `api`, `tests`, `test-report`. A slot may
instead be an attachment: `<slot>.attach` holds one line, the path of an
existing document relative to the installation root (forward slashes). A slot
never has both. `work/.gitignore` contains `*`: work directories are runtime
state and are never committed. Status verbs never delete a work directory;
a slot is replaced by moving its file to `history/<slot>.<n>.md`.

---

## 3. `disposition` — how we expect to implement it

| value | meaning | consequence |
|---|---|---|
| `auto` | A properly described, bounded change an agent can one-shot from the item alone. | Eligible for unattended dispatch (`ready`) once approved. Must have a non-`none` `verify` and a change-type outside `never-auto-change-types`. |
| `design` | Needs a design session (spec, decisions, maybe a prototype) before anyone implements. | Not `ready`. The design session's output is a spec and a re-disposition to `auto` or `interactive`, or a split into several items. |
| `interactive` | Expected to be done in a live, iterative back-and-forth with the user. | Not `ready`. Surfaces in "pick a session topic" views. |
| `open` | A reminder of a problem worth solving; no clear approach yet. | Not `ready`; never dispatched; periodically revisited by triage. |

Triage sets it; the user may override with `set disposition=…`. Coherence is
validated: `auto` without a real `verify` or with a never-auto change-type is
a hard violation.

---

## 4. `reporter` — who filed it

`user`, `supervisor`, or `worker`. The CLI resolves it; a submitter passes
nothing. Precedence on `new`:

1. `--reporter <value>` flag — an explicit override.
2. `ANTHILL_TIER=subagent` → `worker`.
3. `ANTHILL_REPORTER` environment variable (set by launchers such as
   `tools/supervise.*`).
4. `ANTHILL_TIER=main` → the role the session marked for itself (below),
   else `user`.
5. Inference: `CLAUDECODE` set in the environment → `worker`; otherwise
   `user`.

`ANTHILL_TIER` names which part of a harness session ran a command: `main`
(the session's main loop) or `subagent` (a subagent or in-process teammate).
A session's main loop and its subagents share one environment, so the tier is
never ambient: a harness hook that observed the tool call sets it on the CLI
commands the hook itself runs (§8.2). Step 2 precedes step 3 because a
launcher's `ANTHILL_REPORTER` is inherited by the session's subagents.

**Role mark.** A harness session marks its own role once:
`anthill session role supervisor` (the `supervisor` skill does this on
entry, from the main loop). A subagent never marks: it shares its parent's
session id, so its mark would relabel the parent. A worker launched as its
own process gets `ANTHILL_REPORTER=worker` from its launcher. The mark is the file `.anthill/sessions/roles/<session-id>` (untracked), keyed by
`--session`, else `CLAUDE_CODE_SESSION_ID`. `anthill session role --clear`
removes it; `anthill session role` with no argument prints the reporter a
filing would record from the current environment. The mark applies only
with `ANTHILL_TIER=main`: without a tier the CLI cannot tell the marked
session's main loop from its subagents.

**Re-resolution.** `anthill backlog reporter <id> [--reporter <value>]`
resolves the reporter again by the precedence above and records it on an
item still `new` (exit 6 otherwise), appending a `reporter: <old> → <new>`
Log line when it changes. The harness hook runs it after each `backlog new`
that carried no `--reporter`, with `ANTHILL_TIER` set, so the item ends up
with the tier's reporter although `new` itself ran without one.

Without a harness hook, an item filed inside a Claude Code session records
`worker` unless the flag or `ANTHILL_REPORTER` says otherwise.

A filing is an **agent filing** when `CLAUDECODE` is set in the environment
(the command runs inside a Claude Code session, whatever reporter it passes)
or the resolved reporter is `supervisor` or `worker`. An agent filing must
carry a description (§6.1).

---

## 5. Claimant identity and session correlation

On `claim` the CLI records:

- `claimed-by` — `--by <handle>` if given; else `ANTHILL_ACTOR` env; else
  `<reporter-style role>:<CLAUDE_CODE_SESSION_ID prefix>`; else the OS user
  name.
- `session` — `--session <id>` if given; else `CLAUDE_CODE_SESSION_ID` from
  the environment (Claude Code exports it into every tool subprocess,
  verified 2026-11-17); else empty.

Subagents spawned inside a session (the supervisor's workers, a dispatcher's
workers) run with the **parent's** session id and a distinct agent id; the
agent id is not in the environment. So for a worker, `session` identifies the
controlling session and `claimed-by` (the agent name the brief assigns)
identifies the worker inside it. That pair is the correlation key.

Everything else about a session lives outside the item, in a runtime-only
ledger the CLI owns:

```
.anthill/sessions/<session-id>[.<agent-id>].json      (untracked)
{ "session": "…", "agent": "<agent id or empty>", "handle": "cli-worker",
  "item": "<id>", "role": "worker", "transcript": "<path>", "cwd": "…",
  "started": "…", "last-seen": "…", "verb": "<last backlog verb, optional>" }
```

Written by `anthill session link` and refreshed by `anthill session touch`,
both called from the Claude Code side (§8.2), never by the skills. The
backlog verbs keep the ledger current without any hook: `claim` creates or
updates the record of its session (`--session`, else
`CLAUDE_CODE_SESSION_ID`) with the item, `claimed-by` as handle, and the
reporter-style role; `deliver`, `close`, `block`, and `release` bump
`last-seen` (and `verb`) on the records of the caller's session
(`CLAUDE_CODE_SESSION_ID`, else the item's `session`) that name the item, and
write nothing when none exists. A ledger failure never fails the backlog verb.

Session verbs:

```
anthill session link --session <id> [--agent <id>] --item <id> [--handle h]
                     [--role user|supervisor|worker] [--transcript p] [--cwd d]
                     [--verb claim|deliver|close|block|release]
anthill session touch --session <id> [--agent <id>]
anthill session list [--item <id>] [--active]
anthill session prune [--older-than <dur|Nd>] [--dry-run]
```

`link` creates the record (stamping `started`) or updates it, overwriting
only the fields given, and always stamps `last-seen`; an `--item` that does
not exist exits 4. Session and agent ids are limited to letters, digits, `-`
and `_` (they form the filename). `touch` on a missing record exits 4.
`list --active` keeps records whose item is active (in-progress or
validation). `prune` deletes records whose liveness (below) is older than
`--older-than`, default `7d`. Transcript
locations, verified 2026-11-17: a session's transcript is
`~/.claude/projects/<cwd-slug>/<session_id>.jsonl`; its subagents' are
`<session_id>/subagents/agent-<agentId>.jsonl` next to it, with a
`.meta.json` carrying the agent's name. A dashboard therefore needs only the
session id to enumerate every transcript that touched an item, and the
handle to pick the right one. Liveness = `last-seen` age, with the transcript
file's mtime as a fallback.

---

## 6. CLI surface

Every verb: `--json` structured output, exit codes 0 ok · 1 internal ·
2 usage · 3 validation · 4 not-found · 5 conflict · 6 precondition.

### 6.1 Intake

```
anthill backlog new --title "…" --value "…" --description "…"|--description-file <path|-> [--summary "…"]
                    [--source "…"] [--hint <ws>] [--reporter user|supervisor|worker] [--priority …]
```
The description is the text under `## Description`: what the submitter
observed, written for a reader with no access to the submitter's session —
what they were doing, what happened (the exact command, error text or
output), what they expected, and where (files, item keys, how to trigger it
again); for an idea, the situation that prompted it and what it would change.
`--description-file -` reads it from stdin. An agent filing (§4) without a
non-blank description exits 2 with a message listing those points; a human
filing may omit it. `validate` reports an untriaged item with an empty
`## Description` as the warning `description-missing`.


Allocates the next key (`ANT-74`, [`ITEM_KEYS_SPEC.md`](ITEM_KEYS_SPEC.md)
§2.2) and creates `intake/NNNN-<slug>.md` with `status: new`,
`dispatch: proposed`, `created-at`, the body skeleton, and the reporter per
§4. Prints the key. Every `<id>` argument below accepts the key
(case-insensitive), the bare number, or a former id; output always carries
the canonical key.

### 6.2 Reading

```
anthill backlog show <id>                       full record + body
anthill backlog list [filters] [--sort …] [--limit n] [--fields a,b,c]
anthill backlog next [--workstream ws]          highest-ranked ready item
```

Filters, all repeatable and AND-ed: `--status`, `--stage`, `--dispatch`, `--disposition`,
`--reporter`, `--priority`, `--workstream`, `--change-type`, `--risk`,
`--claimed-by`, `--session`, `--stage`, `--search <substring over title/summary/value>`.
Presets: `--ready` (derived), `--active` (in-progress + validation),
`--review` (needs-review items; default columns `id,review-reason,review-file,title`),
`--untriaged` (status new), `--all` (also walk `done/` and `discarded/`,
which the default listing skips).

Sort keys: `rank` (default: fast-tracked → priority → workstream sweep-order
→ oldest first), `priority`, `age`, `updated`, `id`; `--reverse`.

Examples the design must satisfy:
```
anthill backlog list --ready                               agent-implementable, best first
anthill backlog list --reporter user --dispatch fast-tracked
anthill backlog list --active --fields id,summary,claimed-by,session,claimed-at
anthill backlog list --disposition interactive --dispatch approved   topics for a live session
anthill backlog list --disposition design --sort priority            design sessions to schedule
```

### 6.3 Triage

```
anthill backlog triage <id> workstream=<ws> change-type=… risk=… verify="…" disposition=… [priority=…] [summary="…"]
```
One atomic transition `new → triaged`: validates the full triaged field set,
moves the file, strips `hint`, stamps `triaged-at`, appends Log. Triage
reasoning goes in the `## Triage` body section (the skill writes it before
calling the verb, or passes `--triage-note "…"`). Refusing an item at triage
is `close --discard`; deferring is `park`.

### 6.4 Approval (user-gated)

```
anthill backlog approve <id>…        dispatch → approved
anthill backlog fast-track <id>…     dispatch → fast-tracked
anthill backlog unapprove <id>…      dispatch → proposed
```
Multiple ids per call. No `--yes` ceremony: the verb is the gate.

### 6.5 Working

```
anthill backlog claim <id>|--next [--workstream ws] [--by h] [--session s] [--force]   # --force: accepted, no effect
anthill backlog deliver <id> --evidence "…" [--evidence-file f] [--force]
anthill backlog block <id> "<reason>"
anthill backlog unblock <id> [--release]
anthill backlog release <id>
anthill backlog park <id> "<reason>" / unpark <id>
anthill backlog close <id> --done ["…"] | --reject "…" | --discard "…" | --remove "…"
anthill backlog stage <id> <stage> [--by h]   # any status, any claimant
anthill backlog stage <id> --clear [--by h]
anthill backlog plan <id> [--research none|needed] [--spec brief|full] [--test <mode>[,<mode>...]]
                          [--plan-file <path>] [--acceptance-file <path>]
                          [--clear research|spec|test]... [--force] [--by h] [--json]
anthill backlog attach <id> <slot> <path> [--replace]    # slots: instructions requirements research context spec
anthill backlog attach <id> <slot> --detach
anthill backlog work <id> [--init] [--clear <slot>]… [--json]
anthill backlog work <id> --start [--placement current|branch|worktree] [--branch <name>]
                          [--checkout <dir>] [--worktree <path>] --json
anthill backlog set <id> key=value …    free fields only: title summary value source hint
                                         note priority disposition change-type risk verify
                                         workstream (moves file)
                                         --acceptance <text> | --acceptance-file <path|->
                                           replaces the ## Acceptance body (combinable; both or empty: exit 3)
```

`stage` sets or clears the stage (§2.2) and creates the work directory. An
unknown stage exits 3; it succeeds from any status and whoever holds the
claim. Setting the current value is a no-op (exit 0, no Log line). Otherwise it appends the Log line `stage <value>
by <actor>` (`stage cleared by <actor>`).

`plan` records the item's plan. At least one field flag, `--plan-file`,
`--acceptance-file` or `--clear` is required (exit 3). `--research`, `--spec`
and `--test` accept only the keywords and modes of section 1.1 (exit 3); paths are
written by `attach`. Fields are fill-only: a field that holds a different
value is refused with exit 5 naming the field and its value, nothing is
written (the call is atomic), the same value is a no-op, `--force`
overwrites. `--clear <field>` (repeatable) empties a field.
`--plan-file` appends the file's trimmed content as one entry to `## Plan`
(an empty file is exit 3). `--acceptance-file` writes `## Acceptance` only
when that section is empty; otherwise exit 5, also under `--force`. One Log
line lists the change: `plan research=none spec=brief test=unit,http by
<actor>` (a cleared field shows as `research=`; `note` marks an appended plan
entry, `acceptance` a drafted acceptance); a call that changes nothing logs
nothing. It succeeds from any status and whoever holds the claim. `set
research=...`, `spec=...` and `test=...` are refused (exit 3) and name `plan`.

`attach` points an attachable slot at a document: `<path>` (relative to the
CWD) must be an existing regular file inside the installation root (exit 4
when missing, 3 when outside) and is stored root-relative. A present
`<slot>.md` exits 5 unless `--replace`, which moves it to `history/` first;
an existing `<slot>.attach` is overwritten. `api`, `tests` and `test-report`
are not attachable (exit 3). `--detach` removes the attachment (exit 4 when
absent). It succeeds from any status and whoever holds the claim. Logs `attach
<slot> <path>` (`detach <slot>`). For `spec` and `research` the path is stored
in the item's field of the same name (overwriting a keyword or earlier path)
and `--detach` empties the field (exit 4 when it holds no path); `instructions`,
`requirements` and `context` use `<slot>.attach` pointer files in the work
directory.

`work` reports the work directory and is read-only by default (a terminal
item still reads). `--init` creates the directory and `work/.gitignore`.
`--clear <slot>` (repeatable) moves the slot's `.md` and `.attach` to
`history/<slot>.<n>.md` (`<n>` the next free integer) and logs `work --clear
<slot>`; it succeeds from any status. Unknown item or slot: exit 4 / 3. `--json`:

```json
{
  "id": "ANT-11", "status": "in-progress", "stage": "spec-review",
  "claimed-by": "task-loop:ANT-11", "verify": "go test ./...",
  "dir": ".anthill/backlog/work/ANT-11", "root": "/abs/installation/root", "exists": true,
  "slots": {
    "instructions": { "filled": true,  "kind": "file",     "path": ".anthill/backlog/work/ANT-11/instructions.md", "abs-path": "/abs/installation/root/.anthill/backlog/work/ANT-11/instructions.md" },
    "spec":         { "filled": true,  "kind": "attached", "path": "docs/specs/spec-task-loop.md" },
    "test-report":  { "filled": false, "kind": "empty",    "path": "", "result": "none" }
  },
  "problems": []
}
```

(shown abridged: every slot key is always present, in canonical order.)
The object also carries `"plan": { "research": "", "spec": "docs/x.md", "test": ["unit"] }`
(`""` / `[]` when undecided) and `"acceptance": true` when `## Acceptance`
holds non-whitespace text, and `"acceptanceLines": [...]`: one string per
top-level list item of `## Acceptance` (`-`, `*` or `N.` at column 0; marker
stripped, tags kept, indented continuation lines joined by one space, other
text dropped). A section without list items gives one entry holding its whole
text; an empty section gives `[]`. `work --start --json` carries it too.
`kind` is `empty`, `file`, `attached`, `broken` (attachment target missing;
`filled: false`) or `conflict` (both `.md` and an attachment: a pointer file, or for
`spec` / `research` a path in the item field; `filled: false`);
each `broken` or `conflict` slot adds a line to `problems`. A `.md` of zero
bytes or whitespace only is `empty`. `test-report.result` is the first
`Result: pass|fail|error` line of the report, `unknown` when the slot is
filled but has none, `none` when empty. `stage`, `claimed-by` and `verify`
are empty strings when unset. `path` and `dir` are root-relative with forward slashes. `root` is the
absolute installation root and `abs-path` the absolute path of a filled
slot (native separators; omitted for an empty slot).
Human output is one line per slot (`<slot> <kind> <path>`) then `stage`.

`work <id> --start --json` is the task loop's preflight. In order it creates
the work directory, records the claimant found, claims the item as
`task-loop:<KEY>` (unless it is already `in-progress` under that handle),
verifies the placement, reads the bindings, and prints the `work --json`
object with a `start` key; it writes no `stage`. `--start` requires `--json`
(exit 3) and takes no `--init` / `--clear`. Exit 4 when the item does not exist;
placement and bindings problems are data, exit 0.

```json
"start": {
  "claimed": true, "claimed-by-before": "supervisor:worker-cli",
  "placement": { "mode": "branch", "ok": true, "reason": "",
                 "branch": "task-loop-ANT-51", "checkout": "E:/proj/anthill-cli", "repo": "" },
  "bindings":  { "exists": true, "recipes": ["unit"],
                 "path-bound": [ { "section": "recipe:unity-play", "value": "the Editor at E:/game" } ] }
}
```

Placement (read-only git, run in `--checkout` else the working directory):
without `--placement` the object is `{ "mode": "", "ok": true }` with empty
strings; `current` reports the current branch; `branch` (needs `--branch`) is
`ok` when the current branch equals the name, else `reason` is `placement
mismatch: expected <name>, found <current or (detached)>`; `worktree` (needs
`--branch` and `--worktree`) is `ok` when the path is the toplevel of its
repository, on the named branch, and a linked worktree (`repo` is the first
`worktree` line of `git worktree list --porcelain`). Mismatch reasons:
`placement mismatch: expected worktree <path> on <name>, found <toplevel or git
error> on <current>` and `placement mismatch: <path> is the main checkout, not a
linked worktree`. A git command that cannot run gives `ok` false and
`placement: <git error>`. A missing required flag is exit 3.

Bindings (`.anthill/task-loop/bindings.md`): `exists`; `recipes` lists every
tested mode with a `### <mode>` heading under `## Test recipes`; `path-bound`
lists every line starting (after an optional list marker) with `Path-bound:`,
`section` being `build-gate` (under `## Build gate`), `test-compile-gate`
(under `## Test compile gate`) or `recipe:<mode>`, `value` the rest of the line.

### 6.6 Health and migration

```
anthill backlog validate [--strict]     per-item violations, rule names, ids
anthill doctor                           same rules, same listing (never a bare count)
anthill backlog migrate [--dry-run] [--key-prefix XXX]   v1 → v2 (§9) then v2 → v3 (keys), then v3 → v4 (stage), v4 → v5 (plan), idempotent
anthill backlog renumber <id> [--to N]   move an item to another key number (ITEM_KEYS_SPEC.md §3.3)
anthill backlog prune [--older-than d] [--dry-run]   purge discarded/ (manual, never automatic)
anthill session link|touch|list|prune    §5
anthill session role [role] [--clear]    mark or print the session's role (§4)
anthill backlog reporter <id>            re-resolve an untriaged item's reporter (§4)
```

`validate` and `doctor` apply the key rules of
[`ITEM_KEYS_SPEC.md`](ITEM_KEYS_SPEC.md) §3.3 as well: `key-prefix-missing`,
`key-prefix-invalid`, `filename-form`, `id-unique` (by number across every
directory), `former-id-unique`. Task-loop rules: the warning `stage-coherence` (a stage on an item
that is not `in-progress`, `blocked` or `validation`), `plan-value` (a `research` / `spec` keyword outside section 1.1, a `test` entry outside
the modes, a duplicate, or `none` with company), `slot-conflict` (a slot
with both `.md` and an attachment), `attach-target` (an attachment, or a
`spec` / `research` path, whose target is missing) and the warning `work-orphan` (a `work/<dir>` that resolves to no
item). Intake rule: the warning `description-missing` (a `new` item with no
text under `## Description`). The `work/` directory is never a workstream and never reported as a
stray file. A tree whose `workstreams.md` is not stamped `schema: 5` while it
holds items is refused (exit 6) until migrated; a tree stamped with a schema
newer than the CLI's is refused by every verb, `migrate` included (exit 6,
`upgrade anthill`).

---

## 7. How the skills use it

Only the deltas that matter for the contract; each skill's own text carries
the full procedure.

- **submit** — `new` with `--reporter` per tier and a `--summary` when the
  submitter can give one. Still deliberately dumb: title + value is enough.
- **triage** — writes `## Description` (expanding the submitter's words into a
  cold-worker brief when it can), `## Acceptance`, `## Triage`, then one
  `triage` call. `disposition` is the key judgment: `auto` only when the
  description alone would let a fresh worker finish and `verify` is real.
- **expedite** — `fast-track` (not `approved` + a note token). The user's
  invocation is the gate.
- **dispatch / dispatch-loop** (sender) — `claim --next --by dispatcher:<name>`
  → brief carries the id and `show` output → worker `deliver`s → sender
  verifies `## Evidence` against `## Acceptance` and `verify` → `close --done`
  or `close --reject`. Senders still own `close`, `block`, `release`.
- **dispatch-receive** (worker) — may call `deliver` (and `block` for a hard
  stop) on *its own item only*; never `claim`, `close`, `approve`, `set`.
- **supervisor** — brief template gains an `ITEM` section: the backlog id the
  task implements, or `none` with a one-line reason; the spawning step says
  "file one if the work will outlive this session". The brief instructs the
  worker to `claim <id> --by <agent-name>` on pickup and `deliver` on finish;
  the supervisor closes after verifying evidence. The task board row carries
  the id. `rehydrate` snapshots the id per row so a cold successor can
  `list --active` and rebuild.
- **autonomous** — the generic worker contract gains: "if the brief names an
  item, `claim` it before the first edit and `deliver` before reporting".
- **escalate** — `block` with the escalation file in the reason; apply =
  `unblock`.

The invariant becomes: **controllers own close, approve, and release; a
worker may only advance the item it holds (`claim` on pickup when the brief
hands it one, `deliver`, `block`).** The CLI does not enforce it: the
skills and briefs carry the convention, and the status verbs record whatever
happened.

---

## 8. Dashboard

### 8.1 TUI "Now" mode (`anthill` → mode 3)

Single-pane board polled every 2 s (`tea.Tick` → reload): one row per
active item — id · summary · status · claimed-by · session (first 8 chars) ·
last-seen age · workstream (items stopped at a review gate or escalated are not
running rows); a "Needs review" block with one row per `NeedsReview` item (key ·
summary · reason · review file; validation rows add claimant and delivery age);
a footer with counts (ready / proposed / blocked). The age comes
from the item's ledger record (the one of the item's `session` first, then
the most recently seen): `last-seen`, else the recorded transcript's mtime,
else `-`. Actions: `enter` shows the item full-width (`esc` returns),
`d` close --done (confirm), `j` close --reject (input), `r` release
(confirm), `o` prints the recorded transcript path in the status line. In
this mode `r` and `j` are the actions above, not refresh and move-down (the
board refreshes itself; the arrow keys move).

### 8.2 Claude Code plugin surface (`anthill-claude`)

`anthill-claude` is today a per-user plugin with one hooks module and no
classic hooks. Two mechanisms, which can coexist in its `hooks/hooks.json`:

- **Classic PostToolUse hook** (works in every mode, including `-p` and
  non-mod consumers): matcher `Bash` (and a `PowerShell` twin on Windows)
  with `"if": "Bash(anthill backlog *)"`; stdin gives `session_id`,
  `transcript_path`, `cwd`, `tool_input.command`, `tool_response.stdout`.
  The script parses the verb and id from the command and runs
  `anthill session link --session … --transcript … --cwd … --item … --verb …`.
  The payload also carries `agent_id` when a subagent or in-process
  teammate made the call, so the script passes `--agent` in that case. It
  runs every CLI command with `ANTHILL_TIER` set (`subagent` with an
  `agent_id`, else `main`) and `CLAUDE_CODE_SESSION_ID` set to the payload's
  session, and passes no `--role`: the CLI resolves it (§4). After a
  `backlog new` without `--reporter` it runs `anthill backlog reporter <key>`
  for each key the command printed. `CLAUDE_CODE_CHILD_SESSION` is set in
  every hook command and says nothing about the tier.
- **Mod `tool.call` handler** in `register.tsx`: sees `e.agentId` (set for
  subagents, undefined for the main session) and the same tool args, so it
  can key the ledger on `(session_id, agent_id)`, and it can render a
  `Pane` beside the chat showing `anthill backlog list --active --json` +
  `anthill session list --json`, refreshed on `turn.complete`.

Proposal: ship the classic hook first (correlation for everyone, including
headless dispatchers), add the mod pane second (richer, in-session). Both
call the same CLI verb so the ledger has one writer.

---

## 9. Migration (v1 → v2 → v3 → v4 → v5)

This is the one section allowed to speak in terms of the previous designs.

`anthill backlog migrate` runs four idempotent passes and stamps `schema: 5`
(plus `key-prefix`) into `workstreams.md` frontmatter so `validate` knows
which rules apply. The second pass, v2 → v3, keys every item still filed as
`<slug>.md`: numbers in `created-at` order, renames to `NNNN-<slug>.md`,
records `former-id`, writes `sequence`, and rewrites the sessions ledger and
escalation records that name the old id —
[`ITEM_KEYS_SPEC.md`](ITEM_KEYS_SPEC.md) §3.5. The first pass, v1 → v2,
maps the fields. The third pass, v3 → v4, adds the optional `stage` field
and the reserved `work/` directory: it changes no item file and refuses
(exit 6, before any change) a tree whose `work/` holds `*.md` files directly,
a workstream named `work`, which must be renamed first (`set <id>
workstream=…` per item). The fourth pass, v4 → v5, adds the optional plan
fields `research`, `spec` and `test` and the `## Plan` section, and stores the
`spec` and `research` attachments in the item's fields: every
`work/<KEY>/spec.attach` and `research.attach` whose item exists is written
into the item's `spec` / `research` field and the pointer file deleted (Log
line `migrate schema 4 → 5`). A CLI on schema 4 treats a schema-5 tree as needing
migration, and its `migrate` would re-stamp `schema: 4`: never run an older
CLI's `migrate` on a migrated tree.

| v1 | v2 |
|---|---|
| `status: idea` in `intake/` | `status: new` |
| `status: idea` in a workstream dir | `status: triaged` |
| `status: approved` | `status: triaged`, `dispatch: approved` |
| `note` beginning with `expedited` | `dispatch: fast-tracked`; token removed from note |
| `status: in-progress` / `blocked` / `parked` | unchanged status; `dispatch: approved` |
| `status: done` (never stored in practice) | moved to `done/` |
| `disposition: AUTO` | `auto` |
| `disposition: REVIEW` | `auto` if `verify` is real and change-type is not never-auto, else `design` |
| `disposition: DISCARD` | `open`, `dispatch: proposed` (nothing is deleted by migration) |
| `value-verdict: X — why` | removed from frontmatter; `why` appended to `## Triage` |
| `note: needs-spec` qualifier | `disposition: design`; token removed |
| `priority` absent | `normal` |
| `reporter` absent | `user` (overridable with `--default-reporter`) |
| `created-at` absent | file's git first-commit date if available, else the migration time |
| empty body | the §1.2 skeleton, `## Description` seeded with `value` |

Consumer action after upgrading the CLI: run `anthill backlog migrate
[--key-prefix XXX]` (the flag is required when `workstreams.md` carries no
`key-prefix`), then `anthill sync` for the skills, then re-derive
`bindings.md` from the new template (`sync` never touches `.anthill/`).

---

## 10. Decisions (recorded 2026-11-17, user)

- **D1** Done items are archived permanently in `done/`; discarded items go
  to `discarded/` and are purged only by a manual `prune`. `--remove` deletes.
- **D2** Status set: `new · triaged · in-progress · validation · done ·
  blocked · parked · discarded`.
- **D3** Disposition: `auto · design · interactive · open`.
- **D4** `value-verdict` is dropped; its rationale lives in `## Triage`.
- **D5** Reporter: `user · supervisor · worker` with the §4 inference.
- **D6** Priority: `high · normal · low`.
- **D7** Verbs as named in §6.
- **D8** Workers may `claim` (when the brief hands them an id), `deliver`,
  and `block` their own item; controllers keep `close`, `approve`, `release`.
- **D9** Phasing per §11; the CLI phase ships as 0.1.0.
- **D10** Classic PostToolUse hook first, mod pane second, both feeding
  `anthill session link`.

---

## 11. Phasing

1. **CLI 0.1.0** (`anthill-cli`, one branch): schema + enums + transitions +
   Log/Evidence sections + `triage`/`deliver`/`block`/`release`/`park`/
   `fast-track`/`unapprove`/`migrate` + list filters/sort + `validate`/`doctor`
   per-item listing + `claimed-by`/`session` stamping. Tests: e2e per verb,
   transition table, migrate fixtures from this installation's and
   battlehounds' real items. Update `CLI_INTERFACE_SPEC.md` to v2.
2. **Framework** (`anthill-fw`, one branch): skills per §7, templates
   (`bindings.md`, `README.md`, `workstreams.md`, `brief-template.md`,
   `supervisor/bindings.md`, `dispatch/ledger.md`, `escalations/README.md`),
   `INSTALLATION.md` step 6, `CLAUDE.template.md` + fw `CLAUDE.md` invariant
   wording, `CHANGELOG.md` with the consumer action. Then re-vendor into the
   CLI (user-gated ref bump) and `anthill sync` this installation; migrate
   its items.
3. **Sessions + TUI Now mode** (`anthill-cli` 0.2.0): `session` verbs, hook
   script shipped under `tools/hooks/`, Now mode.
4. **Plugin panel** (`anthill-claude`): hook registration + panel.
