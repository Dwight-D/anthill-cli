package e2e_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixtureStatuses are the stored statuses a transition can be attempted from.
var fixtureStatuses = []string{"new", "triaged", "in-progress", "validation", "blocked", "parked", "done", "discarded"}

// writeAtStatus writes item number n (file NNNN-<slug>.md, title slug) at
// status st in its canonical directory and returns that directory name.
func writeAtStatus(t *testing.T, root string, n int, slug, st string) string {
	t.Helper()
	var dir string
	var f map[string]string
	switch st {
	case "new":
		dir, f = "intake", newFields(slug)
	case "triaged":
		dir, f = "cli", readyFields(slug, "cli")
	case "in-progress":
		dir, f = "cli", claimedFields(slug, "cli")
	case "validation":
		dir, f = "cli", validationFields(slug, "cli")
	case "blocked":
		dir, f = "cli", withField(claimedFields(slug, "cli"), "status", "blocked")
	case "parked":
		dir, f = "cli", withField(readyFields(slug, "cli"), "status", "parked")
	case "done":
		dir, f = "done", withField(validationFields(slug, "cli"), "status", "done")
		f["closed-at"] = "2026-11-05T00:00:00Z"
	case "discarded":
		dir, f = "discarded", withField(readyFields(slug, "cli"), "status", "discarded")
		f["closed-at"] = "2026-11-05T00:00:00Z"
	default:
		t.Fatalf("unknown fixture status %s", st)
	}
	if err := os.MkdirAll(filepath.Join(backlogDir(root), dir), 0o755); err != nil {
		t.Fatal(err)
	}
	writeItem(t, root, dir, n, slug, f, "## Description\nd\n\n## Log\n")
	return dir
}

// findAny returns the path of item n in any backlog directory, or "".
func findAny(t *testing.T, root string, n int) string {
	t.Helper()
	for _, d := range []string{"intake", "cli", "dev", "process", "bugs", "done", "discarded"} {
		if p := findItemPath(t, root, d, n); p != "" {
			return p
		}
	}
	return ""
}

// transition is one status verb attempted against every fixture status. Each
// succeeds from every status and sets the status the verb means.
type transition struct {
	name string
	args func(id string) []string
	to   func(from string) string // resulting status
	log  string                   // substring the Log gains
	// fields asserts the key frontmatter fields after the move.
	fields func(t *testing.T, from string, fm map[string]string)
}

func wantFM(t *testing.T, fm map[string]string, key, val string) {
	t.Helper()
	if fm[key] != val {
		t.Fatalf("%s = %q, want %q (frontmatter %v)", key, fm[key], val, fm)
	}
}

func wantFMSet(t *testing.T, fm map[string]string, key string) {
	t.Helper()
	if fm[key] == "" {
		t.Fatalf("%s must be set (frontmatter %v)", key, fm)
	}
}

// unclaimedFor is the status a release-like verb returns an item to.
func unclaimedFor(from string) string {
	if from == "new" {
		return "new"
	}
	return "triaged"
}

