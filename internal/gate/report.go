// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"io"
	"strconv"
)

// Finding is one gate failure.
type Finding struct {
	Path string
	Line int
	Rule string
	Fix  string
}

// Report collects findings.
type Report struct {
	Findings []Finding
	// Sensitive reports whether a path must be redacted.
	Sensitive func(string) bool
}

// Fail adds one finding.
func (r *Report) Fail(path string, line int, rule, fix string) {
	r.Findings = append(r.Findings, Finding{path, line, rule, fix})
}

// OK reports whether no finding was added.
func (r *Report) OK() bool {
	return len(r.Findings) == 0
}

// Print writes every finding.
func (r *Report) Print(w io.Writer) {
	for _, f := range r.Findings {
		path := quotePath(f.Path)
		sensitive := r.Sensitive != nil && r.Sensitive(f.Path)
		if sensitive {
			path = "{PATH}"
		}
		if f.Line > 0 {
			fmt.Fprintf(w, "GATE FAIL: %s:%d: %s\n",
				path, f.Line, f.Rule)
		} else {
			fmt.Fprintf(w, "GATE FAIL: %s: %s\n", path, f.Rule)
		}
		if f.Fix != "" {
			if sensitive {
				fmt.Fprintln(w, "  fix: redacted")
				continue
			}
			fmt.Fprintf(w, "  fix: %s\n", f.Fix)
		}
	}
}

func quotePath(p string) string {
	for _, r := range p {
		if r < 0x20 || r == 0x7f {
			return strconv.Quote(p)
		}
	}
	return p
}
