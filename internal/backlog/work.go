package backlog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Slot names of a task-loop work directory (<KEY>/<slot>.md).
const (
	SlotInstructions = "instructions"
	SlotRequirements = "requirements"
	SlotResearch     = "research"
	SlotContext      = "context"
	SlotSpec         = "spec"
	SlotAPI          = "api"
	SlotTests        = "tests"
	SlotTestReport   = "test-report"
)

// Slots lists every slot in canonical order.
var Slots = []string{
	SlotInstructions, SlotRequirements, SlotResearch, SlotContext,
	SlotSpec, SlotAPI, SlotTests, SlotTestReport,
}

// attachableSlots are the slots a controller may fill from an existing
// document; the rest are produced only by loop roles.
var attachableSlots = map[string]bool{
	SlotInstructions: true, SlotRequirements: true, SlotResearch: true,
	SlotContext: true, SlotSpec: true,
}

// IsSlot reports whether name is a slot name.
func IsSlot(name string) bool {
	for _, s := range Slots {
		if s == name {
			return true
		}
	}
	return false
}

// IsAttachableSlot reports whether a document may be attached to the slot.
func IsAttachableSlot(name string) bool { return attachableSlots[name] }

// Slot kinds reported by ResolveWork.
const (
	KindEmpty    = "empty"
	KindFile     = "file"
	KindAttached = "attached"
	KindBroken   = "broken"
	KindConflict = "conflict"
)

// Test-report results (SlotInfo.Result of the test-report slot).
const (
	ResultPass    = "pass"
	ResultFail    = "fail"
	ResultError   = "error"
	ResultUnknown = "unknown"
	ResultNone    = "none"
)

// SlotInfo is the resolution of one slot. Path is root-relative with forward
// slashes, empty unless Filled. Result is set only on the test-report slot.
type SlotInfo struct {
	Filled bool   `json:"filled"`
	Kind   string `json:"kind"`
	Path   string `json:"path"`
	// Abs is the absolute path with native separators, omitted when empty.
	Abs    string `json:"abs-path,omitempty"`
	Result string `json:"result,omitempty"`
}

// SlotMap maps slot name to its resolution. It marshals to JSON in canonical
// slot order.
type SlotMap map[string]SlotInfo

