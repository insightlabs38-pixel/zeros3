package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

var ma465Files = []string{
	"parquetz3/pa_snappy_v2.parquet", "parquetz3/pa_snappy_v1.parquet",
	"parquetz3/pa_none_plain.parquet", "parquetz3/pa_zstd_v1.parquet",
	"parquetz3/pa_lz4_raw.parquet", "semcas/nullable_plain.parquet", "semcas/nullable_snappy.parquet",
}

func ma465Build(t testing.TB, path string) (b, raw []byte, rec *repPQRecipe, get repPQGetter, lim repPQLimits) {
	t.Helper()
	lib, name := filepath.Split(path)
	var err error
	b, err = os.ReadFile(filepath.Join("testing-harnesses/z3", lib, "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	lim = repStructuredParquetLimits()
	lim.Hard = true
	comps := map[repPQID][]byte{}
	raw, _, _, err = repPQEncode(bytes.NewReader(b), int64(len(b)), repPQOptions{Limits: lim, Target: 32 << 10},
		func(_ string, id repPQID, p []byte) error { comps[id] = bytes.Clone(p); return nil })
	if err != nil {
		t.Fatal(err)
	}
	get = func(id repPQID) ([]byte, error) {
		p, ok := comps[id]
		if !ok {
			return nil, fmt.Errorf("unexpected missing component %x", id)
		}
		return p, nil
	}
	rec, err = repPQParseRecipe(raw, lim)
	if err != nil {
		t.Fatal(err)
	}
	return
}

func ma465Prepare(t testing.TB, path string) ([]byte, []byte, repPQGetter, repPQLimits, []*repPQpageJob) {
	t.Helper()
	b, raw, rec, get, lim := ma465Build(t, path)
	d := repPQnewDecoder(rec, get, lim, false)
	var jobs []*repPQpageJob
	for i := range rec.Segs {
		k := rec.Segs[i].Kind
		if k != repPQSegData && k != repPQSegDict {
			continue
		}
		x, err := d.pagePrep(i)
		if err != nil {
			t.Fatal(err)
		}
		x.levels = bytes.Clone(x.levels)
		x.values = bytes.Clone(x.values)
		jobs = append(jobs, x)
	}
	if len(jobs) == 0 {
		t.Fatal("no stored producer replay pages")
	}
	return b, raw, get, lim, jobs
}

func TestMA465ParquetFinish(t *testing.T) {
	for _, path := range ma465Files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			orig, recipe, get, lim, jobs := ma465Prepare(t, path)
			cp := repPQNewCompressor(repPQCodecNone, lim)
			v2, plainWithLevels, compressedV1 := 0, 0, 0
			for _, p := range jobs {
				if p.s.Page.Type == repPQPageDataV2 {
					v2++
				} else if p.rec.ID == repPQCompNone && len(p.levels) != 0 {
					plainWithLevels++
				} else if p.rec.ID != repPQCompNone {
					compressedV1++
				}
				got, e := repPQpageFinish(cp, p)
				if e != nil || !bytes.Equal(got, orig[p.s.Off:p.s.Off+p.s.Total]) {
					t.Fatalf("original page %d+%d: %v", p.s.Off, p.s.Total, e)
				}
			}
			for _, workers := range []string{"1", "4"} {
				t.Setenv("ZEROS3_PQ_WORKERS", workers)
				var out bytes.Buffer
				e := repPQDecode(&out, recipe, get, lim)
				if e != nil || !bytes.Equal(out.Bytes(), orig) {
					t.Fatalf("whole exact: %v", e)
				}
				for _, p := range jobs {
					a := max(0, p.s.Off-2)
					n := min(int64(len(orig))-a, 4096)
					out.Reset()
					_, e = repPQDecodeRange(&out, recipe, get, a, n, lim)
					if e != nil || !bytes.Equal(out.Bytes(), orig[a:a+n]) {
						t.Fatalf("range %d+%d: %v", a, n, e)
					}
				}
			}
			t.Logf("pages=%d v2=%d plain_v1_with_levels=%d comp_v1=%d", len(jobs), v2, plainWithLevels, compressedV1)
		})
	}
}

func BenchmarkMA465ParquetFinish(b *testing.B) {
	for _, path := range ma465Files {
		b.Run(filepath.Base(path), func(b *testing.B) {
			data, raw, get, lim, jobs := ma465Prepare(b, path)
			b.Run("page-finish", func(b *testing.B) {
				cp := repPQNewCompressor(repPQCodecNone, lim)
				for b.Loop() {
					for _, p := range jobs {
						if _, e := repPQpageFinish(cp, p); e != nil {
							b.Fatal(e)
						}
					}
				}
			})
			b.Run("native-whole", func(b *testing.B) {
				b.Setenv("ZEROS3_PQ_WORKERS", "1")
				b.SetBytes(int64(len(data)))
				for b.Loop() {
					if e := repPQDecode(io.Discard, raw, get, lim); e != nil {
						b.Fatal(e)
					}
				}
			})
		})
	}
}
