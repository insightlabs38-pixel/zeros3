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

func TestMA1408VerifiedIndex(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, c := range []struct {
		name     string
		n, width int
		target   int64
	}{
		{"many-small", 3200, 1024, 256 << 10},
		{"many-large", 192, 131072, 2 << 20},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			src, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, src.CreateBucket("b"))
			want := make([][]byte, c.n)
			for i := range want {
				want[i] = df72Text(i+7200, c.width)
				_, e = src.PutObject("b", fmt.Sprintf("k/%06d", i), want[i], "text/plain", nil)
				mustOK(t, e)
			}
			src.sealSegments()
			mustOK(t, src.Close())
			defer ma1408ExpectedIndex.Store(false)
			for pair := range 5 {
				var old []string
				for slot := range 2 {
					mode := (pair + slot) % 2
					dir := t.TempDir()
					copyTreeT(t, root, dir)
					ma1408ExpectedIndex.Store(mode == 1)
					ma1408VerifiedEntries.Store(0)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					r, e := repackStore(dir, repackOptions{TargetBytes: c.target, MaxLivePercent: 100, Recompress: true, Compress: true})
					dt := time.Since(start)
					runtime.ReadMemStats(&b)
					ma1408ExpectedIndex.Store(false)
					mustOK(t, e)
					if r.PacksWritten < 2 {
						t.Fatal("needs multiple staged packs")
					}
					verified := ma1408VerifiedEntries.Load()
					if mode == 1 && verified <= 0 {
						t.Fatal("expected-index proof inactive", verified)
					}
					st, e := OpenStore(dir)
					mustOK(t, e)
					v, e := st.Verify(true)
					mustOK(t, e)
					if !v.OK() {
						t.Fatal("verify")
					}
					names := []string{}
					for _, p := range st.packSnap().packs {
						names = append(names, filepath.Base(p.path))
					}
					slices.Sort(names)
					if slot == 0 {
						old = names
					} else if !slices.Equal(old, names) {
						t.Fatal("pack bytes changed")
					}
					for i := range want {
						if i%19 != 0 {
							continue
						}
						_, got, e := st.GetObject("b", fmt.Sprintf("k/%06d", i))
						mustOK(t, e)
						if !bytes.Equal(got, want[i]) {
							t.Fatal("object changed", i)
						}
					}
					mustOK(t, st.Close())
					t.Logf("MA1408 lane=%s mode=%d pair=%d ns=%d alloc=%d verified_index_entries=%d", c.name, mode, pair, dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, verified)
				}
			}
		})
	}
}
