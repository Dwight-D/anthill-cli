package backlog

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// Enum value sets for the item frontmatter schema (BACKLOG_V2_SPEC.md §1.1),
// owned by this CLI as the schema owner.
//
// change-type is deliberately absent here: its vocabulary is the project's
// domain, declared in workstreams.md frontmatter (`change-types`) and read via
// Store.changeTypeConfig. An undeclared change-type is a soft warning, never a
// hard rejection. The never-auto subset lives in the same config
// (`never-auto-change-types`).

// Lifecycle statuses (§2).
const (
	StatusNew        = "new"
	StatusTriaged    = "triaged"
	StatusInProgress = "in-progress"
	StatusValidation = "validation"
	StatusDone       = "done"
	StatusBlocked    = "blocked"
	StatusParked     = "parked"
	StatusDiscarded  = "discarded"
)

// Stage values: where a task-loop run currently is. Written only by the
// `stage` verb.
const (
	StagePlan           = "plan"
	StageResearch       = "research"
	StageResearchReview = "research-review"
	StageExplore        = "explore"
	StageSpec           = "spec"
	StageSpecReview     = "spec-review"
	StageImplement      = "implement"
	StageWriteTests     = "write-tests"
	StageRunTests       = "run-tests"
	StageDeliver        = "deliver"
	StageEscalated      = "escalated"
)

// Dispatch values (§2.1).
const (
	DispatchProposed    = "proposed"
	DispatchApproved    = "approved"
	DispatchFastTracked = "fast-tracked"
)

// Archive directory names under backlog/ (§1.3). They are never workstreams.
const (
	DoneDir      = "done"
	DiscardedDir = "discarded"
	IntakeDir    = "intake"
	// WorkDir holds the per-item task-loop work directories
	// (work/<KEY>/); it is never a workstream.
	WorkDir = "work"
)

var statuses = map[string]bool{
	StatusNew: true, StatusTriaged: true, StatusInProgress: true, StatusValidation: true,
	StatusDone: true, StatusBlocked: true, StatusParked: true, StatusDiscarded: true,
}

var stages = map[string]bool{
	StagePlan: true, StageResearch: true, StageResearchReview: true, StageExplore: true,
	StageSpec: true, StageSpecReview: true, StageImplement: true, StageWriteTests: true,
	StageRunTests: true, StageDeliver: true, StageEscalated: true,
}

var dispatches = map[string]bool{
	DispatchProposed: true, DispatchApproved: true, DispatchFastTracked: true,
}

var dispositions = map[string]bool{
	"auto": true, "design": true, "interactive": true, "open": true,
}

var priorities = map[string]bool{
	"high": true, "normal": true, "low": true,
}

var reporters = map[string]bool{
	"user": true, "supervisor": true, "worker": true,
}

var risks = map[string]bool{
	"additive": true, "reversible": true, "behavior-change": true, "subjective": true,
}

// EnumValues returns the legal values of an enum-typed frontmatter key, or nil
// when the key is not a closed enum.
func EnumValues(key string) map[string]bool {
	switch key {
	case "status":
		return statuses
	case "stage":
		return stages
	case "dispatch":
		return dispatches
	case "disposition":
		return dispositions
	case "priority":
		return priorities
	case "reporter":
		return reporters
	case "risk":
		return risks
	}
	return nil
}

// LegalValues returns the sorted legal values of an enum-typed key.
func LegalValues(key string) []string {
	var vals []string
	for v := range EnumValues(key) {
		vals = append(vals, v)
	}
	sort.Strings(vals)
	return vals
}

// illegalEnum is the single formatter of the exit-3 illegal-value error: it
// names the key, the rejected value and the full legal set.
func illegalEnum(key, value string) error {
	return invalid("illegal %s %q (legal: %s)", key, value, strings.Join(LegalValues(key), ", "))
}

// illegalWorkstream is the exit-3 error for a workstream outside the
// installation's configured set.
func (s *Store) illegalWorkstream(ws string) error {
	list, _ := s.Workstreams()
	return invalid("illegal workstream %q (legal: %s)", ws, strings.Join(list, ", "))
}

