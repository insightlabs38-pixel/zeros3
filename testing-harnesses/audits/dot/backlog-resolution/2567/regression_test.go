package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

func TestBacklogNativeN5RawSpan2567(t *testing.T) {
	type file struct {
		SHA   string
		Bytes int64
	}
	type query struct {
		Kind, Region, SHA string
		Shape             []int64
	}
	type frame struct {
		Name, Path, Dtype string
		Stage             int
		Files             map[string]file
		Queries           []query
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []frame
	for _, name := range []string{"/tmp/zs-resume/studies/2557/fixtures.json", "/tmp/zs-resume/studies/2559/fixtures.json", "/tmp/zs-resume/studies/2562/datasets.json", "/tmp/zs-resume/studies/2564/fixtures.json"} {
		b, e := os.ReadFile(name)
		must(e)
		var f []frame
		must(json.Unmarshal(b, &f))
		rows = append(rows, f...)
	}
	groups := map[string][]frame{}
	for _, r := range rows {
		raw, e := os.ReadFile(filepath.Join(r.Path, "attributes.json"))
		must(e)
		var m struct{ Compression struct{ Type string } }
		must(json.Unmarshal(raw, &m))
		if m.Compression.Type == "raw" {
			groups[r.Name] = append(groups[r.Name], r)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(groups)) {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			s, e := OpenStore(home)
			must(e)
			defer s.Close()
			root, e := s.FileTreeCreate()
			must(e)
			prior := map[string]file{}
			var previous *FileTreeRoot
			var previousQuery query
			read := func(rd *FileTreeReader, path string) ([]byte, error) {
				f, e := rd.Open(path)
				if e != nil {
					return nil, e
				}
				if f.Info.Size < 0 || f.Info.Size > arrayMaxChunk+1<<20 {
					return nil, fmt.Errorf("native source size")
				}
				b := make([]byte, f.Info.Size)
				n, e := f.ReadAt(b, 0)
				if n != len(b) || e != nil {
					return nil, fmt.Errorf("native source read: %v", e)
				}
				return b, nil
			}
			for _, r := range groups[name] {
				w, e := s.FileTreeOpen(root.Tree, root.Gen)
				must(e)
				must(w.MkdirAll("/dataset", 0700))
				for name := range prior {
					if _, ok := r.Files[name]; !ok {
						must(w.Remove("/dataset/" + name))
					}
				}
				for _, k := range slices.Sorted(maps.Keys(r.Files)) {
					f := r.Files[k]
					b, e := os.ReadFile(filepath.Join(r.Path, k))
					must(e)
					if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
						t.Fatal("producer pin", k)
					}
					if prior[k].SHA == f.SHA {
						continue
					}
					dest := "/dataset/" + k
					must(w.MkdirAll(filepath.Dir(dest), 0700))
					o, e := w.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
					must(e)
					n, e := o.WriteAt(b, 0)
					must(e)
					if n != len(b) {
						t.Fatal("native write")
					}
					must(o.Close())
				}
				root, e = w.Commit()
				must(e)
				must(w.Close())
				s.sealSegments()
				rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
				must(e)
				for k, f := range r.Files {
					b, e := read(rd, "/dataset/"+k)
					must(e)
					if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
						t.Fatal("native immutable source file", k)
					}
				}
				info, e := s.N5Inspect(root.Tree, root.Gen, "/dataset")
				must(e)
				if info.Generation != root.Gen || info.Commitment == "" {
					t.Fatal("source identity", info)
				}
				for _, q := range r.Queries {
					out, st, e := s.N5Read(context.Background(), root.Tree, root.Gen, "/dataset", q.Region, false)
					must(e)
					if fmt.Sprintf("%x", sha256.Sum256(out)) != q.SHA || st.Info.Commitment != info.Commitment {
						t.Fatal("native N5 selected", q, st)
					}
					if q.Kind == "point" || q.Kind == "full" {
						t.Logf("actual %s stage=%d %s selected=%d source=%d files=%d holes=%d", name, r.Stage, q.Kind, len(out), st.SourceBytes, st.SourceFiles, st.MissingBlocks)
					}
					v, e := s.n5Open(root.Tree, root.Gen, "/dataset")
					must(e)
					sel, e := n5Selection(q.Region, v.info.Shape, true)
					must(e)
					span, logical, calls, e := rawN5Span2567(v, context.Background(), sel)
					must(e)
					if !bytes.Equal(span, out) {
						t.Fatal("raw range differs", q)
					}
					t.Logf("actual raw %s %s selected=%d full=%d span=%d reads=%d", name, q.Kind, len(out), st.SourceBytes-v.bytes, logical, calls)
					must(v.rd.Close())

				}
				if previous != nil {
					out, _, e := s.N5Read(context.Background(), previous.Tree, previous.Gen, "/dataset", previousQuery.Region, false)
					must(e)
					if fmt.Sprintf("%x", sha256.Sum256(out)) != previousQuery.SHA {
						t.Fatal("old generation")
					}
				}
				t.Logf("actual %s stage=%d queries=%d", name, r.Stage, len(r.Queries))
				must(rd.Check())
				must(rd.Close())
				prior = r.Files
				previous = root
				previousQuery = r.Queries[1]
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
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
