package e2e_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mkDoc writes a file under root (creating parents) and returns its absolute path.
func mkDoc(t *testing.T, root, rel, content string) string {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	writeRaw(t, p, content)
	return p
}

// TestAttachStoresRootRelativePath covers spec §5.3: an attachable slot is
// stored as one root-relative, forward-slash line in <slot>.attach, the Log
// gains `attach <slot> <path>`, and the work directory is created.
func TestAttachStoresRootRelativePath(t *testing.T) {
	root := mkTree(t)
	p := itemPath(root, "cli", 1, "a")
	writeItem(t, root, "cli", 1, "a", readyFields("A", "cli"), "## Log\n")
	doc := mkDoc(t, root, "docs/s.md", "spec\n")
	for _, slot := range []string{"instructions", "requirements", "research", "context", "spec"} {
		r := runIn(t, root, "backlog", "attach", key(1), slot, doc, "--by", "me")
		wantExit(t, r, 0)
		wantContains(t, r.stdout, key(1), "attach stdout")
		if slot == "spec" || slot == "research" {
			// F-IP-C20: spec and research live in the item's frontmatter field.
			if got := readFrontmatter(t, p)[slot]; got != "docs/s.md" {
				t.Fatalf("item field %s = %q, want docs/s.md", slot, got)
			}
			wantFileGone(t, filepath.Join(workDirOf(root, 1), slot+".attach"))
		} else {
			got := readAll(t, filepath.Join(workDirOf(root, 1), slot+".attach"))
			if strings.TrimSpace(got) != "docs/s.md" || strings.Count(got, "\n") != 1 {
				t.Fatalf("%s.attach = %q, want one line docs/s.md", slot, got)
			}
		}
		wantContains(t, readAll(t, p), "attach "+slot+" docs/s.md by me", "Log line")
	}
	r := runIn(t, root, "--json", "backlog", "attach", key(1), "spec", doc)
	wantExit(t, r, 0)
	if obj := jsonObj(t, r.stdout); obj["id"] != key(1) {
		t.Fatalf("attach --json = %s", r.stdout)
	}
}

// TestAttachRefusals covers exit codes: slots produced only by loop roles and
// unknown slots 3; path outside the root 3; missing path 4; directory 3.
func TestAttachRefusals(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "a", readyFields("A", "cli"), "## Log\n")
	doc := mkDoc(t, root, "docs/s.md", "spec\n")
	for _, slot := range []string{"api", "tests", "test-report", "bogus"} {
		wantExit(t, runIn(t, root, "backlog", "attach", key(1), slot, doc), 3)
	}
	outside := mkDoc(t, t.TempDir(), "x.md", "x\n")
	wantExit(t, runIn(t, root, "backlog", "attach", key(1), "spec", outside), 3)
	wantExit(t, runIn(t, root, "backlog", "attach", key(1), "spec", filepath.Join(root, "docs", "nope.md")), 4)
	wantExit(t, runIn(t, root, "backlog", "attach", key(1), "spec", filepath.Join(root, "docs")), 3)
	wantExit(t, runIn(t, root, "backlog", "attach", key(99), "spec", doc), 4)
	wantFileGone(t, filepath.Join(workDirOf(root, 1), "spec.attach"))
	if v := readFrontmatter(t, itemPath(root, "cli", 1, "a"))["spec"]; v != "" {
		t.Fatalf("refused attach must not set the spec field, got %q", v)
	}
}

