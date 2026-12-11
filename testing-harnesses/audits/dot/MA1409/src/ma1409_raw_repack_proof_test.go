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

func TestMA1409RawRepackProof(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, c := range []struct {
		name     string
		n, width int
		compress bool
	}{
		{"many-small-raw", 1400, 1024, false},
		{"large-raw", 192, 131072, false},
		{"coded-control", 1600, 1024, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			want := make([][]byte, c.n)
			for i := range want {
				if c.compress {
					want[i] = df72Text(3900+i, c.width)
				} else {
					want[i] = b4Body(3900+i, c.width)
				}
				_, e = s.PutObject("b", fmt.Sprintf("k/%07d", i), want[i], "text/plain", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			for i := 0; i < len(want); i += 3 {
				mustOK(t, s.DeleteObject("b", fmt.Sprintf("k/%07d", i)))
				want[i] = nil
			}
			k := 0
			plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &k})
			mustOK(t, e)
			mustOK(t, s.ApplyHistoryPrune(&plan))
			mustOK(t, s.Close())
			defer ma1409RawProof.Store(false)
			for pair := range 5 {
				var previous []string
				for slot := range 2 {
					mode := (pair + slot) % 2
					dir := t.TempDir()
					copyTreeT(t, root, dir)
					ma1409FastCalls.Store(0)
					ma1409ProofNS.Store(0)
					ma1409RawProof.Store(mode == 1)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					r, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 90, Compress: c.compress})
					dt := time.Since(start)
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if r.PacksWritten == 0 {
						t.Fatal("no real pack rewrite")
					}
					fast := ma1409FastCalls.Load()
					if mode == 1 && !c.compress && fast == 0 {
						t.Fatal("all raw proof not exercised")
					}
					if mode == 0 && fast != 0 {
						t.Fatal("control unexpectedly used exact raw proof")
					}
					st, e := OpenStore(dir)
					mustOK(t, e)
					v, e := st.Verify(true)
					mustOK(t, e)
					if !v.OK() {
						t.Fatal("deep verify")
					}
					names := []string{}
					for _, p := range st.packSnap().packs {
						names = append(names, filepath.Base(p.path))
					}
					slices.Sort(names)
					if slot == 0 {
						previous = names
					} else if !slices.Equal(previous, names) {
						t.Fatal("pack file identity changed")
					}
					for i, w := range want {
						if i%11 != 0 || w == nil {
							continue
						}
						_, got, e := st.GetObject("b", fmt.Sprintf("k/%07d", i))
						mustOK(t, e)
						if !bytes.Equal(got, w) {
							t.Fatal("visible object changed")
						}
					}
					mustOK(t, st.Close())
					t.Logf("MA1409 lane=%s mode=%d pair=%d ns=%d alloc=%d proof_ns=%d raw_proofs=%d", c.name, mode, pair, dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, ma1409ProofNS.Load(), fast)
				}
			}
		})
	}
}
