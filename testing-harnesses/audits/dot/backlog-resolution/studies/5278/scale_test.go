package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestNiftiComplexScale5278(t *testing.T) {
	b, e := os.ReadFile("out/expected.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Label, Whole string
		Queries      []struct {
			Lo, Hi []int64
			SHA    string
		}
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	n := 0
	for _, x := range rows {
		r := &niReader{src: niDisk("/tmp/zs-nifti-compound5276-restored"), lim: niBudget{Input: 32 << 20, Decoded: 16 << 20, Output: 16 << 20, Metadata: 4 << 20, Ranges: 65536}, cached: map[string][]byte{}}
		m, e := r.open(x.Label)
		if e != nil {
			t.Fatal(e)
		}
		v, e := r.selection(m, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		q, e := niScaleComplex(v, m, 16<<20)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(q)) != x.Whole {
			t.Fatal("whole complex scale", x.Label, e)
		}
		for _, x := range x.Queries {
			v, e := r.selection(m, x.Lo, x.Hi)
			if e != nil {
				t.Fatal(e)
			}
			q, e := niScaleComplex(v, m, 16<<20)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(q)) != x.SHA {
				t.Fatal("selected scale", e)
			}
			n++
		}
		t.Logf("actual %s whole+64 complex128 scaled exact", x.Label)
	}
	if n != 256 || len(rows) != 4 {
		t.Fatal(n)
	}
	if _, e = niScaleComplex([]byte{1, 2, 3}, niInfo{DataType: 128}, 1<<20); e == nil {
		t.Fatal("color numeric scaling")
	}
}
