package e2e_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestSetMutateInPlace covers `backlog set` updating a free key in place.
func TestSetMutateInPlace(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "some-item", readyFields("Some item", "cli"), "body")
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "priority=high"), 0)
	if fm := readFrontmatter(t, itemPath(root, "cli", 1, "some-item")); fm["priority"] != "high" {
		t.Fatalf("priority = %q, want high", fm["priority"])
	}
}

// TestSetFreeFields covers every free key in one atomic write (§6.5).
func TestSetFreeFields(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "free", readyFields("Free", "cli"), "body")
	r := runIn(t, root, "backlog", "set", key(1), "summary=new summary", "note=a note", "priority=low",
		"disposition=design", "change-type=doc", "risk=reversible", "verify=none", "source=chat")
	wantExit(t, r, 0)
	fm := readFrontmatter(t, itemPath(root, "cli", 1, "free"))
	for k, v := range map[string]string{"summary": "new summary", "note": "a note", "priority": "low",
		"disposition": "design", "change-type": "doc", "risk": "reversible", "verify": "none", "source": "chat"} {
		if fm[k] != v {
			t.Fatalf("%s = %q, want %q", k, fm[k], v)
		}
	}
}

// TestSetWorkstreamMovesFile covers reassigning a triaged item: the file moves
// into backlog/<ws>/ with id/filename unchanged, and the move is logged.
func TestSetWorkstreamMovesFile(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "move-me", readyFields("Move me", "cli"), "body")
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "workstream=dev"), 0)
	wantFileGone(t, itemPath(root, "cli", 1, "move-me"))
	moved := itemPath(root, "dev", 1, "move-me")
	if fm := readFrontmatter(t, moved); fm["workstream"] != "dev" {
		t.Fatalf("workstream = %q, want dev", fm["workstream"])
	}
	wantContains(t, readAll(t, moved), "move cli → dev", "Log after reassign")
}

// TestSetWorkstreamOnIntakeRefused covers exit 6: an untriaged item gets its
// workstream only through triage.
func TestSetWorkstreamOnIntakeRefused(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "intake", 1, "raw", newFields("Raw"), "body")
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "workstream=cli"), 6)
	wantFilePresent(t, itemPath(root, "intake", 1, "raw"))
}

// TestSetTitleEditKeepsId confirms a title edit does NOT change the id (the
// number): the slug tail stays as created, the item stays number 1.
func TestSetTitleEditKeepsId(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "original-id", readyFields("Original title", "cli"), "body")
	r := runIn(t, root, "--json", "backlog", "set", key(1), "title=Completely different now")
	wantExit(t, r, 0)
	if obj := jsonObj(t, r.stdout); obj["id"] != key(1) {
		t.Fatalf("id after title edit = %v, want %s", obj["id"], key(1))
	}
	path := findItemPath(t, root, "cli", 1)
	if path == "" {
		t.Fatal("item 1 vanished from cli/ after a title edit")
	}
	if fm := readFrontmatter(t, path); fm["title"] != "Completely different now" {
		t.Fatalf("title = %q, want the edited value", fm["title"])
	}
	if findItemPath(t, root, "cli", 2) != "" {
		t.Fatal("title edit must not allocate a new number")
	}
}

// TestSetTitleKeepsFilename covers `set title=`: the frontmatter title is
// rewritten in place, the filename keeps its creation slug, no rename is
// logged, and the item still resolves by key with a mismatched slug.
func TestSetTitleKeepsFilename(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "intake", 1, "old-title", newFields("Old title"), "body")
	oldPath := itemPath(root, "intake", 1, "old-title")
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "title=Brand new title"), 0)

	path := findItemPath(t, root, "intake", 1)
	if filepath.Base(path) != "0001-old-title.md" {
		t.Fatalf("after title edit item 1 is at %q, want 0001-old-title.md", path)
	}
	wantFilePresent(t, oldPath)
	wantFileGone(t, itemPath(root, "intake", 1, "brand-new-title"))
	if fm := readFrontmatter(t, path); fm["title"] != "Brand new title" {
		t.Fatalf("title = %q, want Brand new title", fm["title"])
	}
	if strings.Contains(readAll(t, path), "rename ") {
		t.Fatal("title edit must not write a rename Log line")
	}

	r := runIn(t, root, "--json", "backlog", "show", key(1))
	wantExit(t, r, 0)
	if obj := jsonObj(t, r.stdout); obj["id"] != key(1) || obj["title"] != "Brand new title" {
		t.Fatalf("show after retitle = id %v title %v", obj["id"], obj["title"])
	}
}

