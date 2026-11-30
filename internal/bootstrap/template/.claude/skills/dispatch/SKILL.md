---
name: dispatch
description: Send ONE backlog item to a fresh worker and shepherd it to
  closure — claim, package a self-contained brief, spawn, verify the
  delivered evidence, close/reject/block/escalate. The sender side of
  dispatching; use when asked to dispatch/work an item, a workstream's next
  item, or the fast-tracked batch. The worker side is dispatch-receive.
---

# dispatch (sender / handoff)

Read `.anthill/backlog/workstreams.md` (routes, evidence rules, sweep
order) and `.anthill/backlog/bindings.md` (schema, commands, ready rule) on
invocation.

Running dispatch **is** the authorization to implement what it selects;
the backlog is otherwise propose-only. **You are the controller of the
item**: you claim it, and you alone close, reject, block, release, and
decide the questions the worker reports up. The worker may only advance the item it holds — it
`deliver`s (and `block`s on a hard stop) its own item, nothing else.

## 1. Select

- `dispatch <item>` — the named item; a human naming it is the greenlight
  (the claim succeeds from any status; the override of the readiness
  gate is stated in the brief, never silent).
- `dispatch <workstream>` — the highest-ranked ready item there.
- bare `dispatch` — the highest-ranked ready item in sweep order;
  never-implicit workstreams are skipped unless named.
- `dispatch fast-tracked` — loop the full cycle over
  `anthill backlog list --dispatch fast-tracked --ready`, best first; a
  blocked item is recorded and the sweep continues; end with a summary
  table.
- **Ready** = `status: triaged`, `dispatch` approved or fast-tracked,
  `disposition: auto`, and a real `verify` — the CLI derives it
  (`anthill backlog next [--workstream <ws>]` shows the pick without
  claiming). Skip items whose territory collides with another live agent's.
  State your pick and the one-line reason.

## 2. Claim

Pick the worker's name first; the claim handle is
`dispatcher:<worker-name>`. Claim atomically:

- `anthill backlog claim --next --by dispatcher:<worker-name> [--workstream <ws>]`
- `anthill backlog claim <key> --by dispatcher:<worker-name>`

Conflict (exit 5) → another tier took it; skip to the next candidate. Then
`anthill backlog show <key>` — its output goes into the brief.

## 3. Package and spawn

Spawn a **fresh subagent** per item with a self-contained brief:

- First line invokes the `dispatch-receive` skill (the worker contract —
  never restate it).
- The item key (`ANT-74`), the claim handle (`dispatcher:<worker-name>`), and the full
  `anthill backlog show <key>` output, plus any referenced spec paths.
- The workstream's **dispatch route** (e.g. node work follows
  `create-node`) and **evidence rules**, copied from workstreams.md.
- Territory: the item's footprint; co-tenancy/resource rules per
  `.anthill/resources.md` if other agents are live.
- The report format: `outcome: delivered | blocked | escalate`, evidence,
  decisions taken, proposed follow-ups, and for escalate the question,
  the options and the worker's recommendation inline.

## 4. Verify the delivery

On `outcome: delivered` the item sits in `status: validation` with the
worker's evidence under `## Evidence`. Re-read it with
`anthill backlog show <key>` and hold that evidence to the item's `## Acceptance`, its `verify`,
and the workstream's evidence rules — **evidence, not assertions**. Re-run
`verify` yourself when it is cheap.

## 5. Close out (never leave the item claimed)

- **verified** → `anthill backlog close <key> --done "<one line>"` (archives
  to `done/`, CHANGELOG line). File any follow-ups the worker proposed as new
  intake items (`submit`, with `--reporter worker`: the worker reported
  it, the controller typed it). Codify learnings to their durable homes.
- **evidence missing or failing** →
  `anthill backlog close <key> --reject "<what is missing>"` (back to
  `in-progress`, same claim) and send the worker back once; a second
  failure → `anthill backlog block <key> "<reason>"`.
- **blocked** → the worker blocked it already, or
  `anthill backlog block <key> "<reason>"` from its report.
- **escalate** → the report carries a question beyond the worker's
  authority. Decide it when it is within yours and send the worker on (or
  re-dispatch with the answer in the brief). Otherwise
  `anthill backlog block <key> "<the question>"` and report the question,
  the options and your recommendation to your parent agent — or, in the
  top-level session, ask the user.
- **worker gone, nothing delivered** → `anthill backlog release <key>` (back
  to `triaged`) when no work landed; otherwise block with the reason.

Report the outcome and stop — one item per invocation, except the
fast-tracked sweep.

## Boundaries

- Never implement the item in this session — the fresh worker does; you
  are the sender.
- Never-auto change types are never `auto`, so they reach here only by a
  human naming them, and still follow their route's own contract.
- Classification belongs to `triage`.
