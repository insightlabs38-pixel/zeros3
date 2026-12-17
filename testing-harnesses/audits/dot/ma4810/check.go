package main

import "testing"

func TestMA4810RestoreSlabGuard(t *testing.T) {
	for _, tc := range [][3]int{{0, 0, 0}, {1, 1, 0}, {2, 1, 0}, {3, 1, 1}, {8, 8, 0}, {16, 8, 0}, {17, 8, 8}, {1_000_000, 8, 8}} {
		records := restorePrepSlab(tc[0], tc[1])
		if len(records) != tc[2] {
			t.Fatal("unexpected preparation slab", tc, len(records))
		}
	}
	records := restorePrepSlab(17, 8)
	first := initRestoreWindowRecord(records, 0, "first", 0)
	first.err = errNoSuchKey
	a, b := first.ready, first.described
	close(a)
	close(b)
	*first = restoreStep{}
	next := initRestoreWindowRecord(records, 0, "next", 8)
	if next != first || next.ready == a || next.described == b || next.err != nil || next.issued != 8 || next.key != "next" {
		t.Fatal("slot reuse changed request or retained an old notification or result")
	}
}
