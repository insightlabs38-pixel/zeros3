// Compile only against the combined experimental patch.
package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"slices"
	"sort"
	"testing"
)

func TestMA79CandidateSemantics(t *testing.T) {
	rows := []struct {
		t, b ncNumcoreTensor
		ok   bool
	}{
		{ncNumcoreTensor{DT: ncNumcoreDF32, Len: 4096}, ncNumcoreTensor{DT: ncNumcoreDBF16, Len: 2048}, true},
		{ncNumcoreTensor{DT: ncNumcoreDBF16, Len: 4096}, ncNumcoreTensor{DT: ncNumcoreDF32, Len: 4096}, false},
		{ncNumcoreTensor{DT: ncNumcoreDF16, Len: 4096}, ncNumcoreTensor{DT: ncNumcoreDQ4_0, Len: 4096}, false},
		{ncNumcoreTensor{DT: ncNumcoreDQ4_0, Len: 180, Cols: 32}, ncNumcoreTensor{DT: ncNumcoreDF16, Len: 640}, true},
		{ncNumcoreTensor{DT: ncNumcoreDQ4_0, Len: 180, Cols: 32}, ncNumcoreTensor{DT: ncNumcoreDF32, Len: 640}, false},
		{ncNumcoreTensor{DT: ncNumcoreDQ4_0, Len: 180, Cols: 32}, ncNumcoreTensor{DT: ncNumcoreDQ4_0, Len: 180}, true},
		{ncNumcoreTensor{DT: ncNumcoreDQOther, Len: 180}, ncNumcoreTensor{DT: ncNumcoreDQOther, Len: 180}, true},
	}
	for _, r := range rows {
		if authZN7Compatible(r.t, r.b) != r.ok {
			t.Fatal(r)
		}
	}
	rr := rand.New(rand.NewSource(14798))
	for i := range 512 {
		var in []authZN7Score
		for j := range rr.Intn(4096) {
			in = append(in, authZN7Score{j, int64(rr.Intn(17))})
		}
		limit := rr.Intn(4)
		var out []authZN7Score
		for _, c := range in {
			out = authZN7Rank(out, limit, c)
		}
		sort.Slice(in, func(a, b int) bool {
			return cmp.Or(cmp.Compare(in[b].shared, in[a].shared), cmp.Compare(in[b].j, in[a].j)) < 0
		})
		if !slices.Equal(in[:min(len(in), limit)], out) {
			t.Fatal(i, "selection or tie differs", out)
		}
	}
}
func TestMA79CaptureAndCacheKey(t *testing.T) {
	var w authZN7Capture
	w.keep = true
	q := make([]byte, 3217)
	for i := range q {
		q[i] = byte((i * 61) % 83)
	}
	var witness []byte
	for w.n+int64(len(q)) <= authZN7CaptureCap {
		if n, e := w.Write(q); e != nil || n != len(q) {
			t.Fatal(n, e)
		}
		witness = append(witness, q...)
		n := 0
		for _, v := range w.pages {
			n += cap(v)
		}
		if n > authZN7CaptureCap {
			t.Fatal(n)
		}
	}
	if !w.keep || !bytes.Equal(bytes.Join(w.pages, nil), witness) {
		t.Fatal("captured bytes differ")
	}
	if _, e := w.Write(q); e != nil || w.keep || w.pages != nil || w.n != int64(len(witness)+len(q)) {
		t.Fatal("did not release oversized capture", e, w.n)
	}
	if _, e := w.Write(q); e != nil || w.pages != nil {
		t.Fatal("counter resumed storing unexpectedly")
	}
	id := [32]byte{0x52}
	bases := []ncNumcoreBaseIn{{ID: ncNumcoreID{1}, Len: 300}, {ID: ncNumcoreID{2}, Len: 200}}
	aux := []ncNumcoreAuxIn{{ID: ncNumcoreID{3}, Data: []byte{88}}, {ID: ncNumcoreID{4}, Data: []byte{22}}}
	x := authZN7PriceKey(id, bases, aux, ncNumcoreEncOpts{Workers: 2})
	cases := [][32]byte{
		authZN7PriceKey(id, []ncNumcoreBaseIn{bases[1], bases[0]}, aux, ncNumcoreEncOpts{Workers: 2}),
		authZN7PriceKey(id, bases, []ncNumcoreAuxIn{aux[1], aux[0]}, ncNumcoreEncOpts{Workers: 2}),
		authZN7PriceKey(id, bases, aux, ncNumcoreEncOpts{Workers: 2, NoNarrow: true}),
		authZN7PriceKey(id, bases, aux, ncNumcoreEncOpts{Workers: 1}),
	}
	for i, v := range cases {
		if v == x {
			t.Fatal("price key aliases distinct inputs", i)
		}
	}
	if x != authZN7PriceKey(id, slices.Clone(bases), slices.Clone(aux), ncNumcoreEncOpts{Workers: 2}) {
		t.Fatal("same price key differs")
	}
}

