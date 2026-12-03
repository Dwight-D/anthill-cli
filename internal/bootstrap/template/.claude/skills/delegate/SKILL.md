---
name: delegate
description: Hand ONE backlog item's build work to the task loop — the
  `anthill-claude:task-loop` workflow — and handle its outcome. Use from the
  main session (supervisor or interactive) whenever an item is to be
  researched, specified or built by agents. Requires the anthill-claude
  plugin.
---

# Delegate an item to the task loop

The task loop is a workflow that carries one backlog item through explore,
plan, research, spec, implement, write-tests, run-tests and delivery, one
fresh single-role agent per step, with state in the item's work directory
`.anthill/backlog/work/<KEY>/`.

**Who and where.** The main session only: the Workflow tool does not exist in
subagents. The invoking session is the run's controller. Invoking `delegate`
for an item is the authorization to launch the workflow for it.

**The plan lives on the item.** An item carries three plan fields in its
frontmatter: `research` (`none`, `needed` or a path to existing research),
`spec` (`brief`, `full` or a path to an existing spec) and `test` (a list of
test modes: `none`, `build`, `manual`, `unit`, `http`, `unity-play`,
`ui-flow`), plus a `## Plan` body section holding the planner's reasoning. A
field that holds a value is a decision the loop obeys. An empty field is
undecided: the loop's lead decides it once, after explore, writes it to the
item, and the loop then obeys it. No launch argument carries a route decision.

## 1. Preconditions on the item

The CLI accepts the loop's claim on an item in any status, and the claim takes
over any held claim; it needs no `--force`. These checks are the controller's:

- The item exists; any status, triaged or not, and its `## Description` says
  what to change. A description that does not is completed first (triage, or
  the user's word); the loop's lead returns `blocked` on it.
- No live worker holds it: `claimed-by` is empty, `task-loop:<KEY>` (a
  relaunch), or a handle whose session is dead (`anthill session list --item
  <KEY>`). Taking over a live worker's item needs the user's say-so.
- Ready, or the user's mission is the greenlight for it.
- An item in `validation` is relaunched only after `close --reject`; one in
  `done` only on the user's word.
- `.anthill/task-loop/bindings.md` exists and is filled (no template
  placeholders or quote block left). A project without it derives it first, in
  the task-loop bindings step of `INSTALLATION.md` (Step 3, derivation
  session); an unfilled template blocks the run.

## 2. Plan what the session knows

The controller sets every plan field it can decide from its own context with
`anthill backlog plan <KEY> …`, writes `## Acceptance` when the session
settled it, and leaves the rest undecided for the loop's lead:

| Situation | Controller sets |
|---|---|
| A spec exists in the project | `anthill backlog attach <KEY> spec <path>` |
| Requirements settled, design not | `anthill backlog plan <KEY> --spec full`, and `requirements.md` in the work directory |
| Open questions to answer first | `anthill backlog plan <KEY> --research needed`, the questions under `Open questions:` in the `--plan-file` entry |
| A small change with settled intent | `anthill backlog plan <KEY> --research none --spec brief` |
| Testing decided with the user | `anthill backlog plan <KEY> --test <mode>[,<mode>…]` |

- An existing investigation: `anthill backlog attach <KEY> research <path>`;
  an existing context document: `anthill backlog attach <KEY> context <path>`.
- A one-paragraph steer: write `instructions.md` in the work directory; every
  role reads it when its slot is filled.
- A lean spec-writer reads project skills as documents: name each one to read
  in `requirements.md` or `instructions.md`.
- `plan` fills undecided fields only; a field that already holds a different
  value is refused (exit 5). `--plan-file <path>` appends a dated entry to
  `## Plan` (the labelled lines `Approach:`, `Look at:`, `Validation:`,
  `Open questions:`). `--acceptance-file <path>` writes `## Acceptance` when
  that section is empty. A top-level list item that starts `[controller]` or `[user]` is not the task loop's to check: the run records it `pending` with that owner (`controller` or `user`). Write one observable outcome per top-level item. Tag a line the run cannot perform itself (a release, a live-service check, a user's judgment); leave the rest untagged.
- A `verify` that names a test goes with a `test` that includes a tested mode
  (`unit`, `http`, `unity-play` or `ui-flow`).

`{ key }` alone is a complete launch: with every field undecided the lead
plans the item after explore.

## 3. Start

Run `anthill backlog work <KEY> --start [placement flags] --json`. It
claims the item as `task-loop:<KEY>`, creates the work directory, verifies the
placement, reads the bindings and prints the item's state as JSON, with a
`start` object. The placement flags are `--placement current|branch|worktree`,
`--branch <name>`, `--checkout <dir>` and `--worktree <path>`. A placement
whose `start.placement.ok` is `false` is fixed (see Placement) and `--start`
run again before launch. A run that stops before implement (`until` is
`research` or `spec`) passes no placement flag.

## Choosing models

Each role runs on a default model:

| Role | Model |
|---|---|
| lead | sonnet |
| explorer, test-runner | haiku |
| researcher, spec-writer, reviewer | opus |
| implementer, test-writer | sonnet |

