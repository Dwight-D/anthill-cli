package backlog

import (
	"fmt"
	"strings"

	"github.com/Dwight-D/anthill-cli/internal/mdfile"
)

// PlanOptions are the inputs of `anthill backlog plan`. Empty strings and nil
// slices mean "not given".
type PlanOptions struct {
	Research      string
	Spec          string
	Test          []string
	Clear         []string
	PlanText      string // appended as one entry to ## Plan
	PlanTextSet   bool   // a plan file was given (an empty text is exit 3)
	Acceptance    string // written to ## Acceptance only when that is empty
	AcceptanceSet bool
	Force         bool
}

func sameTest(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	m := map[string]int{}
	for _, x := range a {
		m[x]++
	}
	for _, x := range b {
		m[x]--
	}
	for _, n := range m {
		if n != 0 {
			return false
		}
	}
	return true
}

// ParseTestModes splits a comma-separated mode list and validates it.
func ParseTestModes(v string) ([]string, error) {
	var out []string
	for _, m := range strings.Split(v, ",") {
		out = append(out, strings.TrimSpace(m))
	}
	probs := (&Item{Test: out}).PlanProblems()
	if len(probs) > 0 {
		return nil, invalid("%s", probs[0])
	}
	return out, nil
}

// Plan applies the plan options to the item (BACKLOG_V2_SPEC.md §6.5): field
// flags fill only undecided fields (a different decided value is a conflict
// unless Force), --clear empties fields, the plan text is appended to ## Plan
// and the acceptance text is written only to an empty ## Acceptance. The call
// is atomic: every refusal is raised before anything is changed. One Log line
// lists what changed; a call that changes nothing writes nothing. It reports
// whether anything changed.
func (s *Store) Plan(it *Item, o PlanOptions, by string) (bool, error) {
	actor := ResolveActor(by)
	if o.Research != "" && !inList(ResearchKeywords, o.Research) {
		return false, invalid("illegal research %q (legal: %s; paths are written by 'attach')", o.Research, strings.Join(ResearchKeywords, ", "))
	}
	if o.Spec != "" && !inList(SpecKeywords, o.Spec) {
		return false, invalid("illegal spec %q (legal: %s; paths are written by 'attach')", o.Spec, strings.Join(SpecKeywords, ", "))
	}
	if len(o.Test) > 0 {
		if probs := (&Item{Test: o.Test}).PlanProblems(); len(probs) > 0 {
			return false, invalid("%s", probs[0])
		}
	}
	for _, f := range o.Clear {
		if !inList(PlanFields, f) {
			return false, invalid("cannot clear %q (one of %s)", f, strings.Join(PlanFields, ", "))
		}
	}
	if o.PlanTextSet && strings.TrimSpace(o.PlanText) == "" {
		return false, invalid("plan file is empty")
	}
	if o.AcceptanceSet && strings.TrimSpace(o.Acceptance) == "" {
		return false, invalid("acceptance file is empty")
	}

	// Work on a copy of the field values so refusals leave the item untouched.
	research, spec := it.Research, it.Spec
	test := append([]string(nil), it.Test...)
	var changes []string
	cleared := map[string]bool{}
	for _, f := range o.Clear {
		if cleared[f] {
			continue
		}
		cleared[f] = true
		switch f {
		case "research":
			if research != "" {
				research = ""
				changes = append(changes, "research=")
			}
		case "spec":
			if spec != "" {
				spec = ""
				changes = append(changes, "spec=")
			}
		case "test":
			if len(test) > 0 {
				test = nil
				changes = append(changes, "test=")
			}
		}
	}
	conflict := func(field, cur string) error {
		return fmt.Errorf("%w: %s of %s already holds %q (--force overwrites)", ErrConflict, field, it.ID, cur)
	}
	setStr := func(field string, cur *string, v string) error {
		if v == "" || *cur == v {
			return nil
		}
		if *cur != "" && !o.Force {
			return conflict(field, *cur)
		}
		*cur = v
		changes = append(changes, field+"="+v)
		return nil
	}
	if err := setStr("research", &research, o.Research); err != nil {
		return false, err
	}
	if err := setStr("spec", &spec, o.Spec); err != nil {
		return false, err
	}
	if len(o.Test) > 0 && !sameTest(test, o.Test) {
		if len(test) > 0 && !o.Force {
			return false, conflict("test", strings.Join(test, ","))
		}
		test = append([]string(nil), o.Test...)
		changes = append(changes, "test="+strings.Join(test, ","))
	}
	writeAcceptance := false
	if o.AcceptanceSet {
		if strings.TrimSpace(it.Sections()["Acceptance"]) != "" {
			return false, fmt.Errorf("%w: ## Acceptance of %s is not empty", ErrConflict, it.ID)
		}
		writeAcceptance = true
	}
	if o.PlanTextSet {
		changes = append(changes, "note")
	}
	if writeAcceptance {
		changes = append(changes, "acceptance")
	}
	if len(changes) == 0 {
		return false, nil
	}

	it.Research, it.Spec, it.Test = research, spec, test
	if o.PlanTextSet {
		it.Body = mdfile.AppendToSection(it.Body, "Plan",
			"**"+Stamp()+"** — "+actor+"\n"+strings.TrimSpace(o.PlanText), SectionOrder)
	}
	if writeAcceptance {
		it.Body = mdfile.ReplaceSection(it.Body, "Acceptance", strings.TrimSpace(o.Acceptance), SectionOrder)
	}
	it.appendLog("plan "+strings.Join(changes, " "), actor, "", "")
	return true, s.Save(it)
}
