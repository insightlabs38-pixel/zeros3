package main

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

// Exact previous native implementation for same-binary alternating comparison.
func readRow151Legacy(r *locRun, i uint32, rec *locRec) error {
	var row [locRunRow]byte
	if r.rows != nil {
		if e := r.copyRow(row[:], i); e != nil {
			return e
		}
	} else if _, e := r.f.ReadAt(row[:], locRunHeader+int64(i)*locRunRow); e != nil {
		return e
	}
	r.stats.RowsRead.Add(1)
	if e := getLocRunRow(row[:], rec); e != nil {
		return e
	}
	return r.checkRow(i, rec)
}
func TestBacklogLocator151(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	p, e := os.ReadFile(filepath.Join(root, "exe71", "6a8f18084021014b79f5b379c56c77554baa746e", "zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	var rows [][]byte
	seen := map[[32]byte]bool{}
	for off := 0; off+64 <= len(p) && len(rows) < 220000; off += 64 {
		q := p[off : off+64]
		h := sha256.Sum256(q)
		if !seen[h] {
			seen[h] = true
			rows = append(rows, q)
		}
	}
	if len(rows) < 180000 {
		t.Fatal("real distinct rows")
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	info, ix, _ := lookup146MakeRun(t, s, t.TempDir(), "r0000000000000001.zlr", 0, tierHot, rows)
	r := ix.run.run
	if r.rows == nil {
		t.Fatal("mapped native run unavailable")
	}
	_, es, e := loadPackFile(info.path)
	if e != nil {
		t.Fatal(e)
	}
	want := make(map[[32]byte]packLoc, len(es))
	for _, ent := range es {
		v := mkLocRec(&ent, 0, tierHot)
		want[v.sum] = v.loc()
	}
	pread := *r
	pread.rows = nil
	for _, lane := range []struct {
		name string
		run  *locRun
	}{{"mapped", r}, {"pread", &pread}} {
		t.Run(lane.name, func(t *testing.T) {
			// Check all on-disk row identities, using exact pack index as oracle.
			for i := uint32(0); i < uint32(r.count); i++ {
				var a, b locRec
				if e := readRow151Legacy(lane.run, i, &a); e != nil {
					t.Fatal(e)
				}
				if e := lane.run.readRow(i, &b); e != nil || a != b || want[b.sum] != b.loc() {
					t.Fatal("row mismatch", e)
				}
			}
			var wg sync.WaitGroup
			for w := 0; w < 4; w++ {
				wg.Add(1)
				go func(w int) {
					defer wg.Done()
					for k := 0; k < 10000; k++ {
						i := uint32((w*12347 + k*7919) % r.count)
						var rec locRec
						if e := lane.run.readRow(i, &rec); e != nil || want[rec.sum] != rec.loc() {
							t.Error("parallel exact row differs", e)
							return
						}
					}
				}(w)
			}
			wg.Wait()
			queries := make([]uint32, 160000)
			for i := range queries {
				queries[i] = uint32((i * 7919) % r.count)
			}
			var target uint64
			for _, i := range queries {
				var v locRec
				if e := lane.run.readRow(i, &v); e != nil {
					t.Fatal(e)
				}
				target += v.off()
			}
			for rep := 0; rep < 6; rep++ {
				for k := 0; k < 2; k++ {
					old := (rep+k)%2 == 0
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					startReads := r.stats.RowsRead.Load()
					var total uint64
					if old {
						for _, i := range queries {
							var v locRec
							if e := readRow151Legacy(lane.run, i, &v); e != nil {
								t.Fatal(e)
							}
							total += v.off()
						}
					} else {
						for _, i := range queries {
							var v locRec
							if e := lane.run.readRow(i, &v); e != nil {
								t.Fatal(e)
							}
							total += v.off()
						}
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					if total != target || r.stats.RowsRead.Load()-startReads != int64(len(queries)) {
						t.Fatal("identity or exact read accounting")
					}
					t.Logf("rep=%d legacy=%t reads=%d ns/op=%d B/op=%.2f allocs/op=%.3f", rep, old, len(queries), elapsed.Nanoseconds()/int64(len(queries)), float64(b.TotalAlloc-a.TotalAlloc)/float64(len(queries)), float64(b.Mallocs-a.Mallocs)/float64(len(queries)))
				}
			}
		})
	}
	runtime.KeepAlive(r)
}
