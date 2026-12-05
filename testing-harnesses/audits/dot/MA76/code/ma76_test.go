package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
)

type ma76Reader struct {
	p            []byte
	calls, total atomic.Int64
}

func (r *ma76Reader) ReadAt(p []byte, off int64) (int, error) {
	r.calls.Add(1)
	r.total.Add(int64(len(p)))
	if off < 0 || off > int64(len(r.p)) {
		return 0, io.EOF
	}
	n := copy(p, r.p[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
func (r *ma76Reader) reset() {
	r.calls.Store(0)
	r.total.Store(0)
}
func ma76Real(t testing.TB, label, part string, i int) ([]byte, ncNumcoreDType, int64) {
	t.Helper()
	dir := os.Getenv("MA76_CORPUS")
	if dir == "" {
		t.Fatal("set MA76_CORPUS to verified LR46 acquisition")
	}
	b, e := os.ReadFile(filepath.Join(dir, label+".json"))
	if e != nil {
		t.Fatal(e)
	}
	var manifest []struct {
		File, Dtype, Sha256 string
		N                   int
		Cols                int64
	}
	if e = json.Unmarshal(b, &manifest); e != nil {
		t.Fatal(e)
	}
	f := fmt.Sprintf("%s-%d-%s.bin", label, i, part)
	for _, m := range manifest {
		if m.File != f {
			continue
		}
		b, e = os.ReadFile(filepath.Join(dir, m.File))
		hash := sha256.Sum256(b)
		if e != nil || len(b) != m.N || hex.EncodeToString(hash[:]) != m.Sha256 {
			t.Fatalf("unverified %s: %v", f, e)
		}
		d := ncNumcoreDF32
		if m.Dtype == "BF16" {
			d = ncNumcoreDBF16
		}
		if m.Dtype == "F16" {
			d = ncNumcoreDF16
		}
		if d.String() != m.Dtype || m.Cols <= 0 || int64(len(b))%(m.Cols*int64(d.Width())) != 0 {
			t.Fatal("bad dtype/shape", m)
		}
		return b, d, m.Cols
	}
	t.Fatal("no range in manifest", f)
	return nil, 0, 0
}
func ma76Layout(n int, d ncNumcoreDType, cols int64) *ncNumcoreLayout {
	return &ncNumcoreLayout{Size: int64(n), T: []ncNumcoreTensor{{Name: "probe", DT: d, Cols: cols, Len: int64(n)}}}
}
func ma76Convert(in []byte, from, to ncNumcoreDType) []byte {
	base := ncNumcoreBase{DT: from, Data: in}
	b := make([]byte, base.n()*to.Width())
	for i := range base.n() {
		ncNumcorePutLE(b, to.Width(), i, ncNumcore_idPred(to, base, i))
	}
	return b
}

type ma76FloatCase struct {
	tgt   *ma76Reader
	lay   *ncNumcoreLayout
	bases []ncNumcoreBaseIn
	cands []ncNumcoreCand
	srcs  []*ma76Reader
}

func ma76Floats(t testing.TB, cohort string, candidates int, permutation bool) ma76FloatCase {
	t.Helper()
	a, b := "smb", "smi"
	if cohort == "pythia" {
		a, b = "p2", "p3"
	}
	target, d, cols := ma76Real(t, b, "holdout", 1)
	base, dt, bc := ma76Real(t, a, "holdout", 1)
	if cols != bc || dt != d || len(base) != len(target) {
		t.Fatal("unaligned real tensors")
	}
	f := ma76FloatCase{tgt: &ma76Reader{p: target}, lay: ma76Layout(len(target), d, cols)}
	for i := range candidates {
		data := append([]byte(nil), base...)
		dtype := d
		var perm ncNumcorePermHint
		switch i % 4 {
		case 0:
			if i > 0 {
				data = ma76Convert(data, d, ncNumcoreDF32)
				dtype = ncNumcoreDF32
			}
		case 1:
			data = ma76Convert(data, d, ncNumcoreDF32)
			dtype = ncNumcoreDF32
		case 2:
			// Wrong corresponding weights without synthetic float artifacts.
			n := int(cols) * d.Width()
			copy(data, base[n:])
			copy(data[len(data)-n:], base[:n])
		case 3:
			if permutation {
				perm = ncNumcorePermHint{Kind: 1, Heads: 2}
				if len(data)/(d.Width()*int(cols))%4 != 0 {
					perm.Heads = 1
				}
			}
			if i > 3 {
				data = ma76Convert(data, d, ncNumcoreDF32)
				dtype = ncNumcoreDF32
			}
		}
		read := &ma76Reader{p: data}
		id := ncNumcoreID(sha256.Sum256(append(append([]byte(nil), data...), byte(i))))
		f.bases = append(f.bases, ncNumcoreBaseIn{ID: id, Len: int64(len(data)), Src: ncNumcoreRawSource{R: read, L: ma76Layout(len(data), dtype, cols)}})
		f.cands = append(f.cands, ncNumcoreCand{Slot: i, TIdx: 0, Perm: perm})
		f.srcs = append(f.srcs, read)
	}
	return f
}
func (f ma76FloatCase) open(o ncNumcoreEncOpts) *ncNumcore_encoder {
	if o.Window == 0 {
		o.Window = 8192
	}
	if o.SampleEl == 0 {
		o.SampleEl = 8192
	}
	return &ncNumcore_encoder{ctx: context.Background(), tgt: f.tgt, lay: f.lay, bases: f.bases, cands: func(int) []ncNumcoreCand { return f.cands }, o: o, st: &ncNumcoreEncStats{Picks: make([]int, len(f.lay.T))}, auxUsed: map[int]int{}}
}
func (f ma76FloatCase) clear() {
	f.tgt.reset()
	for _, r := range f.srcs {
		r.reset()
	}
}
func (f ma76FloatCase) baseIO() (calls, total int64) {
	for _, r := range f.srcs {
		calls += r.calls.Load()
		total += r.total.Load()
	}
	return
}
func TestMA76FloatOutput(t *testing.T) {
	for _, co := range []string{"pythia", "smol"} {
		for _, opt := range []struct {
			count                  int
			perm, full, structural bool
		}{{1, false, false, false}, {8, false, false, false}, {8, true, false, false}, {5, true, true, false}, {6, false, false, true}} {
			f := ma76Floats(t, co, opt.count, opt.perm)
			var out bytes.Buffer
			f.clear()
			st, e := ncNumcoreEncode(context.Background(), &out, f.tgt, f.lay, f.bases, func(int) []ncNumcoreCand { return f.cands }, nil,
				ncNumcoreEncOpts{Window: 8192, SampleEl: 2048, Workers: 2, Exhaustive: opt.full, Structured: opt.structural})
			if e != nil {
				t.Fatal(e)
			}
			hash := sha256.Sum256(out.Bytes())
			fmt.Printf("ma76-out float %s c=%d perm=%v full=%v struct=%v hash=%x bytes=%d picks=%v evaluations=%d,%d modes=%v depth=%v narrow=%d\n", co, opt.count, opt.perm, opt.full, opt.structural, hash, out.Len(), st.Picks, st.CandEvals, st.FullEvals, st.ModeCount, st.Depth, st.Narrowed)
			bc, bt := f.baseIO()
			fmt.Printf("ma76-reads float %s c=%d perm=%v full=%v struct=%v target=%d,%d base=%d,%d\n", co, opt.count, opt.perm, opt.full, opt.structural, f.tgt.calls.Load(), f.tgt.total.Load(), bc, bt)
		}
	}
}
func TestMA76SampleFloor(t *testing.T) {
	// The old practical comparison panel is unaffected. New legal small
	// programmatic sample settings must not discard all candidates or fail.
	if os.Getenv("MA76_FLOOR") != "1" {
		t.Skip("exercise new sample geometry")
	}
	f := ma76Floats(t, "smol", 7, false)
	for _, want := range []int{1, 2, 31, 63, 64, 65, 127, 128, 129, 511, 512, 8192} {
		e := f.open(ncNumcoreEncOpts{SampleEl: want})
		sp := ncNumcore_sampleSpans(9001, want)
		total := int64(0)
		for _, p := range sp {
			if p[0] < 0 || p[1] <= p[0] || p[1] > 9001 {
				t.Fatalf("bad span %v", sp)
			}
			total += p[1] - p[0]
		}
		if total <= 0 || total > int64(want) {
			t.Fatalf("want=%d read=%d", want, total)
		}
		if _, err := e.planFloat(0, &f.lay.T[0]); err != nil {
			t.Fatal(err)
		}
	}
}

func ma76Quant(t testing.TB, d ncNumcoreDType, rows, weights, bases int, from ncNumcoreDType, miss bool) *ncNumcore_encoder {
	t.Helper()
	q, _ := d.QType()
	p, pd, _ := ma76Real(t, "smb", "holdout", 0)
	const cols = 256
	p = p[:min(len(p), 2*rows*cols)]
	rows = len(p) / (2 * cols)
	p = p[:rows*2*cols]
	lane := ma76Convert(p, pd, from)
	x := ncNumcore_floatsOf(ncNumcoreBase{DT: from, Data: lane}, false)
	n, err := ncQcoreOutLen(q, len(x), cols)
	if err != nil {
		t.Fatal(err)
	}
	var in []float32
	f := ma76FloatCase{}
	for i := range bases {
		b := append([]byte(nil), lane...)
		if i > 0 {
			stride := cols * from.Width()
			n := i * stride
			copy(b, lane[n:])
			copy(b[len(lane)-n:], lane[:n])
		}
		r := &ma76Reader{p: b}
		f.srcs = append(f.srcs, r)
		id := ncNumcoreID(sha256.Sum256(append(append([]byte(nil), b...), byte(i))))
		f.bases = append(f.bases, ncNumcoreBaseIn{ID: id, Len: int64(len(b)), Src: ncNumcoreRawSource{R: r, L: ma76Layout(len(b), from, cols)}})
		f.cands = append(f.cands, ncNumcoreCand{Slot: i, TIdx: 0})
	}
	matrix := make([]*ncQcoreIMatrix, weights)
	qaux := make([]ncNumcoreAuxIn, weights)
	for i := range matrix {
		w := make([]float32, cols)
		for k := range w {
			w[k] = 0.25 + float32(1+(k*(i+3)+k/3)%51)/25
		}
		if i == 0 {
			in = w
		}
		matrix[i] = &ncQcoreIMatrix{W: map[string][]float32{"probe": w}}
		qaux[i].ID = ncNumcoreID(sha256.Sum256([]byte{byte(i), 0x32}))
	}
	store := make([]byte, n)
	if err = ncQcoreQuantize(store, q, x, cols, in, ncQcoreStrict); err != nil {
		t.Fatal(err)
	}
	if miss {
		for i := range store {
			store[i] ^= byte(1 + i%251)
		}
	}
	f.tgt = &ma76Reader{p: store}
	f.lay = ma76Layout(len(store), d, cols)
	e := f.open(ncNumcoreEncOpts{Window: 8192})
	e.im = matrix
	e.aux = qaux
	return e
}
func TestMA76QuantPortfolio(t *testing.T) {
	for _, tc := range []struct {
		d, from              ncNumcoreDType
		rows, weights, bases int
		miss                 bool
	}{
		{ncNumcoreDQ4_0, ncNumcoreDF32, 48, 3, 3, false},
		{ncNumcoreDQ8_0, ncNumcoreDF16, 35, 2, 2, false},
		{ncNumcoreDQ4_K, ncNumcoreDBF16, 48, 2, 2, false},
		{ncNumcoreDIQ4_XS, ncNumcoreDF32, 24, 2, 2, false},
		{ncNumcoreDQ4_0, ncNumcoreDF32, 39, 2, 2, true},
	} {
		e := ma76Quant(t, tc.d, tc.rows, tc.weights, tc.bases, tc.from, tc.miss)
		tensor := &e.lay.T[0]
		_, _, _, n, cols, rows, ok := ncNumcore_qgeom(tensor)
		if !ok {
			t.Fatal("bad q geometry")
		}
		vs := e.quantVariants(0, tensor, n, cols)
		ex, sb, err := e.quantEval(tensor, vs, rows)
		if err != nil {
			t.Fatal(err)
		}
		e.st.CandEvals = 0
		p, err := e.planQuant(0, tensor)
		if err != nil {
			t.Fatal(err)
		}
		pick := "none"
		if p != nil {
			pick = fmt.Sprintf("ref:%v q:%v win:%d depth:%d", *p.ref, *p.q, p.win, p.depth)
		}
		if tc.miss && p != nil {
			t.Fatal("negative target selected exact producer")
		}
		if !tc.miss && p == nil {
			t.Fatal("exact producer was dropped")
		}
		qr := e.tgt.(*ma76Reader)
		fmt.Printf("ma76-out quant %s/%s rows=%d weights=%d miss=%v sb=%d ex=%v pick=%v evals=%d\n", tc.d, tc.from, rows, tc.weights, tc.miss, sb, ex, pick, e.st.CandEvals)
		fmt.Printf("ma76-reads quant %s/%s miss=%v target=%d,%d\n", tc.d, tc.from, tc.miss, qr.calls.Load(), qr.total.Load())
		// Exercise the ordinary encoder, aux parser and per-window rebuild
		// using the same true producer and the same guaranteed-negative target.
		for i, m := range e.im {
			w := m.W["probe"]
			raw := binary.LittleEndian.AppendUint32(nil, 1)
			raw = binary.LittleEndian.AppendUint32(raw, 5)
			raw = append(raw, "probe"...)
			raw = binary.LittleEndian.AppendUint32(raw, 1)
			raw = binary.LittleEndian.AppendUint32(raw, uint32(len(w)))
			for _, v := range w {
				raw = binary.LittleEndian.AppendUint32(raw, math.Float32bits(v))
			}
			e.aux[i].Data = raw
		}
		var arch bytes.Buffer
		st, err := ncNumcoreEncode(context.Background(), &arch, e.tgt, e.lay, e.bases, e.cands, e.aux, ncNumcoreEncOpts{Window: 8192, Workers: 2, CompactBases: true})
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(arch.Bytes())
		fmt.Printf("ma76-out quant archive %s/%s miss=%v hash=%x bytes=%d picks=%v qexact=%d patches=%d\n", tc.d, tc.from, tc.miss, hash, arch.Len(), st.Picks, st.QuantExact, st.QuantPatch)

	}
}

func BenchmarkMA76FloatPlan(b *testing.B) {
	for _, co := range []string{"smol", "pythia"} {
		for _, kind := range []string{"one", "mixed", "permuted", "oracle", "structured"} {
			k := 8
			if kind == "one" {
				k = 1
			}
			if kind == "oracle" {
				k = 5
			}
			f := ma76Floats(b, co, k, kind == "permuted")
			o := ncNumcoreEncOpts{Window: 8192, SampleEl: 8192, Exhaustive: kind == "oracle", Structured: kind == "structured", MaxStruct: 4 << 20}
			b.Run(co+"/"+kind, func(b *testing.B) {
				b.ReportAllocs()
				f.clear()
				for b.Loop() {
					e := f.open(o)
					if _, err := e.planFloat(0, &f.lay.T[0]); err != nil {
						b.Fatal(err)
					}
				}
				c, t := f.baseIO()
				b.ReportMetric(float64(f.tgt.calls.Load())/float64(b.N), "tread/op")
				b.ReportMetric(float64(f.tgt.total.Load())/float64(b.N), "tbytes/op")
				b.ReportMetric(float64(c)/float64(b.N), "bread/op")
				b.ReportMetric(float64(t)/float64(b.N), "bbytes/op")
			})
		}
	}
}
func BenchmarkMA76QuantEval(b *testing.B) {
	for _, tc := range []struct {
		dt, from       ncNumcoreDType
		rows, w, bases int
	}{
		{ncNumcoreDQ4_0, ncNumcoreDF32, 96, 0, 1},
		{ncNumcoreDQ4_0, ncNumcoreDF32, 96, 5, 2},
		{ncNumcoreDQ4_0, ncNumcoreDF16, 96, 5, 2},
		{ncNumcoreDQ4_K, ncNumcoreDBF16, 64, 3, 1},
		{ncNumcoreDQ8_0, ncNumcoreDF32, 128, 0, 1},
	} {
		e := ma76Quant(b, tc.dt, tc.rows, tc.w, tc.bases, tc.from, false)
		t := &e.lay.T[0]
		_, _, _, n, cols, rows, _ := ncNumcore_qgeom(t)
		vs := e.quantVariants(0, t, n, cols)
		ref, blocks, err := e.quantEval(t, vs, rows)
		if err != nil {
			b.Fatal(err)
		}
		k := fmt.Sprintf("%s/%s/w%d_b%d", tc.dt, tc.from, tc.w, tc.bases)
		b.Run(k, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				out, nb, err := e.quantEval(t, vs, rows)
				if err != nil || nb != blocks || !reflect.DeepEqual(ref, out) {
					b.Fatal(err, nb, blocks, out)
				}
			}
		})
	}
}

// A frozen bit-pattern digest makes any accidental change in the old proxy
// observable when comparing separately compiled exact candidates.
func TestMA76NativeProxyBits(t *testing.T) {
	rr := rand.New(rand.NewSource(222019))
	h := sha256.New()
	for _, d := range []ncNumcoreDType{ncNumcoreDF32, ncNumcoreDF16, ncNumcoreDBF16} {
		for i := range 2048 {
			n := (i % 251) * d.Width()
			p, q := make([]byte, n), make([]byte, n)
			rr.Read(p)
			rr.Read(q)
			f := ncNumcore_nrcProxy(d, ncNumcoreMakeResidual(ncNumcoreRKey, d.Width(), q, p), p)
			var a [8]byte
			binary.LittleEndian.PutUint64(a[:], math.Float64bits(f))
			h.Write(a[:])
		}
	}
	fmt.Printf("ma76-out native proxy digest=%x\n", h.Sum(nil))
}
