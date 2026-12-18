// SPDX-License-Identifier: Apache-2.0
package gate

import "regexp"

// localUseRE is a reusable workflow or composite action of this
// repository: a plain path under .github/workflows/ or .github/actions/
// with no "..", no "@", and no variable. Its bytes come from the same
// commit, and the owner pins every file there by hash (ownerPinnedDirs),
// so it needs no SHA (spec 00 REQ-00-148). Example: uses:
// ./.github/workflows/heavy-scans.yml passes; ./x/../y is refused.
var localUseRE = regexp.MustCompile(
	`^\./\.github/(workflows/[a-z0-9-]+\.ya?ml|actions/[a-z0-9-]+)$`)

func localUse(v string) bool {
	return localUseRE.MatchString(v)
}
