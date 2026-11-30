package e2e_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var workSlots = []string{"instructions", "requirements", "research", "context", "spec", "api", "tests", "test-report"}

// workJSON runs `backlog work --json` for item n and decodes the object.
func workJSON(t *testing.T, root string, n int, extra ...string) map[string]any {
	t.Helper()
	args := append([]string{"--json", "backlog", "work", key(n)}, extra...)
	r := runIn(t, root, args...)
	wantExit(t, r, 0)
	return jsonObj(t, r.stdout)
}

func slotOf(t *testing.T, obj map[string]any, slot string) map[string]any {
	t.Helper()
	slots, ok := obj["slots"].(map[string]any)
	if !ok {
		t.Fatalf("no slots object: %v", obj)
	}
	s, ok := slots[slot].(map[string]any)
	if !ok {
		t.Fatalf("slot %q missing: %v", slot, slots)
	}
	return s
}

func workItem(t *testing.T, root string) {
	t.Helper()
	f := withField(claimedFields("W", "cli"), "stage", "spec-review")
	writeItem(t, root, "cli", 1, "w", f, "## Log\n")
}

// TestWorkJSONShape covers spec §5.4: every slot key is always present (in
// loop order), unset values are empty strings, problems is an empty array, and
// the root-relative dir is reported even before the directory exists.
func TestWorkJSONShape(t *testing.T) {
	root := mkTree(t)
	workItem(t, root)
	r := runIn(t, root, "--json", "backlog", "work", key(1))
	wantExit(t, r, 0)
	obj := jsonObj(t, r.stdout)
	for k, want := range map[string]any{
		"id": key(1), "status": "in-progress", "stage": "spec-review",
		"claimed-by": "worker-a", "verify": "go test ./...",
		"dir": ".anthill/backlog/work/" + key(1), "exists": false,
	} {
		if obj[k] != want {
			t.Fatalf("%s = %v, want %v\n%s", k, obj[k], want, r.stdout)
		}
	}
	if probs, ok := obj["problems"].([]any); !ok || len(probs) != 0 {
		t.Fatalf("problems = %v, want []", obj["problems"])
	}
	last := -1
	for _, s := range workSlots {
		i := strings.Index(r.stdout, "\""+s+"\"")
		if i < 0 || i < last {
			t.Fatalf("slot %q missing or out of order in:\n%s", s, r.stdout)
		}
		last = i
		sl := slotOf(t, obj, s)
		if sl["filled"] != false || sl["kind"] != "empty" || sl["path"] != "" {
			t.Fatalf("slot %s = %v, want empty", s, sl)
		}
	}
	if slotOf(t, obj, "test-report")["result"] != "none" {
		t.Fatalf("empty test-report result = %v, want none", slotOf(t, obj, "test-report"))
	}
	if _, ok := slotOf(t, obj, "spec")["result"]; ok {
		t.Fatal("result belongs to test-report only")
	}
	// An item with no stage, claim or verify reports empty strings.
	writeItem(t, root, "intake", 2, "bare", newFields("Bare"), "")
	bare := workJSON(t, root, 2)
	for _, k := range []string{"stage", "claimed-by", "verify"} {
		if bare[k] != "" {
			t.Fatalf("bare %s = %v, want empty string", k, bare[k])
		}
	}
}

