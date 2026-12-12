//go:build linux

package main

import (
	"bytes"
	"testing"
)

func TestMA1847CoverBoundaries(t *testing.T) {
	full := []byte("0123456789abCDEFGHIJKLMN")
	absent := bytes.Repeat([]byte{0xff}, 48)
	repeats := bytes.Repeat([]byte("struct fields and declaration\n"), 72)
	for _, c := range []struct {
		name    string
		ctx     []byte
		records [][]byte
		passed  bool
		left    int
	}{
		{"all-in-one", full, [][]byte{full}, true, 0},
		{"joint", full, [][]byte{full[:12], full[12:]}, true, len(full)},
		{"wrong-joint", full, [][]byte{full[:10], full[12:]}, false, len(full)},
		{"absent", append(bytes.Clone(full), absent...), [][]byte{full, full}, false, 48},
		{"repeated", repeats, [][]byte{repeats, repeats, repeats, repeats}, true, 0},
		{"empty", nil, [][]byte{full}, true, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := newCtxCover(c.ctx)
			parallelFor(len(c.records), 2, 1, func(i int) { x.feed(c.records[i]) })
			if x.complete() != c.passed || x != nil && x.left != c.left {
				t.Fatal("coverage contract differed", c.name)
			}
		})
	}
}
