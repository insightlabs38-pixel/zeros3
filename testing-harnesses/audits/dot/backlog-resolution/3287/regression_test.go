package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeParquetBloomAdjacent3287(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	type probe struct {
		Text, Hash string
		Raw        string `json:"raw_b64"`
		Block      uint32
		May        bool
	}
	type row struct {
		File, SHA      string
		Group, Column  int
		Offset         int64
		HeaderBytes    int64  `json:"header_bytes"`
		BitsetBytes    int64  `json:"bitset_bytes"`
		DeclaredLength *int64 `json:"declared_length"`
		HeaderSHA      string `json:"header_sha"`
		Queries        []probe
	}
	type source struct {
		Dir, File string
		Rows      []row
		Broad     bool
	}
	var srcs []source
	for _, broad := range []bool{false, true} {
		manifest := "/tmp/zs-resume/studies/3251/out/result.json"
		dir := "zs-pq-bloom3249"
		if broad {
			manifest = "/workspace/scratch/59970b1bf780/zs-pq-bloom3254/queries.json"
			dir = "zs-pq-bloom3254"
		}
		b, e := os.ReadFile(manifest)
		must(e)
		if broad && sha(b) != "28e45856cf4f8e2c18deee821b73f0e16c33364e53b0916e6c4b25defcfb9dd6" {
			t.Fatal("actual query manifest")
		}
		var xs []row
		must(json.Unmarshal(b, &xs))
		for _, x := range xs {
			if len(srcs) == 0 || srcs[len(srcs)-1].File != x.File || srcs[len(srcs)-1].Dir != dir {
				srcs = append(srcs, source{Dir: dir, File: x.File, Broad: broad})
			}
			q := &srcs[len(srcs)-1]
			q.Rows = append(q.Rows, x)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("bloom"))
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	name := func(x source) string { return x.Dir + "-" + x.File }
	for _, x := range srcs {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", x.Dir, x.File))
		must(e)
		if sha(b) != x.Rows[0].SHA {
			t.Fatal("actual source")
		}
		h, e := w.OpenFile("/"+name(x), os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
		_, e = s.PutObject("bloom", name(x), b, "application/octet-stream", nil)
		must(e)
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	lim := ParquetBloomLimits{MaxSourceBytes: 64 << 20, MaxWireBytes: 64 << 20, MaxFooterBytes: 64 << 20, MaxFilterBytes: 64 << 20, MaxQueryBytes: 64 << 20, MaxHeaderBytes: 65536, MaxQueries: 100000, MaxRowGroups: 10000, MaxColumns: 1000, MaxChunks: 10000}
	ctx := context.Background()
	var count, cases int
	var totalSparse, totalFull int64
	var sparseReads, fullReads int
	var sample ComposeSource
	var sampleReq ParquetBloomRequest
	for i, x := range srcs {
		src := ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment()), Path: "/" + name(x)}
		if i%2 == 1 {
			src = ComposeSource{Bucket: "bloom", Key: name(x)}
		}
		var req []ParquetBloomRequest
		for _, r := range x.Rows {
			q := ParquetBloomRequest{RowGroup: r.Group, Column: r.Column}
			for _, z := range r.Queries {
				raw := []byte(z.Text)
				if x.Broad {
					raw, e = base64.StdEncoding.DecodeString(z.Raw)
					must(e)
				}
				q.Values = append(q.Values, raw)
			}
			req = append(req, q)
		}
		if x.Broad {
			sample = src
			sampleReq = req[0]
		}
		var sparseWire, fullWire int64
		for _, subset := range []bool{true, false} {
			q := make([]ParquetBloomRequest, len(req))
			copy(q, req)
			if subset {
				for j := range q {
					q[j].Values = q[j].Values[:2]
				}
			}
			got, e := s.ProbeParquetProducerBloom(ctx, src, q, lim)
			must(e)
			if len(got.Columns) != len(x.Rows) || src.Tree != "" && (got.Source.Generation != root.Gen || got.Source.Commitment != src.Commitment) || src.Bucket != "" && (got.Source.Version == "" || got.Source.ETag == "") {
				t.Fatal("actual source/column receipt", got.Source)
			}
			for j, p := range got.Columns {
				r := x.Rows[j]
				decl := int64(-1)
				if r.DeclaredLength != nil {
					decl = *r.DeclaredLength
				}
				if p.RowGroup != r.Group || p.Column != r.Column || p.Offset != r.Offset || p.HeaderBytes != r.HeaderBytes || p.BitsetBytes != r.BitsetBytes || p.DeclaredLength != decl || fmt.Sprintf("%x", p.HeaderSHA) != r.HeaderSHA || len(p.Probes) != len(q[j].Values) {
					t.Fatal("actual header", x.File, p, r.Group, r.Column)
				}
				distinct := map[uint32]bool{}
				for k, z := range p.Probes {
					v := r.Queries[k]
					if fmt.Sprintf("%016x", z.Hash) != v.Hash || z.Block != v.Block || z.ProducerMayContain != v.May {
						t.Fatal("actual query", x.File, j, k, z, v)
					}
					distinct[z.Block] = true
				}
				if p.BlocksRead != len(distinct) {
					t.Fatal("unique read accounting")
				}
				ids := slices.Sorted(maps.Keys(distinct))
				runs := 0
				last := uint32(0)
				runLen := 0
				for k, id := range ids {
					if k == 0 || id != last+1 || runLen == (1<<20)/32 {
						runs++
						runLen = 0
					}
					runLen++
					last = id
				}
				if p.BlockReads != runs {
					t.Fatal("exact adjacent run accounting", p.BlockReads, runs)
				}
				if subset {
					sparseReads += p.BlockReads
				} else {
					fullReads += p.BlockReads
				}
				if !subset {
					count += len(p.Probes)
					cases++
				}
			}
			if subset {
				sparseWire = got.WireRead
			} else {
				fullWire = got.WireRead
			}
		}
		if sparseWire >= fullWire {
			t.Fatal("sparse read benefit", x.File, sparseWire, fullWire)
		}
		totalSparse += sparseWire
		totalFull += fullWire
		t.Logf("actual %s filters=%d sparse logical read=%d full logical read=%d", x.File, len(req), sparseWire, fullWire)
	}
	if sparseReads != 114 || fullReads != 58 || totalSparse != 14825 || totalFull != 101289 {
		t.Fatal("actual unchanged logical wire/adjacent read count", sparseReads, fullReads, totalSparse, totalFull)
	}
	if len(srcs) != 4 || cases != 58 || count != 63468 {
		t.Fatal("actual coverage", len(srcs), cases, count)
	}
	for _, mode := range []string{"wire", "footer", "filter", "querybytes", "queries", "source", "header", "group", "duplicate", "width", "pin", "cancel"} {
		l := lim
		q := []ParquetBloomRequest{sampleReq}
		src := sample
		cx := ctx
		switch mode {
		case "wire":
			l.MaxWireBytes = 13
		case "footer":
			l.MaxFooterBytes = 1
		case "filter":
			l.MaxFilterBytes = 32
		case "querybytes":
			l.MaxQueryBytes = 1
		case "queries":
			l.MaxQueries = 1
		case "source":
			l.MaxSourceBytes = 12
		case "header":
			l.MaxHeaderBytes = 1
		case "group":
			q[0].RowGroup = 99
		case "duplicate":
			q = append(q, q[0])
		case "width":
			q[0].Values = [][]byte{{1}}
		case "pin":
			if src.Tree != "" {
				src.Commitment = fmt.Sprintf("%064x", 0)
			} else {
				src.ETag = "wrong"
			}
		case "cancel":
			var stop context.CancelFunc
			cx, stop = context.WithCancel(ctx)
			stop()
		}
		if _, e = s.ProbeParquetProducerBloom(cx, src, q, l); e == nil {
			t.Fatal("invalid public probe accepted", mode)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual producer filters=%d exact probes=%d sparse/full logical wire=%d/%d, logical block read calls before=114/2816 after=%d/%d", cases, count, totalSparse, totalFull, sparseReads, fullReads)
}