// TestWorkKinds covers the kind values and the problems list: file, attached,
// broken (missing target), conflict (both forms), and whitespace-only = empty.
func TestWorkKinds(t *testing.T) {
	root := mkTree(t)
	// The spec attachment is a path in the item field (F-IP-C22).
	writeItem(t, root, "cli", 1, "w", withField(withField(claimedFields("W", "cli"), "stage", "spec-review"), "spec", "docs/s.md"), "## Log\n")
	mkDoc(t, root, "docs/s.md", "spec\n")
	mkDoc(t, root, ".anthill/backlog/work/"+key(1)+"/research.md", "findings\n")
	mkDoc(t, root, ".anthill/backlog/work/"+key(1)+"/context.attach", "docs/s.md\n")
	mkDoc(t, root, ".anthill/backlog/work/"+key(1)+"/requirements.attach", "docs/missing.md\n")
	mkDoc(t, root, ".anthill/backlog/work/"+key(1)+"/spec.md", "inline\n")
	mkDoc(t, root, ".anthill/backlog/work/"+key(1)+"/instructions.md", "  \n\n")
	mkDoc(t, root, ".anthill/backlog/work/"+key(1)+"/api.md", "")

	obj := workJSON(t, root, 1)
	if obj["exists"] != true {
		t.Fatalf("exists = %v, want true", obj["exists"])
	}
	want := map[string][3]any{ // kind, filled, path
		"research":     {"file", true, ".anthill/backlog/work/" + key(1) + "/research.md"},
		"context":      {"attached", true, "docs/s.md"},
		"requirements": {"broken", false, ""},
		"spec":         {"conflict", false, ""},
		"instructions": {"empty", false, ""},
		"api":          {"empty", false, ""},
		"tests":        {"empty", false, ""},
	}
	for slot, w := range want {
		s := slotOf(t, obj, slot)
		if s["kind"] != w[0] || s["filled"] != w[1] || s["path"] != w[2] {
			t.Fatalf("slot %s = %v, want kind=%v filled=%v path=%q", slot, s, w[0], w[1], w[2])
		}
	}
	probs := obj["problems"].([]any)
	if len(probs) != 2 {
		t.Fatalf("problems = %v, want 2", probs)
	}
	joined := probs[0].(string) + "\n" + probs[1].(string)
	wantContains(t, joined, "slot spec", "problems")
	wantContains(t, joined, "slot requirements attachment target \"docs/missing.md\" is missing", "problems")

	// Human output: one line per slot, the stage, and problems on stderr.
	r := runIn(t, root, "backlog", "work", key(1))
	wantExit(t, r, 0)
	for _, s := range workSlots {
		wantContains(t, r.stdout, s, "human output")
	}
	wantContains(t, r.stdout, "attached", "human output")
	wantContains(t, r.stdout, "docs/s.md", "human output")
	wantContains(t, r.stdout, "stage spec-review", "human output")
	wantContains(t, r.stderr, "problem: ", "human output stderr")
}

// TestWorkTestReportResult covers `result` parsing: the first
// `Result: pass|fail|error` line wins, anything else is unknown, an empty
// slot is none.
func TestWorkTestReportResult(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"pass", "# Report\n\nResult: pass\n", "pass"},
		{"fail", "Result: fail\n", "fail"},
		{"error", "intro\nResult:   error  \n", "error"},
		{"first-wins", "Result: fail\nResult: pass\n", "fail"},
		{"unparseable", "Result: maybe\n", "unknown"},
		{"absent", "all green\n", "unknown"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := mkTree(t)
			workItem(t, root)
			mkDoc(t, root, ".anthill/backlog/work/"+key(1)+"/test-report.md", c.body)
			s := slotOf(t, workJSON(t, root, 1), "test-report")
			if s["result"] != c.want || s["filled"] != true || s["kind"] != "file" {
				t.Fatalf("test-report = %v, want result %s", s, c.want)
			}
		})
	}
	root := mkTree(t)
	workItem(t, root)
	r := runIn(t, root, "backlog", "work", key(1))
	wantExit(t, r, 0)
	wantContains(t, r.stdout, "none", "empty test-report line")
}

// TestWorkInit covers --init: creates the work directory and work/.gitignore;
// without it the verb is read-only.
func TestWorkInit(t *testing.T) {
	root := mkTree(t)
	workItem(t, root)
	wantExit(t, runIn(t, root, "backlog", "work", key(1)), 0)
	wantFileGone(t, workDirOf(root, 1))
	wantFileGone(t, filepath.Join(backlogDir(root), "work"))

	obj := workJSON(t, root, 1, "--init")
	if obj["exists"] != true {
		t.Fatalf("exists after --init = %v", obj["exists"])
	}
	wantFilePresent(t, workDirOf(root, 1))
	if got := strings.TrimSpace(readAll(t, filepath.Join(backlogDir(root), "work", ".gitignore"))); got != "*" {
		t.Fatalf("work/.gitignore = %q, want *", got)
	}
	wantExit(t, runIn(t, root, "backlog", "work", key(1), "--init"), 0) // idempotent
}

