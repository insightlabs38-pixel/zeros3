package main

import (
	"slices"
	"testing"
)

func TestBacklogCompiledClass1587(t *testing.T) {
	rows := append(controlled1555(t), genuine1555(t)...)
	h := rgCompiledHints{budget: 8 << 20}
	for i, r := range rows {
		k, d, _, ok := compiledGzipHint(r.raw, [32]byte{}, authWindowMin)
		if !ok {
			t.Fatal("valid original")
		}
		for _, b := range [][]int32{{-1, -2}, {-1, 0}, {0, -1, 1, -2}, {0, 1, 2, 3, 4, 5}} {
			out := h.classBudget(b, k, d)
			if out == nil {
				continue
			}
			if len(out) != len(b) {
				t.Fatal("same slots")
			}
			seen := map[int32]bool{}
			for i, v := range b {
				before := false
				if _, ok := h.meta[v]; ok {
					before = true
				}
				after := false
				if _, ok := h.meta[out[i]]; ok {
					after = true
				}
				if before != after || (!before && out[i] != v) || seen[out[i]] {
					t.Fatal("exact native mode classes", b, out)
				}
				seen[out[i]] = true
			}
			if len(b) > 0 && slices.Contains(b, int32(-1)) && !slices.Contains(out, int32(-1)) {
				t.Fatal("lost fixed slot")
			}
		}
		h.add(int32(i), k, d)
	}
}
