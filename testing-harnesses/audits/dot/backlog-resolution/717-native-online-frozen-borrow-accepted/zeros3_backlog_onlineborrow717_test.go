package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"testing"
	"time"
)

func volume713Check(t *testing.T, r *VolumeReader, want []byte) {
	t.Helper()
	got := make([]byte, 1<<20)
	for pos := 0; pos < len(want); pos += len(got) {
		n, e := r.ReadAt(got[:min(len(got), len(want)-pos)], int64(pos))
		if (e != nil && e != io.EOF) || n != min(len(got), len(want)-pos) || !bytes.Equal(got[:n], want[pos:pos+n]) {
			t.Fatal("native complete generation", pos, n, e)
		}
	}
}
func volume713Case(t *testing.T, root, source, medium, profile string, block, rep int, borrow bool) {
	raw, e := os.ReadFile(source)
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	dir := t.TempDir()
	if medium == "ext4" {
		dir, e = os.MkdirTemp(root, "onlineborrow713-owned-")
		if e != nil {
			t.Fatal(e)
		}
		defer os.RemoveAll(dir)
	}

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
	d, e := s.VolumeOpenSession(v.Volume, v.Gen, [16]byte{7, 1, 3})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	want := make([]byte, size)
	for i := 0; i < size/request; i++ {
		from := i * 277019 % (len(raw) - request + 1)
		copy(want[i*request:(i+1)*request], raw[from:from+request])
	}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	for i := 0; i < size/request; i++ {
		off := i * request
		n, e := d.WriteAt(want[off:off+request], int64(off))
		if e != nil || n != request {
			t.Fatal(n, e)
		}
		if flushEvery > 0 && (i+1)%flushEvery == 0 {
			if e = d.Flush(); e != nil {
				t.Fatal(e)
			}
		}
		if i%16 == 0 {
			var b [512]byte
			n, e := d.ReadAt(b[:], int64(off))
			if e != nil || n != len(b) || !bytes.Equal(b[:], want[off:off+len(b)]) {
				t.Fatal("acknowledged read", n, e)
			}
		}
	}
	p1, seq1, e := d.Publish()
	if e != nil {
		t.Fatal(e)
	}
	firstWall := time.Since(start)
	runtime.ReadMemStats(&after)
	firstAlloc := after.TotalAlloc - before.TotalAlloc
	old, e := s.VolumeOpenReader(v.Volume, p1.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer old.Close()
	secondWant := bytes.Clone(want)
	runtime.GC()
	runtime.ReadMemStats(&before)
	start = time.Now()
	// Exercise unchanged-drop from already stored extents, while an old generation
	// is pinned. Mixed profile additionally exercises ordinary zero/hole fallback.
	rewrite := min(size, 16<<20)
	for pos := 0; pos < rewrite; pos += request {
		if n, e := d.WriteAt(want[pos:pos+request], int64(pos)); e != nil || n != request {
			t.Fatal(n, e)
		}
	}
	if profile == "small-flushed" {
		if e = d.Discard(2<<20, 64<<10); e != nil {
			t.Fatal(e)
		}
		clear(secondWant[2<<20 : (2<<20)+(64<<10)])
		if e = d.WriteZeroes(4<<20, 64<<10); e != nil {
			t.Fatal(e)
		}
		clear(secondWant[4<<20 : (4<<20)+(64<<10)])
		patch := []byte("partial-write-after-freeze")
		pos := int64((5 << 20) + 123)
		if n, e := d.WriteAt(patch, pos); e != nil || n != len(patch) {
			t.Fatal(n, e)
		}
		copy(secondWant[pos:], patch)
	}
	p2, seq2, e := d.Publish()
	if e != nil {
		t.Fatal(e)
	}
	secondWall := time.Since(start)
	runtime.ReadMemStats(&after)
	secondAlloc := after.TotalAlloc - before.TotalAlloc
	st := d.Stats()
	t.Logf("online717 medium=%s source=%s profile=%s block=%d rep=%d borrow=%v first_wall=%s second_wall=%s first_alloc=%d second_alloc=%d seq1=%d seq2=%d checkpoints=%d stalls=%d blocks=%d nodes=%d log=%d", medium, filepath.Base(source), profile, block, rep, borrow, firstWall, secondWall, firstAlloc, secondAlloc, seq1, seq2, st.Checkpoints, st.Stalls, st.BlockBytes, st.NodeBytes, st.LogBytes)

	if e = d.Close(); e != nil {
		t.Fatal(e)
	}
	volume713Check(t, old, want)
	rd, e := s.VolumeOpenReader(v.Volume, p2.Gen)
	if e != nil {
		t.Fatal(e)
	}
	volume713Check(t, rd, secondWant)
	rd.Close()
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(v, e)
	}
	old.Close()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for j, item := range []*VolumeRoot{p1, p2} {
		r, e := s.VolumeOpenReader(v.Volume, item.Gen)
		if e != nil {
			t.Fatal(e)
		}
		volume713Check(t, r, [][]byte{want, secondWant}[j])
		r.Close()
	}
}
func TestBacklogNativeOnlineBorrow717(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_717_ROOT")
	for _, medium := range []string{"tmpfs", "ext4"} {
		for _, source := range []string{filepath.Join(root, "fused684-study/qkv.safetensors"), filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt")} {
			for _, p := range []struct {
				profile string
				block   int
			}{{"continuous", 4096}, {"continuous", 65536}, {"small-flushed", 4096}} {
				for rep := 0; rep < 2; rep++ {
					for a := 0; a < 1; a++ {
						borrow := true
						t.Run(fmt.Sprintf("%s/%s/%s/%d/%d/%v", medium, filepath.Base(source), p.profile, p.block, rep, borrow), func(t *testing.T) { volume713Case(t, root, source, medium, p.profile, p.block, rep, borrow) })
					}
				}
			}
		}
	}
}