// TestWorkClearHistoryNumbering covers --clear: moves the slot file to
// history/<slot>.<n>.md with n the next free integer, logs once per slot that
// held a file, treats an empty slot as a silent no-op, and handles conflict
// slots (both files move, consecutive numbers).
func TestWorkClearHistoryNumbering(t *testing.T) {
	root := mkTree(t)
	workItem(t, root)
	p := itemPath(root, "cli", 1, "w")
	rel := ".anthill/backlog/work/" + key(1) + "/"
	dir := workDirOf(root, 1)
	mkDoc(t, root, "docs/s.md", "s\n")

	mkDoc(t, root, rel+"research.md", "first\n")
	wantExit(t, runIn(t, root, "backlog", "work", key(1), "--clear", "research", "--by", "me"), 0)
	wantFileGone(t, filepath.Join(dir, "research.md"))
	if got := readAll(t, filepath.Join(dir, "history", "research.1.md")); got != "first\n" {
		t.Fatalf("history/research.1.md = %q", got)
	}
	wantContains(t, readAll(t, p), "work --clear research by me", "Log line")

	mkDoc(t, root, rel+"research.md", "second\n")
	wantExit(t, runIn(t, root, "backlog", "work", key(1), "--clear", "research"), 0)
	if got := readAll(t, filepath.Join(dir, "history", "research.2.md")); got != "second\n" {
		t.Fatalf("history/research.2.md = %q", got)
	}
	if got := readAll(t, filepath.Join(dir, "history", "research.1.md")); got != "first\n" {
		t.Fatal("earlier history entry must not be overwritten")
	}

	// An attachment moves too.
	mkDoc(t, root, rel+"context.attach", "docs/s.md\n")
	wantExit(t, runIn(t, root, "backlog", "work", key(1), "--clear", "context"), 0)
	wantFileGone(t, filepath.Join(dir, "context.attach"))
	wantFilePresent(t, filepath.Join(dir, "history", "context.1.md"))
	wantFilePresent(t, filepath.Join(backlogDir(root), "..", "..", "docs", "s.md"))

	// Empty slot: silent no-op, no Log line.
	before := readAll(t, p)
	wantExit(t, runIn(t, root, "backlog", "work", key(1), "--clear", "api"), 0)
	if readAll(t, p) != before {
		t.Fatal("clearing an empty slot must not log")
	}

	// Conflict slot: both files move, consecutively numbered; repeatable flag.
	// The spec attachment is a path in the item field (F-IP-C22).
	writeItem(t, root, "cli", 1, "w", withField(withField(claimedFields("W", "cli"), "stage", "spec-review"), "spec", "docs/s.md"), "## Log\n")
	mkDoc(t, root, rel+"spec.md", "inline\n")
	mkDoc(t, root, rel+"tests.md", "t\n")
	wantExit(t, runIn(t, root, "backlog", "work", key(1), "--clear", "spec", "--clear", "tests"), 0)
	wantFileGone(t, filepath.Join(dir, "spec.md"))
	wantFilePresent(t, filepath.Join(dir, "history", "spec.1.md"))
	if v := readFrontmatter(t, p)["spec"]; v != "" {
		t.Fatalf("--clear spec must also empty the item field, got %q", v)
	}
	wantFilePresent(t, filepath.Join(dir, "history", "tests.1.md"))
	if n := strings.Count(readAll(t, p), "work --clear spec by"); n != 1 {
		t.Fatalf("conflict slot logged %d times, want once", n)
	}
	wantContains(t, readAll(t, p), "work --clear tests by", "Log line")
}

