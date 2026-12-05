package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type ma90Read struct {
	io.ReaderAt
	calls, bytes int64
	occurs       int
}

func (r *ma90Read) ReadAt(p []byte, o int64) (int, error) {
	r.calls++
	n, e := r.ReaderAt.ReadAt(p, o)
	r.bytes += int64(n)
	return n, e
}
func ma90Input(t testing.TB, name string) []byte {
	t.Helper()
	folder := os.Getenv("MA90_ASSETS")
	if strings.Contains(name, "-long-header-") {
		folder = os.Getenv("MA91_LONG")
	}
	if strings.Contains(name, "-delta-") {
		folder = os.Getenv("MA90_DELTA")
	}
	b, e := os.ReadFile(filepath.Join(folder, name))
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func ma90Encode(t testing.TB, data []byte, option repPQOptions) (
	[]byte, repPQSizes, repPQStats, map[repPQID][]byte, [32]byte, *ma90Read, error,
) {
	t.Helper()
	read := &ma90Read{ReaderAt: bytes.NewReader(data)}
	seen := make(map[repPQID][]byte)
	out := sha256.New()
	var buf [binary.MaxVarintLen64]byte
	size := func(n int) {
		k := binary.PutUvarint(buf[:], uint64(n))
		out.Write(buf[:k])
	}
	rec, s, st, e := repPQEncode(read, int64(len(data)), option, func(class string, id repPQID, p []byte) error {
		read.occurs++
		if sha256.Sum256(p) != id {
			return errors.New("emitted bytes do not match identity")
		}
		size(len(class))
		out.Write([]byte(class))
		size(len(p))
		out.Write(id[:])
		if old, ok := seen[id]; ok {
			if !bytes.Equal(old, p) {
				return errors.New("stored identity changed")
			}
		} else {
			seen[id] = bytes.Clone(p)
		}
		return nil
	})
	var fingerprint [32]byte
	copy(fingerprint[:], out.Sum(nil))
	return rec, s, st, seen, fingerprint, read, e
}
func TestMA91Exact(t *testing.T) {
	cases := []struct {
		name   string
		mode   repPQCutMode
		target int
		force  bool
	}{
		{"dd_none.parquet", repPQCutContent, 0, false},
		{"pa_snappy_v2.parquet", repPQCutContent, 0, false},
		{"pa_lz4_raw.parquet", repPQCutContent, 0, false},
		{"pa_zstd_v1.parquet", repPQCutContent, 0, false},
		{"pa_nested.parquet", repPQCutContent, 0, false},
		{"pa_rg500.parquet", repPQCutPage, 0, false},
		{"pa_snappy_v2.parquet", repPQCutRecord, 0, false},
		{"dd_snappy.parquet", repPQCutFixed, 0, false},
		{"pa_rg500.parquet", repPQCutFixed, 0, true},
		{"archive-delta-snappy.parquet", repPQCutContent, 2048, false},
		{"archive-delta-snappy.parquet", repPQCutPage, 2048, false},
		{"go-delta-none.parquet", repPQCutFixed, 0, true},
		{"arrow-256w-256rg-1idx-snappy.parquet", repPQCutContent, 0, false},
		{"arrow-1024w-256rg-1idx-snappy.parquet", repPQCutContent, 0, false},
		{"go-long-header-none.parquet", repPQCutContent, 0, false},
		{"go-long-header-snappy.parquet", repPQCutContent, 0, false},
	}
	for _, x := range cases {
		t.Run(fmt.Sprintf("%s-%d-%v", x.name, x.mode, x.force), func(t *testing.T) {
			b := ma90Input(t, x.name)
			o := repPQOptions{Cut: x.mode, FixedCount: 257, Target: x.target, NoPredict: x.force,
				ColumnClasses: true, Limits: repPQLimits{Hard: true}}
			recipe, sz, stats, seen, trace, r, e := ma90Encode(t, b, o)
			if e != nil {
				t.Fatal(e)
			}
			get := func(id repPQID) ([]byte, error) {
				p, ok := seen[id]
				if !ok {
					return nil, io.EOF
				}
				return p, nil
			}
			var out bytes.Buffer
			if e = repPQDecode(&out, recipe, get, repPQLimits{Hard: true}); e != nil || !bytes.Equal(b, out.Bytes()) {
				t.Fatal("full native output differs", e)
			}
			qh := sha256.New()
			for _, off := range []int64{0, 4, int64(len(b) / 2), int64(len(b) - 4096)} {
				out.Reset()
				n := min(4096, int64(len(b))-off)
				st, e := repPQDecodeRange(&out, recipe, get, off, n, repPQLimits{Hard: true})
				if e != nil || !bytes.Equal(b[off:off+n], out.Bytes()) {
					t.Fatal("native range differs", off, e)
				}
				fmt.Fprintf(qh, "%x %+v;", sha256.Sum256(out.Bytes()), st)
			}
			blob, e := json.Marshal([]any{sz, stats})
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("native %s cut=%d predictOff=%v wire=%x counts=%x emits=%x reads=%x opaque=%d logical=%d occurrences=%d unique=%d calls=%d bytes=%d",
				x.name, x.mode, x.force, sha256.Sum256(recipe), sha256.Sum256(blob), trace, qh.Sum(nil),
				stats.OpaqueChunks, stats.LogicalChunks, r.occurs, len(seen), r.calls, r.bytes)
		})
	}
}
func TestMA91SinkFailure(t *testing.T) {
	b := ma90Input(t, "pa_snappy_v2.parquet")
	for _, m := range []repPQCutMode{repPQCutContent, repPQCutFixed, repPQCutPage, repPQCutRecord} {
		trace := sha256.New()
		failed := errors.New("stopped local sink")
		nth := 0
		wire, _, _, e := repPQEncode(bytes.NewReader(b), int64(len(b)), repPQOptions{Cut: m, FixedCount: 17, Limits: repPQLimits{Hard: true}},
			func(class string, id repPQID, p []byte) error {
				nth++
				trace.Write([]byte(class))
				trace.Write(id[:])
				if nth == 17 {
					return failed
				}
				return nil
			})
		if !errors.Is(e, failed) || wire != nil || nth != 17 {
			t.Fatal("continued after writer", m, nth, e)
		}
		t.Logf("sink cut=%d nth=%d trace=%x", m, nth, trace.Sum(nil))
	}
}

type ma90LateFooter struct {
	*bytes.Reader
	at    int64
	width int
}

func (r ma90LateFooter) ReadAt(p []byte, off int64) (int, error) {
	if off == r.at && len(p) == r.width {
		return 0, io.EOF
	}
	return r.Reader.ReadAt(p, off)
}
func TestMA91LateFooter(t *testing.T) {
	b := ma90Input(t, "arrow-256w-256rg-1idx-snappy.parquet")
	rd := bytes.NewReader(b)
	f, e := repPQOpen(rd, int64(len(b)), repPQLimits{})
	if e != nil {
		t.Fatal(e)
	}
	r := ma90LateFooter{rd, f.FooterOff, f.FooterLen + 8}
	raw, _, _, e := repPQEncode(r, int64(len(b)), repPQOptions{}, func(string, repPQID, []byte) error { return nil })
	if os.Getenv("MA90_SNAPSHOT") == "yes" {
		if e != nil || len(raw) == 0 {
			t.Fatal("snapshot experiment unexpectedly failed", e)
		}
		t.Log("late footer ReadAt omitted by experimental snapshot")
		return
	}
	if !errors.Is(e, io.ErrUnexpectedEOF) || len(raw) != 0 {
		t.Fatal("late original read failure not returned", e)
	}
	t.Log("late footer ReadAt absence propagates and no artifact returned")
}
func BenchmarkMA91Native(b *testing.B) {
	for _, x := range []struct {
		name string
		mode repPQCutMode
	}{
		{"dd_none.parquet", repPQCutContent}, {"pa_snappy_v2.parquet", repPQCutContent},
		{"archive-delta-snappy.parquet", repPQCutFixed}, {"archive-delta-snappy.parquet", repPQCutPage},
		{"arrow-256w-256rg-1idx-snappy.parquet", repPQCutContent}, {"arrow-1024w-256rg-1idx-snappy.parquet", repPQCutContent},
	} {
		body := ma90Input(b, x.name)
		b.Run(fmt.Sprintf("%s/cut%d", x.name, x.mode), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(body)))
			var calls, n, emit int64
			for i := 0; i < b.N; i++ {
				read := &ma90Read{ReaderAt: bytes.NewReader(body)}
				r, _, _, e := repPQEncode(read, int64(len(body)), repPQOptions{Cut: x.mode, FixedCount: 257, Limits: repPQLimits{Hard: true}},
					func(string, repPQID, []byte) error { emit++; return nil })
				if e != nil || len(r) == 0 {
					b.Fatal(e)
				}
				calls += read.calls
				n += read.bytes
			}
			b.ReportMetric(float64(calls)/float64(b.N), "source-calls/op")
			b.ReportMetric(float64(n)/float64(b.N), "source-B/op")
			b.ReportMetric(float64(emit)/float64(b.N), "emits/op")
		})
	}
}
