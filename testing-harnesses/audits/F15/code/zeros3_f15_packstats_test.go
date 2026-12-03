//go:build f15bench

package main

// TestF15PackStats decomposes real pack files (F15_PACKS: space-separated paths) by record codec:
// count, logical and stored bytes, plus the fixed per-record framing (header + index entry).
// go test -tags f15bench -run TestF15PackStats -count=1 .

import (
	"os"
	"strings"
	"testing"
)

func TestF15PackStats(t *testing.T) {
	ps := strings.Fields(os.Getenv("F15_PACKS"))
	if len(ps) == 0 {
		t.Skip("set F15_PACKS")
	}
	type agg struct{ n, logical, stored int64 }
	by := map[byte]*agg{}
	var size, recs int64
	for _, p := range ps {
		info, entries, err := loadPackFile(p)
		if err != nil {
			t.Fatal(err)
		}
		st, _ := os.Stat(p)
		size += st.Size()
		_ = info
		for _, e := range entries {
			a := by[e.codec]
			if a == nil {
				a = &agg{}
				by[e.codec] = a
			}
			a.n++
			a.logical += int64(e.logical)
			a.stored += int64(e.stored)
			recs++
		}
	}
	var stored int64
	for c, a := range by {
		stored += a.stored
		f15Emit(t, map[string]any{"kind": "packstats", "codec": c, "records": a.n, "logical": a.logical, "stored": a.stored})
	}
	f15Emit(t, map[string]any{"kind": "packstats-total", "packs": len(ps), "file_bytes": size, "records": recs, "stored": stored,
		"framing": size - stored, "framing_per_record": float64(size-stored) / float64(recs)})
}
