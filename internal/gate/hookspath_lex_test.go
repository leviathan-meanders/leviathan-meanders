// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

// Tests for quote-aware hookspath lexing, shell line folding, and
// comment-safe section continuations (REQ-00-125, E-124, E-125).

// TestHooksPathLexerMutants targets hpValidReadFlags, hpLexer, and
// shell odd-backslash line continuations in CheckHooksPath.
func TestHooksPathLexerMutants(t *testing.T) {
	hp, _, _, _ := hpForms()
	runHPCases(t, []hpCase{
		{"dashdash no read", "a.sh",
			"git config -- " + hp + " /dev/null\n", 1},
		{"get split quote", "a.sh",
			cat(`git config --get core.hooks`, `"Path"`,
				" /dev/null\n"), 1},
		{"escaped quote comment", "a.sh",
			`git config --comment "a\";config --get" ` + hp +
				" /dev/null\n", 1},
		{"single quote comment", "a.sh",
			"git config --comment 'x;config --get' " + hp +
				" /dev/null\n", 1},
		{"get subshell arg", "a.sh",
			"git config --get $(echo x) " + hp + "\n", 1},
		{"unmatched close paren", "a.sh",
			"foo) git config " + hp + " /dev/null\n", 1},
		{"unmatched paren flags", "a.sh",
			"config --get --file) config " + hp + " /dev/null\n", 1},
		{"unclosed quote value", "a.sh",
			"git config --get --file \"" + hp + "\n", 1},
		{"shell wrap config", "a.sh",
			cat("git config core.\\\nhooks", "Path /dev/null\n"), 1},
		{"three line shell wrap", "a.sh",
			cat("git config core.\\\nhooks\\\n", "Path /dev/null\n"), 1},
		{"even bs shell", "a.sh",
			"echo a\\\\\ngit config " + hp + " /dev/null\n", 2},
		{"shell wrap dash c", "a.sh",
			cat("git -c core.\\\nhooks", "Path=/dev/null commit\n"), 1},
		{"shell wrap env", "a.sh",
			cat("GIT_CONFIG_KEY_0=core.\\\nhooks", "Path\n"), 1},
		{"comment backslash line", "a.sh",
			"# ignore \\\ngit config " + hp + " /dev/null\n", 2},
		{"indented comment bs", "a.sh",
			"  # ignore \\\ngit config " + hp + " /dev/null\n", 2},
		{"single quoted key read", "a.sh",
			"git config --get '" + hp + "'\n", 0},
		{"escaped flag read", "a.sh",
			"git config --\\get " + hp + "\n", 0},
		{"multiline get read", "a.sh",
			"git config --get \\\n  " + hp + "\n", 0},
	})
}

// TestHooksPathSectionContinuations covers even backslashes, comment
// non-continuations, value continuations, 3-line wraps, and chained
// section headers in hooksPathSection.
func TestHooksPathSectionContinuations(t *testing.T) {
	runHPCases(t, []hpCase{
		{"even backslash", ".gitconfig",
			"[core]\n  autocrlf = false\\\\\n" +
				"  hooksPath = /dev/null\n", 3},
		{"hash comment bs", ".gitconfig",
			"[core]\n  # note \\\n  hooksPath = /dev/null\n", 3},
		{"semi comment bs", ".gitconfig",
			"[core]\n  ; note \\\n  hooksPath = /dev/null\n", 3},
		{"header inline comment bs", ".gitconfig",
			"[core] # \\\n  hooksPath = /dev/null\n", 2},
		{"value inline comment bs", ".gitconfig",
			"[core]\n  autocrlf = false # note \\\n" +
				"  hooksPath = /dev/null\n", 3},
		{"quoted bs then comment bs", ".gitconfig",
			"[core]\n  x = \"a \\\\\\\\\" # note \\\n" +
				"  hooksPath = /dev/null\n", 3},
		{"user even bs before core", ".gitconfig",
			"[user]\n  name = a\\\\\n[core]\n" +
				"  hooksPath = /dev/null\n", 4},
		{"chained other core", ".gitconfig",
			"[other][core]\n  hooksPath = /dev/null\n", 2},
		{"chained inline", ".gitconfig",
			"[other][core] hooksPath = /dev/null\n", 1},
		{"subsection bracket chained", ".gitconfig",
			"[core \"a]b\"][core] hooksPath = /dev/null\n", 1},
		{"three line wrap", ".gitconfig",
			"[core]\n  hooks\\\npa\\\nth = /dev/null\n", 2},
		{"value continuation skips key", ".gitconfig",
			"[core]\n  x = \\\n  hooksPath = x\n", 0},
		{"chained core then other", ".gitconfig",
			"[core][other]\n  hooksPath = /dev/null\n", 0},
	})
}

// TestHooksPathSectionQuotes covers quoted comment chars and valid
// backslash-continued multi-line double-quoted values.
func TestHooksPathSectionQuotes(t *testing.T) {
	runHPCases(t, []hpCase{
		{"quoted hash bs wrap", ".gitconfig",
			"[core]\n  x = \"a # b\" \\\n  hooksPath = /dev/null\n", 0},
		{"escaped quote hash bs", ".gitconfig",
			"[core]\n  x = \"a \\\" # b\" \\\n  hooksPath = /dev/null\n",
			0},
		{"multiline quoted hash bs", ".gitconfig",
			"[core]\n  x = \"a\\\n# [other]\\\n\"\n" +
				"  hooksPath = /dev/null\n", 5},
		{"multiline quoted close other", ".gitconfig",
			"[core]\n  x = \"a\\\n# \"\\\n[other]\\\n\"\n" +
				"  hooksPath = /dev/null\n", 6},
		{"md stray quote before core", "docs/d.md",
			"She said \"hi.\n\n```ini\n[core]\n  hooksPath = x\n```\n",
			5},
	})
}

// TestHooksPathMultiMatchAndModes covers Markdown !l.md, same-line
// multi-match read-then-set, odd 3-backslash wraps, and list modes.
func TestHooksPathMultiMatchAndModes(t *testing.T) {
	hp, _, _, _ := hpForms()
	runHPCases(t, []hpCase{
		{"md config before backtick read", "docs/a.md",
			"The config `git config --get " + hp + "`.\n", 0},
		{"after hookspath read", "a.sh",
			"git config --get " + hp + " && git config " + hp +
				" x\n", 1},
		{"three bs wrap", "a.sh",
			"echo a \\\\\\\n  git config " + hp +
				" /dev/null\n", 1},
		{"list mode", "a.sh", "git config --list " + hp + "\n", 0},
		{"short list mode", "a.sh", "git config -l " + hp + "\n", 0},
		{"new list mode", "a.sh", "git config list " + hp + "\n", 0},
		{"shell backtick get", "a.sh",
			"git config `get` " + hp + " /dev/null\n", 1},
		{"yaml backtick get", ".github/workflows/x.yml",
			"run: git config `get` " + hp + " /dev/null\n", 1},
		{"shell backtick before config", "a.sh",
			"v=`git config --get " + hp + "`\n", 0},
		{"go backtick get read", "x.go",
			`exec.Command("git", "config", ` + "`--get`" + `, "` + hp +
				`")` + "\n", 0},
		{"shell get before backtick", "a.sh",
			"git config --get `echo` " + hp + "\n", 1},
		{"shell backtick config get", "a.sh",
			"git config `echo` config --get " + hp + "\n", 1},
	})
}
