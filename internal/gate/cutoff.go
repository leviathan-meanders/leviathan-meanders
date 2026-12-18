// Copyright 2026 The Leviathan Meanders Authors
// SPDX-License-Identifier: Apache-2.0

package gate

import (
	"bytes"
	"maps"
	"slices"
	"strings"
)

// emptyBlobs are Git's IDs for a 0-byte file, in SHA-1 and SHA-256
// repositories. A tracked path with one of these IDs is empty, so the
// check needs no file read (REQ-00-168).
var emptyBlobs = map[string]bool{
	"e69de29bb2d1d6434b8b29ae775ad8c2e48c5391":                         true,
	"473a0f4c3be8a93681a267e3b1e9a7dcda1185436fe141f7749120a303721813": true,
}

// sentenceEnds are the last characters a finished spec may end on: a
// full stop or other sentence end, a closed table row, a closed
// bracket, quote, or code span, or closing emphasis (*).
const sentenceEnds = ".!?:|)]`\"'*"

const cutFix = "finish the file, or remove it (REQ-00-168)"

// CheckEmptyTracked blocks every tracked spec or code file that is 0
// bytes, whenever it was written: it reads the blob IDs only, so old
// files are checked on every commit (REQ-00-168, TC-273). Example: an
// empty internal/gate/zz.go committed last month blocks today.
func CheckEmptyTracked(idx *Index, r *Report) {
	for _, p := range slices.Sorted(maps.Keys(idx.SHAs)) {
		if !emptyBlobs[idx.SHAs[p]] {
			continue
		}
		if specCandidate(p) || IsCodePath(p) {
			r.Fail(p, 0, "this file is empty (0 bytes)", cutFix)
		}
	}
}

// CheckCutOff blocks a changed spec or code file that holds only
// blank space or stops part way: no final newline, so the last line
// was cut (REQ-00-168, TC-274). Specs get the Markdown checks too.
func CheckCutOff(e Entry, r *Report) {
	if e.Deleted || e.TypeChanged || e.Binary {
		return
	}
	if !specCandidate(e.Path) && !IsCodePath(e.Path) {
		return
	}
	if len(e.Content) == 0 {
		return
	}
	if len(bytes.TrimSpace(e.Content)) == 0 {
		r.Fail(e.Path, 0, "this file holds only blank space", cutFix)
		return
	}
	if e.Content[len(e.Content)-1] != '\n' {
		r.Fail(e.Path, 0, "the file stops part way through a line "+
			"(no final newline)", cutFix)
	}
}

// SpecCutOff finds a spec that stops part way: an unclosed code
// fence, a table row that does not end with "|", or a last line that
// ends mid-sentence (REQ-00-168, TC-275). Example: a file whose last
// line is "| E-08-041 | A page with" is cut off.
func SpecCutOff(content []byte) []traceFact {
	var out []traceFact
	var fence fenceState
	last, lastNo := "", 0
	for i, line := range strings.Split(string(content), "\n") {
		t := strings.TrimSpace(line)
		if fence.step(t) {
			// A closed block (``` or ~~~) ends the spec cleanly, so it
			// counts as a finished line ending in a backtick.
			last, lastNo = "```", i+1
			continue
		}
		if fence.open() || t == "" {
			continue
		}
		if strings.HasPrefix(t, "|") && !strings.HasSuffix(t, "|") {
			out = append(out, traceFact{i + 1,
				"a table row stops part way (it does not end with |)"})
		}
		last, lastNo = t, i+1
	}
	if fence.open() {
		out = append(out, traceFact{lastNo,
			"a code block is never closed"})
	}
	if last != "" && !strings.ContainsRune(sentenceEnds,
		rune(last[len(last)-1])) {
		out = append(out, traceFact{lastNo,
			"the spec stops mid-sentence: its last line has no ending"})
	}
	return out
}
