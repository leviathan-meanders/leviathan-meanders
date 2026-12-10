// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

func TestReadBatchHeaderEOF(t *testing.T) {
	h := bufio.NewReader(strings.NewReader(""))
	if _, _, err := readBatchHeader(h); err == nil {
		t.Fatal("an empty header must fail")
	}
}

func TestLoadTreeBadRecord(t *testing.T) {
	bin := buildFakeGit(t)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_GIT_MODE", "badtree")
	if _, err := LoadTree(t.TempDir(), "HEAD"); err == nil {
		t.Fatal("a bad tree record must fail")
	}
}

func TestCheckAttributesLaterGood(t *testing.T) {
	idx := &Index{Entries: []Entry{{
		Path:    ".gitattributes",
		Content: []byte("* -text\n* text=auto eol=lf\n"),
	}}}
	r := &Report{}
	CheckAttributes(t.TempDir(), idx, r)
	if !r.OK() {
		t.Fatalf("the later good rule should win: %v", r.Findings)
	}
}

func TestCheckSecretsClean(t *testing.T) {
	r := &Report{}
	CheckSecrets(Entry{Path: "docs/x.md",
		Content: []byte("hello")}, r)
	if !r.OK() {
		t.Fatal("clean text should pass")
	}
}

func TestValidateReviewsBadHash(t *testing.T) {
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, idx)}
	rev.Skills[0].Hash = "x"
	if err := validateReviews(dir, idx, &rev); err == nil {
		t.Fatal("a wrong skill hash must fail")
	}
}
