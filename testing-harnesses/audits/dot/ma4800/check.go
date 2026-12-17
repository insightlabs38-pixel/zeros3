package main

import (
	"runtime"
	"testing"
)

var ma4800PointerSink []*restoreStep

func TestMA4800BoundedWindow(t *testing.T) {
	defer func() { ma4800PointerSink = nil }()
	for _, tc := range [][3]int{{0, 8, 0}, {1, 8, 1}, {4, 8, 4}, {65, 8, 8}, {65, 1, 1}, {65, 64, 64}, {1_000_000, 8, 8}} {
		w := restoreWindowSlots(tc[0], tc[1])
		if len(w) != tc[2] || cap(w) != tc[2] {
			t.Fatal("slot extent", tc, len(w), cap(w))
		}
	}
	for a := range 3 {
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		for range 6 {
			if a == 1 {
				ma4800PointerSink = restoreWindowSlots(1_000_000, 8)
			} else {
				ma4800PointerSink = make([]*restoreStep, 1_000_000)
			}
		}
		runtime.ReadMemStats(&after)
		t.Logf("MA4800 isolated extent arm=%d cap=%d allocation_bytes=%d", a, cap(ma4800PointerSink), after.TotalAlloc-before.TotalAlloc)
	}
}
