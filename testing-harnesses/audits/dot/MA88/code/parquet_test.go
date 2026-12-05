package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

type ma88Reader struct {
	io.ReaderAt
	n, calls int64
}

func (r *ma88Reader) ReadAt(p []byte, o int64) (int, error) {
	r.calls++
	n, e := r.ReaderAt.ReadAt(p, o)
	r.n += int64(n)
	return n, e
}
func ma88Asset(t testing.TB, n string) []byte {
	t.Helper()
	d, e := os.ReadFile(filepath.Join(os.Getenv("MA88_ASSETS"), n))
	if e != nil {
		t.Fatal(e)
	}
	return d
}
func ma88Page(t testing.TB, n string, codec int) (sect []byte, want int64, found bool) {
	t.Helper()
	input := bytes.NewReader(ma88Asset(t, n))
	m, e := repPQOpen(input, input.Size(), repPQLimits{})
	if e != nil {
		t.Fatal(e)
	}
	for ri := range m.RowGroups {
		for ci := range m.RowGroups[ri].Chunks {
			c := &m.RowGroups[ri].Chunks[ci]
			if c.Codec != codec {
				continue
			}
			e = m.Pages(input, c, func(p *repPQPage, h []byte) error {
				if len(sect) > 0 {
					return nil
				}
				size := int64(p.Uncomp)
				off := 0
				if p.Type == repPQPageDataV2 {
					if !p.IsComp {
						return nil
					}
					off = int(p.DefLen + p.RepLen)
					size -= int64(off)
				}
				data, e := repPQReadPayload(input, p)
				if e != nil {
					return e
				}
				if off > len(data) || size < 1 {
					return nil
				}
				sect = data[off:]
				want = size
				found = true
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			if found {
				return
			}
		}
	}
	return
}
func TestMA88LZ4Cold(t *testing.T) {
	p, w, ok := ma88Page(t, "pa_lz4_raw.parquet", repPQCodecLZ4Raw)
	if !ok {
		t.Fatal("LZ4 page missing")
	}
	c := repPQNewCompressor(repPQCodecLZ4Raw, repPQLimits{Hard: true})
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	before := hcBrotliz3_theDict.Load() != nil
	out, rec, e := c.Analyze(p, w)
	if e != nil {
		t.Fatal(e)
	}
	got, e := c.Replay(rec, out)
	if e != nil || !bytes.Equal(got, p) {
		t.Fatal("LZ4 bytes differ", e)
	}
	runtime.ReadMemStats(&b)
	t.Logf("lz4 cold before=%v after=%v code=%d plain=%d encoded=%d alloc=%d hash=%x", before, hcBrotliz3_theDict.Load() != nil, rec.ID, w, len(p), b.TotalAlloc-a.TotalAlloc, sha256.Sum256(got))
}
func ma88Native(t testing.TB, data []byte, opts repPQOptions) ([]byte, repPQStats, repPQGetter, *ma88Reader, error) {
	t.Helper()
	r := &ma88Reader{ReaderAt: bytes.NewReader(data)}
	members := map[repPQID][]byte{}
	recipe, _, stats, e := repPQEncode(r, int64(len(data)), opts, func(class string, id repPQID, p []byte) error {
		if sha256.Sum256(p) != id {
			return errors.New("member digest mismatch")
		}
		if old, ok := members[id]; ok && !bytes.Equal(old, p) {
			return errors.New("member identity collision")
		}
		members[id] = bytes.Clone(p)
		return nil
	})
	return recipe, stats, func(id repPQID) ([]byte, error) {
		b, ok := members[id]
		if !ok {
			return nil, io.EOF
		}
		return b, nil
	}, r, e
}
func TestMA88Native(t *testing.T) {
	for _, n := range []string{"dd_none.parquet", "dd_snappy.parquet", "dd_zstd.parquet", "pa_rg500.parquet", "pa_snappy_v2.parquet", "pa_zstd_v1.parquet", "pa_lz4_raw.parquet", "pa_brotli_q6.parquet", "pa_brotli_q11.parquet", "pa_nested.parquet", "arrow-24w-4096rg-1idx-snappy.parquet"} {
		t.Run(n, func(t *testing.T) {
			src := ma88Asset(t, n)
			rec, st, get, read, e := ma88Native(t, src, repPQOptions{Limits: repPQLimits{Hard: true}})
			if e != nil {
				if errors.Is(e, repPQErrUnsupported) && n == "pa_brotli_q11.parquet" {
					t.Log("native unsupported q11")
					return
				}
				t.Fatal(e)
			}
			var all bytes.Buffer
			if e = repPQDecode(&all, rec, get, repPQLimits{Hard: true}); e != nil || !bytes.Equal(all.Bytes(), src) {
				t.Fatal("whole decode differs", e)
			}
			h := sha256.New()
			for _, q := range [][2]int{{0, 1}, {4, 4096}, {len(src) / 2, 1536}, {len(src) - 49, 49}} {
				var out bytes.Buffer
				s, e := repPQDecodeRange(&out, rec, get, int64(q[0]), int64(q[1]), repPQLimits{Hard: true})
				if e != nil || !bytes.Equal(out.Bytes(), src[q[0]:q[0]+q[1]]) {
					t.Fatal("range differs", q, e)
				}
				fmt.Fprintf(h, "%x %+v;", sha256.Sum256(out.Bytes()), s)
			}
			a, e := json.Marshal(st)
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("native %s rec=%x stats=%x ranges=%x pages=%d logical=%d opaque=%d calls=%d bytes=%d", n, sha256.Sum256(rec), sha256.Sum256(a), h.Sum(nil), st.Pages, st.LogicalChunks, st.OpaqueChunks, read.calls, read.n)
		})
	}
}
func BenchmarkMA88(b *testing.B) {
	for _, row := range []struct {
		name  string
		codec int
	}{{"dd_zstd.parquet", repPQCodecZstd}, {"pa_zstd_v1.parquet", repPQCodecZstd}, {"pa_lz4_raw.parquet", repPQCodecLZ4Raw}, {"pa_snappy_v2.parquet", repPQCodecSnappy}} {
		p, w, ok := ma88Page(b, row.name, row.codec)
		if !ok {
			b.Fatal("page missing", row.name)
		}
		c := repPQNewCompressor(row.codec, repPQLimits{Hard: true})
		out, r, e := c.Analyze(p, w)
		if e != nil {
			b.Fatal(e)
		}
		b.Run(row.name+"/page-analyze", func(b *testing.B) {
			b.ReportAllocs()
			b.ReportMetric(float64(len(p)), "compressed-B")
			for i := 0; i < b.N; i++ {
				if _, _, e := c.Analyze(p, w); e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(row.name+"/page-replay", func(b *testing.B) {
			b.ReportAllocs()
			b.ReportMetric(float64(w), "plain-B")
			for i := 0; i < b.N; i++ {
				d, e := c.Replay(r, out)
				if e != nil || !bytes.Equal(d, p) {
					b.Fatal(e)
				}
			}
		})
		if row.codec == repPQCodecZstd {
			src := ma88Asset(b, row.name)
			b.Run(row.name+"/encode", func(b *testing.B) {
				b.ReportAllocs()
				var n, calls int64
				for i := 0; i < b.N; i++ {
					_, _, _, r, e := ma88Native(b, src, repPQOptions{Limits: repPQLimits{Hard: true}})
					if e != nil {
						b.Fatal(e)
					}
					n += r.n
					calls += r.calls
				}
				b.ReportMetric(float64(n)/float64(b.N), "src-B/op")
				b.ReportMetric(float64(calls)/float64(b.N), "calls/op")
			})
		}
	}
	a := bytes.Repeat([]byte("abcdefghij"), 8192)
	z := bytes.Clone(a)
	b.Run("layout-compare/equal", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if !repPQsameBytes(a, z) {
				b.Fatal("equal")
			}
		}
	})
	z[len(z)-1] ^= 1
	b.Run("layout-compare/last-byte", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if repPQsameBytes(a, z) {
				b.Fatal("not equal")
			}
		}
	})
}
