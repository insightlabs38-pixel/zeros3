package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"
	"testing"
)

func m70Key(k int64) winKey { return winKey{[32]byte{95, 13, 17}, k} }
func m70Keys(w *winCache, count int, same bool) []winKey {
	keys := make([]winKey, 0, count)
	first := w.shard(m70Key(0))
	for k := int64(0); len(keys) < count; k++ {
		key := m70Key(k)
		if !same || w.shard(key) == first {
			keys = append(keys, key)
		}
	}
	return keys
}

func m70Fill() ([]byte, error) { return bytes.Repeat([]byte{213}, int(winSize)), nil }

func BenchmarkMA70WindowHits(b *testing.B) {
	for _, shape := range []string{"serial", "same-shard", "sharded"} {
		b.Run(shape, func(b *testing.B) {
			w := newWinCache(2 << 20)
			keys := m70Keys(w, 4, shape != "sharded")
			for _, k := range keys {
				if data, e := w.get(k, m70Fill); e != nil || len(data) != int(winSize) {
					b.Fatal("setup")
				}
			}
			b.ReportAllocs()
			read := func(k winKey) {
				if !w.want(k) {
					panic("not resident")
				}
				p, e := w.get(k, func() ([]byte, error) { panic("hot path filled") })
				if e != nil || len(p) != int(winSize) || p[19] != 213 {
					panic("wrong hit")
				}
			}
			if shape == "serial" {
				i := 0
				for b.Loop() {
					read(keys[i&3])
					i++
				}
				return
			}
			var mu sync.Mutex
			worker := 0
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				mu.Lock()
				sel := worker & 3
				worker++
				mu.Unlock()
				for pb.Next() {
					read(keys[sel])
				}
			})
		})
	}
}

func BenchmarkMA70GhostScan(b *testing.B) {
	for _, focused := range []bool{true, false} {
		b.Run(fmt.Sprintf("same=%t", focused), func(b *testing.B) {
			w := newWinCache(1 << 20)
			k := int64(0)
			first := w.shard(m70Key(0))
			b.ReportAllocs()
			for b.Loop() {
				for focused && w.shard(m70Key(k)) != first {
					k++
				}
				if w.want(m70Key(k)) {
					b.Fatalf("first touch accepted")
				}
				k++
			}
			var reserved int
			for i := range w.sh {
				reserved += cap(w.sh[i].ghostQ)
			}
			b.ReportMetric(float64(reserved)*40, "queueB")
		})
	}
}

func TestMA70GhostFIFO(t *testing.T) {
	w := newWinCache(1 << 20)
	keys := m70Keys(w, winGhost*3, true)
	check := func(i int, want bool) {
		t.Helper()
		if got := w.want(keys[i]); got != want {
			t.Fatalf("ghost %d want %t, got %t", i, want, got)
		}
	}
	for i := 0; i < winGhost; i++ {
		check(i, false)
	}
	check(0, true)
	check(winGhost-1, true)
	for i := winGhost; i < 2*winGhost; i++ {
		check(i, false)
	}
	check(winGhost, true)
	check(2*winGhost-1, true)
	check(0, false)
	check(winGhost, false)
	check(winGhost+1, false)
	for i := 2 * winGhost; i < 3*winGhost; i++ {
		check(i, false)
	}
	check(3*winGhost-1, true)
}

func m70Random(n int, salt uint64) []byte {
	x := make([]byte, n)
	r := rand.New(rand.NewPCG(42, salt))
	for i := range x {
		x[i] = byte(r.Uint64())
	}
	return x
}

func m70Shift(src []byte, shift uint) []byte {
	out := make([]byte, len(src)-1)
	for i := range out {
		out[i] = src[i]>>shift | src[i+1]<<(8-shift)
	}
	return out
}

