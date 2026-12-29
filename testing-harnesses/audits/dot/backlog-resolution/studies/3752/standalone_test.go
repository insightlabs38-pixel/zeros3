package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type mbCount3752 struct {
	r            io.ReaderAt
	bytes, calls int64
}

func (r *mbCount3752) ReadAt(p []byte, at int64) (int, error) {
	n, e := r.r.ReadAt(p, at)
	r.bytes += int64(n)
	r.calls++
	return n, e
}
func TestMumblingStandalone3752(t *testing.T) {
	base := "/workspace/scratch/59970b1bf780/zs-mumbling3751"
	m, e := os.ReadFile("/tmp/zs-resume/studies/3751/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name               string
		Limit, Cardinality int
	}
	if e = json.Unmarshal(m, &rows); e != nil {
		t.Fatal(e)
	}
	if len(rows) != 33 {
		t.Fatal("actual cases")
	}
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(base, r.Name, "official.bin"))
			if e != nil {
				t.Fatal(e)
			}
			p, e := os.ReadFile(filepath.Join(base, r.Name, "positions.bin"))
			if e != nil {
				t.Fatal(e)
			}
			want := make([]int, len(p)/4)
			for i := range want {
				want[i] = int(binary.LittleEndian.Uint32(p[4*i:]))
			}
			rr := &mbCount3752{r: bytes.NewReader(raw)}
			x, e := openMumbling3752(rr, int64(len(raw)))
			if e != nil {
				t.Fatal(e)
			}
			header := rr.bytes
			if x.card != len(want) {
				t.Fatal("cardinality")
			}
			if e = x.validate(context.Background()); e != nil {
				t.Fatal(e)
			}
			if rr.bytes != int64(len(raw)) {
				t.Fatal("validated exact payload", rr.bytes, len(raw))
			}
			got := make([]int, 0, len(want))
			if e = x.visit(context.Background(), 0, r.Limit, func(i int) error { got = append(got, i); return nil }); e != nil || !reflect.DeepEqual(got, want) {
				t.Fatal("full logical proof", e, len(got), len(want))
			}
			rnd := rand.New(rand.NewSource(3752))
			set := map[int]bool{}
			for _, i := range want {
				set[i] = true
			}
			rr.bytes = 0
			rr.calls = 0
			for i := 0; i < 1024; i++ {
				pos := rnd.Intn(r.Limit)
				got, e := x.contains(pos)
				if e != nil || got != set[pos] {
					t.Fatal("query", pos, got, e)
				}
			}
			if rr.bytes > 1024*32 {
				t.Fatal("selected reads")
			}
			for i := 0; i < 32; i++ {
				lo := rnd.Intn(r.Limit)
				hi := min(r.Limit, lo+rnd.Intn(1024))
				var wantRange, gotRange []int
				for _, p := range want {
					if p >= lo && p < hi {
						wantRange = append(wantRange, p)
					}
				}
				if e = x.visit(context.Background(), lo, hi, func(i int) error { gotRange = append(gotRange, i); return nil }); e != nil || !reflect.DeepEqual(gotRange, wantRange) {
					t.Fatal("range", lo, hi, e)
				}
			}
			t.Logf("wire=%d cardinality=%d header+descriptors=%d complete and selected exact", len(raw), len(want), header)
		})
	}
}
