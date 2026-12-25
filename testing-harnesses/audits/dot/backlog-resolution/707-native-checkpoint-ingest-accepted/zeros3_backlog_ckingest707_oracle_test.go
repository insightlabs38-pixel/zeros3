package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"testing"
)

func stream707Rank(t *testing.T, r *FileTreeReader, rank int, tt []woven677Tensor, ranks, axis int) {
	t.Helper()
	name := fmt.Sprintf("rank-%05d-of-%05d.safetensors", rank, ranks)
	f, e := r.Open(name)
	if e != nil {
		t.Fatal(name, e)
	}
	b := make([]byte, f.Info.Size)
	n, e := f.ReadAt(b, 0)
	if e != nil && e != io.EOF || n != len(b) {
		t.Fatal("read exact output file", n, e)
	}
	hdr := binary.LittleEndian.Uint64(b[:8])
	if hdr > uint64(len(b)-8) {
		t.Fatal("header")
	}
	var h map[string]json.RawMessage
	if e = json.Unmarshal(b[8:8+hdr], &h); e != nil {
		t.Fatal(e)
	}
	var metadata map[string]string
	if m := h["__metadata__"]; len(m) > 0 {
		if e = json.Unmarshal(m, &metadata); e != nil {
			t.Fatal(e)
		}
		delete(h, "__metadata__")
	}
	var coords map[string]struct {
		Offsets []int `json:"saved_offsets"`
	}
	if ranks > 1 {
		if e = json.Unmarshal([]byte(metadata["DCP_SHARDING_INFO"]), &coords); e != nil {
			t.Fatal("DCP metadata", e)
		}
	}
	body := b[8+hdr:]
	if len(h) != len(tt) {
		t.Fatal("tensor inventory", len(h), len(tt))
	}
	var covered int
	for _, x := range tt {
		var item struct {
			Dtype   string
			Shape   []int
			Offsets []int `json:"data_offsets"`
		}
		if e = json.Unmarshal(h[x.name], &item); e != nil {
			t.Fatal(e)
		}
		var r0, r1, c0, c1 int
		r1, c1 = x.rows, x.cols
		if axis == 0 {
			r0, r1 = x.rows*rank/ranks, x.rows*(rank+1)/ranks
		} else {
			c0, c1 = x.cols*rank/ranks, x.cols*(rank+1)/ranks
		}
		if item.Dtype != x.dtype || !slices.Equal(item.Shape, []int{r1 - r0, c1 - c0}) || len(item.Offsets) != 2 {
			t.Fatal("rank metadata", x.name, item)
		}
		if ranks > 1 && !slices.Equal(coords[x.name].Offsets, []int{r0, c0}) {
			t.Fatal("rank coordinates", x.name, coords[x.name])
		}
		var want []byte
		for row := r0; row < r1; row++ {
			want = append(want, x.data[(row*x.cols+c0)*x.elem:(row*x.cols+c1)*x.elem]...)
		}
		lo, hi := item.Offsets[0], item.Offsets[1]
		if lo < 0 || hi > len(body) || hi-lo != len(want) || !bytes.Equal(body[lo:hi], want) {
			t.Fatal("independent rank oracle", x.name, rank, axis)
		}
		covered += hi - lo
	}
	if covered != len(body) {
		t.Fatal("entire rank body", covered, len(body))
	}
}