// MarshalJSON writes the slots in canonical order.
func (m SlotMap) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, name := range Slots {
		if i > 0 {
			buf.WriteByte(',')
		}
		k, _ := json.Marshal(name)
		v, err := json.Marshal(m[name])
		if err != nil {
			return nil, err
		}
		buf.Write(k)
		buf.WriteByte(':')
		buf.Write(v)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// PlanView is the item's plan as reported by `work --json`: research and spec
// are "" when undecided, test is [] when undecided.
type PlanView struct {
	Research string   `json:"research"`
	Spec     string   `json:"spec"`
	Test     []string `json:"test"`
}

// fieldSlot reports whether the slot's attachment is stored in the item's
// frontmatter field of the same name (spec and research) rather than in a
// pointer file.
func fieldSlot(slot string) bool { return slot == SlotSpec || slot == SlotResearch }

// slotField returns the item's plan field value behind a field slot.
func slotField(it *Item, slot string) string {
	if it == nil {
		return ""
	}
	switch slot {
	case SlotSpec:
		return it.Spec
	case SlotResearch:
		return it.Research
	}
	return ""
}

// WorkView is the machine-readable state of an item's work directory
// (`anthill backlog work <id> --json`). Dir is root-relative.
type WorkView struct {
	ID        string   `json:"id"`
	Status    string   `json:"status"`
	Stage     string   `json:"stage"`
	ClaimedBy string   `json:"claimed-by"`
	Verify    string   `json:"verify"`
	Dir       string   `json:"dir"`
	Root      string   `json:"root"`
	Exists    bool     `json:"exists"`
	Slots     SlotMap  `json:"slots"`
	Problems  []string `json:"problems"`
	// Plan is the item's plan fields; Acceptance is true when ## Acceptance
	// holds non-whitespace text.
	Plan       PlanView `json:"plan"`
	Acceptance bool     `json:"acceptance"`
	// AcceptanceLines is one string per top-level list item of ## Acceptance.
	AcceptanceLines []string `json:"acceptanceLines"`
}

// AcceptanceLines splits an ## Acceptance section into its top-level list
// items (`- `, `* ` or `N. ` at column 0). Marker stripped, text verbatim;
// indented continuation lines fold in joined by one space; text outside
// items is dropped. Without list items a non-blank section is one entry;
// a blank section gives an empty non-nil slice.
func AcceptanceLines(section string) []string {
	out := []string{}
	text := strings.ReplaceAll(section, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	if strings.TrimSpace(text) == "" {
		return out
	}
	cur := -1
	for _, line := range strings.Split(text, "\n") {
		if m := acceptanceItemRE.FindStringSubmatch(line); m != nil {
			out = append(out, strings.TrimRight(m[1], " \t"))
			cur = len(out) - 1
			continue
		}
		if cur >= 0 && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) {
			if t := strings.TrimSpace(line); t != "" {
				out[cur] = strings.TrimSpace(out[cur] + " " + t)
			}
			continue
		}
		if strings.TrimSpace(line) != "" {
			cur = -1
		}
	}
	if len(out) == 0 {
		out = append(out, strings.TrimSpace(text))
	}
	return out
}

var acceptanceItemRE = regexp.MustCompile(`^(?:[-*]|\d+\.) +(.*)$`)

func (s *Store) workRoot() string { return filepath.Join(s.dir(), WorkDir) }

// WorkDirPath is the absolute path of the item's work directory.
func (s *Store) WorkDirPath(it *Item) string { return filepath.Join(s.workRoot(), it.ID) }

func (s *Store) rel(abs string) string {
	r, err := filepath.Rel(s.root, abs)
	if err != nil {
		return filepath.ToSlash(abs)
	}
	return filepath.ToSlash(r)
}

// EnsureWorkDir creates the item's work directory, and work/.gitignore (`*`)
// when absent.
func (s *Store) EnsureWorkDir(it *Item) error {
	if err := os.MkdirAll(s.WorkDirPath(it), 0o755); err != nil {
		return err
	}
	ignore := filepath.Join(s.workRoot(), ".gitignore")
	if _, err := os.Stat(ignore); os.IsNotExist(err) {
		return os.WriteFile(ignore, []byte("*\n"), 0o644)
	}
	return nil
}

var resultRe = regexp.MustCompile(`^Result:\s*(pass|fail|error)\s*$`)

// parseResult returns the first `Result: pass|fail|error` line's value, or
// ResultUnknown.
func parseResult(data []byte) string {
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if m := resultRe.FindStringSubmatch(line); m != nil {
			return m[1]
		}
	}
	return ResultUnknown
}

// readAttachTarget returns the root-relative path held in an .attach file.
func readAttachTarget(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if t := strings.TrimSpace(line); t != "" {
			return t, nil
		}
	}
	return "", nil
}

// attachTargetOK reports whether target (root-relative) is an existing regular
// file inside the root.
func (s *Store) attachTargetOK(target string) bool {
	if target == "" || filepath.IsAbs(target) {
		return false
	}
	abs := filepath.Join(s.root, filepath.FromSlash(target))
	if r, err := filepath.Rel(s.root, abs); err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return false
	}
	info, err := os.Stat(abs)
	return err == nil && info.Mode().IsRegular()
}

