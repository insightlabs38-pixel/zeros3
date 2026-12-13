package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA2494MixedIdentities(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	stockBudget := verifyWholeReuseBudget
	defer func() { verifyWholeReuseBudget = stockBudget; ma2487Share = false }()
	const size = 1 << 20
	var seed [2][]byte
	for j, v := range []string{"8.23.0", "8.24.0"} {
		f, e := os.Open(filepath.Join(os.Getenv("LR735_FIXTURE"), "curl-"+v+".tar.gz"))
		mustOK(t, e)
		gz, e := gzip.NewReader(f)
		mustOK(t, e)
		seed[j] = make([]byte, size)
		_, e = io.ReadFull(gz, seed[j])
		mustOK(t, e)
		mustOK(t, gz.Close())
		mustOK(t, f.Close())
	}
	for _, lane := range []struct {
		name   string
		copies int
	}{{"sparse", 8}, {"dense", 32}} {
		t.Run(lane.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			const keys = 64
			for i := range keys {
				d := seed[i%2]
				if i >= lane.copies {
					d = bytes.Clone(d)
					copy(d[(i%8)*(size/8)+4096:], b4Body(249400+i, 100))
				}
				_, e = s.PutObject("b", fmt.Sprintf("k-%03d", i), d, "application/octet-stream", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			var reference []byte
			for _, budget := range []int64{0, 1 << 20, 64 << 20} {
				verifyWholeReuseBudget = budget
				for rep := range 5 {
					for j := range 3 {
						mode := (rep + j) % 3
						ma2487Share = mode == 2
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						aliased, fresh := ma2487Aliased.Load(), ma2487Fresh.Load()
						start := time.Now()
						got, e := s.Verify(true)
						ns := time.Since(start).Nanoseconds()
						mustOK(t, e)
						runtime.ReadMemStats(&b)
						if !got.OK() || got.CurrentRootCount != keys {
							t.Fatalf("invalid proof: %+v", got)
						}
						out, e := json.Marshal(got)
						mustOK(t, e)
						if reference == nil {
							reference = out
						} else if !bytes.Equal(reference, out) {
							t.Fatal("changed report")
						}
						skipped := ma2487Aliased.Load() - aliased
						if mode == 2 && budget == 64<<20 {
							if skipped != uint64(lane.copies-2) {
								t.Fatalf("not all expected aliases: %d", skipped)
							}
						} else if (mode < 2 || budget == 0) && skipped != 0 {
							t.Fatal("unexpected alias")
						}
						t.Logf("MA2494 row shape=%s budget=%d rep=%d mode=%d aliased=%d fresh=%d ns=%d bytes=%d", lane.name, budget, rep, mode, skipped, ma2487Fresh.Load()-fresh, ns, b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		})
	}
}
