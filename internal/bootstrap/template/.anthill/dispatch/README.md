# Dispatch config — `.anthill/dispatch/`

The specific-tier home reserved for the dispatch mechanism (the `dispatch`
and `dispatch-receive` skills). It holds no runtime artifacts: dispatch keeps
its state in the backlog items themselves, and coordination between the
sender and its worker runs through the Claude Code harness — task state,
messages, and the worker's final report.

The dispatch mechanism's bindings are in `.anthill/backlog/bindings.md`,
`.anthill/backlog/workstreams.md`, and `.anthill/resources.md`.
