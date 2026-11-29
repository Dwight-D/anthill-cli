package e2e_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// stageItem writes ANT-1 in-progress, claimed by worker-a, and returns its path.
func stageItem(t *testing.T, root string) string {
	t.Helper()
	writeAtStatus(t, root, 1, "staged", "in-progress")
	return itemPath(root, "cli", 1, "staged")
}

func workDirOf(root string, n int) string { return filepath.Join(backlogDir(root), "work", key(n)) }

// TestStageSetLogAndNoOp covers spec §5.2: the stage verb writes the field,
// appends a Log line, creates the work directory with a catch-all
// .gitignore, and setting the same value again is a silent no-op.
func TestStageSetLogAndNoOp(t *testing.T) {
	root := mkTree(t)
	p := stageItem(t, root)
	r := runIn(t, root, "backlog", "stage", key(1), "implement", "--by", "worker-a")
	wantExit(t, r, 0)
	wantContains(t, r.stdout, key(1), "stage stdout")
	wantFM(t, readFrontmatter(t, p), "stage", "implement")
	wantContains(t, readAll(t, p), "stage implement by worker-a", "Log line")
	wantFilePresent(t, workDirOf(root, 1))
	if got := strings.TrimSpace(readAll(t, filepath.Join(backlogDir(root), "work", ".gitignore"))); got != "*" {
		t.Fatalf("work/.gitignore = %q, want *", got)
	}

	before := readAll(t, p)
	wantExit(t, runIn(t, root, "backlog", "stage", key(1), "implement", "--by", "worker-a"), 0)
	if readAll(t, p) != before {
		t.Fatal("setting the current stage again must not change the file or add a Log line")
	}

	wantExit(t, runIn(t, root, "backlog", "stage", key(1), "run-tests", "--by", "worker-a"), 0)
	wantFM(t, readFrontmatter(t, p), "stage", "run-tests")
	if n := strings.Count(readAll(t, p), "stage implement by"); n != 1 {
		t.Fatalf("stage implement logged %d times, want 1", n)
	}
}

// TestStageJSONAndShow covers the item view: --json on the verb and show carry
// stage; list --stage filters and --fields stage works.
func TestStageJSONAndShow(t *testing.T) {
	root := mkTree(t)
	stageItem(t, root)
	writeAtStatus(t, root, 2, "other", "in-progress")
	r := runIn(t, root, "--json", "backlog", "stage", key(1), "spec", "--by", "worker-a")
	wantExit(t, r, 0)
	if obj := jsonObj(t, r.stdout); obj["stage"] != "spec" {
		t.Fatalf("stage --json = %s", r.stdout)
	}
	r = runIn(t, root, "--json", "backlog", "show", key(1))
	wantExit(t, r, 0)
	if obj := jsonObj(t, r.stdout); obj["stage"] != "spec" {
		t.Fatalf("show --json = %s", r.stdout)
	}
	r = runIn(t, root, "backlog", "show", key(1))
	wantExit(t, r, 0)
	wantContains(t, r.stdout, "stage:", "show detail")
	if obj := jsonObj(t, runIn(t, root, "--json", "backlog", "show", key(2)).stdout); obj["stage"] != nil {
		t.Fatalf("item without a stage must omit the key: %v", obj)
	}

	r = runIn(t, root, "--json", "backlog", "list", "--stage", "spec", "--status", "in-progress")
	wantExit(t, r, 0)
	arr := jsonArr(t, r.stdout)
	if len(arr) != 1 || arr[0]["id"] != key(1) {
		t.Fatalf("list --stage spec = %s", r.stdout)
	}
	wantExit(t, runIn(t, root, "backlog", "list", "--stage", "bogus"), 2)
	r = runIn(t, root, "backlog", "list", "--fields", "id,stage")
	wantExit(t, r, 0)
	wantContains(t, r.stdout, "spec", "list --fields stage")
}

// TestStageGuards covers §5.2 refusals: unknown stage 3; usage errors 2;
// unknown item 4. There is no status check, no claimant check and no --force.
func TestStageGuards(t *testing.T) {
	root := mkTree(t)
	p := stageItem(t, root)
	wantExit(t, runIn(t, root, "backlog", "stage", key(1), "bogus", "--by", "worker-a"), 3)
	if _, ok := readFrontmatter(t, p)["stage"]; ok {
		t.Fatal("refused stage must not be written")
	}
	wantExit(t, runIn(t, root, "backlog", "stage", key(1), "implement", "--by", "worker-a", "--force"), 2)

	wantExit(t, runIn(t, root, "backlog", "stage", key(1), "plan", "--clear", "--by", "worker-a"), 2)
	wantExit(t, runIn(t, root, "backlog", "stage", key(1), "--by", "worker-a"), 2)
	wantExit(t, runIn(t, root, "backlog", "stage", key(99), "plan"), 4)
}

