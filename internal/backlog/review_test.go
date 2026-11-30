package backlog

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNeedsReviewAndReason(t *testing.T) {
	cases := []struct {
		name   string
		status string
		stage  string
		want   bool
		reason string
	}{
		{"validation", StatusValidation, "", true, "validation"},
		{"blocked", StatusBlocked, "", true, "blocked"},
		{"research-review", StatusInProgress, StageResearchReview, true, "research-review"},
		{"spec-review", StatusInProgress, StageSpecReview, true, "spec-review"},
		{"escalated", StatusInProgress, StageEscalated, true, "escalated"},
		{"blocked and escalated", StatusBlocked, StageEscalated, true, "escalated"},
		{"running", StatusInProgress, "implement", false, ""},
		{"running no stage", StatusInProgress, "", false, ""},
		{"triaged", StatusTriaged, "", false, ""},
		{"new", StatusNew, "", false, ""},
	}
	for _, c := range cases {
		it := &Item{Status: c.status, Stage: c.stage}
		if got := it.NeedsReview(); got != c.want {
			t.Errorf("%s: NeedsReview = %v, want %v", c.name, got, c.want)
		}
		if got := it.ReviewReason(); got != c.reason {
			t.Errorf("%s: ReviewReason = %q, want %q", c.name, got, c.reason)
		}
	}
}

func TestReviewFieldsRegistered(t *testing.T) {
	have := map[string]bool{}
	for _, f := range FieldNames {
		have[f] = true
	}
	for _, f := range []string{"review-reason", "review-file"} {
		if !have[f] {
			t.Errorf("FieldNames lacks %q", f)
		}
	}
	it := &Item{Status: StatusInProgress, Stage: StageSpecReview, ReviewFile: "a/b.md"}
	if got := it.Field("review-reason"); got != "spec-review" {
		t.Errorf("Field(review-reason) = %q", got)
	}
	if got := it.Field("review-file"); got != "a/b.md" {
		t.Errorf("Field(review-file) = %q", got)
	}
	if got := (&Item{Status: StatusInProgress}).Field("review-reason"); got != "" {
		t.Errorf("running item review-reason = %q, want empty", got)
	}
}

func TestFillReviewGateFiles(t *testing.T) {
	s := newTestStore(t)
	work := filepath.Join(s.Root(), ".anthill", "backlog", "work", "ANT-7")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"research.md", "spec.md"} {
		if err := os.WriteFile(filepath.Join(work, f), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mk := func(stage string) *Item {
		return &Item{ID: "ANT-7", Status: StatusInProgress, Stage: stage}
	}
	it := mk(StageResearchReview)
	s.FillReview(it)
	if it.ReviewFile != ".anthill/backlog/work/ANT-7/research.md" {
		t.Errorf("research-review file = %q", it.ReviewFile)
	}
	it = mk(StageSpecReview)
	s.FillReview(it)
	if it.ReviewFile != ".anthill/backlog/work/ANT-7/spec.md" {
		t.Errorf("spec-review file = %q", it.ReviewFile)
	}
	it = mk("implement")
	s.FillReview(it)
	if it.ReviewFile != "" {
		t.Errorf("non-review item file = %q, want empty", it.ReviewFile)
	}
}

func TestFillReviewUnfilledGateFallsBackToItemFile(t *testing.T) {
	s := newTestStore(t)
	it := &Item{ID: "ANT-8", Status: StatusInProgress, Stage: StageSpecReview, Path: filepath.Join(s.Root(), ".anthill", "backlog", "cli", "0008-x.md")}
	s.FillReview(it)
	if it.ReviewFile != ".anthill/backlog/cli/0008-x.md" {
		t.Errorf("fallback review file = %q, want the item file", it.ReviewFile)
	}
}

func TestReadBindingsPathBoundNoneAndPlaceholder(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, filepath.FromSlash(BindingsPath))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "## Build gate\n- Path-bound: none\n\n## Test compile gate\n- Path-bound: NONE\n\n" +
		"## Test recipes\n### unit\n- Path-bound: <the resource this recipe needs>\n### http\n- Path-bound: the Editor at E:/game\n"
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	v, err := ReadBindings(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.PathBound) != 1 || v.PathBound[0].Section != "recipe:http" || v.PathBound[0].Value != "the Editor at E:/game" {
		t.Fatalf("PathBound = %+v, want only recipe:http entry", v.PathBound)
	}
}
