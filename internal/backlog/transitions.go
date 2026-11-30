package backlog

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Dwight-D/anthill-cli/internal/mdfile"
)

// PreconditionError indicates an item is not in a state that permits the
// requested lifecycle transition (e.g. delivering an item that is not claimed).
type PreconditionError struct {
	Msg string
}

func (e *PreconditionError) Error() string { return e.Msg }

func precondition(format string, a ...any) *PreconditionError {
	return &PreconditionError{Msg: fmt.Sprintf(format, a...)}
}

// oneLine collapses whitespace runs (including newlines) to single spaces so a
// reason fits on one Log line.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// appendLog appends one "## Log" line for a transition:
//
//   - <RFC3339> <verb> by <actor> (session <id>): <detail>
func (it *Item) appendLog(verb, actor, session, detail string) {
	line := "- " + Stamp() + " " + verb
	if actor != "" {
		line += " by " + actor
	}
	if session != "" {
		sid := shortID(session)
		if sid != session {
			sid += "…"
		}
		line += " (session " + sid + ")"
	}
	if d := oneLine(detail); d != "" {
		line += ": " + d
	}
	it.Body = mdfile.AppendToSection(it.Body, "Log", line, SectionOrder)
}

// appendSection appends text to a named body section.
func (it *Item) appendSection(heading, text string) {
	it.Body = mdfile.AppendToSection(it.Body, heading, strings.TrimSpace(text), SectionOrder)
}

// TriagedRequired is the field set a triaged item must carry (§6.3).
var TriagedRequired = []string{"workstream", "summary", "change-type", "risk", "verify", "disposition"}

// Triage performs new → triaged: applies fields (free keys plus workstream),
// requires the full triaged field set, checks disposition coherence, strips
// hint, stamps triaged-at, appends note to "## Triage", logs, and moves the
// file into the workstream dir.
func (s *Store) Triage(it *Item, fields map[string]string, note, by string) error {
	if it.Status != StatusNew {
		return precondition("item %s is %s; only a new item can be triaged", it.ID, it.Status)
	}
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	ws := ""
	for _, k := range keys {
		v := fields[k]
		switch {
		case k == "workstream":
			ws = strings.TrimSpace(v)
		case k == "status" || k == "dispatch":
			return invalid("%s cannot be set at triage; it moves only through its verbs", k)
		case !settableKeys[k]:
			return invalid("unknown or CLI-owned key %q", k)
		default:
			it.SetField(k, v)
		}
	}
	it.Workstream = ws
	var missing []string
	for _, k := range TriagedRequired {
		if strings.TrimSpace(it.Field(k)) == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		it.Workstream = ""
		return invalid("triage requires %s", strings.Join(missing, ", "))
	}
	if err := s.checkDispositionCoherence(it); err != nil {
		it.Workstream = ""
		return err
	}
	it.Hint = ""
	it.Status = StatusTriaged
	it.TriagedAt = Stamp()
	if strings.TrimSpace(note) != "" {
		it.appendSection("Triage", note)
	}
	it.appendLog("triage → "+ws, ResolveActor(by), "", "")
	return s.Move(it, ws)
}

// checkDispositionCoherence enforces §3: auto needs a real verify and a
// change-type outside never-auto-change-types.
func (s *Store) checkDispositionCoherence(it *Item) error {
	if it.Disposition != "auto" {
		return nil
	}
	if !RealVerify(it.Verify) {
		return invalid("disposition auto requires a real verify (not empty or none)")
	}
	_, neverAuto := s.changeTypeConfig()
	if neverAuto[it.ChangeType] {
		return invalid("disposition auto is illegal for never-auto change-type %q", it.ChangeType)
	}
	return nil
}

// jumpVerb returns verb, suffixed with "(from <status>)" when the item's
// current status is not one of the conventional predecessors for the verb.
func jumpVerb(verb string, it *Item, conventional ...string) string {
	for _, c := range conventional {
		if it.Status == c {
			return verb
		}
	}
	return verb + " (from " + orDash(it.Status) + ")"
}

// leaveArchive clears closed-at once an item is live again.
func leaveArchive(it *Item) {
	it.ClosedAt = ""
}

// ensureClaim fills the claim fields an in-progress, blocked or validation
// item carries when an earlier step was skipped.
func ensureClaim(it *Item, by string) {
	if it.ClaimedAt == "" {
		it.ClaimedAt = Stamp()
	}
	if it.ClaimedBy == "" {
		it.ClaimedBy = by
	}
}

// liveDir is the directory a live (non-archived) item belongs in: its
// workstream directory, or intake when it has none.
func (s *Store) liveDir(it *Item) string {
	if it.Workstream != "" {
		return s.wsDir(it.Workstream)
	}
	return s.intakeDir()
}

// saveLive writes a live item; an item that sits in an archive directory is
// moved back to its workstream (or intake) directory.
func (s *Store) saveLive(it *Item) error {
	if it.Path != "" {
		d := filepath.Dir(it.Path)
		if d == s.doneDir() || d == s.discardedDir() {
			return s.relocate(it, s.liveDir(it))
		}
	}
	return s.Save(it)
}

