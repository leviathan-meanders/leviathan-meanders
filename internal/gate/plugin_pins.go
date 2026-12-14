// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	pluginPinsRel     = "plugin-pins.txt"
	pluginHookPinsRel = "plugin-hook-pins.txt"
)

func isPluginPath(p string) bool {
	return strings.HasPrefix(strings.ToLower(p),
		"plugins/claude-leviathan/")
}

func isPluginHookPath(p string) bool {
	return strings.HasPrefix(strings.ToLower(p),
		"plugins/claude-leviathan/hooks/")
}

// CheckPluginPins enforces REQ-00-091, TC-96, and TC-97 for files
// under plugins/claude-leviathan/.
func CheckPluginPins(root string, idx *Index, r *Report) {
	pluginPaths := collectPluginPaths(idx)
	pinsPath := filepath.Join(vaultPath(root), "policy", pluginPinsRel)
	pins, pinsErr := loadPinFile(pinsPath)
	if pinsErr != nil {
		if len(pluginPaths) == 0 && os.IsNotExist(pinsErr) {
			checkHookPinsMissing(root, idx, r)
			return
		}
		failPinLoad(r, "{VAULT}/policy/"+pluginPinsRel, pinsErr,
			"the Claude plugin pins are missing",
			"pin the plugin files in plugin-pins.txt")
		return
	}
	if len(pluginPaths) > 0 && len(pins) == 0 {
		r.Fail("{VAULT}/policy/"+pluginPinsRel, 0,
			"the Claude plugin pins are empty",
			"pin the plugin files in plugin-pins.txt")
		return
	}
	if !checkMissingPins(idx, r, pins,
		"a pinned Claude plugin file is missing") {
		return
	}
	if len(pluginPaths) == 0 {
		checkHookPinsMissing(root, idx, r)
		return
	}
	bodies, err := readBlobs(root, idx, pluginPaths)
	if err != nil {
		r.Fail("plugins/claude-leviathan", 0, err.Error(),
			"fix the Git tree")
		return
	}
	if !verifyPluginBlobs(pluginPaths, pins, bodies, r) {
		return
	}
	checkPluginHooks(root, idx, pluginPaths, bodies, r)
}

func loadPinFile(p string) (map[string]string, error) {
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, err
		}
		return nil, fmt.Errorf("cannot read %s", filepath.Base(p))
	}
	pins := map[string]string{}
	for i, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSuffix(raw, "\r")
		if line == "" {
			continue
		}
		hash, rel, ok := strings.Cut(line, "  ")
		if !ok || !isSkillHash(hash) || rel == "" ||
			strings.TrimSpace(rel) != rel ||
			strings.ContainsAny(rel, " \t") {
			return nil, fmt.Errorf(
				"%s:%d: malformed pin line",
				filepath.Base(p), i+1)
		}
		if _, dup := pins[rel]; dup {
			return nil, fmt.Errorf(
				"%s:%d: duplicate pin for %s",
				filepath.Base(p), i+1, rel)
		}
		pins[rel] = hash
	}
	return pins, nil
}

func collectPluginPaths(idx *Index) []string {
	var out []string
	for p := range idx.Paths {
		if isPluginPath(p) {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

func failPinLoad(r *Report, target string, err error,
	missingMsg, fix string) {
	if os.IsNotExist(err) {
		r.Fail(target, 0, missingMsg, fix)
		return
	}
	r.Fail(target, 0, err.Error(), fix)
}

func checkMissingPins(idx *Index, r *Report,
	pins map[string]string, msg string) bool {
	keys := make([]string, 0, len(pins))
	for p := range pins {
		keys = append(keys, p)
	}
	slices.Sort(keys)
	for _, p := range keys {
		if !idx.Paths[p] {
			r.Fail(p, 0, msg, "restore it")
			return false
		}
	}
	return true
}

func verifyPluginBlobs(paths []string, pins map[string]string,
	bodies map[string][]byte, r *Report) bool {
	for _, p := range paths {
		want, ok := pins[p]
		if !ok {
			r.Fail(p, 0,
				"an unpinned Claude plugin file is staged",
				"owner review, then pin in plugin-pins.txt")
			return false
		}
		if sha256Hex(bodies[p]) != want {
			r.Fail(p, 0,
				"a pinned Claude plugin file changed",
				"owner review, then re-pin")
			return false
		}
	}
	return true
}

func checkHookPinsMissing(root string, idx *Index, r *Report) {
	p := filepath.Join(vaultPath(root), "policy", pluginHookPinsRel)
	hookPins, err := loadPinFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		r.Fail("{VAULT}/policy/"+pluginHookPinsRel, 0,
			err.Error(), "fix plugin-hook-pins.txt")
		return
	}
	checkMissingPins(idx, r, hookPins,
		"a pinned Claude plugin hook is missing")
}

func checkPluginHooks(root string, idx *Index, pluginPaths []string,
	bodies map[string][]byte, r *Report) {
	var hookPaths []string
	for _, p := range pluginPaths {
		if isPluginHookPath(p) {
			hookPaths = append(hookPaths, p)
		}
	}
	p := filepath.Join(vaultPath(root), "policy", pluginHookPinsRel)
	hookPins, err := loadPinFile(p)
	if err != nil {
		if len(hookPaths) == 0 && os.IsNotExist(err) {
			return
		}
		if len(hookPaths) > 0 && os.IsNotExist(err) {
			r.Fail(hookPaths[0], 0,
				"Claude plugin hook is not owner-pinned",
				"remove the hook or pin its hash in "+
					"plugin-hook-pins.txt")
			return
		}
		r.Fail("{VAULT}/policy/"+pluginHookPinsRel, 0,
			err.Error(), "fix plugin-hook-pins.txt")
		return
	}
	if !checkMissingPins(idx, r, hookPins,
		"a pinned Claude plugin hook is missing") {
		return
	}
	for _, hp := range hookPaths {
		want, ok := hookPins[hp]
		if !ok || sha256Hex(bodies[hp]) != want {
			r.Fail(hp, 0,
				"Claude plugin hook is not owner-pinned",
				"remove the hook or pin its hash in "+
					"plugin-hook-pins.txt")
			return
		}
	}
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
