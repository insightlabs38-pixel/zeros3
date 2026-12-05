package main

import (
	"bytes"
	"hash/crc32"
	"math"
	"math/rand"
	"os"
	"testing"
)

func TestControlAndTail(t *testing.T) {
	rng := rand.New(rand.NewSource(235))
	var c Compressor
	for _, w := range []int{4, 8} {
		for _, n := range []int{1, 2, 3, 7, 8, 63, 64, 65, 127, 255, 256, 257, 511, 512, 1023, 1024, 8191, 8192, 16383, 16384} {
			plain := make([]byte, n*w)
			for i := 0; i < n; i++ {
				u := rng.Uint64()
				switch i % 5 {
				case 0:
					u = decodeNum(int64(rng.Intn(39921)-12000), w, i%8)
				case 1:
					if w == 4 {
						u = 0x7f800000 | rng.Uint64()&0x007fffff
					} else {
						u = 0x7ff0000000000000 | rng.Uint64()&0xfffffffffffff
					}
				case 2:
					u = uint64(1) << uint(w*8-1)
				case 3:
					u = 0
				}
				put(plain[i*w:], w, u)
			}
			for m := raw; m <= xorStride; m++ {
				out := c.encode(plain, w, m)
				b, e := decode(out, w, n)
				if e != nil || !bytes.Equal(b, plain) {
					t.Fatalf("width %d size %d mode %d %v", w, n, m, e)
				}
				if m == forOne {
					p, e := getTable(out[1:len(out)-4], w, n)
					if e != nil {
						t.Fatal(e)
					}
					for i := 0; i < n; i++ {
						v, e := p.point(i)
						if e != nil || v != word(plain[w*i:], w) {
							t.Fatalf("point %d %x", i, v)
						}
					}
				}
				for _, cut := range []int{0, 1, len(out) / 2, len(out) - 1} {
					if _, e := decode(out[:cut], w, n); e == nil {
						t.Fatalf("checksum/truncation %d", cut)
					}
				}
			}
		}
	}
}

func FuzzExact(f *testing.F) {
	f.Add([]byte{8, 1, 0, 0, 0, 0, 0, 0, 0, 0x80})
	f.Add([]byte{4, 2, 1, 0, 0x80, 0x7f})
	f.Add([]byte{4, 7, 1, 0, 0x80, 0x7f, 33, 11, 12, 90})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 6 || len(data) > 4098 {
			return
		}
		w := 4
		if data[0]&1 != 0 {
			w = 8
		}
		m := int(data[1]) % 8
		plain := data[2 : 2+(len(data)-2)/w*w]
		if len(plain) == 0 {
			return
		}
		var c Compressor
		z := c.encode(plain, w, m)
		b, e := decode(z, w, len(plain)/w)
		if e != nil || !bytes.Equal(plain, b) {
			t.Fatalf("%d %d %v", m, w, e)
		}
		if len(plain) >= 4 {
			// Structural rejection checks are separate from integrity; refresh the CRC
			// only for deterministic metadata fixtures produced in memory.
			if m == forOne {
				z[1] = 255
				le.PutUint32(z[len(z)-4:], crc32.ChecksumIEEE(z[:len(z)-4]))
				if _, e := decode(z, w, len(plain)/w); e == nil {
					t.Fatal("invalid scale")
				}
			}
		}
	})
}
func TestNegativeZero(t *testing.T) {
	for _, w := range []int{4, 8} {
		for s := range powers {
			v := math.Float64bits(math.Copysign(0, -1))
			if w == 4 {
				v >>= 32
			}
			if _, ok := number(v, w, s); ok {
				t.Fatal("negative zero needs original bits")
			}
		}
	}
}

func BenchmarkWriteAndRead(b *testing.B) {
	lanes := []struct {
		name string
		w    int
	}{
		{"yellow24-trip_distance.f64", 8}, {"green25-tolls_amount.f64", 8}, {"noaa-TMAX.f64", 8},
		{"cloud-part-1.f32", 4}, {"weights-transformer.wte.weight.f32", 4},
	}
	for _, x := range lanes {
		src, err := os.ReadFile("corpus/" + x.name)
		if err != nil {
			b.Skip(err)
		}
		src = src[:16384]
		n := len(src) / x.w
		for _, m := range []int{deflate, shuffle, adjacent, repeatXOR, forOne, forRoutes, xorStride, 9} {
			b.Run(x.name+"/"+names[m], func(b *testing.B) {
				var c Compressor
				write := func() []byte {
					if m == 9 {
						return c.sampled(src, x.w)
					}
					return c.encode(src, x.w, m)
				}
				p := write()
				b.Run("Write", func(b *testing.B) {
					b.ReportAllocs()
					b.SetBytes(int64(len(src)))
					for b.Loop() {
						q := write()
						sink ^= uint64(len(q))
					}
				})
				b.Run("Read", func(b *testing.B) {
					b.ReportAllocs()
					b.SetBytes(int64(len(src)))
					for b.Loop() {
						q, e := decode(p, x.w, n)
						if e != nil {
							b.Fatal(e)
						}
						sink ^= uint64(len(q))
					}
				})
			})
		}
	}
}

func TestWordExtractionAgainstBits(t *testing.T) {
	rng := rand.New(rand.NewSource(109))
	for k := 0; k <= 54; k++ {
		for _, n := range []int{1, 2, 3, 7, 8, 9, 17, 63, 64, 65, 513} {
			src := make([]byte, (n*k+7)/8)
			rng.Read(src)
			for i := 0; i < n; i++ {
				var want uint64
				for j := 0; j < k; j++ {
					idx := i*k + j
					want |= uint64((src[idx/8]>>(idx%8))&1) << j
				}
				if got := unpack(src, k, i); got != want {
					t.Fatalf("%d %d %d -> %x != %x", k, n, i, got, want)
				}
			}
		}
	}
}
