package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand"
	"testing"
)

func ma2736Sample(n int, seed int64, sparse bool) ([]packEntry, *liveSet) {
	r := rand.New(rand.NewSource(seed))
	out := make([]packEntry, n)
	m := map[string]bool{}
	for i := range out {
		var v [8]byte
		binary.LittleEndian.PutUint64(v[:], uint64(i))
		d := sha256.Sum256(v[:])
		out[i] = packEntry{sha: d, logical: uint32(r.Intn(100))}
		if (seed+int64(i))%17 == 0 {
			out[i].codec = packCodecDict
		}
		if !sparse || r.Intn(3) == 0 {
			m[hex.EncodeToString(d[:])] = true
		}
	}
	return out, liveSetFromMap(m)
}
func TestMA2736SmallOffsetsExact(t *testing.T) {
	for j := 0; j < 1920; j++ {
		es, l := ma2736Sample(j%65, int64(j), j%2 == 0)
		a, an := rawSampleIndices(es, l, uint64(j))
		b, bn := ma2736SmallSampleIndices(es, l, uint64(j))
		if a != b || an != bn {
			t.Fatal("small changed order", j, a, b, an, bn)
		}
	}
}

var ma2736SampleSink [rawSampleStrata]int

func BenchmarkMA2736SmallOffsets(b *testing.B) {
	for _, n := range []int{8, 24, 56, 64} {
		for _, sparse := range []bool{false, true} {
			es, l := ma2736Sample(n, 2736, sparse)
			for _, small := range []bool{false, true} {
				b.Run(fmt.Sprintf("%d/sparse_%v/small_%v", n, sparse, small), func(b *testing.B) {
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						if small {
							ma2736SampleSink, _ = ma2736SmallSampleIndices(es, l, uint64(i))
						} else {
							ma2736SampleSink, _ = rawSampleIndices(es, l, uint64(i))
						}
					}
				})
			}
		}
	}
}