The launch arguments `models` and `efforts` override a role's model or effort
for that one run. Each is an object mapping a role name to a value (`efforts`
values: `low`, `medium`, `high`, `xhigh`, `max`). An unknown role name or an
empty value blocks the launch with `bad args`.

- `preset: 'spec', models: { 'spec-writer': 'fable' }` — a different model
  writes the spec.
- `preset: 'spec', models: { 'spec-writer': 'sonnet' }` — a cheaper spec
  writer.
- `models: { implementer: 'opus' }` on an item whose `spec` is `brief` — the
  implementer does the design work and runs on a stronger model.

Set `models` or `efforts` only on the user's instruction or a standing
preference recorded in the agenda; otherwise launch with the defaults.

## Placement

`placement` says where the run commits. The controller prepares it before
launch, and the run only verifies it. Omitted, it means `{ mode: 'current' }`.

- `current` `{ mode: 'current', checkout }`: commit on the branch the item's
  repo has checked out.
- `branch` `{ mode: 'branch', name, checkout }`: the controller creates and
  checks out `name` in the item's repo before launch.

In `current` and `branch` the controller sets `checkout` to the absolute
directory of the item's repo (no `'`). Roles verify the branch with
`git -C '<checkout>' branch --show-current`; without it they check the
session's working directory, which can be another repo.
- `worktree` `{ mode: 'worktree', name, path }`: the controller creates the git
  worktree with an absolute `path`
  (`git -C '<repo>' worktree add -b <name> '<path>' <base>`, without `-b` when
  the branch exists; a worktree already listed at `path` on `<name>` is
  reused; a `path` that exists on another branch is not launched). The default
  path is `<ROOT>/.anthill/worktrees/<name>`, which `.anthill/worktrees/`
  ignores.

Worktree mode is for runs that reach implement (`until` `implement` or `end`)
while another run works on the same repo. A run whose `until` is `spec` or
`research` stops before implement, ignores placement and needs none.

Worktree mode is not available when `.anthill/task-loop/bindings.md` marks the
item's build gate, test compile gate or a needed recipe `Path-bound:`. The run
blocks with `worktree placement: …`; use `current` or `branch` instead. Leases
in `.anthill/resources.md` apply in every placement.

The loop never removes a worktree. On `blocked`, `escalate` or `review` the
controller keeps the worktree and the branch, and relaunches with the same
placement.

## Choosing and preparing a placement

Before the start step of a run that reaches implement, choose the placement
and prepare it:

- `current`: confirm the item's repo has the intended branch checked out.
- `branch`: create and check out `name` in the item's repo.
- `worktree`: create the worktree as described above.

The bindings' branch section may name a default placement; use it unless the
user or the item says otherwise. After `close --done`, merge or switch back as
the wrap-up in section 5 describes.

## 4. Launch

Call the Workflow tool with name `anthill-claude:task-loop` and
`args: { key, state, placement, preset | until, gates, …overrides }` as a JSON
object. `state` is the JSON object from section 3, passed unchanged. Record
the run on the task board row with the key. One launch per item. Concurrent
build runs on one repo use one worktree each; other concurrent items need
separate checkouts or territories that do not overlap (stages on one checkout
share it).

- `until` says how far the run goes: `research`, `spec`, `implement` or `end`
  (default `end`). `gates.research` and `gates.spec` each take `none`,
  `agent` or `escalate`.
- A `preset` is shorthand for `until` and the gates:

| Preset | `until` | Gates (research / spec) |
|---|---|---|
| `build` (default) | `end` | `none` / `none` |
| `spec` | `spec` | `escalate` / `escalate` |
| `research` | `research` | `escalate` / `escalate` |
| `full` | `end` | `agent` / `agent` |

- Choose `until` (or the preset) by how far the item should go before a
  person looks at it: `research` or `spec` to stop for a review of that
  document, `end` to build. Set `gates` only when the user asked or granted
  it (e.g. `gates.spec: 'agent'` to have a brief spec reviewed).
- When the lead decides `research: needed` in the run and the launch names no
  `gates.research` value (a preset's default does not count), the run stops
  at research review after the researcher. A launch that names
  `gates.research` gets that value.
- The route (`research`, `spec`, `test`) is read from the item. A launch
  argument that names a route decision is `bad args`.

## 5. Handle the outcome

One completion notification arrives per run. First run every argv in
`controllerCommands`, in order (they record the block, review or escalated
stage the run ended on, or, for `delivered`, the `deliver` stage and the
`anthill backlog deliver` call carrying the run's `evidence.md`); a deliver
command that fails leaves the item un-delivered: diagnose it like a `blocked`
outcome. Then:

- `delivered` — the deliver commands have run; `anthill backlog show <KEY>`; verify `## Evidence` against
  `## Acceptance` and `verify`. Each acceptance line has a status (`passed`, `failed`, `pending`) and, when pending, an owner and a reason. The evidence ends with `acceptance N passed, M pending (controller: a, user: b), untagged pending lines: x, y`. Perform each `[controller]` line yourself and record the result; hand each `[user]` line to the user; scrutinise `untagged pending lines: …` like a missing check (the run could not check a line nobody tagged: decide whether it needs a tag, a check, or a reject). Run `close --done` only when every pending line is settled. The return's `plan.decidedByRun` names the
  plan fields the lead decided in this run; when it names `test`, read the
  item's `## Plan` entry before closing. On the tested path the evidence contains the
  test-runner's `Test results` section with `Result: pass`; evidence that
  only the implementer produced does not close a tested item. Then
  `close --done`, or `close --reject "<what is missing>"`, clear the slots to
  redo (`anthill backlog work <KEY> --clear test-report` …), write the reason
  into `instructions.md`, and relaunch. After `close --done`, wrap up
  the placement:
  - `current`: nothing to merge.
  - `branch`: merge `name` in the main checkout, then switch the main checkout
    back.
  - `worktree`, in the main checkout (`REPO`): run
    `git merge-base --is-ancestor main <name>`. Exit 0: merge. Otherwise merge
    with `--no-commit`, re-run the build gate and the item's test recipe on the
    merged result, and commit only when both pass; on a conflict or a failure,
    `git merge --abort`, keep the worktree and report it. Then run
    `git -C '<repo>' worktree remove '<path>'`, with `--force` only after
    inspecting the leftover changes. Delete the branch (`git branch -d <name>`)
    only when the user's instruction covers branch deletion.
  - Abandoning a run removes its worktree by the same rules.
