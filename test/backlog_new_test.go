package e2e_test

import (
	"strings"
	"testing"
)

// TestNewPlain covers `backlog new` (§6.1): creates intake/NNNN-<slug>.md
// with status new, dispatch proposed, created-at, reporter, the body
// skeleton, and no workstream; prints the key on stdout, "created" on stderr.
func TestNewPlain(t *testing.T) {
	root := mkTree(t)
	r := runIn(t, root, "backlog", "new", "--title", "Fix the thing", "--value", "removes pain")
	wantExit(t, r, 0)

	id := strings.TrimSpace(r.stdout)
	if id != key(1) {
		t.Fatalf("stdout id = %q, want %q", id, key(1))
	}
	wantContains(t, r.stderr, "created "+key(1), "new stderr")

	path := itemPath(root, "intake", 1, "fix-the-thing")
	wantFilePresent(t, path)
	fm := readFrontmatter(t, path)
	if fm["status"] != "new" || fm["dispatch"] != "proposed" || fm["priority"] != "normal" ||
		fm["reporter"] != "user" || fm["created-at"] == "" {
		t.Fatalf("new item frontmatter = %v", fm)
	}
	body := readAll(t, path)
	for _, h := range []string{"## Description", "## Acceptance", "## Triage", "## Evidence", "## Log"} {
		wantContains(t, body, h, "new item body skeleton")
	}
	if _, ok := fm["workstream"]; ok {
		t.Fatalf("intake item must not carry a workstream key, got %q", fm["workstream"])
	}
	if _, ok := fm["former-id"]; ok {
		t.Fatalf("new item must not carry former-id, got %q", fm["former-id"])
	}
	if fm["title"] != "Fix the thing" {
		t.Fatalf("title = %q, want %q", fm["title"], "Fix the thing")
	}
}

// TestNewJSON covers the --json object shape for `backlog new`.
func TestNewJSON(t *testing.T) {
	root := mkTree(t)
	r := runIn(t, root, "--json", "backlog", "new", "--title", "Add a widget", "--value", "unlocks X")
	wantExit(t, r, 0)

	obj := jsonObj(t, r.stdout)
	if obj["id"] != key(1) {
		t.Fatalf("json id = %v, want %s", obj["id"], key(1))
	}
	if obj["status"] != "new" || obj["dispatch"] != "proposed" {
		t.Fatalf("json status/dispatch = %v/%v, want new/proposed", obj["status"], obj["dispatch"])
	}
	if obj["title"] != "Add a widget" {
		t.Fatalf("json title = %v, want %q", obj["title"], "Add a widget")
	}
	if p, ok := obj["path"].(string); !ok || !strings.HasSuffix(p, "0001-add-a-widget.md") {
		t.Fatalf("json path = %v, want …/0001-add-a-widget.md", obj["path"])
	}
}

// TestNewMissingTitle covers exit 2 when --title is absent (spec §3.1).
func TestNewMissingTitle(t *testing.T) {
	root := mkTree(t)
	r := runIn(t, root, "backlog", "new", "--value", "v")
	wantExit(t, r, 2)
}

// TestNewMissingValue covers exit 2 when --value is absent.
func TestNewMissingValue(t *testing.T) {
	root := mkTree(t)
	r := runIn(t, root, "backlog", "new", "--title", "t")
	wantExit(t, r, 2)
}

// TestNewHintFlag covers --hint recording the hint field (spec §3.1, §7 Q6).
func TestNewHintFlag(t *testing.T) {
	root := mkTree(t)
	r := runIn(t, root, "backlog", "new", "--title", "Hinted item", "--value", "v", "--hint", "cli")
	wantExit(t, r, 0)
	fm := readFrontmatter(t, itemPath(root, "intake", 1, "hinted-item"))
	if fm["hint"] != "cli" {
		t.Fatalf("hint = %q, want cli", fm["hint"])
	}
}

// TestNewBacklogAlias covers the hidden --backlog alias setting the same field
// as --hint (spec §7 Q6: "Support both with the hidden alias").
func TestNewBacklogAlias(t *testing.T) {
	root := mkTree(t)
	r := runIn(t, root, "backlog", "new", "--title", "Aliased item", "--value", "v", "--backlog", "dev")
	wantExit(t, r, 0)
	fm := readFrontmatter(t, itemPath(root, "intake", 1, "aliased-item"))
	if fm["hint"] != "dev" {
		t.Fatalf("--backlog alias set hint = %q, want dev", fm["hint"])
	}
}

