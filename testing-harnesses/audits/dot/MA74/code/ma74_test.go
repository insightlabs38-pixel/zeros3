package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"sync"
	"testing"
)

func m74HalfBits(h uint16) uint32 {
	sign := uint32(h&0x8000) << 16
	e, f := int(h>>10&31), int(h&1023)
	if e == 31 {
		return sign | 0x7f800000 | uint32(f)<<13
	}
	if e == 0 {
		return sign | math.Float32bits(float32(math.Ldexp(float64(f), -24)))
	}
	return sign | math.Float32bits(float32(math.Ldexp(float64(1024+f), e-25)))
}

func TestMA74F16(t *testing.T) {
	for i := 0; i < 65536; i++ {
		h := uint16(i)
		got := math.Float32bits(ncQcoreF16to32(h))
		if got != m74HalfBits(h) {
			t.Fatalf("half 0x%04x: got 0x%x want 0x%x", h, got, m74HalfBits(h))
		}
		w := h
		if h&0x7c00 == 0x7c00 && h&1023 != 0 {
			w |= 0x200
		}
		if g := ncQcoreF16(math.Float32frombits(got)); g != w {
			t.Fatalf("roundtrip 0x%04x -> 0x%04x", h, g)
		}
	}
	for h := uint16(0); h < 0x7bff; h++ {
		a, z := math.Float32frombits(m74HalfBits(h)), math.Float32frombits(m74HalfBits(h+1))
		mid := float32((float64(a) + float64(z)) / 2)
		vals := []float32{math.Nextafter32(mid, a), mid, math.Nextafter32(mid, z)}
		expected := []uint16{h, h + (h & 1), h + 1}
		for i, f := range vals {
			g := ncQcoreF16(f)
			ng := ncQcoreF16(-f)
			if g != expected[i] || ng != expected[i]|0x8000 {
				t.Fatalf("rounding 0x%x %v got 0x%x/0x%x want 0x%x", h, f, g, ng, expected[i])
			}
		}
	}
	if ncQcoreF16(65520) != 0x7c00 || ncQcoreF16(math.Nextafter32(65520, 0)) != 0x7bff {
		t.Fatal("overflow midpoint")
	}
}

func TestMA74CodebookThresholds(t *testing.T) {
	check := func(v float32) {
		w := ncQcore_bestIndexInt8(&ncQcore_kvaluesIQ4NL, v)
		if g := m74Lookup(v); g != w {
			t.Fatalf("v=%g bits=%x got %d want %d", v, math.Float32bits(v), g, w)
		}
	}
	lim := float32(math.Inf(1))
	g := ncQcore_kvaluesIQ4NL
	for j := 1; j < len(g); j++ {
		mid := float32(int(g[j-1])+int(g[j])) / 2
		a, z := mid, mid
		for range 64 {
			check(a)
			check(z)
			a = math.Nextafter32(a, -lim)
			z = math.Nextafter32(z, lim)
		}
	}
	for _, v := range []float32{-lim, lim, float32(math.NaN()), 0, math.Float32frombits(1 << 31)} {
		check(v)
	}
	r := rand.New(rand.NewPCG(74, 6015))
	for range 1_000_000 {
		check(math.Float32frombits(r.Uint32()))
	}
}

func TestMA74IQ3Table(t *testing.T) {
	tab := ncQcore_iq3Init()
	type rank struct{ d, j int }
	b := make([]byte, 0, 4*len(tab.kmap)+2*len(tab.neigh))
	for i, id := range tab.kmap {
		b = binary.LittleEndian.AppendUint32(b, uint32(id))
		if id >= 0 {
			if int(ncQcore_kgrid512[id]) != i {
				t.Fatal("wrong exact grid point")
			}
			continue
		}
		var ranked [512]rank
		for j, h := range ncQcore_kgrid512 {
			var ds int
			for k := 0; k < 4; k++ {
				d := 2*int(h>>(3*k)&7) - 2*int(i>>(3*k)&7)
				ds += d * d
			}
			ranked[j] = rank{ds, j}
		}
		sort.Slice(ranked[:], func(j, k int) bool {
			return ranked[j].d < ranked[k].d || ranked[j].d == ranked[k].d && ranked[j].j < ranked[k].j
		})
		nr, last, lev := 0, -1, 0
		for _, r := range ranked {
			if r.d != last {
				lev++
				last = r.d
			}
			if lev > 3 {
				break
			}
			nr++
		}
		k := -int(id) - 1
		if k < 0 || k+1+nr > len(tab.neigh) || int(tab.neigh[k]) != nr {
			t.Fatalf("bad neighbor metadata for %d", i)
		}
		for j := 0; j < nr; j++ {
			if int(tab.neigh[k+1+j]) != ranked[j].j {
				t.Fatalf("row %d member %d tie/order", i, j)
			}
		}
	}
	for _, v := range tab.neigh {
		b = binary.LittleEndian.AppendUint16(b, v)
	}
	fmt.Printf("iq3-neighbors=%d table-sha=%x\n", len(tab.neigh), sha256.Sum256(b))
}