// settableKeys are the free frontmatter keys mutable via `backlog set` (§6.5).
// status and dispatch move only through their verbs; the timestamps, claim
// fields and reporter are CLI-owned.
var settableKeys = map[string]bool{
	"title": true, "summary": true, "value": true, "source": true, "hint": true,
	"note": true, "priority": true, "disposition": true, "change-type": true,
	"risk": true, "verify": true, "workstream": true,
}

// SectionOrder is the canonical order of the item body's "## " sections (§1.2).
var SectionOrder = []string{"Description", "Acceptance", "Triage", "Plan", "Evidence", "Log"}

// Plan field vocabularies (BACKLOG_V2_SPEC.md §1.1). research and spec hold
// either one of their keywords or a root-relative file path.
var (
	// ResearchKeywords are the legal non-path values of `research`.
	ResearchKeywords = []string{"none", "needed"}
	// SpecKeywords are the legal non-path values of `spec`.
	SpecKeywords = []string{"brief", "full"}
	// TestModes are the legal entries of `test`.
	TestModes = []string{"none", "build", "manual", "unit", "http", "unity-play", "ui-flow"}
	// TestedModes are the test modes that put an item on the tested path.
	TestedModes = []string{"unit", "http", "unity-play", "ui-flow"}
)

// PlanFields lists the plan frontmatter keys in schema order.
var PlanFields = []string{"research", "spec", "test"}

func inList(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// IsTestMode reports whether m is a legal `test` entry.
func IsTestMode(m string) bool { return inList(TestModes, m) }

// IsTestedMode reports whether m is a test mode that puts the item on the
// tested path.
func IsTestedMode(m string) bool { return inList(TestedModes, m) }

// IsPlanKeyword reports whether v is a keyword of the plan field (research or
// spec).
func IsPlanKeyword(field, v string) bool {
	switch field {
	case "research":
		return inList(ResearchKeywords, v)
	case "spec":
		return inList(SpecKeywords, v)
	}
	return false
}

// IsPlanPath reports whether v, held in a research or spec field, is a path
// rather than a keyword: it is no keyword of either field and has the shape
// of a relative forward-slash path (no spaces, a separator or a dot).
func IsPlanPath(v string) bool {
	if v == "" || inList(ResearchKeywords, v) || inList(SpecKeywords, v) {
		return false
	}
	if strings.ContainsAny(v, " \t\r\n") {
		return false
	}
	return strings.ContainsAny(v, "/.")
}

// PlanProblems lists the plan-value violations of the item's plan fields.
func (it *Item) PlanProblems() []string {
	var out []string
	check := func(field, v string) {
		switch {
		case v == "":
		case IsPlanKeyword(field, v):
		case !IsPlanPath(v):
			out = append(out, fmt.Sprintf("illegal %s %q (legal: %s or a path)", field, v, strings.Join(planKeywords(field), ", ")))
		case filepath.IsAbs(v) || strings.HasPrefix(v, "/") || v == ".." || strings.HasPrefix(v, "../") || strings.Contains(v, "/../") || strings.Contains(v, "\\"):
			out = append(out, fmt.Sprintf("%s path %q must be root-relative with forward slashes", field, v))
		}
	}
	check("research", it.Research)
	check("spec", it.Spec)
	seen := map[string]bool{}
	for _, m := range it.Test {
		switch {
		case !IsTestMode(m):
			out = append(out, fmt.Sprintf("illegal test mode %q (legal: %s)", m, strings.Join(TestModes, ", ")))
		case seen[m]:
			out = append(out, fmt.Sprintf("duplicate test mode %q", m))
		}
		seen[m] = true
	}
	if seen["none"] && len(it.Test) > 1 {
		out = append(out, "test mode none appears only alone")
	}
	return out
}

func planKeywords(field string) []string {
	if field == "research" {
		return ResearchKeywords
	}
	return SpecKeywords
}