// TestSetTitleMismatchedSlugValidates confirms a slug that no longer matches
// the title is not reported by validate.
func TestSetTitleMismatchedSlugValidates(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "old-title", readyFields("Old title", "cli"), "body")
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "title=Brand new title"), 0)
	r := runIn(t, root, "backlog", "validate")
	if strings.Contains(r.stdout, "filename-form") || strings.Contains(r.stderr, "filename-form") {
		t.Fatalf("validate flagged a slug/title mismatch: %q %q", r.stdout, r.stderr)
	}
}

// TestSetValueEditable confirms value is editable via set.
func TestSetValueEditable(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "val-item", readyFields("Val item", "cli"), "body")
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "value=a brand new value"), 0)
	if fm := readFrontmatter(t, itemPath(root, "cli", 1, "val-item")); fm["value"] != "a brand new value" {
		t.Fatalf("value = %q, want edited", fm["value"])
	}
}

// TestSetStatusAndDispatchRefused covers §2: status and dispatch move only
// through their verbs; `set status=` / `set dispatch=` exit 3, file untouched.
func TestSetStatusAndDispatchRefused(t *testing.T) {
	root := mkTree(t)
	f := readyFields("Gate item", "cli")
	f["dispatch"] = "proposed"
	writeItem(t, root, "cli", 1, "gate-item", f, "body")
	for _, pair := range []string{"status=in-progress", "status=done", "status=triaged", "dispatch=approved", "dispatch=fast-tracked"} {
		wantExit(t, runIn(t, root, "backlog", "set", key(1), pair), 3)
	}
	fm := readFrontmatter(t, itemPath(root, "cli", 1, "gate-item"))
	if fm["status"] != "triaged" || fm["dispatch"] != "proposed" {
		t.Fatalf("refused set changed the file: %v", fm)
	}
}

// TestSetCLIOwnedKeysRefused covers exit 3 for stamps, claim fields, reporter,
// and keys outside the schema.
func TestSetCLIOwnedKeysRefused(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "owned", readyFields("Owned", "cli"), "body")
	for _, pair := range []string{"id=" + key(9), "former-id=x", "created-at=x", "claimed-by=x", "session=x", "reporter=worker", "value-verdict=ADVANCE"} {
		wantExit(t, runIn(t, root, "backlog", "set", key(1), pair), 3)
	}
	wantFilePresent(t, itemPath(root, "cli", 1, "owned"))
	if findItemPath(t, root, "cli", 9) != "" {
		t.Fatal("refused set id= must not create item 9")
	}
}

// TestSetIllegalEnum covers exit 3 for an illegal enum value, file untouched.
func TestSetIllegalEnum(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "enum-item", readyFields("Enum item", "cli"), "body")
	for _, pair := range []string{"risk=bogus-value", "priority=urgent", "disposition=AUTO"} {
		wantExit(t, runIn(t, root, "backlog", "set", key(1), pair), 3)
	}
	fm := readFrontmatter(t, itemPath(root, "cli", 1, "enum-item"))
	if fm["risk"] != "additive" || fm["priority"] != "normal" || fm["disposition"] != "auto" {
		t.Fatalf("rejected write must leave file untouched: %v", fm)
	}
}

// TestSetUnknownWorkstream covers exit 3 for a non-existent workstream dir.
func TestSetUnknownWorkstream(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "ws-item", readyFields("Ws item", "cli"), "body")
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "workstream=ghoststream"), 3)
	wantFilePresent(t, itemPath(root, "cli", 1, "ws-item"))
}

// TestSetNotFound covers exit 4 when the id does not exist (key, bare number,
// and slug-shaped former-id lookups alike).
func TestSetNotFound(t *testing.T) {
	root := mkTree(t)
	wantExit(t, runIn(t, root, "backlog", "set", key(99), "priority=high"), 4)
	wantExit(t, runIn(t, root, "backlog", "set", "99", "priority=high"), 4)
	wantExit(t, runIn(t, root, "backlog", "set", "no-such-item", "priority=high"), 4)
}

// TestSetUsage covers exit 2 for no pair and a malformed pair.
func TestSetUsage(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "u", readyFields("U", "cli"), "body")
	wantExit(t, runIn(t, root, "backlog", "set", key(1)), 2)
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "priorityhigh"), 2)
}

