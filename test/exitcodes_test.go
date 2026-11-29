package e2e_test

import "testing"

// TestExitCodeTable is a consolidated, self-documenting check that each non-zero
// exit class in the spec §2 table is reachable. Each subtest triggers exactly
// one code (2 usage, 3 validation, 4 not_found, 5 conflict, 6 precondition).
// Command-specific behavior is covered in the per-command test files; this test
// exists so the exit-code contract is verified centrally.
func TestExitCodeTable(t *testing.T) {
	t.Run("code2_usage_unknown_flag", func(t *testing.T) {
		root := mkTree(t)
		r := runIn(t, root, "backlog", "list", "--no-such-flag")
		wantExit(t, r, 2)
	})

	t.Run("code2_usage_missing_required", func(t *testing.T) {
		root := mkTree(t)
		r := runIn(t, root, "backlog", "new", "--value", "v") // missing --title
		wantExit(t, r, 2)
	})

	t.Run("code2_usage_malformed_id", func(t *testing.T) {
		root := mkTree(t)
		r := runIn(t, root, "backlog", "show", "../x") // not a key, a number, or a former id
		wantExit(t, r, 2)
		wantContains(t, r.stderr, `invalid item id "../x"`, "malformed id stderr")
	})

	t.Run("code3_validation_illegal_enum", func(t *testing.T) {
		root := mkTree(t)
		writeItem(t, root, "cli", 1, "ec3-item", readyFields("Ec3 item", "cli"), "body")
		r := runIn(t, root, "backlog", "set", key(1), "status=not-a-status")
		wantExit(t, r, 3)
	})

	t.Run("code4_not_found_show", func(t *testing.T) {
		root := mkTree(t)
		r := runIn(t, root, "backlog", "show", "does-not-exist") // slug-shaped: a former id matching nothing
		wantExit(t, r, 4)
	})

	t.Run("code5_conflict_renumber_taken", func(t *testing.T) {
		root := mkTree(t)
		writeItem(t, root, "cli", 1, "ec5-a", readyFields("Ec5 a", "cli"), "body")
		writeItem(t, root, "cli", 2, "ec5-b", readyFields("Ec5 b", "cli"), "body")
		r := runIn(t, root, "backlog", "renumber", "1", "--to", "2")
		wantExit(t, r, 5)
	})

	t.Run("code6_precondition_triage_not_new", func(t *testing.T) {
		root := mkTree(t)
		writeItem(t, root, "cli", 1, "ec6-item", readyFields("Ec6 item", "cli"), "body")
		r := runIn(t, root, "backlog", "triage", key(1), "workstream=cli", "summary=s", "change-type=doc",
			"risk=additive", "verify=go test ./...", "disposition=auto")
		wantExit(t, r, 6)
	})
}