type ma79Write struct {
	fail         bool
	cancel       context.CancelFunc
	calls, bytes int
}

func (w *ma79Write) Write(p []byte) (int, error) {
	w.calls++
	if w.cancel != nil {
		w.cancel()
	}
	if w.fail {
		return len(p) / 2, nil
	}
	w.bytes += len(p)
	return len(p), nil
}
func TestMA79CapturedPublishCancellation(t *testing.T) {
	d := make([]byte, 2*xdPieceSize+25)
	ctx, cancel := context.WithCancel(context.Background())
	w := &ma79Write{cancel: cancel}
	if e := authZN7WriteCaptured(ctx, w, d); !errors.Is(e, context.Canceled) || w.calls != 1 || w.bytes != xdPieceSize {
		t.Fatal(e, w.calls, w.bytes)
	}
	if e := authZN7WriteCaptured(context.Background(), &ma79Write{fail: true}, d); !errors.Is(e, io.ErrShortWrite) {
		t.Fatal(e)
	}
}
func BenchmarkMA79PreparedAlias(b *testing.B) {
	const n = 240
	g := &ncNumcoreLayout{llamaNames: true}
	d := &authZN7Info{lay: &ncNumcoreLayout{}, name: map[string]int{}}
	pre := make([]string, n)
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("blk.%d.attn_q.weight", i)
		z := ncNumcoreTensor{Name: name, DT: ncNumcoreDF16, Len: 65536}
		g.T = append(g.T, z)
		h := zn7LlamaHFName(name)
		pre[i] = h
		d.name[h] = i
	}
	for _, m := range []string{"recompute", "prepared"} {
		x := &authZN7Info{lay: g, name: map[string]int{}}
		if m == "prepared" {
			x.aliases = pre
		}
		b.Run(m, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for i := range g.T {
					if j, ok := x.baseTensorIndex(i, d); !ok || j != i {
						b.Fatal(i, j, m)
					}
				}
			}
		})
	}
}
func BenchmarkMA79Ranking(b *testing.B) {
	rr := rand.New(rand.NewSource(9812))
	for _, n := range []int{24, 1024, 16384} {
		in := make([]authZN7Score, n)
		for j := range in {
			in[j] = authZN7Score{j, int64(rr.Intn(29))}
		}
		for _, mode := range []string{"full-sort", "bounded"} {
			b.Run(fmt.Sprintf("%d/%s", n, mode), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if mode == "full-sort" {
						z := slices.Clone(in)
						sort.Slice(z, func(a, b int) bool {
							return cmp.Or(cmp.Compare(z[b].shared, z[a].shared), cmp.Compare(z[b].j, z[a].j)) < 0
						})
					} else {
						var scratch [3]authZN7Score
						z := scratch[:0]
						for _, v := range in {
							z = authZN7Rank(z, 3, v)
						}
						if len(z) != 3 {
							b.Fatal(len(z))
						}
					}
				}
			})
		}
	}
}
