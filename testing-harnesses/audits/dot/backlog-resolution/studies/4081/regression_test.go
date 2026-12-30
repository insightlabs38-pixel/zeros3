package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type orcIntReader4081 struct {
	io.ReaderAt
	n int64
}

func (r *orcIntReader4081) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.ReaderAt.ReadAt(b, off)
	r.n += int64(n)
	return n, e
}
func TestBacklogNativeORCIntegerBatch4081(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type selection struct {
		Stripe, Column, Group, NonNull, LogicalWidth int
		RowStart, Rows                               int64
		SHA                                          string
	}
	type fixture struct {
		File, SHA     string
		Cases         []selection
		Codec, Stride int
		Data          []byte
	}
	var files []fixture
	for _, pair := range [][2]string{{"4075", "ZS4081_MAIN"}, {"4077", "ZS4081_WIDTH"}} {
		var rec struct{ Files []fixture }
		b, e := os.ReadFile("/tmp/zs-resume/studies/" + pair[0] + "/out/result.json")
		must(e)
		must(json.Unmarshal(b, &rec))
		for _, f := range rec.Files {
			f.Data, e = os.ReadFile(filepath.Join(os.Getenv(pair[1]), f.File))
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(f.Data)) != f.SHA {
				t.Fatal("producer source SHA")
			}
			files = append(files, f)
		}
	}
	if len(files) != 10 {
		t.Fatal("producer inventory", len(files))
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for _, f := range files {
		op := FileTreeOp{Op: "put", Path: "/" + f.File, Data: f.Data}
		must(w.Apply(&op))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer rd.Close()
	for _, f := range files {
		r, e := rd.Open("/" + f.File)
		must(e)
		groups := map[[2]int][]selection{}
		for _, q := range f.Cases {
			k := [2]int{q.Stripe, q.Column}
			groups[k] = append(groups[k], q)
		}
		var keys [][2]int
		for k := range groups {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			if keys[i][0] != keys[j][0] {
				return keys[i][0] < keys[j][0]
			}
			return keys[i][1] < keys[j][1]
		})
		var stockBytes, batchBytes, stockDecoded, batchDecoded int64
		selected, batched := 0, 0
		lim := ORCFloatGroupLimits{MetadataBytes: 1 << 20, ReadBytes: 16 << 20, DecodedBytes: 32 << 20, Rows: 1 << 20, Entries: 100000}
		for _, k := range keys {
			qs := groups[k]
			sort.Slice(qs, func(i, j int) bool { return qs[i].Group < qs[j].Group })
			var gs []int
			var old []ORCIntegerGroup
			var previousRead, previousDecoded int64
			for _, q := range qs {
				gs = append(gs, q.Group)
				wrap := &orcIntReader4081{ReaderAt: r}
				v, e := stockReadORCIntegerRowGroup4081(context.Background(), wrap, int64(len(f.Data)), k[0], k[1], q.Group, lim)
				must(e)
				if wrap.n != v.MetadataRead+v.DataRead {
					t.Fatal("stock receipt")
				}
				previousRead += wrap.n
				previousDecoded += v.DataDecoded
				old = append(old, v)
				selected++
			}
			wrap := &orcIntReader4081{ReaderAt: r}
			got, e := ReadORCIntegerRowGroups(context.Background(), wrap, int64(len(f.Data)), k[0], k[1], gs, lim)
			must(e)
			if len(got.Groups) != len(old) || wrap.n != got.MetadataRead+got.DataRead || wrap.n > previousRead || got.DataDecoded > previousDecoded {
				t.Fatal("batch receipt")
			}
			for i, v := range got.Groups {
				q := qs[i]
				p := old[i]
				if v.Stripe != p.Stripe || v.Column != p.Column || v.Group != p.Group || v.FirstRow != p.FirstRow || v.Rows != p.Rows || v.LogicalWidth != p.LogicalWidth || !bytes.Equal(v.Validity, p.Validity) || !bytes.Equal(v.Values, p.Values) || fmt.Sprintf("%x", sha256.Sum256(append(append([]byte(nil), v.Validity...), v.Values...))) != q.SHA {
					t.Fatal("batch exact identity", f.File, k, q)
				}
			}
			stockBytes += previousRead
			batchBytes += wrap.n
			stockDecoded += previousDecoded
			batchDecoded += got.DataDecoded
			batched++
			one, e := ReadORCIntegerRowGroup(context.Background(), r, int64(len(f.Data)), k[0], k[1], gs[0], lim)
			must(e)
			p := old[0]
			if one.MetadataRead != p.MetadataRead || one.DataRead != p.DataRead || one.DataDecoded != p.DataDecoded || !bytes.Equal(one.Validity, p.Validity) || !bytes.Equal(one.Values, p.Values) {
				t.Fatal("single compatibility")
			}
			if len(gs) > 2 {
				sp, e := ReadORCIntegerRowGroups(context.Background(), r, int64(len(f.Data)), k[0], k[1], []int{gs[0], gs[len(gs)-1]}, lim)
				must(e)
				if len(sp.Groups) != 2 || !bytes.Equal(sp.Groups[0].Values, old[0].Values) || !bytes.Equal(sp.Groups[1].Values, old[len(old)-1].Values) {
					t.Fatal("sparse batch")
				}
			}
			for _, bad := range [][]int{nil, {gs[0], gs[0]}, {-1}, {1 << 30}} {
				z, e := ReadORCIntegerRowGroups(context.Background(), r, int64(len(f.Data)), k[0], k[1], bad, lim)
				if e == nil || len(z.Groups) != 0 {
					t.Fatal("invalid batch")
				}
			}
			small := lim
			small.DecodedBytes = 1
			z, e := ReadORCIntegerRowGroups(context.Background(), r, int64(len(f.Data)), k[0], k[1], gs, small)
			if e == nil || len(z.Groups) != 0 {
				t.Fatal("batch resource bound")
			}
		}
		t.Logf("source=%s groups=%d batches=%d totalLogicalOld=%d batch=%d decodedOld=%d batch=%d", f.File, selected, batched, stockBytes, batchBytes, stockDecoded, batchDecoded)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