func m74IM(names, cols, ncall int, duplicate bool) []byte {
	var b []byte
	u := func(v int) { b = binary.LittleEndian.AppendUint32(b, uint32(v)) }
	u(names)
	r := rand.New(rand.NewPCG(7401, uint64(names*cols)))
	for i := 0; i < names; i++ {
		j := i
		if duplicate {
			j = i % 2
		}
		name := fmt.Sprintf("blk.%d.ffn_gate.weight", j)
		u(len(name))
		b = append(b, name...)
		u(ncall)
		u(cols)
		for k := 0; k < cols; k++ {
			v := r.Uint32()
			if v&0x7f800000 == 0x7f800000 {
				v ^= 0x00800000
			}
			if k%97 == 0 {
				v = 1 << 31
			}
			b = binary.LittleEndian.AppendUint32(b, v)
		}
	}
	return b
}

func TestMA74Matrix(t *testing.T) {
	for _, calls := range []int{-1, 0, 1, 3, 255, 1<<24 + 3, 1<<31 - 1} {
		for _, duplicate := range []bool{false, true} {
			b := m74IM(7, 513, calls, duplicate)
			parse, e := ncQcoreParseIMatrix(append(bytes.Clone(b), 1, 2, 3, 4, 5))
			if e != nil {
				t.Fatal(e)
			}
			r := bytes.NewReader(b[4:])
			want := map[string][]uint32{}
			for range 7 {
				var l, c, n int32
				binary.Read(r, binary.LittleEndian, &l)
				name := make([]byte, l)
				r.Read(name)
				binary.Read(r, binary.LittleEndian, &c)
				binary.Read(r, binary.LittleEndian, &n)
				v := make([]uint32, n)
				binary.Read(r, binary.LittleEndian, v)
				for j, x := range v {
					if c > 0 {
						v[j] = math.Float32bits(math.Float32frombits(x) / float32(c))
					}
				}
				want[string(name)] = v
			}
			if len(want) != len(parse.W) {
				t.Fatal("duplicate behavior")
			}
			for k, w := range want {
				x := parse.For(k, len(w))
				if len(x) != len(w) {
					t.Fatal("wrong vector size")
				}
				for j, v := range x {
					if math.Float32bits(v) != w[j] {
						t.Fatalf("wrong weight across call count %d", calls)
					}
				}
				if parse.For(k, len(w)-1) != nil {
					t.Fatal("wrong admission")
				}
			}
			if _, e := ncQcoreParseIMatrix(b[:len(b)-1]); e != ncQcoreErrIMatrix {
				t.Fatal("truncation not refused")
			}
			broken := bytes.Clone(b)
			binary.LittleEndian.PutUint32(broken[len(broken)-4:], 0x7fc00033)
			if _, e := ncQcoreParseIMatrix(broken); e != ncQcoreErrIMatrix {
				t.Fatal("nonfinite not refused")
			}
		}
	}
}

var m74Int int
var m74Float float32

func BenchmarkMA74ColdIQ3(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		ncQcore_iq3Once = sync.Once{}
		ncQcore_iq3Tab = ncQcore_iq3Tables{}
		m74Int = len(ncQcore_iq3Init().neigh)
	}
}
func BenchmarkMA74IMatrix(b *testing.B) {
	for _, shape := range []struct {
		name              string
		rows, cols, calls int
		dup               bool
	}{{"model", 384, 2048, 117, false}, {"unity", 384, 2048, 1, false}, {"duplicate", 65536, 3, 3, true}, {"distinct", 8192, 3, 3, false}} {
		b.Run(shape.name, func(b *testing.B) {
			data := m74IM(shape.rows, shape.cols, shape.calls, shape.dup)
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			for b.Loop() {
				im, e := ncQcoreParseIMatrix(data)
				if e != nil {
					b.Fatal(e)
				}
				m74Int = len(im.W)
			}
		})
	}
}
func BenchmarkMA74IQ4Index(b *testing.B) {
	r := rand.New(rand.NewPCG(74, 11351))
	data := make([]float32, 65536)
	for i := range data {
		data[i] = float32(r.NormFloat64() * 45)
	}
	b.ReportAllocs()
	for b.Loop() {
		sum := 0
		for _, v := range data {
			sum += m74Lookup(v)
		}
		m74Int = sum
	}
}
func BenchmarkMA74Half(b *testing.B) {
	for _, sp := range []int{8, 64, 8192} {
		b.Run(fmt.Sprint(sp), func(b *testing.B) {
			data := make([]uint16, 65636)
			for i := range data {
				if i%sp == 0 {
					data[i] = uint16(i%1023 + 1)
				} else {
					data[i] = uint16(1024 + i%30718)
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				var sum float32
				for _, v := range data {
					sum += ncQcoreF16to32(v)
				}
				m74Float = sum
			}
		})
	}
}

func TestMA74IQ3FreshConcurrency(t *testing.T) {
	x := make([]float32, 3*256)
	q := make([]float32, 256)
	for i := range x {
		x[i] = float32(math.Sin(float64(i))) * .051
	}
	for i := range q {
		q[i] = 1 + float32(i%5)*.125
	}
	const N = 16
	start := make(chan struct{})
	var wg sync.WaitGroup
	var out [N][32]byte
	var errors [N]error
	for k := range N {
		wg.Add(1)
		go func(k int) {
			defer wg.Done()
			y := make([]byte, 3*110)
			<-start
			errors[k] = ncQcoreQuantize(y, ncQcoreIQ3_S, x, 256, q, ncQcoreGCCFMA)
			out[k] = sha256.Sum256(y)
		}(k)
	}
	close(start)
	wg.Wait()
	for i := range out {
		if errors[i] != nil || out[i] != out[0] {
			t.Fatalf("cold share differs in caller %d: %v", i, errors[i])
		}
	}
}
