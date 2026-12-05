package main

import (
	"fmt"
	"os"
	"testing"
)

func TestLR32NativeTableGrowth(t *testing.T) {
	for _, n := range []int{8, 16, 128, 4096} {
		x := lr32Fixture(n+1, "unique", 323807)
		tbl := newDigestTable(n)
		for i := 0; i < n; i++ {
			j, f := tbl.add(x[i].key, x[i].n)
			if j != i || !f {
				t.Fatalf("initial insert %d %d %v", i, j, f)
			}
		}
		old := len(tbl.slots)
		j, f := tbl.add(x[n/2].key, 777)
		if j != n/2 || f || tbl.lens[j] != x[n/2].n {
			t.Fatalf("add changed old value %d %v", j, f)
		}
		afterAdd := len(tbl.slots)
		tbl.put(x[n/2].key, 888)
		if tbl.lens[j] != 888 || tbl.len() != n {
			t.Fatal("put did not update in place")
		}
		afterPut := len(tbl.slots)
		if os.Getenv("LR32_MISS_ONLY") == "1" && (old != afterAdd || old != afterPut) {
			t.Fatal("duplicate scheduled slot growth")
		}
		tbl.put(x[n].key, 999)
		if tbl.find(x[n].key) != n || tbl.lens[n] != 999 || tbl.len() != n+1 || len(tbl.slots) != 2*old {
			t.Fatal("incorrect next true insert")
		}
		for i, v := range x[:n] {
			if tbl.find(v.key) != i || tbl.keys[i] != v.key {
				t.Fatalf("lost first ordinal %d", i)
			}
		}
		t.Logf("LR32GROW n=%d before=%d afterDuplicateAdd=%d afterDuplicatePut=%d afterNew=%d denseCap=%d", n, old, afterAdd, afterPut, len(tbl.slots), cap(tbl.keys))
	}
}
func TestLR32NativeTableThresholdPut(t *testing.T) {
	n := 8192
	source := lr32Fixture(n, "unique", 323822)
	t1 := newDigestTable(n)
	for _, x := range source {
		t1.put(x.key, x.n)
	}
	old := len(t1.slots)
	for _, x := range source {
		t1.put(x.key, x.n+11)
	}
	if os.Getenv("LR32_MISS_ONLY") == "1" && len(t1.slots) != old {
		t.Fatal("put of duplicate grew table")
	}
	var baseline int64
	for i, x := range source {
		if t1.keys[i] != x.key || t1.lens[i] != x.n+11 {
			t.Fatal("update changed exact key/order/value", i)
		}
		baseline += t1.lens[i]
	}
	t.Logf("LR32THRESHOLD oldSlots=%d currentSlots=%d lengthSum=%d", old, len(t1.slots), baseline)
}
func BenchmarkLR32NativeGrowth(b *testing.B) {
	for _, n := range []int{512, 1 << 16, 98304} {
		for _, shape := range []string{"filled-repeat", "all-unique", "partial-after-grow"} {
			b.Run(fmt.Sprintf("%s/%d", shape, n), func(b *testing.B) {
				e := lr32Fixture(n, "unique", 324600)
				b.ReportAllocs()
				for b.Loop() {
					hint := n
					if shape != "filled-repeat" {
						hint = n / 8
					}
					if shape == "partial-after-grow" {
						hint = 8192
					}
					q := newDigestTable(hint)
					for _, v := range e {
						q.put(v.key, v.n)
					}
					if shape == "filled-repeat" {
						for _, v := range e {
							q.put(v.key, v.n+1)
						}
					}
					lr32Sink = lr32Hash{q}
				}
			})
		}
	}
}

func TestLR32NativeRetained(t *testing.T) {
	for _, n := range []int{32769, 65536, 65537, 98304, 131072} {
		q := newDigestTable(n / 8)
		for i, v := range lr32Fixture(n, "unique", 324512) {
			q.put(v.key, v.n)
			if i == n/2 && !q.has(v.key) {
				t.Fatal("missing key")
			}
		}
		h := lr32Hash{q}
		t.Logf("LR32RETAIN n=%d keyCap=%d lengthCap=%d slots=%d retained=%d", n, cap(q.keys), cap(q.lens), len(q.slots), h.payload())
	}
}
