// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// TC-21, E-69: the lint marker is refused anywhere in a line, not only
// right after the comment sign, with its next-line, begin, and end
// forms. A longer word that only starts the same way is not a marker.
func TestLintMarkerAnywhereInALine(t *testing.T) {
	word := cat("NO", "LINT")
	blocked := map[string]string{
		"engine_cuda/k.cu":  "x(); /* ok " + word + " */\n",
		"engine_cuda/a.cu":  "int x; // reason " + word + "(bugprone-x)\n",
		"engine_cuda/b.cu":  "// see " + word + "NEXTLINE(x)\nint y;\n",
		"engine_cuda/c.cu":  "/* a " + word + "BEGIN */\nint z;\n",
		"engine_cuda/d.cu":  "/* a " + word + "END */\n",
		"scripts/x.sh":      "echo hi # " + strings.ToLower(word) + "\n",
		"internal/x/x.go":   "package x // why: " + strings.ToLower(word) + "\n",
		"ui/src/app/a.ts":   "const a = 1; // " + word + "\n",
		"engine_rust/a.rs":  "fn a() {} // x " + word + "\n",
		"wp-plugin/a.php":   "<?php // x " + word + "\n",
		"engine_cuda/e.cu":  "int q; // " + word + "\n",
		"engine_cuda/f.cuh": "int r; /* " + word + " */\n",
		"engine_cuda/h.cu":  "int x; // x" + word + "\n",
		"engine_cuda/i.cu":  "int x; //_" + word + "\n",
		"engine_cuda/j.cu":  "int x; /* a" + word + "NEXTLINE */\n",
		"engine_cuda/l.cu":  "int x; // 1" + word + "(x)\n",
	}
	for path, body := range blocked {
		if r := checkSup(path, body); r.OK() {
			t.Errorf("%s must be blocked: %q", path, body)
		}
	}
	passes := map[string]string{
		".golangci.yml": "linters:\n  enable:\n    - " +
			strings.ToLower(word) + "lint\n",
		"engine_cuda/g.cu": "int x_" + strings.ToLower(word) + " = 0;\n",
		"engine_cuda/m.cu": "int " + word + "S = 0;\n",
		"engine_cuda/n.cu": "int x" + word + "LINT = 0;\n",
	}
	for path, body := range passes {
		if r := checkSup(path, body); !r.OK() {
			t.Errorf("%s must pass: %+v", path, r.Findings)
		}
	}
}

// TC-60, E-70: Windows reads environment names in any case, so a
// lower-case git_dir or git_config_count must not reach git either.
func TestSafeEnvDropsNamesInAnyCase(t *testing.T) {
	t.Setenv("git_dir", "elsewhere")
	t.Setenv("Git_Work_Tree", "elsewhere")
	t.Setenv("git_config_count", "1")
	t.Setenv("LM_KEPT_BY_SAFE_ENV", "yes")
	kept := false
	for _, kv := range safeEnv() {
		name, _, _ := strings.Cut(kv, "=")
		upper := strings.ToUpper(name)
		if upper == "GIT_DIR" || upper == "GIT_WORK_TREE" ||
			strings.HasPrefix(upper, "GIT_CONFIG_") {
			t.Errorf("%q was kept", kv)
		}
		kept = kept || kv == "LM_KEPT_BY_SAFE_ENV=yes"
	}
	if !kept {
		t.Error("an unrelated variable was dropped")
	}
}

// TC-60: git must not take its config, helper programs, attributes,
// or templates from the caller, in any letter case.
func TestSafeEnvDropsGitPrograms(t *testing.T) {
	bad := []string{"GIT_CONFIG", "git_exec_path", "GIT_ATTR_SOURCE",
		"Git_Template_Dir", "GIT_EXTERNAL_DIFF", "GIT_GRAFT_FILE"}
	for _, n := range bad {
		t.Setenv(n, "elsewhere")
	}
	for _, kv := range safeEnv() {
		name, _, _ := strings.Cut(kv, "=")
		for _, n := range bad {
			if strings.EqualFold(name, n) {
				t.Errorf("%q was kept", kv)
			}
		}
	}
}
