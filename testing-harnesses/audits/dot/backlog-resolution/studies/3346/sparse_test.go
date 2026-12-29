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
	"testing"
	"time"
)

func TestSparseActual3346(t *testing.T) {
	var oracle []struct {
		Corpus                string
		SourceSHA             string `json:"source_sha"`
		Documents, Dimensions uint64
		Heldout               []int
		QueryOracle           [][][]uint64 `json:"query_oracle"`
	}
	b, e := os.ReadFile("out/oracle.json")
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
		var ops uint64
		for i, q := range qs {
			r, e := s.search(q, 10, 20, o.Documents)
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
		t.Logf("actual %s rows=%d dims=%d heldout=%d exact top scores=%d posting products=%d wall=%v", o.Corpus, o.Documents, W, len(qs), len(qs)*10, ops, time.Since(start))
	}
}
func TestSparseExtremes3346(t *testing.T) {
	max := ^uint64(0)
	rows := uint64(1) << 50
	dim := uint64(1) << 40
	r := []sparseRow{{10, []sparseTerm{{1, max}, {dim - 1, max}}}, {rows - 1, []sparseTerm{{1, max - 1}, {dim - 1, max}}}}
	s, e := buildSparseCounts(rows, dim, r, 4)
	if e != nil {
		t.Fatal(e)
	}
	x, e := s.search(r[0].terms, 5, 10, 2)
	if e != nil {
		t.Fatal(e)
	}
	want := []uint64{10, rows - 1, 0, 1, 2}
	if len(x.hits) != 5 || x.zeroRows != 5 {
		t.Fatal("sparse huge empty shape", x)
	}
	overflow := new(big.Int).SetUint64(max)
	overflow.Mul(overflow, overflow)
	overflow.Lsh(overflow, 1)
	for i, h := range x.hits {
		if h.row != want[i] {
			t.Fatal("extreme rank", h.row, want[i])
		}
		a := h.d.bigValue()
		if i == 0 && a.Sign() != 0 || i == 1 && a.Cmp(big.NewInt(1)) != 0 || i > 1 && a.Cmp(overflow) != 0 {
			t.Fatal("exact extreme distance", a)
		}
	}
	if overflow.BitLen() != 129 {
		t.Fatal("wide extreme")
	}
	empty, e := s.search(nil, 4, 10, 0)
	if e != nil {
		t.Fatal(e)
	}
	for i, h := range empty.hits {
		if h.row != uint64(i) || h.d.bigValue().Sign() != 0 {
			t.Fatal("zero query exact ties")
		}
	}
	if _, e = s.search(r[0].terms, 5, 10, 1); e == nil {
		t.Fatal("touched budget ignored")
	}
	for _, bad := range [][]sparseTerm{{{1, 0}}, {{1, 2}, {1, 3}}, {{dim, 1}}} {
		if _, e = s.search(bad, 1, 10, 2); e == nil {
			t.Fatal("noncanonical sparse query")
		}
	}
}
