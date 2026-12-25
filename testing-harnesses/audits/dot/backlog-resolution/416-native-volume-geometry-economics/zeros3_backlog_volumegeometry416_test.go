package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func vg416Size(t *testing.T, dir string) (int64, int64) {
	t.Helper()
	var l, p int64
	if e := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		f, e := d.Info()
		if e != nil {
			return e
		}
		l += f.Size()
		p += f.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return l, p
}
func vg416Verify(t *testing.T, s *Store) {
	t.Helper()
	r, e := s.Verify(true)
	if e != nil || !r.OK() {
		t.Fatal(e, r.Issues)
	}
}
func vg416Read(t *testing.T, s *Store, vol string, gen uint64, want []byte, bench bool) {
	t.Helper()
	r, e := s.VolumeOpenReader(vol, gen)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	p := make([]byte, len(want))
	n, e := r.ReadAt(p, 0)
	if e != nil || n != len(want) || !bytes.Equal(p, want) {
		t.Fatal("native full", e, n)
	}
	if !bench {
		return
	}
	for _, size := range []int{4096, 1 << 20} {
		for rep := range 3 {
			buf := make([]byte, size)
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			for i := range 48 {
				off := int64((i*97123 + 1913) % (len(want) - size))
				n, e := r.ReadAt(buf, off)
				if e != nil || n != size || !bytes.Equal(buf, want[off:off+int64(size)]) {
					t.Fatal("native range", e, n)
				}
			}
			wall := time.Since(at)
			runtime.ReadMemStats(&z)
			t.Logf("geometry=%d gen=%d size=%d rep=%d reads=48 wall=%s alloc=%d", r.root.Block, gen, size, rep, wall, z.TotalAlloc-a.TotalAlloc)
		}
	}
}
func TestBacklogVolumeGeometry416(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct{ name, path string }{{"ELF", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"}, {"CLDR", "ingest84/corpus/real-cldr-crd-concat"}} {
		raw, e := os.ReadFile(filepath.Join(root, f.path))
		if e != nil {
			t.Fatal(e)
		}
		raw = raw[:8<<20]
		for _, block := range []int{4 << 10, 16 << 10, 64 << 10, 256 << 10} {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", "source", ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
				t.Fatal(e)
			}
			l0, p0 := vg416Size(t, dir)
			at := time.Now()
			v, e := s.VolumeImportObject("b", "source", VolumeGeometry{Block: block})
			if e != nil {
				t.Fatal(e)
			}
			imp := time.Since(at)
			if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
				t.Fatal(e)
			}
			l1, p1 := vg416Size(t, dir)
			vg416Read(t, s, v.Volume, v.Gen, raw, true)
			next := bytes.Clone(raw)
			w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
			if e != nil {
				t.Fatal(e)
			}
			at = time.Now()
			for i := range 32 {
				off := int64(i*241133 + 123)
				q := next[off : off+4096]
				for j := range q {
					q[j] ^= byte(1 + i%15)
				}
				if _, e = w.WriteAt(q, off); e != nil {
					t.Fatal(e)
				}
			}
			n, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			w.Close()
			edit := time.Since(at)
			if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
				t.Fatal(e)
			}
			l2, p2 := vg416Size(t, dir)
			vg416Read(t, s, v.Volume, n.Gen, next, true)
			vg416Read(t, s, v.Volume, v.Gen, raw, false)
			vg416Verify(t, s)
			t.Logf("family=%s block=%d source_logical=%d source_allocated=%d initial_added_logical=%d initial_added_allocated=%d history_added_logical=%d history_added_allocated=%d import=%s edit=%s", f.name, block, l0, p0, l1-l0, p1-p0, l2-l1, p2-p1, imp, edit)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			vg416Read(t, s, v.Volume, v.Gen, raw, false)
			vg416Read(t, s, v.Volume, n.Gen, next, false)
			vg416Verify(t, s)
			s.Close()
		}
	}
}
