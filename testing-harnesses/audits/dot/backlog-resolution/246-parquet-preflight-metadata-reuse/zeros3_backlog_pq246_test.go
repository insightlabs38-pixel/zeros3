package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type pq246Emission struct {
	class string
	id    repPQID
	n     int
}

func TestBacklogPQ246PreflightReuse(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_245_ROOT")
	files, e := filepath.Glob(filepath.Join(os.Getenv("ZEROS3_BACKLOG_245_WIDE"), "*.parquet"))
	if e != nil || len(files) < 4 {
		t.Fatal(e, len(files))
	}
	files = append(files, filepath.Join(root, "pq103-acquisition/fixtures/snappy.parquet"))
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			lim := repStructuredParquetLimits()
			lim.Hard = true
			// Immutable owned full file bytes; the generic external reader contract
			// is not assumed. Both cases still read every page and late footer span.
			f, e := repPQOpen(bytes.NewReader(raw), int64(len(raw)), lim)
			if e != nil {
				t.Fatal(e)
			}
			at := time.Now()
			pages := 0
			for ri := range f.RowGroups {
				for ci := range f.RowGroups[ri].Chunks {
					e = f.Pages(bytes.NewReader(raw), &f.RowGroups[ri].Chunks[ci], func(p *repPQPage, h []byte) error { pages++; return nil })
					if e != nil {
						t.Fatal(e)
					}
				}
			}
			t.Logf("family=%s bytes=%d footer=%d pages=%d preflight_page_scan=%s", filepath.Base(path), len(raw), f.FooterLen, pages, time.Since(at))
			var expected []byte
			var expectedEmit []pq246Emission
			for rep := 0; rep < 4; rep++ {
				for _, opened := range []bool{rep%2 == 1, rep%2 == 0} {
					comp := map[repPQID][]byte{}
					var order []pq246Emission
					cr := &pq245Read{r: bytes.NewReader(raw)}
					var hits int
					// Preserves every callback occurrence. Count repeated components,
					// comparable to native callback's existing duplicate-presence check.
					emit := func(cl string, id repPQID, b []byte) error {
						order = append(order, pq246Emission{cl, id, len(b)})
						if old, ok := comp[id]; ok {
							hits++
							if !bytes.Equal(old, b) {
								t.Fatal("duplicate changed")
							}
							return nil
						}
						if sha256.Sum256(b) != [32]byte(id) {
							t.Fatal("component identity")
						}
						comp[id] = bytes.Clone(b)
						return nil
					}
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					opt := repPQOptions{Limits: lim, Target: 4 << 10}
					var recipe []byte
					if opened {
						recipe, _, _, e = repPQEncodeOpened246(f, cr, int64(len(raw)), opt, emit)
					} else {
						recipe, _, _, e = repPQEncode(cr, int64(len(raw)), opt, emit)
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&z)
					if e != nil {
						t.Fatal(e)
					}
					if expected == nil {
						expected = bytes.Clone(recipe)
						expectedEmit = append([]pq246Emission(nil), order...)
					}
					if !bytes.Equal(recipe, expected) || !reflect.DeepEqual(order, expectedEmit) {
						t.Fatal("recipe/emission sequence changed")
					}
					var out bytes.Buffer
					e = repPQDecode(&out, recipe, func(id repPQID) ([]byte, error) { return comp[id], nil }, lim)
					if e != nil || !bytes.Equal(out.Bytes(), raw) {
						t.Fatal("full exact replay", e)
					}
					t.Logf("family=%s rep=%d opened=%t calls=%d bytes=%d emits=%d unique=%d duplicates=%d wall=%s alloc=%d recipe=%x", filepath.Base(path), rep, opened, cr.calls, cr.bytes, len(order), len(comp), hits, wall, z.TotalAlloc-a.TotalAlloc, sha256.Sum256(recipe))
				}
			}
			fresh, e := repPQOpen(bytes.NewReader(raw), int64(len(raw)), lim)
			if e != nil || !reflect.DeepEqual(f, fresh) {
				t.Fatal("opened metadata mutated", e)
			}
		})
	}
}
