package main

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"testing"
)

type ma77Points struct {
	low, scale, chunks []int
	width              int
}

// Store the exact coordinates already used by the native probes. Compacting
// the samples to 48x48 and 512 elements makes those same probes choose each
// coordinate once in the same order, with no new numerical approximation.
func ma77ProbeGeom(rows, cols, pageElements int) ma77Points {
	x := ma77Points{width: pageElements}
	if rows >= 48 && cols >= 48 {
		x.low = make([]int, 0, 48*48)
		for i := range 48 {
			r := i * (rows - 1) / 47
			for j := range 48 {
				c := j * (cols - 1) / 47
				x.low = append(x.low, r*cols+c)
			}
		}
	}
	n := rows * cols
	if n >= 512 {
		x.scale = make([]int, 512)
		for i := range x.scale {
			x.scale[i] = i * (n - 1) / 511
		}
	}
	for _, points := range [][]int{x.low, x.scale} {
		for _, i := range points {
			x.chunks = append(x.chunks, i/pageElements)
		}
	}
	slices.Sort(x.chunks)
	x.chunks = slices.Compact(x.chunks)
	return x
}

func ma77GatherProbe(x ma77Points, n int, dt, bt ncNumcoreDType, target, base io.ReaderAt) (bool, bool, error) {
	if len(x.chunks) == 0 {
		return false, false, nil
	}
	w, bw := dt.Width(), bt.Width()
	a, b := make([]byte, len(x.chunks)*x.width*w), make([]byte, len(x.chunks)*x.width*bw)
	for j, cp := range x.chunks {
		start := cp * x.width
		span := min(x.width, n-start)
		if err := ncNumcore_readFull(target, a[j*x.width*w:j*x.width*w+span*w], int64(start*w)); err != nil {
			return false, false, err
		}
		if err := ncNumcore_readFull(base, b[j*x.width*bw:j*x.width*bw+span*bw], int64(start*bw)); err != nil {
			return false, false, err
		}
	}
	sample := func(inds []int) (tb []byte, bb ncNumcoreBase) {
		bb.DT = bt
		bb.Data = make([]byte, len(inds)*bw)
		tb = make([]byte, len(inds)*w)
		for j, i := range inds {
			p, ok := slices.BinarySearch(x.chunks, i/x.width)
			if !ok {
				panic("missing sample block")
			}
			k := p*x.width + i%x.width
			copy(tb[w*j:w*j+w], a[w*k:w*k+w])
			copy(bb.Data[bw*j:bw*j+bw], b[bw*k:bw*k+bw])
		}
		return
	}
	var low, aff bool
	if len(x.low) > 0 {
		t, b := sample(x.low)
		low = ncNumcore_probeLowRank(dt, b, t, 48, 48)
	}
	if len(x.scale) > 0 {
		t, b := sample(x.scale)
		aff = ncNumcore_probeScale(dt, b, t, 512)
	}
	return low, aff, nil
}

func TestMA77SparseProbeParity(t *testing.T) {
	for _, shape := range [][2]int{{40, 49}, {128, 256}, {511, 257}, {512, 2048}, {1024, 2048}} {
		m, n := shape[0], shape[1]
		for _, style := range []string{"rank", "scale", "noise"} {
			// Larger cases deterministically extend the verified sample.
			orig, target := ma77Tensor(t, style, m, n, ncNumcoreDF32)
			// Compatible mixed-width base, while the target retains the full-width transform.
			base := ncNumcoreBase{DT: ncNumcoreDBF16, Data: ma76Convert(orig.Data, orig.DT, ncNumcoreDBF16)}
			ll := ncNumcore_probeLowRank(ncNumcoreDF32, base, target, m, n)
			ss := ncNumcore_probeScale(ncNumcoreDF32, base, target, m*n)
			for _, page := range []int{128, 1024, 4096} {
				x := ma77ProbeGeom(m, n, page)
				a0, b0 := &ma76Reader{p: target}, &ma76Reader{p: base.Data}
				a, b, err := ma77GatherProbe(x, m*n, ncNumcoreDF32, ncNumcoreDBF16, a0, b0)
				if err != nil || a != ll || b != ss {
					t.Fatal(shape, style, page, a, b, ll, ss, err)
				}
				fmt.Printf("probe m=%d n=%d case=%s chunk_el=%d low=%v affine=%v full_bytes=%d probe_bytes=%d calls=%d\n",
					m, n, style, page, a, b, len(target)+len(base.Data), a0.total.Load()+b0.total.Load(), a0.calls.Load()+b0.calls.Load())
			}
		}
	}
}

func TestMA77SparseAuthentic(t *testing.T) {
	for _, co := range []struct{ a, b string }{{"p2", "p3"}, {"smb", "smi"}} {
		left, dt, cols := ma76Real(t, co.a, "holdout", 0)
		right, d2, other := ma76Real(t, co.b, "holdout", 0)
		if dt != d2 || cols != other || len(left) != len(right) {
			t.Fatal("bad pinned geometry")
		}
		n := len(right) / dt.Width()
		m := n / int(cols)
		base := ncNumcoreBase{DT: dt, Data: left}
		wantA := ncNumcore_probeLowRank(dt, base, right, m, int(cols))
		wantB := ncNumcore_probeScale(dt, base, right, n)
		for _, page := range []int{128, 1024, 4096} {
			p := ma77ProbeGeom(m, int(cols), page)
			l, r := &ma76Reader{p: left}, &ma76Reader{p: right}
			a, b, e := ma77GatherProbe(p, n, dt, dt, r, l)
			if e != nil || a != wantA || b != wantB {
				t.Fatal(co, page, a, b, wantA, wantB, e)
			}
			fmt.Printf("probe-authentic %s=>%s shape=%dx%d low=%v affine=%v full_bytes=%d probe_bytes=%d calls=%d\n",
				co.a, co.b, m, cols, a, b, len(left)+len(right), l.total.Load()+r.total.Load(), l.calls.Load()+r.calls.Load())
		}
	}
}

func BenchmarkMA77SparseGate(b *testing.B) {
	for _, shape := range [][2]int{{128, 256}, {512, 2048}} {
		rows, cols := shape[0], shape[1]
		base, target := ma77Tensor(b, "noise", rows, cols, ncNumcoreDF32)
		for _, size := range []int{0, 128, 1024, 4096} {
			x := ma77ProbeGeom(rows, cols, max(1, size))
			a, bb := bytes.NewReader(target), bytes.NewReader(base.Data)
			b.Run(fmt.Sprintf("%dx%d/page%d", rows, cols, size), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if size == 0 {
						full1, full2 := make([]byte, len(target)), make([]byte, len(base.Data))
						if ncNumcore_readFull(a, full1, 0) != nil || ncNumcore_readFull(bb, full2, 0) != nil {
							b.Fatal("whole reads")
						}
						v := ncNumcoreBase{DT: base.DT, Data: full2}
						ncNumcore_probeLowRank(base.DT, v, full1, rows, cols)
						ncNumcore_probeScale(base.DT, v, full1, rows*cols)
					} else if _, _, e := ma77GatherProbe(x, rows*cols, base.DT, base.DT, a, bb); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