var transitions = []transition{
	{
		name: "claim",
		args: func(id string) []string { return []string{"backlog", "claim", id, "--by", "worker-z"} },
		to:   func(string) string { return "in-progress" },
		log:  "claim",
		fields: func(t *testing.T, from string, fm map[string]string) {
			wantFM(t, fm, "claimed-by", "worker-z")
			wantFMSet(t, fm, "claimed-at")
			wantFM(t, fm, "closed-at", "")
		},
	},
	{
		name: "deliver",
		args: func(id string) []string {
			return []string{"backlog", "deliver", id, "--evidence", "go test exit 0", "--by", "worker-z"}
		},
		to:  func(string) string { return "validation" },
		log: "deliver",
		fields: func(t *testing.T, from string, fm map[string]string) {
			wantFMSet(t, fm, "delivered-at")
			wantFMSet(t, fm, "claimed-by")
			wantFMSet(t, fm, "claimed-at")
			wantFM(t, fm, "closed-at", "")
		},
	},
	{
		name: "close --done",
		args: func(id string) []string { return []string{"backlog", "close", id, "--done"} },
		to:   func(string) string { return "done" },
		log:  "close --done",
		fields: func(t *testing.T, from string, fm map[string]string) {
			wantFMSet(t, fm, "closed-at")
		},
	},
	{
		name: "close --reject",
		args: func(id string) []string {
			return []string{"backlog", "close", id, "--reject", "no evidence", "--by", "ctl"}
		},
		to:  func(string) string { return "in-progress" },
		log: "close --reject",
		fields: func(t *testing.T, from string, fm map[string]string) {
			wantFMSet(t, fm, "claimed-by")
			wantFM(t, fm, "closed-at", "")
		},
	},
	{
		name: "close --discard",
		args: func(id string) []string { return []string{"backlog", "close", id, "--discard", "nope"} },
		to:   func(string) string { return "discarded" },
		log:  "close --discard",
		fields: func(t *testing.T, from string, fm map[string]string) {
			wantFMSet(t, fm, "closed-at")
		},
	},
	{
		name: "block",
		args: func(id string) []string {
			return []string{"backlog", "block", id, "waiting on dep", "--by", "worker-z"}
		},
		to:  func(string) string { return "blocked" },
		log: "block",
		fields: func(t *testing.T, from string, fm map[string]string) {
			wantFMSet(t, fm, "claimed-by")
			wantFM(t, fm, "closed-at", "")
		},
	},
	{
		name: "unblock",
		args: func(id string) []string { return []string{"backlog", "unblock", id, "--by", "worker-z"} },
		to:   func(string) string { return "in-progress" },
		log:  "unblock",
		fields: func(t *testing.T, from string, fm map[string]string) {
			wantFMSet(t, fm, "claimed-by")
			wantFM(t, fm, "closed-at", "")
		},
	},
	{
		name: "unblock --release",
		args: func(id string) []string { return []string{"backlog", "unblock", id, "--release"} },
		to:   unclaimedFor,
		log:  "unblock --release",
		fields: func(t *testing.T, from string, fm map[string]string) {
			wantFM(t, fm, "claimed-by", "")
			wantFM(t, fm, "claimed-at", "")
		},
	},
	{
		name: "release",
		args: func(id string) []string { return []string{"backlog", "release", id} },
		to:   unclaimedFor,
		log:  "release",
		fields: func(t *testing.T, from string, fm map[string]string) {
			wantFM(t, fm, "claimed-by", "")
			wantFM(t, fm, "claimed-at", "")
		},
	},
	{
		name: "park",
		args: func(id string) []string { return []string{"backlog", "park", id, "later"} },
		to:   func(string) string { return "parked" },
		log:  "park",
		fields: func(t *testing.T, from string, fm map[string]string) {
			wantFM(t, fm, "claimed-by", "")
			wantFM(t, fm, "claimed-at", "")
		},
	},
	{
		name: "unpark",
		args: func(id string) []string { return []string{"backlog", "unpark", id} },
		to:   unclaimedFor,
		log:  "unpark",
		fields: func(t *testing.T, from string, fm map[string]string) {
			wantFM(t, fm, "claimed-by", "")
		},
	},
}

// TestTransitionTable drives every status verb from every stored status: each
// succeeds (exit 0), sets the status the verb means, writes its key fields,
// and logs a line. A jump from an unconventional status is recorded as
// "(from <status>)" in the Log. Moves keep the filename.
func TestTransitionTable(t *testing.T) {
	for _, tr := range transitions {
		for _, from := range fixtureStatuses {
			t.Run(tr.name+"/"+from, func(t *testing.T) {
				root := mkTree(t)
				n, slug := 1, "item"
				writeAtStatus(t, root, n, slug, from)
				wantExit(t, runIn(t, root, tr.args(key(n))...), 0)
				path := findAny(t, root, n)
				if path == "" {
					t.Fatal("item vanished")
				}
				if filepath.Base(path) != "0001-item.md" {
					t.Fatalf("filename changed: %s", path)
				}
				fm := readFrontmatter(t, path)
				wantFM(t, fm, "status", tr.to(from))
				tr.fields(t, from, fm)
				body := readAll(t, path)
				wantContains(t, body, tr.log, "Log after "+tr.name)
				if from == "new" && (tr.name == "claim" || tr.name == "deliver") {
					wantContains(t, body, tr.log+" (from new)", "jump Log")
				}
				if from == "triaged" && tr.name == "deliver" {
					wantContains(t, body, "deliver (from triaged)", "jump Log")
				}
			})
		}
	}
}

