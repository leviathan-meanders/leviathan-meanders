// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

const gateVersion = "A1A9"

// errStale is the refusal for a receipt from another gate version.
var errStale = errors.New("the review receipt is stale")

var skillNames = []string{
	"google-standards", "strict-language-rules",
	"strict-modular-monolith", "misra-safety-rules",
	"google-benchmark", "ultra-low-latency",
	"code-review", "architecture-review", "performance-review",
	"security-review", "maintainability-review",
	"clean-room-ip-review", "spec-compliance-review",
	"adversarial-review", "resilience-fault-review",
	"defect-hunting-review", "race-conditions-review",
	"regression-review",
}

// SkillRecord is one skill result in the receipt.
type SkillRecord struct {
	Name    string `json:"name"`
	File    string `json:"file"`
	Hash    string `json:"hash"`
	Verdict string `json:"verdict"`
	Session string `json:"session"`
	Tree    string `json:"tree,omitempty"`
	Wave    string `json:"wave,omitempty"`
}

// Receipt is the signed review record for one tree.
type Receipt struct {
	Tree     string        `json:"tree"`
	Verdict  string        `json:"verdict"`
	Author   string        `json:"author"`
	Gate     string        `json:"gate"`
	Platform string        `json:"platform"`
	Waves    []string      `json:"waves"`
	Issues   []int         `json:"issues"`
	Skills   []SkillRecord `json:"skills"`
	MAC      string        `json:"mac"`
}

// Reviews is the input file produced after the review runs.
type Reviews struct {
	Author string        `json:"author"`
	Waves  []string      `json:"waves"`
	Issues []int         `json:"issues"`
	Skills []SkillRecord `json:"skills"`
}

func skillFile(name string) string {
	if name == misraReview {
		name = "misra-safety-rules"
	}
	return ".opencode/skills/" + name + "/SKILL.md"
}

// TreeHash binds a receipt to the exact tree, including modes.
func TreeHash(idx *Index) string {
	paths := make([]string, 0, len(idx.SHAs))
	for p := range idx.SHAs {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	h := sha256.New()
	for _, p := range paths {
		io.WriteString(h, idx.Modes[p])
		h.Write([]byte{0})
		io.WriteString(h, p)
		h.Write([]byte{0})
		io.WriteString(h, idx.SHAs[p])
		h.Write([]byte{'\n'})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func readKeyVault(vault string) ([]byte, error) {
	p := filepath.Join(vault, "policy", "gate.key")
	info, err := os.Stat(p)
	if err != nil {
		return nil, fmt.Errorf("the vault key is missing")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf(
			"the vault key is readable by other users (mode %04o)",
			info.Mode().Perm())
	}
	if err := keyACL(p); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("the vault key is missing")
	}
	key := bytes.TrimSpace(data)
	if len(key) < 16 {
		return nil, fmt.Errorf("the vault key is too short")
	}
	return key, nil
}

func readKey(root string) ([]byte, error) {
	return readKeyVault(vaultPath(root))
}

func macHex(key []byte, msg string) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(msg))
	return hex.EncodeToString(m.Sum(nil))
}

func (r *Receipt) canonical() string {
	c := *r
	c.MAC = ""
	sort.Slice(c.Skills, func(i, j int) bool {
		return c.Skills[i].Name < c.Skills[j].Name
	})
	data, _ := json.Marshal(c)
	return string(data)
}

func receiptPath(root, tree string) string {
	return filepath.Join(vaultPath(root), "receipts", tree+".json")
}

// Sign validates the review file and writes a PASS receipt.
func Sign(root string, idx *Index, reviewsPath string) error {
	key, err := readKey(root)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(reviewsPath)
	if err != nil {
		return fmt.Errorf("the review results are missing")
	}
	var rev Reviews
	if err := json.Unmarshal(data, &rev); err != nil {
		return fmt.Errorf("the review results are unreadable")
	}
	if err := validateReviews(root, idx, &rev); err != nil {
		return err
	}
	report := &Report{}
	CheckOneSpec(idx, report)
	if !report.OK() {
		return mechanicalError(report)
	}
	CheckFull(root, idx, report)
	if !report.OK() {
		return mechanicalError(report)
	}
	return writeReceipt(root, idx, rev, key)
}

// mechanicalError names every finding, so a Sign refusal says which
// rules failed and what to fix.
func mechanicalError(r *Report) error {
	var parts []string
	for _, f := range r.Findings {
		where := quotePath(f.Path)
		sensitive := r.Sensitive != nil && r.Sensitive(f.Path)
		if sensitive {
			where = "{PATH}"
		}
		if f.Line > 0 {
			where = fmt.Sprintf("%s:%d", where, f.Line)
		}
		part := where + ": " + f.Rule
		if f.Fix != "" {
			if sensitive {
				part += ". fix: redacted"
			} else {
				part += ". fix: " + f.Fix
			}
		}
		parts = append(parts, part)
	}
	return errors.New(
		"mechanical checks failed; fix them before signing: " +
			strings.Join(parts, "; "))
}

