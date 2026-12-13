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

func TestMA2490ReleaseWholeProofScratch(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	oldSmall := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = oldSmall; ma2476Reuse = false }()
	archive := make([][]byte, 2)
	for i, v := range []string{"8.23.0", "8.24.0"} {
		f, e := os.Open(filepath.Join(os.Getenv("LR735_FIXTURE"), "curl-"+v+".tar.gz"))
		mustOK(t, e)
		r, e := gzip.NewReader(f)
		mustOK(t, e)
		archive[i], e = io.ReadAll(r)
		mustOK(t, e)
		mustOK(t, r.Close())
		mustOK(t, f.Close())
	}
	for _, lane := range []string{"default", "recompressed"} {
		t.Run(lane, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for j, data := range archive {
				_, e = s.PutObject("b", fmt.Sprintf("curl-tar-%d", j), data, "application/octet-stream", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			if lane == "recompressed" {
				_, e = repackStore(dir, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 100, Compress: true, Recompress: true})
				mustOK(t, e)
			}
			s, e = OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			var baseline []byte
			var activation uint64
			for rep := range 4 {
				for j := range 3 {
					arm := (rep + j) % 3
					ma2476Reuse = arm == 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					bytes0 := ma2476Avoided.Load()
					start := time.Now()
					v, e := s.Verify(true)
					ns := time.Since(start).Nanoseconds()
					mustOK(t, e)
					runtime.ReadMemStats(&b)
					if !v.OK() || v.CurrentRootCount != 2 {
						t.Fatalf("Verify wrong: %+v", v)
					}
					data, e := json.Marshal(v)
					mustOK(t, e)
					if baseline == nil {
						baseline = data
					} else if !bytes.Equal(baseline, data) {
						t.Fatal("report changed")
					}
					avoided := ma2476Avoided.Load() - bytes0
					if arm == 2 {
						activation += avoided
					} else if avoided != 0 {
						t.Fatal("stock unexpectedly used scratch")
					}
					t.Logf("MA2490 row lane=%s rep=%d arm=%d ns=%d alloc_bytes=%d allocs=%d stored_reused=%d", lane, rep, arm, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, avoided)
				}
			}
			if lane == "recompressed" && activation == 0 {
				t.Fatal("recompression did not drive the experiment")
			}
		})
	}
}
