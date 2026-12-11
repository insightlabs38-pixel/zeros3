package main

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"testing"
)

func ma1499Fixture(n int) ([]byte, []uint64) {
	buf := []byte(remoteReadIndexMagic)
	buf = append(buf, remoteReadIndexVersion, remoteRawBlockLog, 0, 0)
	buf = binary.LittleEndian.AppendUint32(buf, uint32(n))
	buf = binary.LittleEndian.AppendUint32(buf, 0)
	keys := make([]uint64, n)
	widths := make([]int, n)
	rng := rand.New(rand.NewPCG(1499, 6181))
	var off uint64
	for i := range keys {
		off += uint64(32 + rng.IntN(106953))
		if i%19 == 0 {
			off += 516256
		}
		keys[i] = off
		k, w := byte(remoteReadTable), 72+36*rng.IntN(8)
		if i%3 == 0 {
			k, w = remoteReadRaw, 64+32*rng.IntN(5)
		}
		if i%211 == 0 {
			k, w = remoteReadRecord, 8<<10
		}
		widths[i] = w
		buf = binary.LittleEndian.AppendUint64(buf, off)
		buf = append(buf, k, 0, 0, 0)
		buf = binary.LittleEndian.AppendUint32(buf, uint32(w))
	}
	for i, w := range widths {
		start := len(buf)
		buf = append(buf, make([]byte, w)...)
		for j := range w {
			buf[start+j] = byte(i + j)
		}
	}
	return buf, keys
}

var ma1499Sink int

func BenchmarkMA1499ProductionRemoteIndex(b *testing.B) {
	for _, n := range []int{64, 512, 4096, 65536} {
		wire, keys := ma1499Fixture(n)
		ri, e := parseRemoteReadIndex(wire)
		if e != nil {
			b.Fatal(e)
		}
		b.Run(fmt.Sprintf("n%d/build", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				x, e := parseRemoteReadIndex(wire)
				if e != nil {
					b.Fatal(e)
				}
				ma1499Sink = int(x.bytes)
			}
		})
		for _, shape := range []string{"uniform", "burst"} {
			rng := rand.New(rand.NewPCG(375, 1499))
			const N = 8192
			q := make([]uint64, N)
			for i := range q {
				ix := rng.IntN(n)
				if shape == "burst" {
					ix = (i/64*97 + rng.IntN(min(n, 64))) % n
				}
				q[i] = keys[ix]
				if i%5 == 0 {
					q[i]++
				}
			}
			b.Run(fmt.Sprintf("n%d/%s", n, shape), func(b *testing.B) {
				b.ReportAllocs()
				i, sum := 0, 0
				for b.Loop() {
					if e, ok := ri.find(q[i&(N-1)]); ok {
						sum += int(e.data[0]) + len(e.data)
					}
					i++
				}
				ma1499Sink = sum
			})
		}
	}
}
