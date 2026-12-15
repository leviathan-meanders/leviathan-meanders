// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// shardRuns reads every -run pattern the fake shards logged, one
// RUN_LOG.* file per shard, so two shards never share a file.
func shardRuns(t *testing.T, dir string) []string {
	t.Helper()
	logs, err := filepath.Glob(filepath.Join(dir, "run.log.*"))
	if err != nil {
		t.Fatal(err)
	}
	var runs []string
	for _, l := range logs {
		raw, err := os.ReadFile(l)
		if err != nil {
			t.Fatal(err)
		}
		runs = append(runs, strings.Fields(string(raw))...)
	}
	return runs
}
