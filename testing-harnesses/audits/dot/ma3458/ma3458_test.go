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
	t.Log("MA3458 exact: 2,048 chained signatures including zero-length framing")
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
