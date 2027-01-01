package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type query struct {
	Lo, Hi        []int64
	SHA           string `json:"sha256"`
	Logical       int64  `json:"logical_chunk_bytes"`
	Bytes, Chunks int64
}
type report struct {
	Label, Kind string
	Shape       []int64
	Whole       string `json:"whole_sha"`
	Java        string `json:"logical_sha"`
	Queries     []query
}

func TestActualN5Independent(t *testing.T) {
	cases := []struct {
		receipt, root string
		java          bool
	}{{"../5254/out/reference.json", "/tmp/zs-n5-5254-restored", false}, {"../5255/out/reference.json", "/tmp/zs-n5java5255-restored", true}}
	var totals int
	for _, c := range cases {
		b, e := os.ReadFile(c.receipt)
		if e != nil {
			t.Fatal(e)
		}
		var rows []report
		if e = json.Unmarshal(b, &rows); e != nil {
			t.Fatal(e)
		}
		for _, v := range rows {
			label := v.Label
			sum := v.Whole
			if c.java {
				label = v.Kind + "/data"
				sum = v.Java
			}
			src := n5Disk(filepath.Join(c.root, label))
			budget := n5ReadBudget{Input: 16 << 20, Decoded: 16 << 20, Output: 16 << 20, Chunks: 8192}
			if c.java {
				raw, e := src.Read("attributes.json", 1<<20)
				if e != nil {
					t.Fatal(e)
				}
				var m n5Meta
				if e = json.Unmarshal(raw, &m); e != nil {
					t.Fatal(e)
				}
				v.Shape = m.Dimensions
			}
			_, out, r, e := n5Select(src, make([]int64, len(v.Shape)), v.Shape, budget)
			if e != nil {
				t.Fatalf("%s %v", label, e)
			}
			h := sha256.Sum256(out)
			if hex.EncodeToString(h[:]) != sum {
				t.Fatalf("%s whole digest", label)
			}
			t.Logf("%s whole=%d physical=%d decoded=%d chunks=%d missing=%d", label, len(out), r.Encoded, r.Decoded, r.Chunks, r.Missing)
			for i, q := range v.Queries {
				_, out, r, e = n5Select(src, q.Lo, q.Hi, budget)
				if e != nil {
					t.Fatalf("%s/%d %v", label, i, e)
				}
				h = sha256.Sum256(out)
				cost := q.Logical
				if c.java {
					cost = q.Bytes
				}
				if hex.EncodeToString(h[:]) != q.SHA || r.Encoded != cost || r.Chunks != q.Chunks {
					t.Fatalf("%s/%d digest or reads: %+v expected %d/%d", label, i, r, cost, q.Chunks)
				}
				totals++
			}
		}
	}
	if totals != 600 {
		t.Fatalf("expected 600 actual queries, got %d", totals)
	}
	t.Logf("16 complete datasets, %d independent queries exact", totals)
}
