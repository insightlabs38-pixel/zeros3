package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"simd/archsimd"
	"testing"
	"time"
)

func supported494(w int) bool {
	switch w {
	case 16:
		return archsimd.X86.AVX()
	case 32:
		return archsimd.X86.AVX2()
	case 64:
		return archsimd.X86.AVX512()
	}
	return false
}
func fold494(acc, src []byte, c byte, w int, add bool) {
	if c == 0 {
		if !add {
			copy(acc, src)
		}
		return
	}
	if c == 1 {
		if add {
			protMulAdd(acc, src, 1)
		} else {
			protFold(acc, 0, 0, src)
		}
		return
	}
	var low, high [64]byte
	for i := range w {
		low[i] = protMul(byte(i%16), c)
		high[i] = protMul(byte((i%16)<<4), c)
	}
	at := 0
	switch w {

	case 16:
		l, h := archsimd.LoadUint8x16(low[:]), archsimd.LoadUint8x16(high[:])
		mask := archsimd.BroadcastUint8x16(15)
		for ; at+16 <= len(src); at += 16 {
			a, b := archsimd.LoadUint8x16(acc[at:]), archsimd.LoadUint8x16(src[at:])
			v, other := a, b
			if add {
				v, other = b, a
			}
			lo := v.And(mask).AsInt8x16()
			hi := v.AsUint16x8().ShiftAllRight(4).AsUint8x16().And(mask).AsInt8x16()
			l.PermuteOrZero(lo).Xor(h.PermuteOrZero(hi)).Xor(other).Store(acc[at:])
		}

	case 32:
		l, h := archsimd.LoadUint8x32(low[:]), archsimd.LoadUint8x32(high[:])
		mask := archsimd.BroadcastUint8x32(15)
		for ; at+32 <= len(src); at += 32 {
			a, b := archsimd.LoadUint8x32(acc[at:]), archsimd.LoadUint8x32(src[at:])
			v, other := a, b
			if add {
				v, other = b, a
			}
			lo := v.And(mask).AsInt8x32()
			hi := v.AsUint16x16().ShiftAllRight(4).AsUint8x32().And(mask).AsInt8x32()
			l.PermuteOrZeroGrouped(lo).Xor(h.PermuteOrZeroGrouped(hi)).Xor(other).Store(acc[at:])
		}

	case 64:
		l, h := archsimd.LoadUint8x64(low[:]), archsimd.LoadUint8x64(high[:])
		mask := archsimd.BroadcastUint8x64(15)
		for ; at+64 <= len(src); at += 64 {
			a, b := archsimd.LoadUint8x64(acc[at:]), archsimd.LoadUint8x64(src[at:])
			v, other := a, b
			if add {
				v, other = b, a
			}
			lo := v.And(mask).AsInt8x64()
			hi := v.AsUint16x32().ShiftAllRight(4).AsUint8x64().And(mask).AsInt8x64()
			l.PermuteOrZeroGrouped(lo).Xor(h.PermuteOrZeroGrouped(hi)).Xor(other).Store(acc[at:])
		}

	}
	if add {
		protMulAdd(acc[at:], src[at:], c)
	} else {
		for i := at; i < len(src); i++ {
			acc[i] = protMul(acc[i], c) ^ src[i]
		}
	}
}
func TestBacklogSIMDGF494(t *testing.T) {
	for _, w := range []int{16, 32, 64} {
		if !supported494(w) {
			t.Logf("width=%d unsupported", w)
			continue
		}
		t.Logf("width=%d supported", w)
		for c := 0; c < 256; c++ {
			for _, n := range []int{0, 1, w - 1, w, w + 1, 257, 4099} {
				src := make([]byte, n)
				dst := make([]byte, n)
				for i := range src {
					src[i] = byte(i)
					dst[i] = byte(i*17 + 9)
				}
				for _, add := range []bool{true, false} {
					a, b := bytes.Clone(dst), bytes.Clone(dst)
					if add {
						protMulAdd(a, src, byte(c))
					} else {
						for i := range a {
							a[i] = protMul(a[i], byte(c)) ^ src[i]
						}
					}
					fold494(b, src, byte(c), w, add)
					if !bytes.Equal(a, b) {
						t.Fatalf("exact all field coefficients w=%d c=%d n=%d add=%t", w, c, n, add)
					}
				}
			}
		}
		for skipA := 0; skipA < 6; skipA++ {
			for skipB := skipA + 1; skipB < 6; skipB++ {
				var cols [6][]byte
				for j := 0; j < 4; j++ {
					cols[j] = make([]byte, 4099)
					for i := range cols[j] {
						cols[j][i] = byte(j*59 + i*73)
					}
				}
				for p := 4; p < 6; p++ {
					cols[p] = make([]byte, 4099)
					for j := 0; j < 4; j++ {
						fold494(cols[p], cols[j], protCoef(4, p, j), w, true)
					}
				}
				var use []int
				for i := 0; i < 6; i++ {
					if i != skipA && i != skipB {
						use = append(use, i)
					}
				}
				inv, e := protDecoder(4, use)
				if e != nil {
					t.Fatal(e)
				}
				for j := 0; j < 4; j++ {
					out := make([]byte, 4099)
					for q, col := range use {
						fold494(out, cols[col], inv[j][q], w, true)
					}
					if !bytes.Equal(out, cols[j]) {
						t.Fatal("field recovery mismatch", w, skipA, skipB)
					}
				}
			}
		}
	}
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct{ n, p string }{{"ELF", "elf116-corpus/rg-15.1.0.elf"}, {"DEX", "dex111-corpus/calendar-25.dex"}, {"Go", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}, {"CLDR", "ingest84/corpus/real-cldr-crd-concat"}} {
		raw, e := os.ReadFile(filepath.Join(root, f.p))
		if e != nil {
			t.Fatal(e)
		}
		for _, n := range []int{4096, 65536, 1048576} {
			src := raw[len(raw)/4 : len(raw)/4+n]
			seed := bytes.Clone(raw[len(raw)/2 : len(raw)/2+n])
			t.Logf("family=%s size=%d sha=%x", f.n, n, sha256.Sum256(src))
			for _, p := range []int{1, 3, 7} {
				c := protGF().exp[p]
				for _, add := range []bool{false, true} {
					count := (8 << 20) / n
					if count%2 == 0 {
						count++
					}
					oracle := bytes.Clone(seed)
					for i := 0; i < count; i++ {
						if add {
							protMulAdd(oracle, src, c)
						} else {
							protFold(oracle, p, 0, src)
						}
					}
					for rep := 0; rep < 5; rep++ {
						for j := 0; j < 4; j++ {
							w := []int{0, 16, 32, 64}[(rep+j)%4]
							if w != 0 && !supported494(w) {
								continue
							}
							dst := bytes.Clone(seed)
							at := time.Now()
							for i := 0; i < count; i++ {
								if w == 0 {
									if add {
										protMulAdd(dst, src, c)
									} else {
										protFold(dst, p, 0, src)
									}
								} else {
									fold494(dst, src, c, w, add)
								}
							}
							elapsed := time.Since(at)
							if !bytes.Equal(dst, oracle) {
								t.Fatal("exact actual sequence", f.n, n, p, w, add)
							}
							t.Logf("family=%s size=%d parity=%d add=%t rep=%d width=%d bytes=%d wall=%s ns_per_B=%.6f", f.n, n, p, add, rep, w, int64(count*n), elapsed, float64(elapsed.Nanoseconds())/float64(count*n))
						}
					}
				}
			}
		}
	}
	fmt.Sprint(root)
}