// TestSetJSON confirms set returns the updated item object under --json, with
// the canonical key as id even when given the bare number.
func TestSetJSON(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "json-set-item", readyFields("Json set item", "cli"), "body")
	r := runIn(t, root, "--json", "backlog", "set", "1", "priority=high")
	wantExit(t, r, 0)
	obj := jsonObj(t, r.stdout)
	if obj["priority"] != "high" || obj["id"] != key(1) {
		t.Fatalf("json = %v", obj)
	}
}

// ---- --acceptance / --acceptance-file (ANT-32) --------------------------------

const acceptBody = "## Why\n\nbecause\n\n## Acceptance\n\n- old line one\n- old line two\n\n## Notes\n\nkeep me\n"

// runInStdin runs the binary against root with stdin fed from in.
func runInStdin(t *testing.T, root, in string, args ...string) result {
	t.Helper()
	cmd := exec.Command(binPath, append([]string{"--root", root}, args...)...)
	cmd.Env = hermeticEnv()
	cmd.Stdin = strings.NewReader(in)
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	code := 0
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("run %v: %v", args, err)
		}
		code = ee.ExitCode()
	}
	return result{stdout: so.String(), stderr: se.String(), exit: code}
}

// section returns the text between "## <name>" and the next "## " heading.
func section(t *testing.T, doc, name string) string {
	t.Helper()
	_, rest, ok := strings.Cut(doc, "## "+name+"\n")
	if !ok {
		t.Fatalf("no ## %s section in:\n%s", name, doc)
	}
	if i := strings.Index(rest, "\n## "); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

func acceptItem(t *testing.T) (root, path string) {
	t.Helper()
	root = mkTree(t)
	writeItem(t, root, "cli", 1, "acc", readyFields("Acc", "cli"), acceptBody)
	return root, itemPath(root, "cli", 1, "acc")
}

// TestSetAcceptanceReplaces covers --acceptance: only the Acceptance body
// changes, other sections stay byte-identical, and the change is logged.
func TestSetAcceptanceReplaces(t *testing.T) {
	root, path := acceptItem(t)
	before := readAll(t, path)
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "--acceptance", "- new line A\n- new line B"), 0)
	after := readAll(t, path)
	acc := section(t, after, "Acceptance")
	wantContains(t, acc, "- new line A", "Acceptance body")
	wantContains(t, acc, "- new line B", "Acceptance body")
	if strings.Contains(acc, "old line") {
		t.Fatalf("old acceptance text survived: %q", acc)
	}
	wantContains(t, after, "## Why\n\nbecause\n", "Why section")
	wantContains(t, after, "## Notes\n\nkeep me\n", "Notes section")
	if section(t, before, "Why") != section(t, after, "Why") {
		t.Fatal("Why section changed")
	}
	wantContains(t, after, "## Log", "Log after acceptance change")
	wantContains(t, strings.ToLower(after), "acceptance-set", "Log line naming the change")
}

// TestSetAcceptanceCombinesWithPairs covers key=value plus --acceptance in one call.
func TestSetAcceptanceCombinesWithPairs(t *testing.T) {
	root, path := acceptItem(t)
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "priority=high", "--acceptance", "- combined"), 0)
	if fm := readFrontmatter(t, path); fm["priority"] != "high" {
		t.Fatalf("priority = %q, want high", fm["priority"])
	}
	wantContains(t, section(t, readAll(t, path), "Acceptance"), "- combined", "Acceptance body")
}

