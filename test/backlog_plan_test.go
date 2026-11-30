package e2e_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// Tests for the item plan (spec-item-plan.md §2, §3.1, §3.4, §6.1): plan
// fields, the plan verb, set refusal, the ## Plan section, validation rule
// plan-value, and the schema 4 -> 5 migration.

func planItem(t *testing.T, root string, n int, extra map[string]string, body string) string {
	t.Helper()
	f := readyFields("P", "cli")
	for k, v := range extra {
		f[k] = v
	}
	writeItem(t, root, "cli", n, "p", f, body)
	return itemPath(root, "cli", n, "p")
}

// TestPlanFillsFieldsAndLogs covers F-IP-C10, F-IP-C16, F-IP-F03, F-IP-C17:
// the verb writes the fields (test in flow style), appends one Log line, and
// --json prints the item.
func TestPlanFillsFieldsAndLogs(t *testing.T) {
	root := mkTree(t)
	p := planItem(t, root, 1, nil, "## Log\n")
	r := runIn(t, root, "backlog", "plan", key(1), "--research", "needed", "--spec", "full", "--test", "unit,http", "--by", "me")
	wantExit(t, r, 0)
	fm := readFrontmatter(t, p)
	if fm["research"] != "needed" || fm["spec"] != "full" {
		t.Fatalf("frontmatter = %v", fm)
	}
	body := readAll(t, p)
	wantContains(t, body, "test: [unit, http]", "test serialised in flow style")
	wantContains(t, body, "plan research=needed spec=full test=unit,http by me", "Log line")
	if n := strings.Count(body, "plan research="); n != 1 {
		t.Fatalf("plan Log lines = %d, want 1", n)
	}

	root = mkTree(t)
	planItem(t, root, 1, nil, "## Log\n")
	r = runIn(t, root, "--json", "backlog", "plan", key(1), "--test", "none")
	wantExit(t, r, 0)
	if obj := jsonObj(t, r.stdout); obj["id"] != key(1) {
		t.Fatalf("plan --json = %s", r.stdout)
	}
}

// TestPlanUsageErrors covers F-IP-C10, F-IP-C11, F-IP-F03: no flag, an
// illegal value, a path value, and none with company are exit 3 and write
// nothing; an unknown item is exit 4.
func TestPlanUsageErrors(t *testing.T) {
	root := mkTree(t)
	p := planItem(t, root, 1, nil, "## Log\n")
	before := readAll(t, p)
	cases := map[string][]string{
		"no flag":          {},
		"bad research":     {"--research", "maybe"},
		"bad spec":         {"--spec", "huge"},
		"path as spec":     {"--spec", "docs/s.md"},
		"path as research": {"--research", "docs/r.md"},
		"bad test mode":    {"--test", "bogus"},
		"none with others": {"--test", "none,unit"},
		"duplicate mode":   {"--test", "unit,unit"},
		"bad clear":        {"--clear", "verify"},
	}
	for name, extra := range cases {
		r := runIn(t, root, append([]string{"backlog", "plan", key(1)}, extra...)...)
		if r.exit != 3 {
			t.Fatalf("%s: exit = %d, want 3\nstderr: %s", name, r.exit, r.stderr)
		}
	}
	if readAll(t, p) != before {
		t.Fatal("refused plan calls must not write")
	}
	wantExit(t, runIn(t, root, "backlog", "plan", key(99), "--research", "none"), 4)
}

