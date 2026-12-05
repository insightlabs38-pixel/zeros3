package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func ma66Data(n int, seed uint64, repeated bool) []byte {
	r := rand.New(rand.NewPCG(seed, 66))
	b := make([]byte, n)
	for i := range b {
		if repeated && i >= 223 && i%711 >= 29 {
			b[i] = b[i-223]
			continue
		}
		b[i] = byte(r.Uint64())
	}
	return b
}

func ma66WriteFeatures(h io.Writer, fs []rsFeat, lvl uint8) {
	h.Write([]byte{lvl})
	h.Write(binary.AppendUvarint(nil, uint64(len(fs))))
	for _, f := range fs {
		var q [13]byte
		binary.LittleEndian.PutUint64(q[:], f.h)
		binary.LittleEndian.PutUint32(q[8:], f.pos)
		q[12] = f.lvl
		h.Write(q[:])
	}
}

func ma66RefScan(out []rsFeat, b []byte, a, e int, base int64, level *uint8, limit int) []rsFeat {
	if e <= a || len(b) < a+32 {
		return out
	}
	for i := a; i < e; i++ {
		h := dwDcore_rollInit(b[i : i+32])
		z := bits.LeadingZeros64(h * rsSampleK)
		if z < int(*level) {
			continue
		}
		out = append(out, rsFeat{dwDcore_mix64(h), uint32(min((base+int64(i))>>rsPosShift, math.MaxUint32)), uint8(z)})
		if len(out) > limit {
			*level++
			out = slices.DeleteFunc(out, func(f rsFeat) bool { return f.lvl < *level })
		}
	}
	return out
}

func TestMA66WindowFeatures(t *testing.T) {
	h := sha256.New()
	for _, n := range []int{0, 1, 30, 31, 32, 33, 64, 257, 4096, 16383} {
		for _, pat := range []int{0, 1, 2} {
			b := ma66Data(n, 199, pat == 1)
			if pat == 2 {
				clear(b)
			}
			for _, level := range []uint8{0, 1, 3, 7, 11, 64, 65} {
				for _, limit := range []int{1, 7, 64, 650} {
					for _, base := range []int64{0, 19, int64(math.MaxUint32+10) << rsPosShift} {
						a, e := 0, max(0, n-31)
						if n >= 64 {
							a = 11
							e = max(a, n-33)
						}
						la, lb := level, level
						seed := []rsFeat{{17, 7, 20}}
						got := rsScan(slices.Clone(seed), b, a, e, base, &la, limit)
						want := ma66RefScan(slices.Clone(seed), b, a, e, base, &lb, limit)
						if la != lb || !reflect.DeepEqual(got, want) {
							t.Fatalf("n=%d pat=%d level=%d limit=%d base=%d: got %d/%d want %d/%d", n, pat, level, limit, base, len(got), la, len(want), lb)
						}
						ma66WriteFeatures(h, got, la)
					}
				}
			}
		}
	}
	t.Logf("MA66SCAN %x", h.Sum(nil))
}

func TestMA66PlannerFeatures(t *testing.T) {
	h := sha256.New()
	for _, n := range []int{0, 31, 32, 100, 96001, (1 << 20) - 2, (1 << 20) + 211, (4 << 20) + 30, (4 << 20) + 31, (4 << 20) + 7000, 7 << 20} {
		for _, p0 := range []rsParams{rsDefaultParams(), {MinLevel: 1, MaxFeat: 13, Rare: 3, Short: 5}} {
			b := ma66Data(n, uint64(65+n), n%2 == 0)
			a, l := p0.features(b)
			if n < 32 && a != nil {
				t.Fatal("short piece did not return nil features")
			}
			for k, f := range a {
				if f.lvl < l || k > 0 && a[k-1].h >= f.h {
					t.Fatal("bad sampled order/lvl", n, k, l)
				}
			}
			ma66WriteFeatures(h, a, l)
			if n <= 2<<20 {
				sk, rs, lev, err := p0.sketchFeaturesAt(bytes.NewReader(b), int64(n), 16)
				if err != nil {
					t.Fatal(err)
				}
				ma66WriteFeatures(h, rs, lev)
				for _, k := range sk {
					h.Write(binary.LittleEndian.AppendUint64(nil, k))
				}
			}
		}
	}
	t.Logf("MA66FEATURE %x", h.Sum(nil))
}

// Return fixed-position feature lists. A controlled prefix repetition lets
// us separate nearly unique hash distributions from related versions.
func ma66Grid(per, n, distrib int) ([][]rsFeat, []uint8) {
	r := rand.New(rand.NewPCG(7766, uint64(distrib)))
	base := make([]uint64, per)
	for i := range base {
		base[i] = r.Uint64()
		if distrib == 3 {
			base[i] = uint64(i)<<52 | 0xd0d0
		}
	}
	out := make([][]rsFeat, n)
	levels := make([]uint8, n)
	for v := range out {
		levels[v] = uint8(6 + v%4)
		fs := make([]rsFeat, per)
		for i, q := range base {
			if distrib == 0 || distrib == 1 && i%8 < 3 || distrib == 2 && i%20 == 0 {
				q = r.Uint64()
			}
			fs[i] = rsFeat{q, uint32(i*59 + v%97), uint8(6 + (i+v)%8)}
		}
		slices.SortFunc(fs, func(a, b rsFeat) int {
			if a.h < b.h {
				return -1
			}
			if a.h > b.h {
				return 1
			}
			return 0
		})
		out[v] = fs
	}
	return out, levels
}