// TestNewBacklogAliasHidden confirms --backlog is a HIDDEN alias: it works but
// is not advertised in help (spec §7 Q6).
func TestNewBacklogAliasHidden(t *testing.T) {
	root := mkTree(t)
	r := runIn(t, root, "backlog", "new", "--help")
	wantExit(t, r, 0)
	help := r.stdout + r.stderr
	if strings.Contains(help, "--backlog") {
		t.Fatalf("--backlog should be a hidden alias, but appears in help:\n%s", help)
	}
	wantContains(t, help, "--hint", "new --help")
}

// TestNewSource covers the optional --source field.
func TestNewSource(t *testing.T) {
	root := mkTree(t)
	r := runIn(t, root, "backlog", "new", "--title", "Sourced item", "--value", "v", "--source", "code review")
	wantExit(t, r, 0)
	fm := readFrontmatter(t, itemPath(root, "intake", 1, "sourced-item"))
	if fm["source"] != "code review" {
		t.Fatalf("source = %q, want %q", fm["source"], "code review")
	}
}

// TestNewStampsEmptyTree covers the first `new` on a tree whose workstreams.md
// has no schema line at all (scaffold output before the template carried one):
// both schema: 5 and a key-prefix derived from the root dir name are stamped.
func TestNewStampsEmptyTree(t *testing.T) {
	root := mkTree(t)
	writeRaw(t, backlogDir(root)+"/workstreams.md", "---\nsweep-order: bugs, cli, dev, process\n---\n")
	r := runIn(t, root, "backlog", "new", "--title", "First", "--value", "v")
	wantExit(t, r, 0)
	id := strings.TrimSpace(r.stdout)
	if !strings.HasSuffix(id, "-1") {
		t.Fatalf("first key = %q, want <derived prefix>-1", id)
	}
	ws := readAll(t, backlogDir(root)+"/workstreams.md")
	wantContains(t, ws, "schema: 5", "schema stamped")
	wantContains(t, ws, "key-prefix: "+strings.TrimSuffix(id, "-1"), "prefix stamped")
}

// TestNewDescriptionRequiredForAgents covers §6.1: a filing from an agent
// (a Claude Code session, or reporter supervisor/worker) without a description
// exits 2 and names what the description holds; a human filing stays optional.
func TestNewDescriptionRequiredForAgents(t *testing.T) {
	root := mkTree(t)
	base := []string{"backlog", "new", "--title", "Agent item", "--value", "v"}
	with := func(extra ...string) []string { return append(append([]string{}, base...), extra...) }

	for _, tc := range []struct {
		name string
		env  []string
		args []string
	}{
		{"claude session", []string{"CLAUDECODE=1"}, base},
		{"claude session filing as user", []string{"CLAUDECODE=1"}, with("--reporter", "user")},
		{"reporter flag worker", nil, with("--reporter", "worker")},
		{"reporter env supervisor", []string{"ANTHILL_REPORTER=supervisor"}, base},
		{"blank description", []string{"CLAUDECODE=1"}, with("--description", "  ")},
	} {
		r := runEnv(t, root, tc.env, tc.args...)
		if r.exit != 2 {
			t.Fatalf("%s: exit = %d, want 2\nstderr: %s", tc.name, r.exit, r.stderr)
		}
		wantContains(t, r.stderr, "a description is required", tc.name)
		wantContains(t, r.stderr, "what happened", tc.name)
	}

	// A human terminal (no agent markers) files without one.
	wantExit(t, runIn(t, root, base...), 0)
	// An agent filing with a description succeeds.
	wantExit(t, runEnv(t, root, []string{"CLAUDECODE=1"}, with("--description", "ran X, got Y")...), 0)
}

// TestNewDescriptionStdin covers --description-file - reading stdin.
func TestNewDescriptionStdin(t *testing.T) {
	root := mkTree(t)
	r := runInStdin(t, root, "line one\nline two\n", "backlog", "new", "--title", "Piped", "--value", "v", "--description-file", "-")
	wantExit(t, r, 0)
	wantContains(t, readAll(t, itemPath(root, "intake", 1, "piped")), "## Description\nline one\nline two", "stdin description")
}

// TestNewHelpNamesDescription covers the help stating what a description holds.
func TestNewHelpNamesDescription(t *testing.T) {
	r := runIn(t, mkTree(t), "backlog", "new", "--help")
	wantExit(t, r, 0)
	wantContains(t, r.stdout+r.stderr, "what happened", "new --help")
}

