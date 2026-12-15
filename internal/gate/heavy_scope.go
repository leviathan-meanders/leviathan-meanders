// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"slices"
	"strings"
)

// Under ADR-0020, heavy.yml runs nightly and on demand in full mode;
// lm-gate heavy-scope keeps its push calculation for regression checks
// (TC-173, TC-174; owner, 2026-12-13; spec 00 §3.9.3).
// Example: in push simulation, docs/a.md tests no package;
// modules/x/a.go tests modules/x and its importers; scripts/a.sh tests
// everything.

// HeavyScope says what one heavy run tests.
type HeavyScope struct {
	Full   bool
	Reason string
	Dirs   []string // package folders, "./a/b", sorted
	Files  []string // changed paths, quoted for display
}

// fullAreas are the folders whose change needs the full heavy run.
var fullAreas = []string{".github/", ".opencode/", "scripts/",
	"internal/gate/", "cmd/lm-gate/"}

// fullFiles are the files whose change needs the full heavy run. The
// gate's own tests read spec 00, so it is one of them.
var fullFiles = []string{"go.mod", "go.sum", "go.work", "agents.md",
	"claude.md", "gemini.md", "lefthook.yml", "specs/00-gates.md"}

// ScopeHeavy decides the heavy scope for event, comparing commit base
// with commit head. Base is the commit of the newest heavy run on main
// that passed, so every commit since then is tested (E-107). An
// unreadable or untrusted Git input gives the full run; an unreadable
// package input fails the scope closed (E-108).
func ScopeHeavy(root, event, base, head string) (HeavyScope, error) {
	return scopeHeavy(root, event, base, head, gitDiff)
}

// scopeHeavy is ScopeHeavy with the diff reader passed in, so a test
// can prove the full-run fallback with no broken repository.
func scopeHeavy(root, event, base, head string,
	diff func(root, base, head string) (string, error)) (HeavyScope, error) {
	dirs, imports, err := goPackages(root)
	if err != nil {
		return HeavyScope{}, err
	}
	full := func(why string) (HeavyScope, error) {
		return HeavyScope{Full: true, Reason: why, Dirs: dirs}, nil
	}
	if event != "push" {
		return full("a " + event + " run tests everything")
	}
	head, err = commitID(root, head)
	if err != nil {
		return HeavyScope{}, err
	}
	if now, err := commitID(root, "HEAD"); isGitTimeout(err) {
		return HeavyScope{}, err
	} else if err != nil || now != head {
		return HeavyScope{}, fmt.Errorf("the scope reads the checked-" +
			"out files, so head must be the checked-out commit")
	}
	if why := baseProblem(root, base, head); why != "" {
		return full(why)
	}
	raw, err := diff(root, base, head)
	if err != nil {
		return full("the changed paths cannot be read")
	}
	entries, err := parseRaw(raw)
	if err != nil {
		return full(tooManyPaths)
	}
	return scopeEntries(entries, dirs, imports), nil
}

// tooManyPaths is the reason when the change cannot be read path by path.
const tooManyPaths = "the changed paths cannot be checked one by one"

// gitDiff returns the raw changed paths between base and head.
func gitDiff(root, base, head string) (string, error) {
	return git(root, "diff", "--raw", "-z", "--no-renames",
		"--no-abbrev", "--ignore-submodules=none", base, head)
}

// scopeEntries decides a push's scope from its changed paths, the
// package folders, and their imports, with no I/O. More than
// maxNeedPaths paths, or any path that needs it, gives the full run.
func scopeEntries(entries []Entry, dirs []string,
	imports map[string][]string) HeavyScope {
	if len(entries) > maxNeedPaths {
		files := make([]string, 0, len(entries))
		for _, e := range entries {
			files = append(files, showPath(e.Path))
		}
		return HeavyScope{Full: true, Reason: tooManyPaths, Dirs: dirs,
			Files: files}
	}
	s := HeavyScope{Reason: "the push changed only these packages"}
	hit, firstWhy := map[string]bool{}, ""
	for _, e := range entries {
		s.Files = append(s.Files, showPath(e.Path))
		why, dir := scopePath(e, dirs)
		if why != "" && firstWhy == "" {
			firstWhy = showPath(e.Path) + " " + why
		}
		if dir != "" {
			hit[dir] = true
		}
	}
	if firstWhy != "" {
		return HeavyScope{Full: true, Reason: firstWhy, Dirs: dirs,
			Files: s.Files}
	}
	s.Dirs = importersOf(hit, imports)
	if len(s.Dirs) == 0 {
		s.Reason = "the push changed no Go package"
	}
	return s
}

