package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestBacklogExactVectorHAR3333(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	var o struct {
		Receipts []struct {
			Mode, File, SHA         string
			Bytes                   int64
			Rows, Dimension, Groups int
			Exponent                int `json:"binary_exponent"`
			MaxDistanceBits         int `json:"max_distance_bits"`
			Queries                 []struct {
				Query string
				Top   []struct {
					Row      int64
					Mantissa string
				}
			}
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3332/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &o))
	if len(o.Receipts) != 2 {
		t.Fatal("actual HAR oracle")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for _, m := range o.Receipts {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-har3332", m.File))
		must(e)
		if int64(len(b)) != m.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != m.SHA {
			t.Fatal("actual HAR pin", m.Mode)
		}
		f, e := w.OpenFile("/"+m.File, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("short write")
		}
		must(f.Close())
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	l := ParquetVectorSearchLimits{Scan: ParquetFiniteVectorLimits{MaxSourceBytes: 32 << 20, MaxReadBytes: 64 << 20, MaxFooter: 4 << 20, MaxPageBytes: 8 << 20, MaxElements: 1 << 22, MaxRowGroups: 64, MaxColumns: 128, MaxChunks: 1024, MaxPages: 20000, MaxPageHeaderBytes: 64 << 10, MaxValue: 1 << 20, MaxVectors: 4096}, MaxQueries: 16, MaxK: 20, MaxQueryBytes: 1 << 20}
	for _, m := range o.Receipts {
		src := ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit[:]), Path: "/" + m.File}
		qs := make([]ParquetVectorQuery, len(m.Queries))
		for i, q := range m.Queries {
			b, e := hex.DecodeString(q.Query)
			must(e)
			qs[i] = ParquetVectorQuery{Elements: b}
		}
		start := time.Now()
		r, e := s.SearchParquetFiniteVectors(ctx, src, []string{"embedding"}, nil, qs, 10, l)
		must(e)
		wall := time.Since(start)
		if r.Components != int64(m.Rows*m.Dimension) || r.Dimension != int64(m.Dimension) || len(r.Results) != len(qs) || r.Evaluations > int64(len(qs))*r.Components {
			t.Fatal("actual HAR geometry", m.Mode, r.Components, r.Evaluations)
		}
		maxbits := 0
		for q, hits := range r.Results {
			if len(hits) != 10 {
				t.Fatal("top count")
			}
			for i, v := range hits {
				want := m.Queries[q].Top[i]
				if v.Row != want.Row || v.Ordinal != 0 || v.Distance.DecimalExponent != 0 {
					t.Fatal("independent actual HAR rank", m.Mode, q, i, v, want)
				}
				a, ok := new(big.Int).SetString(v.Distance.Mantissa, 10)
				if !ok {
					t.Fatal("invalid score")
				}
				b, ok := new(big.Int).SetString(want.Mantissa, 10)
				if !ok {
					t.Fatal("invalid oracle")
				}
				ex := min(v.Distance.BinaryExponent, m.Exponent)
				a.Lsh(a, uint(v.Distance.BinaryExponent-ex))
				b.Lsh(b, uint(m.Exponent-ex))
				if a.Cmp(b) != 0 {
					t.Fatal("independent actual exact HAR distance", m.Mode, q, i, v.Distance, b)
				}
				maxbits = max(maxbits, a.BitLen())
			}
		}
		one, e := s.SearchParquetFiniteVectors(ctx, src, []string{"embedding"}, nil, qs[:1], 10, l)
		must(e)
		if !reflect.DeepEqual(one.Results[0], r.Results[0]) || one.ReadBytes != r.ReadBytes {
			t.Fatal("actual HAR query share")
		}
		part, e := s.SearchParquetFiniteVectors(ctx, src, []string{"embedding"}, []int{15, 0}, qs[:1], 10, l)
		must(e)
		if part.ReadBytes >= r.ReadBytes {
			t.Fatal("actual HAR selective")
		}
		t.Logf("actual HAR %s subject-heldout %d queries rows=%d dimension=%d logical=%d selected=%d eval=%d/%d exact top score aligned bits=%d oracle all-distance bits=%d batchwall=%v", m.Mode, len(qs), m.Rows, m.Dimension, r.ReadBytes, part.ReadBytes, r.Evaluations, int64(len(qs))*r.Components, maxbits, m.MaxDistanceBits, wall)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
