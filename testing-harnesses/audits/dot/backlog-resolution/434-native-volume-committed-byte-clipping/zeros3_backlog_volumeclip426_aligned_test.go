package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func vca426CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}
func TestBacklogVolumeClip426AlignedHoldout(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	raw = raw[:4<<20]
	for _, g := range []int{4096, 65536, 262144} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		v, e := s.VolumeImport(bytes.NewReader(raw), int64(len(raw)), VolumeGeometry{Block: g})
		if e != nil {
			t.Fatal(e)
		}
		r, e := s.VolumeOpenReader(v.Volume, v.Gen)
		if e != nil {
			t.Fatal(e)
		}
		rows, e := r.view.rows(0, r.root.geo.blocks(int64(len(raw))))
		if e != nil {
			t.Fatal(e)
		}
		p := make([]byte, len(raw))
		for rep := range 7 {
			for j := range 2 {
				candidate := (j+rep)%2 == 1
				runtime.GC()
				var x, y runtime.MemStats
				runtime.ReadMemStats(&x)
				at, cpu := time.Now(), vca426CPU()
				for range 24 {
					if candidate {
						e = r.view.readBlocks(p, 0, rows)
					} else {
						e = r.view.readBlocks426Stock(p, 0, rows)
					}
					if e != nil {
						t.Fatal(e)
					}
				}
				wall, used := time.Since(at), vca426CPU()-cpu
				runtime.ReadMemStats(&y)
				if !bytes.Equal(p, raw) {
					t.Fatal("aligned exact")
				}
				t.Logf("geometry=%d rows=%d rep=%d native=%t reads=24 cpu=%s wall=%s alloc=%d", g, len(rows), rep, candidate, used, wall, y.TotalAlloc-x.TotalAlloc)
			}
		}
		r.Close()
		if v, e := s.Verify(true); e != nil || !v.OK() {
			t.Fatal(e, v.Issues)
		}
		s.Close()
	}
}
