// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
)

// Options controls an optional public CI run, a full-tree run, or a
// no-compile run over an untrusted candidate (spec 00 §3.2.1).
type Options struct {
	CI        bool
	Full      bool
	NoCompile bool
}

// CheckAll runs the Tier 1 checks over the staged changes.
func CheckAll(root string, idx *Index, r *Report) {
	Check(root, idx, r, Options{})
}

// CheckFull runs the checks over every file in the tree.
func CheckFull(root string, idx *Index, r *Report) {
	Check(root, idx, r, Options{Full: true})
}

// CheckCI runs the public full-tree checks without the vault.
func CheckCI(root string, idx *Index, r *Report) {
	Check(root, idx, r, Options{CI: true, Full: true})
}

// Check runs the mechanical checks with the chosen options.
func Check(root string, idx *Index, r *Report, o Options) {
	var m *denyMatcher
	if !o.CI {
		var err error
		m, err = loadDeny(root)
		if err != nil {
			r.Fail("{VAULT}/policy/denylist.txt", 0,
				err.Error(), "create the private deny-list")
		}
	}
	r.Sensitive = func(p string) bool {
		return sensitivePath(p) || (m != nil && m.match(p))
	}
	if o.NoCompile {
		checkNoCompile(root, idx, r, m, o)
		return
	}
	CheckRequired(idx, r)
	CheckCopies(root, idx, r)
	CheckGateFiles(root, r)
	CheckHooks(root, idx, r)
	CheckLefthookDisk(root, r)
	if !o.CI {
		CheckGatePins(root, idx, r)
		CheckAgentPaths(root, idx, r)
		CheckPluginPins(root, idx, r)
	}
	CheckWorkflows(root, idx, r)
	CheckModes(idx, r)
	CheckLicenseFile(idx, root, r)
	CheckAttributes(root, idx, r)
	CheckCaseDuplicates(idx, r)
	CheckCacheOutputs(root, idx, r)
	runIdx := idx
	if o.Full {
		full, err := FullIndex(root, idx)
		if err != nil {
			r.Fail("internal/gate", 0, err.Error(),
				"fix the Git tree and retry")
			return
		}
		runIdx = full
	}
	for _, e := range runIdx.Entries {
		checkEntry(e, m, r)
	}
	CheckEmptyTracked(idx, r)
	checkSpecsAndChanges(root, idx, runIdx, r, o)
	CheckMarkdownDuplicates(runIdx, r)
	CheckDocsGuards(idx, runIdx, r)
	if !o.CI {
		CheckDocsStyle(root, idx, r)
	}
	CheckBuildTools(runIdx, r)
	CheckBadgeSlug(root, runIdx, r)
	CheckCache(root, r)
}

// checkSpecsAndChanges checks every tracked spec (using the full index
// when o.Full is set), then runs CheckSpecChanges outside CI (!o.CI)
// for same-change requirement evidence (REQ-00-164, TC-265, TC-266,
// E-176). That covers commit (CheckAll), full check (CheckFull), and
// sign, while CheckCI and CheckNoCompile skip it.
func checkSpecsAndChanges(root string, idx, runIdx *Index,
	r *Report, o Options) {
	if o.Full {
		CheckSpecs(runIdx, r)
		CheckCodeMap(runIdx, r)
	} else {
		CheckTrackedSpecs(root, idx, r)
	}
	if !o.CI {
		CheckSpecChanges(root, idx, r)
	}
}

func checkEntry(e Entry, m *denyMatcher, r *Report) {
	CheckName(e, r)
	CheckMode(e, r)
	CheckPHP(e, r)
	CheckLangFolders(e, r)
	CheckGoLayout(e, r)
	CheckSize(e, r)
	CheckFormat(e, r)
	CheckScanHider(e, r)
	CheckCutOff(e, r)
	if e.Deleted {
		return
	}
	CheckDenyList(e, m, r)
	CheckEncodedDenyList(e, m, r)
	CheckSecrets(e, r)
	if e.TypeChanged || e.Binary || !IsText(e.Path) {
		return
	}
	CheckEncoding(e, r)
	CheckGeometry(e, r)
	CheckLicense(e, r)
	CheckShebang(e, r)
	CheckDrivePath(e, r)
	CheckTestSleep(e, r)
	CheckFunctions(e, r)
	CheckShell(e, r)
	CheckSuppressions(e, r)
	CheckScanMarker(e, r)
	CheckHooksPath(e, r)
}

func loadDeny(root string) (*denyMatcher, error) {
	needles, err := LoadDenyList(root)
	if err != nil {
		return nil, err
	}
	return newDenyMatcher(needles)
}

// CheckCopies keeps the three rulebooks byte-identical.
func CheckCopies(root string, idx *Index, r *Report) {
	names := []string{"AGENTS.md", "CLAUDE.md", "GEMINI.md"}
	first := ""
	for _, n := range names {
		sha := idx.SHAs[n]
		if sha == "" {
			r.Fail(n, 0, "required file is missing", "restore it")
			continue
		}
		if first == "" {
			first = sha
		} else if sha != first {
			r.Fail(n, 0, "the three rulebooks must be identical",
				"copy AGENTS.md over it")
		}
	}
}

// hiddenFlag reads one `git ls-files -v` record. Only "H <path>" is a
// plain tracked file; anything else (an assume-unchanged or
// skip-worktree flag, or a short record) is reported with its path.
func hiddenFlag(rec string) (string, bool) {
	if len(rec) >= 3 && rec[0] == 'H' && rec[1] == ' ' {
		return rec[2:], false
	}
	if len(rec) > 2 {
		return strings.TrimSpace(rec[2:]), true
	}
	return "", true
}

