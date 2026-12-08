package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

func TestLR328PageTape(t *testing.T) {
	source := os.Getenv("LR327_INPUT")
	if source == "" {
		t.Skip("exact native roots needed")
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	read := func(p string) []byte { b, e := os.ReadFile(p); must(e); return b }
	d := read(filepath.Join(source, "shared-0.dict"))
	if len(d) == 0 {
		t.Fatal("unbounded component must be present")
	}
	files, e := os.ReadDir(filepath.Join(source, "roots"))
	must(e)
	size := func(b []byte) int {
		z := xdLZRCPayload(b, nil, 1<<30)
		if z == nil || len(z) >= len(b)+4 {
			return len(b) + 4
		}
		back, e := xdLZRCDecode(z, nil, int64(len(b)))
		must(e)
		if !bytes.Equal(b, back) {
			t.Fatal("split dictionary bytes differ")
		}
		return len(z)
	}
	total := size(d)
	for _, step := range []int{1024, 4096, 16384} {
		t.Run(strconv.Itoa(step), func(t *testing.T) {
			var parts []int
			for i := 0; i < len(d); i += step {
				parts = append(parts, size(d[i:min(len(d), i+step)]))
			}
			t.Logf("LR328 page=%d partSizes=%v fullDict=%d", step, parts, total)
			var chargedSplits, rows, modelList, baseRoots int
			for _, n := range parts {
				chargedSplits += n + 40
			} // offset+size+SHA per independently referenced piece
			var load, spans []int
			defer func() { lr327Trace = nil }()
			for _, f := range files {
				b := read(filepath.Join(source, "roots", f.Name()))
				p := xdLZRCPayload(b, d, 1<<30)
				plain := size(b)
				if p == nil || len(p)+12 >= plain {
					baseRoots += plain
					continue
				}
				used := make([]bool, len(parts))
				lr327Trace = func(lo, hi int) {
					if lo < 0 || lo >= hi || hi > len(d) {
						t.Fatalf("out-of-scope native trace %d:%d in %d", lo, hi, len(d))
					}
					for i := lo / step; i <= (hi-1)/step; i++ {
						used[i] = true
					}
				}
				back, e := xdLZRCDecode(p, d, int64(len(b)))
				lr327Trace = nil
				must(e)
				if !bytes.Equal(back, b) {
					t.Fatal("complete dictionary failed")
				}
				ghost := bytes.Repeat([]byte{0xa5}, len(d))
				extra, nspan, prev, list := 0, 0, -1, 0
				for i, ok := range used {
					if !ok {
						continue
					}
					copy(ghost[i*step:], d[i*step:min(len(d), (i+1)*step)])
					if prev < 0 || i != prev+1 {
						nspan++
					}
					list += len(binary.AppendUvarint(nil, uint64(i-prev)))
					prev = i
					extra += parts[i]
				}
				if back, e = xdLZRCDecode(p, ghost, int64(len(b))); e != nil || !bytes.Equal(back, b) {
					t.Fatalf("missing dictionary dependency: %v", e)
				}
				var indices []int
				for i, yes := range used {
					if yes {
						indices = append(indices, i)
					}
				}
				t.Logf("LR328 page=%d root=%s selected=%v", step, f.Name(), indices)
				rows++
				modelList += list
				baseRoots += len(p) + 12
				load = append(load, extra)
				spans = append(spans, nspan)
			}
			if rows == 0 {
				t.Fatal("no primed roots on selected corpus")
			}
			slices.Sort(load)
			slices.Sort(spans)
			t.Logf("LR327 page=%d roots=%d raw=%d fullDict=%d splitOverhead=%d fullModel=%d slicedModel=%d loadP50=%d loadP95=%d loadMax=%d spansP50=%d spansP95=%d exact=true", step, rows, len(d), total, chargedSplits-total+modelList, baseRoots+total+64, baseRoots+chargedSplits+modelList+64, load[len(load)/2], load[95*len(load)/100], load[len(load)-1], spans[len(spans)/2], spans[95*len(spans)/100])
		})
	}
}
