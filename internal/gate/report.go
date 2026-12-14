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
	Warnings []Finding
	// Sensitive reports whether a path must be redacted.
	Sensitive func(string) bool
}

// Fail adds one finding.
func (r *Report) Fail(path string, line int, rule, fix string) {
	r.Findings = append(r.Findings, Finding{path, line, rule, fix})
}

// Warn adds one warning without failing the report.
func (r *Report) Warn(path string, line int, rule, fix string) {
	r.Warnings = append(r.Warnings, Finding{path, line, rule, fix})
}

// OK reports whether no finding was added.
func (r *Report) OK() bool {
	return len(r.Findings) == 0
}

// Print writes every finding.
func (r *Report) Print(w io.Writer) {
	printFindings(w, "GATE FAIL", r.Findings, r.Sensitive)
}

// PrintWarnings writes every warning.
func (r *Report) PrintWarnings(w io.Writer) {
	printFindings(w, "GATE WARN", r.Warnings, r.Sensitive)
}

func printFindings(w io.Writer, prefix string, findings []Finding,
	sensitiveFn func(string) bool) {
	for _, f := range findings {
		path := quotePath(f.Path)
		sensitive := sensitiveFn != nil && sensitiveFn(f.Path)
		if sensitive {
			path = "{PATH}"
		}
		if f.Line > 0 {
			fmt.Fprintf(w, "%s: %s:%d: %s\n",
				prefix, path, f.Line, f.Rule)
		} else {
			fmt.Fprintf(w, "%s: %s: %s\n", prefix, path, f.Rule)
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
