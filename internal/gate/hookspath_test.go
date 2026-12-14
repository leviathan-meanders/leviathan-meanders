// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// Tests for the hook folder rule (REQ-00-125). The setting is built
// with cat, so this file never names it whole and passes its own rule.

// hpCase is one file for the rule: where it lives, what it holds, and
// the line the rule must name (0 when the file must pass).
type hpCase struct {
	name, path, body string
	line             int
}

// hpForms returns the setting in plain, lower, upper, and mixed case.
func hpForms() (string, string, string, string) {
	hp := cat("core.hooks", "Path")
	return hp, strings.ToLower(hp), strings.ToUpper(hp),
		cat("Core.", "HooksPath")
}

// hpSetCases are files that set the setting through git config.
func hpSetCases() []hpCase {
	hp, low, up, mixed := hpForms()
	return []hpCase{
		{"config", "a.sh", "git config " + hp + " /dev/null\n", 1},
		{"local", "a.sh", "git config --local " + low + " x\n", 1},
		{"global", "a.sh", "git config --global " + up + " x\n", 1},
		{"system", "a.sh", "git config --system " + mixed + " x\n", 1},
		{"worktree", "a.sh", "echo\ngit config --worktree " + hp +
			" x\n", 2},
		{"set", "a.sh", "git config set " + hp + " x\n", 1},
		{"add", "a.sh", "git config --add " + hp + " x\n", 1},
		{"file", "a.sh", "git config --file .git/config " + hp +
			" x\n", 1},
		{"after a read", "a.sh", "git config --get user.name && " +
			"git config " + hp + " x\n", 1},
		{"two config same seg", "a.sh",
			`x="config --get" git config ` + hp + " y\n", 1},
		{"empty double quote", "a.sh", "git config " + hp + ` ""` + "\n",
			1},
		{"empty single quote", "a.sh",
			"git config set " + hp + " ''\n", 1},
		{"empty multi quote", "a.sh", "git config " + hp + ` """"` + "\n",
			1},
		{"empty escaped quote", "a.sh",
			`git config ` + hp + ` \"\"` + "\n", 1},
		{"empty go arg", "x.go", `exec.Command("git", "config", "` + hp +
			`", "")` + "\n", 1},
		{"blank space quote", "a.sh",
			"git config " + hp + ` " "` + "\n", 1},
		{"blank go arg", "x.go", `exec.Command("git", "config", "` + hp +
			`", " ")` + "\n", 1},
	}
}

// hpWriteBypassCases are write-mode bypasses and bare/comment forms.
func hpWriteBypassCases() []hpCase {
	hp, _, _, _ := hpForms()
	return []hpCase{
		{"bare without get", "a.sh",
			`v="$(git config ` + hp + `)"` + "\n", 1},
		{"backslash wrap", "a.sh",
			"git config " + hp + " \\\n  /dev/null\n", 1},
		{"subshell without config", "a.sh",
			"git config --get $(echo " + hp + ")\n", 1},
		{"comment get", "a.sh",
			"git config --comment get " + hp + " /dev/null\n", 1},
		{"set comment get", "a.sh",
			"git config set --comment get " + hp + " /dev/null\n", 1},
		{"go comment get", "x.go", `exec.Command("git", "config", ` +
			`"--comment", "get", "` + hp + `", "/dev/null")` + "\n", 1},
		{"comment multi word", "a.sh",
			`git config --comment "a --get" ` + hp +
				" /dev/null\n", 1},
		{"comment config get", "a.sh",
			`git config --comment "config --get" ` + hp +
				" /dev/null\n", 1},
		{"file get", "a.sh",
			"git config --file get " + hp + " /dev/null\n", 1},
		{"get add", "a.sh",
			"git config --get --add " + hp + " /dev/null\n", 1},
		{"quoted pieces", "a.sh", cat("git config core.", "hooks",
			`"Path"`, " x\n"), 1},
		{"go arguments", "x.go", `runGit(t, dir, "config", "` + hp +
			`", "hooks")` + "\n", 1},
		{"go multiline", "x.go", "runGit(t, dir, \"config\", \"" +
			hp + "\",\n    \"hooks\")\n", 1},
		{"subshell read", "a.sh",
			"x=$(git config --get user.name) git config " + hp + " x\n", 1},
		{"nested go read", "x.go", `a(git("config", "--get", "a"), ` +
			`git("config", "` + hp + `", "x"))` + "\n", 1},
		{"named in a variable", "a.sh", "K=" + hp +
			"\ngit config \"$K\" x\n", 1},
		{"named in a comment", "a.sh", "# never set " + hp + "\n", 1},
		{"text file", "notes.txt", "set " + hp + " here\n", 1},
		{"owner path case", "Scripts/hooks/install.sh",
			"git config " + hp + " x\n", 1},
		{"not a rule doc", "docs/AGENTS.md",
			"git config " + hp + " x\n", 1},
	}
}

