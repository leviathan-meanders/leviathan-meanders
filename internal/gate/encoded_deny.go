// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"encoding/base64"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// encodedToken finds a run of text that may hide a private name under
// one layer of encoding: percent signs, HTML entities, base64, JS
// escapes, or a punycode label (spec 00 REQ-00-146, TC-248, E-162).
var encodedToken = regexp.MustCompile(
	`[A-Za-z0-9+/=_%&#;.\\-]{8,}`)

// maxDecodeLen caps one token, so a huge base64 blob costs little.
const maxDecodeLen = 4096

// CheckEncodedDenyList refuses a staged text file in which a private
// deny-list name appears only after decoding one layer, so the plain
// scan (CheckDenyList) cannot see it. Like that scan, it never prints
// the name. Example: "Zm9vLmV4YW1wbGU=" is base64 for a made-up
// "foo.example"; with that name on the list, the file is refused.
func CheckEncodedDenyList(e Entry, m *denyMatcher, r *Report) {
	if m == nil || len(e.Content) == 0 || m.find(e.Content) >= 0 {
		return
	}
	for _, at := range encodedToken.FindAllIndex(e.Content, -1) {
		if at[1]-at[0] > maxDecodeLen {
			continue
		}
		tok := string(e.Content[at[0]:at[1]])
		for _, plain := range decodings(tok) {
			if plain != tok && m.find([]byte(plain)) >= 0 {
				r.Fail(e.Path, lineAt(e.Content, at[0]),
					"private deny-list match after decoding",
					"remove the encoded private name")
				return
			}
		}
	}
}

// decodings returns the readable texts that one decoding layer of tok
// gives; a layer that fails or gives non-text is left out.
func decodings(tok string) []string {
	var out []string
	if strings.Contains(tok, "%") {
		if s, err := url.QueryUnescape(tok); err == nil {
			out = append(out, s)
		}
	}
	if strings.Contains(tok, "&") {
		out = append(out, html.UnescapeString(tok))
	}
	if strings.Contains(tok, `\`) {
		if s, err := strconv.Unquote(`"` + tok + `"`); err == nil {
			out = append(out, s)
		}
	}
	if strings.Contains(strings.ToLower(tok), "xn--") {
		out = append(out, punyLabels(tok))
	}
	return append(out, base64Texts(tok)...)
}

// base64Texts decodes tok as standard or URL base64, padded or not,
// and keeps each result that is valid UTF-8 text.
func base64Texts(tok string) []string {
	var out []string
	for _, enc := range []*base64.Encoding{base64.StdEncoding,
		base64.URLEncoding, base64.RawStdEncoding,
		base64.RawURLEncoding} {
		b, err := enc.DecodeString(tok)
		if err == nil && len(b) > 0 && utf8.Valid(b) {
			out = append(out, string(b))
		}
	}
	return out
}

// punyLabels decodes every "xn--" label of a dotted name and folds
// it to ASCII, since deny-list names are ASCII; a label that is not
// valid punycode stays as it is.
func punyLabels(name string) string {
	parts := strings.Split(name, ".")
	for i, p := range parts {
		if len(p) > 4 && strings.EqualFold(p[:4], "xn--") {
			if s, ok := punyDecode(strings.ToLower(p[4:])); ok {
				parts[i] = foldASCII(s)
			}
		}
	}
	return strings.Join(parts, ".")
}

// Punycode parameters (RFC 3492, section 5).
const (
	punyBase, punyTMin, punyTMax = 36, 1, 26
	punySkew, punyDamp           = 38, 700
	punyBias, punyN              = 72, 128
)

// punyDecode decodes one punycode label (RFC 3492, section 6.2). It
// reports false on bad input or a result past maxDecodeLen runes.
// No Go stdlib punycode; gate links stdlib only (specs/00-gates.md section 7).
func punyDecode(s string) (string, bool) {
	var out []rune
	if k := strings.LastIndexByte(s, '-'); k >= 0 {
		out = []rune(s[:k])
		s = s[k+1:]
	}
	n, i, bias := punyN, 0, punyBias
	for len(s) > 0 {
		old, w := i, 1
		for k := punyBase; ; k += punyBase {
			if len(s) == 0 || i > 1<<24 {
				return "", false
			}
			d, ok := punyDigit(s[0])
			s = s[1:]
			if !ok {
				return "", false
			}
			i += d * w
			t := min(max(k-bias, punyTMin), punyTMax)
			if d < t {
				break
			}
			w *= punyBase - t
		}
		bias = punyAdapt(i-old, len(out)+1, old == 0)
		n += i / (len(out) + 1)
		i %= len(out) + 1
		if n > utf8.MaxRune || len(out) >= maxDecodeLen {
			return "", false
		}
		out = append(out[:i], append([]rune{rune(n)}, out[i:]...)...)
		i++
	}
	return string(out), true
}

func punyDigit(c byte) (int, bool) {
	switch {
	case c >= 'a' && c <= 'z':
		return int(c - 'a'), true
	case c >= '0' && c <= '9':
		return int(c-'0') + 26, true
	}
	return 0, false
}

func punyAdapt(delta, points int, first bool) int {
	if first {
		delta /= punyDamp
	} else {
		delta /= 2
	}
	delta += delta / points
	k := 0
	for delta > ((punyBase-punyTMin)*punyTMax)/2 {
		delta /= punyBase - punyTMin
		k += punyBase
	}
	return k + (punyBase-punyTMin+1)*delta/(delta+punySkew)
}

// asciiFold maps accented Latin letters and Cyrillic or Greek
// lookalikes to the ASCII letter they imitate. Example: "bücher" and
// Cyrillic "аррӏе" fold to "bucher" and "apple".
var asciiFold = strings.NewReplacer(
	"à", "a", "á", "a", "â", "a", "ã", "a", "ä", "a", "å", "a",
	"ç", "c", "è", "e", "é", "e", "ê", "e", "ë", "e", "ì", "i",
	"í", "i", "î", "i", "ï", "i", "ñ", "n", "ò", "o", "ó", "o",
	"ô", "o", "õ", "o", "ö", "o", "ø", "o", "ù", "u", "ú", "u",
	"û", "u", "ü", "u", "ý", "y", "ÿ", "y", "ß", "ss",
	"а", "a", "в", "b", "е", "e", "к", "k", "м", "m", "н", "h",
	"о", "o", "р", "p", "с", "c", "т", "t", "у", "y", "х", "x",
	"і", "i", "ј", "j", "ѕ", "s", "ӏ", "l", "ԁ", "d", "ԛ", "q",
	"ԝ", "w", "α", "a", "ο", "o", "ρ", "p", "ν", "v", "ι", "i",
	"κ", "k", "τ", "t", "υ", "u", "χ", "x")

// foldASCII lowers s and folds the lookalikes in asciiFold.
func foldASCII(s string) string {
	return asciiFold.Replace(strings.ToLower(s))
}
