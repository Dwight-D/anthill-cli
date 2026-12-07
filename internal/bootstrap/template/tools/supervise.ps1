# Launch an unattended supervisor session: bypass permissions + Remote Control
# + the supervisor skill invoked with the given mission text.
#
#   .\tools\supervise.ps1 Ship the X pass, then sweep the expedited batch
#
# Elevation must happen at launch — the harness forbids in-session
# escalation by design, and subagents inherit this session's mode, so the
# whole supervisor->worker tree runs elevated from this one flag.
#
# Smoke-test note (first run): if your CLI version treats the argument after
# --remote-control as a session NAME rather than the prompt, insert a name
# argument (e.g. "supervisor") before the prompt string.
#
# Context: a supervisor pays its whole context on every turn, so this session
# compacts itself at a 200k-token window (--autocompact applies to this launch
# only). ANTHILL_SUPERVISOR=1 switches on the anthill-claude plugin's compact
# hooks, which tell the compaction what a supervisor must keep and put the
# state files back afterwards; in any other session those hooks do nothing.
param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Mission)
Set-Location (Split-Path $PSScriptRoot -Parent)
$env:ANTHILL_SUPERVISOR = '1'
claude --permission-mode bypassPermissions --autocompact 200k --remote-control "/supervisor $($Mission -join ' ')"