// Claim sets status in-progress from any current status. Claiming an item
// held by another handle takes it over. It stamps claimed-at, claimed-by
// (ResolveActor(by)) and session (ResolveSession(session)). force is accepted
// and ignored. The only refusal is a concurrent change of the item between
// the caller's read and this write.
func (s *Store) Claim(it *Item, by, session string, force bool) (*Item, error) {
	_ = force
	expected := it.Status
	fresh, err := s.Find(it.ID)
	if err != nil {
		return nil, err
	}
	if fresh.Status != expected {
		return nil, fmt.Errorf("%w: item %s changed under us (expected %s, found %s)", ErrConflict, it.ID, expected, fresh.Status)
	}
	actor := ResolveActor(by)
	verb := jumpVerb("claim", fresh, StatusTriaged)
	if fresh.Status == StatusInProgress && fresh.ClaimedBy != "" && fresh.ClaimedBy != actor {
		verb = "claim (taken over from " + fresh.ClaimedBy + ")"
	}
	leaveArchive(fresh)
	fresh.Status = StatusInProgress
	fresh.ClaimedAt = Stamp()
	fresh.ClaimedBy = actor
	fresh.Session = ResolveSession(session)
	fresh.appendLog(verb, fresh.ClaimedBy, fresh.Session, "")
	if err := s.saveLive(fresh); err != nil {
		return nil, err
	}
	return fresh, nil
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// Deliver sets status validation from any current status, stamping
// delivered-at and filling claim fields left empty. evidence is appended to
// "## Evidence". force is accepted and ignored.
func (s *Store) Deliver(it *Item, by, evidence string, force bool) error {
	_ = force
	caller := ResolveActor(by)
	verb := jumpVerb("deliver", it, StatusInProgress)
	ts := Stamp()
	leaveArchive(it)
	it.Status = StatusValidation
	ensureClaim(it, caller)
	it.DeliveredAt = ts
	it.appendSection("Evidence", "**"+ts+"** — "+caller+"\n"+strings.TrimSpace(evidence))
	it.appendLog(verb, caller, "", "")
	return s.saveLive(it)
}

// Block sets status blocked from any current status; reason is logged, note
// is untouched.
func (s *Store) Block(it *Item, reason, by string) error {
	actor := ResolveActor(by)
	verb := jumpVerb("block", it, StatusInProgress)
	leaveArchive(it)
	it.Status = StatusBlocked
	ensureClaim(it, actor)
	it.appendLog(verb, actor, "", reason)
	return s.saveLive(it)
}

// Unblock sets status in-progress (keeping the claim), or the unclaimed state
// dropping the claim when release is set, from any current status.
func (s *Store) Unblock(it *Item, release bool, by string) error {
	actor := ResolveActor(by)
	leaveArchive(it)
	if release {
		verb := jumpVerb("unblock --release", it, StatusBlocked)
		setUnclaimed(it)
		it.appendLog(verb, actor, "", "")
	} else {
		verb := jumpVerb("unblock", it, StatusBlocked)
		it.Status = StatusInProgress
		ensureClaim(it, actor)
		it.appendLog(verb, actor, "", "")
	}
	return s.saveLive(it)
}

// setUnclaimed returns an item to the unclaimed state: triaged in a
// workstream, new in intake. Claim fields are dropped.
func setUnclaimed(it *Item) {
	if it.Workstream == "" {
		it.Status = StatusNew
	} else {
		it.Status = StatusTriaged
	}
	clearClaim(it)
}

// clearClaim drops the claim fields and the stage, which belongs to the claim.
func clearClaim(it *Item) {
	it.ClaimedAt, it.ClaimedBy, it.Session = "", "", ""
	it.Stage = ""
}

// Release returns the item to the unclaimed state (triaged, or new in intake),
// dropping the claim fields, from any current status.
func (s *Store) Release(it *Item, by string) error {
	verb := jumpVerb("release", it, StatusInProgress)
	prev := it.ClaimedBy
	leaveArchive(it)
	setUnclaimed(it)
	it.appendLog(verb, ResolveActor(by), "", "was claimed by "+orDash(prev))
	return s.saveLive(it)
}

// Park sets status parked from any current status, dropping the claim fields.
func (s *Store) Park(it *Item, reason, by string) error {
	verb := jumpVerb("park", it, StatusNew, StatusTriaged)
	leaveArchive(it)
	it.Status = StatusParked
	clearClaim(it)
	it.appendLog(verb, ResolveActor(by), "", reason)
	return s.saveLive(it)
}

// Unpark returns an item to the unclaimed state from any current status: new
// when it sits in intake (no workstream), triaged otherwise.
func (s *Store) Unpark(it *Item, by string) error {
	verb := jumpVerb("unpark", it, StatusParked)
	leaveArchive(it)
	setUnclaimed(it)
	it.appendLog(verb+" → "+it.Status, ResolveActor(by), "", "")
	return s.saveLive(it)
}

// dispatchVerb names the verb that sets each dispatch value.
var dispatchVerb = map[string]string{
	DispatchApproved:    "approve",
	DispatchFastTracked: "fast-track",
	DispatchProposed:    "unapprove",
}

// SetDispatch moves the user's go/no-go (approve, fast-track, unapprove). It
// reports whether the value changed; an unchanged value is a no-op.
func (s *Store) SetDispatch(it *Item, value, by string) (bool, error) {
	if !dispatches[value] {
		return false, illegalEnum("dispatch", value)
	}
	if it.Terminal() {
		return false, precondition("item %s is %s (archived); dispatch cannot change", it.ID, it.Status)
	}
	if it.Dispatch == value {
		return false, nil
	}
	it.Dispatch = value
	it.appendLog(dispatchVerb[value], ResolveActor(by), "", "")
	return true, s.Save(it)
}

// SetReporter records who filed an untriaged item, for a harness hook that
// learns the filing tier after `new` ran (§4). It reports whether the value
// changed; an unchanged value is a no-op.
func (s *Store) SetReporter(it *Item, reporter string) (bool, error) {
	if !reporters[reporter] {
		return false, illegalEnum("reporter", reporter)
	}
	if it.Status != StatusNew {
		return false, precondition("item %s is %s; the reporter is fixed once an item leaves intake", it.ID, it.Status)
	}
	if it.Reporter == reporter {
		return false, nil
	}
	detail := orDash(it.Reporter) + " → " + reporter
	it.Reporter = reporter
	it.appendLog("reporter", "", "", detail)
	return true, s.Save(it)
}

// Approve sets dispatch to approved (the TUI's approve action).
func (s *Store) Approve(it *Item) error {
	_, err := s.SetDispatch(it, DispatchApproved, "")
	return err
}

// Reassign moves a triaged (or later, non-terminal) item to another
// workstream. Intake items move only through Triage.
func (s *Store) Reassign(it *Item, ws, by string) error {
	if it.Status == StatusNew || it.Workstream == "" {
		return precondition("item %s is untriaged; use 'anthill backlog triage' to give it a workstream", it.ID)
	}
	if it.Terminal() {
		return precondition("item %s is %s (archived); its workstream is history", it.ID, it.Status)
	}
	if ws == it.Workstream {
		return nil
	}
	from := it.Workstream
	it.appendLog("move "+from+" → "+ws, ResolveActor(by), "", "")
	return s.Move(it, ws)
}

// Close modes.
const (
	CloseDone    = "done"
	CloseReject  = "reject"
	CloseDiscard = "discard"
	CloseRemove  = "remove"
)

// Close applies one close mode from any current status:
//
//	done    → done; archived in done/
//	reject  → in-progress, keeping (or filling) the claim (reason required)
//	discard → discarded; archived in discarded/
//	remove  → file deleted
//
// done, discard and remove file one CHANGELOG line (reason, or the title).
// force is accepted and ignored. It reports whether a CHANGELOG line was
// written.
func (s *Store) Close(it *Item, mode, reason, by string, force bool) (bool, error) {
	_ = force
	actor := ResolveActor(by)
	logText := oneLine(reason)
	if logText == "" {
		logText = it.Title
	}
	switch mode {
	case CloseDone:
		verb := jumpVerb("close --done", it, StatusValidation)
		it.Status = StatusDone
		it.Stage = ""
		it.ClosedAt = Stamp()
		it.appendLog(verb, actor, "", reason)
		if err := s.relocate(it, s.doneDir()); err != nil {
			return false, err
		}
		return true, s.AppendChangelog(it.ID, "done", logText)
	case CloseReject:
		if strings.TrimSpace(reason) == "" {
			return false, invalid("close --reject requires a reason")
		}
		verb := jumpVerb("close --reject", it, StatusValidation)
		leaveArchive(it)
		it.Status = StatusInProgress
		ensureClaim(it, actor)
		it.appendLog(verb, actor, "", reason)
		return false, s.saveLive(it)
	case CloseDiscard:
		verb := jumpVerb("close --discard", it, StatusNew, StatusTriaged, StatusInProgress, StatusValidation, StatusBlocked, StatusParked)
		it.Status = StatusDiscarded
		it.Stage = ""
		it.ClosedAt = Stamp()
		it.appendLog(verb, actor, "", reason)
		if err := s.relocate(it, s.discardedDir()); err != nil {
			return false, err
		}
		return true, s.AppendChangelog(it.ID, "discarded", logText)
	case CloseRemove:
		if err := s.Delete(it); err != nil {
			return false, err
		}
		return true, s.AppendChangelog(it.ID, "removed", logText)
	}
	return false, invalid("unknown close mode %q (want done|reject|discard|remove)", mode)
}

// ReplaceAcceptance replaces the body of "## Acceptance" and logs the change.
func (it *Item) ReplaceAcceptance(text, actor string) {
	it.Body = mdfile.ReplaceSection(it.Body, "Acceptance", strings.TrimSpace(text), SectionOrder)
	it.appendLog("acceptance-set", actor, "", "Acceptance section replaced")
}
