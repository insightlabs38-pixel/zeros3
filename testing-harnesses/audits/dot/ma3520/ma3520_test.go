package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
	"time"
)

func TestMA3520MultipartIndexAmortization(t *testing.T) {
	useProductionLayout(t)
	defer ma3516Enabled.Store(false)
	rounds, cycles := 8, 64
	if os.Getenv("MA3520_RACE") == "1" {
		rounds, cycles = 2, 8
	}
	order := [][4]int{{0, 1, 3, 2}, {1, 2, 0, 3}, {2, 3, 1, 0}, {3, 0, 2, 1}, {1, 0, 2, 3}, {2, 1, 3, 0}, {3, 2, 0, 1}, {0, 3, 1, 2}}
	for _, n := range []int{16384, 65536} {
		for _, span := range []int{16, 1024} {
			t.Run(fmt.Sprintf("%d-%d", n, span), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				mustOK(t, e)
				defer s.Close()
				mustOK(t, s.CreateBucket("actual-writes"))
				s.mu.Lock()
				names := make([]string, span)
				for j := range names {
					names[j] = fmt.Sprintf("foreign-%05d", j)
				}
				for i := 0; i < n; i++ {
					id := fmt.Sprintf("mpu-fixture-%06d", i)
					s.uploads[id] = &multipartUpload{uploadID: id, bucket: names[i%span]}
				}
				s.mu.Unlock()
				defer func() { s.mu.Lock(); clear(s.uploads); s.ma3516Counts = nil; s.mu.Unlock() }()
				creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
				const region = "us-east-1"
				signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
				ts := httptest.NewServer(NewServer(s, creds, region))
				defer ts.Close()
				reset := func() {
					s.mu.Lock()
					s.ma3516Counts = nil
					s.mu.Unlock()
				}
				deleteOne := func() int64 {
					mustOK(t, s.CreateBucket("target"))
					started := time.Now()
					resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodDelete, "/target", nil, nil)
					b, e := io.ReadAll(resp.Body)
					resp.Body.Close()
					mustOK(t, e)
					ns := time.Since(started).Nanoseconds()
					if resp.StatusCode != http.StatusNoContent || len(b) != 0 {
						t.Fatal("empty delete changed reply")
					}
					return ns
				}
				for r := 0; r < rounds; r++ {
					for _, mode := range order[r] {
						reset()
						ma3516Enabled.Store(mode >= 2)
						if mode == 3 {
							_ = deleteOne()
						}
						ma3516Builds.Store(0)
						ma3510DeleteVisits.Store(0)
						ns := deleteOne()
						builds, visits := ma3516Builds.Load(), ma3510DeleteVisits.Load()
						wantBuild, wantVisits := int64(0), int64(n)
						if mode == 2 {
							wantBuild = 1
						}
						if mode == 3 {
							wantVisits = 0
						}
						if builds != wantBuild || visits != wantVisits {
							t.Fatalf("mode=%d builds=%d visits=%d", mode, builds, visits)
						}
						t.Logf("MA3520 delete uploads=%d span=%d r=%d mode=%d ns=%d visits=%d", n, span, r, mode, ns, visits)
					}
				}
				// Native durable creates/aborts with the shadow index held or absent.
				// Prime separately, never charge indexing to timed write operations.
				for r := 0; r < rounds; r++ {
					for _, mode := range []int{r % 2, 1 - r%2} {
						reset()
						ma3516Enabled.Store(mode == 1)
						if mode == 1 {
							_ = deleteOne()
						}
						started := time.Now()
						for j := 0; j < cycles; j++ {
							id, e := s.CreateMultipartUpload("actual-writes", "key", "application/octet-stream", nil)
							mustOK(t, e)
							mustOK(t, s.AbortMultipartUpload("actual-writes", "key", id))
						}
						ns := time.Since(started).Nanoseconds()
						s.mu.Lock()
						n0 := len(s.uploads)
						now := s.ma3516Counts
						expected := map[string]int{}
						for i := 0; i < n; i++ {
							expected[names[i%span]]++
						}
						if n0 != n || mode == 1 && !reflect.DeepEqual(now, expected) || mode == 0 && now != nil {
							s.mu.Unlock()
							t.Fatal("signed cohort or native mutation changed expected membership")
						}
						s.mu.Unlock()
						t.Logf("MA3520 write uploads=%d span=%d r=%d mode=%d ns=%d cycles=%d", n, span, r, mode, ns, cycles)
					}
				}
			})
		}
	}
	t.Log("MA3520 exact: cold/warm signed delete, repeated stock and independent durable mutations")
}
