// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"encoding/base64"
	"strings"
	"testing"
	"unicode/utf8"
)

// TC-248, REQ-00-146: a deny-list name hidden under one layer of URL,
// HTML, JS-escape, base64, or punycode encoding is refused without
// printing it; a plain match is left to CheckDenyList; other text
// passes.
func TestCheckEncodedDenyList(t *testing.T) {
	t.Parallel()
	m, err := newDenyMatcher([]string{"foo.example", "bucher.example",
		"apple.example"})
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.StdEncoding.EncodeToString([]byte("foo.example"))
	raw := base64.RawURLEncoding.EncodeToString([]byte("x foo.example"))
	bad := []string{
		"see %66oo.example here",
		"see &#102;oo.example here",
		`see \x66oo.example here`,
		"line one\nsecret " + b64 + "\n",
		"token " + raw,
		"host xn--bcher-kva.example",
		"host XN--BCHER-KVA.example",
		"host xn--80ak6aa92e.example",
		"host Xn--80ak6AA92e.example",
	}
	for _, text := range bad {
		var r Report
		CheckEncodedDenyList(Entry{Path: "a.md", Content: []byte(text)},
			m, &r)
		if len(r.Findings) != 1 ||
			strings.Contains(r.Findings[0].Rule, "foo") {
			t.Errorf("%q: want one finding without the name, got %v",
				text, r.Findings)
		}
	}
	good := []string{"", "plain foo.example is CheckDenyList's job",
		"%41%42 &amp; xn--zz-zzz.example aGVsbG8gd29ybGQ=",
		"xn--9 xn--a.x xn--" + strings.Repeat("z", 30)}
	for _, text := range good {
		var r Report
		CheckEncodedDenyList(Entry{Path: "a.md", Content: []byte(text)},
			m, &r)
		if len(r.Findings) != 0 {
			t.Errorf("%q: want no finding, got %v", text, r.Findings)
		}
	}
	var r Report
	CheckEncodedDenyList(Entry{Path: "a.md", Content: []byte(b64)}, nil,
		&r)
	if len(r.Findings) != 0 {
		t.Errorf("a nil matcher must skip: %v", r.Findings)
	}
}

// RFC 3492 sample labels decode, and bad labels are refused.
func TestPunyDecode(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"bcher-kva": "bücher", "mnchen-3ya": "münchen", "abc-": "abc",
	} {
		if got, ok := punyDecode(in); !ok || got != want {
			t.Errorf("%s: got %q %v, want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"bcher-kv!", "bcher-k", "999999999"} {
		if got, ok := punyDecode(in); ok {
			t.Errorf("%s: want a refusal, got %q", in, got)
		}
	}
}

// TC-248, REQ-00-146: maxDecodeLen token boundary, invalid escapes,
// and punyDecode length and MaxRune limits behave at their edges.
func TestEncodedDenyBoundaries(t *testing.T) {
	t.Parallel()
	m, err := newDenyMatcher([]string{"foo.example"})
	if err != nil {
		t.Fatal(err)
	}
	enc := "%66oo.example"
	atLimit := strings.Repeat("a", maxDecodeLen-len(enc)) + enc
	var r Report
	CheckEncodedDenyList(Entry{Path: "a.md", Content: []byte(atLimit)},
		m, &r)
	if len(r.Findings) != 1 {
		t.Errorf("4096-byte token must be refused, got %v", r.Findings)
	}
	for name, text := range map[string]string{
		"4097-byte token": "a" + atLimit,
		"invalid %ZZ":     "%ZZ%66oo.example",
		"invalid \\q":     `\q\x66oo.example`,
	} {
		r = Report{}
		CheckEncodedDenyList(Entry{Path: "a.md", Content: []byte(text)},
			m, &r)
		if len(r.Findings) != 0 {
			t.Errorf("%s must be skipped, got %v", name, r.Findings)
		}
	}
	okLen := strings.Repeat("a", maxDecodeLen-1) + "-a"
	if got, ok := punyDecode(okLen); !ok ||
		utf8.RuneCountInString(got) != maxDecodeLen {
		t.Errorf("maxDecodeLen puny label failed: ok=%v len=%d",
			ok, utf8.RuneCountInString(got))
	}
	if got, ok := punyDecode(strings.Repeat("a", maxDecodeLen) + "-a"); ok {
		t.Errorf("over-length puny label must fail, got len=%d", len(got))
	}
	if got, ok := punyDecode("dn32g"); !ok ||
		got != string(utf8.MaxRune) {
		t.Errorf("MaxRune puny label failed: got %q ok=%v", got, ok)
	}
	if got, ok := punyDecode("en32g"); ok {
		t.Errorf("MaxRune+1 puny label must fail, got %q", got)
	}
}
