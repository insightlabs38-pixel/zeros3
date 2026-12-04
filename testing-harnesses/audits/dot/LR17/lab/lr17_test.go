package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

func lr17Fixture(n int, shape string, seed uint64) []bundleChunkDesc {
	u := n
	switch shape {
	case "repeat":
		u = min(u, 128)
	case "mixed":
		u = max(1, n*3/8)
	case "phase":
		u = max(1, n/2)
	}
	keys := make([]bundleChunkDesc, u)
	for i := range keys {
		msg := [16]byte{}
		binary.LittleEndian.PutUint64(msg[:], seed)
		binary.LittleEndian.PutUint64(msg[8:], uint64(i))
		v := sha256.Sum256(msg[:])
		if shape == "prefix" {
			copy(v[:9], []byte("namespace"))
		}
		keys[i] = bundleChunkDesc{v, uint32(64 + i%262144)}
	}
	rng := rand.New(rand.NewPCG(seed, 271828))
	ds := make([]bundleChunkDesc, n)
	switch shape {
	case "mixed":
		for i := range ds {
			if i < u {
				ds[i] = keys[i]
			} else {
				ds[i] = keys[rng.IntN(u)]
			}
		}
		rng.Shuffle(n, func(i, j int) { ds[i], ds[j] = ds[j], ds[i] })
	case "phase":
		for i := range ds {
			if i < n/2 {
				ds[i] = keys[i%min(128, u)]
			} else {
				ds[i] = keys[(i-n/2)%u]
			}
		}
	case "repeat":
		for i := range ds {
			ds[i] = keys[rng.IntN(u)]
		}
	default:
		copy(ds, keys)
		if shape == "ordered" {
			slices.SortFunc(ds, lr17Less)
		}
	}
	return ds
}
func lr17Digest(rows []bundleChunkDesc) [32]byte {
	d := sha256.New()
	var b [36]byte
	for _, x := range rows {
		copy(b[:], x.sha[:])
		binary.BigEndian.PutUint32(b[32:], x.length)
		d.Write(b[:])
	}
	var z [32]byte
	d.Sum(z[:0])
	return z
}

var lr17Shapes = []string{"unique", "repeat", "mixed", "phase", "prefix", "ordered"}
var lr17Arms = []string{"stock", "word", "radix", "adaptive", "index", "runs"}

func TestLR17Exact(t *testing.T) {
	for _, n := range []int{0, 1, 255, 256, 4096, 16384, 131072} {
		for _, shape := range lr17Shapes {
			t.Run(fmt.Sprintf("%d/%s", n, shape), func(t *testing.T) {
				ds := lr17Fixture(n, shape, 11)
				want, e := planBundleChunks(slices.Clone(ds))
				if e != nil {
					t.Fatal(e)
				}
				for _, a := range lr17Arms[1:] {
					var got []bundleChunkDesc
					if a == "runs" {
						got, e = lr17Runs(ds, 8192)
					} else {
						got, e = lr17Plan(slices.Clone(ds), a)
					}
					if e != nil || !slices.Equal(want, got) {
						t.Fatalf("exact plan %s: %v want %x got %x", a, e, lr17Digest(want), lr17Digest(got))
					}
				}
			})
		}
	}
}
func BenchmarkLR17Order(b *testing.B) {
	for _, n := range []int{1024, 16384, 262144, 1048576} {
		for _, shape := range lr17Shapes {
			if n == 1048576 && (shape == "prefix" || shape == "ordered") {
				continue
			}
			b.Run(fmt.Sprintf("%d/%s", n, shape), func(b *testing.B) {
				ds := lr17Fixture(n, shape, 174873)
				for _, a := range lr17Arms {
					b.Run(a, func(b *testing.B) {
						b.ReportAllocs()
						b.SetBytes(int64(n) * 36)
						var got []bundleChunkDesc
						var e error
						for b.Loop() {
							if a == "runs" {
								got, e = lr17Runs(ds, 16384)
							} else {
								got, e = lr17Plan(slices.Clone(ds), a)
							}
							if e != nil {
								b.Fatal(e)
							}
						}
						b.ReportMetric(float64(len(got)), "unique")
					})
				}
			})
		}
	}
}
func BenchmarkLR17Core(b *testing.B) {
	for _, n := range []int{8192, 262144, 1048576} {
		for _, shape := range []string{"unique", "repeat", "prefix"} {
			b.Run(fmt.Sprintf("%d/%s", n, shape), func(b *testing.B) {
				ds := lr17Fixture(n, shape, 16419)
				for _, a := range lr17Arms[:5] {
					b.Run(a, func(b *testing.B) {
						buf := make([]bundleChunkDesc, n)
						b.ReportAllocs()
						var out []bundleChunkDesc
						for b.Loop() {
							b.StopTimer()
							copy(buf, ds)
							b.StartTimer()
							var e error
							out, e = lr17Plan(buf, a)
							if e != nil {
								b.Fatal(e)
							}
						}
						b.ReportMetric(float64(len(out)), "unique")
					})
				}
			})
		}
	}
}
func TestLR17IndependentDigest(t *testing.T) {
	ds := lr17Fixture(131072, "phase", 99)
	got, e := lr17Plan(ds, "adaptive")
	if e != nil {
		t.Fatal(e)
	}
	for i := 1; i < len(got); i++ {
		if bytes.Compare(got[i-1].sha[:], got[i].sha[:]) >= 0 {
			t.Fatal("order or uniqueness")
		}
	}
}