// TestWorkClearRefusals covers unknown slot (3, nothing moved); every one of
// the 8 slots is clearable, and --clear succeeds on terminal items.
func TestWorkClearRefusals(t *testing.T) {
	root := mkTree(t)
	workItem(t, root)
	rel := ".anthill/backlog/work/" + key(1) + "/"
	mkDoc(t, root, rel+"research.md", "keep\n")
	wantExit(t, runIn(t, root, "backlog", "work", key(1), "--clear", "bogus"), 3)
	wantExit(t, runIn(t, root, "backlog", "work", key(1), "--clear", "research", "--clear", "bogus"), 3)
	wantFilePresent(t, filepath.Join(workDirOf(root, 1), "research.md"))

	for _, s := range workSlots {
		mkDoc(t, root, rel+s+".md", "x\n")
		wantExit(t, runIn(t, root, "backlog", "work", key(1), "--clear", s), 0)
		wantFilePresent(t, filepath.Join(workDirOf(root, 1), "history", s+".1.md"))
	}

	writeAtStatus(t, root, 2, "d", "done")
	rel2 := ".anthill/backlog/work/" + key(2) + "/"
	mkDoc(t, root, rel2+"research.md", "keep\n")
	wantExit(t, runIn(t, root, "backlog", "work", key(2), "--clear", "research", "--by", "other"), 0)
	wantFileGone(t, filepath.Join(workDirOf(root, 2), "research.md"))
	wantFilePresent(t, filepath.Join(workDirOf(root, 2), "history", "research.1.md"))
}

// TestWorkTerminalAndMissing covers §5.4: work reads terminal items (exit 0)
// and exits 4 for an unknown item.
func TestWorkTerminalAndMissing(t *testing.T) {
	root := mkTree(t)
	writeAtStatus(t, root, 1, "d", "done")
	writeAtStatus(t, root, 2, "x", "discarded")
	for _, n := range []int{1, 2} {
		wantExit(t, runIn(t, root, "backlog", "work", key(n)), 0)
	}
	if obj := workJSON(t, root, 1); obj["status"] != "done" {
		t.Fatalf("status = %v", obj["status"])
	}
	wantExit(t, runIn(t, root, "backlog", "work", key(99)), 4)
	if _, err := os.Stat(workDirOf(root, 1)); err == nil {
		t.Fatal("read-only work must not create the directory")
	}
}

// TestWorkJSONAbsolutePaths covers ANT-39: `root` is the absolute installation
// root, filled slots carry an absolute `abs-path` that exists, empty slots omit
// it, and the existing relative `dir` / `path` fields keep their values. The
// result is the same when run from a different working directory.
func TestWorkJSONAbsolutePaths(t *testing.T) {
	root := mkTree(t)
	workItem(t, root)
	mkDoc(t, root, ".anthill/backlog/work/"+key(1)+"/spec.md", "inline\n")
	mkDoc(t, root, "docs/s.md", "attached\n")
	mkDoc(t, root, ".anthill/backlog/work/"+key(1)+"/context.attach", "docs/s.md\n")

	check := func(label string, obj map[string]any) {
		t.Helper()
		gotRoot, ok := obj["root"].(string)
		if !ok || !filepath.IsAbs(gotRoot) {
			t.Fatalf("%s: root = %v, want an absolute path", label, obj["root"])
		}
		wantInfo, err := os.Stat(root)
		if err != nil {
			t.Fatal(err)
		}
		gotInfo, err := os.Stat(gotRoot)
		if err != nil || !os.SameFile(wantInfo, gotInfo) {
			t.Fatalf("%s: root %q is not the installation root %q (err %v)", label, gotRoot, root, err)
		}
		if _, err := os.Stat(filepath.Join(gotRoot, ".anthill")); err != nil {
			t.Fatalf("%s: root %q holds no .anthill/: %v", label, gotRoot, err)
		}
		if obj["dir"] != ".anthill/backlog/work/"+key(1) {
			t.Fatalf("%s: dir = %v, want root-relative", label, obj["dir"])
		}
		for _, slot := range []string{"spec", "context"} {
			s := slotOf(t, obj, slot)
			abs, ok := s["abs-path"].(string)
			if !ok || !filepath.IsAbs(abs) {
				t.Fatalf("%s: slot %s abs-path = %v, want absolute", label, slot, s["abs-path"])
			}
			if abs != filepath.Clean(abs) {
				t.Fatalf("%s: slot %s abs-path %q is not clean/native", label, slot, abs)
			}
			if _, err := os.Stat(abs); err != nil {
				t.Fatalf("%s: slot %s abs-path %q does not exist: %v", label, slot, abs, err)
			}
		}
		if p := slotOf(t, obj, "spec")["path"]; p != ".anthill/backlog/work/"+key(1)+"/spec.md" {
			t.Fatalf("%s: spec path = %v, want root-relative unchanged", label, p)
		}
		if p := slotOf(t, obj, "context")["path"]; p != "docs/s.md" {
			t.Fatalf("%s: context path = %v, want unchanged", label, p)
		}
		for _, slot := range []string{"instructions", "research", "api", "tests"} {
			if _, has := slotOf(t, obj, slot)["abs-path"]; has {
				t.Fatalf("%s: empty slot %s must omit abs-path", label, slot)
			}
		}
	}

	check("same cwd", workJSON(t, root, 1))

	other := t.TempDir()
	r := runInDir(t, other, "--root", root, "--json", "backlog", "work", key(1))
	wantExit(t, r, 0)
	check("other cwd", jsonObj(t, r.stdout))

	// Text output carries no root / abs-path.
	h := runIn(t, root, "backlog", "work", key(1))
	wantExit(t, h, 0)
	if strings.Contains(h.stdout, "abs-path") {
		t.Fatalf("human output must not change:\n%s", h.stdout)
	}
}

