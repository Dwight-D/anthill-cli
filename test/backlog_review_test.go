package e2e_test

import (
	"strings"
	"testing"
)

func reviewField(it map[string]any, k string) string {
	s, _ := it[k].(string)
	return s
}

// seedReview seeds one item per review kind plus a running and a triaged item:
// 1 validation, 2 research-review, 3 spec-review (spec attached), 4 escalated,
// 5 blocked, 6 running (stage implement), 7 triaged.
func seedReview(t *testing.T) string {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "val", validationFields("Val", "cli"), "body")
	writeItem(t, root, "cli", 2, "res", withField(claimedFields("Res", "cli"), "stage", "research-review"), "body")
	writeItem(t, root, "cli", 3, "spc", withField(claimedFields("Spc", "cli"), "stage", "spec-review"), "body")
	writeItem(t, root, "cli", 4, "esc", withField(claimedFields("Esc", "cli"), "stage", "escalated"), "body")
	blocked := claimedFields("Blk", "cli")
	blocked["status"] = "blocked"
	writeItem(t, root, "cli", 5, "blk", blocked, "body")
	writeItem(t, root, "cli", 6, "run", withField(claimedFields("Run", "cli"), "stage", "implement"), "body")
	writeItem(t, root, "cli", 7, "tri", readyFields("Tri", "cli"), "body")
	mkDoc(t, root, ".anthill/backlog/work/"+key(2)+"/research.md", "r\n")
	mkDoc(t, root, "docs/attached-spec.md", "s\n")
	wantExit(t, runIn(t, root, "backlog", "attach", key(3), "spec", "docs/attached-spec.md"), 0)
	return root
}

// TestListReviewPreset covers the --review preset: only items waiting for a
// human, with review-reason and review-file in --json.
func TestListReviewPreset(t *testing.T) {
	root := seedReview(t)
	r := runIn(t, root, "--json", "backlog", "list", "--review")
	wantExit(t, r, 0)
	arr := jsonArr(t, r.stdout)
	byID := map[string]map[string]any{}
	for _, it := range arr {
		byID[it["id"].(string)] = it
	}
	if len(byID) != 5 {
		t.Fatalf("--review returned %d items, want 5: %s", len(byID), r.stdout)
	}
	for _, n := range []int{6, 7} {
		if _, ok := byID[key(n)]; ok {
			t.Fatalf("%s must not be in the review queue: %s", key(n), r.stdout)
		}
	}
	wantReason := map[int]string{1: "validation", 2: "research-review", 3: "spec-review", 4: "escalated", 5: "blocked"}
	for n, reason := range wantReason {
		it, ok := byID[key(n)]
		if !ok {
			t.Fatalf("%s missing from --review: %s", key(n), r.stdout)
		}
		if got := reviewField(it, "review-reason"); got != reason {
			t.Errorf("%s review-reason = %q, want %q", key(n), got, reason)
		}
	}
	wantFile := map[int]string{
		2: ".anthill/backlog/work/" + key(2) + "/research.md",
		3: "docs/attached-spec.md",
		1: ".anthill/backlog/cli/0001-val.md",
		4: ".anthill/backlog/cli/0004-esc.md",
		5: ".anthill/backlog/cli/0005-blk.md",
	}
	for n, f := range wantFile {
		if got := reviewField(byID[key(n)], "review-file"); got != f {
			t.Errorf("%s review-file = %q, want %q", key(n), got, f)
		}
	}
}

// TestListReviewDefaultColumns: the human table carries the four default columns.
func TestListReviewDefaultColumns(t *testing.T) {
	root := seedReview(t)
	r := runIn(t, root, "backlog", "list", "--review")
	wantExit(t, r, 0)
	for _, want := range []string{key(2), "research-review", "research.md", "docs/attached-spec.md", "Blk"} {
		wantContains(t, r.stdout, want, "list --review table")
	}
	if strings.Contains(r.stdout, key(6)) || strings.Contains(r.stdout, key(7)) {
		t.Fatalf("non-review items listed: %s", r.stdout)
	}
}

// TestListReviewFields: --fields carries both derived fields.
func TestListReviewFields(t *testing.T) {
	root := seedReview(t)
	r := runIn(t, root, "--json", "backlog", "list", "--status", "validation", "--fields", "id,review-reason,review-file")
	wantExit(t, r, 0)
	arr := jsonArr(t, r.stdout)
	if len(arr) != 1 || reviewField(arr[0], "review-reason") != "validation" || reviewField(arr[0], "review-file") == "" {
		t.Fatalf("--fields review-reason,review-file = %s", r.stdout)
	}
}

// TestAttachHelpNamesStorage: attach long help says where slots are stored.
func TestAttachHelpNamesStorage(t *testing.T) {
	r := run(t, "backlog", "attach", "--help")
	wantExit(t, r, 0)
	for _, want := range []string{"spec", "research", "field", "<slot>.attach"} {
		wantContains(t, r.stdout, want, "attach --help")
	}
}

// TestStartBindingsPathBoundNoneAndPlaceholder: a none / placeholder value is no entry.
func TestStartBindingsPathBoundNoneAndPlaceholder(t *testing.T) {
	root := mkTree(t)
	writeAtStatus(t, root, 1, "live", "in-progress")
	mkDoc(t, root, ".anthill/task-loop/bindings.md", strings.Join([]string{
		"## Build gate",
		"- Path-bound: None",
		"## Test compile gate",
		"- Path-bound: <resource>",
		"## Test recipes",
		"### unit",
		"- Path-bound: the Editor at E:/game",
		"",
	}, "\n"))
	b := startOf(t, startJSON(t, root, 1))["bindings"].(map[string]any)
	pb, _ := b["path-bound"].([]any)
	if len(pb) != 1 {
		t.Fatalf("path-bound = %v, want exactly the unit entry", b["path-bound"])
	}
	if m := pb[0].(map[string]any); m["section"] != "recipe:unit" {
		t.Fatalf("path-bound entry = %v", m)
	}
}