// TestTriageStillNewOnly covers triage, which stays limited to new items
// (exit 6): it assigns a workstream rather than reporting status.
func TestTriageStillNewOnly(t *testing.T) {
	root := mkTree(t)
	writeAtStatus(t, root, 1, "item", "triaged")
	r := runIn(t, root, "backlog", "triage", key(1), "workstream=cli", "summary=s", "change-type=doc",
		"risk=additive", "verify=go test ./...", "disposition=auto")
	wantExit(t, r, 6)
}

// TestDeliverStraightFromTriaged covers delivering an item never claimed: the
// claim fields are filled from the deliver flags.
func TestDeliverStraightFromTriaged(t *testing.T) {
	root := mkTree(t)
	writeAtStatus(t, root, 1, "item", "triaged")
	wantExit(t, runIn(t, root, "backlog", "deliver", key(1), "--evidence", "ran it", "--by", "worker-q"), 0)
	p := itemPath(root, "cli", 1, "item")
	fm := readFrontmatter(t, p)
	wantFM(t, fm, "status", "validation")
	wantFM(t, fm, "claimed-by", "worker-q")
	wantFMSet(t, fm, "claimed-at")
	wantFMSet(t, fm, "delivered-at")
	wantContains(t, readAll(t, p), "deliver (from triaged)", "Log")
}

// TestSetStatusStillRefused covers set status= / dispatch= staying refused:
// verbs own those fields.
func TestSetStatusStillRefused(t *testing.T) {
	root := mkTree(t)
	writeAtStatus(t, root, 1, "item", "triaged")
	before := readAll(t, itemPath(root, "cli", 1, "item"))
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "status=done"), 3)
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "dispatch=fast-tracked"), 3)
	if readAll(t, itemPath(root, "cli", 1, "item")) != before {
		t.Fatal("refused set modified the file")
	}
}

// TestUnparkIntakeReturnsToNew covers unpark's other prior status: an item
// parked in intake returns to new.
func TestUnparkIntakeReturnsToNew(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "intake", 1, "p", withField(newFields("P"), "status", "parked"), "")
	wantExit(t, runIn(t, root, "backlog", "unpark", key(1)), 0)
	if fm := readFrontmatter(t, itemPath(root, "intake", 1, "p")); fm["status"] != "new" {
		t.Fatalf("status = %q, want new", fm["status"])
	}
}

// TestReleaseDropsClaim covers release / unblock --release clearing the claim.
func TestReleaseDropsClaim(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "r", claimedFields("R", "cli"), "")
	wantExit(t, runIn(t, root, "backlog", "release", key(1)), 0)
	fm := readFrontmatter(t, itemPath(root, "cli", 1, "r"))
	for _, k := range []string{"claimed-at", "claimed-by", "session"} {
		if _, ok := fm[k]; ok {
			t.Fatalf("release must drop %s: %v", k, fm)
		}
	}
	writeItem(t, root, "cli", 2, "b", withField(claimedFields("B", "cli"), "status", "blocked"), "")
	wantExit(t, runIn(t, root, "backlog", "unblock", key(2), "--release"), 0)
	if fm := readFrontmatter(t, itemPath(root, "cli", 2, "b")); fm["claimed-by"] != "" {
		t.Fatalf("unblock --release must drop the claim: %v", fm)
	}
}