// TestReporterTier covers §4 with ANTHILL_TIER, the tier a harness hook
// reports: subagent → worker (even over ANTHILL_REPORTER); main → the
// session's role mark, else user; the flag wins over all of it; a mark
// without a tier does not apply.
func TestReporterTier(t *testing.T) {
	root := mkTree(t)
	sid := "CLAUDE_CODE_SESSION_ID=sess-sup-1"
	wantExit(t, runEnv(t, root, []string{sid}, "session", "role", "supervisor"), 0)

	for _, tc := range []struct {
		name string
		env  []string
		flag string
		want string
	}{
		{"subagent", []string{"CLAUDECODE=1", "ANTHILL_TIER=subagent", sid}, "", "worker"},
		{"subagent over env", []string{"ANTHILL_TIER=subagent", "ANTHILL_REPORTER=supervisor"}, "", "worker"},
		{"main marked", []string{"CLAUDECODE=1", "ANTHILL_TIER=main", sid}, "", "supervisor"},
		{"main unmarked", []string{"CLAUDECODE=1", "ANTHILL_TIER=main", "CLAUDE_CODE_SESSION_ID=sess-other"}, "", "user"},
		{"main env reporter", []string{"ANTHILL_TIER=main", "ANTHILL_REPORTER=worker", sid}, "", "worker"},
		{"flag wins", []string{"ANTHILL_TIER=subagent"}, "user", "user"},
		{"mark without tier", []string{"CLAUDECODE=1", sid}, "", "worker"},
	} {
		args := []string{"--json", "backlog", "new", "--title", tc.name, "--value", "v", "--description", "d"}
		if tc.flag != "" {
			args = append(args, "--reporter", tc.flag)
		}
		r := runEnv(t, root, tc.env, args...)
		wantExit(t, r, 0)
		if got := jsonObj(t, r.stdout)["reporter"]; got != tc.want {
			t.Fatalf("%s: reporter = %v, want %s", tc.name, got, tc.want)
		}
	}

	// session role with no argument prints the resolved reporter; --clear removes the mark.
	r := runEnv(t, root, []string{"ANTHILL_TIER=main", sid}, "session", "role")
	wantExit(t, r, 0)
	if strings.TrimSpace(r.stdout) != "supervisor" {
		t.Fatalf("session role = %q, want supervisor", r.stdout)
	}
	wantExit(t, runEnv(t, root, []string{sid}, "session", "role", "--clear"), 0)
	r = runEnv(t, root, []string{"ANTHILL_TIER=main", sid}, "session", "role")
	if strings.TrimSpace(r.stdout) != "user" {
		t.Fatalf("session role after clear = %q, want user", r.stdout)
	}
	wantExit(t, runIn(t, root, "session", "role", "supervisor"), 2) // no session known
	wantExit(t, runEnv(t, root, []string{sid}, "session", "role", "robot"), 2)
}

// TestBacklogReporterVerb covers `backlog reporter`: it re-resolves the
// reporter of an untriaged item, logs the change, is a no-op when unchanged,
// and refuses an item that left intake.
func TestBacklogReporterVerb(t *testing.T) {
	root := mkTree(t)
	wantExit(t, runEnv(t, root, []string{"CLAUDECODE=1"}, "backlog", "new", "--title", "Filed", "--value", "v", "--description", "d"), 0)
	path := itemPath(root, "intake", 1, "filed")
	if fm := readFrontmatter(t, path); fm["reporter"] != "worker" {
		t.Fatalf("reporter = %q, want worker", fm["reporter"])
	}
	r := runEnv(t, root, []string{"CLAUDECODE=1", "ANTHILL_TIER=main"}, "backlog", "reporter", key(1))
	wantExit(t, r, 0)
	wantContains(t, r.stderr, "worker → user", "reporter note")
	if fm := readFrontmatter(t, path); fm["reporter"] != "user" {
		t.Fatalf("reporter = %q, want user", fm["reporter"])
	}
	wantContains(t, readAll(t, path), "reporter: worker → user", "log line")
	r = runEnv(t, root, []string{"ANTHILL_TIER=main"}, "backlog", "reporter", key(1))
	wantExit(t, r, 0)
	wantContains(t, r.stderr, "unchanged", "no-op note")
	wantExit(t, runIn(t, root, "backlog", "reporter", key(1), "--reporter", "robot"), 2)

	writeItem(t, root, "cli", 2, "triaged", readyFields("Triaged", "cli"), "")
	wantExit(t, runIn(t, root, "backlog", "reporter", key(2), "--reporter", "worker"), 6)
}
