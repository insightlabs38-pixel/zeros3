package main

import (
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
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
func mnist5343(t *testing.T) cutFamily5338 {
	root := os.Getenv("ZS_MNIST5343")
	im := gzip5338(t, filepath.Join(root, "t10k-images-idx3-ubyte.gz"))
	labels := gzip5338(t, filepath.Join(root, "t10k-labels-idx1-ubyte.gz"))
	if len(im) != 16+10000*784 || len(labels) != 8+10000 || binary.BigEndian.Uint32(im) != 2051 || binary.BigEndian.Uint32(labels) != 2049 {
		t.Fatal("MNIST source")
	}
	group := make([][]int, 10)
	for i, b := range labels[8:] {
		group[b] = append(group[b], i)
	}
	var rows, qs [][]byte
	var qids []int
	for _, g := range group {
		for _, i := range g[:len(g)/2] {
			rows = append(rows, im[16+i*784:16+(i+1)*784])
		}
		qids = append(qids, g[len(g)/2:]...)
	}
	for j := 0; j < 8; j++ {
		i := qids[j*(len(qids)-1)/7]
		qs = append(qs, im[16+i*784:16+(i+1)*784])
	}
	return cutFamily5338{"mnist", rows, qs, 784}
}
func windows5343(t *testing.T, name, path string, offset, dim, rows int) cutFamily5338 {
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if offset < 0 || len(b)-offset < (rows+8)*dim {
		t.Fatal("authentic source window geometry")
	}
	b = b[offset:]
	var data, qs [][]byte
	for i := 0; i < rows; i++ {
		data = append(data, b[i*dim:(i+1)*dim])
	}
	tail := len(b) / dim
	for i := 0; i < 8; i++ {
		at := (tail - 8 + i) * dim
		qs = append(qs, b[at:at+dim])
	}
	return cutFamily5338{name, data, qs, dim}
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
func stockU85357(q []float64, e []byte, most float64) float64 {
	var a [8]float64
	t := &vecU8Floats
	for {
		s0, s1, s2, s3, s4, s5, s6, s7 := a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7]
		for n := 0; n < vecLook && len(q) >= 8 && len(e) >= 8; n += 8 {
			p, r := (*[8]float64)(q), (*[8]byte)(e)
			d0, d1, d2, d3 := p[0]-t[r[0]], p[1]-t[r[1]], p[2]-t[r[2]], p[3]-t[r[3]]
			s0, s1, s2, s3 = s0+float64(d0*d0), s1+float64(d1*d1), s2+float64(d2*d2), s3+float64(d3*d3)
			d0, d1, d2, d3 = p[4]-t[r[4]], p[5]-t[r[5]], p[6]-t[r[6]], p[7]-t[r[7]]
			s4, s5, s6, s7 = s4+float64(d0*d0), s5+float64(d1*d1), s6+float64(d2*d2), s7+float64(d3*d3)
			q, e = q[8:], e[8:]
		}
		a = [8]float64{s0, s1, s2, s3, s4, s5, s6, s7}
		if len(q) < 8 {
			break
		}
		if d := vecSum(&a); d > most {
			return d
		}
	}
	for i, x := range q {
		d := x - t[e[i]]
		a[i] += float64(d * d)
	}
	return vecSum(&a)
}

var sink5357 float64

func fractional5357(a, b []byte) []float64 {
	out := make([]float64, len(a))
	for j, x := range a {
		out[j] = .75*float64(x) + .25*float64(b[j])
	}
	return out
}

type report5357 struct {
	Family                       string
	Dim, K                       int
	StockNS, CandidateNS         []float64
	StockMedian, CandidateMedian float64
}

func TestNativeWideU8Cut5357(t *testing.T) {
	raceInstrumented := false
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "-race" && setting.Value == "true" {
				raceInstrumented = true
			}
		}
	}
	old := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(old)
	families := []cutFamily5338{sift5338(t), mnist5343(t), windows5343(t, "go-byte-windows", os.Getenv("ZS_OWNER5343"), 0, 512, 4000), windows5343(t, "photo-byte-windows", os.Getenv("ZS_PHOTO5343"), 544, 1024, 1500)}
	var reports []report5357
	for _, f := range families {
		var qf [][]float64
		var truth [][]float64
		limits := map[int][]float64{}
		for j, q := range f.qs {
			fq := fractional5357(q, f.qs[(j+1)%len(f.qs)])
			qf = append(qf, fq)
			var distances []float64
			fraction := false
			for _, x := range fq {
				if x != math.Trunc(x) {
					fraction = true
				}
			}
			if !fraction {
				t.Fatal("vacuous fractional query", f.name, j)
			}
			for _, row := range f.rows {
				a := stockU85357(fq, row, math.Inf(1))
				b := selectedU85357(fq, row, math.Inf(1))
				if math.Float64bits(a) != math.Float64bits(b) {
					t.Fatal("full bits", f.name, j, a, b)
				}
				distances = append(distances, a)
			}
			truth = append(truth, distances)
			r := append([]float64(nil), distances...)
			sort.Float64s(r)
			for _, k := range []int{10, 100, 1000, 0} {
				v := math.Inf(1)
				if k != 0 {
					v = r[k-1]
				}
				limits[k] = append(limits[k], v)
			}
		}
		for _, k := range []int{10, 100, 1000, 0} {
			for j, q := range qf {
				limit := limits[k][j]
				for i, row := range f.rows {
					a, b := stockU85357(q, row, limit), selectedU85357(q, row, limit)
					want := truth[j][i]
					if want <= limit && (math.Float64bits(a) != math.Float64bits(want) || math.Float64bits(b) != math.Float64bits(want)) || want > limit && (!(a > limit) || !(b > limit)) {
						t.Fatal("cut semantics", f.name, k, j, i, want, a, b)
					}
				}
			}
			// Race correctness still compares every actual row and cutoff above.
			// Timing a race-instrumented kernel does not qualify performance.
			if raceInstrumented {
				continue
			}
			var x, y []float64
			for rep := 0; rep < 6; rep++ {
				for j := 0; j < 2; j++ {
					native := (rep+j)%2 == 1
					start := time.Now()
					sum := 0.0
					for qi, q := range qf {
						for _, row := range f.rows {
							if native {
								sum += selectedU85357(q, row, limits[k][qi])
							} else {
								sum += stockU85357(q, row, limits[k][qi])
							}
						}
					}
					sink5357 += sum
					ns := float64(time.Since(start).Nanoseconds()) / float64(len(f.rows)*len(qf))
					if native {
						y = append(y, ns)
					} else {
						x = append(x, ns)
					}
				}
			}
			med := func(a []float64) float64 {
				b := append([]float64(nil), a...)
				sort.Float64s(b)
				return (b[2] + b[3]) / 2
			}
			r := report5357{f.name, f.dim, k, x, y, med(x), med(y)}
			reports = append(reports, r)
			t.Logf("%s dim%d k%d old %.2f candidate %.2f ns/row", f.name, f.dim, k, r.StockMedian, r.CandidateMedian)
		}
	}
	// Exact dispatch edge geometries from real 784-dimensional MNIST byte vectors.
	f := families[1]
	for _, d := range []int{511, 512, 513} {
		for j, q := range f.qs {
			a := fractional5357(q, f.qs[(j+1)%len(f.qs)])[:d]
			for _, r := range f.rows[:128] {
				w := stockU85357(a, r[:d], math.Inf(1))
				if b := selectedU85357(a, r[:d], math.Inf(1)); math.Float64bits(b) != math.Float64bits(w) {
					t.Fatal("dispatch edge", d)
				}
				for _, limit := range []float64{w, w / 2, 0} {
					p := selectedU85357(a, r[:d], limit)
					if w <= limit && p != w || w > limit && !(p > limit) {
						t.Fatal("dispatch bound", d)
					}
				}
			}
		}
	}
	if raceInstrumented {
		t.Log("race: all exact row/cutoff/dispatch-edge controls retained; performance-only repetitions omitted")
		return
	}
	if sink5357 == 0 {
		t.Fatal("vacuous")
	}
	b, e := json.MarshalIndent(reports, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(os.Getenv("ZS_OUT5357"), "wide-native.json")
	if _, err := os.Stat(path); err == nil {
		path = filepath.Join(os.Getenv("ZS_OUT5357"), "wide-native-repeat.json")
	}
	if e = os.WriteFile(path, append(b, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
}
func TestNativeWideTyped5357(t *testing.T) {
	f := mnist5343(t)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,784)"}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	root, e := s.TypedCreate(&schema, "native-wide-u8-reference")
	if e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedOpen(root.ID, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	field, ok := r.Schema().Field("v")
	if !ok {
		t.Fatal("field")
	}
	tuples := map[string]int{}
	var ops []TypedOp
	for i, b := range f.rows[:512] {
		k := []TypedValue{TypedInt(int64(i))}
		tuple, e := r.Schema().Tuple(k)
		if e != nil {
			t.Fatal(e)
		}
		tuples[string(tuple)] = i
		raw := make([]float64, len(b))
		for j, x := range b {
			raw[j] = float64(x)
		}
		v, e := VectorValue(field.Type, raw)
		if e != nil {
			t.Fatal(e)
		}
		ops = append(ops, TypedOp{Op: "put", Key: k, Set: []TypedCell{{ID: field.ID, TypedValue: v}}})
	}
	r.Close()
	rr, e := s.TypedCommit(root.ID, &TypedBatch{Expect: root.Gen, Ops: ops})
	if e != nil {
		t.Fatal(e)
	}
	r, e = s.TypedOpen(root.ID, rr.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	total := 0
	if e = r.Vectors(context.Background(), "v", "", func(blk *VectorRows) error {
		if blk.b.code != vecU8 {
			return fmt.Errorf("expected native byte vector block")
		}
		total += blk.Len()
		return nil
	}); e != nil || total != 512 {
		t.Fatal("native vector code", e, total)
	}
	for j, q := range f.qs {
		qf := fractional5357(q, f.qs[(j+1)%len(f.qs)])
		v, e := VectorValue(field.Type, qf)
		if e != nil {
			t.Fatal(e)
		}
		got, st, e := r.Nearest(context.Background(), &VectorSearch{Field: "v", Metric: VectorL2, Queries: [][]byte{v.B}, K: 10})
		if e != nil || len(got) != 1 || len(got[0]) != 10 || st.Vectors != 512 {
			t.Fatal("native nearest", e, st)
		}
		type c struct {
			id int
			d  float64
		}
		var want []c
		for i, raw := range f.rows[:512] {
			want = append(want, c{i, stockU85357(qf, raw, math.Inf(1))})
		}
		sort.Slice(want, func(i, j int) bool {
			if want[i].d != want[j].d {
				return want[i].d < want[j].d
			}
			return want[i].id < want[j].id
		})
		for i, a := range got[0] {
			if id, ok := tuples[a.Tuple]; !ok || id != want[i].id || math.Float64bits(a.Distance) != math.Float64bits(want[i].d) {
				t.Fatal("native rank exactness", j, i)
			}
		}
	}
}

func selectedU85357(q []float64, e []byte, most float64) float64 {
	if len(q) >= 512 {
		return vecL2U8Wide(q, e, most)
	}
	return vecL2U8(q, e, most)
}
