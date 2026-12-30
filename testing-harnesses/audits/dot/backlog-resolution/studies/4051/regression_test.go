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
	"testing"
)

type orcGroupReader4051 struct {
	r io.ReaderAt
	n int64
}

func (r *orcGroupReader4051) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(b, off)
	r.n += int64(n)
	return n, e
}
func TestBacklogNativeORCFloatGroup4051(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rec struct {
		Files []struct {
			File, SHA     string
			Bytes         int64
			Codec, Stride int
			Cases         []struct {
				Stripe, Column, Group, Width, NonNull int
				First, Rows                           int64
				SHA                                   string
			}
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4051/out/witness-matched.json")
	must(e)
	must(json.Unmarshal(b, &rec))
	if len(rec.Files) != 7 {
		t.Fatal("actual files")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for _, f := range rec.Files {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4051_INPUT"), f.File))
		must(e)
		if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
			t.Fatal("source")
		}
		op := FileTreeOp{Op: "put", Path: "/" + f.File, Data: b}
		must(w.Apply(&op))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer rd.Close()
	for _, f := range rec.Files {
		r, e := rd.Open("/" + f.File)
		must(e)
		var strict, trust int64
		cases, zero := 0, 0
		for _, q := range f.Cases {
			lim := ORCFloatGroupLimits{MetadataBytes: 1 << 20, ReadBytes: 16 << 20, DecodedBytes: 32 << 20, Rows: 1 << 20, Entries: 100000}
			var prior ORCFloatGroup
			for _, mode := range []bool{false, true} {
				lim.TrustRowIndex = mode
				wrap := &orcGroupReader4051{r: r}
				got, e := ReadORCFloatRowGroup(context.Background(), wrap, f.Bytes, q.Stripe, q.Column, q.Group, lim)
				must(e)
				h := sha256.New()
				h.Write(got.Validity)
				h.Write(got.Values)
				if got.Stripe != q.Stripe || got.Column != q.Column || got.Group != q.Group || got.FirstRow != q.First || got.Rows != q.Rows || got.Width != q.Width || len(got.Values) != q.NonNull*q.Width || fmt.Sprintf("%x", h.Sum(nil)) != q.SHA || got.MetadataRead+got.DataRead != wrap.n {
					t.Fatal("actual witness", f.File, q, got.MetadataRead, got.DataRead, wrap.n)
				}
				if mode {
					trust += got.DataRead
					if !bytes.Equal(prior.Validity, got.Validity) || !bytes.Equal(prior.Values, got.Values) || got.DataRead > prior.DataRead {
						t.Fatal("trust/default exact")
					}
				} else {
					strict += got.DataRead
					prior = got
				}
			}
			cases++
			if q.NonNull == 0 {
				zero++
			}
		}
		q := f.Cases[0]
		lim := ORCFloatGroupLimits{MetadataBytes: 1, ReadBytes: 1, DecodedBytes: 1, Rows: 1, Entries: 1}
		bad, e := ReadORCFloatRowGroup(context.Background(), r, f.Bytes, q.Stripe, q.Column, q.Group, lim)
		if e == nil || bad.Values != nil {
			t.Fatal("bounds")
		}
		lim = ORCFloatGroupLimits{MetadataBytes: 1 << 20, ReadBytes: 16 << 20, DecodedBytes: 32 << 20, Rows: 1 << 20, Entries: 100000}
		if f.Stride == 0 {
			bad, e = ReadORCFloatRowGroup(context.Background(), r, f.Bytes, q.Stripe, q.Column, 1, lim)
			if e == nil || bad.Values != nil {
				t.Fatal("no-index group refusal")
			}
		}
		bad, e = ReadORCFloatRowGroup(context.Background(), r, f.Bytes, q.Stripe, 0, q.Group, lim)
		if e == nil || bad.Values != nil {
			t.Fatal("nonfloat")
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		bad, e = ReadORCFloatRowGroup(ctx, r, f.Bytes, q.Stripe, q.Column, q.Group, lim)
		if e == nil || bad.Values != nil {
			t.Fatal("cancel")
		}
		t.Logf("actual %s cases=%d allNull=%d strictDataRead=%d trustDataRead=%d", f.File, cases, zero, strict, trust)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
