package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
)

func widthArms() []struct {
	name string
	fn   func([]bundleChunkDesc) ([]bundleChunkDesc, error)
} {
	return []struct {
		name string
		fn   func([]bundleChunkDesc) ([]bundleChunkDesc, error)
	}{
		{"stock", planBundleChunks}, {"4", width4}, {"6", width6}, {"8", width8}, {"10", width10}, {"12", width12},
	}
}
func widths(t testing.TB) map[string][]bundleChunkDesc {
	rows := realRows(t)
	m := map[string][]bundleChunkDesc{"CMake": rows}
	for _, n := range []int{1 << 16, 1 << 18, 1 << 19} {
		x := make([]bundleChunkDesc, n)
		for i := range x {
			x[i] = bundleChunkDesc{sha: sha256.Sum256(binary.AppendUvarint(nil, uint64(i))), length: 367}
		}
		m[fmt.Sprintf("uniform-%d", n)] = x
	}
	x := make([]bundleChunkDesc, 1<<18)
	y := make([]bundleChunkDesc, len(x))
	for i := range x {
		x[i] = rows[(i*413)%len(rows)]
		y[i] = rows[(i*413)%len(rows)]
		y[i].sha[0] = 0
	}
	m["repeat-release"] = x
	m["prefix-control"] = y
	return m
}
func TestLR792WidthAblationExact(t *testing.T) {
	for name, rows := range widths(t) {
		want, e := plannedStock(rows)
		if e != nil {
			t.Fatal(e)
		}
		for _, a := range widthArms() {
			got, e := a.fn(slices.Clone(rows))
			if e != nil || !slices.Equal(got, want) {
				t.Fatal(name, a.name, e)
			}
		}
		t.Logf("LR792 %s rows=%d distinct=%d exact", name, len(rows), len(want))
	}
}
func BenchmarkLR792WidthAblation(b *testing.B) {
	m := widths(b)
	for _, k := range []string{"CMake", "uniform-65536", "uniform-262144", "uniform-524288", "repeat-release", "prefix-control"} {
		rows := m[k]
		for _, a := range widthArms() {
			b.Run(k+"/"+a.name, func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					z, e := a.fn(slices.Clone(rows))
					if e != nil {
						b.Fatal(e)
					}
					ma2686Sink = z
				}
			})
		}
	}
}
