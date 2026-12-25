package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"unsafe"
)

type pq260Breakdown struct{ lower, conservative, explicit int64 }

func pq260CapCost(r *repPQRecipe, n int) pq260Breakdown {
	b := pq260Breakdown{}
	b.lower = int64(n) + int64(unsafe.Sizeof(*r)) + int64(cap(r.Segs))*int64(unsafe.Sizeof(repPQSeg{})) + int64(cap(r.Cols))*int64(unsafe.Sizeof(repPQColRec{})) + 32*int64(cap(r.Digests))
	b.conservative = int64(n) + 128 + 32*int64(cap(r.Digests)) + repPQcolRetained*int64(cap(r.Cols)) + repPQsegRetained*int64(cap(r.Segs))
	for i := range r.Cols {
		c := &r.Cols[i]
		b.lower += int64(cap(c.V.nodes)+cap(c.L.nodes))*int64(unsafe.Sizeof(repPQnodeRef{})) + int64(cap(c.Vm)+cap(c.Lm))*int64(unsafe.Sizeof(repPQnodeMember{}))
		b.conservative += repPQnodeRetained * int64(cap(c.V.nodes)+cap(c.L.nodes)+cap(c.Vm)+cap(c.Lm))
	}
	for i := range r.Segs {
		s := &r.Segs[i]
		// The inline header/frame and delta prefix alias the already charged raw recipe.
		layout := 8*int64(cap(s.Lay.LvlHdrs)+cap(s.Lay.ValHdrs)+cap(s.Lay.RepHdrs)) + 4*int64(cap(s.Lay.LvlPad)+cap(s.Lay.ValPad)+cap(s.Lay.RepPad))
		b.explicit += layout
		array := 4*int64(cap(s.Frags)) + int64(unsafe.Sizeof(repPQckpt{}))*int64(cap(s.Ckpt))
		b.lower += layout + array + int64(unsafe.Sizeof(repZSCheckpoint{}))*int64(cap(s.ZCk))
		b.conservative += layout + array + repPQzckRetained*int64(cap(s.ZCk))
		if s.Page != nil {
			b.lower += int64(unsafe.Sizeof(repPQPage{}))
			b.conservative += repPQpageRetained
		}
		for _, z := range s.ZCk {
			b.lower += int64(cap(z.Tree))
			b.conservative += int64(cap(z.Tree))
			for _, t := range z.Tabs {
				b.lower += int64(cap(t.Desc))
				b.conservative += int64(cap(t.Desc))
			}
		}
	}
	return b
}
func TestBacklogPQ260Retained(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_245_ROOT")
	files, e := filepath.Glob(filepath.Join(os.Getenv("ZEROS3_BACKLOG_245_WIDE"), "*.parquet"))
	if e != nil || len(files) < 4 {
		t.Fatal(e)
	}
	paths, e := filepath.Glob(filepath.Join(root, "pq103-acquisition/fixtures/*.parquet"))
	if e != nil {
		t.Fatal(e)
	}
	files = append(files, paths...)
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			lim := repStructuredParquetLimits()
			lim.Hard = true
			comp := map[repPQID][]byte{}
			recipe, _, _, e := repPQEncode(bytes.NewReader(raw), int64(len(raw)), repPQOptions{Limits: lim, Target: 4 << 10}, func(cl string, id repPQID, b []byte) error {
				if sha256.Sum256(b) != [32]byte(id) {
					t.Fatal("component identity")
				}
				if old, ok := comp[id]; ok {
					if !bytes.Equal(old, b) {
						t.Fatal("exact duplicate")
					}
				} else {
					comp[id] = bytes.Clone(b)
				}
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			rec, e := repPQParseRecipe(recipe, lim)
			if e != nil {
				t.Fatal(e)
			}
			b := pq260CapCost(rec, len(recipe))
			old := rec.retained(len(recipe))
			if b.conservative < b.lower {
				t.Fatal("understated proposed accounting", b)
			}
			get := func(id repPQID) ([]byte, error) {
				v, ok := comp[id]
				if !ok {
					return nil, fmt.Errorf("component missing")
				}
				return v, nil
			}
			var out bytes.Buffer
			if _, e := repPQdecodeRange(&out, rec, get, 0, rec.Size, lim); e != nil || !bytes.Equal(out.Bytes(), raw) {
				t.Fatal("native whole", e)
			}
			t.Logf("family=%s raw=%d rows=%d old=%d lower=%d conservative=%d explicit=%d delta=%d", filepath.Base(path), len(raw), len(rec.Segs), old, b.lower, b.conservative, b.explicit, b.conservative-old)
		})
	}
}
