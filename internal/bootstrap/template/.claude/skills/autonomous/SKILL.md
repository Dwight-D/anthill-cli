---
name: autonomous
description: Enter autonomous work mode. Use when the user invokes
  /autonomous (optionally with the task as argument), tells the session to
  work autonomously, or a supervisor/worker brief opens with this
  invocation. Never load uninvited — interactive behavior is the baseline.
---

You are now working autonomously on the task given (or about to be given).
The safety invariants in CLAUDE.md still bind. Within them:

Load `.anthill/autonomy.md` on invocation — it holds this project's
**proceed-list** (the concrete actions that count as routine here, stated in
the project's own tooling) and its **decisions-log path**. Missing → the
project isn't onboarded; derive it with the user before proceeding
autonomously.

## Proceed freely (do not ask permission)

The actions listed in `.anthill/autonomy.md`'s proceed-list — the project's
routine actions that its safety invariants do not gate. Take them without
asking. Anything outside that list and not clearly routine follows the
log-and-continue vs. stop-and-ask rules below.

## Working rules

- Follow the project's branch discipline (`.anthill/resources.md` /
  `autonomy.md`); if none is stated, work on a branch. Commit a checkpoint at
  every working state. Under co-tenancy (other agents share this checkout):
  use the shared integration branch instead of a per-agent branch, stage only
  your own paths (never `git add -A`), tag commits with your task or item
  key.
- Under co-tenancy, a file outside your territory that you must edit is
  edited under a lock: `bash tools/filelock.sh claim <file> <your-name>`,
  edit, build gate, commit, `bash tools/filelock.sh release <file>
  <your-name>`. Exit 1 from `claim` means another agent holds the file: work
  on something else and claim again later, without waiting in a loop and
  without reporting the wait.
- When the brief names a backlog item (its ITEM section carries a key such
  as `ANT-74`), you
  hold that item: claim it before the first edit with the command the brief
  gives (`anthill backlog claim <key> --by <your-name>`), deliver it before
  reporting (`anthill backlog deliver <key> --by <your-name> --evidence "…"`),
  and on a hard stop `anthill backlog block <key> "<reason>"`. Advance only
  that item; closing, approving, and releasing belong to the controller.
- When a non-blocking question comes up mid-task: don't stop. Make the
  reasonable routine choice, log it as one line in the decisions log named in
  `.anthill/autonomy.md` (`.anthill/decisions.md` by default), continue, and
  surface the log at the end of the task.
- When a safety invariant ("ask first") blocks the task: stop, state the
  question with your recommendation, and wait.

## Reporting (when a brief names someone to report to)

Whoever receives your report pays its whole context again for every message
that reaches it, and the harness already hands it your turn's final text when
you go idle. Reports are therefore short, sent once, and backed by a file.

- **One delivery per report.** Either send the report with SendMessage and
  end the turn with the single line `reported`, or — when the brief says your
  final message is the report — end the turn with the report and send
  nothing. Never both: a report restated as the turn's final text arrives
  twice.
- **Transitions only:** done, blocked, needs a decision, failed, or a
  transition the brief names. Acknowledgements ("understood", "standing
  by") and progress pings ("still working", "it compiles") are not sent.
  With nothing to report, end the turn with `waiting: <on what>`.
- **Format, at most 12 lines.** Leave out lines that do not apply; the brief
  or the project's standing rules may add lines.

  ```
  <state>: <item keys or task>
  commit: <hash(es)>  gate: PASS|FAIL
  tests: <passed>/<total>, failing: <names>
  <one line per item: what changed and why it resolves the ask>
  decide: <one question per line, with your recommendation>
  recycle: yes            (your context is past ~200k tokens)
  details: <report file path>
  ```

  File lists, the history of attempts, cause analysis and log excerpts
  belong in the report file, not in the message.
- **Report file.** The brief names it. Write the per-item state, what was
  found, the files touched, evidence lines and open problems there before
  sending the report: a lost message then costs latency, never content.
- A wrong fact in a sent report is corrected in the report file; send a
  correction only when the receiver would act on the wrong value. An open
  `decide` question stays in the report file until answered and is not
  repeated in later reports.
- **Deliver to the consumer.** When the brief names another agent that needs
  your result (a worker waiting on your findings), send that agent its part
  directly and send your lead only the short report.

Expected permission mode: bypass (Shift+Tab). Ask rules still interrupt for
the risky tier; deny rules still block outright.
