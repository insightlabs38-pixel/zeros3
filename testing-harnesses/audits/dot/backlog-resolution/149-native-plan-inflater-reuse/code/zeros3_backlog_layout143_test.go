package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func layout143Encode(t *testing.T, base, target []byte, coded, resid bool) *rgBlob {
	t.Helper()
	wp := configuredAuthWParams(2, int64(len(base)), authWindowTuning{windowKiB: 256, segmentKiB: 16})
	wp.Coded, wp.Resid, wp.Demote = coded, resid, resid
	idx, e := dwDcoreBuildWIndex(bytes.NewReader(base), int64(len(base)), wp.Anchor, wp.Workers, nil)
	if e != nil {
		t.Fatal(e)
	}
	rec := &rgBlob{}
	if _, e = dwDcoreWEncode(rec, bytes.NewReader(target), int64(len(target)), bytes.NewReader(base), int64(len(base)), idx, wp); e != nil {
		t.Fatal(e)
	}
	rec.finish()
	w, e := dwDcoreOpenWRecord(bytes.NewReader(rec.b), int64(len(rec.b)))
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if _, e = w.Decode(&out, bytes.NewReader(base), wp); e != nil || !bytes.Equal(out.Bytes(), target) {
		t.Fatal("native roundtrip", e)
	}
	return rec
}
func layout143Graph(rec *rgBlob) (*rgGraph, *rgOpt) {
	g := &rgGraph{}
	o := &rgOpt{}
	start := 0
	for k, end := range rec.ends {
		g.clen = append(g.clen, int64(end-start))
		g.cprog = append(g.cprog, 0)
		o.pieces = append(o.pieces, int32(k))
		start = end
	}
	return g, o
}
func layout143Oracle(t *testing.T, rec *rgBlob) []rgCopy {
	t.Helper()
	w, e := dwDcoreOpenWRecord(bytes.NewReader(rec.b), int64(len(rec.b)))
	if e != nil {
		t.Fatal(e)
	}
	var out []rgCopy
	for i := range w.Frames() {
		ops, e := w.program(i)
		if e != nil {
			t.Fatal(e)
		}
		for _, op := range ops {
			if op.base < 0 {
				continue
			}
			if k := len(out) - 1; k >= 0 && out[k].base == int32(op.base) && out[k].tpos+out[k].n == op.tpos && out[k].off+out[k].n == op.off {
				out[k].n += op.n
			} else {
				out = append(out, rgCopy{op.tpos, op.n, op.off, int32(op.base)})
			}
		}
	}
	return out
}
func TestBacklogLayout143(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185"}
	for _, family := range []string{"source", "elf"} {
		var in [][]byte
		for _, id := range ids {
			path := filepath.Join(root, "wholetrace47", "corpus", id+".go.txt")
			if family == "elf" {
				path = filepath.Join(root, "exe71", id, "zeros3")
			}
			b, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			in = append(in, b[:4<<20])
		}
		for _, mode := range []struct {
			name         string
			coded, resid bool
		}{{"zw2", false, false}, {"zw3", true, false}, {"zw3r", true, true}} {
			t.Run(family+"/"+mode.name, func(t *testing.T) {
				rec := layout143Encode(t, in[0], in[1], mode.coded, mode.resid)
				want := layout143Oracle(t, rec)
				g, o := layout143Graph(rec)
				if e := g.layoutDelta(o, rec.b, int64(len(in[1])), nil); e != nil {
					t.Fatal(e)
				}
				if !reflect.DeepEqual(o.copies, want) {
					t.Fatalf("copy geometry: %d vs %d", len(o.copies), len(want))
				}
				sum := sha256.Sum256([]byte(fmt.Sprintf("%v,%v,%v,%v", o.copies, o.units, o.hdr, g.cprog)))
				for rep := 0; rep < 3; rep++ {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for k := 0; k < 12; k++ {
						gg, oo := layout143Graph(rec)
						if e := gg.layoutDelta(oo, rec.b, int64(len(in[1])), nil); e != nil {
							t.Fatal(e)
						}
						if len(oo.copies) != len(want) {
							t.Fatal("count")
						}
					}
					runtime.ReadMemStats(&b)
					t.Logf("rep=%d envelope=%d sha=%x layout=%x copies=%d units=%d ns/op=%d B/op=%d allocs/op=%d", rep, len(rec.b), sha256.Sum256(rec.b), sum, len(o.copies), len(o.units), time.Since(start).Nanoseconds()/12, (b.TotalAlloc-a.TotalAlloc)/12, (b.Mallocs-a.Mallocs)/12)
				}
			})
		}
	}
}
