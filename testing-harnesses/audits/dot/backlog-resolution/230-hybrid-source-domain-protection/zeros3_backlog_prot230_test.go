package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func prot230Subsets(n, m int, fn func([]int)) {
	var walk func(int, []int)
	walk = func(from int, l []int) {
		fn(l)
		if len(l) >= m {
			return
		}
		for i := from; i < n; i++ {
			walk(i+1, append(append([]int(nil), l...), i))
		}
	}
	walk(1, nil)
}
func TestBacklogProt230SourceDomain(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_230_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	gz, e := os.ReadFile(filepath.Join(root, "ext94/exact-image-cache/a3.ext4.gz"))
	if e != nil {
		t.Fatal(e)
	}
	for _, mode := range []string{"text", "gzip"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(filepath.Join(dir, "store"))
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			b, e := s.newPackBuilderAs(tierHot, nil, 128, true)
			if e != nil {
				t.Fatal(e)
			}
			defer b.Abort()
			src := raw
			if mode == "gzip" {
				src = gz
			}
			for i := 0; i < 8<<20; i += 64 << 10 {
				q := src[i : i+(64<<10)]
				b.Add(sha256.Sum256(q), q)
			}
			path, _, e := b.Finish()
			if e != nil {
				t.Fatal(e)
			}
			info, _, e := verifyPackFile(path)
			if e != nil {
				t.Fatal(e)
			}
			f, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			fi, e := f.Stat()
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.New()
			if _, e = io.Copy(h, f); e != nil {
				t.Fatal(e)
			}
			want := h.Sum(nil)
			for _, shape := range []struct{ k, m int }{{4, 2}, {8, 2}, {4, 3}} {
				t.Run(fmt.Sprintf("%d+%d", shape.k, shape.m), func(t *testing.T) {
					g := protGeom{k: shape.k, m: shape.m, slice: 64 << 10, size: fi.Size()}
					domains := make([]string, g.k+g.m)
					files := make([]*os.File, len(domains))
					for j := range domains {
						domains[j] = filepath.Join(dir, fmt.Sprintf("%d-%d-d%d", g.k, g.m, j))
						if e = os.MkdirAll(domains[j], 0755); e != nil {
							t.Fatal(e)
						}
						files[j], e = os.Create(filepath.Join(domains[j], "column"))
						if e != nil {
							t.Fatal(e)
						}
					}
					var st protEncodeStats
					put := func(j int, off int64, q []byte) error { _, e := files[j].WriteAt(q, off); return e }
					sums, e := protEncode(f, info.id, g, &st, put, func(j int, off int64, q []byte) error { return put(g.k+j, off, q) })
					if e != nil {
						t.Fatal(e)
					}
					var descriptor []byte
					descriptor = append(descriptor, []byte("ZEROS3-F47-SOURCE-DOMAIN-REF")...)
					descriptor = append(descriptor, []byte(info.id)...)
					descriptor = binary.LittleEndian.AppendUint64(descriptor, uint64(g.size))
					descriptor = binary.LittleEndian.AppendUint32(descriptor, uint32(g.k))
					descriptor = binary.LittleEndian.AppendUint32(descriptor, uint32(g.m))
					descriptor = binary.LittleEndian.AppendUint64(descriptor, uint64(g.slice))
					for _, ss := range sums {
						descriptor = binary.LittleEndian.AppendUint32(descriptor, uint32(len(ss)))
						for _, sum := range ss {
							descriptor = append(descriptor, sum[:]...)
						}
					}
					descSHA := sha256.Sum256(descriptor)
					var externalFull, externalHybrid, localParity int64
					for j, o := range files {
						if e = o.Sync(); e != nil {
							t.Fatal(e)
						}
						if e = o.Close(); e != nil {
							t.Fatal(e)
						}
						desc := filepath.Join(domains[j], "descriptor")
						if e = os.WriteFile(desc, descriptor, 0600); e != nil {
							t.Fatal(e)
						}
						actual := allocatedBytes(filepath.Join(domains[j], "column")) + allocatedBytes(desc)
						externalFull += actual
						if j != 0 {
							externalHybrid += actual
						}
						if j >= g.k {
							localParity += actual
						}
					}
					// Reference only: reserve column 0 to the source pack's failure domain.
					// Delete this owned temporary external column to ensure reconstruction
					// cannot accidentally use it when the simulated source is absent.
					if e = os.RemoveAll(domains[0]); e != nil {
						t.Fatal(e)
					}
					t.Logf("pack=%d k=%d m=%d full_external=%d hybrid_external=%d parity_only_external=%d required_external=%d actual_external=%d", g.size, g.k, g.m, externalFull, externalHybrid, localParity, g.k+g.m-1, g.k+g.m-1)
					cases := 0
					verified := false
					// The source is absent in every case, and up to m-1 external domains
					// are omitted. Remaining files are the ONLY data source.
					prot230Subsets(g.k+g.m, g.m-1, func(lost []int) {
						cases++
						omit := map[int]bool{0: true}
						for _, j := range lost {
							omit[j] = true
						}
						use := []int{}
						cols := map[int][]byte{}
						for j := 1; j < g.k+g.m && len(use) < g.k; j++ {
							if omit[j] {
								continue
							}
							d, e := os.ReadFile(filepath.Join(domains[j], "descriptor"))
							if e != nil || sha256.Sum256(d) != descSHA {
								t.Fatal("descriptor proof", j, e)
							}
							p, e := os.ReadFile(filepath.Join(domains[j], "column"))
							if e != nil || int64(len(p)) != g.colBytes(j) {
								t.Fatal("column length", j, e)
							}
							for i, sum := range sums[j] {
								lo, hi := g.span(j, i)
								if sha256.Sum256(p[lo:hi]) != sum {
									t.Fatal("slice proof", j, i)
								}
							}
							c := make([]byte, g.colLen())
							copy(c, p)
							cols[j] = c
							use = append(use, j)
						}
						if len(use) != g.k {
							t.Fatal("insufficient remaining columns", lost)
						}
						inv, e := protDecoder(g.k, use)
						if e != nil {
							t.Fatal(e)
						}
						dst := sha256.New()
						var verifyFile *os.File
						if len(lost) == g.m-1 && !verified {
							verifyFile, e = os.Create(filepath.Join(dir, "rebuild"))
							if e != nil {
								t.Fatal(e)
							}
						}
						for j := 0; j < g.k; j++ {
							q := make([]byte, g.colLen())
							for u, i := range use {
								protMulAdd(q, cols[i], inv[j][u])
							}
							q = q[:g.colBytes(j)]
							for i, sum := range sums[j] {
								lo, hi := g.span(j, i)
								if sha256.Sum256(q[lo:hi]) != sum {
									t.Fatal("recovered slice proof", j, i)
								}
							}
							dst.Write(q)
							if verifyFile != nil {
								if _, e = verifyFile.Write(q); e != nil {
									t.Fatal(e)
								}
							}
						}
						if !bytes.Equal(dst.Sum(nil), want) {
							t.Fatal("recovered complete pack", lost)
						}
						if verifyFile != nil {
							p := verifyFile.Name()
							if e = verifyFile.Close(); e != nil {
								t.Fatal(e)
							}
							i, _, e := verifyPackFile(p)
							if e != nil || i.id != info.id {
								t.Fatal("native pack verification", e)
							}
							verified = true
							if e = os.Remove(p); e != nil {
								t.Fatal(e)
							}
						}
					})
					if !verified {
						t.Fatal("no native rebuilt pack verification")
					}
					t.Logf("k=%d m=%d source_absent_recovery_cases=%d all_exact=true", g.k, g.m, cases)
					for j := 1; j < len(domains); j++ {
						if e = os.RemoveAll(domains[j]); e != nil {
							t.Fatal(e)
						}
					}
				})
			}
		})
	}
}
