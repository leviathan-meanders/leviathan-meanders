// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"sort"
	"strings"
)

// reqChange is one requirement a spec edit adds or deepens.
type reqChange struct {
	ID   string
	Line int
}

// specChange pairs a change with the spec path it was found in.
type specChange struct {
	path   string
	change reqChange
}

// tokenByte reports a byte that continues an identifier or REQ token:
// a letter, digit, underscore, or hyphen.
func tokenByte(b byte) bool {
	return b == '_' || b == '-' ||
		b >= '0' && b <= '9' ||
		b >= 'A' && b <= 'Z' ||
		b >= 'a' && b <= 'z'
}

// mentionsToken reports whether text holds token once with no token
// byte before or after it, so "REQ-00-001-foo" is not REQ-00-001.
func mentionsToken(text, token string) bool {
	for from := 0; from <= len(text)-len(token); {
		at := strings.Index(text[from:], token)
		if at < 0 {
			return false
		}
		at += from
		end := at + len(token)
		if (at == 0 || !tokenByte(text[at-1])) &&
			(end == len(text) || !tokenByte(text[end])) {
			return true
		}
		from = at + 1
	}
	return false
}

// addedOrDeepened lists each requirement ID an edit adds or changes in
// a §8 trace row, or deepens in §3 (REQ-00-164, TC-266). A §3 ID
// deepens when its §3 citing-line count or §3 word total grows, so a
// pure shortened or same-length reworded line (one citation, no more
// words) does not. Deletions and prose edits outside those rules
// list nothing.
func addedOrDeepened(old, new []byte) []reqChange {
	changes := map[string]reqChange{}
	var order []string
	add := func(c reqChange) {
		if _, ok := changes[c.ID]; ok {
			return
		}
		changes[c.ID] = c
		order = append(order, c.ID)
	}
	oldRows := reqRowMap(old)
	for _, r := range reqRows(new) {
		oldText, known := oldRows[r.id]
		if !known || oldText != r.text {
			add(reqChange{r.id, r.line})
		}
	}
	for _, c := range deepenChanges(old, new) {
		add(c)
	}
	out := make([]reqChange, 0, len(order))
	for _, id := range order {
		out = append(out, changes[id])
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Line < out[j].Line
	})
	return out
}

// deepenChanges lists the REQ IDs whose §3 citations grew: the count
// of §3 lines citing the ID rose (a citation line was added, even if
// other lines shortened) or the §3 words citing it rose. It names the
// first added §3 line that cites the ID. A §3 ID keeps its count and
// words when only a shortened or same-length reworded line cites it,
// so that alone lists nothing.
func deepenChanges(old, new []byte) []reqChange {
	oldDesign := designLines(old)
	oldCites := designCites(oldDesign)
	oldTrim := map[string]int{}
	for _, d := range oldDesign {
		oldTrim[d.trim]++
	}
	newDesign := designLines(new)
	newCites := designCites(newDesign)
	grew := map[string]bool{}
	for id, count := range newCites.count {
		if count > oldCites.count[id] ||
			newCites.words[id] > oldCites.words[id] {
			grew[id] = true
		}
	}
	var out []reqChange
	chosen := map[string]bool{}
	for _, d := range newDesign {
		oldTrim[d.trim]--
		for _, id := range reqIDsIn(d.trim) {
			if !grew[id] || chosen[id] || oldTrim[d.trim] >= 0 {
				continue
			}
			out = append(out, reqChange{id, d.line})
			chosen[id] = true
		}
	}
	return out
}

// specChangeCheck holds what one CheckSpecChanges run reads.
type specChangeCheck struct {
	root string
	idx  *Index
	r    *Report
}

// CheckSpecChanges fails a change that adds or deepens a requirement
// without matching code, tests, contracts, or a build-plan step in
// the same change (REQ-00-164, TC-266). Only staged spec entries with
// status A or M count; an added spec has no old content, so all its
// REQ rows count as added. Deleted and type-changed entries are
// skipped, and no change lists nothing.
func CheckSpecChanges(root string, idx *Index, r *Report) {
	c := &specChangeCheck{root: root, idx: idx, r: r}
	var list []specChange
	for _, e := range idx.Entries {
		if !specCandidate(e.Path) || e.Deleted || e.TypeChanged ||
			(e.Status != "A" && e.Status != "M") {
			continue
		}
		changes, ok := c.changesFor(e)
		if !ok {
			continue
		}
		for _, ch := range changes {
			list = append(list, specChange{e.Path, ch})
		}
	}
	if len(list) == 0 {
		return
	}
	ev, ok := c.evidence()
	if !ok {
		return
	}
	for _, sc := range list {
		if ev.has(sc.change.ID) {
			continue
		}
		c.fail(sc.path, sc.change)
	}
}

