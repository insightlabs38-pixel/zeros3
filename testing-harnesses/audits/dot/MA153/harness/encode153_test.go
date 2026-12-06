package main

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand"
	"testing"
)

func hexTable4_153(k *[32]byte, dst *[64]byte) {
	for i := 0; i < len(*k); i += 4 {
		w := uint64(pairs153[k[i]]) | uint64(pairs153[k[i+1]])<<16 |
			uint64(pairs153[k[i+2]])<<32 | uint64(pairs153[k[i+3]])<<48
		binary.LittleEndian.PutUint64(dst[i*2:], w)
	}
}

func hexSWAR153(k *[32]byte, dst *[64]byte) {
	for i := 0; i < len(*k); i += 4 {
		// Unpack four input bytes into even byte positions, then make
		// each hex nibble a byte. All following adds are lane-local.
		w := uint64(binary.LittleEndian.Uint32(k[i:]))
		w = (w | (w << 16)) & 0x0000ffff0000ffff
		w = (w | (w << 8)) & 0x00ff00ff00ff00ff
		n := (w>>4)&0x000f000f000f000f | (w&0x000f000f000f000f)<<8
		alpha := ((n + 0x0606060606060606) & 0x1010101010101010) >> 4
		binary.LittleEndian.PutUint64(dst[i*2:], n+0x3030303030303030+alpha*39)
	}
}

func oldHex153(k *[32]byte, dst *[64]byte) { hex.Encode(dst[:], k[:]) }

func comparePack153(t *testing.T, key [32]byte) {
	t.Helper()
	var want, got [64]byte
	oldHex153(&key, &want)
	for _, f := range []func(*[32]byte, *[64]byte){hexTable4_153, hexSWAR153, toPair153} {
		f(&key, &got)
		if got != want {
			t.Fatal("canonical bytes differ")
		}
	}
}
func TestMA153HexParity(t *testing.T) {
	for i := range 256 {
		var k [32]byte
		for a := range k {
			k[a] = byte(i + a)
		}
		comparePack153(t, k)
		for a := range k {
			k[a] = 0xff
		}
		for a := range k {
			k[a] = byte(i)
			comparePack153(t, k)
			k[a] = 0xff
		}
	}
	r := rand.New(rand.NewSource(272901))
	for range 8192 {
		var k [32]byte
		r.Read(k[:])
		comparePack153(t, k)
	}
}

var hexSink153 [64]byte

func BenchmarkMA153HexControls(b *testing.B) {
	const n = 65536
	r, k := make153(n, 1)
	old := build153("hex", r, n)
	rr := rand.New(rand.NewSource(26891))
	qs := make([][32]byte, 8192)
	for i := range qs {
		qs[i] = k[rr.Intn(n)]
	}
	for _, v := range []struct {
		name string
		enc  func(*[32]byte, *[64]byte)
	}{
		{"stdlib", oldHex153}, {"pairs", toPair153}, {"table4", hexTable4_153}, {"swar", hexSWAR153},
	} {
		b.Run(fmt.Sprint(v.name, "/encode"), func(b *testing.B) {
			b.ReportAllocs()
			var i int
			var dst [64]byte
			for b.Loop() {
				v.enc(&qs[i&8191], &dst)
				i++
			}
			hexSink153 = dst
		})
		b.Run(fmt.Sprint(v.name, "/lookup"), func(b *testing.B) {
			b.ReportAllocs()
			var i int
			var dst [64]byte
			for b.Loop() {
				v.enc(&qs[i&8191], &dst)
				wantSink153 = old.hx[string(dst[:])]
				i++
			}
		})
	}
}
