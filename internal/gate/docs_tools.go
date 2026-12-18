// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// docsTool is one pinned docs checker: its name, version, and the
// SHA-256 of its binary on each system (spec 00 REQ-00-154, owner
// 2026-12-15). scripts/docs-tools.sh fetches them.
type docsTool struct {
	name, version string
	sha           map[string]string
}

var docsTools = []docsTool{
	{"rumdl", "0.4.2", map[string]string{
		"windows": strings.Join([]string{
			"03355ee5df1ea00cc693f9e90351e89b",
			"fcbfeaf7d1eb89d6913eca35250788d8"}, ""),
		"linux": strings.Join([]string{
			"3b5051cf7591432b1beac8b24453f52d",
			"0e811ecaf1103c6e52a91244377b3c61"}, "")}},
	{"vale", "3.30.0", map[string]string{
		"windows": strings.Join([]string{
			"0ad544d223b6f48abaec33ab9f3616de",
			"0e604e33e7c8b49e2f67e36961770b2b"}, ""),
		"linux": strings.Join([]string{
			"822f87851b183dbc2734cae16ad12df0",
			"2a4277cf67d1175b7b198d2960531629"}, "")}},
}

// docsConfigs are the docs checker configs; a change that deletes one
// is refused, so the check cannot be switched off by removing it. The
// owner pins them and every file under docsStyleDir (isOwnerPinned).
var docsConfigs = []string{".rumdl.toml", ".vale.ini"}

// docsStyleDir holds the Vale styles; deleting any file there is
// refused too, so Vale cannot pass with no rules.
const docsStyleDir = ".vale/"

// isDocsConfig reports a docs checker config or Vale style file, case
// ignored, so .Vale.ini cannot slip past on Windows.
func isDocsConfig(p string) bool {
	low := strings.ToLower(p)
	for _, c := range docsConfigs {
		if low == c {
			return true
		}
	}
	return strings.HasPrefix(low, docsStyleDir)
}

// docsSuppression matches an in-file comment that switches Vale,
// rumdl, or markdownlint off in a Markdown file. Example:
// "<!-- vale off -->" or "<!-- rumdl-disable MD013 -->".
var docsSuppression = regexp.MustCompile(cat(`(?i)<!--\s*(vale\s|`,
	`rumdl-|markdown`, `lint-)`))

// docsGateSource is the gate file that runs the docs checks. A tree
// that holds it must hold the docs configs too.
const docsGateSource = "internal/gate/docs_tools.go"

// CheckDocsGuards runs the docs rules that need no checker binary, so
// they hold in CI and no-compile mode too (REQ-00-160, TC-261): it
// refuses a change in idx that deletes a docs config or Vale style, a
// tree that holds the docs gate but lacks a config or every Vale
// style, and a suppression comment in any Markdown file of runIdx,
// which is the whole tree on a full sweep. In CI the staged change is
// empty, so the missing-config rule is what refuses a deletion there.
// Example: an old "<!-- vale off -->" already in main fails a release
// sweep.
func CheckDocsGuards(idx, runIdx *Index, r *Report) {
	deleted := map[string]bool{}
	for _, e := range idx.Entries {
		if e.Deleted && isDocsConfig(e.Path) {
			deleted[e.Path] = true
			r.Fail(e.Path, 0, "the docs checker config is deleted",
				"keep the config; change its rules instead")
		}
	}
	checkDocsConfigsPresent(runIdx, deleted, r)
	scanDocsComments(runIdx, r)
}

// checkDocsConfigsPresent refuses a tree that holds docsGateSource but
// lacks .rumdl.toml, .vale.ini, or any file under .vale/, so a docs
// check can never skip in silence. A path the change deletes is
// already refused, so it is not named twice. Example: a CI checkout
// with no .vale.ini fails at .vale.ini.
func checkDocsConfigsPresent(runIdx *Index, deleted map[string]bool,
	r *Report) {
	if !runIdx.Paths[docsGateSource] {
		return
	}
	missing := append([]string(nil), docsConfigs...)
	missing = append(missing, docsStyleDir)
	for _, want := range missing {
		if deleted[want] || docsPathPresent(runIdx, want) {
			continue
		}
		if want == docsStyleDir && docsStyleDeleted(deleted) {
			continue
		}
		r.Fail(want, 0, "the docs checker config is missing",
			"restore the config; change its rules instead")
	}
}