// TestSetAcceptanceFile covers --acceptance-file with a path.
func TestSetAcceptanceFile(t *testing.T) {
	root, path := acceptItem(t)
	f := filepath.Join(t.TempDir(), "acc.txt")
	if err := os.WriteFile(f, []byte("- from file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "--acceptance-file", f), 0)
	acc := section(t, readAll(t, path), "Acceptance")
	wantContains(t, acc, "- from file", "Acceptance body")
	if strings.Contains(acc, "old line") {
		t.Fatalf("old acceptance survived: %q", acc)
	}
}

// TestSetAcceptanceStdin covers --acceptance-file - reading stdin.
func TestSetAcceptanceStdin(t *testing.T) {
	root, path := acceptItem(t)
	wantExit(t, runInStdin(t, root, "- from stdin\n- second\n", "backlog", "set", key(1), "--acceptance-file", "-"), 0)
	acc := section(t, readAll(t, path), "Acceptance")
	wantContains(t, acc, "- from stdin", "Acceptance body")
	wantContains(t, acc, "- second", "Acceptance body")
	wantContains(t, readAll(t, path), "## Notes\n\nkeep me\n", "Notes section")
}

// TestSetAcceptanceErrorsLeaveFileUntouched covers exit 3 and byte-identity
// for: both flags, empty text, whitespace-only text, unreadable file.
func TestSetAcceptanceErrorsLeaveFileUntouched(t *testing.T) {
	root, path := acceptItem(t)
	before := readAll(t, path)
	f := filepath.Join(t.TempDir(), "acc.txt")
	if err := os.WriteFile(f, []byte("- x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string][]string{
		"both flags":      {"--acceptance", "- a", "--acceptance-file", f},
		"empty":           {"--acceptance", ""},
		"whitespace":      {"--acceptance", "   \n\t "},
		"missing file":    {"--acceptance-file", filepath.Join(t.TempDir(), "nope.txt")},
		"pair plus empty": {"priority=high", "--acceptance", " "},
	}
	for name, extra := range cases {
		r := runIn(t, root, append([]string{"backlog", "set", key(1)}, extra...)...)
		if r.exit != 3 {
			t.Fatalf("%s: exit %d, want 3 (stderr %q)", name, r.exit, r.stderr)
		}
		if strings.TrimSpace(r.stderr) == "" {
			t.Fatalf("%s: no message on stderr", name)
		}
		if got := readAll(t, path); got != before {
			t.Fatalf("%s: file changed", name)
		}
	}
	wantExit(t, runInStdin(t, root, "  \n", "backlog", "set", key(1), "--acceptance-file", "-"), 3)
	if readAll(t, path) != before {
		t.Fatal("empty stdin changed the file")
	}
}

// TestSetAcceptanceNoArgsStillUsage keeps exit 2 for neither pairs nor flags.
func TestSetAcceptanceNoArgsStillUsage(t *testing.T) {
	root, _ := acceptItem(t)
	wantExit(t, runIn(t, root, "backlog", "set", key(1)), 2)
}

// TestSetAcceptancePreservesCRLF covers keeping the file's line endings.
func TestSetAcceptancePreservesCRLF(t *testing.T) {
	root, path := acceptItem(t)
	raw := strings.ReplaceAll(readAll(t, path), "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\n", "\r\n")
	writeRaw(t, path, raw)
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "--acceptance", "- crlf new"), 0)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	wantContains(t, got, "- crlf new", "Acceptance body")
	if strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
		t.Fatalf("bare LF found in a CRLF file:\n%q", got)
	}
	wantContains(t, got, "keep me\r\n", "Notes section kept CRLF")
}

// TestSetAcceptanceMissingSection covers creating Acceptance when absent.
func TestSetAcceptanceMissingSection(t *testing.T) {
	root := mkTree(t)
	writeItem(t, root, "cli", 1, "noacc", readyFields("No acc", "cli"), "## Why\n\nbecause\n")
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "--acceptance", "- created"), 0)
	got := readAll(t, itemPath(root, "cli", 1, "noacc"))
	wantContains(t, section(t, got, "Acceptance"), "- created", "created Acceptance")
	wantContains(t, got, "## Why\n\nbecause\n", "Why section")
}

// TestSetAcceptanceIgnoresFencedHeading covers a fenced "## Acceptance" line.
func TestSetAcceptanceIgnoresFencedHeading(t *testing.T) {
	root := mkTree(t)
	body := "## Why\n\n```\n## Acceptance\nfake\n```\n\n## Acceptance\n\n- real old\n"
	writeItem(t, root, "cli", 1, "fence", readyFields("Fence", "cli"), body)
	wantExit(t, runIn(t, root, "backlog", "set", key(1), "--acceptance", "- real new"), 0)
	got := readAll(t, itemPath(root, "cli", 1, "fence"))
	wantContains(t, got, "```\n## Acceptance\nfake\n```", "fenced block untouched")
	wantContains(t, got, "- real new", "real Acceptance replaced")
	if strings.Contains(got, "real old") {
		t.Fatal("real Acceptance not replaced")
	}
}

// TestSetHelpDocumentsAcceptanceFlags covers --help.
func TestSetHelpDocumentsAcceptanceFlags(t *testing.T) {
	r := run(t, "backlog", "set", "--help")
	out := r.stdout + r.stderr
	wantContains(t, out, "--acceptance", "set --help")
	wantContains(t, out, "--acceptance-file", "set --help")
}
