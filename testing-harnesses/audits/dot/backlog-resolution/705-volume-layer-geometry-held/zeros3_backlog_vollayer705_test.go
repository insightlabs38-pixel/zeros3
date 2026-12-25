package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

var backlogLayer705Limit int64 = volLayerBytes

func layer705Native(t *testing.T, root, source, medium, profile string, block, round int, limit int64) {
	t.Helper()
	raw, e := os.ReadFile(source)
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	var dir string
	if medium == "tmpfs" {
		dir = t.TempDir()
	} else {
		dir, e = os.MkdirTemp(root, "vollayer705-owned-")
		if e != nil {
			t.Fatal(e)
		}
		defer os.RemoveAll(dir)
	}
	backlogLayer705Limit = limit
	defer func() { backlogLayer705Limit = volLayerBytes }()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	size, request, flushEvery := 40<<20, 1<<20, 0
	if profile == "small-flushed" {
		size, request, flushEvery = 8<<20, 4096, 64
	}
	v, e := s.VolumeCreate(int64(size), VolumeGeometry{Block: block})
	if e != nil {
		t.Fatal(e)
	}
	d, e := s.VolumeOpenSession(v.Volume, v.Gen, [16]byte{7, 0, 5})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	want := make([]byte, size)
	// Keep input identical across all limits and both rounds of a given profile.
	var walls []time.Duration
	var peak int64
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	at := time.Now()
	for i := 0; i < size/request; i++ {
		off := i * request
		from := i * 277019 % (len(raw) - request + 1)
		copy(want[off:off+request], raw[from:from+request])
		start := time.Now()
		if n, e := d.WriteAt(want[off:off+request], int64(off)); e != nil || n != request {
			t.Fatal(n, e)
		}
		if flushEvery > 0 && (i+1)%flushEvery == 0 {
			if e = d.Flush(); e != nil {
				t.Fatal(e)
			}
		}
		walls = append(walls, time.Since(start))
		d.mu.RLock()
		n := d.a.bytes(d.geo.block())
		if d.f != nil {
			n += d.f.bytes(d.geo.block())
		}
		d.mu.RUnlock()
		peak = max(peak, n)
	}
	p, seq, e := d.Publish()
	if e != nil {
		t.Fatal(e)
	}
	elapsed := time.Since(at)
	st := d.Stats()
	runtime.ReadMemStats(&after)
	if e = d.Close(); e != nil {
		t.Fatal(e)
	}
	slices.Sort(walls)
	t.Logf("vollayer705 medium=%s source=%s profile=%s block=%d round=%d limit=%d total=%d peak_logical_staged=%d seq=%d checkpoints=%d stalls=%d flushes=%d log_bytes=%d new_blocks=%d new_nodes=%d wall=%s write_p50=%s write_p95=%s alloc=%d", medium, filepath.Base(source), profile, block, round, limit, size, peak, seq, st.Checkpoints, st.Stalls, st.Flushes, st.LogBytes, st.BlockBytes, st.NodeBytes, elapsed, walls[len(walls)/2], walls[(len(walls)-1)*95/100], after.TotalAlloc-before.TotalAlloc)
	r, e := s.VolumeOpenReader(v.Volume, p.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	got := make([]byte, 1<<20)
	for off := 0; off < size; off += len(got) {
		n, e := r.ReadAt(got, int64(off))
		if e != nil && e != io.EOF || n != len(got) || !bytes.Equal(got, want[off:off+n]) {
			t.Fatal("exact native target", off, n, e)
		}
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native deep exact", e, v.Issues)
	}
}
func TestBacklogNativeVolumeLayer705(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_705_ROOT")
	for _, media := range []string{"tmpfs", "ext4"} {
		for _, source := range []string{filepath.Join(root, "fused684-study/qkv.safetensors"), filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt")} {
			for _, p := range []struct {
				name          string
				block, rounds int
			}{{"large-final", 4096, 2}, {"large-final", 65536, 1}, {"small-flushed", 4096, 1}} {
				for r := 0; r < p.rounds; r++ {
					limits := []int64{4 << 20, 8 << 20, 16 << 20, 32 << 20}
					if r%2 != 0 {
						slices.Reverse(limits)
					}
					for _, limit := range limits {
						t.Run(fmt.Sprintf("%s/%s/%s/%d/round%d/limit%d", media, filepath.Base(source), p.name, p.block, r, limit), func(t *testing.T) { layer705Native(t, root, source, media, p.name, p.block, r, limit) })
					}
				}
			}
		}
	}
}
