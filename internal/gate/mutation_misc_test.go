// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// miscRules returns the rule text of every finding, in order.
func miscRules(r *Report) []string {
	out := make([]string, 0, len(r.Findings))
	for _, f := range r.Findings {
		out = append(out, f.Rule)
	}
	return out
}

// miscWant fails unless the findings are exactly want, in order.
func miscWant(t *testing.T, r *Report, want ...string) {
	t.Helper()
	got := miscRules(r)
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("findings %q, want %q", got, want)
	}
}

// TC-12, TC-117: the cache caps count every folder and file, and a cache
// exactly at a cap passes.
func TestMutationMiscCacheCaps(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeAt(t, root, ".cache/f.bin", "12345")
	r := &Report{}
	checkCache(root, r, 5, 2)
	miscWant(t, r)
	r = &Report{}
	checkCache(root, r, 4, 1)
	miscWant(t, r, "cache has 2 entries; limit is 1",
		"cache is 5 bytes; limit is 4")
}

// TC-117: the walk stops once it has visited more than twice the
// entry cap; the cache root alone is one visit.
func TestMutationMiscCacheWalkLimit(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	r := &Report{}
	checkCache(root, r, 100, 0)
	miscWant(t, r, "cache walk stopped: too many files")
}

// TC-120: a vault key of exactly 16 bytes is long enough; 15 is not.
func TestMutationMiscKeyLength(t *testing.T) {
	vault := t.TempDir()
	useVault(t, vault)
	writeAt(t, vault, "policy/gate.key", strings.Repeat("k", 16))
	if k, err := readKey("/repo"); err != nil || len(k) != 16 {
		t.Fatalf("a 16-byte key must be read: %v", err)
	}
	useVault(t, t.TempDir())
	writeAt(t, vaultPath("/repo"), "policy/gate.key", strings.Repeat("k", 15))
	if _, err := readKey("/repo"); err == nil ||
		err.Error() != "the vault key is too short" {
		t.Fatalf("a 15-byte key must be too short: %v", err)
	}
}

// TC-23: the canonical receipt sorts skills by name, ascending, and
// keeps the order of records that share a name.
func TestMutationMiscCanonicalOrder(t *testing.T) {
	t.Parallel()
	r := &Receipt{Skills: []SkillRecord{
		{Name: "b", Hash: "1"}, {Name: "a", Hash: "2"},
	}}
	c := r.canonical()
	if strings.Index(c, `"name":"a"`) > strings.Index(c, `"name":"b"`) {
		t.Fatalf("skills must sort ascending: %s", c)
	}
	r = &Receipt{Skills: []SkillRecord{
		{Name: "a", Hash: "first"}, {Name: "a", Hash: "second"},
	}}
	c = r.canonical()
	if strings.Index(c, "first") > strings.Index(c, "second") {
		t.Fatalf("equal names must keep their order: %s", c)
	}
}

// TC-23: only known skill names are known.
func TestMutationMiscKnownSkill(t *testing.T) {
	t.Parallel()
	if !knownSkill("code-review") {
		t.Fatal("code-review is a known skill")
	}
	if knownSkill("no-such-skill") {
		t.Fatal("an unknown name must not be known")
	}
}

// TC-25: only the adversarial reviewer must differ from the author;
// a builder skill attested in the author's session signs and verifies.
func TestMutationMiscBuilderAuthorSession(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	recs := skillRecords(t, dir, idx)
	for i := range recs {
		if recs[i].Name == "google-standards" {
			recs[i].Session = "author"
		}
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: recs}
	if err := validateReviews(dir, idx, &rev); err != nil {
		t.Fatalf("a builder may share the author session: %v", err)
	}
	key := []byte(strings.Repeat("k", 32))
	if err := writeReceipt(dir, idx, rev, key); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir, idx); err != nil {
		t.Fatalf("the receipt must verify: %v", err)
	}
}

// miscSpec builds a spec with the given section bodies; a missing key
// leaves the section out, an empty body leaves it empty.
func miscSpec(bodies map[int]string) Entry {
	var b strings.Builder
	for n := 1; n <= 9; n++ {
		body, ok := bodies[n]
		if !ok {
			continue
		}
		b.WriteString("## " + string(rune('0'+n)) + ". " +
			specTitles[n] + "\n" + body + "\n")
	}
	return Entry{Path: "specs/01-x.md", Content: []byte(b.String())}
}

func miscFullBodies() map[int]string {
	m := map[int]string{}
	for n := 1; n <= 8; n++ {
		m[n] = "Text."
	}
	m[9] = "None"
	return m
}

// TC-31, TC-35: every section 1 to 9 must exist, sections 1 to 8 need a
// body, and section 9 must say None.
func TestMutationMiscSpecSections(t *testing.T) {
	t.Parallel()
	r := &Report{}
	checkSpecFile(miscSpec(miscFullBodies()), r)
	miscWant(t, r)
	m := miscFullBodies()
	delete(m, 9)
	r = &Report{}
	checkSpecFile(miscSpec(m), r)
	miscWant(t, r, "missing section 9", "open questions must say None")
	m = miscFullBodies()
	m[9] = ""
	r = &Report{}
	checkSpecFile(miscSpec(m), r)
	miscWant(t, r, "open questions must say None")
	m = miscFullBodies()
	m[1] = ""
	r = &Report{}
	checkSpecFile(miscSpec(m), r)
	miscWant(t, r, "section 1 is empty")
}

// TC-61: a repeated section number is out of order, and text before
// the first heading belongs to no section.
func TestMutationMiscParseSpec(t *testing.T) {
	t.Parallel()
	s := parseSpec([]byte("## 1. A\nx\n## 1. B\n"))
	if !s.badOrder || !s.dup {
		t.Fatalf("a repeated heading must be out of order: %+v", s)
	}
	s = parseSpec([]byte("preamble\n## 1. A\nx\n"))
	if len(s.bodies[0]) != 0 || len(s.bodies[1]) != 1 {
		t.Fatalf("a preamble must not be a body: %+v", s.bodies)
	}
}

// TC-115: cutting a part that is not a flags name keeps the flags
// count, and a path exactly max bytes long is still joined.
func TestMutationMiscTomlPath(t *testing.T) {
	t.Parallel()
	p := &tomlPath{}
	p.push("ab")
	p.cut(0)
	if p.flags != 0 || p.alias != 0 || p.risky != 0 {
		t.Fatalf("counters must return to zero: %+v", p)
	}
	p.push("Ab")
	if got := p.joinedLower(2); got != "ab" {
		t.Fatalf("a path of exactly max bytes must join: %q", got)
	}
	if got := p.joinedLower(1); got != "" {
		t.Fatalf("a path over max bytes must be empty: %q", got)
	}
}

// TC-115: an empty quoted string is a readable value.
func TestMutationMiscReadEmptyString(t *testing.T) {
	t.Parallel()
	w := &leafWalker{src: `""x`}
	s, ok := w.readString()
	if !ok || s != "" || w.pos != 2 {
		t.Fatalf("empty string: %q %v pos %d", s, ok, w.pos)
	}
}
