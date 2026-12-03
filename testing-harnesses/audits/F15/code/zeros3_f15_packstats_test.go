//go:build f15bench

package main

// TestF15PackStats decomposes real pack files (F15_PACKS: space-separated paths) by record codec:
// count, logical and stored bytes, plus the fixed per-record framing (header + index entry).
// go test -tags f15bench -run TestF15PackStats -count=1 .

import (
	"fmt"
	"os"
	"slices"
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
			if os.Getenv("F15_ENTRIES") != "" {
				f15Emit(t, map[string]any{"kind": "entry", "sum": fmt.Sprintf("%x", e.sha[:6]), "codec": e.codec, "logical": e.logical, "stored": e.stored})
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

// TestF15MetaPack decodes every record of the packs in F15_PACKS (codecs without a dictionary) and splits
// manifest records (JSON objects) from chunk records, then prices the manifests under other contracts:
// one LZRC stream each, each primed by a COVER 32 KiB dictionary of the manifests, and all as one stream.
func TestF15MetaPack(t *testing.T) {
	ps := strings.Fields(os.Getenv("F15_PACKS"))
	if len(ps) == 0 {
		t.Skip("set F15_PACKS")
	}
	var man [][]byte
	var manStored, other, otherStored int64
	for _, p := range ps {
		_, entries, err := loadPackFile(p)
		if err != nil {
			t.Fatal(err)
		}
		f, _ := os.Open(p)
		for _, e := range entries {
			buf := make([]byte, e.stored)
			f.ReadAt(buf, int64(e.off))
			d, err := decodePackPayload(e.codec, buf, e.logical, e.sha, nil)
			if err != nil {
				other++
				otherStored += int64(e.stored)
				continue
			}
			if len(d) > 0 && d[0] == '{' && strings.Contains(string(d[:min(len(d), 200)]), "\"") {
				man = append(man, d)
				manStored += int64(e.stored)
			} else {
				other++
				otherStored += int64(e.stored)
			}
		}
		f.Close()
	}
	var logical int64
	for _, m := range man {
		logical += int64(len(m))
	}
	lz := func(units [][]byte, p *f15Prime) int64 {
		e := newLZRCEncoder()
		e.setDict(p.data, p.model)
		var n int64
		for _, u := range units {
			if out, ok := e.encodeBlock(nil, u, len(u)-1); ok {
				n += int64(len(out))
			} else {
				n += int64(len(u))
			}
		}
		return n
	}
	none := &f15Prime{}
	p := f15MakePrime(t, coverDict(man, 32<<10, 1024, 8))
	f15Emit(t, map[string]any{"kind": "metapack", "manifests": len(man), "manifest_logical": logical, "manifest_stored": manStored,
		"other_records": other, "other_stored": otherStored, "lzrc_each": lz(man, none), "lzrc_each_cover32k": lz(man, p) + int64(len(p.stream)),
		"cover_dict_stored": len(p.stream), "lzrc_solid": lz([][]byte{slices.Concat(man...)}, none)})
	if len(man) > 0 {
		fmt.Println(string(man[0][:min(len(man[0]), 400)]))
	}
}
