package backlog

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Placement modes of `work --start` (F-IP-C33).
const (
	PlacementCurrent  = "current"
	PlacementBranch   = "branch"
	PlacementWorktree = "worktree"
)

// PlacementOptions are the `work --start` placement flags.
type PlacementOptions struct {
	Mode     string // "", current, branch, worktree
	Branch   string
	Checkout string
	Worktree string
}

// PlacementResult is the verified placement, reported as data: a problem is
// OK false with a Reason, never an error.
type PlacementResult struct {
	Mode     string `json:"mode"`
	OK       bool   `json:"ok"`
	Reason   string `json:"reason"`
	Branch   string `json:"branch"`
	Checkout string `json:"checkout"`
	Repo     string `json:"repo"`
}

// Validate checks that the flags the mode requires are present.
func (o PlacementOptions) Validate() error {
	switch o.Mode {
	case "", PlacementCurrent:
	case PlacementBranch:
		if o.Branch == "" {
			return invalid("--placement branch needs --branch")
		}
	case PlacementWorktree:
		if o.Branch == "" || o.Worktree == "" {
			return invalid("--placement worktree needs --branch and --worktree")
		}
	default:
		return invalid("illegal placement %q (legal: current, branch, worktree)", o.Mode)
	}
	return nil
}

// gitOut runs git in dir (empty: the process working directory), read-only,
// and returns trimmed stdout. started is false when git could not be run at
// all; otherwise a non-nil err carries git's stderr.
func gitOut(dir string, args ...string) (out string, started bool, err error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	b, runErr := cmd.Output()
	if runErr != nil {
		var ee *exec.ExitError
		if errors.As(runErr, &ee) {
			msg := strings.TrimSpace(string(ee.Stderr))
			if msg == "" {
				msg = runErr.Error()
			}
			return "", true, errors.New(msg)
		}
		return "", false, runErr
	}
	return strings.TrimSpace(string(b)), true, nil
}

func normDir(p string) string {
	if p == "" {
		return ""
	}
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	p = filepath.ToSlash(filepath.Clean(p))
	p = strings.TrimRight(p, "/")
	if runtime.GOOS == "windows" && len(p) >= 2 && p[1] == ':' {
		p = strings.ToLower(p[:1]) + p[1:]
	}
	return p
}

func sameDir(a, b string) bool {
	if normDir(a) == normDir(b) {
		return true
	}
	ia, err1 := os.Stat(a)
	ib, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(ia, ib)
}

// VerifyPlacement checks the placement with read-only git commands (F-IP-C33).
func VerifyPlacement(o PlacementOptions) PlacementResult {
	r := PlacementResult{Mode: o.Mode, OK: true}
	if o.Mode == "" {
		return r
	}
	gitFail := func(err error) PlacementResult {
		r.OK, r.Reason = false, "placement: "+err.Error()
		return r
	}
	switch o.Mode {
	case PlacementCurrent:
		r.Checkout = o.Checkout
		b, _, err := gitOut(o.Checkout, "branch", "--show-current")
		if err != nil {
			return gitFail(err)
		}
		r.Branch = b
	case PlacementBranch:
		r.Checkout, r.Branch = o.Checkout, o.Branch
		b, _, err := gitOut(o.Checkout, "branch", "--show-current")
		if err != nil {
			return gitFail(err)
		}
		if b != o.Branch {
			if b == "" {
				b = "(detached)"
			}
			r.OK, r.Reason = false, "placement mismatch: expected "+o.Branch+", found "+b
		}
	case PlacementWorktree:
		r.Checkout, r.Branch = o.Worktree, o.Branch
		top, started, topErr := gitOut(o.Worktree, "rev-parse", "--show-toplevel")
		if !started {
			return gitFail(topErr)
		}
		cur, started, curErr := gitOut(o.Worktree, "branch", "--show-current")
		if !started {
			return gitFail(curErr)
		}
		found := top
		if topErr != nil {
			found = topErr.Error()
		}
		curName := cur
		switch {
		case curErr != nil:
			curName = "(unknown)"
		case cur == "":
			curName = "(detached)"
		}
		if topErr != nil || curErr != nil || !sameDir(top, o.Worktree) || cur != o.Branch {
			r.OK = false
			r.Reason = "placement mismatch: expected worktree " + o.Worktree + " on " + o.Branch + ", found " + found + " on " + curName
			return r
		}
		list, _, lerr := gitOut(o.Worktree, "worktree", "list", "--porcelain")
		if lerr != nil {
			return gitFail(lerr)
		}
		for _, line := range strings.Split(strings.ReplaceAll(list, "\r\n", "\n"), "\n") {
			if rest, ok := strings.CutPrefix(line, "worktree "); ok {
				r.Repo = strings.TrimSpace(rest)
				break
			}
		}
		if r.Repo != "" && sameDir(r.Repo, o.Worktree) {
			r.OK = false
			r.Reason = "placement mismatch: " + o.Worktree + " is the main checkout, not a linked worktree"
		}
	}
	return r
}
