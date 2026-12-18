// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

func entryFindings(check func(Entry, *Report), path, text string) []Finding {
	var r Report
	check(Entry{Path: path, Content: []byte(text)}, &r)
	return r.Findings
}

// TC-246, REQ-00-144: an absolute drive path in code, a script, or a
// config is refused with its line; lowercase _test.go files, Markdown,
// and lookalikes pass.
func TestCheckDrivePath(t *testing.T) {
	t.Parallel()
	bad := map[string]string{
		"cmd/x/main.go":             "package x\n\nvar p = `C:\\repo\\bin`\n",
		"cmd/x/data.go":             "package x\n\nvar p = `D:\\data`\n",
		"cmd/x/dot.go":              "package x\n\nvar p = `C:\\.cache`\n",
		"cmd/x/one.go":              "package x\n\nvar p = `C:\\a\\b`\n",
		"scripts/a.sh":              "#!/usr/bin/env bash\ncd d:/data/x/\n",
		"scripts/c.sh":              "#!/usr/bin/env bash\ncd C:/work\n",
		".github/x.yml":             "a: 1\nb: E:\\\\out\\\\y\n",
		"internal/gate/y.go":        "// see Z:/tmp/ for it\n",
		"internal/gate/foo_TEST.go": "package x\n\nvar p = `D:\\data`\n",
	}
	for p, text := range bad {
		got := entryFindings(CheckDrivePath, p, text)
		if len(got) != 1 || got[0].Line < 2 && p != "internal/gate/y.go" {
			t.Errorf("%s: want one finding with its line, got %v", p, got)
		}
	}
	good := map[string]string{
		"internal/gate/a_test.go":   "var p = `C:\\repo\\bin`\n",
		"internal/gate/foo_test.go": "package x\n\nvar p = `D:\\data`\n",
		"docs/adr/x.md":             "Run C:\\Windows\\System32\\x.exe.\n",
		"cmd/x/main.go":             "s := \"jobs:\\n  x:\\n    steps:\\n\"\n",
		"cmd/x/esc.go":              "s := \"x:\\n\" + \"a:\\t\"\n",
		"scripts/b.sh":              "echo C:\necho a:b/c\n",
		"scripts/dots.sh":           "# C:/... on Windows\n",
	}
	for p, text := range good {
		if got := entryFindings(CheckDrivePath, p, text); len(got) != 0 {
			t.Errorf("%s: want no finding, got %v", p, got)
		}
	}
}

// TC-247, REQ-00-145: a fixed time.Sleep in a Go test is refused; a
// sleep that paces a loop passes, and a closure inside a loop starts a
// new search.
func TestCheckTestSleep(t *testing.T) {
	t.Parallel()
	head := "package x\n\nimport \"time\"\n\n"
	cases := []struct {
		name, body string
		lines      []int
	}{
		{"fixed", "func f() {\n\ttime.Sleep(time.Second)\n}\n", []int{6}},
		{"poll", "func f() {\n\tfor !done() {\n" +
			"\t\ttime.Sleep(time.Millisecond)\n\t}\n}\n", nil},
		{"range", "func f() {\n\tfor range 3 {\n" +
			"\t\ttime.Sleep(1)\n\t}\n}\n", nil},
		{"closure", "func f() {\n\tfor {\n\t\tgo func() {\n" +
			"\t\t\ttime.Sleep(1)\n\t\t}()\n\t}\n}\n", []int{8}},
		{"other", "func f() {\n\tclock.Sleep(1)\n}\n", nil},
	}
	for _, c := range cases {
		got := entryFindings(CheckTestSleep, "a_test.go", head+c.body)
		if len(got) != len(c.lines) {
			t.Errorf("%s: got %v, want lines %v", c.name, got, c.lines)
			continue
		}
		for i, f := range got {
			if f.Line != c.lines[i] ||
				!strings.Contains(f.Rule, "fixed sleep") {
				t.Errorf("%s: got %v, want lines %v", c.name, got,
					c.lines)
			}
		}
	}
	for p, text := range map[string]string{
		"a.go":       head + "func f() { time.Sleep(1) }\n",
		"b_test.go":  "not Go {",
		"c_test.txt": "time.Sleep(1)",
	} {
		if got := entryFindings(CheckTestSleep, p, text); len(got) != 0 {
			t.Errorf("%s: want no finding, got %v", p, got)
		}
	}
}

// TC-247, REQ-00-145: the "time" import is followed under an alias
// and a dot import; a blank import adds no name; a file that does not
// parse gets a warning, not a silent pass.
func TestCheckTestSleepImportNames(t *testing.T) {
	t.Parallel()
	body := "func f() {\n\ttm.Sleep(1)\n\tSleep(1)\n\ttime.Sleep(1)\n}\n"
	for imp, want := range map[string][]int{
		`tm "time"`: {6},
		`. "time"`:  {7},
		`_ "time"`:  nil,
	} {
		text := "package x\n\nimport " + imp + "\n\n" + body
		got := entryFindings(CheckTestSleep, "a_test.go", text)
		if len(got) != len(want) {
			t.Errorf("%s: got %v, want lines %v", imp, got, want)
			continue
		}
		for i, f := range got {
			if f.Line != want[i] {
				t.Errorf("%s: got %v, want lines %v", imp, got, want)
			}
		}
	}
	var r Report
	CheckTestSleep(Entry{Path: "b_test.go", Content: []byte("not Go {")},
		&r)
	if len(r.Findings) != 0 || len(r.Warnings) != 1 ||
		!strings.Contains(r.Warnings[0].Rule, "does not parse") {
		t.Errorf("a parse error must warn: %v %v", r.Findings, r.Warnings)
	}
}