// resolveSlot resolves one slot of the work directory dir. problem is a
// human line for a broken or conflicting slot.
//
// The spec and research slots take their attachment from the item's field of
// the same name (it), every other slot from a pointer file <slot>.attach. A
// non-empty <slot>.md together with a path in the field is a conflict.
func (s *Store) resolveSlot(it *Item, dir, slot string) (info SlotInfo, problem string) {
	md := filepath.Join(dir, slot+".md")
	att := filepath.Join(dir, slot+".attach")
	_, mdErr := os.Stat(md)
	hasMD := mdErr == nil
	var hasAtt bool
	var target string
	if fieldSlot(slot) {
		if v := slotField(it, slot); IsPlanPath(v) {
			hasAtt, target = true, v
		}
		if hasMD {
			if data, err := os.ReadFile(md); err != nil || len(bytes.TrimSpace(data)) == 0 {
				hasMD = false
			}
		}
	} else {
		_, attErr := os.Stat(att)
		hasAtt = attErr == nil
	}
	info = SlotInfo{Kind: KindEmpty}
	var readPath string
	switch {
	case hasMD && hasAtt:
		info.Kind = KindConflict
		if fieldSlot(slot) {
			problem = fmt.Sprintf("slot %s has both %s.md and the %s path %s", slot, slot, slot, target)
		} else {
			problem = fmt.Sprintf("slot %s has both %s.md and %s.attach", slot, slot, slot)
		}
	case hasAtt:
		if !fieldSlot(slot) {
			var err error
			target, err = readAttachTarget(att)
			if err != nil {
				target = ""
			}
		}
		if !s.attachTargetOK(target) {
			info.Kind = KindBroken
			problem = fmt.Sprintf("slot %s attachment target %q is missing", slot, target)
		} else {
			info.Kind, info.Filled, info.Path = KindAttached, true, target
			readPath = filepath.Join(s.root, filepath.FromSlash(target))
		}
	case hasMD:
		data, err := os.ReadFile(md)
		if err == nil && len(bytes.TrimSpace(data)) > 0 {
			info.Kind, info.Filled, info.Path = KindFile, true, s.rel(md)
			readPath = md
		}
	}
	if slot == SlotTestReport {
		info.Result = ResultNone
		if info.Filled {
			info.Result = ResultUnknown
			if data, err := os.ReadFile(readPath); err == nil {
				info.Result = parseResult(data)
			}
		}
	}
	return info, problem
}

// absPath returns p as a clean absolute path with native separators.
func (s *Store) absPath(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return filepath.Clean(p)
}

// ResolveWork reports the item's work directory and every slot.
func (s *Store) ResolveWork(it *Item) *WorkView {
	dir := s.WorkDirPath(it)
	v := &WorkView{
		ID: it.ID, Status: it.Status, Stage: it.Stage, ClaimedBy: it.ClaimedBy, Verify: it.Verify,
		Dir: s.rel(dir), Root: s.absPath(s.root), Slots: SlotMap{}, Problems: []string{},
		Plan: PlanView{Research: it.Research, Spec: it.Spec, Test: append([]string{}, it.Test...)},
	}
	v.Acceptance = strings.TrimSpace(it.Sections()["Acceptance"]) != ""
	v.AcceptanceLines = AcceptanceLines(it.Sections()["Acceptance"])
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		v.Exists = true
	}
	for _, slot := range Slots {
		info, problem := s.resolveSlot(it, dir, slot)
		if info.Path != "" {
			info.Abs = s.absPath(filepath.Join(s.root, filepath.FromSlash(info.Path)))
		}
		v.Slots[slot] = info
		if problem != "" {
			v.Problems = append(v.Problems, problem)
		}
	}
	return v
}

// FillReview sets it.ReviewFile: the root-relative file a human reads for the
// item's review reason. research-review and spec-review name the resolved
// slot path; every other reason (and an unfilled slot) names the item file.
// It does nothing for an item that needs no review.
func (s *Store) FillReview(it *Item) {
	it.ReviewFile = ""
	reason := it.ReviewReason()
	if reason == "" {
		return
	}
	slot := ""
	switch reason {
	case StageResearchReview:
		slot = SlotResearch
	case StageSpecReview:
		slot = SlotSpec
	}
	if slot != "" {
		if info := s.ResolveWork(it).Slots[slot]; info.Filled && info.Path != "" {
			it.ReviewFile = info.Path
			return
		}
	}
	it.ReviewFile = s.rel(s.absPath(it.Path))
}

// nextHistoryName returns the next free history/<slot>.<n>.md path.
func nextHistoryName(dir, slot string) (string, error) {
	hist := filepath.Join(dir, "history")
	if err := os.MkdirAll(hist, 0o755); err != nil {
		return "", err
	}
	for n := 1; ; n++ {
		p := filepath.Join(hist, slot+"."+strconv.Itoa(n)+".md")
		if _, err := os.Stat(p); os.IsNotExist(err) {
			return p, nil
		} else if err != nil {
			return "", err
		}
	}
}

// moveToHistory moves dir/name into dir/history/<slot>.<n>.md.
func moveToHistory(dir, slot, name string) error {
	dst, err := nextHistoryName(dir, slot)
	if err != nil {
		return err
	}
	return os.Rename(filepath.Join(dir, name), dst)
}

