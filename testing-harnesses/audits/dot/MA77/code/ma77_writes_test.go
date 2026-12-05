package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"testing"
)

func TestMA77NarrowAndPatchWire(t *testing.T) {
	rr := rand.New(rand.NewSource(199715))
	for _, dt := range []ncNumcoreDType{ncNumcoreDF16, ncNumcoreDBF16} {
		for _, n := range []int{0, 1, 31, 63, 64, 65, 127, 128, 512, 65536} {
			src := make([]byte, n*2)
			for i := 0; i < n; i++ {
				binary.LittleEndian.PutUint16(src[2*i:], uint16(i))
			}
			wide := ncNumcoreWiden(src, dt)
			for _, at := range []int{-1, 0, 32, 63, 64, n - 1} {
				if at >= n {
					continue
				}
				w := bytes.Clone(wide)
				if at >= 0 {
					binary.LittleEndian.PutUint32(w[4*at:], 0x3f800001)
				}
				got, ok := ncNumcoreNarrow(w, dt)
				if ok && !bytes.Equal(ncNumcoreWiden(got, dt), w) {
					t.Fatal("nonexact narrowing", dt, n, at)
				}
				if !ok && got != nil {
					t.Fatal("failed narrowing returned bytes")
				}
				fmt.Printf("ma77-exact narrow dt=%v n=%d perturb=%d accepted=%v hash=%x\n", dt, n, at, ok, sha256.Sum256(got))
			}
		}
	}
	for _, by := range []int{18, 34, 120, 144} {
		for _, n := range []int{0, 1, 97, 128, 257, 2048} {
			got := make([]byte, by*n)
			rr.Read(got)
			for _, rate := range []int{0, 1, 3, 29} {
				w := bytes.Clone(got)
				for i := 0; i < n; i++ {
					if rate != 0 && i%rate == 0 {
						block := w[i*by : (i+1)*by]
						if rate == 1 && i%2 == 0 {
							clear(block)
						} else {
							block[0] ^= 0x5a
						}
					}
				}
				out, c, count := ncNumcore_encodePatches(w, got, by)
				dst := bytes.Clone(got)
				if e := ncNumcore_applyPatches(dst, out, c, by); e != nil || !bytes.Equal(w, dst) {
					t.Fatal(by, n, rate, e)
				}
				fmt.Printf("ma77-exact qpatch by=%d n=%d stride=%d coder=%d patches=%d payload=%x\n", by, n, rate, c, count, sha256.Sum256(out))
			}
		}
	}
}

func BenchmarkMA77NarrowAndPatch(b *testing.B) {
	const n = 32768
	data := make([]byte, n*2)
	for i := 0; i < n; i++ {
		binary.LittleEndian.PutUint16(data[2*i:], uint16(i%0x6c00))
	}
	for _, dt := range []ncNumcoreDType{ncNumcoreDF16, ncNumcoreDBF16} {
		wide := ncNumcoreWiden(data, dt)
		for _, f := range []int{-1, 0, 63, n - 1} {
			w := bytes.Clone(wide)
			if f >= 0 {
				binary.LittleEndian.PutUint32(w[4*f:], 0x3f800001)
			}
			b.Run(fmt.Sprintf("narrow/%v/f%d", dt, f), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					v, ok := ncNumcoreNarrow(w, dt)
					if ok != (f < 0) {
						b.Fatal(ok, f)
					}
					ma77Sink = v
				}
			})
		}
	}
	const by = 34
	out := make([]byte, 2048*by)
	rr := rand.New(rand.NewSource(393))
	rr.Read(out)
	for _, rate := range []int{0, 1, 3, 29} {
		w := bytes.Clone(out)
		for i := 0; i < len(w)/by; i++ {
			if rate > 0 && i%rate == 0 {
				w[by*i] ^= 0x84
			}
		}
		b.Run(fmt.Sprintf("patch/%d", rate), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				p, _, _ := ncNumcore_encodePatches(w, out, by)
				ma77Sink = p
			}
		})
	}
}