// TestPlanFillOnly covers F-IP-C12: a different decided value is exit 5 naming
// the field and its value, the call is atomic across flags, the same value is
// a silent no-op, and --force overwrites.
func TestPlanFillOnly(t *testing.T) {
	root := mkTree(t)
	p := planItem(t, root, 1, map[string]string{"spec": "full"}, "## Log\n")

	r := runIn(t, root, "backlog", "plan", key(1), "--research", "none", "--spec", "brief")
	wantExit(t, r, 5)
	wantContains(t, r.stderr, "spec", "refusal names the field")
	wantContains(t, r.stderr, "full", "refusal names the current value")
	fm := readFrontmatter(t, p)
	if fm["spec"] != "full" || fm["research"] != "" {
		t.Fatalf("atomic refusal wrote something: %v", fm)
	}

	before := readAll(t, p)
	wantExit(t, runIn(t, root, "backlog", "plan", key(1), "--spec", "full"), 0)
	if readAll(t, p) != before {
		t.Fatal("same value must change nothing and append no Log line")
	}

	wantExit(t, runIn(t, root, "backlog", "plan", key(1), "--spec", "brief", "--force", "--by", "me"), 0)
	if readFrontmatter(t, p)["spec"] != "brief" {
		t.Fatal("--force must overwrite")
	}
	wantContains(t, readAll(t, p), "plan spec=brief", "Log line after force")
}

// TestPlanClear covers F-IP-C13 and the F-IP-C16 `research=` form.
func TestPlanClear(t *testing.T) {
	root := mkTree(t)
	p := planItem(t, root, 1, map[string]string{"research": "needed", "spec": "full", "test": "[unit]"}, "## Log\n")
	wantExit(t, runIn(t, root, "backlog", "plan", key(1), "--clear", "research", "--clear", "test", "--by", "me"), 0)
	fm := readFrontmatter(t, p)
	if fm["research"] != "" || fm["test"] != "" || fm["spec"] != "full" {
		t.Fatalf("after clear: %v", fm)
	}
	wantContains(t, readAll(t, p), "plan research= test= by me", "Log line for cleared fields")
}

// TestPlanAnyStatus covers F-IP-C10: the verb succeeds from any status.
func TestPlanAnyStatus(t *testing.T) {
	root := mkTree(t)
	for i, st := range []string{"new", "triaged", "in-progress", "validation", "blocked", "parked", "done", "discarded"} {
		n := i + 1
		writeAtStatus(t, root, n, "s-"+st, st)
		wantExit(t, runIn(t, root, "backlog", "plan", key(n), "--research", "none", "--by", "someone-else"), 0)
	}
}

// TestSetRefusesPlanKeys covers F-IP-C18.
func TestSetRefusesPlanKeys(t *testing.T) {
	root := mkTree(t)
	p := planItem(t, root, 1, nil, "## Log\n")
	before := readAll(t, p)
	for _, kv := range []string{"research=none", "spec=brief", "test=unit"} {
		r := runIn(t, root, "backlog", "set", key(1), kv)
		wantExit(t, r, 3)
		wantContains(t, r.stderr, "plan", "set refusal names the plan verb")
	}
	if readAll(t, p) != before {
		t.Fatal("refused set must not write")
	}
}

