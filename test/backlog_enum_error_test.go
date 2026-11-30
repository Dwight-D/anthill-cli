package e2e_test

import "testing"

// TestSetIllegalEnumNamesLegalSet covers ANT-33: an exit-3 illegal enum value
// from `backlog set` names the key, the rejected value and the sorted legal set.
func TestSetIllegalEnumNamesLegalSet(t *testing.T) {
	cases := []struct{ pair, want string }{
		{"disposition=build", `illegal disposition "build" (legal: auto, design, interactive, open)`},
		{"risk=bogus", `illegal risk "bogus" (legal: additive, behavior-change, reversible, subjective)`},
		{"priority=urgent", `illegal priority "urgent" (legal: high, low, normal)`},
		{"workstream=ghoststream", `illegal workstream "ghoststream" (legal: bugs, cli, dev, process)`},
	}
	for _, c := range cases {
		root := mkTree(t)
		writeItem(t, root, "cli", 1, "enum-item", readyFields("Enum item", "cli"), "body")
		r := runIn(t, root, "backlog", "set", key(1), c.pair)
		wantExit(t, r, 3)
		wantContains(t, r.stderr, c.want, "set "+c.pair+" stderr")
	}
}

// TestSetChangeTypeNotRejected covers change-type, which is not a closed enum:
// an undeclared value is accepted (a soft validate warning, never exit 3).
func TestSetChangeTypeNotRejected(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "ct-item", readyFields("Ct item", "cli"), "body")
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "change-type=whatever"), 0)
}

// TestTriageIllegalEnumNamesLegalSet covers triage rejections naming the legal set.
func TestTriageIllegalEnumNamesLegalSet(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "intake", 1, "t", newFields("T"), "")
	base := []string{"summary=s", "change-type=doc", "verify=go test"}
	r := runIn(t, root, append([]string{"backlog", "triage", key(1), "workstream=cli", "risk=additive", "disposition=build"}, base...)...)
	wantExit(t, r, 3)
	wantContains(t, r.stderr, `illegal disposition "build" (legal: auto, design, interactive, open)`, "triage disposition stderr")

	r = runIn(t, root, append([]string{"backlog", "triage", key(1), "workstream=ghoststream", "risk=additive", "disposition=auto"}, base...)...)
	wantExit(t, r, 3)
	wantContains(t, r.stderr, `illegal workstream "ghoststream" (legal: bugs, cli, dev, process)`, "triage workstream stderr")
}

// TestNewIllegalPriorityListsLegal covers `new --priority`: rejected as a usage
// error (exit 2) that lists the legal values.
func TestNewIllegalPriorityListsLegal(t *testing.T) {
	root := mkTree(t)
	r := runIn(t, root, "backlog", "new", "--title", "T", "--value", "v", "--priority", "urgent")
	wantExit(t, r, 2)
	wantContains(t, r.stderr, "high|normal|low", "new --priority stderr")
}
