package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"simd/archsimd"
	"sync"
	"testing"
	"time"
)

var backlogGF496Width int
var simdTable496 = sync.OnceValue(func() *[256][2][64]byte {
	t := new([256][2][64]byte)
	for c := range 256 {
		for i := range 64 {
			t[c][0][i] = protMul(byte(i%16), byte(c))
			t[c][1][i] = protMul(byte((i%16)<<4), byte(c))
		}
	}
	return t
})

func supported496(w int) bool {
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
func fold496(acc, src []byte, c byte, w int, add bool) {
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
	tables := simdTable496()
	low, high := &tables[c][0], &tables[c][1]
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
func TestBacklogSIMDPack496(t *testing.T) {
	if !supported496(32) {
		t.Skip("AVX2 not available")
	}
	widths := []int{0, 32}
	if supported496(64) {
		widths = append(widths, 64)
	}
	defer func() { backlogGF496Width = 0 }()
	for _, w := range widths[1:] {
		for c := 0; c < 256; c++ {
			for _, n := range []int{1, w - 1, w, w + 1, 4099} {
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
					fold496(b, src, byte(c), w, add)
					if !bytes.Equal(a, b) {
						t.Fatal("precomputed GF exact", w, c, n, add)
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
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		p, e := s.newPackBuilder(tierHot, nil, 64)
		if e != nil {
			t.Fatal(e)
		}
		for off := 0; off+65536 <= len(raw) && off < 4<<20; off += 65536 {
			b := raw[off : off+65536]
			p.Add(sha256.Sum256(b), b)
		}
		stage, ent, e := p.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, e := s.publishPack(tierHot, stage, ent)
		if e != nil {
			t.Fatal(e)
		}
		original, e := os.ReadFile(info.path)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("family=%s source_sha=%x native_pack=%s size=%d records=%d", f.n, sha256.Sum256(raw), info.id, len(original), len(ent))
		for _, m := range []int{2, 4} {
			for _, slice := range []int64{16384, 65536} {
				g := protGeom{k: 4, m: m, slice: slice, size: int64(len(original))}
				if !g.valid() {
					t.Fatal("geometry")
				}
				run := func(w int) ([][]byte, [][][32]byte, time.Duration, uint64) {
					backlogGF496Width = w
					cols := make([][]byte, g.k+g.m)
					for i := range cols {
						cols[i] = make([]byte, g.colBytes(i))
					}
					var stats protEncodeStats
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					sums, e := protEncode(bytes.NewReader(original), info.id, g, &stats, func(j int, off int64, b []byte) error { copy(cols[j][off:], b); return nil }, func(i int, off int64, b []byte) error { copy(cols[g.k+i][off:], b); return nil })
					dt := time.Since(at)
					runtime.ReadMemStats(&b)
					if e != nil {
						t.Fatal("native full pack protection proof", e)
					}
					return cols, sums, dt, b.TotalAlloc - a.TotalAlloc
				}
				want, proof, _, _ := run(0)
				for rep := 0; rep < 4; rep++ {
					for j := range widths {
						w := widths[(rep+j)%len(widths)]
						cols, ps, d, alloc := run(w)
						if !reflect.DeepEqual(proof, ps) {
							t.Fatal("identical complete native parity digest proof")
						}
						for k, v := range cols {
							if !bytes.Equal(v, want[k]) {
								t.Fatal("exact native parity/data", k)
							}
						}
						// Mathematical local reconstruction using proven intact data/parity
						// columns; no modification of the original file or served namespace.
						use := []int{0, 2, 4, 5}
						inv, e := protDecoder(g.k, use)
						if e != nil {
							t.Fatal(e)
						}
						rebuild := make([]byte, len(original))
						at := time.Now()
						for off := int64(0); off < g.colLen(); off += slice {
							hi := min(g.colLen(), off+slice)
							for k := range g.k {
								v := make([]byte, hi-off)
								if k == 0 || k == 2 {
									if off < int64(len(cols[k])) {
										copy(v, cols[k][off:min(hi, int64(len(cols[k])))])
									}
								} else {
									for ti, c := range use {
										if off < int64(len(cols[c])) {
											protMulAdd(v, cols[c][off:min(hi, int64(len(cols[c])))], inv[k][ti])
										}
									}
								}
								if off < g.colBytes(k) {
									n := min(hi, g.colBytes(k)) - off
									if sha256.Sum256(v[:n]) != proof[k][off/slice] {
										t.Fatal("exact reconstructed native data slice")
									}
									copy(rebuild[int64(k)*g.colLen()+off:], v[:n])
								}
							}
						}
						rec := time.Since(at)
						if !bytes.Equal(rebuild, original) {
							t.Fatal("exact whole pack reconstruction")
						}
						if rep == 0 {
							path := filepath.Join(s.root, "tmp", "recovered-reference")
							if e = os.WriteFile(path, rebuild, 0600); e != nil {
								t.Fatal(e)
							}
							pi, rows, e := verifyPackFile(path)
							if e != nil || pi.id != info.id || len(rows) != len(ent) {
								t.Fatal("native reconstructed pack proof", e)
							}
							os.Remove(path)
						}
						t.Logf("family=%s m=%d slice=%d rep=%d width=%d native_pack_bytes=%d encode=%s recover=%s encode_alloc=%d", f.n, m, slice, rep, w, len(original), d, rec, alloc)
					}
				}
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
