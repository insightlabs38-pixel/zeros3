package main

import (
	"fmt"
	"maps"
	"path/filepath"
	"testing"
)

func ma3132Stock(files []packInventoryFile, requested map[string]map[int]packScrubIssue) map[string]packInventoryFile {
	byPack := make(map[string]packInventoryFile, len(files))
	for _, p := range files {
		byPack[p.scrubID()] = p
	}
	out := make(map[string]packInventoryFile)
	for id, records := range requested {
		if p, ok := byPack[id]; ok && len(records) != 0 {
			out[id] = p
		}
	}
	return out
}

var ma3132Sink map[string]packInventoryFile

func TestMA3132BindRepairInventory(t *testing.T) {
	for _, n := range []int{128, 32768} {
		rows := make([]packInventoryFile, 0, n)
		for i := range n {
			tierID := tier(i % 3)
			name := fmt.Sprintf("%064x%s", i/3, packFileSuffix)
			rows = append(rows, packInventoryFile{t: tierID, path: filepath.Join(tierID.String(), name), name: name})
		}
		for _, want := range []int{0, 1, 16, 256} {
			r := map[string]map[int]packScrubIssue{}
			for i := range want {
				id := rows[(i*1717)%len(rows)].scrubID()
				r[id] = map[int]packScrubIssue{1: {}}
			}
			r["warm/unlisted"] = map[int]packScrubIssue{2: {}}
			r["missing-tier"] = map[int]packScrubIssue{1: {}}
			r[rows[1].scrubID()] = nil
			stock := ma3132Stock(rows, r)
			got := ma3132BindScrubTargets(rows, r)
			if !maps.Equal(stock, got) {
				t.Fatal("binding differs")
			}
			if want == 0 && len(got) != 0 {
				t.Fatal("false binding")
			}
			if want == 1 && len(got) != 1 {
				t.Fatal("missing binding")
			}
			a := testing.AllocsPerRun(5, func() { ma3132Sink = ma3132Stock(rows, r) })
			b := testing.AllocsPerRun(5, func() { ma3132Sink = ma3132BindScrubTargets(rows, r) })
			if b >= a {
				t.Fatalf("expected reduced allocations, got %v and %v", a, b)
			}
			t.Logf("MA3132_LANE inventory=%d requested=%d matched=%d old_allocs=%.0f new_allocs=%.0f", n, want, len(got), a, b)
		}
	}
	t.Log("MA3132 exact inventory binding cases=8")
}