// TestBlockKeepsNote covers §2: the block reason goes to the Log, note is
// untouched; unblock resumes the same claim.
func TestBlockKeepsNote(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "b", withField(claimedFields("B", "cli"), "note", "keep me"), "")
	wantExit(t, runIn(t, root, "backlog", "block", key(1), "escalated: q.md"), 0)
	path := itemPath(root, "cli", 1, "b")
	fm := readFrontmatter(t, path)
	if fm["note"] != "keep me" {
		t.Fatalf("block clobbered note: %q", fm["note"])
	}
	wantContains(t, readAll(t, path), "block by", "Log")
	wantContains(t, readAll(t, path), "escalated: q.md", "Log reason")
	wantExit(t, runIn(t, root, "backlog", "unblock", key(1)), 0)
	if fm := readFrontmatter(t, path); fm["status"] != "in-progress" || fm["claimed-by"] != "worker-a" {
		t.Fatalf("unblock: %v", fm)
	}
	wantExit(t, runIn(t, root, "backlog", "block", key(1)), 2)
}

// TestTriageAppliesFieldSet covers §6.3: hint stripped, triaged-at stamped,
// optional keys applied, --triage-note under ## Triage. The move into the
// workstream dir keeps the filename.
func TestTriageAppliesFieldSet(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "intake", 1, "t", withField(newFields("T"), "hint", "dev"), "")
	r := runIn(t, root, "backlog", "triage", key(1), "workstream=dev", "summary=does a thing", "change-type=doc",
		"risk=additive", "verify=none", "disposition=design", "priority=high", "--triage-note", "needs a spec first")
	wantExit(t, r, 0)
	path := itemPath(root, "dev", 1, "t")
	fm := readFrontmatter(t, path)
	if fm["status"] != "triaged" || fm["workstream"] != "dev" || fm["priority"] != "high" ||
		fm["triaged-at"] == "" || fm["hint"] != "" || fm["disposition"] != "design" {
		t.Fatalf("triaged frontmatter = %v", fm)
	}
	body := readAll(t, path)
	if i, j := strings.Index(body, "## Triage"), strings.Index(body, "needs a spec first"); i < 0 || j < i {
		t.Fatalf("triage note not under ## Triage:\n%s", body)
	}
}

// TestTriageRefusals covers exit 3 for a missing field, an incoherent auto
// disposition, an unknown workstream, and status=/dispatch= keys.
func TestTriageRefusals(t *testing.T) {
	root := mkTree(t)
	writeRaw(t, filepath.Join(backlogDir(root), "workstreams.md"),
		"---\nschema: 3\nkey-prefix: "+testPrefix+"\nsweep-order: bugs, cli, dev, process\nnever-auto-change-types: design\n---\n")
	writeItem(t, root, "intake", 1, "t", newFields("T"), "")
	full := []string{"workstream=cli", "summary=s", "change-type=doc", "risk=additive", "verify=go test", "disposition=auto"}
	cases := map[string][]string{
		"missing summary":  {"workstream=cli", "change-type=doc", "risk=additive", "verify=go test", "disposition=auto"},
		"auto none verify": append(append([]string{}, full[:4]...), "verify=none", "disposition=auto"),
		"auto never-auto":  {"workstream=cli", "summary=s", "change-type=design", "risk=additive", "verify=go test", "disposition=auto"},
		"bad workstream":   append(append([]string{}, full[1:]...), "workstream=ghost"),
		"status key":       append(append([]string{}, full...), "status=triaged"),
		"dispatch key":     append(append([]string{}, full...), "dispatch=approved"),
		"bad enum":         append(append([]string{}, full[:5]...), "disposition=AUTO"),
	}
	for name, pairs := range cases {
		r := runIn(t, root, append([]string{"backlog", "triage", key(1)}, pairs...)...)
		if r.exit != 3 {
			t.Fatalf("%s: exit = %d, want 3\n%s", name, r.exit, r.stderr)
		}
		wantFilePresent(t, itemPath(root, "intake", 1, "t"))
	}
}