// TestPlanFileAppendsEntries covers F-IP-C14, F-IP-C41 and F-IP-F10: each
// --plan-file call appends one entry (header line with timestamp and actor) to
// ## Plan, which sits between ## Triage and ## Evidence; an empty file is
// exit 3; the Log line carries note.
func TestPlanFileAppendsEntries(t *testing.T) {
	root := mkTree(t)
	p := planItem(t, root, 1, nil, "## Description\nd\n\n## Triage\nt\n\n## Evidence\ne\n\n## Log\n")
	entry1 := mkDoc(t, root, "scratch/e1.md", "Approach: a\nLook at: b\nValidation: unit\nOpen questions: none.\n\n")
	entry2 := mkDoc(t, root, "scratch/e2.md", "Approach: second entry\nLook at: c\nValidation: build\nOpen questions: none.\n")
	empty := mkDoc(t, root, "scratch/empty.md", "  \n\n")

	wantExit(t, runIn(t, root, "backlog", "plan", key(1), "--plan-file", empty), 3)
	wantExit(t, runIn(t, root, "backlog", "plan", key(1), "--plan-file", entry1, "--by", "task-loop:ANT-1"), 0)
	wantExit(t, runIn(t, root, "backlog", "plan", key(1), "--plan-file", entry2, "--by", "task-loop:ANT-1"), 0)

	body := readAll(t, p)
	iTriage, iPlan, iEvidence := strings.Index(body, "## Triage"), strings.Index(body, "## Plan"), strings.Index(body, "## Evidence")
	if !(iTriage >= 0 && iTriage < iPlan && iPlan < iEvidence) {
		t.Fatalf("## Plan not between ## Triage and ## Evidence:\n%s", body)
	}
	plan := body[iPlan:iEvidence]
	if n := strings.Count(plan, "— task-loop:ANT-1"); n != 2 {
		t.Fatalf("plan entries = %d, want 2:\n%s", n, plan)
	}
	if strings.Index(plan, "Approach: a") > strings.Index(plan, "Approach: second entry") {
		t.Fatalf("entries must append in call order:\n%s", plan)
	}
	wantContains(t, plan, "**20", "entry header carries an RFC3339 timestamp")
	wantContains(t, body, "note by task-loop:ANT-1", "Log line notes the entry")
}

// TestPlanAcceptanceFile covers F-IP-C15: written only into an empty
// ## Acceptance; a non-empty section is exit 5 even with --force.
func TestPlanAcceptanceFile(t *testing.T) {
	root := mkTree(t)
	p := planItem(t, root, 1, nil, "## Description\nd\n\n## Acceptance\n\n## Log\n")
	draft := mkDoc(t, root, "scratch/acc.md", "- it works\n- it is tested\n\n")

	wantExit(t, runIn(t, root, "backlog", "plan", key(1), "--acceptance-file", draft, "--by", "me"), 0)
	body := readAll(t, p)
	i := strings.Index(body, "## Acceptance")
	wantContains(t, body[i:], "- it works", "acceptance written under its heading")
	wantContains(t, body, "acceptance", "Log line")

	after := readAll(t, p)
	other := mkDoc(t, root, "scratch/acc2.md", "- different\n")
	wantExit(t, runIn(t, root, "backlog", "plan", key(1), "--acceptance-file", other), 5)
	wantExit(t, runIn(t, root, "backlog", "plan", key(1), "--acceptance-file", other, "--force"), 5)
	if readAll(t, p) != after {
		t.Fatal("refused acceptance write must not change the item")
	}
}

// TestPlanShownAndListed covers F-IP-C40 and F-IP-C41: show prints the plan
// fields, list --fields accepts them, and a new item's skeleton has ## Plan
// between ## Triage and ## Evidence.
func TestPlanShownAndListed(t *testing.T) {
	root := mkTree(t)
	planItem(t, root, 1, map[string]string{"research": "needed", "test": "[unit]"}, "## Log\n")
	r := runIn(t, root, "backlog", "show", key(1))
	wantExit(t, r, 0)
	wantContains(t, r.stdout, "needed", "show research")
	wantContains(t, r.stdout, "unit", "show test")
	r = runIn(t, root, "backlog", "list", "--fields", "id,research,spec,test")
	wantExit(t, r, 0)
	wantContains(t, r.stdout, "needed", "list --fields research")

	newID(t, root, "Fresh")
	body := readAll(t, findItemPath(t, root, "intake", 2))
	iT, iP, iE := strings.Index(body, "## Triage"), strings.Index(body, "## Plan"), strings.Index(body, "## Evidence")
	if !(iT >= 0 && iT < iP && iP < iE) {
		t.Fatalf("new skeleton lacks ## Plan between Triage and Evidence:\n%s", body)
	}
}

