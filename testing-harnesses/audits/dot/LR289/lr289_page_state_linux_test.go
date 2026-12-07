package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"hash/maphash"
	"os"
	"path/filepath"
	"testing"
	"unsafe"
)

func TestLR289NativePageDescriptors(t *testing.T) {
	har, gi, paths := os.Getenv("MA492_DATA"), os.Getenv("MA522_DATA"), os.Getenv("MA550_DATA")
	if har == "" || gi == "" || paths == "" {
		t.Fatal("pinned input corpora required")
	}
	for _, f := range []string{
		filepath.Join(gi, "gisette-dict-1024-snappy-v2.parquet"),
		filepath.Join(gi, "gisette-dict-256-snappy-v1.parquet"),
		filepath.Join(gi, "gisette-dict-256-none-v2.parquet"),
		filepath.Join(paths, "go-src-paths-duckdb.parquet"),
		filepath.Join(paths, "curl-paths-arrow.parquet"),
		filepath.Join(har, "har-16-zstd.parquet"),
		filepath.Join(har, "har-128-zstd.parquet"),
		filepath.Join(har, "har-128-uncompressed.parquet"),
	} {
		t.Run(filepath.Base(f), func(t *testing.T) {
			data, e := os.ReadFile(f)
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("native", data)
			root, _, e := l.s.repConstructAt(l.man("native"), nil, nil, 0, true)
			mustOK(t, e)
			got, e := seekRead(t, l.s, root, 0, int64(len(data)))
			mustOK(t, e)
			if !bytes.Equal(got, data) {
				t.Fatal("native whole replay differs")
			}
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindParquet {
				t.Fatalf("unexpected genuine native representation: %d", c.Rep.Kind)
			}
			r, e := repSCparquetReadRecipe(c)
			mustOK(t, e)
			if r.borrowedMembers == nil {
				t.Fatal("canonical admitted representation required")
			}
			type hit struct {
				hdr []byte
				p   *repPQPage
			}
			var byRaw = map[string]*repPQPage{}
			// A stricter projected read shape preserves the entire int32 domain of
			// each field; equivalent projections need not have equal raw headers.
			type pageRead struct{ kind, packed, values, encoding int32 }
			byReplay := map[pageRead]bool{}
			observed := map[*repPQPage]bool{}
			seq := make([]hit, 0, len(r.Segs))
			sum := sha256.New()
			for _, s := range r.Segs {
				if s.Page == nil {
					continue
				}
				p := s.Page
				h, e := repPQParsePageHeader(s.Hdr, repStructuredParquetLimits())
				mustOK(t, e)
				if *h != *p {
					t.Fatal("independent exact header parse differs")
				}
				old := byRaw[string(s.Hdr)]
				if old != nil && *old != *p {
					t.Fatal("exact raw key gave unequal page")
				}
				byRaw[string(s.Hdr)] = p
				byReplay[pageRead{p.Type, p.Comp, p.NumValues, p.Enc}] = true
				observed[p] = true
				seq = append(seq, hit{s.Hdr, p})
				fmt.Fprintf(sum, "%d/%d:", s.Off, len(s.Hdr))
				sum.Write(s.Hdr)
			}
			if len(seq) == 0 {
				t.Fatal("not a page-bearing native recipe")
			}
			t.Logf("LR289 file=%s input=%x root=%x geometry=%x wireB=%d pages=%d columns=%d exactRaw=%d exactReplay=%d oldObjects=%d rawPageB=%d projectedB=%d", filepath.Base(f), sha256.Sum256(data), root.Rep, sum.Sum(nil), len(c.Rep.Recipe), len(seq), len(r.Cols), len(byRaw), len(byReplay), len(observed), unsafe.Sizeof(repPQPage{}), unsafe.Sizeof(pageRead{}))
			for _, k := range []int{8, 32, 128} {
				for trial := range 8 {
					h := maphash.MakeSeed()
					slots := make([]hit, k)
					misses := 0
					for _, s := range seq {
						i := maphash.Bytes(h, s.hdr) & uint64(k-1)
						a := slots[i]
						if a.p != nil && bytes.Equal(a.hdr, s.hdr) {
							if *a.p != *s.p {
								t.Fatal("exact confirmation changed descriptor")
							}
							continue
						}
						slots[i] = s
						misses++
					}
					t.Logf("LR289 model=%s slots=%d trial=%d misses=%d tableB=%d", filepath.Base(f), k, trial, misses, k*int(unsafe.Sizeof(hit{})))
				}
			}
		})
	}
}
