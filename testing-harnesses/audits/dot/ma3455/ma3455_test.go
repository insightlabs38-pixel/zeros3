package main

import (
	"bytes"
	"compress/flate"
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA3455NativeStreamScratch(t *testing.T) {
	defer ma3455Buffers.Store(0)
	_, srv, creds, region := newSyncTestServer(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	cfg := mustPeerConfig(ts, creds, region)
	rounds, streams := 5, 4
	if os.Getenv("MA3455_RACE") == "1" {
		rounds, streams = 3, 3
	}
	for _, shape := range []string{"tiny", "mixed", "full", "deflate"} {
		n := 8
		if shape == "full" {
			n = 1
		}
		raw := make([][]byte, n)
		for i := range raw {
			size := 127
			switch shape {
			case "mixed":
				size = 4096
				if i == n-1 {
					size = 128 << 10
				}
			case "full":
				size = maxSyncChunkBytes
			case "deflate":
				size = 64 << 10
			}
			raw[i] = genRandomBytes(int64(345500+i), size)
			if shape == "deflate" {
				pattern := []byte(fmt.Sprintf("native stream repeated test material %d ", i))
				for at := 0; at < len(raw[i]); at += len(pattern) {
					copy(raw[i][at:], pattern)
				}
			}
		}
		recs, _ := fb08StreamRecords(raw)
		wire := append([][]byte(nil), raw...)
		if shape == "deflate" {
			for i, body := range raw {
				var packed bytes.Buffer
				w, e := flate.NewWriter(&packed, flate.BestSpeed)
				mustOK(t, e)
				_, e = w.Write(body)
				mustOK(t, e)
				mustOK(t, w.Close())
				if packed.Len() >= len(body) {
					t.Fatal("compressed wire control is not smaller")
				}
				wire[i] = packed.Bytes()
				recs[i].wire = uint32(packed.Len())
				recs[i].codec = packCodecDeflate
			}
		}
		send := func() error {
			return postNativeStream(t.Context(), cfg, recs, func(_ context.Context, emit func(int, []byte) error) error {
				for i, p := range wire {
					if e := emit(i, p); e != nil {
						return e
					}
				}
				return nil
			})
		}
		for mode := 0; mode < 4; mode++ {
			ma3455Buffers.Store(int32(mode))
			mustOK(t, send())
			for i, x := range recs {
				got, e := srv.store.casRead(x.sum)
				mustOK(t, e)
				if !bytes.Equal(got, raw[i]) {
					t.Fatalf("shape %s mode=%d content differs", shape, mode)
				}
			}
		}
		for r := 0; r < rounds; r++ {
			for _, offset := range []int{0, 1, 3, 2} {
				arm := (r + offset) % 4
				ma3455Buffers.Store(int32(arm))
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				before := time.Now()
				for j := 0; j < streams; j++ {
					mustOK(t, send())
				}
				ns := time.Since(before).Nanoseconds()
				runtime.ReadMemStats(&b)
				t.Logf("MA3455 price shape=%s records=%d round=%d mode=%d streams=%d ns=%d bytes=%d allocs=%d", shape, n, r, arm, streams, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
	}
	t.Log("MA3455 exact: genuine signed raw and compressed transport with byte-exact stored bodies")
}
func TestMA3455NativeStreamControls(t *testing.T) {
	ma3455Buffers.Store(3)
	defer ma3455Buffers.Store(0)
	t.Run("verified-prefix", TestFB08NativeStreamKeepsVerifiedPrefix)
	t.Run("malformed-frames", TestFB08NativeStreamRejectsMalformedFrames)
	t.Log("MA3455 exact: signed frame refusal and preservation of previously verified prefix")
}
