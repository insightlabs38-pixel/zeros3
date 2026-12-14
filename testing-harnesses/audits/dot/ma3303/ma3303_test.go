package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMA3303MemoProof(t *testing.T) {
	checked := 0
	for b := range 256 {
		for _, n := range []int{0, 8, 327, 16383, 16384, 16385, 65536, 131071, 262144} {
			x := bytes.Repeat([]byte{byte(b)}, n)
			var m repeatDigestMemo
			for i := range 3 {
				if m.sum(x) != sha256.Sum256(x) {
					t.Fatalf("wrong uniform %d/%d/%d", b, n, i)
				}
				checked++
			}
			if n < 16384 {
				continue
			}
			for _, pos := range []int{0, 8, 63, n/2 - 11, n / 2, n - 37, n - 1} {
				x[pos] ^= 7
				if m.sum(x) != sha256.Sum256(x) {
					t.Fatalf("wrong near-uniform %d/%d/%d", b, n, pos)
				}
				checked++
				x[pos] ^= 7
				if m.sum(x) != sha256.Sum256(x) {
					t.Fatalf("wrong after mismatch %d/%d/%d", b, n, pos)
				}
				checked++
				m = repeatDigestMemo{}
				if m.sum(x) != sha256.Sum256(x) {
					t.Fatal("wrong after memo reset")
				}
				checked++
			}
		}
	}
	t.Logf("MA3303 exact digest proof cases=%d", checked)
}

func TestMA3303SignedSerialIngest(t *testing.T) {
	old := ingestAblate.noPipe
	ingestAblate.noPipe = true
	defer func() { ingestAblate.noPipe = old }()
	defer ma3303Trial.Store(false)
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	api, sign := newTestServerAndSignerFor(t, s)
	origin := httptest.NewServer(api)
	defer origin.Close()
	n := 4 << 20
	zeros := make([]byte, n)
	near := bytes.Clone(zeros)
	for off := cdcMaxChunkSize - 37; off < n; off += cdcMaxChunkSize {
		near[off] = 1
	}
	noise := make([]byte, n)
	rng := rand.New(rand.NewPCG(83, 1649))
	for i := range noise {
		noise[i] = byte(rng.Uint64())
	}
	curl, e := os.ReadFile(os.Getenv("MA3303_CURL"))
	mustOK(t, e)
	for _, x := range []struct {
		name string
		body []byte
	}{{"zeros", zeros}, {"near", near}, {"random", noise}, {"curl", curl}} {
		t.Run(x.name, func(t *testing.T) {
			sum := sha256.Sum256(x.body)
			etag := fmt.Sprintf("%x", md5.Sum(x.body))
			cuts := make([][32]byte, 0)
			for off := 0; off < len(x.body); {
				span := x.body[off:]
				n := findCDCBoundary(span)
				cuts = append(cuts, sha256.Sum256(span[:n]))
				off += n
			}
			for round := range 4 {
				for arm := range 3 {
					ma3303Trial.Store(arm == 1)
					key := fmt.Sprintf("%s-%d-%d", x.name, round, arm)
					url := origin.URL + "/b/" + key
					req := mustSignedRequest(t, sign, "PUT", url, x.body)
					start := time.Now()
					res, e := origin.Client().Do(req)
					mustOK(t, e)
					_, e = io.Copy(io.Discard, res.Body)
					res.Body.Close()
					mustOK(t, e)
					elapsed := time.Since(start)
					if res.StatusCode != http.StatusOK || strings.Trim(res.Header.Get("ETag"), "\"") != etag {
						t.Fatalf("put %s/%d/%d status=%d etag=%s expected=%s", x.name, round, arm, res.StatusCode, res.Header.Get("ETag"), etag)
					}
					_, m, e := s.headServed("b", key)
					mustOK(t, e)
					if m.chunkCount() != len(cuts) {
						t.Fatal("wrong cut count", m.chunkCount(), len(cuts))
					}
					for i, w := range cuts {
						if m.sum(i) != w {
							t.Fatal("wrong stored chunk identity", i)
						}
					}
					got, e := origin.Client().Do(mustSignedRequest(t, sign, "GET", url, nil))
					mustOK(t, e)
					body, e := io.ReadAll(got.Body)
					got.Body.Close()
					mustOK(t, e)
					if got.StatusCode != http.StatusOK || !bytes.Equal(body, x.body) || sha256.Sum256(body) != sum {
						t.Fatal("signed roundtrip differed", x.name, round, arm)
					}
					t.Logf("MA3303 exact corpus=%s round=%d arm=%d ns=%d chunks=%d sha256=%x", x.name, round, arm, elapsed.Nanoseconds(), len(cuts), sum)
				}
			}
		})
	}
}
