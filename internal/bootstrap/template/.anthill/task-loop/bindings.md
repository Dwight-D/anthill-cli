# Task-loop bindings — <YOUR PROJECT>

> **PROJECT-SPECIFIC TIER — TEMPLATE.** Read by the task loop's lead, implementer,
> test-writer and test-runner roles (anthill-claude plugin). Derive every
> value with the user. Delete this quote block once done.

Two things in this file are read by the CLI: the `### <mode>` headings under
`## Test recipes` (which test modes are available) and every `Path-bound:`
line (which gates and recipes are bound to a path or single instance, which
blocks worktree placement). `Path-bound: none` means not bound.

## Build gate
Command: <e.g. go build ./... && go vet ./...>
Path-bound: <none | the path or single instance it is bound to; blocks worktree placement>
Run by: the implementer, after every change, until exit 0. Evidence: command,
exit code, last lines.

## Test compile gate
Command: <e.g. go vet ./... ; dotnet build Tests.csproj>
Path-bound: <none | the path or single instance it is bound to; blocks worktree placement>
Run by: the test writer. Evidence: command, exit code.

## Test recipes
One section per test mode the project uses. Modes without a section are not
available: an item whose verify needs one is blocked at plan.

### unit
Command: <e.g. go test ./... -run <pattern>>
Arguments: <the exact name granularity the runner accepts, e.g. method names or fixture names>
Preflight: <steps before a run, e.g. refresh/build the test project; check `test list` shows the case>
Output: <what to capture: summary line and failures only>
Path-bound: <none | the path or single instance it is bound to; blocks worktree placement>
Lease: <none | resource name from .anthill/resources.md>

### http
Setup: <start the server: command, readiness check>
Command: <e.g. curl … | a scripted request file runner>
Arguments: <the exact name granularity the runner accepts>
Preflight: <steps before a run>
Output: <summary + failures only>
Teardown: <stop command>
Path-bound: <none | the path or single instance it is bound to; blocks worktree placement>
Lease: <…>

### unity-play
Command: <e.g. nodev test playmode --filter <pattern>>
Arguments: <the exact name granularity the runner accepts>
Preflight: <steps before a run>
Output: <summary + failures only>
Lease: <Unity Editor — per .anthill/resources.md>
Path-bound: <e.g. the Unity Editor of this project path>

### ui-flow
Command: <e.g. playwright test <spec>>
Arguments: <the exact name granularity the runner accepts>
Preflight: <steps before a run>
Output: <summary + failures only>
Path-bound: <none | the path or single instance it is bound to; blocks worktree placement>
Lease: <…>

## Exclusive-resource leases
Stages that use a resource take its lease per .anthill/resources.md and
release it when done; on one resource, stages run serially. A lease that
cannot be taken within <N min> → the stage returns blocked (environment).

## Branch and commit policy
Commit conventions: <e.g. path-scoped commits tagged with the key, no push,
keep each file's line endings>
Default placement: <optional: current | branch named e.g. task-loop-<KEY> | worktree>

## Evidence by role
- Build gate — implementer. API summary — implementer.
- Tests compile — test writer.
- Tests pass — test runner only (test-report.md).
- Delivery — the last working agent: the test runner on the tested path
  (only on a pass), the implementer on the trivial path. It copies these
  sections into evidence.md and adds nothing; the implementer never delivers
  an item whose verify calls for tests.