// baseProblem says why base cannot be the last tested commit for head,
// or "". Base must be a commit in head's own history, read with no
// grafts or shallow file that could change that history.
func baseProblem(root, base, head string) string {
	if !isObjectID(base) || strings.Trim(base, "0") == "" {
		return "no passed heavy run on main could be read"
	}
	why, err := firstFailure([]gitCheck{
		{"the history has grafts or is shallow", noGrafts(root)},
		{"the last tested commit cannot be read", func() (bool, error) {
			_, err := commitID(root, base)
			return err == nil, err
		}},
		{"the last tested commit is not in this push's history",
			func() (bool, error) { return isAncestor(root, base, head) }},
	})
	if err != nil {
		return err.Error()
	}
	return why
}

// scopePath returns why a changed path needs the full run, or the
// package folder it changes ("" for a Markdown file outside them).
func scopePath(e Entry, dirs []string) (string, string) {
	p, lp := e.Path, strings.ToLower(e.Path)
	switch {
	case pathDoubt(p) != "":
		return pathDoubt(p), ""
	case e.OldMode == "120000" || e.NewMode == "120000" ||
		e.OldMode == "160000" || e.NewMode == "160000":
		return "is a link or a submodule", ""
	case slices.Contains(fullFiles, lp):
		return "changes the build or the rules", ""
	}
	for _, a := range fullAreas {
		if strings.HasPrefix(lp, a) {
			return "is in " + a + ", an area that always runs " +
				"everything", ""
		}
	}
	if strings.HasSuffix(p, ".go") {
		if d := goFileDir(p); slices.Contains(dirs, d) {
			return "", d
		}
		if e.Deleted {
			if skippedDir(goFileDir(p)) {
				if d := packageOf(p, dirs); d != "" {
					return "", d
				}
			}
			return "removes a whole Go package", ""
		}
		if d := packageOf(p, dirs); d != "" {
			return "", d
		}
		return "removes a whole Go package", ""
	}
	if d := packageOf(p, dirs); d != "" {
		return "", d
	}
	if strings.HasSuffix(lp, ".md") {
		return "", ""
	}
	return "is not Go code or Markdown, so a test may read it", ""
}

// goFileDir returns the package folder of a Go file, "./a/b" or ".".
func goFileDir(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return "./" + p[:i]
	}
	return "."
}

// packageOf returns the package folder that holds p, the nearest
// folder above it with Go code, or "". The root package is ".".
func packageOf(p string, dirs []string) string {
	for d := p; strings.Contains(d, "/"); {
		d = d[:strings.LastIndex(d, "/")]
		if slices.Contains(dirs, "./"+d) {
			return "./" + d
		}
	}
	if slices.Contains(dirs, ".") {
		return "."
	}
	return ""
}

// importersOf closes the changed folders over every package that
// imports one of them, directly or not, and sorts the result.
func importersOf(hit map[string]bool, imports map[string][]string) []string {
	for grew := true; grew; {
		grew = false
		for dir, deps := range imports {
			if hit[dir] {
				continue
			}
			for _, d := range deps {
				if hit[d] {
					hit[dir], grew = true, true
					break
				}
			}
		}
	}
	out := make([]string, 0, len(hit))
	for d := range hit {
		out = append(out, d)
	}
	slices.Sort(out)
	return out
}

// Output is the scope as GitHub step output lines. Every value is one
// line; file names are already quoted.
func (s HeavyScope) Output() string {
	mode := "scoped"
	if s.Full {
		mode = "full"
	}
	files := s.Files
	more := ""
	if len(files) > maxScopeFiles {
		more = fmt.Sprintf(" and %d more", len(files)-maxScopeFiles)
		files = files[:maxScopeFiles]
	}
	return "mode=" + mode + "\nreason=" + s.Reason +
		"\npackages=" + strings.Join(s.Dirs, " ") +
		"\nmutate=" + strings.Join(s.Mutate(), " ") +
		"\nfiles=" + strings.Join(files, ", ") + more + "\n"
}

// Mutate lists the scoped packages mutation testing covers: all but
// the thin command-line programs under cmd/, which, like the Tier 2
// coverage rule, are tested end to end instead (spec 00 §3.9.3).
func (s HeavyScope) Mutate() []string {
	var out []string
	for _, d := range s.Dirs {
		if d != "./cmd" && !strings.HasPrefix(d, "./cmd/") {
			out = append(out, d)
		}
	}
	return out
}

// maxScopeFiles caps the changed paths a failure issue lists.
const maxScopeFiles = 30