// docsPathPresent reports a tracked path, or for docsStyleDir any
// tracked file under it.
func docsPathPresent(idx *Index, want string) bool {
	if want != docsStyleDir {
		return idx.Paths[want]
	}
	for p := range idx.Paths {
		if strings.HasPrefix(p, docsStyleDir) {
			return true
		}
	}
	return false
}

// docsStyleDeleted reports a deleted Vale style, already refused.
func docsStyleDeleted(deleted map[string]bool) bool {
	for p := range deleted {
		if strings.HasPrefix(strings.ToLower(p), docsStyleDir) {
			return true
		}
	}
	return false
}

// CheckDocsSuppressions runs CheckDocsGuards over one index (hard law
// 10).
func CheckDocsSuppressions(idx *Index, r *Report) {
	CheckDocsGuards(idx, idx, r)
}

// scanDocsComments refuses a Markdown file that switches a docs
// checker off with a comment.
func scanDocsComments(idx *Index, r *Report) {
	for _, e := range idx.Entries {
		if e.Deleted || e.Binary || !IsDoc(e.Path) {
			continue
		}
		if at := docsSuppression.FindIndex(e.Content); at != nil {
			r.Fail(e.Path, lineAt(e.Content, at[0]),
				"a comment switches a docs checker off",
				"remove the comment and fix the text instead")
		}
	}
}

// docsTimeout bounds one docs checker run; a test shortens it.
var docsTimeout = time.Minute

// runDocsTool runs a checker in dir and returns its output and exit
// code; tests replace it with a stand-in.
var runDocsTool = func(bin string, args []string, dir string) (string,
	int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), docsTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.WaitDelay = waitDelay
	out, err := cmd.CombinedOutput()
	var ee *exec.ExitError
	if errors.As(err, &ee) && ctx.Err() == nil {
		return string(out), ee.ExitCode(), nil
	}
	return string(out), 0, err
}

// docsToolPath is the tool's binary under {CACHE_ROOT}/tools.
func docsToolPath(root string, t docsTool) string {
	name := t.name
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(root, ".cache", "tools",
		t.name+"-"+t.version, name)
}

// checkDocsBinary fails unless the binary exists and matches its pin.
func checkDocsBinary(root string, t docsTool, r *Report) (string, bool) {
	p := docsToolPath(root, t)
	f, err := os.Open(p)
	if err != nil {
		r.Fail(t.name, 0, "the docs checker "+t.name+" "+t.version+
			" is missing", `run "$BASH" scripts/docs-tools.sh`)
		return "", false
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil ||
		hex.EncodeToString(h.Sum(nil)) != t.sha[runtime.GOOS] {
		r.Fail(t.name, 0, "the docs checker "+t.name+" does not "+
			"match its SHA-256 pin", "delete .cache/tools/"+t.name+
			"-"+t.version+` and run "$BASH" scripts/docs-tools.sh`)
		return "", false
	}
	return p, true
}

// CheckDocsStyle runs rumdl and Vale on the staged Markdown files,
// with the staged configs (REQ-00-154, REQ-00-155, TC-255). It runs
// only when the tree holds both configs; CheckDocsGuards refuses a
// deleted or missing config and a suppression comment, so this skip
// never passes a tree that holds the docs gate. Example: a staged doc
// with "in order to" fails with its line and "Plain English: use
// 'to'".
func CheckDocsStyle(root string, idx *Index, r *Report) {
	var md []Entry
	for _, e := range idx.Entries {
		if !e.Deleted && !e.Binary && IsDoc(e.Path) {
			md = append(md, e)
		}
	}
	for _, c := range docsConfigs {
		if _, ok := idx.SHAs[c]; !ok {
			return
		}
	}
	if len(md) > 0 {
		runDocsCheckers(root, idx, md, r)
	}
}