// hpQuotedFlagCases test quoted value flags, subshells, and --.
func hpQuotedFlagCases() []hpCase {
	hp, _, _, _ := hpForms()
	return []hpCase{
		{"comment sep", "a.sh",
			`git config --comment "x;config --get" ` + hp +
				" /dev/null\n", 1},
		{"go comment paren", "x.go", `exec.Command("git", "config", ` +
			`"--comment", "x)config --get", "` + hp + `", "/dev/null")` +
			"\n", 1},
		{"comment subshell", "a.sh",
			`git config --comment "$(echo)config --get" ` + hp +
				" /dev/null\n", 1},
		{"go comment open sub", "x.go", `exec.Command("git", ` +
			`"config", "--comment", "$(config --get", "` + hp +
			`", "/dev/null")` + "\n", 1},
		{"file config get", "a.sh",
			`git config --file "config --get" ` + hp + " /dev/null\n",
			1},
		{"file eq config get", "a.sh",
			`git config --file="config --get" ` + hp + " /dev/null\n",
			1},
		{"go file config get", "x.go", `exec.Command("git", ` +
			`"config", "--file", "config --get", "` + hp +
			`", "/dev/null")` + "\n", 1},
		{"go backtick config get", "x.go", `exec.Command("git", ` +
			`"config", "--file", ` + "`config --get`" + `, "` + hp +
			`", "/dev/null")` + "\n", 1},
		{"file sep config get", "a.sh",
			`git config --file "x;config --get" ` + hp +
				" /dev/null\n", 1},
		{"get trailing file", "a.sh",
			"git config --get --file " + hp + " /dev/null\n", 1},
		{"get dashdash add", "a.sh",
			"git config --get -- --add " + hp + " /dev/null\n", 1},
	}
}

// hpEnvCases are files that set the setting through -c, --config-env,
// or the GIT_CONFIG variables.
func hpEnvCases() []hpCase {
	hp, _, up, _ := hpForms()
	return []hpCase{
		{"dash c", "a.sh", "git -c " + hp + "=/dev/null commit\n", 1},
		{"dash c quoted", "a.sh", "git -c \"" + up + "=x\" commit\n", 1},
		{"dash c go", "x.go", `exec.Command("git", "-c", "` + hp +
			`=x", "commit")` + "\n", 1},
		{"config env", "a.sh", "git --config-env=" + hp +
			"=HP commit\n", 1},
		{"config env split", "a.sh", "git --config-env " + hp +
			"=HP commit\n", 1},
		{"env key", "a.sh", "export GIT_CONFIG_COUNT=1 " +
			"GIT_CONFIG_KEY_0=" + hp + " GIT_CONFIG_VALUE_0=x\n", 1},
		{"env key yaml", ".github/workflows/x.yml",
			"env:\n  GIT_CONFIG_KEY_0: " + hp + "\n", 2},
		{"env key setenv", "x.go", `os.Setenv("GIT_CONFIG_KEY_3", "` +
			hp + `")` + "\n", 1},
		{"parameters", "a.sh", "export GIT_CONFIG_PARAMETERS=\"'" + hp +
			"'='/dev/null'\"\n", 1},
		{"parameters yaml", "x.yml", "GIT_CONFIG_PARAMETERS: \"'" + up +
			"'='x'\"\n", 1},
	}
}

// hpFileCases are config files with a [core] section, and Markdown
// that shows a set.
func hpFileCases() []hpCase {
	hp, _, _, _ := hpForms()
	return []hpCase{
		{"gitconfig", ".gitconfig", "[core]\n\thooksPath = /dev/null\n",
			2},
		{"include upper", "config/git.ini", "[user]\n\tname = t\n" +
			"[CORE]\n\tautocrlf = false\n\tHooksPath=x\n", 5},
		{"bare key", "x.conf", "[core]\n  hookspath\n", 2},
		{"same line", "inc/x.gitconfig", "[core] hooksPath = x\n", 1},
		{"md config", "docs/a.md", "Run `git config " + hp +
			" .githooks`.\n", 1},
		{"md dash c", "docs/b.md", "Text.\n\n    git -c " + hp +
			"=x commit\n", 3},
		{"md section", "docs/c.md", "```ini\n[core]\n  hooksPath = x\n" +
			"```\n", 3},
		{"continued key", ".gitconfig",
			"[core]\n  hooksPath \\\n  = /dev/null\n", 2},
		{"split key wrap", ".gitconfig",
			"[core]\n  hooks\\\nPath = /dev/null\n", 2},
	}
}

