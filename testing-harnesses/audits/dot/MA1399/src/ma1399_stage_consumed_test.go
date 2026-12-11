package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA1399StageConsumed(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, shape := range []string{"compressible", "mixed", "incompressible"} {
		t.Run(shape, func(t *testing.T) {
			const n = 144
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			raw := make([][]byte, n)
			keys := make([]string, n)
			for i := range n {
				keys[i] = fmt.Sprintf("p/%04d", i)
				width := 32768
				if i%3 == 0 {
					width = 131072
				}
				if shape == "incompressible" || (shape == "mixed" && i%2 == 0) {
					raw[i] = b4Body(i+500, width)
				} else {
					raw[i] = df72Text(i+500, width)
				}
				_, e = s.PutObject("b", keys[i], raw[i], "text/plain", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			defer ma1399DropConsumed.Store(false)
			for pair := range 4 {
				var ids []string
				for slot := range 2 {
					mode := (pair + slot) % 2
					ma1399DropConsumed.Store(mode == 1)
					dir := t.TempDir()
					copyTreeT(t, root, dir)
					ma1399ConsumedPeak.Store(0)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					r, e := repackStore(dir, repackOptions{TargetBytes: 8 << 20, MaxLivePercent: 100, Recompress: true, Compress: true})
					dt := time.Since(start)
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if r.PacksWritten == 0 {
						t.Fatal("no native rewrite")
					}
					s, e := OpenStore(dir)
					mustOK(t, e)
					v, e := s.Verify(true)
					mustOK(t, e)
					if !v.OK() {
						t.Fatal("verify")
					}
					pids := []string{}
					for _, p := range s.packSnap().packs {
						pids = append(pids, filepath.Base(p.path))
					}
					slices.Sort(pids)
					if slot == 0 {
						ids = pids
					} else if !slices.Equal(ids, pids) {
						t.Fatal("staging byte changes", ids, pids)
					}
					for i, k := range keys {
						if i%5 != 0 {
							continue
						}
						_, got, e := s.GetObject("b", k)
						mustOK(t, e)
						if !bytes.Equal(got, raw[i]) {
							t.Fatal("visible body", k)
						}
					}
					mustOK(t, s.Close())
					held := ma1399ConsumedPeak.Load()
					if (held == 0) != (mode == 1) {
						t.Fatal("consumed retention expectation did not hold", mode, held)
					}
					t.Logf("MA1399 shape=%s mode=%d pair=%d consumed_at_three_quarters=%d ns=%d alloc=%d", shape, mode, pair, held, dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)

				}
			}
		})
	}
}
