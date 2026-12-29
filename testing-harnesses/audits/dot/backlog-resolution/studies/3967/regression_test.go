package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogNativeALPColumnSelection3967(t *testing.T) {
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
	l := ParquetALPVectorLimits{MaxFooter: 1 << 20, MaxWireRead: 16 << 20, MaxPageBytes: 1 << 20, MaxRowGroups: 32, MaxColumns: 32, MaxChunks: 1024, MaxPages: 4096, MaxHeader: 4096, MaxPageValues: 65536, MaxDecodedBytes: 16 << 20}
	seen := map[[4]int][]span{}
	var order [][4]int
	for _, q := range scopes.Scopes {
		p := [4]int{q.Group, q.G, q.C, q.Page}
		if _, ok := seen[p]; !ok {
			order = append(order, p)
		}
		seen[p] = append(seen[p], q)
	}
	var model []struct {
		File, Workload string
		Footer         int64
		HeaderReuse    int64 `json:"header_reuse"`
	}
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3960/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &model))
	var tested, values int
	for _, g := range []int{32768, 65536} {
		var requests []ParquetALPPageSelection
		var groups [][]span
		for i := len(order) - 1; i >= 0; i-- {
			p := order[i]
			if p[0] != g {
				continue
			}
			qs := seen[p]
			q := ParquetALPPageSelection{Group: p[1], Column: p[2], Page: p[3]}
			ss := make([]span, len(qs))
			for j := range qs {
				ss[j] = qs[len(qs)-1-j]
				q.Vectors = append(q.Vectors, ss[j].Vector)
			}
			requests = append(requests, q)
			groups = append(groups, ss)
		}
		for _, compressed := range []bool{true, false} {
			name := rawBy[g]
			if compressed {
				name = pathBy[g]
			}
			got, e := s.FileTreeReadParquetALPSelection(context.Background(), root.Tree, root.Gen, name, requests, l)
			must(e)
			if len(got.Pages) != len(requests) {
				t.Fatal("page count")
			}
			var separate, perPage int64
			var decoded int
			for i, q := range requests {
				want, e := s.FileTreeReadParquetALPVectors(context.Background(), root.Tree, root.Gen, name, q.Group, q.Column, q.Page, q.Vectors, l)
				must(e)
				separate += want.WireRead
				perPage += got.Pages[i].WireRead
				if !reflect.DeepEqual(got.Pages[i].Vectors, want.Vectors) {
					t.Fatal("exact single coverage")
				}
				for j, v := range got.Pages[i].Vectors {
					q := groups[i][j]
					o := oracles[key{g, q.G, q.C, q.Page, q.Vector}]
					if v.Root != root.Commitment() || v.Vector != q.Vector || v.Compressed != compressed || len(v.RowIndices) != o.Rows || len(v.Values) != o.Rows*o.Width {
						t.Fatal("independent scope")
					}
					h := sha256.New()
					var b [8]byte
					for _, row := range v.RowIndices {
						binary.LittleEndian.PutUint64(b[:], uint64(row))
						h.Write(b[:])
					}
					if fmt.Sprintf("%x", h.Sum(nil)) != o.RowSHA || fmt.Sprintf("%x", sha256.Sum256(v.Values)) != o.ValueSHA {
						t.Fatal("independent exact values")
					}
					if compressed {
						if v.VectorOffset != -1 || v.PhysicalPageOffset != q.CompressedPayloadOffset || v.DecodedVectorOffset != q.DecodedVectorOffset {
							t.Fatal("dual coordinates")
						}
					} else if v.VectorOffset != o.VectorOffset || v.VectorBytes != o.VectorBytes {
						t.Fatal("raw coordinates")
					}
					tested++
					values += o.Rows
					decoded += len(v.Values)
				}
			}
			if got.WireRead >= separate || got.WireRead <= perPage {
				t.Fatal("shared footer accounting", got.WireRead, separate, perPage)
			}
			footer := got.WireRead - perPage
			var headerReuse int64
			for _, m := range model {
				if m.Workload == "full-nonempty" && "/"+m.File == name {
					if m.Footer != footer {
						t.Fatal("footer receipt")
					}
					headerReuse = m.HeaderReuse
				}
			}
			if headerReuse <= 0 || separate-int64(len(requests)-1)*footer-headerReuse != got.WireRead {
				t.Fatal("exact header traversal reuse", headerReuse, separate, footer, got.WireRead)
			}
			// One requested page has no sharing beyond its usual single call.
			one, e := s.FileTreeReadParquetALPSelection(context.Background(), root.Tree, root.Gen, name, requests[:1], l)
			must(e)
			q := requests[0]
			single, e := s.FileTreeReadParquetALPVectors(context.Background(), root.Tree, root.Gen, name, q.Group, q.Column, q.Page, q.Vectors, l)
			must(e)
			if one.WireRead != single.WireRead || !reflect.DeepEqual(one.Pages[0].Vectors, single.Vectors) {
				t.Fatal("single-page control")
			}

			exact := l
			exact.MaxDecodedBytes = decoded
			exact.MaxWireRead = got.WireRead
			again, e := s.FileTreeReadParquetALPSelection(context.Background(), root.Tree, root.Gen, name, requests, exact)
			must(e)
			if !reflect.DeepEqual(got, again) {
				t.Fatal("exact aggregate boundary")
			}
			reject := func(q []ParquetALPPageSelection, lim ParquetALPVectorLimits, ctx context.Context) {
				v, e := s.FileTreeReadParquetALPSelection(ctx, root.Tree, root.Gen, name, q, lim)
				if e == nil || len(v.Pages) != 0 || v.WireRead != 0 {
					t.Fatal("partial/invalid selection")
				}
			}
			short := exact
			short.MaxDecodedBytes--
			reject(requests, short, context.Background())
			short = exact
			short.MaxWireRead--
			reject(requests, short, context.Background())
			short = exact
			short.MaxPages = len(requests) - 1
			reject(requests, short, context.Background())
			repeated := append(append([]ParquetALPPageSelection{}, requests...), requests[0])
			reject(repeated, l, context.Background())
			invalid := append([]ParquetALPPageSelection{}, requests...)
			invalid[len(invalid)-1].Page = 999999
			reject(invalid, l, context.Background())
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			reject(requests, l, ctx)
			t.Logf("actual file group=%d compressed=%t pages=%d exactDecoded=%d separateWire=%d sharedWire=%d footer=%d headerReuse=%d", g, compressed, len(requests), decoded, separate, got.WireRead, got.WireRead-perPage, headerReuse)
		}
	}
	if tested != 1986 || values != 1982960 {
		t.Fatal("coverage", tested, values)
	}
}
