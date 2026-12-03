package e2e_test

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// linesOf decodes acceptanceLines from a work/start payload; it must be a JSON
// array (never null).
func linesOf(t *testing.T, obj map[string]any) []string {
	t.Helper()
	raw, ok := obj["acceptanceLines"].([]any)
	if !ok {
		t.Fatalf("acceptanceLines = %v (%T), want array", obj["acceptanceLines"], obj["acceptanceLines"])
	}
	out := []string{}
	for _, v := range raw {
		s, ok := v.(string)
		if !ok {
			t.Fatalf("acceptanceLines entry %v not a string", v)
		}
		out = append(out, s)
	}
	return out
}

func acceptanceItem(t *testing.T, root string, n int, section string) {
	t.Helper()
	writeItem(t, root, "cli", n, "a", claimedFields("A", "cli"), "## Description\nd\n\n## Acceptance\n"+section+"\n## Log\n")
}

func TestAcceptanceLinesRules(t *testing.T) {
	cases := []struct {
		name    string
		section string
		want    []string
	}{
		{"dash bullets", "- one\n- two\n", []string{"one", "two"}},
		{"star bullets", "* one\n* two\n", []string{"one", "two"}},
		{"numbered", "1. one\n2. two\n10. ten\n", []string{"one", "two", "ten"}},
		{"tag kept verbatim", "- [controller] runs the thing\n- plain\n", []string{"[controller] runs the thing", "plain"}},
		{"continuation joined", "- first line\n  second line\n\tthird line\n- next\n", []string{"first line second line third line", "next"}},
		{"blank lines neither end nor add", "- first\n\n  more\n\n- next\n", []string{"first more", "next"}},
		{"preamble dropped", "Intro text here.\n\n- one\n- two\n", []string{"one", "two"}},
		{"trailing whitespace trimmed", "- one   \n- two\t\n", []string{"one", "two"}},
		{"no list items gives whole text", "It just works.\nReally.\n", []string{"It just works.\nReally."}},
		{"empty section", "\n", []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := mkTree(t)
			acceptanceItem(t, root, 1, c.section)
			got := linesOf(t, workJSON(t, root, 1))
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("acceptanceLines = %q, want %q", got, c.want)
			}
		})
	}
}

func TestAcceptanceLinesEmptyIsArrayNotNull(t *testing.T) {
	root := mkTree(t)
	acceptanceItem(t, root, 1, "\n")
	r := runIn(t, root, "--json", "backlog", "work", key(1))
	wantExit(t, r, 0)
	if !strings.Contains(r.stdout, `"acceptanceLines": []`) && !strings.Contains(r.stdout, `"acceptanceLines":[]`) {
		t.Fatalf("want acceptanceLines [] in output:\n%s", r.stdout)
	}
}

func TestAcceptanceLinesCRLF(t *testing.T) {
	root := mkTree(t)
	acceptanceItem(t, root, 1, "- one\n  more\n- [controller] two\n")
	p := itemPath(root, "cli", 1, "a")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	data := string(b)
	writeRaw(t, p, strings.ReplaceAll(data, "\n", "\r\n"))
	got := linesOf(t, workJSON(t, root, 1))
	want := []string{"one more", "[controller] two"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("acceptanceLines = %q, want %q", got, want)
	}
}

func TestAcceptanceLinesStartVariant(t *testing.T) {
	root := mkTree(t)
	acceptanceItem(t, root, 1, "- one\n- [controller] two\n")
	obj := startJSON(t, root, 1)
	got := linesOf(t, obj)
	want := []string{"one", "[controller] two"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("start acceptanceLines = %q, want %q", got, want)
	}
	if obj["acceptance"] != true {
		t.Fatalf("acceptance = %v, want true", obj["acceptance"])
	}
}
