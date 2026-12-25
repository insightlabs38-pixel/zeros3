package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogVolumeAdmit428(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, family := range []struct{ name, path string }{
		{"Go-holdout", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"},
		{"ELF-holdout", "elf116-corpus/zstd-1.5.7.elf"},
		{"CLDR", "ingest84/corpus/real-cldr-crd-concat"}, {"DEX", "dex111-corpus/loop-20302.dex"}, {"ELF", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"},
	} {
		raw, e := os.ReadFile(filepath.Join(root, family.path))
		if e != nil {
			t.Fatal(e)
		}
		for _, mode := range []string{"periodic", "real", "mixed"} {
			t.Run(family.name+"/"+mode, func(t *testing.T) {
				length := min(len(raw)&^4095, 4<<20)
				data := bytes.Clone(raw[:length])
				if mode == "periodic" {
					for i := 0; i < len(data); i += 256 << 10 {
						n := min(256<<10, len(data)-i)
						copy(data[i:i+n], raw[:n])
					}
				}
				if mode == "mixed" {
					for i := 0; i < len(data); i += 256 << 10 {
						if i/(256<<10)%4 < 3 {
							n := min(256<<10, len(data)-i)
							copy(data[i:i+n], raw[:n])
						}
					}
				}
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				vr, e := s.VolumeImport(bytes.NewReader(data), int64(len(data)), VolumeGeometry{})
				if e != nil {
					t.Fatal(e)
				}
				for _, lane := range []string{"initial", "packed"} {
					if lane == "packed" {
						if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
							t.Fatal(e)
						}
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
						s, e = OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
					}
					r, e := s.VolumeOpenReader(vr.Volume, vr.Gen)
					if e != nil {
						t.Fatal(e)
					}
					p := make([]byte, len(data))
					n, e := r.ReadAt(p, 0)
					if e != nil || n != len(p) || !bytes.Equal(p, data) {
						t.Fatal("exact native volume", e, n)
					}
					rows, e := r.view.rows(0, r.root.geo.blocks(int64(len(data))))
					if e != nil {
						t.Fatal(e)
					}
					repeat, whole, packedRows := 0, 0, 0
					unique := map[[32]byte]bool{}
					repeats := 0
					for i, row := range rows {
						if row.kind == volData {
							if _, ok := s.packSnap().lookup(row.sum); ok {
								packedRows++
							}
						}
						if row.kind == volData && row.whole() {
							if unique[row.sum] {
								repeats++
							}
							unique[row.sum] = true
							whole++
							if i > 0 && rows[i-1].kind == volData && rows[i-1].sum == row.sum {
								repeat++
							}
						}
					}
					t.Logf("family=%s mode=%s lane=%s actual_rows=%d whole_rows=%d adjacent_whole_duplicates=%d packed_rows=%d whole_repeats=%d admitted=%t", family.name, mode, lane, len(rows), whole, repeat, packedRows, repeats, volumeRepeat428(rows))
					for rep := range 3 {
						for i := range 2 {
							candidate := (i+rep)%2 == 1
							var x, y runtime.MemStats
							runtime.ReadMemStats(&x)
							at := time.Now()
							for range 16 {
								if candidate {
									e = r.view.readBlocks428(p, 0, rows)
								} else {
									e = r.view.readBlocks(p, 0, rows)
								}
								if e != nil || !bytes.Equal(p, data) {
									t.Fatal("exact read", e)
								}
							}
							w := time.Since(at)
							runtime.ReadMemStats(&y)
							t.Logf("family=%s mode=%s lane=%s candidate=%t rep=%d wall=%s alloc=%d", family.name, mode, lane, candidate, rep, w, y.TotalAlloc-x.TotalAlloc)
						}
					}
					r.Close()
					if v, e := s.Verify(true); e != nil || !v.OK() {
						t.Fatal(e, v.Issues)
					}
				}
			})
		}
	}
}
