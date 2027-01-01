package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

type cost5315 struct {
	Family, Kernel          string
	Rows, Dim, Queries      int
	NS                      []float64
	MedianNS, OwnerConstant float64
}

var sink5315 float64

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
func TestNativeVectorKernelCost5315(t *testing.T) {
	oldP := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(oldP)
	root := os.Getenv("ZS_SIFT5315")
	rows, dim := readFvec5315(t, filepath.Join(root, "siftsmall_base.fvecs"))
	qs, qd := readFvec5315(t, filepath.Join(root, "siftsmall_query.fvecs"))
	if dim != qd || len(rows) != 10000 || len(qs) != 100 {
		t.Fatal("actual SIFT shape")
	}
	var ask [][]float64
	var qi [][]int32
	for i := 0; i < len(qs); i += 13 {
		q := floats5315(qs[i], dim)
		ask = append(ask, q)
		x := make([]int32, dim)
		for j, v := range q {
			x[j] = int32(v)
		}
		qi = append(qi, x)
	}
	bytesRows := make([][]byte, len(rows))
	for i, b := range rows {
		v := floats5315(b, dim)
		p := make([]byte, dim)
		for j, x := range v {
			if x < 0 || x > 255 || x != math.Trunc(x) {
				t.Fatal("SIFT byte control")
			}
			p[j] = byte(x)
		}
		bytesRows[i] = p
	}
	type arm struct {
		name     string
		constant float64
		fn       func(i, j int) float64
	}
	arms := []arm{
		{"float32-l2", vtPrices.floatL2, func(i, j int) float64 { return vecL2F32(ask[j], rows[i], math.Inf(1)) }},
		{"uint8-l2", vtPrices.byteL2, func(i, j int) float64 { return vecL2U8(ask[j], bytesRows[i], math.Inf(1)) }},
		{"integer-l2", vtPrices.byteL2, func(i, j int) float64 { return float64(vecL2Int(qi[j], bytesRows[i], math.MaxInt64)) }},
		{"float32-dot", vtPrices.dot, func(i, j int) float64 { return vecDotF32(ask[j], rows[i]) }},
		{"uint8-dot", vtPrices.dot, func(i, j int) float64 { return vecDotU8(ask[j], bytesRows[i]) }},
		{"integer-dot", vtPrices.dot, func(i, j int) float64 { return float64(vecDotInt(qi[j], bytesRows[i])) }},
	}
	for i := 0; i < len(rows); i += 97 {
		v := floats5315(rows[i], dim)
		for j, q := range ask {
			var l2, dot float64
			for k, x := range q {
				z := x - v[k]
				l2 += z * z
				dot += x * v[k]
			}
			for k, a := range arms {
				want := l2
				if k >= 3 {
					want = dot
				}
				if got := a.fn(i, j); got != want {
					t.Fatal("kernel identity", a.name, got, want)
				}
			}
		}
	}
	samples := map[string][]float64{}
	for round := 0; round < 6; round++ {
		for offset := range arms {
			n := offset
			if round%2 == 1 {
				n = len(arms) - 1 - offset
			}
			a := arms[(n+round)%len(arms)]
			start := time.Now()
			sum := 0.0
			for rep := 0; rep < 4; rep++ {
				for j := range ask {
					for i := range rows {
						sum += a.fn(i, j)
					}
				}
			}
			elapsed := time.Since(start)
			sink5315 += sum
			samples[a.name] = append(samples[a.name], float64(elapsed.Nanoseconds())/float64(4*len(ask)*len(rows)*dim))
		}
	}
	var result []cost5315
	for _, a := range arms {
		v := append([]float64(nil), samples[a.name]...)
		sort.Float64s(v)
		m := (v[2] + v[3]) / 2
		result = append(result, cost5315{"sift", a.name, len(rows), dim, len(ask), samples[a.name], m, a.constant})
		t.Logf("%s actual ns/element %.4f owner %.4f", a.name, m, a.constant)
	}
	if sink5315 == 0 {
		t.Fatal("vacuous kernel")
	}
	b, e := json.MarshalIndent(result, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(os.Getenv("ZS_OUT5315"), "kernel.json"), append(b, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
	fmt.Println("actual kernels", len(result), "queries", len(ask))
}
