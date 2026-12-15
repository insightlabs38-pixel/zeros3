package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA3600SignedMultipartPageEmission(t *testing.T) {
	useProductionLayout(t)
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	defer ma3600Mode.Store(0)
	mustOK(t, s.CreateBucket("b"))
	const region = "us-east-1"
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	ts := httptest.NewServer(NewServer(s, creds, region))
	defer ts.Close()
	id := doCreateMultipartUpload(t, ts.Client(), ts.URL, signer, "b", "parts")
	const t0 = 1760000000
	s.mu.Lock()
	up := s.uploads[id]
	for i := 1; i <= 1600; i++ {
		etag := fmt.Sprintf("%032x", i)
		if i%397 == 0 {
			etag += "&<"
		} // encoder oracle only; not a stored digest or completion claim
		up.parts[i] = &multipartPart{partNumber: i, size: int64(50911 * i), etag: etag, uploadedAt: time.Unix(t0+int64(i), int64(i)*10001).In(time.FixedZone("off", 5*3600))}
	}
	for i := 0; i < 2100; i++ {
		uid := fmt.Sprintf("q-%08d", i)
		name := fmt.Sprintf("u/%04d-hé", i)
		if i%4 == 0 {
			name += "&<>\t\r" + strings.Repeat("長", 120)
		}
		if i%7 == 0 {
			name = fmt.Sprintf("u/grp%04d--%04d", i%5, i)
		}
		s.uploads[uid] = &multipartUpload{bucket: "b", key: name, uploadID: uid, createdAt: time.Unix(t0+int64(i), int64(i)*94117)}
	}
	s.mu.Unlock()
	u := url.Values{"uploads": {""}, "prefix": {"u/"}}
	p := url.Values{"uploadId": {id}}
	exact := 0
	for _, shape := range []struct{ name, path string }{
		{"parts-wide", "/b/parts?" + p.Encode() + "&max-parts=1000"},
		{"parts-late", "/b/parts?" + p.Encode() + "&part-number-marker=1388&max-parts=1000"},
		{"parts-tiny", "/b/parts?" + p.Encode() + "&max-parts=4"},
		{"uploads-wide", "/b?" + u.Encode() + "&max-uploads=1000"},
		{"uploads-group", "/b?" + u.Encode() + "&delimiter=--&max-uploads=1000"},
		{"uploads-tail", "/b?" + u.Encode() + "&key-marker=u%2F1800&max-uploads=1000"},
		{"uploads-tiny", "/b?" + u.Encode() + "&max-uploads=4"},
	} {
		t.Run(shape.name, func(t *testing.T) {
			request := func() []byte {
				resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, shape.path, nil, nil)
				out, e := io.ReadAll(resp.Body)
				resp.Body.Close()
				mustOK(t, e)
				if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "application/xml" {
					t.Fatalf("status %d, body %s", resp.StatusCode, out)
				}
				return out
			}
			ma3600Mode.Store(0)
			expected := request()
			rounds, reps := 5, 4
			if os.Getenv("MA3600_RACE") == "1" {
				rounds, reps = 1, 2
			}
			for r := 0; r < rounds; r++ {
				seq := []int{0, 1, 2, 3}
				if r%2 != 0 {
					seq = []int{3, 2, 1, 0}
				}
				for _, m := range seq {
					ma3600Mode.Store(uint32(m % 3))
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					start := time.Now()
					for j := 0; j < reps; j++ {
						v := request()
						if !bytes.Equal(v, expected) {
							t.Fatalf("mode %d produced different XML", m)
						}
						exact++
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&after)
					t.Logf("MA3600 price shape=%s r=%d mode=%d ns=%d alloc=%d reps=%d", shape.name, r, m, ns, after.TotalAlloc-before.TotalAlloc, reps)
				}
			}
		})
	}
	t.Logf("MA3600 exact: %d byte-checked signed responses", exact)
}
