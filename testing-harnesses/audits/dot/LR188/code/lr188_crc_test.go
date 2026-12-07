package crcmodel

import (
	"fmt"
	"hash/crc32"
	"math/bits"
	"math/rand/v2"
	"sync"
	"testing"
)

var table = crc32.MakeTable(crc32.Castagnoli)

type linear [32]uint32

func apply(m *linear, v uint32) uint32 {
	var out uint32
	for v != 0 {
		i := bits.TrailingZeros32(v)
		out ^= m[i]
		v &= v - 1
	}
	return out
}

var powers = func() [64]linear {
	var p [64]linear
	z := []byte{0}
	zero := crc32.Update(0, table, z)
	for i := range p[0] {
		p[0][i] = crc32.Update(uint32(1)<<i, table, z) ^ zero
	}
	for k := 1; k < len(p); k++ {
		for i, x := range p[k-1] {
			p[k][i] = apply(&p[k-1], x)
		}
	}
	return p
}()

func combine(a, b uint32, n uint64) uint32 {
	for n != 0 {
		i := bits.TrailingZeros64(n)
		a = apply(&powers[i], a)
		n &= n - 1
	}
	return a ^ b
}

func serialRows(buf []byte, width int) uint32 {
	var c uint32
	for i := 0; i < len(buf); {
		end := min(i+width, len(buf))
		c = crc32.Update(c, table, buf[i:end])
		i = end
	}
	return c
}
func parallel(buf []byte, k int) uint32 {
	if len(buf) == 0 || k < 2 {
		return crc32.Checksum(buf, table)
	}
	var wg sync.WaitGroup
	var c [4]uint32
	var ns [4]int
	for i := 0; i < k; i++ {
		a, b := i*len(buf)/k, (i+1)*len(buf)/k
		ns[i] = b - a
		if i == 0 {
			continue
		}
		wg.Go(func() { c[i] = crc32.Checksum(buf[a:b], table) })
	}
	c[0] = crc32.Checksum(buf[:ns[0]], table)
	wg.Wait()
	out := c[0]
	for i := 1; i < k; i++ {
		out = combine(out, c[i], uint64(ns[i]))
	}
	return out
}

type helperCRC struct {
	input  chan []byte
	output chan uint32
}

func newHelperCRC() *helperCRC {
	h := &helperCRC{make(chan []byte, 1), make(chan uint32, 1)}
	go func() {
		for data := range h.input {
			h.output <- crc32.Checksum(data, table)
		}
		close(h.output)
	}()
	return h
}
func (h *helperCRC) check(buf []byte) uint32 {
	m := len(buf) / 2
	h.input <- buf[m:]
	a := crc32.Checksum(buf[:m], table)
	return combine(a, <-h.output, uint64(len(buf)-m))
}
func (h *helperCRC) close() { close(h.input); <-h.output }

func generated(n int, r *rand.Rand) []byte {
	a := make([]byte, n)
	for i := range a {
		a[i] = byte(r.Uint32())
	}
	return a
}
func TestLR188OrderedCRC(t *testing.T) {
	h := newHelperCRC()
	defer h.close()
	r := rand.New(rand.NewPCG(113, 431))
	for k := range 640 {
		n := r.IntN(1 << 16)
		if k < 5 {
			n = k
		}
		data := generated(n, r)
		cut := r.IntN(n + 1)
		want := crc32.Checksum(data, table)
		if x := h.check(data); x != want {
			t.Fatalf("helper: %d %x %x", n, x, want)
		}
		a, b := crc32.Checksum(data[:cut], table), crc32.Checksum(data[cut:], table)
		if x := combine(a, b, uint64(n-cut)); x != want {
			t.Fatalf("compare %d %d %08x %08x", n, cut, x, want)
		}
		for _, k := range []int{2, 3, 4} {
			if x := parallel(data, k); x != want {
				t.Fatalf("k=%d %08x %08x", k, x, want)
			}
		}
	}
}

var seen uint32

func BenchmarkLR188CRC(b *testing.B) {
	for _, n := range []int{52 * 128, 52 * 1024, 52 * 8192, 52 * 65536, 52 * 262144} {
		data := generated(n, rand.New(rand.NewPCG(114, 57)))
		h := newHelperCRC()
		arms := []struct {
			name    string
			execute func() uint32
		}{
			{"row52", func() uint32 { return serialRows(data, 52) }},
			{"slab16k", func() uint32 { return serialRows(data, 16<<10) }},
			{"serial", func() uint32 { return crc32.Checksum(data, table) }},
			{"parallel2", func() uint32 { return parallel(data, 2) }},
			{"parallel4", func() uint32 { return parallel(data, 4) }},
			{"helper2", func() uint32 { return h.check(data) }},
		}
		for _, arm := range arms {
			b.Run(fmt.Sprintf("%d/%s", n, arm.name), func(b *testing.B) {
				b.SetBytes(int64(n))
				b.ReportAllocs()
				for b.Loop() {
					seen = arm.execute()
				}
			})
		}
		h.close()
	}
}
