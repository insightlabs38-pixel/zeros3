package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeCompressedALPBatch3955(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type key struct{ Group, G, C, Page, Vector int }
	type span struct {
		Group, G, C, Page, Vector, Rows int
		SelectedVectorBytes             int64 `json:"selected_vector_bytes"`
		DecodedPageBytes                int64 `json:"decoded_page_bytes"`
		DecodedVectorOffset             int64 `json:"decoded_vector_offset"`
		CompressedPayloadOffset         int64 `json:"compressed_payload_offset"`
		CompressedPayloadBytes          int64 `json:"compressed_payload_bytes"`
	}
	type oracle struct {
		File                                     string
		G, C, Page, Vector, Width, Nonnull, Rows int
		RowSHA                                   string `json:"row_sha"`
		ValueSHA                                 string `json:"value_sha"`
		VectorOffset                             int64  `json:"vector_offset"`
		VectorBytes                              int64  `json:"vector_bytes"`
	}
	var scopes struct{ Scopes []span }
	var original []oracle
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3952/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &scopes))
	if len(scopes.Scopes) != 993 {
		t.Fatal("scope count")
	}
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3948/out/scopes.json")
	must(e)
	must(json.Unmarshal(raw, &original))
	oracles := map[key]oracle{}
	for _, v := range original {
		var g int
		n, e := fmt.Sscanf(v.File, "%d-", &g)
		if n != 1 || e != nil {
			t.Fatal("group", v.File, e)
		}
		oracles[key{g, v.G, v.C, v.Page, v.Vector}] = v
	}
	type pin struct {
		Group                      int
		File, Encoding, Codec, SHA string
		Bytes                      int64
	}
	var r struct{ Files []pin }
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3947/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &r))
	dir := os.Getenv("ZS3955_INPUT")
	if dir == "" {
		t.Fatal("actual producer")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	pathBy := map[int]string{}
	rawBy := map[int]string{}
	first := scopes.Scopes[0]
	for _, p := range r.Files {
		if p.Encoding != "alp" {
			continue
		}
		if p.Codec != "uncompressed" && p.Codec != "zstd(3)" {
			continue
		}
		b, e := os.ReadFile(filepath.Join(dir, p.File))
		must(e)
		if int64(len(b)) != p.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != p.SHA {
			t.Fatal("actual source")
		}
		private := filepath.Join(t.TempDir(), p.File)
		must(os.WriteFile(private, b, 0600))
		op := FileTreeOp{Op: "put", Path: "/" + p.File, File: private}
		must(w.Apply(&op))
		must(os.Remove(private))
		if p.Codec == "zstd(3)" {
			pathBy[p.Group] = op.Path
			if p.Group == first.Group {
				bad := append([]byte{}, b...)
				bad[first.CompressedPayloadOffset] ^= 255
				private := filepath.Join(t.TempDir(), "bad")
				must(os.WriteFile(private, bad, 0600))
				o := FileTreeOp{Op: "put", Path: "/bad", File: private}
				must(w.Apply(&o))
				must(os.Remove(private))
			}
		} else {
			rawBy[p.Group] = op.Path
		}
	}
	if len(pathBy) != 2 || len(rawBy) != 2 {
		t.Fatal("actual producer files")
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	l := ParquetALPVectorLimits{MaxFooter: 1 << 20, MaxWireRead: 16 << 20, MaxPageBytes: 1 << 20, MaxRowGroups: 32, MaxColumns: 32, MaxChunks: 1024, MaxPages: 4096, MaxHeader: 4096, MaxPageValues: 65536, MaxDecodedBytes: 1 << 20}
	seen := map[[4]int][]span{}
	var order [][4]int
	for _, q := range scopes.Scopes {
		p := [4]int{q.Group, q.G, q.C, q.Page}
		if _, ok := seen[p]; !ok {
			order = append(order, p)
		}
		seen[p] = append(seen[p], q)
	}
	var tested, values, decode, wire, separateWire int64
	verify := func(q span, got ParquetALPVectorInfo) {
		o := oracles[key{q.Group, q.G, q.C, q.Page, q.Vector}]
		if o.Rows != q.Rows || !got.Compressed || got.VectorOffset != -1 || got.DecodedVectorOffset != q.DecodedVectorOffset || got.PhysicalPageOffset != q.CompressedPayloadOffset || got.PhysicalPageBytes != q.CompressedPayloadBytes || got.DecodedPageBytes != q.DecodedPageBytes || got.VectorBytes != q.SelectedVectorBytes || got.Root != root.Commitment() || got.Width != o.Width || got.PageNonNull != o.Nonnull || len(got.RowIndices) != o.Rows || len(got.Values) != o.Rows*o.Width {
			t.Fatal("exact compressed coordinates", q, got.VectorOffset, got.PhysicalPageOffset, got.DecodedPageBytes)
		}
		h := sha256.New()
		var b [8]byte
		for _, i := range got.RowIndices {
			binary.LittleEndian.PutUint64(b[:], uint64(i))
			h.Write(b[:])
		}
		if fmt.Sprintf("%x", h.Sum(nil)) != o.RowSHA || fmt.Sprintf("%x", sha256.Sum256(got.Values)) != o.ValueSHA {
			t.Fatal("exact original bits", q)
		}
	}
	for i, p := range order {
		qs := seen[p]
		vectors := make([]int, len(qs))
		for j, q := range qs {
			vectors[len(qs)-1-j] = q.Vector
		}
		batch, e := s.FileTreeReadParquetALPVectors(context.Background(), root.Tree, root.Gen, pathBy[p[0]], p[1], p[2], p[3], vectors, l)
		must(e)
		if len(batch.Vectors) != len(qs) || batch.WireRead <= 0 {
			t.Fatal("batch receipt")
		}
		for j, got := range batch.Vectors {
			q := qs[len(qs)-1-j]
			if got.Vector != q.Vector || got.WireRead != 0 {
				t.Fatal("requested order or per-vector wire")
			}
			verify(q, got)
			tested++
			values += int64(q.Rows)
		}
		decode += batch.Vectors[0].DecodedPageBytes
		wire += batch.WireRead
		if i%11 == 0 {
			var separate int64
			for _, q := range qs {
				got, e := s.FileTreeReadParquetALPVector(context.Background(), root.Tree, root.Gen, pathBy[p[0]], p[1], p[2], p[3], q.Vector, l)
				must(e)
				verify(q, got)
				separate += got.WireRead
			}
			if batch.WireRead > separate || len(qs) > 1 && batch.WireRead == separate {
				t.Fatal("shared page did not reduce read accounting")
			}
			separateWire += separate - batch.WireRead
			if len(qs) > 1 {
				repeated := []int{qs[0].Vector, qs[0].Vector}
				if v, e := s.FileTreeReadParquetALPVectors(context.Background(), root.Tree, root.Gen, pathBy[p[0]], p[1], p[2], p[3], repeated, l); e == nil || len(v.Vectors) != 0 {
					t.Fatal("duplicate vectors accepted")
				}
				limit := l
				limit.MaxDecodedBytes = len(batch.Vectors[0].Values)
				if v, e := s.FileTreeReadParquetALPVectors(context.Background(), root.Tree, root.Gen, pathBy[p[0]], p[1], p[2], p[3], vectors, limit); e == nil || len(v.Vectors) != 0 {
					t.Fatal("aggregate decoded budget")
				}
			}
		}
	}
	if tested != 993 || values != 991480 || separateWire <= 0 {
		t.Fatal("actual scope coverage or shared traffic", tested, values, separateWire)
	}

	empty := 0
	for _, v := range original {
		if v.Rows != 0 {
			continue
		}
		var g int
		_, e = fmt.Sscanf(v.File, "%d-", &g)
		must(e)
		if _, e = s.FileTreeReadParquetALPVector(context.Background(), root.Tree, root.Gen, pathBy[g], v.G, v.C, v.Page, v.Vector, l); e == nil {
			t.Fatal("all-null returned values")
		}
		empty++
	}
	if len(seen) != 348 || empty != 25 {
		t.Fatal("actual page coverage", len(seen), empty)
	}
	get := func(p string, l ParquetALPVectorLimits) (ParquetALPVectorInfo, error) {
		return s.FileTreeReadParquetALPVector(context.Background(), root.Tree, root.Gen, p, first.G, first.C, first.Page, first.Vector, l)
	}
	a, e := get(pathBy[first.Group], l)
	must(e)
	verify(first, a)
	old, e := get(rawBy[first.Group], l)
	must(e)
	if old.Compressed || old.VectorOffset != oracles[key{first.Group, first.G, first.C, first.Page, first.Vector}].VectorOffset || fmt.Sprintf("%x", sha256.Sum256(old.Values)) != fmt.Sprintf("%x", sha256.Sum256(a.Values)) {
		t.Fatal("uncompressed regression")
	}
	b := l
	b.MaxDecodedPageBytes = first.DecodedPageBytes - 1
	if _, e = get(pathBy[first.Group], b); e == nil {
		t.Fatal("page expansion budget")
	}
	b = l
	b.MaxDecodedBytes = len(a.Values) - 1
	if _, e = get(pathBy[first.Group], b); e == nil {
		t.Fatal("vector output budget")
	}
	b = l
	b.MaxWireRead = a.WireRead - 1
	if _, e = get(pathBy[first.Group], b); e == nil {
		t.Fatal("source wire budget")
	}
	if _, e = get("/bad", l); e == nil {
		t.Fatal("invalid compressed frame accepted")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual compressed ALP two files pages=%d scopes=%d values=%d emptyRefused=%d decodedPageBytes=%d sourceRead=%d sampledSeparateSavings=%d", len(seen), tested, values, empty, decode, wire, separateWire)
}
