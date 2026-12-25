package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

type diff678Span struct{ lo, hi uint64 }

func diff678Add(out []diff678Span, lo, hi uint64) []diff678Span {
	if lo >= hi {
		return out
	}
	if len(out) > 0 && lo <= out[len(out)-1].hi {
		out[len(out)-1].hi = max(out[len(out)-1].hi, hi)
		return out
	}
	return append(out, diff678Span{lo, hi})
}
func diff678Stock(now, was *VolumeReader) ([]diff678Span, int, error) {
	var out []diff678Span
	windows := 0
	const window = 1 << 14
	for b := uint64(0); ; {
		at, ok, e := now.view.next(b)
		at2, ok2, e2 := was.view.next(b)
		if e != nil {
			return nil, windows, e
		}
		if e2 != nil {
			return nil, windows, e2
		}
		if !ok && !ok2 {
			break
		}
		if !ok || ok2 && at2 < at {
			at = at2
		}
		b = at/window*window + window
		n, e := now.view.rows(at, b)
		if e != nil {
			return nil, windows, e
		}
		o, e := was.view.rows(at, b)
		if e != nil {
			return nil, windows, e
		}
		windows++
		archiveVolDiff(n, o, at, b, func(x volRow) { out = diff678Add(out, x.start, x.end()) })
	}
	return out, windows, nil
}
func diff678Overlay(now, was *VolumeReader) (out []diff678Span, windows int, eligible bool, err error) {
	if now.root.tree != was.root.tree || now.root.geo != was.root.geo || now.root.Size != was.root.Size {
		out, windows, err = diff678Stock(now, was)
		return out, windows, false, err
	}
	p := 0
	for p < len(now.root.runs) && p < len(was.root.runs) && now.root.runs[p] == was.root.runs[p] {
		p++
	}
	var ranges []diff678Span
	for _, runs := range [][][]volRow{now.view.runs[p:], was.view.runs[p:]} {
		for _, run := range runs {
			for _, r := range run {
				ranges = append(ranges, diff678Span{r.start, r.end()})
			}
		}
	}
	slices.SortFunc(ranges, func(a, b diff678Span) int {
		if a.lo < b.lo {
			return -1
		}
		if a.lo > b.lo {
			return 1
		}
		return 0
	})
	var union []diff678Span
	for _, r := range ranges {
		union = diff678Add(union, r.lo, r.hi)
	}
	const window = 1 << 14
	for _, r := range union {
		for at := r.lo; at < r.hi; {
			end := min(r.hi, at/window*window+window)
			n, e := now.view.rows(at, end)
			if e != nil {
				return nil, windows, true, e
			}
			o, e := was.view.rows(at, end)
			if e != nil {
				return nil, windows, true, e
			}
			windows++
			archiveVolDiff(n, o, at, end, func(x volRow) { out = diff678Add(out, x.start, x.end()) })
			at = end
		}
	}
	return out, windows, true, nil
}
func TestBacklogNativeVolumeChanged685(t *testing.T) {
	src, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_678_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(src) < 1<<20 {
		t.Fatal(e)
	}
	for _, sparse := range []bool{true, false} {
		t.Run(fmt.Sprintf("sparse-%t", sparse), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			const blocks = 8192
			const bs = 4096
			stride := int64(2)
			if sparse {
				stride = 16384
			}
			initial, e := s.VolumeCreate(int64(blocks)*stride*bs+bs, VolumeGeometry{Block: bs, Fanout: 64})
			if e != nil {
				t.Fatal(e)
			}
			w, e := s.VolumeOpenWriter(initial.Volume, 0)
			if e != nil {
				t.Fatal(e)
			}
			body := func(i int) []byte { at := (i * 4093) % (len(src) - bs); return src[at : at+bs] }
			for i := 0; i < blocks; i++ {
				if _, e = w.WriteAt(body(i), int64(i)*stride*bs); e != nil {
					t.Fatal(i, e)
				}
			}
			a, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			if a.tree.n == 0 {
				t.Fatal("expected actual persisted native tree")
			}
			edits := []int{7, 99, 1024, 2047, 4096, 8191}
			for j, i := range edits {
				at := int64(i) * stride * bs
				switch j % 3 {
				case 0:
					_, e = w.WriteAt(body(i+blocks), at)
				case 1:
					e = w.Discard(at, bs)
				case 2:
					e = w.WriteZeroes(at, bs)
				}
				if e != nil {
					t.Fatal(e)
				}
			}
			b, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			if e = w.Close(); e != nil {
				t.Fatal(e)
			}
			was, e := s.VolumeOpenReader(a.Volume, a.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer was.Close()
			now, e := s.VolumeOpenReader(a.Volume, b.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer now.Close()
			var original []diff678Span
			for rep := 0; rep < 3; rep++ {
				for j := 0; j < 2; j++ {
					arm := (rep + j) % 2
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					at := time.Now()
					var got []diff678Span
					var windows int
					var eligible bool
					if arm == 0 {
						got, windows, e = diff678Stock(now, was)
						original = got
					} else {
						eligible = now.root.tree == was.root.tree
						e = now.ChangedExtents(was, func(r VolumeChangedRange) error {
							got = append(got, diff678Span{uint64(r.Off / bs), uint64((r.Off + r.Len) / bs)})
							return nil
						})
						windows = -1
						if !reflect.DeepEqual(original, got) {
							t.Fatal("exact native changed block ranges", original, got)
						}
					}
					if e != nil {
						t.Fatal(e)
					}
					runtime.ReadMemStats(&m1)
					var n uint64
					for _, r := range got {
						n += r.hi - r.lo
					}
					if n != uint64(len(edits)) {
						t.Fatal("expected exact state changes", n, got)
					}
					t.Logf("volume_diff sparse=%t rep=%d arm=%d eligible=%t tree_identical=%t base_runs=%d target_runs=%d windows=%d ranges=%d blocks=%d wall=%s alloc=%d", sparse, rep, arm, eligible, a.tree == b.tree, len(a.runs), len(b.runs), windows, len(got), n, time.Since(at), m1.TotalAlloc-m0.TotalAlloc)
				}
			}
			for j, i := range edits {
				at := int64(i) * stride * bs
				x, y := make([]byte, bs), make([]byte, bs)
				if _, e = was.ReadAt(x, at); e != nil || !bytes.Equal(x, body(i)) {
					t.Fatal("base exact", e)
				}
				if _, e = now.ReadAt(y, at); e != nil {
					t.Fatal(e)
				}
				want := body(i + blocks)
				if j%3 != 0 {
					want = make([]byte, bs)
				}
				if !bytes.Equal(y, want) {
					t.Fatal("target exact", i)
				}
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal("native deep", e, v.Issues)
			}
		})
	}
}