// TestAttachNoClaimantCheck covers §5.3: attaching is controller preparation
// and applies to every status, terminal included, regardless of claimant.
func TestAttachNoClaimantCheck(t *testing.T) {
	root := mkTree(t)
	doc := mkDoc(t, root, "docs/s.md", "spec\n")
	for i, st := range []string{"new", "triaged", "in-progress", "validation", "blocked", "parked", "done", "discarded"} {
		n := i + 1
		writeAtStatus(t, root, n, "s-"+st, st)
		wantExit(t, runIn(t, root, "backlog", "attach", key(n), "context", doc, "--by", "someone-else"), 0)
		wantFilePresent(t, filepath.Join(workDirOf(root, n), "context.attach"))
		wantExit(t, runIn(t, root, "backlog", "attach", key(n), "context", "--detach", "--by", "someone-else"), 0)
		wantFileGone(t, filepath.Join(workDirOf(root, n), "context.attach"))
	}
}

// TestAttachConflictAndReplace covers §5.3: an existing <slot>.md is exit 5
// unless --replace, which moves it to history/; an existing .attach is
// overwritten.
func TestAttachConflictAndReplace(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "a", readyFields("A", "cli"), "## Log\n")
	doc := mkDoc(t, root, "docs/s.md", "spec\n")
	doc2 := mkDoc(t, root, "docs/t.md", "spec2\n")
	dir := workDirOf(root, 1)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeRaw(t, filepath.Join(dir, "spec.md"), "inline spec\n")

	wantExit(t, runIn(t, root, "backlog", "attach", key(1), "spec", doc), 5)
	wantFileGone(t, filepath.Join(dir, "spec.attach"))
	if v := readFrontmatter(t, itemPath(root, "cli", 1, "a"))["spec"]; v != "" {
		t.Fatalf("refused attach must not set the spec field, got %q", v)
	}
	if readAll(t, filepath.Join(dir, "spec.md")) != "inline spec\n" {
		t.Fatal("refused attach must leave spec.md untouched")
	}

	wantExit(t, runIn(t, root, "backlog", "attach", key(1), "spec", doc, "--replace"), 0)
	wantFileGone(t, filepath.Join(dir, "spec.md"))
	if got := readAll(t, filepath.Join(dir, "history", "spec.1.md")); got != "inline spec\n" {
		t.Fatalf("history/spec.1.md = %q", got)
	}
	p := itemPath(root, "cli", 1, "a")
	if got := readFrontmatter(t, p)["spec"]; got != "docs/s.md" {
		t.Fatalf("spec field = %q, want docs/s.md", got)
	}

	// An existing path is overwritten without --replace.
	wantExit(t, runIn(t, root, "backlog", "attach", key(1), "spec", doc2), 0)
	if got := readFrontmatter(t, p)["spec"]; got != "docs/t.md" {
		t.Fatalf("spec field after overwrite = %q, want docs/t.md", got)
	}
}

// TestAttachDetach covers --detach: removes the .attach, exit 4 when absent,
// usage error with a path or --replace, and a Log line.
func TestAttachDetach(t *testing.T) {
	root := mkTree(t)
	p := itemPath(root, "cli", 1, "a")
	writeItem(t, root, "cli", 1, "a", readyFields("A", "cli"), "## Log\n")
	doc := mkDoc(t, root, "docs/s.md", "spec\n")

	wantExit(t, runIn(t, root, "backlog", "attach", key(1), "spec", "--detach"), 4)
	wantExit(t, runIn(t, root, "backlog", "attach", key(1), "spec", doc), 0)
	wantExit(t, runIn(t, root, "backlog", "attach", key(1), "spec", doc, "--detach"), 2)
	wantExit(t, runIn(t, root, "backlog", "attach", key(1), "spec", "--detach", "--replace"), 2)
	if got := readFrontmatter(t, p)["spec"]; got != "docs/s.md" {
		t.Fatalf("spec field = %q, want docs/s.md before detach", got)
	}
	wantExit(t, runIn(t, root, "backlog", "attach", key(1), "spec", "--detach", "--by", "me"), 0)
	if got := readFrontmatter(t, p)["spec"]; got != "" {
		t.Fatalf("spec field after detach = %q, want empty", got)
	}
	wantContains(t, readAll(t, p), "detach spec by me", "Log line")
	wantFilePresent(t, doc)
}
