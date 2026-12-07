package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func TestMA303ListPartsWire(t *testing.T) {
	rng := rand.New(rand.NewSource(303))
	fun := []func(http.ResponseWriter, string, string, string, int, int, listPartsPage){stockListPartsPage303, writeListPartsPage}
	for i := 0; i < 900; i++ {
		q := listPartsPage{truncated: i%2 == 0, nextPartNumberMarker: i}
		for j := 0; j < i%137; j++ {
			x := genRandomBytes(int64(i*137+j), j%140)
			q.parts = append(q.parts, &multipartPart{partNumber: j + 1, size: rng.Int63(), etag: string(x), uploadedAt: time.Date(1+i*37%9999, time.Month(1+i%12), 1+j%28, i%24, j%60, 0, 872912345, time.FixedZone("T", 3600))})
		}
		special := []string{"plain", "/a&<ᚠ>\"\t\n\r", "bad\xff\x00hello", "emoji 🪺"}
		a, b := httptest.NewRecorder(), httptest.NewRecorder()
		for arm, r := range []*httptest.ResponseRecorder{a, b} {
			fun[arm](r, "bp", special[i%4], special[(i+1)%4], i-800, i%1001, q)
		}
		if a.Code != b.Code || a.Header().Get("Content-Type") != b.Header().Get("Content-Type") || !bytes.Equal(a.Body.Bytes(), b.Body.Bytes()) {
			t.Fatalf("case %d wire differs: %q versus %q", i, a.Body.Bytes()[:min(300, a.Body.Len())], b.Body.Bytes()[:min(300, b.Body.Len())])
		}
	}
}

func TestMA303ListPartsPaired(t *testing.T) {
	for _, n := range []int{0, 1, 12, 100, 1000} {
		q := listPartsPage{truncated: n == 1000, nextPartNumberMarker: n}
		for j := 0; j < n; j++ {
			q.parts = append(q.parts, &multipartPart{partNumber: j + 1, size: 1 << 23, etag: "211af53a28870900d3db403a16002e35", uploadedAt: time.Unix(1986139401+int64(j), 231870000)})
		}
		stock, next := httptest.NewRecorder(), httptest.NewRecorder()
		stockListPartsPage303(stock, "b", "/x-f<&😀>", "abc", 0, 1000, q)
		writeListPartsPage(next, "b", "/x-f<&😀>", "abc", 0, 1000, q)
		if !bytes.Equal(stock.Body.Bytes(), next.Body.Bytes()) {
			t.Fatal(n)
		}
		f := []func(http.ResponseWriter, string, string, string, int, int, listPartsPage){stockListPartsPage303, writeListPartsPage, stockListPartsPage303, reservedListPartsPage303}
		count := max(18, 2800/max(n, 1))
		for round := 0; round < 7; round++ {
			for j := 0; j < 4; j++ {
				arm := (j + round) % 4
				w := &ma303Discard{header: make(http.Header)}
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				at := time.Now()
				for k := 0; k < count; k++ {
					f[arm](w, "b", "/x-f<&😀>", "abc", 0, 1000, q)
				}
				elapsed := time.Since(at)
				runtime.ReadMemStats(&after)
				if w.bytes != count*stock.Body.Len() {
					t.Fatal(n, w.bytes, stock.Body.Len())
				}
				fmt.Printf("MA303 %d %d %d %d %d %d\n", n, round, arm, elapsed.Nanoseconds()/int64(count), (after.TotalAlloc-before.TotalAlloc)/uint64(count), (after.Mallocs-before.Mallocs)/uint64(count))
			}
		}
	}
}

type ma303Discard struct {
	header http.Header
	bytes  int
}

func (d *ma303Discard) Header() http.Header               { return d.header }
func (d *ma303Discard) WriteHeader(int)                   {}
func (d *ma303Discard) Write(p []byte) (int, error)       { d.bytes += len(p); return len(p), nil }
func (d *ma303Discard) WriteString(p string) (int, error) { d.bytes += len(p); return len(p), nil }

var _ io.StringWriter = (*ma303Discard)(nil)