// CheckGateFiles confirms the gate's own files are clean.
func CheckGateFiles(root string, r *Report) {
	paths := []string{
		".gitattributes", "lefthook.yml", "scripts/hooks",
		"scripts/gate.sh", "cmd/lm-gate", "internal/gate",
	}
	args := append([]string{"ls-files", "-v", "-z", "--"}, paths...)
	flags, err := git(root, args...)
	if err != nil {
		r.Fail("scripts/gate.sh", 0, "cannot read the gate files: "+
			err.Error(), "check the Git repository")
		return
	}
	for _, rec := range strings.Split(flags, "\x00") {
		if rec == "" {
			continue
		}
		if name, hidden := hiddenFlag(rec); hidden {
			if name == "" {
				name = "scripts/gate.sh"
			}
			r.Fail(name, 0,
				"gate file has a hidden index flag",
				"clear the assume-unchanged flag")
			return
		}
	}
	args = append([]string{"diff", "--quiet", "--"}, paths...)
	clean, err := gitQuiet(root, args...)
	if err != nil {
		r.Fail("scripts/gate.sh", 0, "cannot read the gate files: "+
			err.Error(), "check the Git repository")
		return
	}
	if !clean {
		r.Fail("scripts/gate.sh", 0,
			"the gate files differ between the worktree and the index",
			"stage or restore every gate file, then retry")
		return
	}
	out, err := git(root, "ls-files", "--others", "--",
		"scripts/hooks", "cmd/lm-gate", "internal/gate")
	if err != nil {
		r.Fail("internal/gate", 0, "cannot list new gate files",
			"check the Git repository")
		return
	}
	if strings.TrimSpace(out) != "" {
		r.Fail("internal/gate", 0,
			"an untracked file sits inside the gate",
			"add it or remove it")
	}
}

// Messages for the owner pin rules. unpinnedMsg is a cat var, not
// a const with "+", so no uncoverable mutant is reported (E-142).
var unpinnedMsg = cat("this script, workflow, or tool config is ",
	"not approved by the owner")

const (
	unpinnedFix = "ask the owner to review it and run scripts/pin-gate.sh"
)

// CheckGatePins compares the gate sources, scripts, and workflows to
// the vault pins. A script or workflow the owner never pinned is
// refused, so only owner-approved files can run an official run.
func CheckGatePins(root string, idx *Index, r *Report) {
	pins, ok := loadPins(root)
	if !ok {
		r.Fail("{VAULT}/policy/gate-pins.txt", 0,
			"the gate pins are missing",
			"run the owner pin step")
		return
	}
	for p := range idx.Paths {
		rule, fix := pinFinding(p, idx.SHAs[p], idx.Modes[p], pins)
		if rule != "" {
			r.Fail(p, 0, rule, fix)
			return
		}
	}
	for p := range pins {
		if !idx.Paths[p] {
			r.Fail(p, 0, "a pinned file is missing",
				"restore it")
			return
		}
	}
	for _, p := range requiredFiles {
		want, ok := pins[p]
		if !ok {
			r.Fail("{VAULT}/policy/gate-pins.txt", 0,
				"the gate pins omit a required file",
				"run the owner pin step")
			return
		}
		if idx.SHAs[p] != want {
			r.Fail(p, 0,
				"gate source changed; the owner must approve it",
				"review the change, then run the owner pin step")
			return
		}
	}
}

// loadPins reads the vault pin list as path to object ID.
func loadPins(root string) (map[string]string, bool) {
	p := filepath.Join(vaultPath(root), "policy", "gate-pins.txt")
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, false
	}
	pins := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 {
			pins[f[1]] = f[0]
		}
	}
	return pins, true
}

// pinFinding checks one tracked path against the pins. It returns the
// rule and fix of a finding, or two empty strings. mode is the index
// mode, so an executable file is pinned whatever its name.
func pinFinding(p, sha, mode string,
	pins map[string]string) (string, string) {
	want, pinned := pins[p]
	switch {
	case isGatePath(p) && !pinned:
		return "an unlisted gate file is staged",
			"run the owner pin step"
	case isGatePath(p) && sha != want:
		return "gate source changed; the owner must approve it",
			"review the change, then run the owner pin step"
	case needsOwnerPin(p, mode) && !pinned:
		return unpinnedMsg, unpinnedFix
	case needsOwnerPin(p, mode) && sha != want:
		return "a pinned CI file changed", "owner review, then re-pin"
	case pinned && sha != want:
		return "a pinned file changed", "owner review, then re-pin"
	}
	return "", ""
}

// CheckAttributes keeps the LF rules declared.
func CheckAttributes(root string, idx *Index, r *Report) {
	body := ""
	for _, e := range idx.Entries {
		if e.Path == ".gitattributes" && !e.Deleted {
			body = string(e.Content)
		}
	}
	if body == "" {
		if idx.SHAs[".gitattributes"] != "" {
			data, err := blobAt(root, idx, ".gitattributes")
			if err != nil {
				r.Fail(".gitattributes", 0,
					"cannot read the staged attributes",
					"restore .gitattributes")
				return
			}
			body = string(data)
		} else {
			data, err := os.ReadFile(
				filepath.Join(root, ".gitattributes"))
			if err != nil {
				r.Fail(".gitattributes", 0,
					"the LF rules are missing",
					"add .gitattributes")
				return
			}
			body = string(data)
		}
	}
	ok := false
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !strings.HasPrefix(line, "* ") {
			continue
		}
		if strings.Contains(line, "-text") {
			ok = false
			continue
		}
		if strings.Contains(line, "text=auto") &&
			strings.Contains(line, "eol=lf") {
			ok = true
		}
	}
	if !ok {
		r.Fail(".gitattributes", 0,
			"the LF rules are not declared",
			"set a * rule with text=auto and eol=lf")
	}
}