func checkSlot(slot string) error {
	if !IsSlot(slot) {
		return invalid("unknown slot %q (one of %s)", slot, strings.Join(Slots, ", "))
	}
	return nil
}

// InitWork creates the item's work directory (and work/.gitignore).
func (s *Store) InitWork(it *Item) error { return s.EnsureWorkDir(it) }

// ClearSlots moves each named slot's .md and .attach into history/ and logs one
// line per slot that held something. It reports the slots that were moved.
// It succeeds from any status.
func (s *Store) ClearSlots(it *Item, slots []string, by string) ([]string, error) {
	for _, slot := range slots {
		if err := checkSlot(slot); err != nil {
			return nil, err
		}
	}
	dir := s.WorkDirPath(it)
	var moved []string
	for _, slot := range slots {
		did := false
		if fieldSlot(slot) && IsPlanPath(slotField(it, slot)) {
			if slot == SlotSpec {
				it.Spec = ""
			} else {
				it.Research = ""
			}
			did = true
		}
		for _, name := range []string{slot + ".md", slot + ".attach"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
				if os.IsNotExist(err) {
					continue
				}
				return moved, err
			}
			if err := moveToHistory(dir, slot, name); err != nil {
				return moved, err
			}
			did = true
		}
		if did {
			moved = append(moved, slot)
			it.appendLog("work --clear "+slot, ResolveActor(by), "", "")
		}
	}
	if len(moved) == 0 {
		return nil, nil
	}
	return moved, s.Save(it)
}

// Attach points an attachable slot at an existing document. path is an
// absolute path (or relative to the process CWD); it must be a regular file
// inside the installation root. An existing <slot>.md is refused (conflict)
// unless replace, which moves it to history/ first. An existing <slot>.attach
// is overwritten. It succeeds from any status. It returns the stored
// root-relative path.
func (s *Store) Attach(it *Item, slot, path string, replace bool, by string) (string, error) {
	if err := checkSlot(slot); err != nil {
		return "", err
	}
	if !IsAttachableSlot(slot) {
		return "", invalid("slot %s cannot be attached (attachable: instructions, requirements, research, context, spec)", slot)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	root, err := filepath.Abs(s.root)
	if err != nil {
		return "", err
	}
	if eval, err := filepath.EvalSymlinks(abs); err == nil {
		abs = eval
	}
	if eval, err := filepath.EvalSymlinks(root); err == nil {
		root = eval
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("%w: attach target %s does not exist", ErrNotFound, path)
	}
	r, err := filepath.Rel(root, abs)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", invalid("attach target %s is outside the installation root", path)
	}
	if !info.Mode().IsRegular() {
		return "", invalid("attach target %s is not a regular file", path)
	}
	rel := filepath.ToSlash(r)
	if err := s.EnsureWorkDir(it); err != nil {
		return "", err
	}
	dir := s.WorkDirPath(it)
	md := filepath.Join(dir, slot+".md")
	if _, err := os.Stat(md); err == nil {
		if !replace {
			return "", fmt.Errorf("%w: slot %s already holds %s.md (use --replace to move it to history)", ErrConflict, slot, slot)
		}
		if err := moveToHistory(dir, slot, slot+".md"); err != nil {
			return "", err
		}
	}
	switch slot {
	case SlotSpec:
		it.Spec = rel
	case SlotResearch:
		it.Research = rel
	default:
		if err := os.WriteFile(filepath.Join(dir, slot+".attach"), []byte(rel+"\n"), 0o644); err != nil {
			return "", err
		}
	}
	it.appendLog("attach "+slot+" "+rel, ResolveActor(by), "", "")
	return rel, s.Save(it)
}

// Detach removes a slot's .attach file (not-found when absent). It succeeds
// from any status.
func (s *Store) Detach(it *Item, slot, by string) error {
	if err := checkSlot(slot); err != nil {
		return err
	}
	if !IsAttachableSlot(slot) {
		return invalid("slot %s cannot be attached (attachable: instructions, requirements, research, context, spec)", slot)
	}
	if fieldSlot(slot) {
		if !IsPlanPath(slotField(it, slot)) {
			return fmt.Errorf("%w: slot %s has no attachment", ErrNotFound, slot)
		}
		if slot == SlotSpec {
			it.Spec = ""
		} else {
			it.Research = ""
		}
		it.appendLog("detach "+slot, ResolveActor(by), "", "")
		return s.Save(it)
	}
	p := filepath.Join(s.WorkDirPath(it), slot+".attach")
	if err := os.Remove(p); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: slot %s has no attachment", ErrNotFound, slot)
		}
		return err
	}
	it.appendLog("detach "+slot, ResolveActor(by), "", "")
	return s.Save(it)
}

