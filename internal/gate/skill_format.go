// SPDX-License-Identifier: Apache-2.0
package gate

// This file turns the needed-skill lists into plain text for tools.

import (
	"fmt"
	"sort"
	"strings"
)

// FormatNeededPaths prints one "skill<TAB>path" line per pair, sorted,
// with "*" for a reviewer that reads the whole change.
func FormatNeededPaths(m map[string][]string) string {
	var lines []string
	for name, paths := range m {
		if paths == nil {
			lines = append(lines, name+"\t*")
		}
		for _, p := range paths {
			lines = append(lines, name+"\t"+p)
		}
	}
	sort.Strings(lines)
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

// FormatNeeded formats needed skills as plain pipe-delimited lines.
func FormatNeeded(list []NeededSkill) string {
	var b strings.Builder
	for _, s := range list {
		fmt.Fprintf(&b, "%s | %s | %s | %s\n", s.Name, s.Wave,
			s.Tier, s.Reason)
	}
	return b.String()
}