func writeReceipt(root string, idx *Index, rev Reviews,
	key []byte) error {
	if strings.TrimSpace(rev.Author) == "" ||
		len(rev.Waves) == 0 || len(rev.Skills) == 0 {
		return fmt.Errorf("the review results are incomplete")
	}
	for _, s := range rev.Skills {
		if s.Verdict != "PASS" ||
			strings.TrimSpace(s.Session) == "" {
			return fmt.Errorf("the review results are incomplete")
		}
	}
	rec := Receipt{
		Tree:     TreeHash(idx),
		Verdict:  "PASS",
		Author:   rev.Author,
		Gate:     gateVersion,
		Platform: runtime.GOOS,
		Waves:    rev.Waves,
		Issues:   rev.Issues,
		Skills:   rev.Skills,
	}
	rec.MAC = macHex(key, rec.canonical())
	out, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	p := receiptPath(root, rec.Tree)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return fmt.Errorf("cannot create the receipt folder")
	}
	if err := writeAtomic(p, out); err != nil {
		return fmt.Errorf("cannot write the receipt")
	}
	return nil
}

// writeAtomic writes a temp file in the same folder, syncs it, and
// renames it into place, so a reader never sees half a receipt.
func writeAtomic(p string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(p), ".receipt-*")
	if err != nil {
		return err
	}
	stagePath := f.Name()
	defer os.Remove(stagePath)
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(stagePath, p)
}

var builderNames = map[string]bool{
	"google-standards": true, "strict-language-rules": true,
	"strict-modular-monolith": true, "misra-safety-rules": true,
	"google-benchmark": true, "ultra-low-latency": true,
}

func isReviewer(name string) bool {
	return knownSkill(name) && !builderNames[name]
}

// coreCanaries are the six canaries of gates A1A6 and A1A7.
var coreCanaries = map[string]bool{
	"spec-compliance-review": true, "code-review": true,
	"jit-tests-review": true, "lessons-review": true,
	"documentation-review": true, "adversarial-review": true,
}

// canaryNames are the fourteen A1A9 reviewers that run before the
// other 32: the six core canaries, the four added on 2026-12-15,
// spec-depth-review, and the three quality canaries (REQ-00-167).
// They run first in one review of two waves (REQ-00-061, REQ-00-062,
// REQ-00-117).
var canaryNames = map[string]bool{
	"spec-compliance-review": true, "code-review": true,
	"jit-tests-review": true, "lessons-review": true,
	"documentation-review": true, "adversarial-review": true,
	"best-practices-review": true, "reuse-before-build": true,
	"stability-review": true, "tech-debt-review": true,
	"spec-depth-review": true, "consistency-review": true,
	"unfinished-work-review": true, "worked-example-review": true,
}

// expectedWave is the wave a new record must name. Old receipts may
// omit both Tree and Wave; checkSkills accepts those.
func expectedWave(name string) string {
	if builderNames[name] {
		return "pin"
	}
	if canaryNames[name] {
		return "canary"
	}
	return "all"
}

// validateReviews checks the review results before they are signed.
// The shape check is shared with the receipt check, so an author, a
// run ID, a file, a verdict, a session, or a tree/wave field cannot be
// right in one place and wrong in the other.
func validateReviews(root string, idx *Index, rev *Reviews) error {
	if err := checkShape(rev.Author, rev.Waves, rev.Skills,
		gateVersion); err != nil {
		return err
	}
	pins, err := loadSkillPins(root)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	sessions := map[string]bool{}
	author := strings.TrimSpace(rev.Author)
	for i := range rev.Skills {
		s := &rev.Skills[i]
		sess := strings.TrimSpace(s.Session)
		seen[s.Name] = true
		want, ok := pins[s.File]
		if !ok {
			return fmt.Errorf("skill %q is not pinned", s.Name)
		}
		if s.Hash != want {
			return fmt.Errorf("skill %q is not owner-approved", s.Name)
		}
		if s.Tree != TreeHash(idx) {
			return fmt.Errorf("skill %q was reviewed on another tree",
				s.Name)
		}
		if s.Wave != expectedWave(s.Name) {
			return fmt.Errorf("skill %q is in the wrong review wave",
				s.Name)
		}
		if s.Name == "adversarial-review" && sess == author {
			return fmt.Errorf(
				"the adversarial session must differ from the author")
		}
		if isReviewer(s.Name) {
			if sess == author || sessions[sess] {
				return fmt.Errorf(
					"reviewer sessions must be distinct")
			}
			sessions[sess] = true
		}
	}
	need := requiredFor(idx)
	if err := missingSkill(need, seen); err != nil {
		return err
	}
	return refuseExtra(gateVersion, need, seen)
}