func TestMA70BitPrograms(t *testing.T) {
	for shape := 0; shape < 3; shape++ {
		src := m70Random(131095, uint64(shape))
		switch shape {
		case 1:
			for i := range src {
				src[i] = []byte{11, 4, 3, 18, 90, 255, 22, 44, 5, 128}[i%10]
			}
		case 2:
			clear(src)
		}
		for _, stride := range []int{1, 4, 8} {
			cfg := gf2MatchConfig{alignments: 8, stride: stride, minimum: 8, extendBack: true, relative: stride%2 == 0}
			index := gf2IndexSource(src, cfg)
			for _, shift := range []uint{0, 1, 2, 3, 4, 5, 6, 7} {
				target := m70Shift(src[179:179+bitPatchFrameSize+1], shift)
				target[9] ^= 127
				target[bitPatchFrameSize-250] ^= 63
				prog, st := gf2FrameProgram(src, target, index, cfg)
				out, e := bitPatchApplyFrame(prog, len(target), len(src), func(a, b int) ([]byte, error) { return src[a : a+b], nil })
				if e != nil || !bytes.Equal(out, target) {
					t.Fatalf("%v %d %d not exact: %v", shape, stride, shift, e)
				}
				t.Logf("prog shape=%d stride=%d shift=%d digest=%x copied=%d shifted=%d entries=%d", shape, stride, shift, sha256DigestMA70(prog), st.copied, st.shifted, len(index))
			}
		}
	}
}
func sha256DigestMA70(b []byte) [32]byte { return sha256.Sum256(b) }

func TestMA70MatchLength(t *testing.T) {
	n := 0
	for _, length := range []int{9, 17, 64, 513, 32768} {
		src := m70Random(length+17, uint64(length))
		for shift := uint(0); shift < 8; shift++ {
			input := m70Shift(src[7:], shift)[:length]
			for cut := -1; cut < length; cut += max(1, length/200) {
				target := slices.Clone(input)
				if cut >= 0 {
					target[cut] ^= byte(1 << uint(cut&7))
				}
				want := cut
				if want < 0 {
					want = length
				}
				if got := gf2MatchLength(src, target, 56+int(shift)); got != want {
					t.Fatalf("match %d shift %d cut %d got %d", length, shift, cut, got)
				}
				n++
			}
		}
	}
	t.Logf("exact mismatch cases=%d", n)
}

func BenchmarkMA70ApplyBitFrame(b *testing.B) {
	src := m70Random(bitPatchFrameSize+1, 2)
	for _, width := range []int{16, 128, 1024, bitPatchFrameSize} {
		b.Run(fmt.Sprint(width), func(b *testing.B) {
			p := []byte{1}
			for i := 0; i < bitPatchFrameSize; i += width {
				p = binary.AppendUvarint(p, uint64(width*2+1))
				p = binary.AppendUvarint(p, uint64(i*8+3))
			}
			target := m70Shift(src, 3)
			fetch := func(a, n int) ([]byte, error) { return src[a : a+n], nil }
			b.ReportAllocs()
			b.SetBytes(int64(len(target)))
			for b.Loop() {
				out, e := bitPatchApplyFrame(p, len(target), len(src), fetch)
				if e != nil || len(out) != len(target) || out[len(out)-1] != target[len(target)-1] {
					b.Fatal("wrong replay")
				}
				runtime.KeepAlive(out)
			}
		})
	}
}

func BenchmarkMA70BuildIndex(b *testing.B) {
	for _, size := range []int{256 << 10, 1 << 20} {
		for _, periodic := range []bool{true, false} {
			b.Run(fmt.Sprintf("%d/periodic=%t", size, periodic), func(b *testing.B) {
				p := m70Random(size, 6)
				if periodic {
					for i := range p {
						p[i] = byte(i % 29)
					}
				}
				cfg := gf2MatchConfig{alignments: 8, stride: 4, minimum: 8, extendBack: true, relative: true}
				b.ReportAllocs()
				for b.Loop() {
					z := gf2IndexSource(p, cfg)
					if len(z) == 0 {
						b.Fatal("index empty")
					}
					runtime.KeepAlive(z)
				}
			})
		}
	}
}
