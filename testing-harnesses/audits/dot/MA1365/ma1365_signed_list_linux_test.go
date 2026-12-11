package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func TestMA1365GatedManifestScratch(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, lane := range []struct {
		name              string
		count             int
		compressed, loose bool
	}{
		{"raw", 1200, false, false}, {"compressed", 1200, true, false}, {"mixed-compression", 1200, true, false}, {"loose", 1200, false, true}, {"small-page", 80, false, false},
	} {
		t.Run(lane.name, func(t *testing.T) {
			var root string
			var s *Store
			if lane.loose {
				s, root = df49LooseStore(t)
			} else {
				root = t.TempDir()
				var e error
				s, e = OpenStore(root)
				mustOK(t, e)
				mustOK(t, s.CreateBucket("b"))
			}
			for i := range lane.count {
				key := fmt.Sprintf("folder/k-%06d", i)
				var meta map[string]string
				if lane.compressed && (lane.name != "mixed-compression" || i%2 == 0) {
					meta = map[string]string{"test-note": string(bytes.Repeat([]byte("manifest text "), 64))}
				}
				_, e := s.PutObject("b", key, df72Text(i, 1024), "text/plain", meta)
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			if lane.compressed {
				b5Repack(t, root, repackOptions{TargetBytes: 2 << 20})
			}
			s, e := OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			creds := Credentials{AccessKeyID: "AKIAMA1365LOCAL001", SecretAccessKey: "MA1365FixtureOnlyNotARealCredential0123456"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
			h := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			defer h.Close()
			cli := h.Client()
			defer ma1365Enabled.Store(false)
			var want []byte
			for pair := range 7 {
				for slot := range 2 {
					mode := (pair + slot) % 2
					ma1365Enabled.Store(mode == 1)
					ma1365RawHit.Store(0)
					ma1365Fallback.Store(0)
					s.purgeReadCaches()
					s.fds.purge()
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					rr := doSignedRequest(t, cli, h.URL, signer, http.MethodGet, "/b?list-type=2&max-keys=1000", nil, nil)
					got, e := io.ReadAll(rr.Body)
					mustOK(t, e)
					mustOK(t, rr.Body.Close())
					elapsed := time.Since(start)
					runtime.ReadMemStats(&z)
					if rr.StatusCode != http.StatusOK {
						t.Fatal("signed LIST", rr.StatusCode)
					}
					if pair == 0 && mode == 0 {
						want = got
					}
					if !bytes.Equal(want, got) {
						t.Fatal("LIST XML changed", lane.name, mode)
					}
					if mode == 1 {
						if lane.name == "raw" && ma1365RawHit.Load() != 1000 {
							t.Fatal("raw fast path was not used")
						}
						if (lane.loose || lane.compressed) && (ma1365RawHit.Load() != 0 || ma1365Fallback.Load() != 0) {
							t.Fatal("nonraw-majority page should skip the entire scratch path", lane.name, ma1365RawHit.Load(), ma1365Fallback.Load())
						}
						if lane.count < 256 && (ma1365RawHit.Load() != 0 || ma1365Fallback.Load() != 0) {
							t.Fatal("small page should skip scratch")
						}
					}
					t.Logf("MA1365 lane=%s pair=%d mode=%d wall=%d alloc=%d hits=%d fallback=%d xml=%d", lane.name, pair, mode, elapsed.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, ma1365RawHit.Load(), ma1365Fallback.Load(), len(got))
				}
			}
		})
	}
}