// SetStage sets (stage != "") or clears (clear) the item's stage. It succeeds
// from any status and whoever holds the claim; the actor (ResolveActor(by)) is
// recorded in the Log line. Setting the current value is a no-op (changed
// false, no Log line). The work directory is created. Unknown stages are a
// validation error.
func (s *Store) SetStage(it *Item, stage string, clear bool, by string) (bool, error) {
	if clear {
		stage = ""
	} else if !stages[stage] {
		return false, invalid("unknown stage %q (one of %s)", stage, strings.Join(StageNames(), ", "))
	}
	actor := ResolveActor(by)
	if err := s.EnsureWorkDir(it); err != nil {
		return false, err
	}
	if it.Stage == stage {
		return false, nil
	}
	it.Stage = stage
	if clear {
		it.appendLog("stage cleared", actor, "", "")
	} else {
		it.appendLog("stage "+stage, actor, "", "")
	}
	return true, s.Save(it)
}

// StageNames lists the legal stage values, sorted by loop order.
func StageNames() []string {
	return []string{
		StagePlan, StageResearch, StageResearchReview, StageExplore, StageSpec,
		StageSpecReview, StageImplement, StageWriteTests, StageRunTests,
		StageDeliver, StageEscalated,
	}
}

// validateWork checks every work directory: orphaned directories (warning),
// slots holding both .md and .attach, and attachments whose target is missing.
func (s *Store) validateWork(res *ValidateResult, prefix string) error {
	entries, err := os.ReadDir(s.workRoot())
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		resolved := false
		if k, err := ParseKey(name, prefix); err == nil && k.String() == name {
			taken, err := s.numberTaken(k.Number)
			if err != nil {
				return err
			}
			resolved = taken
		}
		if !resolved {
			res.Warnings = append(res.Warnings, Violation{ID: name, Rule: "work-orphan",
				Message: fmt.Sprintf("work/%s resolves to no item", name)})
		}
		dir := filepath.Join(s.workRoot(), name)
		for _, slot := range Slots {
			info, problem := s.resolveSlot(nil, dir, slot)
			switch info.Kind {
			case KindConflict:
				res.add(name, "slot-conflict", "%s", problem)
			case KindBroken:
				res.add(name, "attach-target", "%s", problem)
			}
		}
	}
	return nil
}

// StartInfo is the `start` object of `work --start --json` (F-IP-C31).
type StartInfo struct {
	Claimed         bool            `json:"claimed"`
	ClaimedByBefore string          `json:"claimed-by-before"`
	Placement       PlacementResult `json:"placement"`
	Bindings        *BindingsView   `json:"bindings"`
}

// StartedWork is the `work --json` object plus the `start` key.
type StartedWork struct {
	*WorkView
	Start StartInfo `json:"start"`
}

// LoopHandle is the claimant handle a task-loop run holds for an item.
func LoopHandle(key string) string { return "task-loop:" + key }

// StartWork is the task loop's preflight (F-IP-C31): it creates the work
// directory, records the claimant found, claims the item as task-loop:<KEY>
// unless it is already in-progress under that handle, verifies the placement
// and reads the bindings. It writes no stage. Placement and bindings problems
// are data in the result.
func (s *Store) StartWork(it *Item, p PlacementOptions) (*StartedWork, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := s.EnsureWorkDir(it); err != nil {
		return nil, err
	}
	handle := LoopHandle(it.ID)
	before := it.ClaimedBy
	if !(it.Status == StatusInProgress && it.ClaimedBy == handle) {
		claimed, err := s.Claim(it, handle, "", false)
		if err != nil {
			return nil, err
		}
		it = claimed
	}
	b, err := ReadBindings(s.root)
	if err != nil {
		return nil, err
	}
	return &StartedWork{
		WorkView: s.ResolveWork(it),
		Start: StartInfo{
			Claimed:         true,
			ClaimedByBefore: before,
			Placement:       VerifyPlacement(p),
			Bindings:        b,
		},
	}, nil
}
