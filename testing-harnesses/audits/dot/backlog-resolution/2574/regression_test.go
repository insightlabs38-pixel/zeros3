package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestBacklogN5RawSpanCost2574(t *testing.T) {
	type file struct {
		SHA   string
		Bytes int64
	}
	type query struct{ Kind, Region, SHA string }
	type row struct {
		Name, Path string
		Stage      int
		Files      map[string]file
		Queries    []query
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []row
	for _, id := range []string{"2557", "2564"} {
		b, e := os.ReadFile("/tmp/zs-resume/studies/" + id + "/fixtures.json")
		must(e)
		var r []row
		must(json.Unmarshal(b, &r))
		for _, x := range r {
			if x.Stage == 0 && (x.Name == "raw" || x.Name == "large-raw" || x.Name == "rank8") {
				rows = append(rows, x)
			}
		}
	}
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			root, e := s.FileTreeCreate()
			must(e)
			w, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			for path, x := range r.Files {
				b, e := os.ReadFile(filepath.Join(r.Path, path))
				must(e)
				if int64(len(b)) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
					t.Fatal("pin", path)
				}
				name := "/dataset/" + path
				must(w.MkdirAll(filepath.Dir(name), 0700))
				f, e := w.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
				must(e)
				n, e := f.WriteAt(b, 0)
				must(e)
				if n != len(b) {
					t.Fatal("put")
				}
				must(f.Close())
			}
			root, e = w.Commit()
			must(e)
			must(w.Close())
			s.sealSegments()
			for _, q := range r.Queries {
				if q.Kind != "full" && q.Kind != "point" && q.Kind != "edge" && q.Kind != "step" && q.Kind != "stepped" {
					continue
				}
				full := func() ([]byte, error) {
					b, _, e := s.N5Read(context.Background(), root.Tree, root.Gen, "/dataset", q.Region, false)
					return b, e
				}
				span := func() ([]byte, error) {
					v, e := s.n5Open(root.Tree, root.Gen, "/dataset")
					if e != nil {
						return nil, e
					}
					defer v.rd.Close()
					sel, e := n5Selection(q.Region, v.info.Shape, true)
					if e != nil {
						return nil, e
					}
					b, _, _, e := rawN5Span2567(v, context.Background(), sel)
					return b, e
				}
				for _, fn := range []func() ([]byte, error){full, span} {
					b, e := fn()
					must(e)
					if fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
						t.Fatal("selected pin")
					}
				}
				for trial := 0; trial < 3; trial++ {
					funcs := []func() ([]byte, error){full, span}
					labels := []string{"full", "span"}
					if trial%2 == 1 {
						funcs[0], funcs[1] = funcs[1], funcs[0]
						labels[0], labels[1] = labels[1], labels[0]
					}
					for i, fn := range funcs {
						var a, b runtime.MemStats
						runtime.GC()
						runtime.ReadMemStats(&a)
						start := time.Now()
						const repeats = 15
						var n int
						for j := 0; j < repeats; j++ {
							out, e := fn()
							must(e)
							n += len(out)
						}
						elapsed := time.Since(start)
						runtime.ReadMemStats(&b)
						t.Logf("actual warm raw %s %s trial=%d %s ns/query=%d allocated/query=%d selected=%d", r.Name, q.Kind, trial, labels[i], elapsed.Nanoseconds()/repeats, (b.TotalAlloc-a.TotalAlloc)/repeats, n/repeats)
					}
				}
			}
		})
	}
}

// Test-only N5 raw range experiment. Read the regular block header and one
// bounding F-order source interval for each selected cell; the exact physical
// file extent independently validates the regular raw body length.
func rawN5Span2567(v *n5View, ctx context.Context, s arraySel) ([]byte, int64, int64, error) {
	n := arrayProd(s.count)
	if n > arrayMaxRead/int64(v.dt.size) {
		return nil, 0, 0, arrayErr("buffer")
	}
	out := make([]byte, n*int64(v.dt.size))
	if n == 0 {
		return out, 0, 0, nil
	}
	nd := len(s.count)
	coord, k0, cnt, at := make([]int64, nd), make([]int64, nd), make([]int64, nd), make([]int64, nd)
	dstStride := arrayStrides(s.count)
	unit := int64(v.dt.size)
	var logical, calls int64
	var visit func(int) error
	visit = func(axis int) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		if axis == nd {
			path := v.info.Path
			for i, c := range coord {
				if i > 0 {
					path += "/"
				}
				path += strconv.FormatInt(c, 10)
			}
			f, e := v.rd.Open(path)
			if errors.Is(e, fs.ErrNotExist) {
				return nil
			}
			if e != nil {
				return e
			}
			h := 4 + 4*nd
			head := make([]byte, h)
			read := func(b []byte, off int64) error {
				nn, e := f.ReadAt(b, off)
				logical += int64(nn)
				calls++
				if e != nil || nn != len(b) {
					return fmt.Errorf("raw range read %d/%d: %v", nn, len(b), e)
				}
				return nil
			}
			if e = read(head, 0); e != nil {
				return e
			}
			if binary.BigEndian.Uint16(head) != 0 || int(binary.BigEndian.Uint16(head[2:])) != nd {
				return arrayErr("N5 header")
			}
			stride := make([]int64, nd)
			total := int64(1)
			var lo, hi int64
			for i, c := range coord {
				sh := int64(binary.BigEndian.Uint32(head[4+4*i:]))
				visible := min(v.info.Chunks[i], v.info.Shape[i]-c*v.info.Chunks[i])
				if sh < visible || sh > v.info.Chunks[i] {
					return arrayErr("N5 edge")
				}
				stride[i] = total
				total *= sh
				lo += at[i] * stride[i]
				hi += (at[i] + (cnt[i]-1)*s.step[i]) * stride[i]
			}
			if int64(h)+total*unit != f.Info.Size {
				return arrayErr("N5 raw body extent")
			}
			if lo < 0 || hi < lo || hi >= total {
				return arrayErr("N5 raw selected extent")
			}
			b := make([]byte, (hi-lo+1)*unit)
			if e = read(b, int64(h)+lo*unit); e != nil {
				return e
			}
			arraySwap(b, v.dt.unit())
			return arrayEach(cnt, func(_ int64, p []int64) error {
				var src, dst int64
				for j, x := range p {
					src += (at[j] + x*s.step[j]) * stride[j]
					dst += (k0[j] + x) * dstStride[j]
				}
				src = (src - lo) * unit
				dst *= unit
				copy(out[dst:dst+unit], b[src:src+unit])
				return nil
			})
		}
		c := v.info.Chunks[axis]
		for k := int64(0); k < s.count[axis]; {
			x := s.start[axis] + k*s.step[axis]
			coord[axis] = x / c
			at[axis] = x % c
			k0[axis] = k
			cnt[axis] = min(s.count[axis]-k, 1+(c-1-at[axis])/s.step[axis])
			if e := visit(axis + 1); e != nil {
				return e
			}
			k += cnt[axis]
		}
		return nil
	}
	e := visit(0)
	return out, logical, calls, e
}
