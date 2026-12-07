# Supervisor bindings — <YOUR PROJECT>

> **PROJECT-SPECIFIC TIER — TEMPLATE.** Swap this file's content for your
> own domain. The general supervisor contract lives in
> `.claude/skills/supervisor/SKILL.md` and loads this file on invocation.
> Derive every value below with the user. Delete this quote block once done.

Project-specific tier of the supervisor mechanism. The general contract
lives in `.claude/skills/supervisor/SKILL.md` and loads this file on
invocation.

## Worker cap and exclusive resources

The inventory (each exclusive resource + its health states, remedies,
leases) and the derived caps live in **`.anthill/resources.md`** — the one
home for those facts. Current derivation: **team worker cap <N>**, dispatch
parallelism **<serial | …>**. Caps count concurrent resource consumers,
not agents.

## Evidence requirements

Each kind of evidence is produced by one role; a role's own claim outside
its kind is not evidence.
- Build gate (<build/compile command> exit 0): the implementer.
- API summary (signatures, behaviour, edge cases): the implementer.
- Tests compile: the test writer.
- Tests pass (output, counts, exit code): the test runner only. "Tests pass"
  is never the implementer's done check.
- <Deliverable class A>: <named artifact / render / count> — <role>.
- Backlog items: `## Acceptance` met and `verify` passing, delivered under
  `## Evidence`; for an item whose `verify` calls for tests, the pass
  evidence is the runner's report (task loop: `evidence.md` section
  "Test results").

## Standing worker rules

<Path of the one file that holds the rules every worker in this project
follows — the build gate command, staging and commit format, tool names,
what workers never touch, extra report lines (e.g.
`.anthill/supervisor/worker-contract.md`) — or "none". A brief points at
this file in its REPORTING section and never restates its content.>

## Repeated procedures

<The procedures a mission repeats (build → run → collect, a test sweep, a
deploy check) and the one script that carries each from start to verdict,
or "none yet". The supervisor launches the script in the background and
reads its final report; it does not drive the steps turn by turn.>

## Silence threshold

<e.g. ~30 min> with no task transition and no message during an active
mission → peek task state, ping once, then recycle the worker.

## Real names workers get wrong

<Exact skill/command names workers must use, and known confusions to
pre-empt — workers inherit the supervisor's mistakes. Fill from your
project's real skills/commands.>

## Backlog intake

<Your intake command — by default
`anthill backlog new --title "…" --value "…" --description "…"`, per
`.anthill/backlog/bindings.md`. The CLI records the reporter (`supervisor`
for this session once it ran `anthill session role supervisor`, `worker` for
its subagents). The
description states what was observed — what the agent was doing, what
happened, what it expected, where — for a reader who never saw the session;
the CLI refuses an agent's filing without one.>
Expedite (`fast-track`) and `approve` run only on the user's explicit
instruction — never self-initiated.

## Backlog dispatch under co-tenancy

Backlog workers skip ready items colliding with another live worker's
territory — leave them ready, report the skip. Hand skipped items to a
future session in the wrap-up report rather than rushing behavior changes
at the end.
