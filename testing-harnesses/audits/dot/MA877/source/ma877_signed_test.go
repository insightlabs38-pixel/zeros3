package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMA877SignedComposedSSTScope(t *testing.T) {
	l := newAuthLab(t)
	l.s.rep.hardCodecs.Store(true)
	c := Credentials{AccessKeyID: "MA877_LOCAL_FIXTURE", SecretAccessKey: "local-generated-fixture-secret-only"}
	s := testSigner{accessKey: c.AccessKeyID, secretKey: c.SecretAccessKey, region: "us-east-1"}
	ts := httptest.NewServer(NewServer(l.s, c, "us-east-1"))
	defer ts.Close()
	for _, key := range []string{"wide_plain", "jq_jq-1.7_16384", "rocksdb_lz4hc_small", "rocksdb-zstd"} {
		b, e := os.ReadFile("../data/" + key + ".sst")
		mustOK(t, e)
		l.put(key, b)
		root, _, e := l.s.repConstructAt(l.man(key), nil, nil, 0, true)
		mustOK(t, e)
		d := sha256.Sum256(b)
		mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
		s0 := l.s.rep.rangeReads.Load()
		w0 := l.s.rep.reads.Load()
		for _, n := range []int{1, min(4096, len(b)-1), min(65536, len(b)-1), len(b)} {
			lo := 0
			status := http.StatusOK
			headers := map[string]string{}
			expectedRange := ""
			if n < len(b) {
				lo = (len(b) - n) / 2
				status = http.StatusPartialContent
				headers["Range"] = fmt.Sprintf("bytes=%d-%d", lo, lo+n-1)
				expectedRange = fmt.Sprintf("bytes %d-%d/%d", lo, lo+n-1, len(b))
			}
			res := doSignedRequest(t, ts.Client(), ts.URL, s, http.MethodGet, "/b/"+key, nil, headers)
			got, e := io.ReadAll(res.Body)
			res.Body.Close()
			mustOK(t, e)
			if !bytes.Equal(got, b[lo:lo+n]) || res.StatusCode != status || res.ContentLength != int64(n) || res.Header.Get("Content-Range") != expectedRange {
				t.Fatalf("signed composed %s/%d differed", key, n)
			}
		}
		if l.s.rep.rangeReads.Load()-s0 != 3 || l.s.rep.reads.Load()-w0 != 1 {
			t.Fatal("signed test did not exercise real native partial readers")
		}
	}
}
