package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func ma88NYC(t testing.TB, n string) []byte {
	t.Helper()
	p, e := os.ReadFile(filepath.Join(os.Getenv("MA88_NYC"), n))
	if e != nil {
		t.Fatal(e)
	}
	return p
}
func TestMA88NYC(t *testing.T) {
	for _, kind := range []string{"small", "large"} {
		n := "nyc-yellow-zstd-" + kind + ".parquet"
		data := ma88NYC(t, n)
		recipe, st, get, r, e := ma88Native(t, data, repPQOptions{Limits: repPQLimits{Hard: true}})
		if e != nil {
			t.Fatal(e)
		}
		var whole bytes.Buffer
		if e = repPQDecode(&whole, recipe, get, repPQLimits{Hard: true}); e != nil || !bytes.Equal(whole.Bytes(), data) {
			t.Fatalf("NYC %s exact %v", kind, e)
		}
		h := sha256.New()
		for _, off := range []int64{0, 4, 4096, int64(len(data) / 2), int64(len(data) - 4096)} {
			var got bytes.Buffer
			if _, e := repPQDecodeRange(&got, recipe, get, off, 4096, repPQLimits{Hard: true}); e != nil || !bytes.Equal(got.Bytes(), data[off:off+4096]) {
				t.Fatalf("NYC range %d: %v", off, e)
			}
			io.Copy(h, &got)
		}
		t.Logf("nyc %s source=%x recipe=%x queries=%x logical=%d opaque=%d pages=%d calls=%d bytes=%d", kind, sha256.Sum256(data), sha256.Sum256(recipe), h.Sum(nil), st.LogicalChunks, st.OpaqueChunks, st.Pages, r.calls, r.n)
	}
}
func BenchmarkMA88NYC(b *testing.B) {
	for _, kind := range []string{"small", "large"} {
		data := ma88NYC(b, "nyc-yellow-zstd-"+kind+".parquet")
		b.Run(kind, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			var calls, n int64
			for i := 0; i < b.N; i++ {
				_, _, _, r, e := ma88Native(b, data, repPQOptions{Limits: repPQLimits{Hard: true}})
				if e != nil {
					b.Fatal(e)
				}
				calls += r.calls
				n += r.n
			}
			b.ReportMetric(float64(calls)/float64(b.N), "calls/op")
			b.ReportMetric(float64(n)/float64(b.N), "src-B/op")
		})
	}
}
