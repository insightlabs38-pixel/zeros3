package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func bytes1745(root string) (int64, error) {
	var n int64
	e := filepath.WalkDir(root, func(_ string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() {
			x, e := d.Info()
			if e != nil {
				return e
			}
			if x.Mode().IsRegular() {
				n += x.Size()
			}
		}
		return nil
	})
	return n, e
}
func TestBacklogNativeCapturePruneScale1745(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, count := range []int{64, 128} {
		for _, safe := range []bool{false, true} {
			root := t.TempDir()
			s, e := OpenStore(root)
			ok(e)
			for _, b := range []string{"left", "right"} {
				ok(s.CreateBucket(b))
			}
			series := newUUIDv7()
			var records []*CaptureResult
			for i := range count {
				for j, b := range []string{"left", "right"} {
					off := (i*2 + j) * 4096
					_, e = s.PutObject(b, "file", src[off:off+4096], "", nil)
					ok(e)
				}
				req := CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}
				if i == 0 {
					req.New = true
					req.Name = "scale"
					req.Members = []CaptureMember{{Name: "left", Kind: "snapshot", Bucket: "left"}, {Name: "right", Kind: "snapshot", Bucket: "right"}}
				}
				r, e := s.CaptureTake(req, func() {})
				ok(e)
				records = append(records, r)
			}
			s.sealSegments()
			before, e := bytes1745(root)
			ok(e)
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			var r CapturePruned
			if safe {
				r, e = s.CapturePrune(series, 8)
			} else {
				r, e = s.capturePrune(series, 8)
			}
			ok(e)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			if r.Captures != count-8 || r.Snapshots != 2*(count-8) || r.Kept != 0 || r.Pending != 0 || r.Changed != 0 {
				t.Fatal("prune counts", safe, r)
			}
			for i := count - 8; i < count; i++ {
				c, e := s.CaptureAt(series, records[i].Generation, true)
				ok(e)
				if len(c.Missing) != 0 || c.Commitment != records[i].Commitment {
					t.Fatal("retained record", i)
				}
				for j, m := range c.Members {
					f, e := s.SnapshotOpenFile(m.ID, "file")
					ok(e)
					p := make([]byte, 4096)
					n, e := f.ReadAt(p, 0)
					off := (i*2 + j) * 4096
					if n != len(p) || e != nil || !bytes.Equal(p, src[off:off+4096]) {
						t.Fatal("retained body", i, j)
					}
				}
			}
			s.sealSegments()
			after, e := bytes1745(root)
			ok(e)
			v, e := s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("prune1745 captures=%d safe=%t removed=%d snapshots=%d elapsed_ns=%d alloc=%d raw_files_before=%d raw_files_after=%d", count, safe, r.Captures, r.Snapshots, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, before, after)
			ok(s.Close())
		}
	}
}
