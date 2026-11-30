package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeNowItem(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, ".anthill", "backlog", filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestNowModeNeedsReviewBlock: gate-stopped, escalated and blocked items get
// "Needs review" rows with reason and file; gate/escalated items are not
// running rows; a validation item stays a selectable row.
func TestNowModeNeedsReviewBlock(t *testing.T) {
	root := nowFixture(t)
	hdr := "---\nworkstream: cli\nvalue: v\ndispatch: approved\ndisposition: auto\nverify: go test\nclaimed-by: w9\ncreated-at: \"2026-11-01T00:00:00Z\"\n"
	writeNowItem(t, root, "cli/0006-gate-research.md", hdr+"title: Gate research\nsummary: Research gate\nstatus: in-progress\nstage: research-review\n---\n")
	writeNowItem(t, root, "cli/0007-gate-spec.md", hdr+"title: Gate spec\nsummary: Spec gate\nstatus: in-progress\nstage: spec-review\n---\n")
	writeNowItem(t, root, "cli/0008-escalated.md", hdr+"title: Escalated one\nsummary: Escalated run\nstatus: in-progress\nstage: escalated\n---\n")

	n := loadedNow(t, root)
	for i := 0; i < n.Len(); i++ {
		switch n.RowID(i) {
		case "ANT-6", "ANT-7", "ANT-8":
			t.Errorf("%s is waiting for a human and must not be a running row", n.RowID(i))
		}
	}
	seen := map[string]bool{}
	for i := 0; i < n.Len(); i++ {
		seen[n.RowID(i)] = true
	}
	if !seen["ANT-1"] || !seen["ANT-2"] {
		t.Errorf("running item ANT-1 and validation item ANT-2 must remain rows: %v", seen)
	}

	top, bottom := n.BoardLines(160)
	_ = top
	all := strings.Join(bottom, "\n")
	if !strings.Contains(all, "Needs review") {
		t.Fatalf("board lacks a Needs review block:\n%s", all)
	}
	for _, want := range []string{
		"ANT-6", "Research gate", "research-review", "research.md",
		"ANT-7", "Spec gate", "spec-review", "spec.md",
		"ANT-8", "Escalated run", "escalated",
		"ANT-4", "Stuck item", "blocked",
		"ANT-2", "validation",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("Needs review block missing %q:\n%s", want, all)
		}
	}
	if strings.Contains(all, "Working item") || strings.Contains(all, "Doing the work") {
		t.Errorf("running item must not appear in Needs review:\n%s", all)
	}
	if strings.Contains(all, "Idea one") || strings.Contains(all, "Ready item") {
		t.Errorf("non-review items must not appear in Needs review:\n%s", all)
	}
}
