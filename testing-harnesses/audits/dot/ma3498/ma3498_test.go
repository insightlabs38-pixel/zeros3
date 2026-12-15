package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA3498RosterXMLExact(t *testing.T) {
	times := []time.Time{time.Time{}, time.Unix(1666666666, 345678901), time.Date(2025, 4, 1, 1, 2, 3, 567890123, time.FixedZone("t", 1777)), time.Date(-10, 5, 1, 2, 3, 4, 500, time.UTC), time.Date(10000, 5, 1, 2, 3, 4, 0, time.UTC)}
	names := []string{"alpha", "é東", "a<&>\"'\t\n", "a\x00\xff", ""}
	for n := 0; n <= len(names); n++ {
		var direct []bucketEntry
		typed := listAllMyBucketsResult{}
		for i := 0; i < n; i++ {
			for _, stamp := range times {
				direct = append(direct, bucketEntry{name: names[i], createdAt: stamp})
				typed.Buckets = append(typed.Buckets, xmlBucket{Name: names[i], CreationDate: iso8601(stamp)})
			}
		}
		want, e := xml.Marshal(typed)
		mustOK(t, e)
		if got := ma3498AppendRoster(nil, direct); !bytes.Equal(got, append([]byte(xml.Header), want...)) {
			t.Fatalf("serialized XML differs: %q / %q", got, want)
		}
	}
	t.Log("MA3498 exact: stdlib XML, empty/escaping/unicode and extended-year timestamps")
}

func TestMA3498SignedRosterPrice(t *testing.T) {
	defer ma3498BucketView.Store(0)
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	const region = "us-east-1"
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	for _, n := range []int{64, 4096} {
		s, e := OpenStore(t.TempDir())
		mustOK(t, e)
		defer s.Close()
		s.mu.Lock()
		for i := 0; i < n; i++ {
			key := fmt.Sprintf("audit-%05d", i)
			s.buckets[key] = &bucketEntry{name: key, createdAt: time.Unix(1735689600+int64(i), 0).UTC()}
		}
		s.mu.Unlock()
		ts := httptest.NewServer(NewServer(s, creds, region))
		defer ts.Close()
		get := func() [32]byte {
			resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/", nil, nil)
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("signed roster status %d", resp.StatusCode)
			}
			b, e := io.ReadAll(resp.Body)
			mustOK(t, e)
			return sha256.Sum256(b)
		}
		ma3498BucketView.Store(0)
		want := get()
		rounds, reps := 4, 12
		if os.Getenv("MA3498_RACE") == "1" {
			rounds, reps = 1, 4
		}
		permutations := [][4]int{{0, 1, 3, 2}, {1, 2, 0, 3}, {2, 3, 1, 0}, {3, 0, 2, 1}}
		for r := 0; r < rounds; r++ {
			for _, mode := range permutations[r] {
				ma3498BucketView.Store(int32(mode))
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				st := time.Now()
				for i := 0; i < reps; i++ {
					if got := get(); got != want {
						t.Fatal("signed XML hash changed")
					}
				}
				ns := time.Since(st).Nanoseconds()
				runtime.ReadMemStats(&b)
				t.Logf("MA3498 price buckets=%d r=%d mode=%d ns=%d bytes=%d allocs=%d replies=%d", n, r, mode, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, reps)
			}
		}
	}
	t.Log("MA3498 exact: identical complete signed roster response bodies")
}