// planOf decodes the `plan` object of a work --json payload.
func planOf(t *testing.T, obj map[string]any) map[string]any {
	t.Helper()
	pl, ok := obj["plan"].(map[string]any)
	if !ok {
		t.Fatalf("no plan object: %v", obj)
	}
	return pl
}

// TestWorkJSONPlanAndAcceptance covers F-IP-C30: plan.research and plan.spec
// are "" when undecided, plan.test is [] (not null); acceptance is true only
// when ## Acceptance holds non-whitespace text.
func TestWorkJSONPlanAndAcceptance(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "w", claimedFields("W", "cli"), "## Description\nd\n\n## Acceptance\n\n## Log\n")
	obj := workJSON(t, root, 1)
	pl := planOf(t, obj)
	if pl["research"] != "" || pl["spec"] != "" {
		t.Fatalf("undecided plan = %v, want empty strings", pl)
	}
	if tests, ok := pl["test"].([]any); !ok || len(tests) != 0 {
		t.Fatalf("undecided plan.test = %v, want []", pl["test"])
	}
	if obj["acceptance"] != false {
		t.Fatalf("acceptance = %v, want false for an empty section", obj["acceptance"])
	}

	f := withField(withField(withField(claimedFields("W", "cli"), "research", "none"), "spec", "docs/foo.md"), "test", "[unit, http]")
	writeItem(t, root, "cli", 2, "p", f, "## Description\nd\n\n## Acceptance\n- it works\n\n## Log\n")
	mkDoc(t, root, "docs/foo.md", "spec\n")
	obj = workJSON(t, root, 2)
	pl = planOf(t, obj)
	if pl["research"] != "none" || pl["spec"] != "docs/foo.md" {
		t.Fatalf("plan = %v", pl)
	}
	tests, _ := pl["test"].([]any)
	if len(tests) != 2 || tests[0] != "unit" || tests[1] != "http" {
		t.Fatalf("plan.test = %v, want [unit http]", pl["test"])
	}
	if obj["acceptance"] != true {
		t.Fatalf("acceptance = %v, want true", obj["acceptance"])
	}
	// A path in the spec field fills the spec slot as an attachment.
	if s := slotOf(t, obj, "spec"); s["kind"] != "attached" || s["filled"] != true || s["path"] != "docs/foo.md" {
		t.Fatalf("spec slot = %v, want attached docs/foo.md", s)
	}
	// A keyword in the field leaves the slot empty.
	f = withField(claimedFields("W", "cli"), "spec", "full")
	writeItem(t, root, "cli", 3, "k", f, "## Log\n")
	if s := slotOf(t, workJSON(t, root, 3), "spec"); s["kind"] != "empty" || s["filled"] != false {
		t.Fatalf("keyword spec slot = %v, want empty", s)
	}
	// A path to a missing file is a broken slot.
	f = withField(claimedFields("W", "cli"), "research", "docs/missing.md")
	writeItem(t, root, "cli", 4, "b", f, "## Log\n")
	if s := slotOf(t, workJSON(t, root, 4), "research"); s["kind"] != "broken" || s["filled"] != false {
		t.Fatalf("research slot = %v, want broken", s)
	}
}
