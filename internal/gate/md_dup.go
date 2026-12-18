// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"strings"
)

// mdDupBlock is the length, in lines, of a repeated block that the
// duplicate check refuses (spec 00 REQ-00-143, TC-245, E-159; L-016).
const mdDupBlock = 40

// mdDupDistinct is the fewest different non-blank lines a block needs
// to count, so a long run of blank or rule lines is never a finding.
const mdDupDistinct = 10

// CheckMarkdownDuplicates checks every Markdown file in idx (staged at
// commit, the full tracked tree in CheckCI and CheckFull, or the
// candidate tree in CheckNoCompile) and refuses any file that holds the
// same block of mdDupBlock lines twice, without overlap. An edit script
// once repeated a large part of a spec this way (L-016). Example: a
// 2,030-line spec with lines 1 to 1,820 pasted again at the end is
// refused, naming the line where the copy starts.
func CheckMarkdownDuplicates(idx *Index, r *Report) {
	for _, e := range idx.Entries {
		if e.Deleted || e.Binary || e.TypeChanged || !IsDoc(e.Path) {
			continue
		}
		first, again := repeatedBlock(strings.Split(string(e.Content),
			"\n"))
		if again > 0 {
			r.Fail(e.Path, again, fmt.Sprintf("lines %d to %d repeat "+
				"lines %d to %d (a %d-line duplicate block)", again,
				again+mdDupBlock-1, first, first+mdDupBlock-1,
				mdDupBlock), "remove the repeated block; an edit "+
				"script may have pasted it twice (L-016)")
		}
	}
}

// repeatedBlock returns the 1-based first lines of the earliest block
// of mdDupBlock lines that appears again later without overlap, or
// zeros when none does.
func repeatedBlock(lines []string) (int, int) {
	seen := make(map[string]int)
	for i := 0; i+mdDupBlock <= len(lines); i++ {
		block := lines[i : i+mdDupBlock]
		if !variedBlock(block) {
			continue
		}
		key := strings.Join(block, "\n")
		if j, ok := seen[key]; ok {
			if i-j >= mdDupBlock {
				return j + 1, i + 1
			}
			continue
		}
		seen[key] = i
	}
	return 0, 0
}

// variedBlock is true when the block has at least mdDupDistinct
// different non-blank lines.
func variedBlock(block []string) bool {
	set := make(map[string]bool)
	for _, l := range block {
		if t := strings.TrimSpace(l); t != "" {
			set[t] = true
		}
	}
	return len(set) >= mdDupDistinct
}
