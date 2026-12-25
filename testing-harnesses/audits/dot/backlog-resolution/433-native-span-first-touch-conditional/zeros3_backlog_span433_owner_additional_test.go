package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

func df50Prune(t testing.TB, s *Store, key string) {
	t.Helper()
	keep := 0
	res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: key, KeepLast: &keep})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ApplyHistoryPrune(&res); err != nil {
		t.Fatal(err)
	}
}
func df110History(t *testing.T) (*authLab, [][]byte) {
	l := newAuthLab(t)
	vs := zn7Versions(311, 4)
	for _, v := range vs {
		l.put("model/model.safetensors", v)
	}
	l.reclaim()
	return l, vs
}
func df110ZN7Policy(noZN7 bool) OptimizePolicy {
	p := defaultServeOptimizePolicy()
	p.Apply = true
	p.NoZN7 = noZN7
	return p
}
func zn7Versions(seed uint64, n int) [][]byte {
	const rows, cols, tensors = 512, 512, 4
	r := rand.New(rand.NewPCG(seed, 7))
	w := make([][]float32, tensors)
	for i := range w {
		w[i] = make([]float32, rows*cols)
		for j := range w[i] {
			w[i][j] = float32(r.NormFloat64() * 0.04)
		}
	}
	var out [][]byte
	for v := 0; v < n; v++ {
		if v > 0 {
			for i := range w {
				for j := range w[i] {
					if r.IntN(3) == 0 {
						w[i][j] += float32(r.NormFloat64() * 0.0004)
					}
				}
			}
		}
		hdr := "{"
		var data []byte
		for i := range w {
			if i > 0 {
				hdr += ","
			}
			hdr += fmt.Sprintf(`"layers.%d.weight":{"dtype":"BF16","shape":[%d,%d],"data_offsets":[%d,%d]}`, i, rows, cols, len(data), len(data)+2*rows*cols)
			for _, x := range w[i] {
				data = append(data, byte(math.Float32bits(x)>>16), byte(math.Float32bits(x)>>24))
			}
		}
		hdr += "}"
		f := binary.LittleEndian.AppendUint64(nil, uint64(len(hdr)))
		f = append(f, hdr...)
		out = append(out, append(f, data...))
	}
	return out
}
