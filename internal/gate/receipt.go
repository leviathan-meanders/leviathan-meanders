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
	"slices"
	"sort"
	"strings"
)

const gateVersion = "A1A3"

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

func readKey(root string) ([]byte, error) {
	p := filepath.Join(vaultPath(root), "policy", "gate.key")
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
	if len(rev.Waves) == 0 {
		return fmt.Errorf("the review run IDs are required")
	}
	report := &Report{}
	CheckOneSpec(idx, report)
	if !report.OK() {
		return fmt.Errorf(
			"mechanical checks failed; fix them before signing")
	}
	CheckFull(root, idx, report)
	if !report.OK() {
		return fmt.Errorf(
			"mechanical checks failed; fix them before signing")
	}
	return writeReceipt(root, idx, rev, key)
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
	tmp := f.Name()
	defer os.Remove(tmp)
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
	return os.Rename(tmp, p)
}

var builderNames = map[string]bool{
	"google-standards": true, "strict-language-rules": true,
	"strict-modular-monolith": true, "misra-safety-rules": true,
	"google-benchmark": true, "ultra-low-latency": true,
}

func isReviewer(name string) bool {
	return knownSkill(name) && !builderNames[name]
}

func validateReviews(root string, idx *Index, rev *Reviews) error {
	if strings.TrimSpace(rev.Author) == "" {
		return fmt.Errorf("the author session is required")
	}
	pins, err := loadSkillPins(root)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	sessions := map[string]bool{}
	for i := range rev.Skills {
		s := &rev.Skills[i]
		if !knownSkill(s.Name) {
			return fmt.Errorf("unknown skill %q", s.Name)
		}
		if seen[s.Name] {
			return fmt.Errorf("duplicate skill %q", s.Name)
		}
		seen[s.Name] = true
		if s.File != skillFile(s.Name) {
			return fmt.Errorf("skill %q has the wrong file", s.Name)
		}
		if s.Verdict != "PASS" {
			return fmt.Errorf("skill %q did not pass", s.Name)
		}
		if strings.TrimSpace(s.Session) == "" {
			return fmt.Errorf("skill %q has no session", s.Name)
		}
		want, ok := pins[s.File]
		if !ok {
			return fmt.Errorf("skill %q is not pinned", s.Name)
		}
		if s.Hash != want {
			return fmt.Errorf("skill %q is not owner-approved", s.Name)
		}
		if s.Name == "adversarial-review" &&
			s.Session == rev.Author {
			return fmt.Errorf(
				"the adversarial session must differ from the author")
		}
		if isReviewer(s.Name) {
			if s.Session == rev.Author || sessions[s.Session] {
				return fmt.Errorf(
					"reviewer sessions must be distinct")
			}
			sessions[s.Session] = true
		}
	}
	return missingSkill(requiredFor(idx), seen)
}

func loadSkillPins(root string) (map[string]string, error) {
	p := filepath.Join(vaultPath(root), "policy", "skill-pins.txt")
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("the skill pins are missing")
	}
	pins := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 {
			pins[f[1]] = f[0]
		}
	}
	if len(pins) == 0 {
		return nil, fmt.Errorf("the skill pins are empty")
	}
	return pins, nil
}

// Verify checks the receipt for the given tree.
func Verify(root string, idx *Index) error {
	return verifyGate(root, idx, gateVersion, requiredFor(idx))
}

// verifyGate checks the receipt for the tree against one gate version
// and the skills that version needs.
func verifyGate(root string, idx *Index, gate string,
	need map[string]string) error {
	key, err := readKey(root)
	if err != nil {
		return err
	}
	tree := TreeHash(idx)
	data, err := os.ReadFile(receiptPath(root, tree))
	if err != nil {
		return fmt.Errorf("no review receipt for this tree")
	}
	var rec Receipt
	if err := json.Unmarshal(data, &rec); err != nil {
		return fmt.Errorf("the review receipt is unreadable")
	}
	want := macHex(key, rec.canonical())
	if rec.Tree != tree || rec.Verdict != "PASS" ||
		!hmac.Equal([]byte(want), []byte(rec.MAC)) {
		return fmt.Errorf("the review receipt is invalid")
	}
	if rec.Gate != gate {
		return errStale
	}
	return checkSkills(root, idx, &rec, need)
}

// checkSkills checks every skill record of a valid receipt against
// the pinned skill files, then checks that no needed skill is missing.
func checkSkills(root string, idx *Index, rec *Receipt,
	need map[string]string) error {
	pins, err := loadSkillPins(root)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	paths := make([]string, 0, len(rec.Skills))
	for _, s := range rec.Skills {
		if knownSkill(s.Name) && !slices.Contains(paths,
			skillFile(s.Name)) {
			paths = append(paths, skillFile(s.Name))
		}
	}
	bodies, err := readBlobs(root, idx, paths)
	if err != nil {
		return fmt.Errorf("the review receipt is incomplete")
	}
	for _, s := range rec.Skills {
		if !knownSkill(s.Name) || s.Verdict != "PASS" ||
			s.Session == "" || s.File != skillFile(s.Name) {
			return fmt.Errorf("the review receipt is invalid")
		}
		if s.Name == "adversarial-review" &&
			s.Session == rec.Author {
			return fmt.Errorf("the review receipt is invalid")
		}
		body, ok := bodies[s.File]
		if !ok {
			return fmt.Errorf("the review receipt is incomplete")
		}
		sum := sha256.Sum256(body)
		h := hex.EncodeToString(sum[:])
		if s.Hash != h || !pinApproved(pins, idx, s.File, h) {
			return fmt.Errorf("skill %q is not owner-approved for "+
				"this commit", s.Name)
		}
		seen[s.Name] = true
	}
	if err := missingSkill(need, seen); err != nil {
		return fmt.Errorf("the review receipt is incomplete: %v", err)
	}
	return nil
}
