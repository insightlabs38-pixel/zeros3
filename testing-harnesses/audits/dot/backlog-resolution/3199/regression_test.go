package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeALPCRCMultiPage3195(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	var xs []struct {
		File, SHA string
		ALPPages  int `json:"alp_pages"`
		Vectors   []struct {
			Group, Column, Page, Vector, Width, Values int
			ValueSHA                                   string `json:"value_sha"`
			RowSHA                                     string `json:"row_sha"`
			VectorBytes                                int64  `json:"vector_bytes"`
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3194/out/result.json")
	must(e)
	must(json.Unmarshal(p, &xs))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	add := func(path string, b []byte) {
		h, e := w.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
	}
	for _, x := range xs {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-alp-crc3193", x.File))
		must(e)
		if sha(b) != x.SHA {
			t.Fatal("actual CRC source")
		}
		add("/"+x.File, b)
	}
	// Own local controlled corruption: same valid original metadata, one changed
	// byte in the first page payload, CRC must stop exact selected read.
	orig, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-alp-crc3193/airport-unique.parquet")
	must(e)
	f, e := repPQOpen(bytes.NewReader(orig), int64(len(orig)), repPQLimits{})
	must(e)
	changed := false
	must(f.Pages(bytes.NewReader(orig), &f.RowGroups[0].Chunks[0], func(p *repPQPage, _ []byte) error {
		if !changed {
			if !p.HasCRC {
				t.Fatal("actual CRC absent")
			}
			orig[p.PayloadOff()] ^= 1
			changed = true
		}
		return nil
	}))
	if !changed {
		t.Fatal("actual page")
	}
	add("/local-corruption.parquet", orig)
	root, e = w.Commit()
	must(e)
	must(w.Close())
	ctx := context.Background()
	lim := ParquetALPVectorLimits{MaxFooter: 1 << 20, MaxWireRead: 4 << 20, MaxPageBytes: 1 << 20, MaxRowGroups: 100, MaxColumns: 100, MaxChunks: 10000, MaxPages: 100, MaxHeader: 1 << 20, MaxPageValues: 1 << 20, MaxDecodedBytes: 1 << 20}
	pages, vectors, values := 0, 0, 0
	var batchWire, separateWire int64
	for _, x := range xs {
		for first := 0; first < len(x.Vectors); {
			q := x.Vectors[first]
			last := first + 1
			for last < len(x.Vectors) {
				z := x.Vectors[last]
				if z.Group != q.Group || z.Column != q.Column || z.Page != q.Page {
					break
				}
				last++
			}
			order := make([]int, last-first)
			for i := range order {
				order[i] = x.Vectors[last-1-i].Vector
			}
			got, e := s.FileTreeReadParquetALPVectors(ctx, root.Tree, root.Gen, "/"+x.File, q.Group, q.Column, q.Page, order, lim)
			must(e)
			if len(got.Vectors) != len(order) {
				t.Fatal("actual CRC batch count")
			}
			batchWire += got.WireRead
			for i, v := range got.Vectors {
				want := x.Vectors[last-1-i]
				if !v.PageCRCVerified || v.Root != root.Commitment() || v.Vector != want.Vector || v.Page != want.Page || v.Width != want.Width || v.VectorBytes != want.VectorBytes || sha(v.Values) != want.ValueSHA || len(v.RowIndices) != want.Values {
					t.Fatal("actual CRC selected bits", x.File, want)
				}
				b := make([]byte, 8*len(v.RowIndices))
				for j, r := range v.RowIndices {
					binary.LittleEndian.PutUint64(b[j*8:], uint64(r))
				}
				if sha(b) != want.RowSHA {
					t.Fatal("actual multi-page group row mapping", x.File, want)
				}
				single, e := s.FileTreeReadParquetALPVector(ctx, root.Tree, root.Gen, "/"+x.File, want.Group, want.Column, want.Page, want.Vector, lim)
				must(e)
				if !single.PageCRCVerified || !bytes.Equal(single.Values, v.Values) {
					t.Fatal("single/batch CRC")
				}
				separateWire += single.WireRead
				values += want.Values
				vectors++
			}
			first = last
			pages++
		}
	}
	if pages != 72 || vectors != 280 || values != 14117 || batchWire >= separateWire {
		t.Fatal("actual CRC coverage", pages, vectors, values, batchWire, separateWire)
	}
	if _, e := s.FileTreeReadParquetALPVectors(ctx, root.Tree, root.Gen, "/local-corruption.parquet", 0, 0, 0, []int{0}, lim); e == nil {
		t.Fatal("owned CRC change accepted")
	}
	t.Logf("actual multiple-page CRC ALP pages=%d vectors=%d values=%d batch wire=%d separate=%d", pages, vectors, values, batchWire, separateWire)
}