// fail reports one requirement with no matching build evidence.
func (c *specChangeCheck) fail(path string, ch reqChange) {
	c.r.Fail(path, ch.Line, fmt.Sprintf(
		"%s was added or deepened without matching code, tests, "+
			"contracts, or a build-plan step", ch.ID),
		fmt.Sprintf("change code, tests, or contracts that name %s, "+
			"or name its step in docs/build-plan.md", ch.ID))
}

// changesFor reads the old and new spec content and lists what the
// edit adds or deepens. It returns false after reporting a read error.
func (c *specChangeCheck) changesFor(e Entry) ([]reqChange, bool) {
	newContent := e.Content
	if newContent == nil {
		data, err := c.readBlob(e.Path, e.NewSHA)
		if err != nil {
			c.r.Fail(e.Path, 0,
				"cannot read the staged spec: "+err.Error(),
				"fix the Git objects and retry")
			return nil, false
		}
		newContent = data
	}
	old := []byte(nil)
	if e.Status == "M" && strings.Trim(e.OldSHA, "0") != "" {
		data, err := c.readBlob(e.Path, e.OldSHA)
		if err != nil {
			c.r.Fail(e.Path, 0, "cannot read the old spec "+
				e.OldSHA+": "+err.Error(),
				"fix the Git objects and retry")
			return nil, false
		}
		old = data
	}
	return addedOrDeepened(old, newContent), true
}

// readBlob reads one blob by its object ID, falling back to the staged
// index SHA when sha is empty.
func (c *specChangeCheck) readBlob(p, sha string) ([]byte, error) {
	if sha == "" {
		sha = c.idx.SHAs[p]
	}
	if sha == "" {
		return nil, fmt.Errorf("%s is not in the index", p)
	}
	blobIdx := &Index{Entries: []Entry{{
		Path:   p,
		NewSHA: sha,
		Binary: IsBinaryPath(p),
	}}}
	err := readBatch(c.root, []string{sha}, []int{0}, 0, blobIdx)
	if err != nil {
		return nil, err
	}
	return blobIdx.Entries[0].Content, nil
}

// changeEvidence holds the new content of changed build-evidence paths
// and of docs/build-plan.md.
type changeEvidence struct {
	docs []string
	plan string
}

// has reports whether any evidence document names id as a whole token.
func (ev *changeEvidence) has(id string) bool {
	for _, doc := range ev.docs {
		if mentionsToken(doc, id) {
			return true
		}
	}
	return ev.plan != "" && mentionsToken(ev.plan, id)
}

// evidence loads the new content of every changed build-evidence path
// and the staged tree's build plan. It returns false after reporting a
// read error, so a missing object fails closed.
func (c *specChangeCheck) evidence() (*changeEvidence, bool) {
	ev := &changeEvidence{}
	for _, e := range c.idx.Entries {
		if e.Deleted || e.TypeChanged || !isBuildEvidencePath(e.Path) {
			continue
		}
		data, ok := c.entryContent(e)
		if !ok {
			return nil, false
		}
		ev.docs = append(ev.docs, string(data))
	}
	plan, ok := c.buildPlan()
	if !ok {
		return nil, false
	}
	ev.plan = plan
	return ev, true
}

// entryContent returns a staged entry's new content, reporting a read
// error on the path so the failure stays closed.
func (c *specChangeCheck) entryContent(e Entry) ([]byte, bool) {
	if e.Content != nil {
		return e.Content, true
	}
	data, err := c.readBlob(e.Path, e.NewSHA)
	if err != nil {
		c.r.Fail(e.Path, 0,
			"cannot read build evidence: "+err.Error(),
			"fix the Git objects and retry")
		return nil, false
	}
	return data, true
}

// buildPlan returns the staged tree's docs/build-plan.md content, or
// "" when the tree has none. A staged deletion means no plan.
func (c *specChangeCheck) buildPlan() (string, bool) {
	const plan = "docs/build-plan.md"
	for _, e := range c.idx.Entries {
		if e.Path != plan {
			continue
		}
		if e.Deleted {
			return "", true
		}
		if e.Content != nil {
			return string(e.Content), true
		}
		data, err := c.readBlob(e.Path, e.NewSHA)
		if err != nil {
			c.r.Fail(plan, 0, "cannot read docs/build-plan.md: "+
				err.Error(), "fix the Git objects and retry")
			return "", false
		}
		return string(data), true
	}
	if c.idx.SHAs[plan] == "" {
		return "", true
	}
	data, err := c.readBlob(plan, c.idx.SHAs[plan])
	if err != nil {
		c.r.Fail(plan, 0, "cannot read docs/build-plan.md: "+
			err.Error(), "fix the Git objects and retry")
		return "", false
	}
	return string(data), true
}

// isBuildEvidencePath reports a path whose new content can carry build
// evidence: code, contracts, or tests. Docs and specs never count.
func isBuildEvidencePath(p string) bool {
	low := strings.ToLower(p)
	return isCodeFile(p) || strings.HasPrefix(low, "contracts/") ||
		strings.HasPrefix(low, "tests/")
}
