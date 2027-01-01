package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

type lanes5372 struct {
	m      mixed5366
	lo, hi vecBlock
}

func lanesOf5372(m mixed5366, t TypedType) lanes5372 {
	n := len(m.narrow) / m.d
	k := len(m.wide) / (m.d * 4)
	return lanes5372{m: m, lo: vecBlock{typ: t, code: vecU8, elems: m.narrow, norms: make([]atomic.Uint64, n)}, hi: vecBlock{typ: t, code: vecF32, elems: m.wide, norms: make([]atomic.Uint64, k)}}
}
func (l *lanes5372) distance(p *VectorProbe, i int, most float64, s *vecScratch) (float64, bool) {
	word := binary.LittleEndian.Uint64(l.m.tags[(i/64)*8:])
	rank := int(binary.LittleEndian.Uint32(l.m.ranks[(i/64)*4:])) + bits.OnesCount64(word&((uint64(1)<<uint(i%64))-1))
	if word&(uint64(1)<<uint(i%64)) != 0 {
		return l.lo.distance(p, rank, most, s)
	}
	return l.hi.distance(p, i-rank, most, s)
}
func normalized5372(b []byte) []byte {
	v := bytes.Clone(b)
	var norm float64
	for i := 0; i < len(v); i += 4 {
		x := float64(math.Float32frombits(binary.LittleEndian.Uint32(v[i:])))
		norm += x * x
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := 0; i < len(v); i += 4 {
			x := float64(math.Float32frombits(binary.LittleEndian.Uint32(v[i:])))
			binary.LittleEndian.PutUint32(v[i:], math.Float32bits(float32(x/norm)))
		}
	}
	return v
}
func mnist5372(t *testing.T) [][]byte {
	f, e := os.Open("/tmp/zs-mnist5343/t10k-images-idx3-ubyte.gz")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	b, e := io.ReadAll(z)
	if e != nil || len(b) != 16+10000*784 || binary.BigEndian.Uint32(b) != 2051 {
		t.Fatal("MNIST", e)
	}
	out := make([][]byte, 1024+8)
	for i := range out {
		for _, x := range b[16+i*784 : 16+(i+1)*784] {
			out[i] = binary.LittleEndian.AppendUint32(out[i], math.Float32bits(float32(x)))
		}
	}
	return out
}

var laneSink5372 float64

func TestMixedVectorLaneDistances5372(t *testing.T) {
	src := os.Getenv("ZS_SIFT5315")
	raw, d := readFvec5315(t, filepath.Join(src, "siftsmall_base.fvecs"))
	q, qd := readFvec5315(t, filepath.Join(src, "siftsmall_query.fvecs"))
	if d != 128 || qd != d {
		t.Fatal("SIFT")
	}
	m := mnist5372(t)
	for _, family := range []struct {
		name          string
		rows, queries [][]byte
		dim           int
	}{{"SIFT", raw[:1024], q[:8], 128}, {"MNIST", m[:1024], m[1024:], 784}} {
		typ := TypedType{Kind: TypedVector, Elem: TypedFloat32, Dim: uint32(family.dim)}
		n := len(family.rows)
		keys := make([]string, n)
		for i := range keys {
			keys[i] = fmt.Sprintf("%08d", i)
		}
		for _, fraction := range []int{1, 10, 50, 100} {
			vals := slices.Clone(family.rows)
			rng := rand.New(rand.NewSource(5372))
			for _, i := range rng.Perm(n)[:n*fraction/100] {
				vals[i] = normalized5372(vals[i])
			}
			vals[0] = make([]byte, 4*family.dim)
			vals[1] = bytes.Clone(vals[1])
			binary.LittleEndian.PutUint32(vals[1], 1<<31)
			// Block geometry same as actual stock. One carrier at a time.
			for _, metric := range []VectorMetric{VectorL2, VectorIP, VectorCosine} {
				for qi, srcQ := range family.queries {
					if qi%2 == 1 {
						srcQ = normalized5372(srcQ)
					}
					probe, e := NewVectorProbe(typ, metric, srcQ)
					if e != nil {
						t.Fatal(e)
					}
					var before, after []VectorCandidate
					var oldTime, newTime time.Duration
					for from := 0; from < n; from += 128 {
						to := min(n, from+128)
						k, v := keys[from:to], vals[from:to]
						wire := typ.vecEncode(k, v)
						old, e := typ.vecParseBlock(wire)
						if e != nil {
							t.Fatal(e)
						}
						x := make5366(typ, k, v, wire, old)
						x, e = parse5366(x.wire(), len(k), family.dim)
						if e != nil {
							t.Fatal(e)
						}
						lane := lanesOf5372(x, typ)
						var a, b vecScratch
						for i := range k {
							d0, ok0 := old.distance(probe, i, math.Inf(1), &a)
							d1, ok1 := lane.distance(probe, i, math.Inf(1), &b)
							if ok0 != ok1 || ok0 && math.Float64bits(d0) != math.Float64bits(d1) {
								t.Fatalf("%s %d %s row%d bit distance %x/%x ok%v/%v", family.name, fraction, metric, from+i, math.Float64bits(d0), math.Float64bits(d1), ok0, ok1)
							}
							if !ok0 {
								continue
							}
							before = append(before, VectorCandidate{k[i], d0})
							after = append(after, VectorCandidate{k[i], d1})
							for _, bound := range []float64{math.Nextafter(d0, math.Inf(-1)), d0, math.Nextafter(d0, math.Inf(1))} {
								u, p := old.distance(probe, i, bound, &a)
								v, q := lane.distance(probe, i, bound, &b)
								if p != q || (u <= bound) != (v <= bound) || u <= bound && math.Float64bits(u) != math.Float64bits(v) {
									t.Fatal("cutoff", family.name, fraction, metric, from+i, bound)
								}
							}
						}
						for rep := 0; rep < 8; rep++ {
							for _, method := range []int{rep % 2, 1 - rep%2} {
								start := time.Now()
								var sum float64
								for i := range k {
									if method == 0 {
										d, _ := old.distance(probe, i, math.Inf(1), &a)
										sum += d
									} else {
										d, _ := lane.distance(probe, i, math.Inf(1), &b)
										sum += d
									}
								}
								if method == 0 {
									oldTime += time.Since(start)
								} else {
									newTime += time.Since(start)
								}
								laneSink5372 = sum
							}
						}
					}
					slices.SortFunc(before, VectorCandidate.cmp)
					slices.SortFunc(after, VectorCandidate.cmp)
					if !slices.Equal(before, after) {
						t.Fatal("ordered ranks")
					}
					if qi == 0 {
						t.Logf("%s mixed%d %s %d exact ranks warm full %s/%s", family.name, fraction, metric, len(before), oldTime, newTime)
					}
				}
			}
		}
	}
}
