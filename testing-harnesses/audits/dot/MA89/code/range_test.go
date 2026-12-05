package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func ma89Asset(t testing.TB, n string) []byte {
	if n == "nyc-yellow-zstd-small.parquet" || n == "nyc-yellow-zstd-large.parquet" {
		p, e := os.ReadFile(filepath.Join(os.Getenv("MA88_NYC"), n))
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	return ma88Asset(t, n)
}
func TestMA89Exact(t *testing.T) {
	for _, n := range []string{"dd_none.parquet", "dd_snappy.parquet", "dd_zstd.parquet", "pa_rg500.parquet", "pa_snappy_v2.parquet", "pa_zstd_v1.parquet", "pa_lz4_raw.parquet", "pa_brotli_q6.parquet", "pa_brotli_q11.parquet", "pa_nested.parquet", "nyc-yellow-zstd-small.parquet", "nyc-yellow-zstd-large.parquet"} {
		t.Run(n, func(t *testing.T) {
			src := ma89Asset(t, n)
			wire, _, get, _, e := ma88Native(t, src, repPQOptions{Limits: repPQLimits{Hard: true}})
			if e != nil {
				if n == "pa_brotli_q11.parquet" && errors.Is(e, repPQErrUnsupported) {
					t.Log("unchanged q11 CDC fallback")
					return
				}
				t.Fatal(e)
			}
			rec, e := repPQParseRecipe(wire, repPQLimits{Hard: true})
			if e != nil {
				t.Fatal(e)
			}
			for _, workers := range []string{"1", "4"} {
				t.Setenv("ZEROS3_PQ_WORKERS", workers)
				h := sha256.New()
				seq := uint64(7)
				tests := [][2]int{{0, len(src)}, {0, 4}, {len(src) - 8, 8}, {len(src) - 32, 32}}
				for j := 0; j < 24; j++ {
					seq = seq*0xed5ad4bb + 99
					at := int(seq % uint64(len(src)))
					tests = append(tests, [2]int{at, min(1+j*j, len(src)-at)})
				}
				for _, q := range tests {
					var out bytes.Buffer
					st, e := repPQdecodeRange(&out, rec, get, int64(q[0]), int64(q[1]), repPQLimits{Hard: true})
					if e != nil || !bytes.Equal(out.Bytes(), src[q[0]:q[0]+q[1]]) {
						t.Fatal(n, workers, q, e)
					}
					fmt.Fprintf(h, "%x %+v;", sha256.Sum256(out.Bytes()), st)
				}
				t.Logf("exact %s workers=%s cells=%d digest=%x", n, workers, len(tests), h.Sum(nil))
			}
		})
	}
}

type ma89Short struct{ calls int }

func (w *ma89Short) Write(p []byte) (int, error) { w.calls++; return len(p) / 2, nil }

type ma89Closed struct{}

func (ma89Closed) Write(p []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestMA89Writer(t *testing.T) {
	src := ma89Asset(t, "pa_lz4_raw.parquet")
	raw, _, get, _, e := ma88Native(t, src, repPQOptions{Limits: repPQLimits{Hard: true}})
	if e != nil {
		t.Fatal(e)
	}
	rec, e := repPQParseRecipe(raw, repPQLimits{Hard: true})
	if e != nil {
		t.Fatal(e)
	}
	for _, workers := range []string{"1", "4"} {
		t.Setenv("ZEROS3_PQ_WORKERS", workers)
		for _, kind := range []uint8{repPQSegFrame, repPQSegData} {
			for _, s := range rec.Segs {
				if s.Kind != kind || s.Total < 4 {
					continue
				}
				if kind == repPQSegData && s.Comp < repPQcompHard {
					continue
				}
				w := &ma89Short{}
				_, e := repPQdecodeRange(w, rec, get, s.Off, min(32, s.Total), repPQLimits{Hard: true})
				t.Logf("short kind=%d workers=%s calls=%d err=%v", kind, workers, w.calls, e)
				if os.Getenv("MA89_STRICT") == "yes" && (!errors.Is(e, io.ErrShortWrite) || w.calls != 1) {
					t.Fatal("did not stop on first short write", e)
				}
				break
			}
		}
	}
	calls := 0
	w := &ma89Short{}
	st, e := repPQdecodeRange(w, rec, func(id repPQID) ([]byte, error) { calls++; return get(id) }, int64(len(src)/2), 0, repPQLimits{Hard: true})
	t.Logf("empty range reads=%d writes=%d stats=%+v", calls, w.calls, st)
	if os.Getenv("MA89_STRICT") == "yes" && (e != nil || w.calls != 0 || calls != 0) {
		t.Fatal("empty range touched writer or source", e)
	}
}
func TestMA89EarlierWriterError(t *testing.T) {
	p, w, ok := ma88Page(t, "pa_lz4_raw.parquet", repPQCodecLZ4Raw)
	if !ok {
		t.Fatal("fixture")
	}
	cp := repPQNewCompressor(repPQCodecLZ4Raw, repPQLimits{Hard: true})
	values, c, e := cp.Analyze(p, w)
	if e != nil {
		t.Fatal(e)
	}
	if c.ID < repPQcompHard {
		t.Fatal("expected hard codec")
	}
	t.Setenv("ZEROS3_PQ_WORKERS", "4")
	id := repPQID(sha256.Sum256(values))
	failed := repPQID(sha256.Sum256([]byte("controlled later read error")))
	later := errors.New("later input unavailable")
	hdr := []byte{4, 5, 3}
	s := repPQSeg{Kind: repPQSegDict, Total: int64(len(p) + len(hdr)), Comp: c.ID,
		Page: &repPQPage{Type: repPQPageDict, Comp: int32(len(p))}, Hdr: hdr, DictExplicit: true}
	s2 := s
	s2.Off = s.Total
	s2.Member = 1
	rec := &repPQRecipe{Size: 2 * s.Total, Segs: []repPQSeg{s, s2}, Cols: []repPQColRec{{}}, Digests: []repPQID{id, failed}}
	if repPQcompNeedsMember(c.ID) {
		sid := repPQID(sha256.Sum256(c.LZ4))
		rec.Digests = append(rec.Digests, sid)
		rec.Segs[0].CompMember = 2
		rec.Segs[1].CompMember = 2
	}
	get := func(k repPQID) ([]byte, error) {
		if k == id {
			return values, nil
		}
		if k == failed {
			return nil, later
		}
		return c.LZ4, nil
	}
	_, e = repPQdecodeRange(ma89Closed{}, rec, get, 0, rec.Size, repPQLimits{Hard: true})
	t.Logf("older writer vs subsequent source: %v", e)
	if os.Getenv("MA89_STRICT") == "yes" && !errors.Is(e, io.ErrClosedPipe) {
		t.Fatalf("lost earlier sink failure: %v", e)
	}
}
func BenchmarkMA89(b *testing.B) {
	for _, n := range []string{"dd_none.parquet", "pa_snappy_v2.parquet", "pa_zstd_v1.parquet", "pa_lz4_raw.parquet", "pa_brotli_q6.parquet", "nyc-yellow-zstd-small.parquet", "nyc-yellow-zstd-large.parquet"} {
		data := ma89Asset(b, n)
		raw, _, get, _, e := ma88Native(b, data, repPQOptions{Limits: repPQLimits{Hard: true}})
		if e != nil {
			b.Fatal(e)
		}
		rec, e := repPQParseRecipe(raw, repPQLimits{Hard: true})
		if e != nil {
			b.Fatal(e)
		}
		for _, l := range []struct {
			n        string
			off, len int64
		}{
			{"whole", 0, int64(len(data))},
			{"small", int64(len(data) / 3), 4096},
		} {
			b.Run(n+"/"+l.n, func(b *testing.B) {
				b.ReportAllocs()
				var bytes, calls int64
				for i := 0; i < b.N; i++ {
					q, e := repPQdecodeRange(io.Discard, rec, get, l.off, l.len, repPQLimits{Hard: true})
					if e != nil {
						b.Fatal(e)
					}
					bytes += q.Bytes
					calls += int64(q.Components)
				}
				b.ReportMetric(float64(bytes)/float64(b.N), "source-B/op")
				b.ReportMetric(float64(calls)/float64(b.N), "source-calls/op")
			})
		}
	}
}
