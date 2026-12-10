// SPDX-License-Identifier: Apache-2.0
package gate

import "strings"

// tomlPath is the key path the TOML reader is at, kept as one shared
// stack. A header, a statement key, and each inline-table member push
// parts and cut them again, so no part is ever copied per statement.
// The counters let every rule ask about the whole path in O(1), which
// keeps the reader linear even under a very deep [a.a.a...] header.
//
// Example: under [target.x] the statement rustflags = [...] pushes
// one part, so the path is target.x.rustflags and flags is 1.
type tomlPath struct {
	parts []string // the parts as written, quotes removed
	low   []string // the same parts in lower case
	marks []uint8  // what each part is, as path* bits
	size  int      // bytes of the parts joined with dots
	flags int      // parts that name a flags variable
	alias int      // parts that start with cargo_alias_
	risky int      // parts that hold a riskyWords word
	fuzz  bool     // the file is a cargo-fuzz manifest (isFuzzManifest)
}

// The path* bits say what one part is.
const (
	pathFlags uint8 = 1 << iota
	pathAlias
	pathRisky
)

// riskyWords mark a value or key that may hold something the TOML
// rules refuse. A value that cannot be read and holds one is refused.
// No word holds a dot or a blank, so checking each part alone finds
// every word that the joined path would show.
var riskyWords = []string{
	"lints", "test", "rustc", "flags", "alias", "skip", "-z",
	"wrapper", "env", "harness",
}

// hasRiskyWord reports lower-case text that holds a riskyWords word.
func hasRiskyWord(lower string) bool {
	for _, w := range riskyWords {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

// push adds one part to the end of the path.
func (p *tomlPath) push(part string) {
	low := strings.ToLower(part)
	var m uint8
	if isFlagsName(low) {
		m |= pathFlags
		p.flags++
	}
	if strings.HasPrefix(low, "cargo_alias_") {
		m |= pathAlias
		p.alias++
	}
	if hasRiskyWord(low) {
		m |= pathRisky
		p.risky++
	}
	if len(p.parts) > 0 {
		p.size++
	}
	p.size += len(part)
	p.parts = append(p.parts, part)
	p.low = append(p.low, low)
	p.marks = append(p.marks, m)
}

// cut drops parts from the end until n are left.
func (p *tomlPath) cut(n int) {
	for len(p.parts) > n {
		k := len(p.parts) - 1
		m := p.marks[k]
		if m&pathFlags != 0 {
			p.flags--
		}
		if m&pathAlias != 0 {
			p.alias--
		}
		if m&pathRisky != 0 {
			p.risky--
		}
		p.size -= len(p.parts[k])
		if k > 0 {
			p.size--
		}
		p.parts, p.low, p.marks = p.parts[:k], p.low[:k], p.marks[:k]
	}
}

// lower returns part i in lower case, or "" past the end.
func (p *tomlPath) lower(i int) string {
	if i < 0 || i >= len(p.low) {
		return ""
	}
	return p.low[i]
}

// last returns the final part in lower case, or "".
func (p *tomlPath) last() string {
	return p.lower(len(p.low) - 1)
}

// isFlagKey reports a path whose value is a list of compiler or Cargo
// arguments: rustflags, rustdocflags (any spelling), or an alias.
func (p *tomlPath) isFlagKey() bool {
	return p.flags > 0 || p.lower(0) == "alias"
}

// isAlias reports a Cargo alias: an [alias] key or an environment
// variable named CARGO_ALIAS_<name>.
func (p *tomlPath) isAlias() bool {
	return p.alias > 0 || p.lower(0) == "alias"
}

// lintRest returns how many parts follow "lints" in a Cargo lint key
// ([lints] or [workspace.lints]), or -1 when it is not a lint key.
func (p *tomlPath) lintRest() int {
	switch {
	case p.lower(0) == "workspace" && p.lower(1) == "lints":
		return len(p.parts) - 2
	case p.lower(0) == "lints":
		return len(p.parts) - 1
	}
	return -1
}

// joinedLower returns the lower-case path joined with dots when it is
// at most max bytes long, else "". Short keys are all the rules need.
func (p *tomlPath) joinedLower(max int) string {
	if p.size > max {
		return ""
	}
	return strings.Join(p.low, ".")
}

// String returns the path joined with dots, for a message.
func (p *tomlPath) String() string {
	return strings.Join(p.parts, ".")
}
