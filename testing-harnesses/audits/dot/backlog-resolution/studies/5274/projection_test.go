package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestCiftiSemanticProjection5274(t *testing.T) {
	b, e := os.ReadFile("out/expected.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Study   int
		Label   string
		Queries []struct {
			Selectors []cSelector
			Positions [][]int64
			Shape     []int64
			Raw       string `json:"raw_sha"`
		}
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	n := 0
	for _, x := range rows {
		src := niDisk(fmt.Sprintf("/tmp/zs-cifti%d-restored", x.Study))
		var input, whole, reads int64
		for _, q := range x.Queries {
			r := &niReader{src: src, lim: niBudget{Input: 16 << 20, Decoded: 16 << 20, Output: 16 << 20, Metadata: 4 << 20, Ranges: 65536}, cached: map[string][]byte{}}
			m, e := cOpen(r, x.Label)
			if e != nil {
				t.Fatal(e)
			}
			before, beforeReads := r.stats.Input, r.stats.Reads
			shape, pos, b, e := cProject(r, m, q.Selectors)
			if e != nil || fmt.Sprint(shape) != fmt.Sprint(q.Shape) || fmt.Sprint(pos) != fmt.Sprint(q.Positions) || fmt.Sprintf("%x", sha256.Sum256(b)) != q.Raw {
				t.Fatal("semantic projection", x.Label, q, shape, pos, e)
			}
			input += r.stats.Input - before
			reads += r.stats.Reads - beforeReads
			whole += m.Nifti.DataBytes
			n++
		}
		t.Logf("%d %s queries=%d data input=%d whole=%d read calls=%d", x.Study, x.Label, len(x.Queries), input, whole, reads)
	}
	if n != 384 || len(rows) != 12 {
		t.Fatal(n, len(rows))
	}
}
