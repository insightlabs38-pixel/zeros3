package main

import (
	"bytes"
	"context"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA3458ExactSignatureChain(t *testing.T) {
	key := genRandomBytes(3458, 32)
	const date = "20261215T102700Z"
	const scope = "20261215/test-region/s3/aws4_request"
	prev := strings.Repeat("a", 64)
	trial := ma3458NewChunkMAC(key, date, scope)
	for i := 0; i < 2048; i++ {
		var b []byte
		if i < 2047 {
			b = genRandomBytes(int64(345800+i), (i*211)%16384)
		}
		got, want := trial.sign(prev, b), awsBodyChunkSignature(key, date, scope, prev, b)
		if got != want {
			t.Fatalf("signed vector %d differed", i)
		}
		prev = want
	}
	// Public AWS documentation example, not a configured credential.
	doc := ma3458NewChunkMAC(sigv4SigningKey("wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", "20130524", "us-east-1", "s3"), "20130524T000000Z", "20130524/us-east-1/s3/aws4_request")
	prev = "4f232c4386841ef735655705268965c44a0e4690baa4adea153f7db9fa80a0a9"
	for i, n := range []int{65536, 1024, 0} {
		want := []string{"ad80c730a21e5b8d04586a2213dd63b9a0e99e0e2307b0ade35a65485a288648", "0055627c9e194cb4542bae2aa5492e3c1575bbb81b612b7d234b86a503ef5497", "b6c6ea8a5354eaf15b3cb7646744f4275b71ea724fed81ceb9323e279d449df9"}[i]
		got := doc.sign(prev, bytes.Repeat([]byte{'a'}, n))
		if got != want {
			t.Fatalf("AWS published test vector %d differed", i)
		}
		prev = got
	}
	t.Log("MA3458 exact: 2,048 chained signatures and all three AWS published chunk vectors")
}
func TestMA3458SignedSenderPrice(t *testing.T) {
	defer ma3458SenderMAC.Store(false)
	defer ma3455Buffers.Store(0)
	ma3455Buffers.Store(3)
	_, srv, creds, region := newSyncTestServer(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	cfg := mustPeerConfig(ts, creds, region)
	rounds, reps := 6, 4
	if os.Getenv("MA3458_RACE") == "1" {
		rounds, reps = 3, 3
	}
	for _, shape := range []struct{ rows, size int }{{128, 97}, {32, 4096}, {8, 64 << 10}} {
		var body [][]byte
		for i := 0; i < shape.rows; i++ {
			body = append(body, genRandomBytes(int64(345810+i+shape.size), shape.size))
		}
		recs, _ := fb08StreamRecords(body)
		send := func() error {
			return postNativeStream(t.Context(), cfg, recs, func(_ context.Context, emit func(int, []byte) error) error {
				for i, d := range body {
					if e := emit(i, d); e != nil {
						return e
					}
				}
				return nil
			})
		}
		mustOK(t, send())
		for r := 0; r < rounds; r++ {
			for _, arm := range []int{r % 2, 1 - r%2} {
				ma3458SenderMAC.Store(arm != 0)
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				st := time.Now()
				for k := 0; k < reps; k++ {
					mustOK(t, send())
				}
				ns := time.Since(st).Nanoseconds()
				runtime.ReadMemStats(&b)
				t.Logf("MA3458 price rows=%d size=%d round=%d mode=%d streams=%d ns=%d bytes=%d allocs=%d", shape.rows, shape.size, r, arm, reps, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
		for i, x := range recs {
			got, e := srv.store.casRead(x.sum)
			mustOK(t, e)
			if !bytes.Equal(got, body[i]) {
				t.Fatal("signed native body differs")
			}
		}
	}
	ma3458SenderMAC.Store(true)
	t.Run("verified-prefix", TestFB08NativeStreamKeepsVerifiedPrefix)
	t.Log("MA3458 exact: real signed streams and original receiver prefix rules")
}
