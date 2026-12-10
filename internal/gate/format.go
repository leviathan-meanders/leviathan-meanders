// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"go/format"
)

// CheckFormat keeps Go sources gofmt-clean without a gofmt binary.
func CheckFormat(e Entry, r *Report) {
	if e.Deleted || e.TypeChanged || extOf(e.Path) != "go" {
		return
	}
	if len(e.Content) == 0 {
		return
	}
	out, err := format.Source(e.Content)
	if err != nil {
		r.Fail(e.Path, 0, "Go source does not parse",
			"fix the syntax")
		return
	}
	if !bytes.Equal(out, e.Content) {
		r.Fail(e.Path, 0, "Go source is not gofmt-clean",
			"run gofmt -w "+e.Path)
	}
}
