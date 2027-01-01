package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestNiftiSparseWide5268(t *testing.T) {
	b, e := os.ReadFile("out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Label   string
		Offset  int64
		Bytes   int64 `json:"logical_file_bytes"`
		Queries []struct {
			Pos   []int64
			Value byte
		}
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	src := niDisk("/tmp/zs-nifti-large5268-restored")
	n := 0
	for _, x := range rows {
		for _, q := range x.Queries {
			r := &niReader{src: src, lim: niBudget{Input: 545, Decoded: 1 << 20, Output: 1, Metadata: 544, Ranges: 8}, cached: map[string][]byte{}}
			m, e := r.open(x.Label)
			if e != nil || m.Offset != x.Offset {
				t.Fatal(x.Label, m, e)
			}
			hi := append([]int64(nil), q.Pos...)
			for i := range hi {
				hi[i]++
			}
			b, e := r.selection(m, q.Pos, hi)
			if e != nil || len(b) != 1 || b[0] != q.Value || r.stats.Input != 545 {
				t.Fatal("actual wide", x.Label, q, b, r.stats, e)
			}
			n++
		}
		t.Logf("%s actual logical file=%d offset=%d selected queries=%d input545B each", x.Label, x.Bytes, x.Offset, len(x.Queries))
	}
	if n != 16 {
		t.Fatal(n)
	}
}