func TestMA66Postings(t *testing.T) {
	h := sha256.New()
	for _, z := range [][3]int{{0, 1, 0}, {7, 17, 0}, {48, 64, 2}, {384, 512, 1}, {512, 700, 2}, {384, 512, 0}, {192, 768, 3}} {
		f, l := ma66Grid(z[0], z[1], z[2])
		x := newRSIndex(rsDefaultParams(), f, l)
		want := map[uint64][]int32{}
		var keys []uint64
		for v, a := range f {
			for _, k := range a {
				if _, ok := want[k.h]; !ok {
					keys = append(keys, k.h)
				}
				want[k.h] = append(want[k.h], int32(v))
			}
		}
		slices.Sort(keys)
		for _, s := range keys {
			got := x.postings(s)
			if !slices.Equal(got, want[s]) {
				t.Fatalf("pattern %v posting %x: got %d want %d", z, s, len(got), len(want[s]))
			}
			h.Write(binary.AppendUvarint(nil, uint64(len(got))))
			for _, v := range got {
				h.Write(binary.AppendUvarint(nil, uint64(v)))
			}
			if q, same := want[s^0x1001]; !same && len(x.postings(s^0x1001)) != 0 {
				t.Fatal("reported a false posting", q)
			}
		}
		for _, n := range []uint64{0, 1, 1 << 63, ^uint64(0)} {
			if !slices.Equal(x.postings(n), want[n]) {
				t.Fatal("miss or edge changed", n)
			}
		}
		t.Logf("MA66MEM synthetic=%v entries=%d unique=%d index_B=%d", z, z[0]*z[1], len(keys), x.Bytes())
	}
	t.Logf("MA66POST %x", h.Sum(nil))
}

func ma66RankGrid(dense bool, n int) (*rsIndex, []int32) {
	f, l := ma66Grid(24, n, 1)
	f[0] = make([]rsFeat, 768)
	for i := range f[0] {
		hash := sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(30017+i)))
		it := rsFeat{binary.LittleEndian.Uint64(hash[:]), uint32(i * 117), uint8(9 + i%5)}
		f[0][i] = it
		v := 1 + i%(n-1)
		f[v] = append(f[v], it)
		if dense {
			for j := range 11 {
				u := 1 + (v+j*41)%(n-1)
				f[u] = append(f[u], it)
			}
		}
	}
	for i, a := range f {
		f[i] = rsNorm(a, 0)
	}
	p := rsDefaultParams()
	p.Short = 8
	s := make([]int32, len(f[0]))
	for i := range s {
		s[i] = int32(1 + i%17)
	}
	return newRSIndex(p, f, l), s
}
func TestMA66Ranking(t *testing.T) {
	h := sha256.New()
	for _, d := range []bool{false, true} {
		x, s := ma66RankGrid(d, 1024)
		for _, p := range []int{3, 8, 24, 80, 256} {
			x.p.Short = p
			for _, share := range [][]int32{nil, s} {
				y := x.rank(0, 1<<20, func(id int32) bool { return id%7 != 0 }, []int32{2, 5, 0, 12, 2, 17, 44, 6}, share)
				for i, k := range y {
					if k.cov <= 0 || i > 0 && (y[i-1].cov < k.cov || y[i-1].cov == k.cov && y[i-1].u >= k.u) {
						t.Fatalf("rank order changed %t %d", d, p)
					}
					var w int64
					for j, m := range k.bits {
						for f := m; f != 0; f &= f - 1 {
							id := 64*j + bits.TrailingZeros64(f)
							v := k.w
							if len(share) > 0 && share[id] > 1 {
								v /= int64(share[id])
							}
							w += v
						}
					}
					if min(int64(1<<20), w) != k.cov || k.marginal(make([]uint64, len(k.bits))) != w {
						t.Fatal("coverage/marginal bytes did not match")
					}
					h.Write(fmt.Appendf(nil, "%d/%d/%d/%d/%v", k.u, k.cov, k.w, k.lvl, k.bits))
				}
				h.Write(fmt.Appendf(nil, "g%v", rsGreedy(y, 0, 4, 50)))
			}
		}
	}
	t.Logf("MA66RANK %x", h.Sum(nil))
}

