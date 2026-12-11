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

func TestMA1402SampleMemo(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, many := range []bool{false, true} {
		t.Run(fmt.Sprint("many=", many), func(t *testing.T) {
			const n = 3200
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			want := make([][]byte, n)
			keys := make([]string, n)
			for i := range n {
				keys[i] = fmt.Sprintf("tenant-%d/k-%06d", i%4, i/4)
				width := 1024
				if i%3 == 0 {
					width = 4096
				}
				want[i] = df72Text(i+2900, width)
				_, e = s.PutObject("b", keys[i], want[i], "text/plain", nil)
				mustOK(t, e)
				if many && (i+1)%80 == 0 {
					s.sealSegments()
				}
			}
			s.sealSegments()
			mustOK(t, s.Close())
			defer ma1402Memo.Store(false)

			for pair := range 6 {
				var prev []string
				for slot := range 2 {
					mode := (pair + slot) % 2
					ma1402Memo.Store(mode == 1)
					dir := t.TempDir()
					copyTreeT(t, root, dir)
					ma1402Hits.Store(0)
					ma1402Bytes.Store(0)
					ma1402Batches.Store(0)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0 := time.Now()
					r, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, Compress: true})
					dt := time.Since(t0)
					runtime.ReadMemStats(&b)
					hits, held, batches := ma1402Hits.Load(), ma1402Bytes.Load(), ma1402Batches.Load()
					mustOK(t, e)
					if r.PacksWritten == 0 {
						t.Fatal("no native staging")
					}
					st, e := OpenStore(dir)
					mustOK(t, e)
					v, e := st.Verify(true)
					mustOK(t, e)
					if !v.OK() {
						t.Fatal("verify")
					}
					ids := []string{}
					for _, p := range st.packSnap().packs {
						ids = append(ids, filepath.Base(p.path))
					}
					slices.Sort(ids)
					if slot == 0 {
						prev = ids
					} else if !slices.Equal(ids, prev) {
						t.Fatal("pack IDs changed", prev, ids)
					}
					for i := 0; i < n; i += 17 {
						_, got, e := st.GetObject("b", keys[i])
						mustOK(t, e)
						if !bytes.Equal(got, want[i]) {
							t.Fatal("data changed", i)
						}
					}
					mustOK(t, st.Close())
					t.Logf("MA1402 many=%t mode=%d pair=%d hits=%d held=%d batches=%d ns=%d alloc=%d copied=%d", many, mode, pair, hits, held, batches, dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, r.RecordsCopied)
				}
			}
		})
	}
}
