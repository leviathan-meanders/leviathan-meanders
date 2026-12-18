// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// TC-260, REQ-00-159: a staged scanner suppression file is refused at
// any depth, case ignored; deleting one, a look-alike name, and the
// owner-pinned configs in scripts/ pass.
func TestCheckScanHider(t *testing.T) {
	t.Parallel()
	for _, p := range []string{".gitleaks.toml", "docs/.gitleaksignore",
		"go/osv-scanner.toml", "lychee.toml", "a/b/.LycheeIgnore",
		".GITLEAKS.TOML"} {
		r := &Report{}
		CheckScanHider(Entry{Path: p, Content: []byte("x\n")}, r)
		if len(r.Findings) != 1 || r.Findings[0].Path != p ||
			!strings.Contains(r.Findings[0].Rule, "would hide") {
			t.Errorf("%s must be refused: %+v", p, r.Findings)
		}
	}
	for _, e := range []Entry{
		{Path: ".gitleaks.toml", Deleted: true},
		{Path: "docs/gitleaks.toml"}, {Path: "lychee.toml.md"},
		{Path: "scripts/scan-gitleaks.toml"},
		{Path: "scripts/scan-osv.toml"},
		{Path: "scripts/scan-lychee.toml"},
	} {
		r := &Report{}
		CheckScanHider(e, r)
		if !r.OK() {
			t.Errorf("%s must pass: %+v", e.Path, r.Findings)
		}
	}
}

// TC-260, REQ-00-159: the commit entry checks run the rule, so the
// normal, CI, and no-compile paths all refuse a hider.
func TestCheckEntryRefusesScanHider(t *testing.T) {
	t.Parallel()
	r := &Report{}
	checkEntry(Entry{Path: "sub/osv-scanner.toml",
		Content: []byte("x\n")}, nil, r)
	found := false
	for _, f := range r.Findings {
		if strings.Contains(f.Rule, "would hide") {
			found = true
		}
	}
	if !found {
		t.Fatalf("checkEntry must refuse a hider: %+v", r.Findings)
	}
}

// TC-260, REQ-00-159: the gitleaks inline allow marker is a banned
// suppression in any scanned file; a plain mention of gitleaks is not.
func TestGitleaksAllowBanned(t *testing.T) {
	t.Parallel()
	mark := "gitleaks" + ":allow"
	for _, p := range []string{"a.go", "b.sh", "c.yml", "d.toml"} {
		r := &Report{}
		CheckSuppressions(Entry{Path: p,
			Content: []byte("x\nkey = 1 # " + mark + "\n")}, r)
		if len(r.Findings) != 1 || r.Findings[0].Line != 2 {
			t.Errorf("%s: the marker must be refused: %+v", p, r.Findings)
		}
	}
	r := &Report{}
	CheckSuppressions(Entry{Path: "b.sh",
		Content: []byte("# gitleaks scans the history; allow none\n")}, r)
	if !r.OK() {
		t.Fatalf("a plain mention must pass: %+v", r.Findings)
	}
}

// TC-260, REQ-00-159: CheckScanMarker refuses the gitleaks inline
// allow marker at its line in Markdown, a rulebook, and plain text,
// which CheckSuppressions does not read; it leaves code to
// CheckSuppressions, so a marker is never reported twice; checkEntry
// runs it; a plain mention passes.
func TestCheckScanMarker(t *testing.T) {
	t.Parallel()
	mark := "gitleaks" + ":allow"
	body := []byte("# A\n\nkey <!-- " + mark + " -->\n")
	for _, p := range []string{"docs/a.md", "CLAUDE.md", "n.txt",
		"D/B.MD"} {
		r := &Report{}
		CheckScanMarker(Entry{Path: p, Content: body}, r)
		if len(r.Findings) != 1 || r.Findings[0].Line != 3 ||
			!strings.Contains(r.Findings[0].Rule, "allow marker") {
			t.Errorf("%s: the marker must be refused: %+v", p,
				r.Findings)
		}
	}
	r := &Report{}
	CheckScanMarker(Entry{Path: "a.go", Content: body}, r)
	if !r.OK() {
		t.Fatalf("code is left to CheckSuppressions: %+v", r.Findings)
	}
	CheckScanMarker(Entry{Path: "a.md",
		Content: []byte("gitleaks allow comments are banned\n")}, r)
	if !r.OK() {
		t.Fatalf("a plain mention must pass: %+v", r.Findings)
	}
	checkEntry(Entry{Path: "docs/a.md", Content: body}, nil, r)
	found := false
	for _, f := range r.Findings {
		found = found || strings.Contains(f.Rule, "allow marker")
	}
	if !found {
		t.Fatalf("checkEntry must refuse the marker: %+v", r.Findings)
	}
}
