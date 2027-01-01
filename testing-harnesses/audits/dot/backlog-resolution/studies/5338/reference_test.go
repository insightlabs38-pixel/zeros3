package main

import (
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

type cutFamily5338 struct {
	name     string
	rows, qs [][]byte
	dim      int
}
type cutReport5338 struct {
	Family, Kernel               string
	Width, K, Rows, Queries, Dim int
	Samples                      []float64
	MedianNSPerRow               float64
	MeanElements                 float64
}

func gzip5338(t *testing.T, path string) []byte {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	r, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	b, e := io.ReadAll(r)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func fashion5338(t *testing.T) cutFamily5338 {
	root := os.Getenv("ZS_FASHION5338")
	im := gzip5338(t, filepath.Join(root, "t10k-images-idx3-ubyte.gz"))
	labels := gzip5338(t, filepath.Join(root, "t10k-labels-idx1-ubyte.gz"))
	if len(im) != 16+10000*784 || len(labels) != 8+10000 || binary.BigEndian.Uint32(im) != 2051 || binary.BigEndian.Uint32(labels) != 2049 {
		t.Fatal("Fashion source")
	}
	group := make([][]int, 10)
	for i, b := range labels[8:] {
		group[b] = append(group[b], i)
	}
	var rows, qs [][]byte
	for _, g := range group {
		for _, i := range g[:500] {
			rows = append(rows, im[16+i*784:16+(i+1)*784])
		}
	}
	var qids []int
	for _, j := range []int{5, 7, 9} {
		qids = append(qids, group[j][650:1000]...)
	}
	for j := 0; j < 8; j++ {
		i := qids[j*(len(qids)-1)/7]
		qs = append(qs, im[16+i*784:16+(i+1)*784])
	}
	return cutFamily5338{"fashion", rows, qs, 784}
}
func sift5338(t *testing.T) cutFamily5338 {
	root := os.Getenv("ZS_SIFT5315")
	r, d := readFvec5315(t, filepath.Join(root, "siftsmall_base.fvecs"))
	q, qd := readFvec5315(t, filepath.Join(root, "siftsmall_query.fvecs"))
	if d != 128 || qd != d || len(r) != 10000 || len(q) != 100 {
		t.Fatal("SIFT geometry")
	}
	convert := func(rows [][]byte) [][]byte {
		out := make([][]byte, len(rows))
		for i, b := range rows {
			v := make([]byte, d)
			for j, x := range floats5315(b, d) {
				if x < 0 || x > 255 || float64(byte(x)) != x {
					t.Fatal("SIFT exact integer")
				}
				v[j] = byte(x)
			}
			out[i] = v
		}
		return out
	}
	var ask [][]byte
	for i := 0; i < 8; i++ {
		ask = append(ask, q[i*(len(q)-1)/7])
	}
	return cutFamily5338{"sift", convert(r), convert(ask), d}
}

var sink5338 float64

func TestNativeCutInterval5338(t *testing.T) {
	old := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(old)
	type arm struct {
		name string
		w    int
		f    func([]float64, []byte, float64) float64
		g    func([]int32, []byte, int64) int64
	}
	arms := []arm{
		{"f32", 8, cutF3285338, nil}, {"f32", 16, cutF32165338, nil}, {"f32", 32, vecL2F32, nil}, {"f32", 64, cutF32645338, nil}, {"f32", 128, cutF321285338, nil},
		{"u8", 8, cutU885338, nil}, {"u8", 16, cutU8165338, nil}, {"u8", 32, vecL2U8, nil}, {"u8", 64, cutU8645338, nil}, {"u8", 128, cutU81285338, nil},
		{"int", 8, nil, cutInt85338}, {"int", 16, nil, cutInt165338}, {"int", 32, nil, vecL2Int}, {"int", 64, nil, cutInt645338}, {"int", 128, nil, cutInt1285338},
	}
	var reports []cutReport5338
	for _, f := range []cutFamily5338{sift5338(t), fashion5338(t)} {
		f32 := make([][]byte, len(f.rows))
		for i, row := range f.rows {
			b := make([]byte, 0, f.dim*4)
			for _, x := range row {
				b = binary.LittleEndian.AppendUint32(b, math.Float32bits(float32(x)))
			}
			f32[i] = b
		}
		qf := make([][]float64, len(f.qs))
		qi := make([][]int32, len(f.qs))
		truth := make([][]int64, len(f.qs))
		limits := map[int][]int64{}
		for j, q := range f.qs {
			for _, x := range q {
				qf[j] = append(qf[j], float64(x))
				qi[j] = append(qi[j], int32(x))
			}
			for _, row := range f.rows {
				var d int64
				for n, x := range row {
					z := int64(x) - int64(q[n])
					d += z * z
				}
				truth[j] = append(truth[j], d)
			}
			order := append([]int64(nil), truth[j]...)
			sort.Slice(order, func(a, b int) bool { return order[a] < order[b] })
			for _, k := range []int{10, 100, 1000, 0} {
				lim := int64(math.MaxInt64)
				if k > 0 {
					lim = order[k-1]
				}
				limits[k] = append(limits[k], lim)
			}
		}
		call := func(a arm, j, i int, lim int64) float64 {
			if a.g != nil {
				return float64(a.g(qi[j], f.rows[i], lim))
			}
			row := f.rows[i]
			if a.name == "f32" {
				row = f32[i]
			}
			bound := float64(lim)
			if lim == math.MaxInt64 {
				bound = math.Inf(1)
			}
			return a.f(qf[j], row, bound)
		}
		for _, k := range []int{10, 100, 1000, 0} {
			work := map[int]int64{}
			for j, q := range f.qs {
				lim := limits[k][j]
				for i, raw := range f.rows {
					for _, a := range arms {
						v := call(a, j, i, lim)
						want := truth[j][i]
						if want <= lim && v != float64(want) || want > lim && !(v > float64(lim)) {
							t.Fatal("cutoff exactness", f.name, a.name, a.w, k, j, i, want, v, lim)
						}
					}
					for _, w := range []int{8, 16, 32, 64, 128} {
						var sum int64
						used := f.dim
						for n, x := range raw {
							z := int64(x) - int64(q[n])
							sum += z * z
							if (n+1)%w == 0 && n+1 < f.dim && sum > lim {
								used = n + 1
								break
							}
						}
						work[w] += int64(used)
					}
				}
			}
			samples := make([][]float64, len(arms))
			for rep := 0; rep < 4; rep++ {
				for j := 0; j < len(arms); j++ {
					a := (j + rep) % len(arms)
					if rep%2 == 1 {
						a = (len(arms) - 1 - j + rep) % len(arms)
					}
					start := time.Now()
					sum := 0.0
					for q := range f.qs {
						for i := range f.rows {
							sum += call(arms[a], q, i, limits[k][q])
						}
					}
					sink5338 += sum
					samples[a] = append(samples[a], float64(time.Since(start).Nanoseconds())/float64(len(f.qs)*len(f.rows)))
				}
			}
			for i, a := range arms {
				x := append([]float64(nil), samples[i]...)
				sort.Float64s(x)
				m := (x[1] + x[2]) / 2
				reports = append(reports, cutReport5338{f.name, a.name, a.w, k, len(f.rows), len(f.qs), f.dim, samples[i], m, float64(work[a.w]) / float64(len(f.rows)*len(f.qs))})
				t.Logf("%s k%d %s w%d ns/row %.2f elements %.2f", f.name, k, a.name, a.w, m, float64(work[a.w])/float64(len(f.rows)*len(f.qs)))
			}
		}
	}
	if sink5338 == 0 {
		t.Fatal("vacuous")
	}
	b, e := json.MarshalIndent(reports, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(os.Getenv("ZS_OUT5338"), "cut-native.json"), append(b, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
}
