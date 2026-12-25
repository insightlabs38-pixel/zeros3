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

func TestBacklogProtCache510(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct {
		n     string
		paths []string
	}{
		{"CLDR-large", []string{"ingest84/corpus/real-cldr-crd-concat"}},
		{"mixed-large", []string{"elf116-corpus/rg-14.1.1.elf", "dex111-corpus/loop-20302.dex", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"}},
	} {
		var raw []byte
		for _, path := range f.paths {
			b, e := os.ReadFile(filepath.Join(root, path))
			if e != nil {
				t.Fatal(e)
			}
			raw = append(raw, b...)
		}
		if len(raw) < 16<<20 {
			t.Fatal("large holdout source too small")
		}
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		p, e := s.newPackBuilder(tierHot, nil, 64)
		if e != nil {
			t.Fatal(e)
		}
		for off := 0; off+65536 <= len(raw) && off < 16<<20; off += 65536 {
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
		for _, k := range []int{16} {
			for _, slice := range []int64{protDefaultSlice} {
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
						for rep := 0; rep < 6; rep++ {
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
