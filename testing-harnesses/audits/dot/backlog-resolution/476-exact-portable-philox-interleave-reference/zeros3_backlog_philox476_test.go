package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math/bits"
	"math/rand/v2"
	"testing"
	"time"
)

// Test-only exact portable interleaving of independent simulation blocks,
// no change to Philox4x64-10 constants, rounds, counter, or shaped output.
func philox476Add(c [4]uint64, n uint64) [4]uint64 {
	var carry uint64
	c[0], carry = bits.Add64(c[0], n, 0)
	c[1], carry = bits.Add64(c[1], 0, carry)
	c[2], carry = bits.Add64(c[2], 0, carry)
	c[3] += carry
	return c
}
func philox476Pair(p []byte, a, b [4]uint64, k0, k1 uint64) {
	a0, a1, a2, a3 := a[0], a[1], a[2], a[3]
	b0, b1, b2, b3 := b[0], b[1], b[2], b[3]
	for range 10 {
		ah0, al0 := bits.Mul64(0xD2E7470EE14C6C93, a0)
		bh0, bl0 := bits.Mul64(0xD2E7470EE14C6C93, b0)
		ah1, al1 := bits.Mul64(0xCA5A826395121157, a2)
		bh1, bl1 := bits.Mul64(0xCA5A826395121157, b2)
		a0, a1, a2, a3 = ah1^a1^k0, al1, ah0^a3^k1, al0
		b0, b1, b2, b3 = bh1^b1^k0, bl1, bh0^b3^k1, bl0
		k0 += 0x9E3779B97F4A7C15
		k1 += 0xBB67AE8584CAA73B
	}
	_ = p[63]
	binary.LittleEndian.PutUint64(p, a0)
	binary.LittleEndian.PutUint64(p[8:], a1)
	binary.LittleEndian.PutUint64(p[16:], a2)
	binary.LittleEndian.PutUint64(p[24:], a3)
	binary.LittleEndian.PutUint64(p[32:], b0)
	binary.LittleEndian.PutUint64(p[40:], b1)
	binary.LittleEndian.PutUint64(p[48:], b2)
	binary.LittleEndian.PutUint64(p[56:], b3)
}
func philox476Words(g *srcSeg, p []byte, i int64) {
	s := g.state
	c := philox476Add([4]uint64{s[0], s[1], s[2], s[3]}, uint64(i))
	for len(p) >= 64 {
		d := philox476Add(c, 1)
		philox476Pair(p[:64], c, d, s[4], s[5])
		c = philox476Add(c, 2)
		p = p[64:]
	}
	if len(p) >= 32 {
		srcPhiloxBlock(p[:32], &c, s[4], s[5])
	}
}
func philox476Read(g *srcSeg, p []byte, pos int64) {
	var scratch [32]byte
	i, skip := pos/32, pos%32
	if skip != 0 || len(p) < 32 {
		philox476Words(g, scratch[:], i)
		g.shape(scratch[:])
		n := copy(p, scratch[skip:])
		p = p[n:]
		i++
	}
	whole := len(p) / 32 * 32
	if whole > 0 {
		philox476Words(g, p[:whole], i)
		g.shape(p[:whole])
	}
	if p = p[whole:]; len(p) > 0 {
		philox476Words(g, scratch[:], i+int64(whole/32))
		g.shape(scratch[:])
		copy(p, scratch[:])
	}
}
func TestBacklogPhilox476Exact(t *testing.T) {
	// Public known answers: official Random123 tests/kat_vectors Philox4x64-10.
	kat := []struct {
		c    [4]uint64
		k    [2]uint64
		want [4]uint64
	}{
		{[4]uint64{}, [2]uint64{}, [4]uint64{0x16554d9eca36314c, 0xdb20fe9d672d0fdc, 0xd7e772cee186176b, 0x7e68b68aec7ba23b}},
		{[4]uint64{^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0)}, [2]uint64{^uint64(0), ^uint64(0)}, [4]uint64{0x87b092c3013fe90b, 0x438c3c67be8d0224, 0x9cc7d7c69cd777b6, 0xa09caebf594f0ba0}},
		{[4]uint64{0x243f6a8885a308d3, 0x13198a2e03707344, 0xa4093822299f31d0, 0x082efa98ec4e6c89}, [2]uint64{0x452821e638d01377, 0xbe5466cf34e90c6c}, [4]uint64{0xa528f45403e61d95, 0x38c72dbd566e9788, 0xa5a1610e72fd18b5, 0x57bd43b5e52b7fe6}},
	}
	for _, k := range kat {
		var got [64]byte
		philox476Pair(got[:], k.c, philox476Add(k.c, 1), k.k[0], k.k[1])
		for j, v := range k.want {
			if binary.LittleEndian.Uint64(got[j*8:]) != v {
				t.Fatal("public KAT", j)
			}
		}
		var stock [32]byte
		srcPhiloxBlock(stock[:], &k.c, k.k[0], k.k[1])
		if !bytes.Equal(stock[:], got[:32]) {
			t.Fatal("native KAT")
		}
	}
	rng := rand.New(rand.NewPCG(476, 151))
	for j := 0; j < 2500; j++ {
		g := srcSeg{kind: srcRandom, gen: srcPhilox, out: []byte{srcRaw, srcF4, srcF8}[j%3], low: -3.25, scale: 8.125}
		for i := range g.state {
			g.state[i] = rng.Uint64()
		}
		if j%4 == 0 {
			g.state[0] = ^uint64(0) - uint64(j%17)
		}
		if j%5 == 0 {
			g.state[1] = ^uint64(0)
			g.state[2] = ^uint64(0)
		}
		pos := int64(rng.IntN(1 << 20))
		if j%3 == 0 {
			pos = int64(j % 17)
		}
		n := 1 + rng.IntN(8192)
		a, b := make([]byte, n), make([]byte, n)
		if e := g.read(a, pos, nil); e != nil {
			t.Fatal(e)
		}
		philox476Read(&g, b, pos)
		if !bytes.Equal(a, b) {
			t.Fatal("exact native range/shaping", j, pos, n)
		}
	}
}
func TestBacklogPhilox476Actual(t *testing.T) {
	g := srcSeg{kind: srcRandom, gen: srcPhilox, state: [6]uint64{0xfedcba9876543210, 5, 6, 7, 0x1234567890abcdef, 0xf0123456789abcde}, low: -3.25, scale: 8.125}
	for _, shape := range []byte{srcRaw, srcF4, srcF8} {
		g.out = shape
		for _, size := range []int{4096, 65536, 1 << 20, 8 << 20} {
			var a, b = make([]byte, size), make([]byte, size)
			const pos = 23
			if e := g.read(a, pos, nil); e != nil {
				t.Fatal(e)
			}
			philox476Read(&g, b, pos)
			if !bytes.Equal(a, b) {
				t.Fatal("native holdout bytes")
			}
			want := sha256.Sum256(a)
			loops := max(1, (32<<20)/size)
			for rep := 0; rep < 5; rep++ {
				for j := 0; j < 2; j++ {
					paired := (rep+j)%2 == 1
					at := time.Now()
					for range loops {
						if paired {
							philox476Read(&g, b, pos)
						} else {
							if e := g.read(b, pos, nil); e != nil {
								t.Fatal(e)
							}
						}
					}
					elapsed := time.Since(at)
					if sha256.Sum256(b) != want {
						t.Fatal("exact throughput output")
					}
					t.Logf("shape=%d size=%d paired=%t rep=%d bytes=%d wall=%s", shape, size, paired, rep, loops*size, elapsed)
				}
			}
		}
	}
}
