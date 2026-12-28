package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type b2SpecialFile2588 struct {
	SHA   string
	Bytes int64
}
type b2SpecialQuery2588 struct {
	Region, SHA, RawSHA string
	Shape               []int64
}
type b2SpecialRow2588 struct {
	Name, Path, Dtype, UninitRegion string
	Stage                           int
	Sparse                          bool
	Offsets                         []uint64
	Files                           map[string]b2SpecialFile2588
	Queries                         []b2SpecialQuery2588
}
type b2SpecialSink2588 struct {
	h           hash.Hash
	n           int64
	max, writes int
}

func (w *b2SpecialSink2588) Write(b []byte) (int, error) {
	n, e := w.h.Write(b)
	w.n += int64(n)
	w.max = max(w.max, n)
	w.writes++
	return n, e
}
func TestBacklogNativeB2NDSpecial2588(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []b2SpecialRow2588
	for _, file := range []string{"fixtures.json", "scalars.json"} {
		b, e := os.ReadFile("/tmp/zs-resume/studies/2587/" + file)
		must(e)
		var x []b2SpecialRow2588
		must(json.Unmarshal(b, &x))
		rows = append(rows, x...)
	}
	groups := map[string][]b2SpecialRow2588{}
	for _, r := range rows {
		groups[r.Name] = append(groups[r.Name], r)
	}
	baseOut := "/workspace/scratch/59970b1bf780/zs-b2nd-native2588"
	must(os.MkdirAll(baseOut, 0700))
	lane, e := os.MkdirTemp(baseOut, "lane-")
	must(e)
	type external struct {
		Path, Dtype, SHA string
		Shape            []int64
	}
	var receipts []external
	for _, name := range slices.Sorted(maps.Keys(groups)) {
		t.Run(name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			root, e := s.FileTreeCreate()
			must(e)
			var prev uint64
			var prevQ b2SpecialQuery2588
			prior := map[string]b2SpecialFile2588{}
			for _, r := range groups[name] {
				w, e := s.FileTreeOpen(root.Tree, root.Gen)
				must(e)
				for k := range prior {
					if _, ok := r.Files[k]; !ok && r.Sparse {
						must(w.Remove("/frame/" + k))
					}
				}
				for k, f := range r.Files {
					var source, target string
					if r.Sparse {
						source = filepath.Join(r.Path, k)
						target = "/frame/" + k
					} else {
						source = r.Path
						target = "/frame"
					}
					b, e := os.ReadFile(source)
					must(e)
					if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
						t.Fatal("actual frame pin", source)
					}
					must(w.MkdirAll(filepath.Dir(target), 0700))
					h, e := w.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
					must(e)
					n, e := h.WriteAt(b, 0)
					must(e)
					if n != len(b) {
						t.Fatal("source write")
					}
					must(h.Close())
				}
				root, e = w.Commit()
				must(e)
				must(w.Close())
				s.sealSegments()
				info, e := s.B2NDInspect(root.Tree, root.Gen, "/frame")
				must(e)
				z, nan, uninit := 0, 0, 0
				for _, o := range r.Offsets {
					switch o {
					case 0x8100000000000000:
						z++
					case 0x8200000000000000:
						nan++
					case 0x8400000000000000:
						uninit++
					}
				}
				if info.VirtualZero != z || info.VirtualNaN != nan || info.Uninitialized != uninit || info.LogicalChunks != len(r.Offsets) {
					t.Fatal("virtual inspection", info, z, nan, uninit)
				}
				for i, q := range r.Queries {
					out, _, e := s.B2NDRead(context.Background(), root.Tree, root.Gen, "/frame", q.Region, false)
					must(e)
					if fmt.Sprintf("%x", sha256.Sum256(out)) != q.SHA {
						t.Fatal("external canonical exact", name, q)
					}
					rd, v, _, _, e := s.b2NDOpen(root.Tree, root.Gen, "/frame")
					must(e)
					sel, e := parseArraySel(q.Region, b2Shape(v.shape), true)
					must(e)
					raw, e := v.readSelection(context.Background(), sel)
					must(e)
					must(rd.Close())
					if fmt.Sprintf("%x", sha256.Sum256(raw)) != q.RawSHA {
						t.Fatal("external raw producer exact", name, q)
					}
					if i == 0 {
						npy, _, e := s.B2NDRead(context.Background(), root.Tree, root.Gen, "/frame", q.Region, true)
						must(e)
						f := filepath.Join(lane, fmt.Sprintf("%s-%d.npy", name, r.Stage))
						must(os.WriteFile(f, npy, 0600))
						receipts = append(receipts, external{f, r.Dtype, q.SHA, q.Shape})
					}
				}
				if r.UninitRegion != "" {
					b, _, e := s.B2NDRead(context.Background(), root.Tree, root.Gen, "/frame", r.UninitRegion, false)
					if e == nil || b != nil || !strings.Contains(e.Error(), "uninitialized") {
						t.Fatal("undefined selected data", b, e)
					}
					f := filepath.Join(t.TempDir(), "out.npy")
					must(os.WriteFile(f, []byte("prior"), 0600))
					if _, e = s.arrayB2NDWriteFile(context.Background(), root.Tree, root.Gen, "/frame", r.UninitRegion, true, f); e == nil {
						t.Fatal("undefined atomic output")
					}
					b, e = os.ReadFile(f)
					must(e)
					if string(b) != "prior" {
						t.Fatal("prior output lost")
					}
				}
				if prev != 0 {
					b, _, e := s.B2NDRead(context.Background(), root.Tree, prev, "/frame", prevQ.Region, false)
					must(e)
					if fmt.Sprintf("%x", sha256.Sum256(b)) != prevQ.SHA {
						t.Fatal("old virtual representation")
					}
				}
				prev = root.Gen
				prevQ = r.Queries[0]
				prior = r.Files
				t.Logf("actual %s stage=%d virtual nan=%d uninitialized=%d defined exact queries=%d", name, r.Stage, nan, uninit, len(r.Queries))
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
	b, e := json.MarshalIndent(receipts, "", "  ")
	must(e)
	must(os.WriteFile(filepath.Join(lane, "external.json"), b, 0600))
	t.Logf("actual external special NPY %s count=%d", lane, len(receipts))
}
func TestBacklogNativeB2NDNaNStream2588(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var f struct {
		Chunks []struct {
			Path, SHA, PlainSHA string
			Bytes, Plain        int
		}
		Huge struct {
			Path, SHA, LogicalSHA string
			FileBytes, Logical    int64
			Virtual               int
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2589/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &f))
	for _, c := range f.Chunks {
		raw, e := os.ReadFile(c.Path)
		must(e)
		if len(raw) != c.Bytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != c.SHA {
			t.Fatal("actual physical NaN chunk pin")
		}
		chunk, e := b2OpenChunk(&b2Source{r: bytes.NewReader(raw), size: int64(len(raw))}, 0, int64(len(raw)))
		must(e)
		var out []byte
		for k := 0; k < chunk.nb; k++ {
			x, e := chunk.block(k)
			must(e)
			out = append(out, x...)
		}
		if len(out) != c.Plain || fmt.Sprintf("%x", sha256.Sum256(out)) != c.PlainSHA {
			t.Fatal("physical NaN chunk exact")
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	b, e = os.ReadFile(f.Huge.Path)
	must(e)
	if int64(len(b)) != f.Huge.FileBytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.Huge.SHA {
		t.Fatal("huge actual source pin")
	}
	h, e := w.OpenFile("/huge.b2nd", os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	n, e := h.WriteAt(b, 0)
	must(e)
	if n != len(b) {
		t.Fatal("write")
	}
	must(h.Close())
	root, e = w.Commit()
	must(e)
	must(w.Close())
	info, e := s.B2NDInspect(root.Tree, root.Gen, "/huge.b2nd")
	must(e)
	if info.VirtualNaN != f.Huge.Virtual {
		t.Fatal("huge geometry", info)
	}
	if _, _, e = s.B2NDRead(context.Background(), root.Tree, root.Gen, "/huge.b2nd", "", false); e == nil {
		t.Fatal("buffer cap")
	}
	sink := &b2SpecialSink2588{h: sha256.New()}
	st, e := s.B2NDReadTo(context.Background(), root.Tree, root.Gen, "/huge.b2nd", "", false, sink)
	must(e)
	if sink.n != f.Huge.Logical || st.Bytes != f.Huge.Logical || fmt.Sprintf("%x", sink.h.Sum(nil)) != f.Huge.LogicalSHA || sink.max > 4<<20 || st.SourceBytes > f.Huge.FileBytes {
		t.Fatal("actual >2GiB virtual NaN stream", st, sink.n, sink.max)
	}
	t.Logf("actual producer virtual NaN bytes=%d streamed=%d max=%d writes=%d logical source=%d", f.Huge.FileBytes, sink.n, sink.max, sink.writes, st.SourceBytes)
}
