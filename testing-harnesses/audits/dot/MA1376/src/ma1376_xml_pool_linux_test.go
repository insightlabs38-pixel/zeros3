package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"
)

type ma1376Sink struct {
	h         hash.Hash
	header    http.Header
	status, n int
}

func (w *ma1376Sink) Header() http.Header         { return w.header }
func (w *ma1376Sink) WriteHeader(status int)      { w.status = status }
func (w *ma1376Sink) Write(b []byte) (int, error) { w.n += len(b); return w.h.Write(b) }

func TestMA1376Pool(t *testing.T) {
	g1CDCSpecific(t, "layout")
	const query = "list-type=2&max-keys=1000"
	creds := Credentials{AccessKeyID: "AKIAMA1376LOCAL001", SecretAccessKey: "MA1376FixtureOnlyNeverUseInProd0123456"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	for _, shape := range []string{"wide", "escaped", "short"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			t.Cleanup(func() { mustOK(t, s.Close()) })
			mustOK(t, s.CreateBucket("b"))
			n := 1200
			if shape == "short" {
				n = 32
			}
			q := query
			if shape == "escaped" {
				q += "&encoding-type=url"
			}
			for i := range n {
				k := fmt.Sprintf("tenant/k-%06d", i)
				if shape == "escaped" {
					k += strings.Repeat(" a+%&日本 ", 16)
				}
				_, e = s.PutObject("b", k, df72Text(i+200, 1024), "text/plain", nil)
				mustOK(t, e)
				// Real, fully verified HEAD lookup primes exactly the same served cache.
				_, _, e = s.HeadObject("b", k)
				mustOK(t, e)
			}
			s.sealSegments()
			srv := NewServer(s, creds, "us-east-1")
			server := httptest.NewServer(srv)
			t.Cleanup(server.Close)
			t.Cleanup(func() { ma1376XMLMode.Store(0) })
			newSink := func() *ma1376Sink { return &ma1376Sink{sha256.New(), make(http.Header), 0, 0} }
			base := newSink()
			srv.handleListObjectsV2(base, "b", q)
			if base.status != 200 {
				t.Fatal(base.status)
			}
			var expect [32]byte
			copy(expect[:], base.h.Sum(nil))
			t.Logf("MA1376 shape=%s response=%d", shape, base.n)
			run := func(w *ma1376Sink) {
				w.h.Reset()
				w.n, w.status = 0, 0
				srv.handleListObjectsV2(w, "b", q)
				var got [32]byte
				w.h.Sum(got[:0])
				if w.status != 200 || w.n != base.n || got != expect {
					t.Fatal("response divergence", w.status, w.n)
				}
			}
			for pair := range 7 {
				for slot := range 3 {
					mode := (pair + slot) % 3
					ma1376XMLMode.Store(int32(mode))
					if pair == 0 {
						resp := doSignedRequest(t, server.Client(), server.URL, signer, http.MethodGet, "/b?"+q, nil, nil)
						out, e := io.ReadAll(resp.Body)
						mustOK(t, e)
						mustOK(t, resp.Body.Close())
						if resp.StatusCode != 200 || sha256.Sum256(out) != expect || len(out) != base.n {
							t.Fatal("signed response mismatch")
						}
					}
					writer := newSink()
					for range 5 {
						run(writer)
					}
					const repeats = 18
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0 := time.Now()
					for range repeats {
						run(writer)
					}
					dt := time.Since(t0)
					runtime.ReadMemStats(&b)
					t.Logf("MA1376 lane=%s mode=%d pair=%d wall=%d alloc=%d retained_slots=%d", shape, mode, pair, dt.Nanoseconds()/repeats, (b.TotalAlloc-a.TotalAlloc)/repeats, len(ma1376XMLSlots))
				}
			}
			if shape == "wide" {
				ma1376XMLMode.Store(2)
				// Real independent signed requests overlap one server's global two-slot pool.
				w := newSink()
				run(w)
				c0 := encodeContinuationToken("tenant/k-000100")
				for i := range 8 {
					t.Run(fmt.Sprintf("signed-%d", i), func(t *testing.T) {
						t.Parallel()
						resp := doSignedRequest(t, server.Client(), server.URL, signer, http.MethodGet, "/b?"+q, nil, nil)
						out, e := io.ReadAll(resp.Body)
						mustOK(t, e)
						mustOK(t, resp.Body.Close())
						if resp.StatusCode != 200 || sha256.Sum256(out) != expect {
							t.Fatal("concurrent signed response mismatch")
						}
						resp = doSignedRequest(t, server.Client(), server.URL, signer, http.MethodGet, "/b?"+q+"&continuation-token="+c0, nil, nil)
						alt, e := io.ReadAll(resp.Body)
						mustOK(t, e)
						mustOK(t, resp.Body.Close())
						if resp.StatusCode != 200 || bytes.Equal(out, alt) || !bytes.Contains(alt, []byte("tenant/k-000101")) {
							t.Fatal("continuation changed")
						}
					})
				}
			}
		})
	}
}
