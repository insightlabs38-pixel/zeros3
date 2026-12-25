package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type woven677Tensor struct {
	name, dtype      string
	rows, cols, elem int
	data             []byte
}

func woven677Load(t *testing.T, path string) []woven677Tensor {
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if len(b) < 8 {
		t.Fatal("tensor file")
	}
	n := int(binary.LittleEndian.Uint64(b))
	if n > len(b)-8 {
		t.Fatal("tensor header")
	}
	var h map[string]json.RawMessage
	if e = json.Unmarshal(b[8:8+n], &h); e != nil {
		t.Fatal(e)
	}
	var keys []string
	for k := range h {
		if k != "__metadata__" {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	var out []woven677Tensor
	for _, k := range keys {
		var v struct {
			Dtype       string
			Shape       []int
			DataOffsets []int `json:"data_offsets"`
		}
		if e = json.Unmarshal(h[k], &v); e != nil {
			t.Fatal(e)
		}
		if len(v.Shape) != 2 || len(v.DataOffsets) != 2 || v.Dtype != "BF16" {
			continue
		}
		a, z := v.DataOffsets[0], v.DataOffsets[1]
		if a < 0 || z < a || z > len(b)-8-n || z-a != v.Shape[0]*v.Shape[1]*2 {
			t.Fatal("exact source tensor", k)
		}
		out = append(out, woven677Tensor{k, v.Dtype, v.Shape[0], v.Shape[1], 2, b[8+n+a : 8+n+z]})
	}
	if len(out) == 0 {
		t.Fatal("no actual BF16 tensors")
	}
	return out
}
func woven677Write(t *testing.T, dir string, tt []woven677Tensor, ranks int) map[string][]byte {
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	out := map[string][]byte{}
	for rank := 0; rank < ranks; rank++ {
		h := map[string]any{}
		meta := map[string]any{}
		var body []byte
		for _, x := range tt {
			c0, c1 := x.cols*rank/ranks, x.cols*(rank+1)/ranks
			if c0 == c1 {
				t.Fatal("empty layout")
			}
			start := len(body)
			for row := 0; row < x.rows; row++ {
				body = append(body, x.data[(row*x.cols+c0)*x.elem:(row*x.cols+c1)*x.elem]...)
			}
			h[x.name] = map[string]any{"dtype": x.dtype, "shape": []int{x.rows, c1 - c0}, "data_offsets": []int{start, len(body)}}
			meta[x.name] = map[string]any{"saved_offsets": []int{0, c0}}
		}
		if ranks > 1 {
			m, e := json.Marshal(meta)
			if e != nil {
				t.Fatal(e)
			}
			h["__metadata__"] = map[string]string{"DCP_SHARDING_INFO": string(m)}
		}
		header, e := json.Marshal(h)
		if e != nil {
			t.Fatal(e)
		}
		b := binary.LittleEndian.AppendUint64(nil, uint64(len(header)))
		b = append(b, header...)
		b = append(b, body...)
		name := fmt.Sprintf("rank-%02d.safetensors", rank)
		if e = os.WriteFile(filepath.Join(dir, name), b, 0600); e != nil {
			t.Fatal(e)
		}
		out[name] = b
	}
	return out
}