// TestStageAnyStatusAnyActor covers the amended §5.2/§5.10: stage and
// stage --clear succeed from every status (terminal included) and for a
// non-claimant actor, without --force, and log the actor.
func TestStageAnyStatusAnyActor(t *testing.T) {
	root := mkTree(t)
	p := stageItem(t, root)
	wantExit(t, runIn(t, root, "backlog", "stage", key(1), "implement", "--by", "worker-b"), 0)
	wantFM(t, readFrontmatter(t, p), "stage", "implement")
	wantContains(t, readAll(t, p), "stage implement by worker-b", "Log line")

	for i, st := range []string{"new", "triaged", "validation", "blocked", "parked", "done", "discarded"} {
		n := 10 + i
		writeAtStatus(t, root, n, "s-"+st, st)
		wantExit(t, runIn(t, root, "backlog", "stage", key(n), "plan", "--by", "worker-z"), 0)
		wantFM(t, readFrontmatter(t, findAny(t, root, n)), "stage", "plan")
		wantExit(t, runIn(t, root, "backlog", "stage", key(n), "--clear", "--by", "worker-y"), 0)
		if _, ok := readFrontmatter(t, findAny(t, root, n))["stage"]; ok {
			t.Fatalf("%s: --clear must remove stage", st)
		}
		wantFilePresent(t, filepath.Join(backlogDir(root), "work", ".gitignore"))
	}
}

// TestStageClear covers stage --clear: removes the field and logs it.
func TestStageClear(t *testing.T) {
	root := mkTree(t)
	p := stageItem(t, root)
	wantExit(t, runIn(t, root, "backlog", "stage", key(1), "plan", "--by", "worker-a"), 0)
	wantExit(t, runIn(t, root, "backlog", "stage", key(1), "--clear", "--by", "worker-b"), 0)
	wantExit(t, runIn(t, root, "backlog", "stage", key(1), "plan", "--by", "worker-a"), 0)
	wantExit(t, runIn(t, root, "backlog", "stage", key(1), "--clear", "--by", "worker-a"), 0)
	if _, ok := readFrontmatter(t, p)["stage"]; ok {
		t.Fatal("--clear must remove stage")
	}
	wantContains(t, readAll(t, p), "stage cleared by worker-a", "Log line")
}

// TestSetStageRefused covers F-TL-C03: stage is written only by the stage verb.
func TestSetStageRefused(t *testing.T) {
	root := mkTree(t)
	p := stageItem(t, root)
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "stage=plan"), 3)
	if _, ok := readFrontmatter(t, p)["stage"]; ok {
		t.Fatal("set stage= must not write the field")
	}
}

// TestStageEnumValidated covers F-TL-C04: the enum rule checks a hand-written
// stage value, and a valid one on an in-progress item passes.
func TestStageEnumValidated(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "good", withField(claimedFields("G", "cli"), "stage", "write-tests"), "")
	wantExit(t, runIn(t, root, "backlog", "validate"), 0)
	writeItem(t, root, "cli", 2, "bad", withField(claimedFields("B", "cli"), "stage", "nope"), "")
	r := runIn(t, root, "backlog", "validate")
	wantExit(t, r, 3)
	wantContains(t, r.stdout, key(2)+": enum: ", "validate stdout")
}

// TestStageAcrossTransitions covers §5.5 under ANT-12 (every status verb
// succeeds from any status): claim-dropping paths clear the stage, the others
// keep it, and the work directory is never touched.
func TestStageAcrossTransitions(t *testing.T) {
	cases := []struct {
		name string
		args []string
		keep bool
	}{
		{"deliver", []string{"deliver", "--evidence", "ok", "--by", "worker-a"}, true},
		{"block", []string{"block", "waiting"}, true},
		{"close --reject", []string{"close", "--reject", "redo"}, true},
		{"release", []string{"release"}, false},
		{"close --done", []string{"close", "--done"}, false},
		{"close --discard", []string{"close", "--discard", "nope"}, false},
		{"park", []string{"park", "later"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := mkTree(t)
			stageItem(t, root)
			wantExit(t, runIn(t, root, "backlog", "stage", key(1), "implement", "--by", "worker-a"), 0)
			args := append([]string{"backlog", c.args[0], key(1)}, c.args[1:]...)
			wantExit(t, runIn(t, root, args...), 0)
			fm := readFrontmatter(t, findAny(t, root, 1))
			if c.keep {
				wantFM(t, fm, "stage", "implement")
			} else if _, ok := fm["stage"]; ok {
				t.Fatalf("%s must clear stage: %v", c.name, fm)
			}
			wantFilePresent(t, workDirOf(root, 1))
		})
	}

	t.Run("unblock keeps, unblock --release clears", func(t *testing.T) {
		root := mkTree(t)
		stageItem(t, root)
		wantExit(t, runIn(t, root, "backlog", "stage", key(1), "plan", "--by", "worker-a"), 0)
		wantExit(t, runIn(t, root, "backlog", "block", key(1), "w"), 0)
		wantExit(t, runIn(t, root, "backlog", "unblock", key(1)), 0)
		wantFM(t, readFrontmatter(t, findAny(t, root, 1)), "stage", "plan")
		wantExit(t, runIn(t, root, "backlog", "block", key(1), "w"), 0)
		wantExit(t, runIn(t, root, "backlog", "unblock", key(1), "--release"), 0)
		if _, ok := readFrontmatter(t, findAny(t, root, 1))["stage"]; ok {
			t.Fatal("unblock --release must clear stage")
		}
	})
}