// TestDeliverAnyClaimant covers delivery by a handle other than the claimant:
// it succeeds, --force is an accepted no-op, and identity may come from the env.
func TestDeliverAnyClaimant(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "d", claimedFields("D", "cli"), "")
	path := itemPath(root, "cli", 1, "d")
	wantExit(t, runIn(t, root, "backlog", "deliver", key(1), "--evidence", "x", "--by", "worker-b"), 0)
	if fm := readFrontmatter(t, path); fm["status"] != "validation" {
		t.Fatalf("deliver by other handle: %v", fm)
	}

	writeItem(t, root, "cli", 2, "e", claimedFields("E", "cli"), "")
	r := runEnv(t, root, []string{"ANTHILL_ACTOR=worker-c"}, "backlog", "deliver", key(2), "--evidence", "go test ./... exit 0", "--force")
	wantExit(t, r, 0)
	body := readAll(t, itemPath(root, "cli", 2, "e"))
	fm := readFrontmatter(t, itemPath(root, "cli", 2, "e"))
	if fm["status"] != "validation" || fm["delivered-at"] == "" {
		t.Fatalf("deliver frontmatter: %v", fm)
	}
	if i, j := strings.Index(body, "## Evidence"), strings.Index(body, "go test ./... exit 0"); i < 0 || j < i {
		t.Fatalf("evidence not under ## Evidence:\n%s", body)
	}
}

// TestDeliverEvidenceFileAndUsage covers --evidence-file and exit 2 without
// evidence.
func TestDeliverEvidenceFileAndUsage(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "d", claimedFields("D", "cli"), "")
	wantExit(t, runIn(t, root, "backlog", "deliver", key(1), "--by", "worker-a"), 2)
	ev := filepath.Join(t.TempDir(), "ev.txt")
	writeRaw(t, ev, "artifact: build.log\n")
	wantExit(t, runIn(t, root, "backlog", "deliver", key(1), "--by", "worker-a", "--evidence-file", ev), 0)
	wantContains(t, readAll(t, itemPath(root, "cli", 1, "d")), "artifact: build.log", "evidence file content")
}

// TestDispatchVerbs covers approve / fast-track / unapprove (§6.4): multiple
// ids, orthogonal to status, logged, refused on archived items, all-or-nothing
// on unknown ids.
func TestDispatchVerbs(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "intake", 1, "a", newFields("A"), "")
	writeItem(t, root, "cli", 2, "b", withField(readyFields("B", "cli"), "dispatch", "proposed"), "")
	wantExit(t, runIn(t, root, "backlog", "approve", key(1), key(2)), 0)
	for _, p := range []string{itemPath(root, "intake", 1, "a"), itemPath(root, "cli", 2, "b")} {
		if fm := readFrontmatter(t, p); fm["dispatch"] != "approved" {
			t.Fatalf("%s dispatch = %q", p, fm["dispatch"])
		}
		wantContains(t, readAll(t, p), "approve by", "Log")
	}
	if fm := readFrontmatter(t, itemPath(root, "intake", 1, "a")); fm["status"] != "new" {
		t.Fatalf("approve must not change status: %v", fm)
	}
	wantExit(t, runIn(t, root, "backlog", "fast-track", key(1)), 0)
	if fm := readFrontmatter(t, itemPath(root, "intake", 1, "a")); fm["dispatch"] != "fast-tracked" {
		t.Fatalf("fast-track: %v", fm)
	}
	wantExit(t, runIn(t, root, "backlog", "unapprove", key(1)), 0)
	if fm := readFrontmatter(t, itemPath(root, "intake", 1, "a")); fm["dispatch"] != "proposed" {
		t.Fatalf("unapprove: %v", fm)
	}
	// Unknown (slug-shaped) id: nothing written.
	wantExit(t, runIn(t, root, "backlog", "approve", key(1), "ghost"), 4)
	if fm := readFrontmatter(t, itemPath(root, "intake", 1, "a")); fm["dispatch"] != "proposed" {
		t.Fatalf("approve with an unknown id must write nothing: %v", fm)
	}
	// Archived item: refused.
	writeAtStatus(t, root, 3, "old", "done")
	wantExit(t, runIn(t, root, "backlog", "approve", key(3)), 6)
	// Legacy --yes is accepted.
	wantExit(t, runIn(t, root, "backlog", "approve", key(1), "--yes"), 0)
	// --json is an array.
	r := runIn(t, root, "--json", "backlog", "fast-track", key(1), key(2))
	wantExit(t, r, 0)
	if arr := jsonArr(t, r.stdout); len(arr) != 2 || arr[0]["dispatch"] != "fast-tracked" {
		t.Fatalf("json = %s", r.stdout)
	}
}

