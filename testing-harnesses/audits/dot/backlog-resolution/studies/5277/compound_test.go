package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestNiftiCompound5277(t *testing.T) {
	b, e := os.ReadFile("../5276/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Label                 string
		Shape                 []int64
		Version, Code, Bitpix int
		Endianness            string
		Slope, Inter          float64
		Raw                   string `json:"raw_sha"`
		Queries               []struct {
			Lo, Hi []int64
			Raw    string `json:"raw_sha"`
		}
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	n := 0
	src := niDisk("/tmp/zs-nifti-compound5276-restored")
	fresh := func() *niReader {
		return &niReader{src: src, lim: niBudget{Input: 16 << 20, Decoded: 16 << 20, Output: 16 << 20, Metadata: 4 << 20, Ranges: 65536}, cached: map[string][]byte{}}
	}
	for _, x := range rows {
		r := fresh()
		m, e := r.open(x.Label)
		if e != nil || m.DataType != x.Code || m.BitPix != x.Bitpix || m.Version != x.Version || m.BigEndian != (x.Endianness == ">") || m.Slope != x.Slope || m.Inter != x.Inter || fmt.Sprint(m.Shape) != fmt.Sprint(x.Shape) {
			t.Fatal(x.Label, m, e)
		}
		b, e := r.selection(m, nil, nil)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != x.Raw {
			t.Fatal("whole", x.Label, e)
		}
		for _, q := range x.Queries {
			r = fresh()
			m, e = r.open(x.Label)
			if e != nil {
				t.Fatal(e)
			}
			b, e = r.selection(m, q.Lo, q.Hi)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != q.Raw {
				t.Fatal("selected compound", x.Label, q, e)
			}
			n++
		}
		t.Logf("%s code=%d bits=%d endian=%s 64 selected exact", x.Label, x.Code, x.Bitpix, x.Endianness)
	}
	if n != 384 || len(rows) != 6 {
		t.Fatal(n, len(rows))
	}
}
