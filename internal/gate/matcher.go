// SPDX-License-Identifier: Apache-2.0
package gate

import "fmt"

const (
	maxDenyEntries = 200
	maxDenyNeedle  = 200
)

type acNode struct {
	next map[byte]int
	fail int
	plen int
	out  int
}

type denyMatcher struct {
	nodes []acNode
}

// newDenyMatcher builds one linear matcher for every private name.
func newDenyMatcher(needles []string) (*denyMatcher, error) {
	if len(needles) == 0 {
		return nil, fmt.Errorf("the private deny-list is empty")
	}
	if len(needles) > maxDenyEntries {
		return nil, fmt.Errorf(
			"deny-list has %d entries; limit is %d",
			len(needles), maxDenyEntries)
	}
	m := &denyMatcher{nodes: []acNode{{next: map[byte]int{}}}}
	for _, n := range needles {
		if len(n) == 0 || len(n) > maxDenyNeedle {
			return nil, fmt.Errorf(
				"deny-list name length %d; limit is %d",
				len(n), maxDenyNeedle)
		}
		for i := 0; i < len(n); i++ {
			if n[i] >= 0x80 {
				return nil, fmt.Errorf(
					"deny-list names must be ASCII")
			}
		}
		cur := 0
		for i := 0; i < len(n); i++ {
			c := lowerByte(n[i])
			nxt, ok := m.nodes[cur].next[c]
			if !ok {
				nxt = len(m.nodes)
				m.nodes[cur].next[c] = nxt
				m.nodes = append(m.nodes,
					acNode{next: map[byte]int{}})
			}
			cur = nxt
		}
		m.nodes[cur].plen = len(n)
	}
	m.buildFail()
	return m, nil
}

func (m *denyMatcher) buildFail() {
	queue := make([]int, 0, len(m.nodes))
	for _, v := range m.nodes[0].next {
		m.nodes[v].fail = 0
		m.nodes[v].out = m.nodes[v].plen
		queue = append(queue, v)
	}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for c, v := range m.nodes[u].next {
			f := m.nodes[u].fail
			// A fail link always moves closer to the root, so the
			// walk ends within len(m.nodes) steps.
			for range len(m.nodes) {
				if f == 0 {
					break
				}
				if _, ok := m.nodes[f].next[c]; ok {
					break
				}
				f = m.nodes[f].fail
			}
			if w, ok := m.nodes[f].next[c]; ok && w != v {
				m.nodes[v].fail = w
			}
			m.nodes[v].out = max(m.nodes[v].plen,
				m.nodes[m.nodes[v].fail].out)
			queue = append(queue, v)
		}
	}
}

// find returns the start byte of the first match, or -1.
func (m *denyMatcher) find(b []byte) int {
	state := 0
	for i := 0; i < len(b); i++ {
		c := lowerByte(b[i])
		// The fail walk ends at the root within len(m.nodes) steps.
		for range len(m.nodes) {
			if nxt, ok := m.nodes[state].next[c]; ok {
				state = nxt
				break
			}
			if state == 0 {
				break
			}
			state = m.nodes[state].fail
		}
		if plen := m.nodes[state].out; plen > 0 {
			return i - plen + 1
		}
	}
	return -1
}

func (m *denyMatcher) match(s string) bool {
	return m.find([]byte(s)) >= 0
}

func lowerByte(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 32
	}
	return c
}
