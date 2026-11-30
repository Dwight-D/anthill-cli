package backlog

import (
	"os"
	"path/filepath"
	"strings"
)

// BindingsPath is the task-loop bindings file, relative to the root.
const BindingsPath = ".anthill/task-loop/bindings.md"

// PathBound is one `Path-bound:` line of the bindings file.
type PathBound struct {
	Section string `json:"section"`
	Value   string `json:"value"`
}

// BindingsView is what the CLI reads from the bindings file (F-IP-C34).
type BindingsView struct {
	Exists    bool        `json:"exists"`
	Recipes   []string    `json:"recipes"`
	PathBound []PathBound `json:"path-bound"`
}

// stripListMarker removes one leading list marker ("- ", "* ", "+ ", "1. ").
func stripListMarker(t string) string {
	for _, m := range []string{"- ", "* ", "+ "} {
		if strings.HasPrefix(t, m) {
			return strings.TrimSpace(t[len(m):])
		}
	}
	i := 0
	for i < len(t) && t[i] >= '0' && t[i] <= '9' {
		i++
	}
	if i > 0 && strings.HasPrefix(t[i:], ". ") {
		return strings.TrimSpace(t[i+2:])
	}
	return t
}

// ReadBindings parses the bindings file under root.
func ReadBindings(root string) (*BindingsView, error) {
	v := &BindingsView{Recipes: []string{}, PathBound: []PathBound{}}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(BindingsPath)))
	if err != nil {
		if os.IsNotExist(err) {
			return v, nil
		}
		return nil, err
	}
	v.Exists = true
	h2, h3 := "", ""
	inFence := false
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		switch {
		case strings.HasPrefix(t, "### "):
			h3 = strings.ToLower(strings.TrimSpace(t[4:]))
			if h2 == "test recipes" && IsTestedMode(h3) && !seen[h3] {
				seen[h3] = true
				v.Recipes = append(v.Recipes, h3)
			}
			continue
		case strings.HasPrefix(t, "## "):
			h2, h3 = strings.ToLower(strings.TrimSpace(t[3:])), ""
			continue
		}
		rest, ok := strings.CutPrefix(stripListMarker(t), "Path-bound:")
		if !ok {
			continue
		}
		section := ""
		switch {
		case h2 == "build gate":
			section = "build-gate"
		case h2 == "test compile gate":
			section = "test-compile-gate"
		case h2 == "test recipes" && IsTestedMode(h3):
			section = "recipe:" + h3
		}
		val := strings.TrimSpace(rest)
		if strings.EqualFold(val, "none") || (strings.HasPrefix(val, "<") && strings.HasSuffix(val, ">")) {
			continue
		}
		if section != "" {
			v.PathBound = append(v.PathBound, PathBound{Section: section, Value: val})
		}
	}
	return v, nil
}
