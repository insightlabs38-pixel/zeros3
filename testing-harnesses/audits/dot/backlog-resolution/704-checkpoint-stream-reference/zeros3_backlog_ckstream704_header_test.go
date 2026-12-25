package main

import (
	"encoding/binary"
	"encoding/json"
	"testing"
)

func dcp689header(t *testing.T, tt []woven677Tensor, rank, ranks int) ([]byte, []int64) {
	h := map[string]any{}
	meta := map[string]any{}
	var off int
	var offsets []int64
	for _, x := range tt {
		c0, c1 := x.cols*rank/ranks, x.cols*(rank+1)/ranks
		start := off
		offsets = append(offsets, int64(start))
		off += x.rows * (c1 - c0) * x.elem
		h[x.name] = map[string]any{"dtype": x.dtype, "shape": []int{x.rows, c1 - c0}, "data_offsets": []int{start, off}}
		meta[x.name] = map[string]any{"saved_offsets": []int{0, c0}}
	}
	if ranks > 1 {
		m, e := json.Marshal(meta)
		if e != nil {
			t.Fatal(e)
		}
		h["__metadata__"] = map[string]string{"DCP_SHARDING_INFO": string(m)}
	}
	hb, e := json.Marshal(h)
	if e != nil {
		t.Fatal(e)
	}
	return append(binary.LittleEndian.AppendUint64(nil, uint64(len(hb))), hb...), offsets
}
