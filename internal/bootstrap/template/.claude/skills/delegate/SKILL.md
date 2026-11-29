---
name: delegate
description: Hand ONE backlog item's build work to the task loop — the
  `anthill-claude:task-loop` workflow — and handle its outcome. Use from the
  main session (supervisor or interactive) whenever an item is to be
  researched, specified or built by agents. Requires the anthill-claude
  plugin.
---

# Delegate an item to the task loop

The task loop is a workflow that carries one backlog item through plan,
research, explore, spec, implement, write-tests, run-tests and delivery, one
fresh single-role agent per step, with state in the item's work directory
`.anthill/backlog/work/<KEY>/`.

**Who and where.** The main session only: the Workflow tool does not exist in
subagents. The invoking session is the run's controller. Invoking `delegate`
for an item is the authorization to launch the workflow for it.

## 1. Preconditions on the item

The CLI accepts the loop's claim on an item in any status, and the claim takes
over any held claim; it needs no `--force`. These checks are the controller's:

- The item exists; any status, triaged or not.
- `## Acceptance` is filled and `verify` is set (a real test, `build`, or
  `none` — it decides the path, and only triage or the user sets it). Missing
  → fill them (triage, or the user's word) before launching; never launch
  without.
- No live worker holds it: `claimed-by` is empty, `task-loop:<KEY>` (a
  relaunch), or a handle whose session is dead (`anthill session list --item
  <KEY>`). Taking over a live worker's item needs the user's say-so.
- Ready, or the user's mission is the greenlight for it.
- An item in `validation` is relaunched only after `close --reject`; one in
  `done` only on the user's word.
- `.anthill/task-loop/bindings.md` exists and has a recipe for every tested
  mode the item's `verify` names.

## 2. Prepare the work directory

- `anthill backlog work <KEY> --init`.
- Settled requirements from an interactive session → write `requirements.md`
  in the work directory.
- An existing spec or investigation →
  `anthill backlog attach <KEY> spec|research|context <path>`.
- A one-paragraph steer → write `instructions.md` in the work directory.

## 3. Choose a preset

| Situation | Preset |
|---|---|
| Spec written or attached; or a small change with settled intent | `build` |
| Requirements settled, design not | `spec` |
| Open questions to discuss first | `research` |
| The user asked for an unattended end-to-end run | `full` |

Gate overrides only when the user asked or granted it (e.g. `gates.spec:
'agent'` on `build` to have a brief spec reviewed).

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
- `preset: 'build', models: { implementer: 'opus' }` with no spec slot
  filled — the spec is brief, so the implementer does the design work and
  runs on a stronger model.

Set `models` or `efforts` only on the user's instruction or a standing
preference recorded in the agenda; otherwise launch with the defaults.

## 4. Launch

Call the Workflow tool with name `anthill-claude:task-loop` and
`args: { key, preset, …overrides }` as a JSON object. Record the run on the
task board row with the key. One launch per item; several items may run
concurrently only on separate checkouts or when their territories do not
overlap (stages on one checkout share it).

## 5. Handle the outcome

One completion notification arrives per run. First run every argv in
`controllerCommands`, in order (they record the block, review or escalated
stage the run ended on); then:

- `delivered` — `anthill backlog show <KEY>`; verify `## Evidence` against
  `## Acceptance` and `verify`. On the tested path the evidence contains the
  test-runner's `Test results` section with `Result: pass`; evidence that
  only the implementer produced does not close a tested item. Then
  `close --done`, or `close --reject "<what is missing>"`, clear the slots to
  redo (`anthill backlog work <KEY> --clear test-report` …), write the reason
  into `instructions.md`, and relaunch `build`.
- `review` — read `reviewFile`. Summarise it to the user with a
  recommendation, pointing at the file. Apply the user's changes to the file.
  Relaunch (typically `build` after a spec review, `spec` after a research
  review) on the user's say-so, or on the controller's own authority when the
  agenda records that the user granted it for that gate.
- `blocked` — read `reason`. `heldClaim: false` → the plan stage never
  claimed (claim command failed, or the plan agent died); nothing was
  written. Otherwise the item is blocked: diagnose (resource health per
  bindings, a missing recipe), fix, relaunch (the plan claim returns it to
  `in-progress`); or report to the user.
- `escalate` — read the question, options and recommendation the run
  returns. Decide within the controller's authority, or report them upward to
  the parent agent — the top-level session asks the user — with the item
  blocked on the question (`anthill backlog block <KEY> "<the question>"`)
  while it waits; on the answer apply it (write it to
  `instructions.md`, edit `spec.md`, clear slots as needed), relaunch.

## 6. Never

Hand-write an implementation brief for an item the loop can carry; edit
`api.md`, `tests.md`, `test-report.md` or `evidence.md`; deliver on the
loop's behalf; relaunch past an escalate gate without the user's say-so or a
recorded grant.

## Trivial path

An item whose `verify` calls for no tests (`none`, `build`, `manual`) is
implemented and delivered by the implementer with the build gate as evidence.
The controller does not waive testing for an item whose `verify` calls for
tests, and no launch argument can.
