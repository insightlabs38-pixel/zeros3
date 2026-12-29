package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogNativeHostExtentImport3918(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var pins []struct {
		Mode, SHA string
		Size      int64
		State     struct {
			Allocated int64
			Seek      [][]int64
			Extents   []struct {
				Offset, Length int64
				Unwritten      bool
			}
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3918/out/producer.json")
	must(e)
	must(json.Unmarshal(b, &pins))
	if len(pins) != 3 {
		t.Fatal("actual inputs")
	}
	base := os.Getenv("ZS3918_INPUT")
	if base == "" {
		t.Fatal("inputs")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	roots := map[string]*VolumeRoot{}
	for _, p := range pins {
		path := filepath.Join(base, p.Mode+".bin")
		f, e := os.Open(path)
		must(e)
		stat, e := f.Stat()
		must(e)
		if stat.Size() != p.Size {
			t.Fatal("source size")
		}
		var spans [][]int64
		must(volDataRegions(f, p.Size, func(off, n int64) error { spans = append(spans, []int64{off, off + n}); return nil }))
		if !reflect.DeepEqual(spans, p.State.Seek) {
			t.Fatal("actual seek state", p.Mode, spans, p.State.Seek)
		}
		if p.Mode != "explicit" {
			roots[p.Mode], e = s.VolumeImport(f, p.Size, VolumeGeometry{Block: 4096, Fanout: 64})
			must(e)
		} else {
			w, e := s.volumeCreateWriter(p.Size, VolumeGeometry{Block: 4096, Fanout: 64})
			must(e)
			for _, x := range p.State.Extents {
				if x.Unwritten {
					must(w.WriteZeroes(x.Offset, x.Length))
					continue
				}
				v := make([]byte, x.Length)
				n, e := f.ReadAt(v, x.Offset)
				must(e)
				if int64(n) != x.Length {
					t.Fatal("short source")
				}
				n, e = w.WriteAt(v, x.Offset)
				must(e)
				if int64(n) != x.Length {
					t.Fatal("short write")
				}
			}
			roots[p.Mode], e = w.Commit()
			must(e)
			must(w.Close())
		}
		must(f.Close())
		must(os.Remove(path))
	}
	expected := map[string][]VolumeExtent{
		"cold":     {{Off: 3 << 20, Len: 1 << 18, Zero: true}, {Off: 5 << 20, Len: 1 << 18}},
		"warm":     {{Off: 1 << 20, Len: 1 << 18, Zero: true}, {Off: 3 << 20, Len: 1 << 18, Zero: true}, {Off: 5 << 20, Len: 1 << 18}},
		"explicit": {{Off: 1 << 20, Len: 1 << 18, Zero: true}, {Off: 3 << 20, Len: 1 << 18, Zero: true}, {Off: 5 << 20, Len: 1 << 18}},
	}
	for _, p := range pins {
		root := roots[p.Mode]
		r, e := s.VolumeOpenReader(root.Volume, root.Gen)
		must(e)
		var ext []VolumeExtent
		must(r.Extents(func(x VolumeExtent) error { ext = append(ext, x); return nil }))
		if !reflect.DeepEqual(ext, expected[p.Mode]) {
			t.Fatal("native allocation state", p.Mode, ext, expected[p.Mode])
		}
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(r, 0, p.Size))
		must(e)
		if n != p.Size || fmt.Sprintf("%x", h.Sum(nil)) != p.SHA {
			t.Fatal("byte exact", p.Mode)
		}
		must(r.Close())
		t.Logf("actual root mode=%s sourceAllocated=%d nativeExtents=%+v logical=%d source retired", p.Mode, p.State.Allocated, ext, n)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
