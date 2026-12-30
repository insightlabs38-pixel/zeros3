package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type orcIntReader4076 struct {
	io.ReaderAt
	n int64
}

func (r *orcIntReader4076) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.ReaderAt.ReadAt(b, off)
	r.n += int64(n)
	return n, e
}
func TestBacklogNativeORCIntegerGroup4076(t *testing.T) {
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
	for _, pair := range [][2]string{{"4075", "ZS4076_MAIN"}, {"4077", "ZS4076_WIDTH"}} {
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
		var reads, decoded int64
		zero := 0
		for _, q := range f.Cases {
			lim := ORCFloatGroupLimits{MetadataBytes: 1 << 20, ReadBytes: 16 << 20, DecodedBytes: 32 << 20, Rows: 1 << 20, Entries: 100000}
			wrap := &orcIntReader4076{ReaderAt: r}
			got, e := ReadORCIntegerRowGroup(context.Background(), wrap, int64(len(f.Data)), q.Stripe, q.Column, q.Group, lim)
			must(e)
			width := q.LogicalWidth
			if width == 0 {
				width = 8
			}
			if got.Stripe != q.Stripe || got.Column != q.Column || got.Group != q.Group || got.FirstRow != q.RowStart || got.Rows != q.Rows || got.LogicalWidth != width || len(got.Values) != 8*q.NonNull || fmt.Sprintf("%x", sha256.Sum256(append(append([]byte(nil), got.Validity...), got.Values...))) != q.SHA {
				t.Fatalf("exact group %s %+v got rows=%d first=%d width=%d values=%d", f.File, q, got.Rows, got.FirstRow, got.LogicalWidth, len(got.Values))
			}
			if wrap.n != got.MetadataRead+got.DataRead {
				t.Fatal("logical read receipt")
			}
			reads += got.DataRead
			decoded += got.DataDecoded
			if q.NonNull == 0 {
				zero++
			}
			if q.Group == 0 && q.Column == 1 {
				lim.TrustRowIndex = true
				if _, e := ReadORCIntegerRowGroup(context.Background(), r, int64(len(f.Data)), q.Stripe, q.Column, q.Group, lim); e == nil {
					t.Fatal("trust shortcut")
				}
				lim.TrustRowIndex = false
				lim.DecodedBytes = 1
				if _, e := ReadORCIntegerRowGroup(context.Background(), r, int64(len(f.Data)), q.Stripe, q.Column, q.Group, lim); e == nil {
					t.Fatal("decode limit")
				}
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				if _, e := ReadORCIntegerRowGroup(ctx, r, int64(len(f.Data)), q.Stripe, q.Column, q.Group, lim); e == nil {
					t.Fatal("cancel")
				}
			}
		}
		t.Logf("actual integer groups %s cases=%d allNull=%d streamBytes=%d decoded=%d", f.File, len(f.Cases), zero, reads, decoded)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
