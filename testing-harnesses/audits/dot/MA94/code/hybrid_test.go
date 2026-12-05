package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"testing"
)

var ma94sink int

func ma94pack(src []uint32, w int) []byte {
	out := make([]byte, (len(src)*w+7)/8)
	for i, v := range src {
		off := i * w
		for j := 0; j < w; j++ {
			q := off + j
			if v>>j&1 != 0 {
				out[q/8] |= 1 << uint(q%8)
			}
		}
	}
	return out
}
func ma94bits(r *rand.Rand, n, w int) []uint32 {
	vals := make([]uint32, n)
	m := uint32((uint64(1) << uint(w)) - 1)
	for i := range vals {
		vals[i] = r.Uint32() & m
	}
	return vals
}
func TestMA94Packing(t *testing.T) {
	r := rand.New(rand.NewSource(67043))
	for w := 0; w <= 32; w++ {
		for _, n := range []int{1, 2, 7, 8, 9, 15, 16, 17, 63, 64, 65, 127, 128, 129, 511, 512, 513, 4095, 4096, 4097} {
			// Some producers keep more than the last seven stale values; use whole
			// extra groups and verify those bytes as part of a positive layout.
			total := (n+7)/8*8 + 16
			xs := ma94bits(r, total, w)
			header := uint64(total/8*2 + 1)
			src := binary.AppendUvarint(nil, header)
			body := ma94pack(xs, w)
			src = append(src, body...)
			vals, h, pad, k, e := repPQhybridDecode(src, w, n)
			if e != nil || k != len(src) || !slices.Equal(vals, xs[:n]) || !slices.Equal(h, []uint64{header}) {
				t.Fatal(w, n, h, k, e)
			}
			if w == 0 {
				if len(pad) != 0 {
					t.Fatal("zero-width pad emitted", n)
				}
			} else if !slices.Equal(pad, xs[n:]) {
				t.Fatal("pad", w, n)
			}
			reconstructed, ok := repPQhybridEncodeRuns(vals, w, h, pad)
			if !ok || !bytes.Equal(reconstructed, src) {
				t.Fatal("producer form", w, n)
			}
			for i, v := range xs {
				if got := repPQunpack(body, i, w); got != v {
					t.Fatal("word", w, n, i, got, v)
				}
			}
			predictor := repPQhybridEncodeStd(xs[:n], w)
			v, _, _, used, e := repPQhybridDecode(predictor, w, n)
			if e != nil || used != len(predictor) || !slices.Equal(v, xs[:n]) {
				t.Fatal("predictor", w, n, used, e)
			}
			var writer repPQbitWriter
			for _, v := range xs[:n] {
				writer.put(v, w)
			}
			writer.flush()
			if !bytes.Equal(writer.out, ma94pack(xs[:n], w)) {
				t.Fatal("bit writer order", w, n)
			}
		}
	}
}
func TestMA94RepeatAndWidths(t *testing.T) {
	r := rand.New(rand.NewSource(19))
	for w := 0; w <= 32; w++ {
		for _, n := range []int{1, 31, 47, 48, 49, 95, 127, 128, 129, 1025, 16384, 65537} {
			vals := make([]uint32, n)
			v := ma94bits(r, 1, w)[0]
			for i := range vals {
				vals[i] = v
			}
			src := binary.AppendUvarint(nil, uint64(n)*2)
			for j := 0; j < (w+7)/8; j++ {
				src = append(src, byte(v>>(8*j)))
			}
			got := repPQhybridEncodeStd(vals, w)
			if !bytes.Equal(src, got) {
				t.Fatal("constant", w, n, len(got), len(src))
			}
			d, h, pad, k, e := repPQhybridDecode(src, w, n)
			if e != nil || k != len(src) || !slices.Equal(d, vals) || len(h) != 1 || len(pad) != 0 {
				t.Fatal("constant decode", w, n, k, e)
			}
		}
	}
	for _, u := range []uint64{0, 1, 127, 128, 16383, 16384, 1<<21 - 1, 1 << 21, 1 << 32, 1 << 62, math.MaxUint64} {
		c := binary.AppendUvarint(nil, u)
		v, n := repPQreadUv(c)
		if v != u || n != len(c) || repPQuvLen(u) != n {
			t.Fatal("varint", u, v, n)
		}
	}
	if _, n := repPQreadUv([]byte{0x81, 0}); n >= 0 {
		t.Fatal("accepted noncanonical length")
	}
}

type ma94Lane struct {
	kind, name, file string
	enc              []byte
	width, n         int
	val              []uint32
	hdr              []uint64
	pad              []uint32
}

