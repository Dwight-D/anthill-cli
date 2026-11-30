# Task-loop bindings — <YOUR PROJECT>

> **PROJECT-SPECIFIC TIER — TEMPLATE.** Read by the task loop's lead, implementer,
> test-writer and test-runner roles (anthill-claude plugin). Derive every
> value with the user. Delete this quote block once done.

## Build gate
Command: <e.g. go build ./... && go vet ./...>
Run by: the implementer, after every change, until exit 0. Evidence: command,
exit code, last lines.

## Test compile gate
Command: <e.g. go vet ./... ; dotnet build Tests.csproj>
Run by: the test writer. Evidence: command, exit code.

## Test recipes
One section per test mode the project uses. Modes without a section are not
available: an item whose verify needs one is blocked at plan.

### unit
Command: <e.g. go test ./... -run <pattern>>
Arguments: <how the test writer names the cases to run>
Lease: <none | resource name from .anthill/resources.md>

### http
Setup: <start the server: command, readiness check>
Command: <e.g. curl … | a scripted request file runner>
Teardown: <stop command>
Lease: <…>

### unity-play
Command: <e.g. nodev test playmode --filter <pattern>>
Lease: <Unity Editor — per .anthill/resources.md>

### ui-flow
Command: <e.g. playwright test <spec>>
Lease: <…>

## Exclusive-resource leases
Stages that use a resource take its lease per .anthill/resources.md and
release it when done; on one resource, stages run serially. A lease that
cannot be taken within <N min> → the stage returns blocked (environment).

## Branch and commit policy
<e.g. work branch task-loop-<KEY>, path-scoped commits tagged with the key,
no push | commit to main>

## Evidence by role
- Build gate — implementer. API summary — implementer.
- Tests compile — test writer.
- Tests pass — test runner only (test-report.md).
- Delivery — the last working agent: the test runner on the tested path
  (only on a pass), the implementer on the trivial path. It copies these
  sections into evidence.md and adds nothing; the implementer never delivers
  an item whose verify calls for tests.
