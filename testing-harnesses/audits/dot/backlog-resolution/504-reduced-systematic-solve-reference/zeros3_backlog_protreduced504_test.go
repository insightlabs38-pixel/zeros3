package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Test-only exact reduced systematic solve. The full native inverse is the oracle.
func reduced504(k int, use []int) ([][]byte, error) {
	var known [protMaxData]int
	var missing, parity [protMaxParity]int
	for j := range k {
		known[j] = -1
	}
	d, p := 0, 0
	for i, r := range use {
		if r < k {
			known[r] = i
		} else {
			parity[p] = i
			p++
		}
	}
	for j := range k {
		if known[j] < 0 {
			missing[d] = j
			d++
		}
	}
	if p != d {
		return protDecoder(k, use)
	}
	// Augmented reduced matrix, stack only. Existing native GF arithmetic.
	var a [protMaxParity][2 * protMaxParity]byte
	for r := range d {
		for j := range d {
			a[r][j] = protCoef(k, use[parity[r]], missing[j])
		}
		a[r][d+r] = 1
	}
	for i := range d {
		pivot := i
		for pivot < d && a[pivot][i] == 0 {
			pivot++
		}
		if pivot == d {
			return protDecoder(k, use)
		}
		a[i], a[pivot] = a[pivot], a[i]
		f := protInv(a[i][i])
		for j := range 2 * d {
			a[i][j] = protMul(a[i][j], f)
		}
		for r := range d {
			if f := a[r][i]; r != i && f != 0 {
				for j := range 2 * d {
					a[r][j] ^= protMul(f, a[i][j])
				}
			}
		}
	}
	// Full output shape preserved; one contiguous allocation.
	flat := make([]byte, k*k)
	out := make([][]byte, k)
	for j := range k {
		out[j] = flat[j*k : (j+1)*k : (j+1)*k]
		if known[j] >= 0 {
			out[j][known[j]] = 1
		}
	}
	for i := range d {
		row := out[missing[i]]
		for r := range d {
			row[parity[r]] = a[i][d+r]
		}
		for j := range k {
			if known[j] >= 0 {
				var v byte
				for r := range d {
					v ^= protMul(a[i][d+r], protCoef(k, use[parity[r]], j))
				}
				row[known[j]] = v
			}
		}
	}
	return out, nil
}

func TestBacklogProtReduced504(t *testing.T) {
	var cases int
	for k := 1; k <= protMaxData; k++ {
		use := make([]int, 0, k)
		var visit func(int)
		visit = func(start int) {
			if len(use) == k {
				ref, e := protDecoder(k, use)
				got, f := reduced504(k, use)
				if (e == nil) != (f == nil) {
					t.Fatal("result disagreement", k, use, e, f)
				}
				if e == nil {
					for j := range k {
						if !bytes.Equal(ref[j], got[j]) {
							t.Fatal("exact matrix", k, use, j)
						}
					}
				}
				cases++
				return
			}
			for i := start; i <= k+protMaxParity-(k-len(use)); i++ {
				use = append(use, i)
				visit(i + 1)
				use = use[:len(use)-1]
			}
		}
		visit(0)
	}
	t.Logf("all_sorted_native_patterns=%d", cases)
	if cases != 20348 {
		t.Fatal("case count")
	}
	// Timings of direct matrix construction, and of verified whole native pack reconstruction.
	for _, k := range []int{4, 8, 16} {
		for _, d := range []int{1, 2, 4} {
			if d > k {
				continue
			}
			use := make([]int, k)
			for j := range k - d {
				use[j] = j
			}
			for j := range d {
				use[k-d+j] = k + j
			}
			for rep := 0; rep < 4; rep++ {
				for _, fast := range []bool{rep%2 == 1, rep%2 == 0} {
					f := protDecoder
					if fast {
						f = reduced504
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					var digest byte
					for i := 0; i < 2000; i++ {
						got, e := f(k, use)
						if e != nil {
							t.Fatal(e)
						}
						digest ^= got[(i+1)%k][i%k]
					}
					dt := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("matrix k=%d d=%d rep=%d fast=%t wall=%s alloc=%d digest=%d", k, d, rep, fast, dt, b.TotalAlloc-a.TotalAlloc, digest)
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
		for _, k := range []int{8, 16} {
			for _, m := range []int{2, 4} {
				for _, slice := range []int64{4096, 65536} {
					g := protGeom{k: k, m: m, slice: slice, size: int64(len(original))}
					if !g.valid() {
						t.Fatal("geometry")
					}
					cols := make([][]byte, k+m)
					for j := range cols {
						cols[j] = make([]byte, g.colBytes(j))
					}
					var stats protEncodeStats
					proof, e := protEncode(bytes.NewReader(original), info.id, g, &stats,
						func(j int, off int64, b []byte) error { copy(cols[j][off:], b); return nil },
						func(i int, off int64, b []byte) error { copy(cols[k+i][off:], b); return nil })
					if e != nil {
						t.Fatal(e)
					}
					for rep := 0; rep < 3; rep++ {
						for _, fast := range []bool{rep%2 == 1, rep%2 == 0} {
							decode := protDecoder
							if fast {
								decode = reduced504
							}
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							at := time.Now()
							rebuild := make([]byte, len(original))
							use := make([]int, k)
							for j := range k - m {
								use[j] = j
							}
							for j := range m {
								use[k-m+j] = k + j
							}
							for off := int64(0); off < g.colLen(); off += slice {
								hi := min(g.colLen(), off+slice)
								inv, e := decode(k, use)
								if e != nil {
									t.Fatal(e)
								}
								for j := range k {
									if off >= g.colBytes(j) {
										continue
									}
									n := min(hi, g.colBytes(j)) - off
									var v []byte
									if j < k-m {
										v = cols[j][off : off+n]
									} else {
										v = make([]byte, hi-off)
										for i, c := range use {
											if off < int64(len(cols[c])) {
												protMulAdd(v, cols[c][off:min(hi, int64(len(cols[c])))], inv[j][i])
											}
										}
										v = v[:n]
									}
									if sha256.Sum256(v) != proof[j][off/slice] {
										t.Fatal("native slice receipt")
									}
									copy(rebuild[int64(j)*g.colLen()+off:], v)
								}
							}
							dt := time.Since(at)
							runtime.ReadMemStats(&b)
							if !bytes.Equal(rebuild, original) {
								t.Fatal("exact original native pack")
							}
							if rep == 0 {
								path := filepath.Join(s.root, "tmp", "reference-reconstructed")
								if e = os.WriteFile(path, rebuild, 0600); e != nil {
									t.Fatal(e)
								}
								pi, rs, e := verifyPackFile(path)
								if e != nil || pi.id != info.id || len(rs) != len(entries) {
									t.Fatal("verified pack", e)
								}
								if e = os.Remove(path); e != nil {
									t.Fatal(e)
								}
							}
							t.Logf("pack family=%s k=%d m=%d slice=%d rep=%d fast=%t pack=%d wall=%s alloc=%d", f.n, k, m, slice, rep, fast, len(original), dt, b.TotalAlloc-a.TotalAlloc)
						}
					}
				}
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