func ma66Capture(t testing.TB, dir string) ([][]rsFeat, []uint8) {
	t.Helper()
	d, e := os.ReadDir(dir)
	if e != nil {
		t.Fatal(e)
	}
	var f [][]rsFeat
	var l []uint8
	for _, p := range d {
		if len(p.Name()) != 64 || !p.Type().IsRegular() {
			continue
		}
		b, e := os.ReadFile(filepath.Join(dir, p.Name()))
		if e != nil {
			t.Fatal(e)
		}
		if len(b) < 45 || b[4] != 'F' {
			continue
		}
		k, e := decodeHexSHA256(p.Name())
		if e != nil {
			t.Fatal(e)
		}
		c, ok := rgPlanCacheOpen(b, 'F', k)
		if !ok {
			t.Fatal("bad captured CRC/key")
		}
		z := flate.NewReader(bytes.NewReader(c))
		raw, e := io.ReadAll(io.LimitReader(z, rgPlanCacheEntry+1))
		z.Close()
		if e != nil {
			t.Fatal(e)
		}
		ent, ok := decodeRGFeatEntry(raw)
		if !ok || !bytes.Equal(ent.encode(), raw) {
			t.Fatal("not exact native feature receipt")
		}
		f = append(f, ent.feats)
		l = append(l, ent.lvl)
	}
	if len(f) == 0 {
		t.Fatal("no feature entries")
	}
	return f, l
}
func TestMA66CapturedIndexes(t *testing.T) {
	p := os.Getenv("MA66_CAPTURE")
	if p == "" {
		t.Skip("point to LR40 capture directory")
	}
	h := sha256.New()
	for _, f := range []string{"df32", "text-wide", "ladder-wide", "group-true"} {
		fs, l := ma66Capture(t, filepath.Join(p, f, "frames"))
		x := newRSIndex(rsDefaultParams(), fs, l)
		m := make(map[uint64]int)
		n := 0
		for _, s := range fs {
			for _, v := range s {
				m[v.h]++
				n++
			}
		}
		for _, s := range fs {
			for _, v := range s {
				got := x.postings(v.h)
				if len(got) != m[v.h] {
					t.Fatal("changed bucket cardinality on", f)
				}
				h.Write(binary.AppendUvarint(nil, uint64(len(got))))
				for _, id := range got {
					h.Write(binary.AppendUvarint(nil, uint64(id)))
				}
			}
		}
		t.Logf("MA66CAPTURE family=%s rows=%d postings=%d distinct=%d index_B=%d", f, len(fs), n, len(m), x.Bytes())
	}
	t.Logf("MA66CAPTUREX %x", h.Sum(nil))
}

var ma66sinkF []rsFeat
var ma66sinkI *rsIndex
var ma66sinkC []rsCand
var ma66sinkN int

func BenchmarkMA66Features(b *testing.B) {
	for _, n := range []int{8192, 96000, 1 << 20, (4 << 20) + 1100} {
		for _, dup := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/%t", n, dup), func(b *testing.B) {
				dat := ma66Data(n, uint64(n), dup)
				p := rsDefaultParams()
				b.SetBytes(int64(n))
				b.ReportAllocs()
				for b.Loop() {
					ma66sinkF, _ = p.features(dat)
				}
			})
		}
	}
}
func BenchmarkMA66Index(b *testing.B) {
	for m, n := range []string{"unique", "mixed", "related", "skew-prefix"} {
		f, l := ma66Grid(512, 512, m)
		b.Run("build/"+n, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma66sinkI = newRSIndex(rsDefaultParams(), f, l)
			}
			b.ReportMetric(float64(ma66sinkI.Bytes()), "resident_B")
		})
		x := newRSIndex(rsDefaultParams(), f, l)
		var h []uint64
		for i := 0; i < len(f); i += 3 {
			for j := 0; j < len(f[i]); j += 37 {
				h = append(h, f[i][j].h, f[i][j].h^501)
			}
		}
		b.Run("lookup/"+n, func(b *testing.B) {
			b.ReportAllocs()
			v := 0
			for b.Loop() {
				for _, k := range h {
					v += len(x.postings(k))
				}
			}
			ma66sinkN = v
			b.ReportMetric(float64(len(h)), "queries/op")
		})
	}
}
func BenchmarkMA66Ranking(b *testing.B) {
	for _, n := range []int{128, 1024, 4096} {
		for _, dense := range []bool{false, true} {
			x, s := ma66RankGrid(dense, n)
			b.Run(fmt.Sprintf("rank/%d/%t", n, dense), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					ma66sinkC = x.rank(0, 1<<20, func(v int32) bool { return v%7 != 0 }, nil, s)
				}
			})
		}
	}
	for _, n := range []int{128, 1024, 8192} {
		x, s := ma66RankGrid(true, 1024)
		cand := x.rank(0, 1<<20, func(int32) bool { return true }, nil, s)
		r := rand.New(rand.NewPCG(6, 131))
		for i := range cand {
			cand[i].bits = make([]uint64, (n+63)/64)
			for j := range cand[i].bits {
				cand[i].bits[j] = r.Uint64()
			}
			cand[i].share = nil
		}
		b.Run(fmt.Sprintf("greedy/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma66sinkN = len(rsGreedy(cand, 0, 4, 10))
			}
		})
	}
}
