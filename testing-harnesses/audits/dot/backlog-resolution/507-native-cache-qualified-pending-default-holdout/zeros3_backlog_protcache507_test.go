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

func TestBacklogProtCache507(t *testing.T) {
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
		for _, k := range []int{4, 8, 16} {
			for _, slice := range []int64{4096, 65536} {
				func() {
					g := protGeom{k: k, m: 2, slice: slice, size: int64(len(original))}
					if !g.valid() {
						t.Fatal("geometry")
					}
					fcols, e := os.CreateTemp(filepath.Join(s.root, "tmp"), "local-reference-columns-")
					if e != nil {
						t.Fatal(e)
					}
					defer os.Remove(fcols.Name())
					defer fcols.Close()
					offsets := make([]int64, g.k+g.m)
					for j := 1; j < len(offsets); j++ {
						offsets[j] = offsets[j-1] + g.colBytes(j-1)
					}
					var stats protEncodeStats
					proof, e := protEncode(bytes.NewReader(original), info.id, g, &stats,
						func(j int, off int64, b []byte) error { _, e := fcols.WriteAt(b, offsets[j]+off); return e },
						func(i int, off int64, b []byte) error { _, e := fcols.WriteAt(b, offsets[k+i]+off); return e })
					if e != nil {
						t.Fatal(e)
					}
					if e = fcols.Sync(); e != nil {
						t.Fatal(e)
					}
					avail := make([][]protSource, k+g.m)
					for j := range avail {
						avail[j] = []protSource{{fcols, offsets[j]}}
					}
					need := make([]int, k)
					for j := range need {
						need[j] = j
					}
					for _, pattern := range []string{"stable", "alternating"} {
						var referenceRead int64 = -1
						modes := []string{"stock", "candidate"}
						for rep := 0; rep < 4; rep++ {
							for i := range modes {
								mode := modes[(rep+i)%len(modes)]
								r := &protReader{g: g, id: info.id, src: make([][]protSource, len(avail)), sums: proof}
								runtime.GC()
								var a, b runtime.MemStats
								runtime.ReadMemStats(&a)
								at := time.Now()
								rebuild := make([]byte, len(original))
								rows := g.slices(0)
								for row := range rows {
									copy(r.src, avail)
									j := 0
									if pattern == "alternating" {
										j = row % 2
									}
									// Independently selected ordinary recovery input set, no file is modified.
									r.src[j] = nil
									var got map[int][]byte
									var e error
									if mode == "stock" {
										got, e = r.legacy507Row(row, need)
									} else {
										got, e = r.row(row, need)
									}
									if e != nil {
										t.Fatal(e)
									}
									for j, data := range got {
										lo, _ := g.span(j, row)
										copy(rebuild[int64(j)*g.colLen()+lo:], data)
									}
								}
								dt := time.Since(at)
								runtime.ReadMemStats(&b)
								if !bytes.Equal(rebuild, original) {
									t.Fatal("exact native original pack")
								}
								if r.bad != 0 {
									t.Fatal("unexpected refused slice", r.bad)
								}
								if referenceRead < 0 {
									referenceRead = r.read
								}
								if referenceRead != r.read {
									t.Fatal("physical source choice differs", referenceRead, r.read)
								}
								if rep == 0 {
									path := filepath.Join(s.root, "tmp", "reference-reconstructed")
									if e = os.WriteFile(path, rebuild, 0600); e != nil {
										t.Fatal(e)
									}
									pi, ent, e := verifyPackFile(path)
									if e != nil || pi.id != info.id || len(ent) != len(entries) {
										t.Fatal("native full verification", e)
									}
									if e = os.Remove(path); e != nil {
										t.Fatal(e)
									}
								}
								t.Logf("family=%s k=%d slice=%d pattern=%s rep=%d mode=%s rows=%d pack=%d read=%d wall=%s alloc=%d ", f.n, k, slice, pattern, rep, mode, rows, len(original), r.read, dt, b.TotalAlloc-a.TotalAlloc)
							}
						}
					}
				}()
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}

func TestBacklogProtCache507ExactBasis(t *testing.T) {
	for _, k := range []int{4, 8, 16} {
		r := &protReader{g: protGeom{k: k, m: 2}}
		var previous [][]byte
		for i := 0; i < 8; i++ {
			use := make([]int, 0, k)
			omit := (i / 2) % 2
			for j := 0; j < k; j++ {
				if j != omit {
					use = append(use, j)
				}
			}
			use = append(use, k)
			a, e := r.decode(use)
			if e != nil {
				t.Fatal(e)
			}
			b, e := protDecoder(k, use)
			if e != nil {
				t.Fatal(e)
			}
			for j := range k {
				if !bytes.Equal(a[j], b[j]) {
					t.Fatal("exact ordered inverse", i, j)
				}
			}
			if i%2 == 1 && &a[0][0] != &previous[0][0] {
				t.Fatal("unchanged exact basis not reused")
			}
			if i > 0 && i%2 == 0 && &a[0][0] == &previous[0][0] {
				t.Fatal("changed basis reused")
			}
			previous = a
		}
	}
}
