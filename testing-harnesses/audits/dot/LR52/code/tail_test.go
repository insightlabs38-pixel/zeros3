package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type lr52ExactReader struct {
	*bytes.Reader
	meta int
}

func (r lr52ExactReader) ReadAt(p []byte, off int64) (int, error) {
	if len(p) != 4 && len(p) != 8 && len(p) != r.meta {
		return 0, io.EOF
	}
	return r.Reader.ReadAt(p, off)
}
func TestLR52Tail(t *testing.T) {
	for _, p := range lr52Assets(t) {
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		control, e := repPQOpen(f, st.Size(), repPQLimits{})
		if e != nil {
			t.Fatal(e)
		}
		want, e := json.Marshal(control)
		if e != nil {
			t.Fatal(e)
		}
		for _, width := range []int64{256, 1024, 4096, 65536} {
			r := &lr52Reader{ReaderAt: f}
			got, e := repPQOpenTail(r, st.Size(), repPQLimits{}, width)
			if e != nil {
				t.Fatal(e)
			}
			g, e := json.Marshal(got)
			if e != nil || !bytes.Equal(g, want) {
				t.Fatalf("different footer %s %d", p, width)
			}
			t.Logf("tail %s size=%d meta=%d win=%d calls=%d bytes=%d excess=%d", filepath.Base(p), st.Size(), control.FooterLen, width, r.calls, r.n, r.n-int64(control.FooterLen+12))
		}
		f.Close()
	}
	data, e := os.ReadFile(filepath.Join(os.Getenv("LR52_ASSETS"), "dd_zstd.parquet"))
	if e != nil {
		t.Fatal(e)
	}
	f, e := repPQOpen(bytes.NewReader(data), int64(len(data)), repPQLimits{})
	if e != nil {
		t.Fatal(e)
	}
	r := lr52ExactReader{bytes.NewReader(data), f.FooterLen}
	if _, e := repPQOpenTail(r, int64(len(data)), repPQLimits{}, 65536); e != nil {
		t.Fatalf("fragmented fallback: %v", e)
	}
	if _, e := repPQOpenTail(r, int64(len(data)), repPQLimits{MaxFooter: 1}, 65536); !errors.Is(e, repPQErrLimit) {
		t.Fatalf("footer limit: %v", e)
	}
	copy(data[len(data)-4:], "PARE")
	if _, e := repPQOpenTail(bytes.NewReader(data), int64(len(data)), repPQLimits{}, 4096); !errors.Is(e, repPQErrUnsupported) {
		t.Fatalf("encrypted: %v", e)
	}
	copy(data[len(data)-4:], "HARD")
	if _, e := repPQOpenTail(bytes.NewReader(data), int64(len(data)), repPQLimits{}, 4096); !errors.Is(e, repPQErrCorrupt) {
		t.Fatalf("bad magic: %v", e)
	}
}
func BenchmarkLR52Tail(b *testing.B) {
	for _, n := range []string{"dd_zstd.parquet", "nyc-yellow-2024-02.parquet", "arrow-1024w-256rg-1idx-snappy.parquet"} {
		data, e := os.ReadFile(filepath.Join(os.Getenv("LR52_ASSETS"), n))
		if e != nil {
			b.Fatal(e)
		}
		for _, w := range []int64{0, 256, 1024, 4096, 65536} {
			b.Run(fmt.Sprintf("%s/suffix-%d", n, w), func(b *testing.B) {
				r := &lr52Reader{ReaderAt: bytes.NewReader(data)}
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if _, e := repPQOpenTail(r, int64(len(data)), repPQLimits{}, w); e != nil {
						b.Fatal(e)
					}
				}
				b.ReportMetric(float64(r.calls)/float64(b.N), "calls/op")
				b.ReportMetric(float64(r.n)/float64(b.N), "src-B/op")
			})
		}
	}
}
