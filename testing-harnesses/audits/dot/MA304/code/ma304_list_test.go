package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA304ListObjectsXMLExact(t *testing.T) {
	r := rand.New(rand.NewSource(304))
	special := []string{"", "x", "prefix/ᚦ🏛&<>'\"\n\t\r", "broken\xff\x00e", strings.Repeat("🪺/\x01", 330), strings.Repeat("a%", 512), strings.Repeat("x", 1023)}
	for i := 0; i < 1100; i++ {
		p := listBucketResult{Name: "b", MaxKeys: i % 1001, EncodingType: special[i%len(special)], Prefix: special[(i/2)%len(special)], Delimiter: special[(i/3)%len(special)], KeyCount: i % 40, IsTruncated: i%5 == 1, ContinuationToken: special[(i/7)%len(special)], NextContinuationToken: special[(i/11)%len(special)]}
		for k := 0; k < i%53; k++ {
			p.Contents = append(p.Contents, xmlContent{Key: special[r.Intn(len(special))], ETag: special[r.Intn(len(special))], LastModified: special[r.Intn(len(special))], Size: r.Int63() - 1<<61, StorageClass: special[r.Intn(len(special))]})
		}
		for k := 0; k < i%19; k++ {
			p.CommonPrefixes = append(p.CommonPrefixes, xmlCommonPrefix{special[r.Intn(len(special))]})
		}
		a, b := httptest.NewRecorder(), httptest.NewRecorder()
		writeXML(a, 200, p)
		writeListObjectsV2XML(b, p)
		if a.Code != b.Code || a.Header().Get("Content-Type") != b.Header().Get("Content-Type") || !bytes.Equal(a.Body.Bytes(), b.Body.Bytes()) {
			t.Fatal(i, a.Body.Len(), b.Body.Len())
		}
	}
}

func TestMA304ListObjectsXMLPairs(t *testing.T) {
	stock := func(w http.ResponseWriter, p listBucketResult) { writeXML(w, http.StatusOK, p) }
	for _, n := range []int{0, 1, 16, 128, 1000} {
		for mode := 0; mode < 3; mode++ {
			q := listBucketResult{Name: "b", Prefix: "objects/🪺/", KeyCount: n, MaxKeys: 1000, IsTruncated: n == 1000}
			for j := 0; j < n; j++ {
				name := fmt.Sprintf("object/%04d<&ᚠ😀", j)
				if mode == 1 {
					name = strings.Repeat("%E2%8D%80", 132) + name
				}
				if mode == 2 && j%4 != 0 {
					q.CommonPrefixes = append(q.CommonPrefixes, xmlCommonPrefix{name + "/"})
					continue
				}
				q.Contents = append(q.Contents, xmlContent{Key: name, LastModified: "2026-12-04T12:34:56.012Z", ETag: "\"211af53a28870900d3db403a16002e35\"", Size: 30014, StorageClass: "STANDARD"})
			}
			s, nx := httptest.NewRecorder(), httptest.NewRecorder()
			stock(s, q)
			writeListObjectsV2XML(nx, q)
			if !bytes.Equal(s.Body.Bytes(), nx.Body.Bytes()) {
				t.Fatal(n, mode)
			}
			f := []func(http.ResponseWriter, listBucketResult){stock, writeListObjectsV2XML, stock}
			count := max(16, 2500/max(n, 1))
			for r := 0; r < 7; r++ {
				for j := 0; j < 3; j++ {
					arm := (j + r) % 3
					w := &ma303Discard{header: make(http.Header)}
					var b, a runtime.MemStats
					runtime.ReadMemStats(&b)
					at := time.Now()
					for k := 0; k < count; k++ {
						f[arm](w, q)
					}
					ns := time.Since(at).Nanoseconds()
					runtime.ReadMemStats(&a)
					if w.bytes != count*s.Body.Len() {
						t.Fatal(n, mode, w.bytes, s.Body.Len())
					}
					fmt.Printf("MA304 %d %d %d %d %d %d\n", n, mode, r, arm, ns/int64(count), (a.TotalAlloc-b.TotalAlloc)/uint64(count))
				}
			}
		}
	}
}

func TestMA304UTF8EscapeCuts(t *testing.T) {
	tokens := []string{"A", "ᚠ", "🪺", "é", "𐍈", "\xff", "\x80", "\xc3\x01", "\xe2\x80", "\xf4\x90\x80\x80", "\x00", "><", strings.Repeat("\x80", 1200)}
	for off := 1017; off < 1031; off++ {
		for i, tok := range tokens {
			value := strings.Repeat("s", off) + tok + strings.Repeat(tok+"/", 351) + "><&" + strings.Repeat("ð", 1101)
			q := listBucketResult{Prefix: value, Contents: []xmlContent{{Key: value, ETag: value}}}
			a, b := httptest.NewRecorder(), httptest.NewRecorder()
			writeXML(a, 200, q)
			writeListObjectsV2XML(b, q)
			if !bytes.Equal(a.Body.Bytes(), b.Body.Bytes()) {
				t.Fatal(off, i)
			}
		}
	}
}
