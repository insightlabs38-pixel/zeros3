package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeParquetBloomBroad3255(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var xs []struct {
		File, SHA      string
		Group, Column  int
		Offset         int64
		HeaderBytes    int64  `json:"header_bytes"`
		BitsetBytes    int64  `json:"bitset_bytes"`
		DeclaredLength *int64 `json:"declared_length"`
		HeaderSHA      string `json:"header_sha"`
		Queries        []struct {
			Hash  string
			Raw   string `json:"raw_b64"`
			Block uint32
			May   bool
		}
	}
	p, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-pq-bloom3254/queries.json")
	must(e)
	must(json.Unmarshal(p, &xs))
	if len(xs) != 56 {
		t.Fatal("actual broad filters", len(xs))
	}
	if fmt.Sprintf("%x", sha256.Sum256(p)) != "28e45856cf4f8e2c18deee821b73f0e16c33364e53b0916e6c4b25defcfb9dd6" {
		t.Fatal("actual query manifest")
	}
	for _, x := range xs {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-pq-bloom3254", x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("actual source")
		}
		q := make([][]byte, len(x.Queries))
		for j, v := range x.Queries {
			q[j], e = base64.StdEncoding.DecodeString(v.Raw)
			must(e)
		}
		lim := bloomLimits3252{wire: 1 << 20, filter: 1 << 20, queryBytes: 1 << 20, header: 1 << 16, queries: 10000}
		for _, n := range []int{2, len(q)} {
			g, e := bloomQuery3252(bytes.NewReader(b), int64(len(b)), x.Group, x.Column, q[:n], lim)
			must(e)
			decl := int64(-1)
			if x.DeclaredLength != nil {
				decl = *x.DeclaredLength
			}
			if g.Offset != x.Offset || g.HeaderBytes != x.HeaderBytes || g.BitsetBytes != x.BitsetBytes || g.DeclaredLength != decl || fmt.Sprintf("%x", g.HeaderSHA) != x.HeaderSHA || len(g.Probes) != n {
				t.Fatal("actual Bloom header", g)
			}
			for i, p := range g.Probes {
				z := x.Queries[i]
				if fmt.Sprintf("%016x", p.Hash) != z.Hash || p.Block != z.Block || p.May != z.May {
					t.Fatal("actual Bloom query", x.File, i, p, z)
				}
			}
			t.Logf("actual %s probes=%d distinct blocks=%d bitset=%d header=%d logical wire=%d", x.File, n, g.Blocks, g.BitsetBytes, g.HeaderBytes, g.WireRead)
		}
	}
}
