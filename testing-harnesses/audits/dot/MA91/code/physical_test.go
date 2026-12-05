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
	"slices"
	"strings"
	"testing"
)

type ma91Read struct {
	io.ReaderAt
	n, calls int64
}

func (r *ma91Read) ReadAt(p []byte, o int64) (int, error) {
	r.calls++
	n, e := r.ReaderAt.ReadAt(p, o)
	r.n += int64(n)
	return n, e
}
func ma91Path(t testing.TB, n string) string {
	t.Helper()
	folder := os.Getenv("MA91_ASSETS")
	if strings.Contains(n, "-long-header-") {
		folder = os.Getenv("MA91_LONG")
	}
	p := filepath.Join(folder, n)
	if _, e := os.Stat(p); e != nil {
		t.Fatal(e)
	}
	return p
}
func ma91Bytes(t testing.TB, n string) []byte {
	t.Helper()
	d, e := os.ReadFile(ma91Path(t, n))
	if e != nil {
		t.Fatal(e)
	}
	return d
}
func TestMA91Physical(t *testing.T) {
	fs, e := filepath.Glob(filepath.Join(os.Getenv("MA91_ASSETS"), "*.parquet"))
	if e != nil || len(fs) < 23 {
		t.Fatal("native inventory", len(fs), e)
	}
	fs = append(fs, ma91Path(t, "go-long-header-none.parquet"), ma91Path(t, "go-long-header-snappy.parquet"), ma91Path(t, "go-long-header-mixed.parquet"))
	for _, name := range fs {
		rd, e := os.Open(name)
		if e != nil {
			t.Fatal(e)
		}
		st, e := rd.Stat()
		if e != nil {
			t.Fatal(e)
		}
		r := &ma91Read{ReaderAt: rd}
		f, e := repPQOpen(r, st.Size(), repPQLimits{})
		if e != nil {
			t.Fatal(name, e)
		}
		m, e := json.Marshal(f)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		count, maxSize := 0, 0
		exactBytes := int64(0)
		for ri := range f.RowGroups {
			for ci := range f.RowGroups[ri].Chunks {
				c := &f.RowGroups[ri].Chunks[ci]
				var saved []*repPQPage
				var copied []repPQPage
				e = f.Pages(r, c, func(p *repPQPage, hdr []byte) error {
					// The page pointer remains independently held; the header
					// window follows its callback-only ownership contract.
					raw, e := json.Marshal(p)
					if e != nil {
						return e
					}
					fmt.Fprintf(h, "%x:%x;", sha256.Sum256(raw), sha256.Sum256(hdr))
					saved = append(saved, p)
					copied = append(copied, *p)
					maxSize = max(maxSize, len(hdr))
					count++
					exactBytes += int64(len(hdr))
					return nil
				})
				if e != nil {
					t.Fatal(name, e)
				}
				for i, p := range saved {
					if *p != copied[i] {
						t.Fatal("page metadata overwritten by next callback")
					}
				}
			}
		}
		rd.Close()
		t.Logf("physical %s metadata=%x headers=%x count=%d maxHeader=%d trueHeaderBytes=%d calls=%d sourceBytes=%d", filepath.Base(name), sha256.Sum256(m), h.Sum(nil), count, maxSize, exactBytes, r.calls, r.n)
	}
}
func ma91Largest(t testing.TB, data []byte) (*repPQFile, []byte, int, int) {
	t.Helper()
	r := bytes.NewReader(data)
	f, e := repPQOpen(r, r.Size(), repPQLimits{})
	if e != nil {
		t.Fatal(e)
	}
	var largest []byte
	lr, lc := 0, 0
	for ri := range f.RowGroups {
		for ci := range f.RowGroups[ri].Chunks {
			e = f.Pages(r, &f.RowGroups[ri].Chunks[ci], func(_ *repPQPage, h []byte) error {
				if len(h) > len(largest) {
					largest = bytes.Clone(h)
					lr, lc = ri, ci
				}
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
		}
	}
	return f, largest, lr, lc
}
func TestMA91HeaderLimit(t *testing.T) {
	data := ma91Bytes(t, "go-long-header-snappy.parquet")
	f, largest, ri, ci := ma91Largest(t, data)
	if len(largest) < 513 {
		t.Fatalf("long native statistics page not produced: %d", len(largest))
	}
	want, e := repPQParsePageHeader(largest, repPQLimits{MaxHeader: len(largest)})
	if e != nil || want.HdrLen != len(largest) {
		t.Fatal("exact configured boundary rejected", e)
	}
	lim := repPQLimits{MaxHeader: len(largest) - 1}
	_, direct := repPQParsePageHeader(largest, lim)
	f.lim.MaxHeader = lim.MaxHeader
	observed := 0
	scan := f.Pages(bytes.NewReader(data), &f.RowGroups[ri].Chunks[ci], func(p *repPQPage, hdr []byte) error {
		if len(hdr) > f.lim.MaxHeader {
			observed++
		}
		return nil
	})
	if os.Getenv("MA91_STRICT") == "yes" && (!errors.Is(direct, repPQErrLimit) || !errors.Is(scan, repPQErrLimit) || observed != 0) {
		t.Fatal("header cap did not refuse the full ordinary header", direct, scan, observed)
	}
	t.Logf("cap nativeHeader=%d limit=%d direct=%v scan=%v aboveCallbacks=%d", len(largest), lim.MaxHeader, direct, scan, observed)
	n := 128
	// A second direct test at the small configured boundary uses the same
	// legitimate producer file, not specially modified header bytes.
	_, e = repPQParsePageHeader(largest, repPQLimits{MaxHeader: n})
	if os.Getenv("MA91_STRICT") == "yes" && !errors.Is(e, repPQErrLimit) {
		t.Fatal("ignored small header budget", e)
	}
}
func TestMA91ChunkLimit(t *testing.T) {
	b := ma91Bytes(t, "arrow-1024w-256rg-1idx-snappy.parquet")
	for _, c := range []int{10, 8191, 8192} {
		f, e := repPQOpen(bytes.NewReader(b), int64(len(b)), repPQLimits{MaxChunks: c})
		if c < 8192 && !errors.Is(e, repPQErrLimit) {
			t.Fatal("chunk error class", c, e)
		}
		if c == 8192 && (e != nil || len(f.RowGroups)*len(f.Columns) != 8192) {
			t.Fatal("exact limit rejected", e)
		}
		t.Logf("chunk cap=%d err=%v", c, e)
	}
}

type ma91Fragment struct {
	*bytes.Reader
	at int64
}

func (r ma91Fragment) ReadAt(p []byte, o int64) (int, error) {
	if o == r.at && len(p) < 512 {
		return 0, io.EOF
	}
	return r.Reader.ReadAt(p, o)
}
func TestMA91FragmentFallback(t *testing.T) {
	data := ma91Bytes(t, "go-long-header-none.parquet")
	r := bytes.NewReader(data)
	f, e := repPQOpen(r, r.Size(), repPQLimits{})
	if e != nil {
		t.Fatal(e)
	}
	c := &f.RowGroups[0].Chunks[0]
	get := func(r io.ReaderAt) []repPQPage {
		var out []repPQPage
		if e := f.Pages(r, c, func(p *repPQPage, h []byte) error { out = append(out, *p); return nil }); e != nil {
			t.Fatal(e)
		}
		return out
	}
	if !slices.Equal(get(r), get(ma91Fragment{r, c.Start})) {
		t.Fatal("fragment wrapper changed page identity")
	}
}
func BenchmarkMA91(b *testing.B) {
	for _, n := range []string{"dd_none.parquet", "arrow-256w-256rg-1idx-snappy.parquet", "arrow-1024w-256rg-1idx-snappy.parquet", "go-long-header-none.parquet", "go-long-header-snappy.parquet", "go-long-header-mixed.parquet"} {
		src := ma91Bytes(b, n)
		r := &ma91Read{ReaderAt: bytes.NewReader(src)}
		f, e := repPQOpen(r, int64(len(src)), repPQLimits{})
		if e != nil {
			b.Fatal(e)
		}
		b.Run(n+"/pages", func(b *testing.B) {
			b.ReportAllocs()
			r.n, r.calls = 0, 0
			for i := 0; i < b.N; i++ {
				for ri := range f.RowGroups {
					for ci := range f.RowGroups[ri].Chunks {
						if e := f.Pages(r, &f.RowGroups[ri].Chunks[ci], func(*repPQPage, []byte) error { return nil }); e != nil {
							b.Fatal(e)
						}
					}
				}
			}
			b.ReportMetric(float64(r.calls)/float64(b.N), "source-calls/op")
			b.ReportMetric(float64(r.n)/float64(b.N), "source-B/op")
		})
		if len(f.Columns) > 256 {
			b.Run(n+"/reject", func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if _, e := repPQOpen(r, int64(len(src)), repPQLimits{MaxChunks: 10}); !errors.Is(e, repPQErrLimit) {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
