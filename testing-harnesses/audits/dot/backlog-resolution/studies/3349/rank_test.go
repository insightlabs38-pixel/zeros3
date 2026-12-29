package main

import (
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func TestSparseNormRank3349(t *testing.T) {
	var oracle []struct {
		Corpus                string
		SourceSHA             string `json:"source_sha"`
		Documents, Dimensions uint64
		Heldout               []int
		QueryOracle           [][][]uint64 `json:"query_oracle"`
	}
	b, e := os.ReadFile("../3346/out/oracle.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &oracle); e != nil {
		t.Fatal(e)
	}
	for _, o := range oracle {
		p := filepath.Join("/workspace/scratch/59970b1bf780/zs-sparse3345", o.Corpus+".gz")
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		if _, e = io.Copy(h, f); e != nil || fmt.Sprintf("%x", h.Sum(nil)) != o.SourceSHA {
			t.Fatal("actual source pin", o.Corpus, e)
		}
		if _, e = f.Seek(0, 0); e != nil {
			t.Fatal(e)
		}
		gz, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		r := bufio.NewReader(gz)
		var D, W, N uint64
		if _, e = fmt.Fscan(r, &D, &W, &N); e != nil {
			t.Fatal(e)
		}
		if W != o.Dimensions || D-uint64(len(o.Heldout)) != o.Documents {
			t.Fatal("source geometry")
		}
		rows := make([][]sparseTerm, D)
		for i := uint64(0); i < N; i++ {
			var d, w, c uint64
			if _, e = fmt.Fscan(r, &d, &w, &c); e != nil || d == 0 || w == 0 || d > D || w > W {
				t.Fatal("source triples", e)
			}
			rows[d-1] = append(rows[d-1], sparseTerm{w - 1, c})
		}
		gz.Close()
		f.Close()
		held := map[int]bool{}
		for _, i := range o.Heldout {
			held[i] = true
		}
		var source []sparseRow
		var qs [][]sparseTerm
		for i, row := range rows {
			if held[i] {
				qs = append(qs, row)
			} else {
				source = append(source, sparseRow{uint64(len(source)), row})
			}
		}
		start := time.Now()
		s, e := buildSparseCounts(o.Documents, W, source, N)
		if e != nil {
			t.Fatal(e)
		}
		var ops, exam, touched uint64
		var full int
		rank := makeSparseNormRank(s)
		for i, q := range qs {
			r, e := s.search(q, 10, 20, o.Documents)
			rr, err := rank.search(q, 10, 20, o.Documents)
			if err != nil || len(rr.hits) != len(r.hits) {
				t.Fatal("rank search", err)
			}
			for i := range r.hits {
				if sparseRankCmp(r.hits[i], rr.hits[i]) != 0 {
					t.Fatal("rank disagreement", o.Corpus, i)
				}
			}
			exam += rr.normExamined
			touched += rr.touched
			if rr.full {
				full++
			}
			if e != nil {
				t.Fatal(e)
			}
			if len(r.hits) != 10 {
				t.Fatal("rank count")
			}
			for j, x := range r.hits {
				w := o.QueryOracle[i][j]
				if len(w) != 2 || x.row != w[1] || x.d.bigValue().Cmp(new(big.Int).SetUint64(w[0])) != 0 {
					t.Fatal("actual independent rank", o.Corpus, i, j, x.row, x.d.bigValue(), w)
				}
			}
			ops += r.postings
		}
		t.Logf("actual %s full heldout queries=%d/%d norm examinations=%d/%d touched=%d products=%d wall=%v", o.Corpus, full, len(qs), exam, uint64(len(qs))*uint64(len(s.norms)), touched, ops, time.Since(start))
		var rare []uint64
		for col, post := range s.posts {
			if len(post) > 0 && len(post) <= 10 {
				rare = append(rare, col)
			}
		}
		sort.Slice(rare, func(i, j int) bool { return rare[i] < rare[j] })
		if len(rare) > 32 {
			rare = rare[:32]
		}
		var checks uint64
		for _, col := range rare {
			q := []sparseTerm{{col, 1}}
			want, e := s.search(q, 10, 20, o.Documents)
			if e != nil {
				t.Fatal(e)
			}
			got, e := rank.search(q, 10, 20, o.Documents)
			if e != nil {
				t.Fatal(e)
			}
			for i := range want.hits {
				if sparseRankCmp(want.hits[i], got.hits[i]) != 0 {
					t.Fatal("actual rare query disagreement", o.Corpus, col)
				}
			}
			checks += got.normExamined
		}
		t.Logf("actual %s rare single-term queries=%d rank norm examinations=%d/%d", o.Corpus, len(rare), checks, uint64(len(rare))*uint64(len(s.norms)))
	}
}
