package main

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA1407ProofBorrow(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, c := range []struct {
		name     string
		n, width int
		target   int64
		raw      bool
	}{
		{"small-dense", 1800, 1024, 256 << 10, false},
		{"large-coded", 160, 131072, 8 << 20, false},
		{"large-raw", 160, 131072, 8 << 20, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range c.n {
				k := fmt.Sprintf("k/%07d", i)
				body := df72Text(i+8700, c.width)
				if c.raw {
					body = b4Body(i+8700, c.width)
				}
				_, e = s.PutObject("b", k, body, "text/plain", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			r, e := repackStore(root, repackOptions{TargetBytes: c.target, MaxLivePercent: 100, Recompress: true, Compress: true})
			mustOK(t, e)
			if r.PacksWritten == 0 {
				t.Fatal("no physical rewrite")
			}
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			v, e := s.Verify(true)
			mustOK(t, e)
			if !v.OK() {
				t.Fatal("deep verify")
			}
			type expected struct {
				path, id string
				entries  []packEntry
			}
			expectedFiles := []expected{}
			for _, p := range s.packSnap().packs {
				f, rec, e := verifyPackFile(p.path)
				mustOK(t, e)
				expectedFiles = append(expectedFiles, expected{p.path, f.id, rec})
			}
			defer ma1405SizedProof.Store(false)
			defer ma1407Borrow.Store(false)
			for pair := range 7 {
				for slot := range 3 {
					mode := (pair + slot) % 3
					ma1405SizedProof.Store(mode > 0)
					ma1407Borrow.Store(mode == 2)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0 := time.Now()
					for _, xf := range expectedFiles {
						f, items, e := verifyPackFile(xf.path)
						mustOK(t, e)
						if f.id != xf.id || !slices.Equal(items, xf.entries) {
							t.Fatal("file proof changed", xf.path)
						}
					}
					dt := time.Since(t0)
					runtime.ReadMemStats(&b)
					t.Logf("MA1407 lane=%s mode=%d pair=%d packs=%d ns=%d alloc=%d", c.name, mode, pair, len(expectedFiles), dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
