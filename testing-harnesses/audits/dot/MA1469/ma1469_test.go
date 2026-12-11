package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMA1469CompactSignedCombined(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("write-bucket"))
	srv, signer := newTestServerAndSignerFor(t, s)
	checked := 0
	for _, size := range []int{0, 1, 85, 1024, 4096, 65536, 220000} {
		for j := 0; j < 3; j++ {
			body := df72Text(size+j, size)
			if j == 2 {
				body = b4Body(42180+size, size)
			}
			k := fmt.Sprintf("fixture-%d-%d", size, j)
			url := "/write-bucket/" + k
			req := httptest.NewRequest("PUT", url, bytes.NewReader(body))
			ctype := "text/plain"
			if j == 1 {
				ctype = "application/x-zmf4-experiment"
			}
			req.Header.Set("Content-Type", ctype)
			if j > 0 {
				req.Header.Set("X-Amz-Meta-Field", strings.Repeat("input", j+2))
			}
			extra := []string{"Content-Type"}
			if j > 0 {
				extra = append(extra, "X-Amz-Meta-Field")
			}
			signTestRequest(t, req, signer, url, "", body, time.Now(), &signOpts{extraSignedHeaders: extra})
			w := httptest.NewRecorder()
			srv.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Fatal("signed put", w.Code, w.Body.String())
			}
			saved := df71ManifestBytes(t, s, "write-bucket", k)
			if !bytes.HasPrefix(saved, []byte(manifestCompactMagic)) {
				t.Fatalf("noncompact native manifest: %s", k)
			}
			m, e := decodeBinaryManifest(saved)
			mustOK(t, e)
			expected := fmt.Sprintf("%x", sha256.Sum256(body))
			if m.TotalLength != int64(size) || m.ContentType != ctype || m.ObjectSHA256 != expected {
				t.Fatal("decoded object metadata changed", k, m.ObjectSHA256, expected)
			}
			exact, e := encodeCompactManifest(m)
			mustOK(t, e)
			if !bytes.Equal(saved, exact) || len(exact) != cap(exact) {
				t.Fatal("native manifest was not exact", k, len(exact), cap(exact))
			}
			r := httptest.NewRecorder()
			g := httptest.NewRequest("GET", url, nil)
			signTestRequest(t, g, signer, url, "", nil, time.Now(), nil)
			srv.ServeHTTP(r, g)
			if r.Code != http.StatusOK || !bytes.Equal(r.Body.Bytes(), body) {
				t.Fatal("signed get mismatch", k, r.Code)
			}
			checked++
		}
	}
	t.Logf("MA1469 exact signed_pairs=%d", checked)
}
