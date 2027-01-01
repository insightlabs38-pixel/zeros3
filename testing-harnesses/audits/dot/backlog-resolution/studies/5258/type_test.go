package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestActualN5Types(t *testing.T) {
	var rows []struct {
		Label   string
		Shape   []int64
		Whole   string `json:"whole_sha"`
		Queries []struct {
			Lo, Hi []int64
			SHA    string `json:"sha256"`
		}
	}
	b, e := os.ReadFile("out/reference.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	budget := n5ReadBudget{Input: 16 << 20, Decoded: 16 << 20, Output: 16 << 20, Chunks: 8192}
	n := 0
	for _, v := range rows {
		src := n5Disk(filepath.Join("/tmp/zs-n5-types5258-restored", v.Label))
		_, b, _, e := n5Select(src, make([]int64, len(v.Shape)), v.Shape, budget)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != v.Whole {
			t.Fatal(v.Label, e)
		}
		for _, q := range v.Queries {
			_, b, _, e := n5Select(src, q.Lo, q.Hi, budget)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
				t.Fatal(v.Label, q, e)
			}
			n++
		}
		t.Logf("%s %d queries exact", v.Label, len(v.Queries))
	}
	if len(rows) != 10 || n != 240 {
		t.Fatal(len(rows), n)
	}
}
