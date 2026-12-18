// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const signed = "\n\nSigned-off-by: A Person <a@example.invalid>\n"

// TC-249, REQ-00-147: a Conventional Commits subject of at most 72
// characters with a sign-off passes; anything else is refused with a
// plain reason.
func TestCheckCommitMessage(t *testing.T) {
	t.Parallel()
	good := []string{
		"fix(gate): name Git timeouts" + signed,
		"feat!: drop the old receipt\n# a comment" + signed,
		"docs: " + strings.Repeat("é", 66) + signed,
		"\n\nci(heavy/x): pin osv" + signed + "# trailing comment\n",
		"fix: crlf\r\n" + strings.ReplaceAll(signed, "\n", "\r\n"),
	}
	for _, m := range good {
		if err := CheckCommitMessage(m); err != nil {
			t.Errorf("%q: want pass, got %v", m, err)
		}
	}
	bad := map[string]string{
		"":                                          "empty",
		"# only a comment\n":                        "empty",
		"#Update stuff\n\nfix: x" + signed:          "starts with #",
		"\n# a comment\nfix: x" + signed:            "starts with #",
		"Update files" + signed:                     "Conventional",
		"fix:no space" + signed:                     "Conventional",
		"Fix(Gate): caps" + signed:                  "Conventional",
		"fix(): x" + signed:                         "Conventional",
		"feat: " + strings.Repeat("x", 67) + signed: "73 characters",
		"fix: x\n":                                  "Signed-off-by",
		"fix: x\n\nSigned-off-by: nobody\n":         "Signed-off-by",
		"fix: x\n\n# Signed-off-by: A <a@b>\n":      "Signed-off-by",
	}
	for m, want := range bad {
		err := CheckCommitMessage(m)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: want an error naming %q, got %v", m, want, err)
		}
	}
}

func TestCheckCommitMessageFile(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "MSG")
	if err := os.WriteFile(p, []byte("fix: x"+signed), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CheckCommitMessageFile(p); err != nil {
		t.Errorf("a good file must pass: %v", err)
	}
	if err := CheckCommitMessageFile(p + ".gone"); err == nil {
		t.Error("a missing file must be refused")
	}
}
