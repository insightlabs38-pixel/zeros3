package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"testing"
)

func equalNativeSpans3640(t *testing.T, f *repPQFile) {
	t.Helper()
	a, e := f.stockSpans3640()
	b, g := f.Spans()
	if fmt.Sprint(e) != fmt.Sprint(g) || !reflect.DeepEqual(a, b) {
		t.Fatalf("different stock/native spans %d %d errors %v %v", len(a), len(b), e, g)
	}
	for i := range a {
		if a[i].Chunk != b[i].Chunk {
			t.Fatal("native metadata pointer changed")
		}
	}
}
func TestBacklogNativeParquetOrderedSpans3640(t *testing.T) {
	for _, m := range []string{"/tmp/zs-resume/studies/3639/out/producers.json", "/tmp/zs-resume/studies/3640/out/holdouts.json", "/tmp/zs-resume/studies/3640/out/medium.json"} {
		b, e := os.ReadFile(m)
		if e != nil {
			t.Fatal(e)
		}
		var rows []struct {
			Name, Path, SHA                   string
			Physical, Footer, Rowgroups, Cols int
		}
		if e = json.Unmarshal(b, &rows); e != nil {
			t.Fatal(e)
		}
		for _, p := range rows {
			t.Run(p.Name, func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				raw, e := os.ReadFile(p.Path)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(raw)) != p.SHA {
					t.Fatal("actual source mismatch")
				}
				f, e := repPQOpen(bytes.NewReader(raw), int64(len(raw)), repStructuredParquetLimits())
				native := e == nil
				if !native {
					t.Logf("stock native metadata limit unchanged: %v; generic valid footer span reference only", e)
					f, e = repPQOpen(bytes.NewReader(raw), int64(len(raw)), repPQLimits{})
				}
				must(e)
				if len(f.RowGroups) != p.Rowgroups || len(f.Columns) != p.Cols {
					t.Fatal("actual external geometry mismatch")
				}
				equalNativeSpans3640(t, f)
				sp, e := f.Spans()
				must(e)
				var pos int64
				for _, s := range sp {
					if s.Off != pos || s.Len <= 0 {
						t.Fatal("physical spans not exact")
					}
					pos += s.Len
				}
				if pos != int64(len(raw)) {
					t.Fatal("physical span coverage")
				}
				stockAllocs := testing.AllocsPerRun(5, func() { _, e := f.stockSpans3640(); must(e) })
				candidateAllocs := testing.AllocsPerRun(5, func() { _, e := f.Spans(); must(e) })
				t.Logf("actual footer=%d physical=%d spans=%d stock allocations %.0f new %.0f", p.Footer, p.Physical, len(sp), stockAllocs, candidateAllocs)
				if candidateAllocs > stockAllocs {
					t.Fatal("allocation regression")
				}
				if p.Cols == 3 && native {
					s, e := OpenStore(t.TempDir())
					must(e)
					defer s.Close()
					builder := s.newRepBuilder(int64(len(raw)), nil, nil)
					defer builder.close()
					rep, e := builder.encodeStructured(bytes.NewReader(raw), int64(len(raw)), repKindParquet)
					if p.Name == "gzip.parquet" {
						if repPQCodecs(repPQCodecGzip, false) || !errors.Is(e, repPQErrUnsupported) {
							t.Fatal("exact incumbent GZIP structured refusal mismatch", e)
						}
						s.setRepMode(repModePrefer)
						must(s.CreateBucket("gzip-physical"))
						func() {
							defer s.beginOp()()
							ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
							must(e)
							_, e = s.commitIngested("gzip-physical", "source.parquet", ing, "application/octet-stream", nil, putCondition{})
							must(e)
						}()
						_, sm, e := s.headServed("gzip-physical", "source.parquet")
						must(e)
						got, e := s.readServedRange(sm, 0, int64(len(raw)))
						must(e)
						if !bytes.Equal(got, raw) {
							t.Fatal("actual public fallback exact bytes")
						}
						t.Log("actual Gzip physical span and ordinary native lossless fallback exact; structured codec not supported by incumbent")
					} else {
						must(e)
						id, e := builder.finishRep(rep)
						must(e)
						must(builder.flush())
						must(builder.proof(id, int64(len(raw)), sha256.Sum256(raw)))
						call, e := builder.env.open(id)
						must(e)
						for _, off := range []int64{0, int64(len(raw) / 2), int64(len(raw) - 4096)} {
							var out bytes.Buffer
							_, e = repSCParquetRangeTo(call, &out, off, 4096)
							must(e)
							if !bytes.Equal(out.Bytes(), raw[off:off+4096]) {
								t.Fatal("actual native range differs")
							}
						}
						t.Logf("actual producer exact source full and three narrow native reads, recipe %d", len(rep.Recipe))
					}
				}
				r := rand.New(rand.NewSource(3640))
				r.Shuffle(len(f.RowGroups), func(i, j int) { f.RowGroups[i], f.RowGroups[j] = f.RowGroups[j], f.RowGroups[i] })
				for i := range f.RowGroups {
					g := &f.RowGroups[i]
					r.Shuffle(len(g.Chunks), func(i, j int) { g.Chunks[i], g.Chunks[j] = g.Chunks[j], g.Chunks[i] })
				}
				equalNativeSpans3640(t, f)
			})
		}
	}
}
func TestBacklogNativeParquetSpanBoundaries3640(t *testing.T) {
	r := rand.New(rand.NewSource(3640))
	for i := 0; i < 4096; i++ {
		f := &repPQFile{Size: 256, FooterOff: 224}
		for g := 0; g < r.Intn(6)+1; g++ {
			rg := repPQRowGroup{}
			for c := 0; c < r.Intn(12); c++ {
				start := int64(r.Intn(240) - 5)
				n := int64(r.Intn(16))
				rg.Chunks = append(rg.Chunks, repPQChunk{Start: start, End: start + n, TotalComp: n})
			}
			f.RowGroups = append(f.RowGroups, rg)
		}
		equalNativeSpans3640(t, f)
	}
}
