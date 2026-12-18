// SPDX-License-Identifier: Apache-2.0
package gate

import "regexp"

// scanAllowMarker matches the gitleaks inline allow marker, which
// hides a secret on its line from the scan (REQ-00-159).
var scanAllowMarker = regexp.MustCompile(cat(`(?i)gitleaks`, `:allow`))

// CheckScanMarker refuses the gitleaks inline allow marker in a text
// file that CheckSuppressions does not read, such as Markdown or a
// rulebook, because gitleaks scans every file (hard law 10, TC-260).
// Example: the marker in an HTML comment of docs/a.md fails at its
// line.
func CheckScanMarker(e Entry, r *Report) {
	if scanText(e.Path) && !IsRuleDoc(e.Path) {
		return
	}
	if at := scanAllowMarker.FindIndex(e.Content); at != nil {
		r.Fail(e.Path, lineAt(e.Content, at[0]),
			"the gitleaks inline allow marker hides a secret",
			"remove the marker and remove the secret instead")
	}
}

// scanHiders are the files a scanner reads by itself from the tree to
// hide a finding: a gitleaks config or ignore list, an osv-scanner
// config, and a lychee config or ignore list. The nightly scan passes
// the owner-pinned configs in scripts/ instead (scripts/scan-*.toml)
// and refuses these files; the commit gate refuses them first
// (REQ-00-159, TC-260).
var scanHiders = map[string]bool{
	".gitleaks.toml": true, ".gitleaksignore": true,
	"osv-scanner.toml": true, "lychee.toml": true, ".lycheeignore": true,
}

// isScanHider reports a scanner suppression file at any depth, case
// ignored, so .GitleaksIgnore cannot slip past on Windows.
func isScanHider(p string) bool {
	return scanHiders[baseOf(p)]
}

// CheckScanHider refuses a staged scanner suppression file (hard law
// 10). Example: docs/.gitleaksignore fails; deleting one passes.
func CheckScanHider(e Entry, r *Report) {
	if e.Deleted || !isScanHider(e.Path) {
		return
	}
	r.Fail(e.Path, 0, "a scanner suppression file would hide findings",
		"remove the file; change the pinned scripts/scan-*.toml "+
			"with the owner instead")
}
