// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

// TC-250, REQ-00-148: a local reusable workflow or composite action
// needs no SHA; any other uses without a SHA, or a local path that
// climbs out, names a variable, or adds a ref, is refused.
func TestLocalUses(t *testing.T) {
	t.Parallel()
	for _, v := range []string{"uses: ./.github/workflows/heavy-scans.yml",
		"uses: ./.github/workflows/a-b.yaml",
		"  uses: ./.github/actions/sha256-checkout"} {
		if !pinnedUse(v) {
			t.Errorf("%q must pass", v)
		}
	}
	for _, v := range []string{"uses: ./.github/workflows/../x.yml",
		"uses: ./.github/workflows/x.yml@main", "uses: ./scripts/x",
		"uses: .github/workflows/x.yml", "uses: ./.github/actions/a/b",
		"uses: ./.github/workflows/${{ x }}.yml",
		"uses: ./.github/actions/X", "uses: org/repo/.github/workflows/" +
			"x.yml@main"} {
		if pinnedUse(v) {
			t.Errorf("%q must be refused", v)
		}
	}
}
