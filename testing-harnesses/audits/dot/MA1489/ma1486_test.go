package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
	"time"
)

func TestMA1486SignedBlockTables(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_MANIFEST_CACHE_MIB", "0")
	objs := df23NativeObjs()
	for _, codec := range []byte{packCodecBlocked, packCodecNative} {
		var dir string
		if codec == packCodecNative {
			dir = df23Native(t, objs)
		} else {
			dir = t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			b5PutAll(t, s, objs)
			mustOK(t, s.Close())
			b5Repack(t, dir, repackOptions{BlockLog: 14})
		}
		s, e := OpenStore(dir)
		mustOK(t, e)
		if df23Codecs(s)[codec] == 0 {
			t.Fatalf("native target codec %d was not written", codec)
		}
		srv, signer := newTestServerAndSignerFor(t, s)
		keys := make([]string, 0, len(objs))
		for key := range objs {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		n := 0
		for _, key := range keys {
			data := objs[key]
			for _, k := range []int{1, 2, 16, 256, 4096, 65536} {
				for _, base := range []int{0, 4095, 16383, 65535, len(data) - k} {
					if base < 0 || base+k > len(data) {
						continue
					}
					req := httptest.NewRequest("GET", "/b/"+key, nil)
					req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", base, base+k-1))
					signTestRequest(t, req, signer, req.URL.Path, "", nil, time.Now(), nil)
					got := httptest.NewRecorder()
					srv.ServeHTTP(got, req)
					if got.Code != http.StatusPartialContent || !bytes.Equal(got.Body.Bytes(), data[base:base+k]) {
						t.Fatalf("range differs codec %d %q %d+%d status %d", codec, key, base, k, got.Code)
					}
					n++
				}
			}
		}
		t.Logf("MA1486 signed codec=%d count=%d", codec, n)
		mustOK(t, s.Close())
	}
}
