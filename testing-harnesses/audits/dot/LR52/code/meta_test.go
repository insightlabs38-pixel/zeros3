package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type lr52Reader struct {
	io.ReaderAt
	calls, n int64
}

func (r *lr52Reader) ReadAt(p []byte, off int64) (int, error) {
	r.calls++
	n, e := r.ReaderAt.ReadAt(p, off)
	r.n += int64(n)
	return n, e
}
func lr52Assets(t testing.TB) []string {
	t.Helper()
	fs, e := filepath.Glob(filepath.Join(os.Getenv("LR52_ASSETS"), "*.parquet"))
	if e != nil || len(fs) < 18 {
		t.Fatalf("fixture inventory %d %v", len(fs), e)
	}
	return fs
}
func lr52SpanProof(t testing.TB, f *repPQFile) ([32]byte, int, int) {
	t.Helper()
	spans, e := f.Spans()
	if e != nil {
		t.Fatal(e)
	}
	var end int64
	b := make([]byte, 0, len(spans)*17)
	gaps := 0
	for _, s := range spans {
		if s.Off != end || s.Len <= 0 || s.Len > f.Size-s.Off {
			t.Fatalf("span %+v after %d", s, end)
		}
		end += s.Len
		if s.Kind == repPQSpanGap {
			gaps++
		}
		b = append(b, byte(s.Kind))
		b = binary.LittleEndian.AppendUint64(b, uint64(s.Off))
		b = binary.LittleEndian.AppendUint64(b, uint64(s.Len))
		if s.Chunk != nil {
			b = binary.LittleEndian.AppendUint32(b, uint32(s.Chunk.Col))
			b = binary.LittleEndian.AppendUint32(b, uint32(s.Chunk.RG))
		}
	}
	if end != f.Size {
		t.Fatalf("coverage %d of %d", end, f.Size)
	}
	return sha256.Sum256(b), len(spans), gaps
}
func TestLR52Native(t *testing.T) {
	for _, p := range lr52Assets(t) {
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		r := &lr52Reader{ReaderAt: f}
		meta, e := repPQOpen(r, st.Size(), repPQLimits{})
		f.Close()
		if e != nil {
			t.Fatalf("%s: %v", p, e)
		}
		b, e := json.Marshal(meta)
		if e != nil {
			t.Fatal(e)
		}
		sh, sc, gaps := lr52SpanProof(t, meta)
		var indexed, chunks, encoded int
		for _, rg := range meta.RowGroups {
			for _, c := range rg.Chunks {
				chunks++
				if c.OffIdx[0] >= 0 {
					indexed++
				}
				encoded += len(c.Encodings)
			}
		}
		t.Logf("native %s size=%d footer=%d rows=%d cols=%d groups=%d chunks=%d encs=%d indexed=%d spans=%d gaps=%d meta=%x spansha=%x calls=%d bytes=%d", filepath.Base(p), st.Size(), meta.FooterLen, meta.NumRows, len(meta.Columns), len(meta.RowGroups), chunks, encoded, indexed, sc, gaps, sha256.Sum256(b), sh, r.calls, r.n)
	}
}
func TestLR52Ordering(t *testing.T) {
	f := repPQFile{Size: 28, FooterOff: 24, RowGroups: []repPQRowGroup{
		{Chunks: []repPQChunk{{Start: 16, End: 20, TotalComp: 4, Col: 8}, {Start: 4, End: 16, TotalComp: 12, Col: 3}}},
		{Chunks: []repPQChunk{{Start: 16, End: 16, TotalComp: 0, Col: 1}}},
	}}
	h, n, gaps := lr52SpanProof(t, &f)
	slices.Reverse(f.RowGroups[0].Chunks)
	hh, nn, gg := lr52SpanProof(t, &f)
	if h != hh || n != nn || gaps != gg || gaps != 1 {
		t.Fatal("unsorted or zero-width chunk differs")
	}
	c := &f.RowGroups[0].Chunks[1]
	c.Start--
	c.TotalComp++
	if _, e := f.Spans(); e == nil {
		t.Fatal("overlapping nonzero chunks accepted")
	}
}
func BenchmarkLR52(b *testing.B) {
	names := []string{"dd_zstd.parquet", "pa_rg500.parquet", "nyc-yellow-2024-02.parquet", "arrow-24w-4096rg-1idx-snappy.parquet",
		"arrow-1024w-256rg-0idx-snappy.parquet", "arrow-1024w-256rg-1idx-snappy.parquet"}
	for _, n := range names {
		data, e := os.ReadFile(filepath.Join(os.Getenv("LR52_ASSETS"), n))
		if e != nil {
			b.Fatal(e)
		}
		r := &lr52Reader{ReaderAt: bytes.NewReader(data)}
		f, e := repPQOpen(r, int64(len(data)), repPQLimits{})
		if e != nil {
			b.Fatal(e)
		}
		b.Run(n+"/open", func(b *testing.B) {
			r.calls, r.n = 0, 0
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, e := repPQOpen(r, int64(len(data)), repPQLimits{}); e != nil {
					b.Fatal(e)
				}
			}
			b.ReportMetric(float64(r.calls)/float64(b.N), "calls/op")
			b.ReportMetric(float64(r.n)/float64(b.N), "src-B/op")
		})
		b.Run(n+"/spans", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, e := f.Spans(); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