// TestDispatchMakesReady covers derived ready: triaged + approved + auto + real
// verify, and its absence for each missing condition.
func TestDispatchMakesReady(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "r", withField(readyFields("R", "cli"), "dispatch", "proposed"), "")
	ready := func() any {
		r := runIn(t, root, "--json", "backlog", "show", key(1))
		wantExit(t, r, 0)
		return jsonObj(t, r.stdout)["ready"]
	}
	if ready() != false {
		t.Fatal("proposed item must not be ready")
	}
	wantExit(t, runIn(t, root, "backlog", "approve", key(1)), 0)
	if ready() != true {
		t.Fatal("approved auto item with verify must be ready")
	}
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "disposition=interactive"), 0)
	if ready() != false {
		t.Fatal("interactive item must not be ready")
	}
}

// TestNewFlags covers --summary, --description(-file), --priority, --reporter
// and the reporter precedence (§4). A fresh tree allocates ANT-1, ANT-2, ….
func TestNewFlags(t *testing.T) {
	root := mkTree(t)
	r := runIn(t, root, "backlog", "new", "--title", "Rich", "--value", "v", "--summary", "short",
		"--description", "the long brief", "--priority", "low", "--reporter", "supervisor")
	wantExit(t, r, 0)
	if got := strings.TrimSpace(r.stdout); got != key(1) {
		t.Fatalf("new stdout = %q, want %s", got, key(1))
	}
	path := itemPath(root, "intake", 1, "rich")
	fm := readFrontmatter(t, path)
	if fm["summary"] != "short" || fm["priority"] != "low" || fm["reporter"] != "supervisor" {
		t.Fatalf("new flags: %v", fm)
	}
	body := readAll(t, path)
	if i, j := strings.Index(body, "## Description"), strings.Index(body, "the long brief"); i < 0 || j < i {
		t.Fatalf("description not under ## Description:\n%s", body)
	}

	desc := filepath.Join(t.TempDir(), "d.md")
	writeRaw(t, desc, "from a file\n")
	wantExit(t, runIn(t, root, "backlog", "new", "--title", "Filed", "--value", "v", "--description-file", desc), 0)
	wantContains(t, readAll(t, itemPath(root, "intake", 2, "filed")), "from a file", "description file")
	wantExit(t, runIn(t, root, "backlog", "new", "--title", "X", "--value", "v", "--description", "a", "--description-file", desc), 2)
	wantExit(t, runIn(t, root, "backlog", "new", "--title", "X", "--value", "v", "--priority", "urgent"), 2)
	wantExit(t, runIn(t, root, "backlog", "new", "--title", "X", "--value", "v", "--reporter", "robot"), 2)

	for _, tc := range []struct {
		title string
		env   []string
		flag  string
		want  string
	}{
		{"Env reporter", []string{"ANTHILL_REPORTER=supervisor", "CLAUDECODE=1"}, "", "supervisor"},
		{"Inferred worker", []string{"CLAUDECODE=1"}, "", "worker"},
		{"Inferred user", nil, "", "user"},
		{"Flag wins", []string{"ANTHILL_REPORTER=supervisor"}, "user", "user"},
	} {
		args := []string{"--json", "backlog", "new", "--title", tc.title, "--value", "v"}
		if tc.flag != "" {
			args = append(args, "--reporter", tc.flag)
		}
		r := runEnv(t, root, tc.env, args...)
		wantExit(t, r, 0)
		if got := jsonObj(t, r.stdout)["reporter"]; got != tc.want {
			t.Fatalf("%s: reporter = %v, want %s", tc.title, got, tc.want)
		}
	}
}

// TestShowFindsArchivedItems covers show resolving ids in done/ and discarded/.
func TestShowFindsArchivedItems(t *testing.T) {
	root := mkTree(t)
	writeAtStatus(t, root, 1, "gone", "done")
	r := runIn(t, root, "--json", "backlog", "show", key(1))
	wantExit(t, r, 0)
	if obj := jsonObj(t, r.stdout); obj["status"] != "done" || obj["active"] != false {
		t.Fatalf("show archived = %v", obj)
	}
}
