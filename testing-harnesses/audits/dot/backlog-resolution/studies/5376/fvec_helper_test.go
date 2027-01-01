package main

import (
	"encoding/binary"
	"math"
	"os"
	"testing"
)

func readFvec5315(t *testing.T, path string) ([][]byte, int) {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil || len(b) < 4 {
		t.Fatal(e)
	}
	d := int(binary.LittleEndian.Uint32(b))
	width := 4 + d*4
	if d < 1 || len(b)%width != 0 {
		t.Fatal("fvec geometry")
	}
	var rows [][]byte
	for i := 0; i < len(b); i += width {
		if int(binary.LittleEndian.Uint32(b[i:])) != d {
			t.Fatal("fvec dimension")
		}
		rows = append(rows, b[i+4:i+width])
	}
	return rows, d
}
func floats5315(b []byte, d int) []float64 {
	v := make([]float64, d)
	for i := range v {
		v[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:])))
	}
	return v
}