func ma94Real(t testing.TB) []ma94Lane {
	t.Helper()
	lim := repPQLimits{Hard: true}.norm()
	files := []string{ma92files[0], ma92files[1], ma92files[2], ma92files[3], ma92files[4], ma92files[5], ma92files[6]}
	var a []ma94Lane
	for _, f := range files {
		for _, x := range ma92Pages(t, f) {
			if !repPQencodingSupported(x.s, x.p.Enc) {
				continue
			}
			pc, _, e := repPQdecodePage(&x.p, x.s, x.d, x.level, x.val, lim)
			if e != nil {
				t.Fatal(f, x.key, e)
			}
			add := func(kind string, p []byte, w, n int) {
				vs, h, pad, k, e := repPQhybridDecode(p, w, n)
				if e != nil || k != len(p) {
					t.Fatal("genuine run stream", f, kind, x.key, w, n, k, e)
				}
				a = append(a, ma94Lane{kind, x.key, f, p, w, n, vs, h, pad})
			}
			if x.s.MaxDef != 0 {
				l := x.level
				if x.p.Type == repPQPageData {
					l = l[4:]
				}
				add("def", l, x.s.levelBW(), pc.n)
			}
			if repPQdictEnc(x.p.Enc) {
				add("dict", x.val[1:], int(x.val[0]), pc.present)
			}
			if x.p.Enc == repPQEncRLE && x.s.Phys == repPQTBoolean {
				add("bool", x.val[4:], 1, pc.present)
			}
		}
	}
	return a
}
func TestMA94Genuine(t *testing.T) {
	count := map[string]int{}
	widths := map[int]int{}
	pad, nz, runs := 0, 0, 0
	sum := sha256.New()
	for _, x := range ma94Real(t) {
		b, ok := repPQhybridEncodeRuns(x.val, x.width, x.hdr, x.pad)
		if !ok || !bytes.Equal(b, x.enc) {
			t.Fatal(x.kind, x.file, x.name, x.width, x.n, len(x.pad))
		}
		for _, v := range x.pad {
			if v != 0 {
				nz++
			}
		}
		pad += len(x.pad)
		runs += len(x.hdr)
		count[x.kind]++
		widths[x.width]++
		fmt.Fprintf(sum, "%s/%s/%s/%d/%d/%x/%x/%x;", x.kind, x.file, x.name, x.width, x.n, sha256.Sum256(b), x.val, x.pad)
	}
	t.Logf("genuine streams=%v widths=%v exact-runs=%d pad=%d nonzero=%d fingerprint=%x", count, widths, runs, pad, nz, sum.Sum(nil))
}
func BenchmarkMA94Genuine(b *testing.B) {
	seen := map[string]bool{}
	for _, x := range ma94Real(b) {
		key := fmt.Sprintf("%s/%s/%s/%d", x.file, x.kind, x.name, x.width)
		if seen[key] || x.n < 128 {
			continue
		}
		seen[key] = true
		if x.kind == "def" && x.name != "f32" && x.name != "fixed31" && x.name != "place" {
			continue
		}
		if x.kind == "dict" && x.name != "place" && x.name != "id" {
			continue
		}
		b.Run(key+"/decode", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(x.enc)))
			for b.Loop() {
				v, _, _, k, e := repPQhybridDecode(x.enc, x.width, x.n)
				if e != nil || k != len(x.enc) {
					b.Fatal(e)
				}
				ma94sink += len(v)
			}
		})
		b.Run(key+"/explicit", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				v, ok := repPQhybridEncodeRuns(x.val, x.width, x.hdr, x.pad)
				if !ok {
					b.Fatal("explicit")
				}
				ma94sink += len(v)
			}
		})
		b.Run(key+"/predictor", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				v := repPQhybridEncodeStd(x.val, x.width)
				ma94sink += len(v)
			}
		})
	}
}
func BenchmarkMA94Controlled(b *testing.B) {
	for _, w := range []int{0, 1, 2, 5, 7, 8, 12, 15, 16, 24, 31, 32} {
		for _, n := range []int{1024, 65536} {
			r := rand.New(rand.NewSource(int64(w*99 + n)))
			for _, kind := range []string{"literal", "homogeneous"} {
				xs := ma94bits(r, n, w)
				var body []byte
				if kind == "homogeneous" {
					v := xs[0]
					for i := range xs {
						xs[i] = v
					}
					body = repPQhybridEncodeStd(xs, w)
				} else {
					body = binary.AppendUvarint(nil, uint64((n/8)<<1|1))
					body = append(body, ma94pack(xs, w)...)
				}
				key := fmt.Sprintf("%s/%d/%d", kind, w, n)
				b.Run(key+"/decode", func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						v, _, _, k, e := repPQhybridDecode(body, w, n)
						if e != nil || k != len(body) {
							b.Fatal(e)
						}
						ma94sink += len(v)
					}
				})
				b.Run(key+"/write", func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						ma94sink += len(repPQhybridEncodeStd(xs, w))
					}
				})
			}
		}
	}
}
func FuzzMA94ValidLayout(f *testing.F) {
	f.Add([]byte{29, 5, 0, 2, 5, 128, 17})
	f.Add([]byte{32, 1, 255})
	f.Add([]byte{0, 2, 1})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 3 || len(data) > 1026 {
			return
		}
		w := int(data[0]) % 33
		n := len(data) - 2
		total := (n+7)/8*8 + int(data[1]%4)*8
		m := (uint64(1) << uint(w)) - 1
		xs := make([]uint32, total)
		for i := range xs {
			xs[i] = uint32((uint64(data[2+i%n])*0x01010101 ^ uint64(i)) & m)
		}
		h := uint64(total/8*2 + 1)
		p := binary.AppendUvarint(nil, h)
		p = append(p, ma94pack(xs, w)...)
		d, hs, pad, k, e := repPQhybridDecode(p, w, n)
		if e != nil || k != len(p) || !slices.Equal(d, xs[:n]) || len(hs) != 1 || hs[0] != h {
			t.Fatal(w, n, k, e)
		}
		if w != 0 && !slices.Equal(pad, xs[n:]) {
			t.Fatal("padding")
		}
		q, ok := repPQhybridEncodeRuns(d, w, hs, pad)
		if !ok || !bytes.Equal(p, q) {
			t.Fatal("exact")
		}
	})
}
