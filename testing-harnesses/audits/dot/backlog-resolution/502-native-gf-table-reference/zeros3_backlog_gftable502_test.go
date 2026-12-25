package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

var backlogMulTable502 bool
var mulTable502 = sync.OnceValue(func() *[256][256]byte {
	t := new([256][256]byte)
	g := protGF()
	for c := 1; c < 256; c++ {
		for x := 1; x < 256; x++ {
			t[c][x] = g.exp[g.log[c]+g.log[x]]
		}
	}
	return t
})

func TestBacklogGFTable502(t *testing.T) {
	defer func() { backlogMulTable502 = false }()
	_ = protGF()
	at := time.Now()
	var b0, b1 runtime.MemStats
	runtime.ReadMemStats(&b0)
	_ = mulTable502()
	runtime.ReadMemStats(&b1)
	t.Logf("table_init=%s table_alloc=%d", time.Since(at), b1.TotalAlloc-b0.TotalAlloc)
	for c := 0; c < 256; c++ {
		for _, n := range []int{0, 1, 8, 32, 257, 4099} {
			src := make([]byte, n)
			a := make([]byte, n)
			for i := range src {
				src[i] = byte(i)
				a[i] = byte(i * 17)
			}
			b := bytes.Clone(a)
			backlogMulTable502 = false
			protMulAdd(a, src, byte(c))
			backlogMulTable502 = true
			protMulAdd(b, src, byte(c))
			if !bytes.Equal(a, b) {
				t.Fatal("exact native table", c, n)
			}
		}
	}
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct{ n, p string }{{"ELF", "elf116-corpus/rg-15.1.0.elf"}, {"DEX", "dex111-corpus/calendar-25.dex"}, {"Go", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}, {"CLDR", "ingest84/corpus/real-cldr-crd-concat"}} {
		raw, e := os.ReadFile(filepath.Join(root, f.p))
		if e != nil {
			t.Fatal(e)
		}
		for _, n := range []int{4, 16, 64, 4096, 65536, 262144} {
			// One real byte sequence per length; short matrix-like calls measured
			// for all ordinary coefficients in rotation.
			src := raw[len(raw)/4 : len(raw)/4+n]
			seed := bytes.Clone(raw[len(raw)/2 : len(raw)/2+n])
			count := max(64, min(100000, (8<<20)/n))
			if count%2 == 0 {
				count++
			}
			for rep := 0; rep < 5; rep++ {
				for _, fast := range []bool{rep%2 == 1, rep%2 == 0} {
					a := bytes.Clone(seed)
					want := bytes.Clone(seed)
					backlogMulTable502 = false
					for i := range count {
						protMulAdd(want, src, byte(2+i%254))
					}
					backlogMulTable502 = fast
					at := time.Now()
					for i := range count {
						protMulAdd(a, src, byte(2+i%254))
					}
					dt := time.Since(at)
					if !bytes.Equal(a, want) {
						t.Fatal("exact sequence")
					}
					t.Logf("kernel family=%s size=%d rep=%d fast=%t n=%d wall=%s ns_per_call=%.3f", f.n, n, rep, fast, count, dt, float64(dt.Nanoseconds())/float64(count))
				}
			}
		}
		backlogMulTable502 = false
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		p, e := s.newPackBuilder(tierHot, nil, 64)
		if e != nil {
			t.Fatal(e)
		}
		for off := 0; off+65536 <= len(raw) && off < 4<<20; off += 65536 {
			data := raw[off : off+65536]
			p.Add(sha256.Sum256(data), data)
		}
		file, entries, e := p.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, e := s.publishPack(tierHot, file, entries)
		if e != nil {
			t.Fatal(e)
		}
		original, e := os.ReadFile(info.path)
		if e != nil {
			t.Fatal(e)
		}
		for _, m := range []int{2, 4} {
			for _, slice := range []int64{4096, 16384, 65536} {
				g := protGeom{k: 4, m: m, slice: slice, size: int64(len(original))}
				if !g.valid() {
					t.Fatal("geometry")
				}
				cols := make([][]byte, g.k+g.m)
				for i := range cols {
					cols[i] = make([]byte, g.colBytes(i))
				}
				var stats protEncodeStats
				backlogMulTable502 = false
				proof, e := protEncode(bytes.NewReader(original), info.id, g, &stats, func(j int, off int64, b []byte) error { copy(cols[j][off:], b); return nil }, func(i int, off int64, b []byte) error { copy(cols[g.k+i][off:], b); return nil })
				if e != nil {
					t.Fatal(e)
				}
				use := []int{0, 2, 4, 5}
				for rep := 0; rep < 4; rep++ {
					for _, fast := range []bool{rep%2 == 1, rep%2 == 0} {
						backlogMulTable502 = fast
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						// Include native matrix inversions and verified local reconstruction of all rows.
						inv, e := protDecoder(g.k, use)
						if e != nil {
							t.Fatal(e)
						}
						rebuild := make([]byte, len(original))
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
										t.Fatal("exact original slice")
									}
									copy(rebuild[int64(k)*g.colLen()+off:], v[:n])
								}
							}
						}
						dt := time.Since(at)
						runtime.ReadMemStats(&b)
						if !bytes.Equal(rebuild, original) {
							t.Fatal("exact original pack")
						}
						if rep == 0 {
							path := filepath.Join(s.root, "tmp", "reference-reconstructed")
							if e = os.WriteFile(path, rebuild, 0600); e != nil {
								t.Fatal(e)
							}
							pi, rs, e := verifyPackFile(path)
							if e != nil || pi.id != info.id || len(rs) != len(entries) {
								t.Fatal("native pack verify", e)
							}
							os.Remove(path)
						}
						t.Logf("family=%s m=%d slice=%d rep=%d fast=%t pack=%d recover=%s alloc=%d", f.n, m, slice, rep, fast, len(original), dt, b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
