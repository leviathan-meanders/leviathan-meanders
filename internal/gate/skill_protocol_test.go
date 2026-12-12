// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// reviewerLines is the one output contract every reviewer carries: the
// protocol link and the exact finding and verdict lines.
var reviewerLines = []string{
	"docs/review-protocol.md",
	"BLOCK | file:line | rule | evidence | fix",
	"NOTE | file:line | rule | evidence | fix",
	"VERDICT: PASS",
	"VERDICT: FAIL",
}

// Every reviewer skill, and the MISRA reviewer path, carries the shared
// output contract, not only a pointer to the protocol.
func TestReviewerSkillsPointToProtocol(t *testing.T) {
	names := []string{misraReview}
	for _, n := range allSkills() {
		if !builderNames[n] {
			names = append(names, n)
		}
	}
	for _, n := range names {
		p := filepath.Join("..", "..", filepath.FromSlash(skillFile(n)))
		body, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range reviewerLines {
			if !strings.Contains(string(body), want) {
				t.Errorf("%s does not carry %q", n, want)
			}
		}
	}
}
