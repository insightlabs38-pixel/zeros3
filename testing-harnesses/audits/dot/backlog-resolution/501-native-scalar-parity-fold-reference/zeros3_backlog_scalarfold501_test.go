package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

var backlogFold501 bool

func doubleWord501(v uint64) uint64 { return v<<1&0xfefefefefefefefe ^ v>>7&0x0101010101010101*0x1d }
func foldWord501(acc, src []byte, i int) {
	n := len(acc) &^ 7
	switch i {
	case 1:
		for j := 0; j < n; j += 8 {
			v := binary.LittleEndian.Uint64(acc[j:])
			binary.LittleEndian.PutUint64(acc[j:], doubleWord501(v)^binary.LittleEndian.Uint64(src[j:]))
		}
	case 2:
		for j := 0; j < n; j += 8 {
			v := binary.LittleEndian.Uint64(acc[j:])
			binary.LittleEndian.PutUint64(acc[j:], doubleWord501(doubleWord501(v))^binary.LittleEndian.Uint64(src[j:]))
		}
	case 3:
		for j := 0; j < n; j += 8 {
			v := binary.LittleEndian.Uint64(acc[j:])
			binary.LittleEndian.PutUint64(acc[j:], doubleWord501(doubleWord501(doubleWord501(v)))^binary.LittleEndian.Uint64(src[j:]))
		}
	default:
		panic("reference parity mode")
	}
	for j := n; j < len(acc); j++ {
		v := acc[j]
		for range i {
			v = v<<1 ^ v>>7*0x1d
		}
		acc[j] = v ^ src[j]
	}
}
func TestBacklogScalarFold501(t *testing.T) {
	widths := []int{0, 1}
	defer func() { backlogFold501 = false }()
	for i := 1; i <= 3; i++ {
		for n := 0; n < 300; n++ {
			src := make([]byte, n)
			a := make([]byte, n)
			for j := range src {
				src[j] = byte(j * 31)
				a[j] = byte(j*19 + 7)
			}
			b := bytes.Clone(a)
			protFold(a, i, 0, src)
			foldWord501(b, src, i)
			if !bytes.Equal(a, b) {
				t.Fatal("exact fold", i, n)
			}
		}
	}

	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct{ n, p string }{{"ELF", "elf116-corpus/rg-15.1.0.elf"}, {"DEX", "dex111-corpus/calendar-25.dex"}, {"Go", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}, {"CLDR", "ingest84/corpus/real-cldr-crd-concat"}} {
		raw, e := os.ReadFile(filepath.Join(root, f.p))
		if e != nil {
			t.Fatal(e)
		}
		for _, size := range []int{4096, 16384, 65536, 262144} {
			src := raw[len(raw)/4 : len(raw)/4+size]
			seed := bytes.Clone(raw[len(raw)/2 : len(raw)/2+size])
			for parity := 1; parity <= 3; parity++ {
				n := (16 << 20) / size
				if n%2 == 0 {
					n++
				}
				backlogFold501 = false
				want := bytes.Clone(seed)
				for j := 0; j < n; j++ {
					protFold(want, parity, 0, src)
				}
				for rep := 0; rep < 5; rep++ {
					for _, fast := range []bool{rep%2 == 1, rep%2 == 0} {
						dst := bytes.Clone(seed)
						at := time.Now()
						for j := 0; j < n; j++ {
							if fast {
								foldWord501(dst, src, parity)
							} else {
								backlogFold501 = false
								protFold(dst, parity, 0, src)
							}
						}
						elapsed := time.Since(at)
						if !bytes.Equal(dst, want) {
							t.Fatal("exact actual fold")
						}
						t.Logf("kernel family=%s size=%d parity=%d rep=%d fast=%t wall=%s ns_per_B=%.6f", f.n, size, parity, rep, fast, elapsed, float64(elapsed.Nanoseconds())/float64(n*size))
					}
				}
			}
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
					backlogFold501 = w != 0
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