- `review` — read `reviewFile`. Summarise it to the user with a
  recommendation, pointing at the file. Apply the user's changes to the file.
  Run `--start` again and relaunch (a spec review continues to implement, a
  research review to the spec) on the user's say-so, or on the controller's own authority when the
  agenda records that the user granted it for that gate.
- `blocked` — read `reason`. `heldClaim: false` → the run never held the
  claim (preflight failed or did not claim); nothing was written. Otherwise
  the item is blocked: diagnose (resource health per bindings, a missing
  recipe, a `not actionable` description), fix, relaunch (the launch returns
  it to `in-progress`); or report to the user.
- `escalate` — read the question, options and recommendation the run
  returns. Decide within the controller's authority, or report them upward to
  the parent agent — the top-level session asks the user — with the item
  blocked on the question (`anthill backlog block <KEY> "<the question>"`)
  while it waits; on the answer apply it (write it to
  `instructions.md`, edit `spec.md`, clear slots as needed), run `--start` again and
  relaunch.

### Re-entry

A run resumes from the item's state alone: run `--start` again and relaunch.
A stage that did not finish left its slot empty, so the run starts there; a
stored test report is read by its `Result` (`pass` delivers, `fail` goes to
the fix loop, `error` or none runs the tests). No slot is cleared to resume,
and the claim `task-loop:<KEY>` is kept. This holds for every outcome,
`blocked` included.

To redo a stage that completed: `anthill backlog work <KEY> --clear <slot>`
for each slot to redo, write the steer in `instructions.md` (every role reads
it), then `--start` and relaunch.

### Re-planning

To change a plan decision: `anthill backlog plan <KEY> --force …` overwrites
a field, `anthill backlog plan <KEY> --clear <field>` empties it for the lead
to decide again. Clear the slots the change invalidates
(`anthill backlog work <KEY> --clear spec|research|…`; for a field holding a
path, `--clear` also empties the path), then `--start` and relaunch.

### Follow-ups

On any outcome, file each entry of the run's `followups` with
`anthill backlog new --reporter worker` (title, value and description; the
run's role reported it, the controller typed it). A follow-up arrives as
one line; write its description from the run before filing: the item key and
stage it came from, what the role observed (quote the report, evidence or
slot file that shows it), and where. A follow-up the run's files cannot
explain is filed with that stated in the description, never padded with
guesses.

### Escalate gates

Routing, environment and classification questions (which branch, which
resource, which path an item takes) are the controller's to answer. Product
and design questions go up to the user.

### Reading specs

A full spec is a short core followed by one section per wave. Review it headings first and
read selectively; read a whole section only where the review needs it.

## 6. Never

Hand-write an implementation brief for an item the loop can carry; edit
`api.md`, `tests.md`, `test-report.md` or `evidence.md`; deliver on the
loop's behalf (the run's `controllerCommands` carry the only deliver); relaunch past an escalate gate on a product or design question without the
user's say-so or a recorded grant; remove a worktree with `--force` without inspecting it;
change a decided plan field except by `plan --force` / `--clear` on the user's word; delete a run's branch without the user's instruction covering it.

## Trivial path

An item whose `verify` calls for no tests (`none`, `build`, `manual`) is
implemented by the implementer, who supplies `evidence.md` (the build gate and
the acceptance checks); the run's deliver command, run by the controller,
delivers it. A failed acceptance check blocks the run; a line tagged `[controller]` or `[user]` is recorded `pending` with its owner and not run.
The path follows the item's `test` field: any tested mode puts the item on the
tested path, otherwise the trivial path. The controller does not waive testing
for an item whose `verify` calls for tests, and no launch argument can.