// TestValidatePlanValue covers F-IP-C42 (plan-value): a keyword outside the
// vocabulary, a test entry outside the modes, a duplicate, and none with
// company are violations; legal values are not.
func TestValidatePlanValue(t *testing.T) {
	root := mkTree(t)
	planItem(t, root, 1, map[string]string{"research": "maybe"}, "")
	planItem(t, root, 2, map[string]string{"spec": "huge"}, "")
	planItem(t, root, 3, map[string]string{"test": "[bogus]"}, "")
	planItem(t, root, 4, map[string]string{"test": "[unit, unit]"}, "")
	planItem(t, root, 5, map[string]string{"test": "[none, unit]"}, "")
	mkDoc(t, root, "docs/s.md", "s\n")
	planItem(t, root, 6, map[string]string{"research": "none", "spec": "docs/s.md", "test": "[unit, http]"}, "")
	planItem(t, root, 7, map[string]string{"research": "needed", "spec": "full", "test": "[none]"}, "")

	r := runIn(t, root, "backlog", "validate")
	wantExit(t, r, 3)
	for n := 1; n <= 5; n++ {
		wantContains(t, r.stdout, key(n)+": plan-value: ", "validate stdout")
	}
	for _, n := range []int{6, 7} {
		if strings.Contains(r.stdout, key(n)+": plan-value") {
			t.Fatalf("legal plan reported for %s:\n%s", key(n), r.stdout)
		}
	}
}

// TestMigrateV4ToV5 covers §6.1: spec.attach and research.attach pointers move
// into the item fields and are deleted (only for existing items); other
// pointer files stay; schema 5 is stamped; a second run changes nothing; a
// schema-4 tree is refused until migrated.
func TestMigrateV4ToV5(t *testing.T) {
	root := mkTree(t)
	writeRaw(t, filepath.Join(backlogDir(root), "workstreams.md"),
		"---\nschema: 4\nkey-prefix: "+testPrefix+"\nsweep-order: bugs, cli, dev, process\n---\n")
	writeAtStatus(t, root, 1, "live", "in-progress")
	writeAtStatus(t, root, 2, "other", "in-progress")
	mkDoc(t, root, "docs/s.md", "s\n")
	mkDoc(t, root, "docs/r.md", "r\n")
	w1 := ".anthill/backlog/work/" + key(1) + "/"
	mkDoc(t, root, w1+"spec.attach", "docs/s.md\n")
	mkDoc(t, root, w1+"research.attach", "docs/r.md\n")
	mkDoc(t, root, w1+"context.attach", "docs/s.md\n")
	orphan := mkDoc(t, root, ".anthill/backlog/work/ANT-9/spec.attach", "docs/s.md\n")

	r := runIn(t, root, "backlog", "validate")
	wantExit(t, r, 6)
	wantContains(t, r.stderr, "anthill backlog migrate", "validate stderr")

	r = runIn(t, root, "backlog", "migrate")
	wantExit(t, r, 0)
	wantContains(t, readAll(t, filepath.Join(backlogDir(root), "workstreams.md")), "schema: 5", "schema stamp")
	fm := readFrontmatter(t, itemPath(root, "cli", 1, "live"))
	if fm["spec"] != "docs/s.md" || fm["research"] != "docs/r.md" {
		t.Fatalf("migrated fields = spec %q research %q", fm["spec"], fm["research"])
	}
	wantFileGone(t, filepath.Join(workDirOf(root, 1), "spec.attach"))
	wantFileGone(t, filepath.Join(workDirOf(root, 1), "research.attach"))
	wantFilePresent(t, filepath.Join(workDirOf(root, 1), "context.attach"))
	wantFilePresent(t, orphan)
	if fm := readFrontmatter(t, itemPath(root, "cli", 2, "other")); fm["spec"] != "" || fm["research"] != "" {
		t.Fatalf("item without pointers gained fields: %v", fm)
	}

	snap := snapshot(t, root)
	wantExit(t, runIn(t, root, "backlog", "migrate"), 0)
	for p, c := range snap {
		if readAll(t, p) != c {
			t.Fatalf("second migrate modified %s", p)
		}
	}
}
