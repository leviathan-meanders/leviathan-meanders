// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

func TestContentBatchLargeBinary(t *testing.T) {
	t.Parallel()
	idx := &Index{Entries: []Entry{
		{Path: "big.png", NewSHA: "a", Size: 6_000_000},
		{Path: "huge.png", NewSHA: "b", Size: 60_000_000},
		{Path: "big.go", NewSHA: "c", Size: 6_000_000},
		{Path: "big.md", NewSHA: "d", Size: 6_000_000},
	}}
	chunks, err := contentBatch(idx, false)
	if err != nil {
		t.Fatal(err)
	}
	shas := chunks[0].shas
	if len(shas) != 2 || shas[0] != "a" || shas[1] != "d" {
		t.Fatalf("large blobs: %v", shas)
	}
	if chunks[0].total != 11_000_000 {
		t.Fatalf("binary scan cap: %d", chunks[0].total)
	}
}

func TestSecretPatternsHardening(t *testing.T) {
	t.Parallel()
	cases := []string{
		"aws_secret" + "_access_key: abc",
		`"aws_secret` + `_access_key": "abc"`,
		"npm_" + strings.Repeat("a", 36),
		"pass" + "word: hunter2",
		"pass" + "wd = swordfish",
	}
	for _, body := range cases {
		r := &Report{}
		CheckSecrets(Entry{Path: "x.txt",
			Content: []byte(body)}, r)
		if r.OK() {
			t.Errorf("missed secret: %q", body)
		}
	}
}
