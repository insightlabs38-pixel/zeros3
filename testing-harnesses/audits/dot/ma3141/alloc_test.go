package main

import (
	"fmt"
	"maps"
	"testing"
)

func TestMA3141BindingBytes(t *testing.T) {
	rows := make([]packInventoryFile, 32768)
	for i := range rows {
		t := tier(i % 3)
		name := fmt.Sprintf("%064x%s", i, packFileSuffix)
		rows[i] = packInventoryFile{t: t, path: t.String() + "/" + name, name: name}
	}
	asks := map[string]map[int]packScrubIssue{}
	for i := range 128 {
		asks[rows[(i*381)%len(rows)].scrubID()] = map[int]packScrubIssue{1: {}}
	}
	if !maps.Equal(ma3132Stock(rows, asks), bindScrubRepairPacks(rows, asks)) {
		t.Fatal("binding changed")
	}
	old := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			ma3132Sink = ma3132Stock(rows, asks)
		}
	})
	next := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			ma3132Sink = bindScrubRepairPacks(rows, asks)
		}
	})
	if old.AllocedBytesPerOp() < 20*next.AllocedBytesPerOp() {
		t.Fatal("bounded binding stopped saving work", old.AllocedBytesPerOp(), next.AllocedBytesPerOp())
	}
	t.Logf("MA3141 valid binding retained=%d stock_b_op=%d candidate_b_op=%d", len(ma3132Sink), old.AllocedBytesPerOp(), next.AllocedBytesPerOp())
}
