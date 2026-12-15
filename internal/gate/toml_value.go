// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"strings"
)

// tomlLeaf is one scalar, or one array that is a key's value, inside
// a value. An array keeps its raw text, brackets included, so flag
// rules can read every item in it. The key of a leaf is the walker's
// path at the moment it is read.
type tomlLeaf struct {
	text     string
	isString bool
}

// The value reader reads text lazily, because one character means
// different things in different places. In a key, a dot splits the
// key (rust.unsafe_code is two parts). In a value, a dot is part of
// the value (1.5 or a date is one scalar). The walker knows which one
// it expects, so it asks for a key or a value. Strings never hold
// escapes or newlines here (tomlStatements refuses both), so a quote
// always ends a string.

// bareKeyChars are the only characters of a bare TOML key.
// It is a cat var, not a const with "+" (E-142).
var bareKeyChars = cat("ABCDEFGHIJKLMNOPQRSTUVWXYZ",
	"abcdefghijklmnopqrstuvwxyz0123456789_-")

// valueStops end a bare value such as true, 42, or 1.5.
const valueStops = " \t{}[]=,\"'"

// maxNestDepth caps how deep arrays and inline tables may nest, taken
// together, in one value. Real Cargo files nest two or three deep.
const maxNestDepth = 64

// deepMsg is the finding for a value nested past the cap.
var deepMsg = fmt.Sprintf(cat("a TOML array or inline table is nested ",
	"more than %d deep; write it as [table] headers"), maxNestDepth)

// tomlFrame is one open array or inline table. mark is the path
// length when it opened; start is where an array's [ sits.
type tomlFrame struct {
	array bool
	mark  int
	start int
}

// leafWalker walks one value with explicit frames (no recursion). It
// pushes member keys onto the shared path and hands every scalar to
// onLeaf. An array is entered, so an inline table inside it is read
// at the right key path, as in bin = [{ test = false }]. A whole
// array that is a key's value is also handed to onLeaf as raw text,
// brackets included, so the flag rules read every item in it.
type leafWalker struct {
	src    string
	pos    int
	path   *tomlPath
	frames []tomlFrame
	open   bool // a { or [ was just read; its first item comes next
	msg    string
	onLeaf func(tomlLeaf) string
}

// walk reads the whole value. It returns false when the value cannot
// be read or when onLeaf or the depth cap set msg.
func (w *leafWalker) walk() bool {
	if !w.value() {
		return false
	}
	// Every step reads at least one byte, so len(w.src) steps are
	// enough; text left after them fails closed.
	for range len(w.src) {
		if !w.skipSpace() {
			break
		}
		if !w.step() {
			return false
		}
	}
	return !w.skipSpace() && len(w.frames) == 0
}

// skipSpace moves past blanks and reports whether text is left.
func (w *leafWalker) skipSpace() bool {
	for w.pos < len(w.src) &&
		(w.src[w.pos] == ' ' || w.src[w.pos] == '\t') {
		w.pos++
	}
	return w.pos < len(w.src)
}

// readString reads a quoted string that starts at pos.
func (w *leafWalker) readString() (string, bool) {
	q := w.src[w.pos]
	end := strings.IndexByte(w.src[w.pos+1:], q)
	if end < 0 {
		return "", false
	}
	s := w.src[w.pos+1 : w.pos+1+end]
	w.pos += end + 2
	return s, true
}

// inArray reports whether the innermost open frame is an array.
func (w *leafWalker) inArray() bool {
	return len(w.frames) > 0 && w.frames[len(w.frames)-1].array
}

// leaf hands one leaf to onLeaf and stops the walk on a finding. A
// scalar item of an array is not a leaf: the array's raw text is.
func (w *leafWalker) leaf(lf tomlLeaf) bool {
	if w.inArray() {
		return true
	}
	if msg := w.onLeaf(lf); msg != "" {
		w.msg = msg
		return false
	}
	return true
}

// push opens an array or inline table frame at pos.
func (w *leafWalker) push(array bool) bool {
	if len(w.frames) >= maxNestDepth {
		w.msg = deepMsg
		return false
	}
	w.frames = append(w.frames,
		tomlFrame{array: array, mark: len(w.path.parts), start: w.pos})
	w.pos++
	w.open = true
	return true
}

// pop closes the innermost frame after its closing byte and puts the
// path back. A closed array that is a key's value becomes a leaf.
func (w *leafWalker) pop(array bool) bool {
	if len(w.frames) == 0 || w.inArray() != array {
		return false
	}
	f := w.frames[len(w.frames)-1]
	w.frames = w.frames[:len(w.frames)-1]
	w.path.cut(f.mark)
	if !array {
		return true
	}
	return w.leaf(tomlLeaf{text: w.src[f.start:w.pos]})
}

// value reads one value at the current path: a { or [ opens a frame,
// and a string or bare scalar becomes a leaf.
func (w *leafWalker) value() bool {
	if !w.skipSpace() {
		return false
	}
	switch c := w.src[w.pos]; c {
	case '{', '[':
		return w.push(c == '[')
	case '"', '\'':
		s, ok := w.readString()
		if !ok {
			return false
		}
		return w.leaf(tomlLeaf{text: s, isString: true})
	}
	start := w.pos
	for w.pos < len(w.src) &&
		strings.IndexByte(valueStops, w.src[w.pos]) < 0 {
		w.pos++
	}
	if w.pos == start {
		return false
	}
	return w.leaf(tomlLeaf{text: w.src[start:w.pos]})
}

// step reads what follows a value inside a frame: a comma and the
// next item, or the closing bracket. After an opening bracket it
// reads the first item.
func (w *leafWalker) step() bool {
	c := w.src[w.pos]
	if w.open {
		w.open = false
		if c == '}' || c == ']' {
			w.pos++
			return w.pop(c == ']')
		}
		return w.item()
	}
	w.pos++
	switch c {
	case '}', ']':
		return w.pop(c == ']')
	case ',':
		if len(w.frames) == 0 {
			return false
		}
		if w.skipSpace() && (w.src[w.pos] == '}' && !w.inArray() ||
			w.src[w.pos] == ']' && w.inArray()) {
			return true // a trailing comma
		}
		return w.item()
	}
	return false
}

// item reads the next array item or table member.
func (w *leafWalker) item() bool {
	if w.inArray() {
		return w.value()
	}
	return w.member()
}

// member reads `key.path = value` inside the current table. A key
// part is a quoted string or a run of bare-key characters; anything
// else cannot be read, so the walker fails closed.
func (w *leafWalker) member() bool {
	w.path.cut(w.frames[len(w.frames)-1].mark)
	for {
		part, ok := w.keyPart()
		if !ok {
			return false
		}
		w.path.push(part)
		if !w.skipSpace() {
			return false
		}
		c := w.src[w.pos]
		w.pos++
		if c == '=' {
			return w.value()
		}
		if c != '.' {
			return false
		}
	}
}

// keyPart reads one part of a dotted key.
func (w *leafWalker) keyPart() (string, bool) {
	if !w.skipSpace() {
		return "", false
	}
	if c := w.src[w.pos]; c == '"' || c == '\'' {
		return w.readString()
	}
	start := w.pos
	for w.pos < len(w.src) &&
		strings.IndexByte(bareKeyChars, w.src[w.pos]) >= 0 {
		w.pos++
	}
	return w.src[start:w.pos], w.pos > start
}
