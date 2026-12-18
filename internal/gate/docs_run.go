// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// runDocsCheckers writes the staged Markdown and configs to a temp
// folder and runs each pinned checker on it.
func runDocsCheckers(root string, idx *Index, md []Entry, r *Report) {
	cacheTmpDir := filepath.Join(root, ".cache", "tmp")
	err := os.MkdirAll(cacheTmpDir, 0o700)
	dir := ""
	if err == nil {
		dir, err = os.MkdirTemp(cacheTmpDir, "docs")
	}
	if err == nil {
		defer os.RemoveAll(dir)
		err = writeDocsTree(root, idx, md, dir)
	}
	if err != nil {
		r.Fail("docs", 0, "cannot prepare the docs check: "+
			docsSafe(r, err.Error()), "check .cache/tmp and retry")
		return
	}
	files := make([]string, len(md))
	for i, e := range md {
		files[i] = e.Path
	}
	for _, t := range docsTools {
		bin, ok := checkDocsBinary(root, t, r)
		if !ok {
			continue
		}
		args := append([]string{"check", "--config", ".rumdl.toml",
			"--"}, files...)
		if t.name == "vale" {
			args = append([]string{"--config", ".vale.ini",
				"--output=line", "--"}, files...)
		}
		out, code, err := runDocsTool(bin, args, dir)
		if err != nil || (code != 0 && code != 1) {
			r.Fail(t.name, 0, t.name+" did not run: "+
				docsSafe(r, docsFirstLine(out, err)),
				`run "$BASH" scripts/docs-tools.sh`)
		} else if code == 1 {
			docsFindings(t.name, out, files, r)
		}
	}
}

// writeDocsTree writes the configs (.vale/ included) and the staged
// Markdown under dir, at their repository paths. Every other tracked path
// gets an empty stand-in, so a relative link (rumdl MD057) passes only
// when its target is tracked, not only when it is staged. Example: a
// README link to an unchanged ADR resolves; a link to a missing file
// still fails.
func writeDocsTree(root string, idx *Index, md []Entry, dir string) error {
	var cfg []string
	for p := range idx.SHAs {
		if isDocsConfig(p) {
			if !filepath.IsLocal(p) {
				return fmt.Errorf("unsafe docs path %q", p)
			}
			cfg = append(cfg, p)
		}
	}
	blobs, err := readBlobs(root, idx, cfg)
	if err != nil {
		return err
	}
	for _, e := range md {
		if !filepath.IsLocal(e.Path) {
			return fmt.Errorf("unsafe docs path %q", e.Path)
		}
		blobs[e.Path] = e.Content
	}
	for p := range idx.SHAs {
		if _, ok := blobs[p]; !ok && filepath.IsLocal(p) {
			blobs[p] = nil
		}
	}
	for p, b := range blobs {
		dst := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(dst, b, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// docsFindings turns "path:line:..." output lines into findings; when
// no line names a staged file, the first line becomes one finding.
func docsFindings(tool, out string, files []string, r *Report) {
	found := false
	for _, ln := range strings.Split(out, "\n") {
		ln = strings.TrimSpace(strings.ReplaceAll(ln, "\\", "/"))
		for _, f := range files {
			rest, ok := strings.CutPrefix(ln, f+":")
			if !ok {
				continue
			}
			num, msg, hasColon := strings.Cut(rest, ":")
			n, err := strconv.Atoi(num)
			if !hasColon || err != nil {
				n, msg = 0, rest
			}
			r.Fail(f, n, tool+": "+docsSafe(r, strings.TrimSpace(msg)),
				"follow the docs rule; see .vale/ and .rumdl.toml")
			found = true
		}
	}
	if !found {
		r.Fail(tool, 0, tool+" reported a problem: "+
			docsSafe(r, docsFirstLine(out, nil)),
			"run the checker on the file to see it")
	}
}

// docsRedacted replaces checker text that names a private value.
const docsRedacted = "(redacted: the output names a private value)"

// docsSafe returns s, or docsRedacted when s holds a secret, a home
// path, or a private deny-list name (CLAUDE.md section 12). Checker
// output may quote document text and paths, and printFindings
// redacts only the path field.
// Example: when the private deny-list holds "acme",
// "docs/a.md:3:1:quoted acme text" returns docsRedacted;
// "docs/a.md: bad" is returned unchanged.
func docsSafe(r *Report, s string) string {
	if secretText(s) || (r.Sensitive != nil && r.Sensitive(s)) {
		return docsRedacted
	}
	return s
}

// docsFirstLine is the first non-blank output line, or the error.
func docsFirstLine(out string, err error) string {
	if line := firstLine(out); line != "" {
		return line
	}
	if err != nil {
		if line := firstLine(err.Error()); line != "" {
			return line
		}
	}
	return "no output"
}