// hpGoodCases are files that only read, list, or unset the setting,
// name it in Markdown prose, or are allowed to set it.
func hpGoodCases() []hpCase {
	hp, _, up, _ := hpForms()
	set := "git config " + hp + " x\n"
	return []hpCase{
		{"get", "a.sh", "v=$(git config --get " + hp + ")\n", 0},
		{"get file", "a.sh",
			"git config --get --file .git/config " + hp + "\n", 0},
		{"get file eq", "a.sh",
			"git config --file=.git/config --get " + hp + "\n", 0},
		{"get file named config", "a.sh",
			"git config --get --file config " + hp + "\n", 0},
		{"get end flags", "a.sh",
			"git config --get -- " + hp + "\n", 0},
		{"get all", "a.sh", "git config --get-all " + up + "\n", 0},
		{"new get", "a.sh", "git config get " + hp + "\n", 0},
		{"unset", "a.sh", "git config --global --unset " + hp + "\n", 0},
		{"unset all", "a.sh", "git config --unset-all " + hp +
			" 2>/dev/null || true\n", 0},
		{"new unset", "a.sh", "git config unset --local " + hp + "\n", 0},
		{"unset value", "a.sh", "git config --unset " + hp +
			" .githooks\n", 0},
		{"get value", "a.sh", "git config --get " + hp + " x\n", 0},
		{"test", "a.sh", "[ -z \"$(git config --get " + hp +
			")\" ] || exit 1\n", 0},
		{"read then", "a.sh", "git config --get " + hp + "; echo ok\n", 0},
		{"go read", "x.go", `out := git("config", "--get", "` + hp +
			`")` + "\n", 0},
		{"owner", hooksPathOwner, set, 0},
		{"agents", "AGENTS.md", set, 0},
		{"claude", "CLAUDE.md", set, 0},
		{"gemini", "GEMINI.md", set, 0},
		{"spec", "specs/00-gates.md", set, 0},
		{"skill", ".opencode/skills/x/SKILL.md", set, 0},
		{"plan", "docs/spec-rewrite-plan.md", set, 0},
		{"md prose", "docs/a.md", "Lefthook needs `" + hp +
			"` unset. If a clone points " + hp + " at `.githooks`, " +
			"run the install.\n", 0},
		{"md read", "docs/a.md", "Check `git config --get " + hp +
			"`.\n", 0},
		{"other section", "x.ini", "[core]\n\tautocrlf = false\n" +
			"[hooks]\n\thooksPath = x\n", 0},
		{"core subsection", "x.ini", "[core \"x\"]\n\thooksPath = x\n", 0},
		{"comments", "x.ini", "[core]\n# hooksPath = x\n; hooksPath\n", 0},
		{"longer key", "x.ini", "[core]\n\thooksPathx = 1\n", 0},
		{"other key", "a.sh", "git config core.autocrlf false\n", 0},
		{"other env", "a.sh", "git --config-env=core.editor=ED commit\n",
			0},
	}
}

// runHPCases checks every case against CheckHooksPath by name.
func runHPCases(t *testing.T, cases []hpCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := &Report{}
			CheckHooksPath(Entry{Path: c.path, Content: []byte(c.body)}, r)
			if c.line == 0 {
				if !r.OK() {
					t.Fatalf("%s must pass: %+v", c.path, r.Findings)
				}
				return
			}
			if len(r.Findings) != 1 || r.Findings[0].Rule != hooksPathMsg ||
				r.Findings[0].Line != c.line ||
				r.Findings[0].Path != c.path {
				t.Fatalf("%s %q: want one finding on line %d, got %+v",
					c.path, c.body, c.line, r.Findings)
			}
		})
	}
}

// TC-198, E-124: every way Git reads the setting is refused.
func TestHooksPathSetForms(t *testing.T) {
	runHPCases(t, hpSetCases())
	runHPCases(t, hpWriteBypassCases())
	runHPCases(t, hpQuotedFlagCases())
}

// TC-198, E-124: -c, --config-env, and the GIT_CONFIG variables. Each
// form also runs as Markdown, where only a sure set is refused, so the
// form is shown to be read as a set and not only as a named key.
func TestHooksPathEnvForms(t *testing.T) {
	cases := hpEnvCases()
	for _, c := range hpEnvCases() {
		cases = append(cases, hpCase{"md " + c.name, "docs/env.md",
			c.body, c.line})
	}
	runHPCases(t, cases)
}

// TC-198, E-124: a [core] section in any config or include file, and
// a set shown in Markdown.
func TestHooksPathFileForms(t *testing.T) {
	runHPCases(t, hpFileCases())
}

// TC-199, E-125: reads, unsets, prose, the install script, and the rule
// documents pass.
func TestHooksPathAllowed(t *testing.T) {
	runHPCases(t, hpGoodCases())
}

// TC-198: the rule runs on every staged text file.
func TestHooksPathInCheckEntry(t *testing.T) {
	hp, _, _, _ := hpForms()
	body := "#!/usr/bin/env bash\n# SPDX-License-Identifier: " +
		"Apache-2.0\ngit config " + hp + " x\n"
	r := &Report{}
	checkEntry(Entry{Path: "scripts/x.sh", Content: []byte(body)}, nil, r)
	for _, f := range r.Findings {
		if f.Rule == hooksPathMsg && f.Line == 3 {
			return
		}
	}
	t.Fatalf("checkEntry must run the rule: %+v", r.Findings)
}

// The fixed text names the setting the way Git spells it.
func TestHooksPathText(t *testing.T) {
	hp, low, _, _ := hpForms()
	if hooksPathKey != low || !strings.HasSuffix(hooksPathMsg, hp) ||
		hooksPathOwner != "scripts/hooks/install.sh" {
		t.Fatalf("bad text: %q %q %q", hooksPathKey, hooksPathMsg,
			hooksPathOwner)
	}
}
