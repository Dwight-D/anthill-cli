package e2e_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Tests for `backlog work --start` (spec-item-plan.md F-IP-C31..C34).

// startJSON runs `work --start --json` for item n and returns the object.
func startJSON(t *testing.T, root string, n int, extra ...string) map[string]any {
	t.Helper()
	args := append([]string{"--json", "backlog", "work", key(n), "--start"}, extra...)
	r := runIn(t, root, args...)
	wantExit(t, r, 0)
	return jsonObj(t, r.stdout)
}

func startOf(t *testing.T, obj map[string]any) map[string]any {
	t.Helper()
	s, ok := obj["start"].(map[string]any)
	if !ok {
		t.Fatalf("no start object: %v", obj)
	}
	return s
}

func placementOf(t *testing.T, obj map[string]any) map[string]any {
	t.Helper()
	p, ok := startOf(t, obj)["placement"].(map[string]any)
	if !ok {
		t.Fatalf("no start.placement object: %v", obj)
	}
	return p
}

// git runs git in dir with a fixed identity and returns trimmed output.
func gitC(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)
	cmd := exec.Command("git", full...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

// commitRepo returns a git repo with one commit and its current branch name.
func commitRepo(t *testing.T) (dir, branch string) {
	t.Helper()
	dir = t.TempDir()
	gitInitRepo(t, dir)
	gitC(t, dir, "commit", "--allow-empty", "-m", "init")
	return dir, gitC(t, dir, "branch", "--show-current")
}

func sameDir(t *testing.T, a, b string) bool {
	t.Helper()
	ia, err := os.Stat(a)
	if err != nil {
		t.Fatalf("stat %q: %v", a, err)
	}
	ib, err := os.Stat(b)
	if err != nil {
		t.Fatalf("stat %q: %v", b, err)
	}
	return os.SameFile(ia, ib)
}

// TestStartClaimsAndKeepsClaim covers F-IP-C31: start claims as
// task-loop:<KEY>, reports the earlier claimant, writes no stage, creates the
// work directory, and on relaunch keeps the claim without touching the item.
func TestStartClaimsAndKeepsClaim(t *testing.T) {
	root := mkTree(t)
	writeAtStatus(t, root, 1, "live", "in-progress") // claimed by worker-a
	p := itemPath(root, "cli", 1, "live")

	obj := startJSON(t, root, 1)
	st := startOf(t, obj)
	if st["claimed"] != true || st["claimed-by-before"] != "worker-a" {
		t.Fatalf("start = %v, want claimed true, claimed-by-before worker-a", st)
	}
	fm := readFrontmatter(t, p)
	if fm["claimed-by"] != "task-loop:"+key(1) || fm["status"] != "in-progress" {
		t.Fatalf("item after start = %v", fm)
	}
	if fm["stage"] != "" {
		t.Fatalf("start must write no stage, got %q", fm["stage"])
	}
	if obj["id"] != key(1) || obj["exists"] != true {
		t.Fatalf("start must print the work object: %v", obj)
	}
	wantFilePresent(t, workDirOf(root, 1))

	before := readAll(t, p)
	st = startOf(t, startJSON(t, root, 1))
	if st["claimed"] != true || st["claimed-by-before"] != "task-loop:"+key(1) {
		t.Fatalf("relaunch start = %v", st)
	}
	if readAll(t, p) != before {
		t.Fatal("relaunch start must leave the item untouched")
	}

	// A triaged item is claimed from nobody.
	writeItem(t, root, "cli", 2, "ready", readyFields("R", "cli"), "## Log\n")
	st = startOf(t, startJSON(t, root, 2))
	if st["claimed"] != true || st["claimed-by-before"] != "" {
		t.Fatalf("start on triaged item = %v", st)
	}
	fm = readFrontmatter(t, itemPath(root, "cli", 2, "ready"))
	if fm["status"] != "in-progress" || fm["claimed-by"] != "task-loop:"+key(2) {
		t.Fatalf("triaged item after start = %v", fm)
	}
}

// TestStartUsageErrors covers F-IP-C31/C32/C33: --start needs --json, a
// missing placement flag is exit 3, an unknown item is exit 4.
func TestStartUsageErrors(t *testing.T) {
	root := mkTree(t)
	writeAtStatus(t, root, 1, "live", "in-progress")
	wantExit(t, runIn(t, root, "backlog", "work", key(1), "--start"), 3)
	for _, extra := range [][]string{
		{"--placement", "branch"},
		{"--placement", "worktree", "--branch", "b"},
		{"--placement", "worktree", "--worktree", t.TempDir()},
	} {
		args := append([]string{"--json", "backlog", "work", key(1), "--start"}, extra...)
		wantExit(t, runIn(t, root, args...), 3)
	}
	wantExit(t, runIn(t, root, "--json", "backlog", "work", key(99), "--start"), 4)
}

// TestStartPlacementNone covers F-IP-C33: no --placement gives mode "", ok.
func TestStartPlacementNone(t *testing.T) {
	root := mkTree(t)
	writeAtStatus(t, root, 1, "live", "in-progress")
	pl := placementOf(t, startJSON(t, root, 1))
	if pl["mode"] != "" || pl["ok"] != true || pl["reason"] != "" || pl["branch"] != "" || pl["repo"] != "" {
		t.Fatalf("placement = %v", pl)
	}
}

// TestStartPlacementCurrentAndBranch covers F-IP-C33 current and branch modes
// against a temp git repo, including detached HEAD and a non-repo directory.
func TestStartPlacementCurrentAndBranch(t *testing.T) {
	root := mkTree(t)
	writeAtStatus(t, root, 1, "live", "in-progress")
	repo, branch := commitRepo(t)
	gitC(t, repo, "checkout", "-b", "task-loop-ANT-1")

	pl := placementOf(t, startJSON(t, root, 1, "--placement", "current", "--checkout", repo))
	if pl["ok"] != true || pl["branch"] != "task-loop-ANT-1" || pl["mode"] != "current" {
		t.Fatalf("current placement = %v", pl)
	}

	pl = placementOf(t, startJSON(t, root, 1, "--placement", "branch", "--branch", "task-loop-ANT-1", "--checkout", repo))
	if pl["ok"] != true || pl["mode"] != "branch" || pl["branch"] != "task-loop-ANT-1" || pl["reason"] != "" {
		t.Fatalf("branch placement = %v", pl)
	}

	pl = placementOf(t, startJSON(t, root, 1, "--placement", "branch", "--branch", "other", "--checkout", repo))
	if pl["ok"] != false || pl["reason"] != "placement mismatch: expected other, found task-loop-ANT-1" {
		t.Fatalf("mismatch placement = %v", pl)
	}

	gitC(t, repo, "checkout", "--detach")
	pl = placementOf(t, startJSON(t, root, 1, "--placement", "branch", "--branch", branch, "--checkout", repo))
	if pl["ok"] != false || pl["reason"] != "placement mismatch: expected "+branch+", found (detached)" {
		t.Fatalf("detached placement = %v", pl)
	}

	// Not a git repository: data, not an exit code.
	pl = placementOf(t, startJSON(t, root, 1, "--placement", "branch", "--branch", "x", "--checkout", t.TempDir()))
	if pl["ok"] != false {
		t.Fatalf("non-repo placement = %v, want ok false", pl)
	}
	if reason, _ := pl["reason"].(string); !strings.HasPrefix(reason, "placement: ") {
		t.Fatalf("non-repo reason = %q, want prefix %q", reason, "placement: ")
	}

	// Git runs read-only: the repo's HEAD is unchanged by the calls above.
	if got := gitC(t, repo, "status", "--porcelain"); got != "" {
		t.Fatalf("start modified the repo: %q", got)
	}
}

// TestStartPlacementWorktree covers F-IP-C33 worktree mode: a linked worktree
// on the named branch is ok and reports the main checkout as repo; separator
// style and a trailing separator do not matter; the main checkout, a wrong
// branch and a missing path are data problems.
func TestStartPlacementWorktree(t *testing.T) {
	root := mkTree(t)
	writeAtStatus(t, root, 1, "live", "in-progress")
	repo, mainBranch := commitRepo(t)
	wt := filepath.Join(t.TempDir(), "wt")
	gitC(t, repo, "worktree", "add", "-b", "task-loop-ANT-1", wt)

	pl := placementOf(t, startJSON(t, root, 1, "--placement", "worktree", "--branch", "task-loop-ANT-1", "--worktree", wt))
	if pl["ok"] != true || pl["mode"] != "worktree" || pl["reason"] != "" || pl["branch"] != "task-loop-ANT-1" {
		t.Fatalf("worktree placement = %v", pl)
	}
	if got, _ := pl["repo"].(string); got == "" || !sameDir(t, got, repo) {
		t.Fatalf("repo = %v, want the main checkout %s", pl["repo"], repo)
	}
	if got, _ := pl["checkout"].(string); got == "" || !sameDir(t, got, wt) {
		t.Fatalf("checkout = %v, want %s", pl["checkout"], wt)
	}

	for _, variant := range []string{filepath.ToSlash(wt), wt + string(os.PathSeparator), filepath.ToSlash(wt) + "/"} {
		pl = placementOf(t, startJSON(t, root, 1, "--placement", "worktree", "--branch", "task-loop-ANT-1", "--worktree", variant))
		if pl["ok"] != true {
			t.Fatalf("path spelling %q: placement = %v", variant, pl)
		}
	}

	pl = placementOf(t, startJSON(t, root, 1, "--placement", "worktree", "--branch", "other", "--worktree", wt))
	if pl["ok"] != false {
		t.Fatalf("wrong branch placement = %v", pl)
	}
	if reason, _ := pl["reason"].(string); !strings.HasPrefix(reason, "placement mismatch: expected worktree ") {
		t.Fatalf("wrong-branch reason = %q", reason)
	}

	pl = placementOf(t, startJSON(t, root, 1, "--placement", "worktree", "--branch", mainBranch, "--worktree", repo))
	if pl["ok"] != false {
		t.Fatalf("main checkout placement = %v", pl)
	}
	if reason, _ := pl["reason"].(string); !strings.Contains(reason, "is the main checkout, not a linked worktree") {
		t.Fatalf("main-checkout reason = %q", reason)
	}

	pl = placementOf(t, startJSON(t, root, 1, "--placement", "worktree", "--branch", "x", "--worktree", filepath.Join(t.TempDir(), "absent")))
	if pl["ok"] != false || pl["reason"] == "" {
		t.Fatalf("missing worktree placement = %v", pl)
	}
}

// TestStartBindings covers F-IP-C34: exists, the tested modes with a
// `### <mode>` heading under ## Test recipes (non-tested headings do not
// count), and Path-bound: lines with their section.
func TestStartBindings(t *testing.T) {
	root := mkTree(t)
	writeAtStatus(t, root, 1, "live", "in-progress")

	b := startOf(t, startJSON(t, root, 1))["bindings"].(map[string]any)
	if b["exists"] != false {
		t.Fatalf("bindings without a file = %v", b)
	}
	if r, _ := b["recipes"].([]any); len(r) != 0 {
		t.Fatalf("recipes = %v, want []", b["recipes"])
	}
	if pb, ok := b["path-bound"].([]any); !ok || len(pb) != 0 {
		t.Fatalf("path-bound = %v, want []", b["path-bound"])
	}

	mkDoc(t, root, ".anthill/task-loop/bindings.md", strings.Join([]string{
		"# Bindings",
		"",
		"## Build gate",
		"- `repo/`: `make`",
		"- Path-bound: the Editor at E:/game",
		"",
		"## Test compile gate",
		"Path-bound: a licensed compiler",
		"",
		"## Test recipes",
		"### unit",
		"- `go test ./...`",
		"### build",
		"- `go build`",
		"### unity-play",
		"- Path-bound: the Editor at E:/game",
		"### http",
		"- `curl`",
		"",
		"## Branch and commit policy",
		"Path-bound: not a gate line",
		"",
	}, "\n"))
	b = startOf(t, startJSON(t, root, 1))["bindings"].(map[string]any)
	if b["exists"] != true {
		t.Fatalf("bindings = %v, want exists", b)
	}
	got := map[string]bool{}
	for _, r := range b["recipes"].([]any) {
		got[r.(string)] = true
	}
	for _, m := range []string{"unit", "unity-play", "http"} {
		if !got[m] {
			t.Fatalf("recipes = %v, missing %s", b["recipes"], m)
		}
	}
	if got["build"] || len(got) != 3 {
		t.Fatalf("recipes = %v, want exactly the tested modes with headings", b["recipes"])
	}
	bySection := map[string]string{}
	for _, e := range b["path-bound"].([]any) {
		m := e.(map[string]any)
		bySection[m["section"].(string)] = strings.TrimSpace(m["value"].(string))
	}
	want := map[string]string{
		"build-gate":        "the Editor at E:/game",
		"test-compile-gate": "a licensed compiler",
		"recipe:unity-play": "the Editor at E:/game",
	}
	for sec, val := range want {
		if bySection[sec] != val {
			t.Fatalf("path-bound %s = %q, want %q (all: %v)", sec, bySection[sec], val, bySection)
		}
	}
}
