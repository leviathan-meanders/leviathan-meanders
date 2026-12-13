// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// A token in the tagger metadata is not a tag message. Scanning it
// would also false-positive on a random object ID.
func TestScanTagSkipsMetadata(t *testing.T) {
	dir, _ := mutIdxRepo(t, "c\n")
	runGit(t, dir, "add", "blob.txt")
	runGit(t, dir, "commit", "-q", "-m", "one")
	token := "gh" + "p_" + strings.Repeat("a", 36)
	runGit(t, dir, "-c", "user.name="+token, "tag", "-a", "v1",
		"-m", "release")
	tag := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "v1"))
	if err := scanTag(dir, tag, nil); err != nil {
		t.Fatalf("tagger metadata must not fail: %v", err)
	}
}

// A message line that starts with header words is still scanned.
func TestScanTagMessageHeaderWords(t *testing.T) {
	dir, _ := mutIdxRepo(t, "c\n")
	runGit(t, dir, "add", "blob.txt")
	runGit(t, dir, "commit", "-q", "-m", "one")
	token := "gh" + "p_" + strings.Repeat("a", 36)
	for _, word := range []string{"object", "tagger"} {
		name := "v-" + word
		runGit(t, dir, "tag", "-a", name, "-m", word+" "+token)
		ref := "refs/tags/" + name
		tag := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", ref))
		if err := scanTag(dir, tag, nil); err == nil {
			t.Fatalf("a token after %q in a message must fail", word)
		}
	}
}

// A pushed message or tag body over the cap is refused.
func TestPushScanCap(t *testing.T) {
	old := maxPushScan
	maxPushScan = 256
	t.Cleanup(func() { maxPushScan = old })
	dir := freezeRepo(t)
	writeAt(t, dir, "big.txt", strings.Repeat("x", 64)+"\n")
	runGit(t, dir, "add", "big.txt")
	runGit(t, dir, "commit", "-q", "-m", strings.Repeat("m", 512))
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	if err := scanCommit(dir, head, nil); err == nil {
		t.Fatal("a commit message over the cap must fail")
	}
	runGit(t, dir, "tag", "-a", "v1", "-m", strings.Repeat("t", 512))
	tag := strings.TrimSpace(gitOut(t, dir, "rev-parse", "v1"))
	if err := scanTag(dir, tag, nil); err == nil {
		t.Fatal("a tag message over the cap must fail")
	}
}

// A token in the tag name is still scanned.
func TestScanTagNameTokenRefused(t *testing.T) {
	dir, _ := mutIdxRepo(t, "c\n")
	runGit(t, dir, "add", "blob.txt")
	runGit(t, dir, "commit", "-q", "-m", "one")
	token := "gh" + "p_" + strings.Repeat("a", 36)
	runGit(t, dir, "tag", "-a", token, "-m", "release")
	ref := "refs/tags/" + token
	tag := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", ref))
	if err := scanTag(dir, tag, nil); err == nil {
		t.Fatal("a token in a tag name must fail")
	}
}
