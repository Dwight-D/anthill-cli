---
name: triage
description: Triage the project backlog — dedup intake items, route them to
  workstreams, and classify them per each workstream's triage profile. Use
  when asked to triage/process the backlog, sort/prioritize proposals, or
  turn slim submissions into decided items. Classifies and proposes; it does
  NOT implement (that's dispatch).
---

# triage

General triage procedure. The project specifics live in `.anthill/backlog/`:
`workstreams.md` (workstream definitions, triage profiles, judgment signals)
and `bindings.md` (schema, commands, key scheme, posture). Read both on
invocation; if either is missing, the project isn't onboarded — derive them
with the user before triaging anything.

## Disposition — the key judgment

`disposition` says how the item is expected to be implemented:

| value | meaning |
|---|---|
| `auto` | A properly described, bounded change a fresh agent can one-shot from the item alone. Requires a real `verify` (not `none`) and a change-type outside the workstream's never-auto types. Only `auto` items become **ready** for unattended dispatch (once the user approves). |
| `design` | Needs a design session (spec, decisions, maybe a prototype) before anyone implements. That session ends in a re-disposition to `auto` or `interactive`, or a split. |
| `interactive` | Best done live with the user, iterating. |
| `open` | A problem worth remembering with no clear approach yet. Never dispatched; revisited by triage. |

Choose `auto` only when the `## Description` alone would let a cold worker
finish and `verify` is a real headless test. When in doubt, `design`.

## Per intake item (`anthill backlog list --untriaged`)

1. **Dedup** against all workstream directories and the recent CHANGELOG.
   Duplicate → `anthill backlog close <key> --discard "duplicate of ANT-12"`.
   Fold narrow items under an existing umbrella; split a bundle into pieces
   with independent readiness.
2. **Route.** Assign the workstream per the definitions; the submitter's
   hint is advisory only. A general capability buried inside a specific ask
   is extracted to its own item and routed separately from the carrier.
   Fits no workstream, or not worth doing →
   `anthill backlog close <key> --discard "<reason>"`, never leave it to rot.
   Worth doing but not now → `anthill backlog park <key> "<reason>"`.
3. **Classify per the workstream's triage profile** — the profile names the
   gates that apply (value, safety, feasibility, repro…), the change types,
   and the **never-auto** types. Set `change-type`, `risk`, `verify`,
   `priority`, `disposition`, and a `summary` when the submitter gave none.
   Never-auto change types never take `disposition: auto`, regardless of
   value or safety.

   **Plan fields.** The item's plan fields (`research`, `spec`, `test`) say
   how the task loop will carry it. Set each field that is evident from the
   item's text alone, with `anthill backlog plan <key> …`, in the same pass
   as the `triage` call. Read no code and run no exploration for this; a
   field that is not evident stays undecided and the loop's lead decides it
   after exploring. Evident cases:
   - a documentation or wording fix: `--research none --spec brief --test none`;
   - a `verify` that is a unit-test command: `--test unit`;
   - a description that states unanswered questions, or names alternatives
     without choosing: `--research needed`;
   - `disposition: design`: `--spec full`.

   Set `research: none` or `spec: brief` only on an item the text lets you
   judge completely: whether the code makes the change harder than the text
   suggests is the lead's call after explore.
4. **Write the body** (plain markdown edits of the item file):
   - `## Description` — build the submitter's report out into the
     self-contained brief a cold worker implements from: context, what to
     change, constraints, pointers. Keep the submitter's observation (what
     happened, exact output, where) intact; add to it, never replace it. An
     item whose report is missing or too thin to act on (`validate` warns
     `description-missing`) is completed only from sources you can cite —
     the items, evidence, logs or code it names. When those do not explain
     it, record what is missing in `## Triage` and set `disposition: open`,
     or ask the reporter when one is reachable; never fill the gap with a
     guess.
   - `## Acceptance` — what "done" looks like, expanding `verify`; the
     evidence a controller will check. A top-level list item that starts `[controller]` or `[user]` is not the task loop's to check: the run records it `pending` with that owner (`controller` or `user`). Write one observable outcome per top-level item. Tag a line only when the task loop cannot perform it.
   - `## Triage` — why this workstream, disposition, and priority; the value
     verdict in prose.
5. **Record** with one call:
   `anthill backlog triage <key> workstream=<ws> summary="…" change-type=… risk=… verify="…" disposition=… [priority=…]`,
   followed by `anthill backlog plan <key> [--research none|needed] [--spec brief|full] [--test <mode>[,<mode>…]]`
   for the plan fields set in step 3.
   It moves the item into its workstream as `status: triaged`. Triage
   proposes: `dispatch` stays `proposed` until the user approves
   (`approve` / `fast-track`), directly or via `expedite`.
6. **Re-scan** already-triaged items whose context changed — an approval
   can make an open sibling redundant; re-run dedup after approvals; revisit
   `open` items and re-disposition with
   `anthill backlog set <key> disposition=…` when an approach has emerged.

Finish a pass with `anthill backlog validate`.

## Acting vs surfacing

- **Act directly** on: clear discards, routing, mechanical splits and
  consolidations.
- **Surface to the user in batches** (cliff-notes, one workstream at a
  time): any item whose disposition turns on a decision only they should
  make — an open design choice, a genuinely borderline value call, or a
  footgun where every option is a band-aid (give those `disposition: design`
  rather than pick a patch).
- When a decision generalizes, append it to the **Judgment signals** in
  `workstreams.md` so the next triage inherits it.

## Boundaries

- **Propose only — never implement.** Building the change is `dispatch`.
- **Never approve.** `approve` and `fast-track` are the user's; triage leaves
  `dispatch` as it found it.
- Never-auto change types are hard caps, not suggestions.
- Deep product knowledge lives with the dispatch routes; triage only classifies.
