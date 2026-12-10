// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"fmt"
	"testing"
)

func BenchmarkDenyMatcher200x50MB(b *testing.B) {
	m := benchMatcher(b, 200)
	unit := []byte("clean prose without any private name. ")
	body := bytes.Repeat(unit, (50*1000*1000)/len(unit))
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if m.find(body) >= 0 {
			b.Fatal("unexpected match")
		}
	}
}

func BenchmarkDenyMatcherSizes(b *testing.B) {
	for _, mb := range []int{12, 25, 50, 100} {
		b.Run(fmt.Sprintf("%dMB", mb), func(b *testing.B) {
			m := benchMatcher(b, 200)
			unit := []byte("clean prose without any private name. ")
			size := (mb * 1000 * 1000) / len(unit)
			body := bytes.Repeat(unit, size)
			b.SetBytes(int64(len(body)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if m.find(body) >= 0 {
					b.Fatal("unexpected match")
				}
			}
		})
	}
}

func TestDenyMatcherLargeBody(t *testing.T) {
	m := benchMatcher(t, 200)
	unit := []byte("clean prose. ")
	body := bytes.Repeat(unit, (5*1000*1000)/len(unit))
	if m.find(body) >= 0 {
		t.Fatal("unexpected match in clean prose")
	}
	body = append(body, []byte(" needle-199.example ")...)
	if m.find(body) < 0 {
		t.Fatal("the 200-name matcher missed a real name")
	}
}

func benchMatcher(tb testing.TB, n int) *denyMatcher {
	tb.Helper()
	needles := make([]string, n)
	for i := range needles {
		needles[i] = fmt.Sprintf("needle-%03d.example", i)
	}
	m, err := newDenyMatcher(needles)
	if err != nil {
		tb.Fatal(err)
	}
	return m
}
