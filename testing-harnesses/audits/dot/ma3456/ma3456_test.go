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

func ma3456Frame(t *testing.T, n, seed int) ([][]byte, [][]byte, []nativeStreamRecord) {
	t.Helper()
	raw := make([][]byte, n)
	for i := range raw {
		raw[i] = make([]byte, (48+i%5*4)<<10)
		pattern := []byte(fmt.Sprintf("verified compressed frame %05d in run %d ", i, seed))
		for p := 0; p < len(raw[i]); p += len(pattern) {
			copy(raw[i][p:], pattern)
		}
	}
	recs, _ := fb08StreamRecords(raw)
	wire := make([][]byte, n)
	for i, body := range raw {
		var packed bytes.Buffer
		w, e := flate.NewWriter(&packed, flate.BestSpeed)
		mustOK(t, e)
		_, e = w.Write(body)
		mustOK(t, e)
		mustOK(t, w.Close())
		if packed.Len() >= len(body) {
			t.Fatal("not a real compressed wire control")
		}
		wire[i] = packed.Bytes()
		recs[i].wire = uint32(len(wire[i]))
		recs[i].codec = packCodecDeflate
	}
	return raw, wire, recs
}
func ma3456Send(t *testing.T, cfg syncClientConfig, wire [][]byte, recs []nativeStreamRecord) {
	t.Helper()
	mustOK(t, postNativeStream(t.Context(), cfg, recs, func(_ context.Context, emit func(int, []byte) error) error {
		for i, body := range wire {
			if e := emit(i, body); e != nil {
				return e
			}
		}
		return nil
	}))
}
func TestMA3456ColdStagedDistinctData(t *testing.T) {
	useProductionLayout(t)
	defer ma3455Buffers.Store(0)
	defer ma3456DecodeMode.Store(0)
	ma3455Buffers.Store(3)
	ma3456DecodeMode.Store(2)
	old := casBatchMaxBytes
	casBatchMaxBytes = 256 << 10
	defer func() { casBatchMaxBytes = old }()
	_, srv, creds, region := newSyncTestServer(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	cfg := mustPeerConfig(ts, creds, region)
	for mode := 1; mode <= 2; mode++ {
		ma3456DecodeMode.Store(int32(mode))
		raw, wire, recs := ma3456Frame(t, 25, mode)
		total := 0
		for _, body := range raw {
			total += len(body)
		}
		if total < 4*casBatchMaxBytes {
			t.Fatal("needs several distinct flushes")
		}
		for _, x := range recs {
			if _, e := srv.store.casStat(x.sum); !os.IsNotExist(e) {
				t.Fatal("expected entirely new signed bodies")
			}
		}
		ma3456Send(t, cfg, wire, recs)
		for i, x := range recs {
			got, e := srv.store.casRead(x.sum)
			mustOK(t, e)
			if !bytes.Equal(got, raw[i]) {
				t.Fatalf("stage/flush reused caller bytes: %d", i)
			}
		}
	}
	t.Log("MA3456 exact: 50 distinct compressed records staged cold through repeated flush boundaries in both modes")
}
func TestMA3456WarmCompressedPrice(t *testing.T) {
	defer ma3455Buffers.Store(0)
	defer ma3456DecodeMode.Store(0)
	ma3455Buffers.Store(3)
	_, srv, creds, region := newSyncTestServer(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	cfg := mustPeerConfig(ts, creds, region)
	rounds, reps := 5, 5
	if os.Getenv("MA3456_RACE") == "1" {
		rounds, reps = 3, 3
	}
	for _, n := range []int{8, 64} {
		raw, wire, recs := ma3456Frame(t, n, n)
		ma3456Send(t, cfg, wire, recs)
		for r := 0; r < rounds; r++ {
			for offset := 0; offset < 3; offset++ {
				arm := (r + offset) % 3
				ma3456DecodeMode.Store(int32(arm))
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				st := time.Now()
				for k := 0; k < reps; k++ {
					ma3456Send(t, cfg, wire, recs)
				}
				ns := time.Since(st).Nanoseconds()
				runtime.ReadMemStats(&b)
				t.Logf("MA3456 price records=%d round=%d mode=%d streams=%d ns=%d bytes=%d allocs=%d", n, r, arm, reps, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
		for i, x := range recs {
			got, e := srv.store.casRead(x.sum)
			mustOK(t, e)
			if !bytes.Equal(got, raw[i]) {
				t.Fatal("warm bytes changed")
			}
		}
	}
	ma3456DecodeMode.Store(2)
	t.Run("verified-prefix", TestFB08NativeStreamKeepsVerifiedPrefix)
	t.Run("malformed-frames", TestFB08NativeStreamRejectsMalformedFrames)
	t.Log("MA3456 exact: compressed warm bytes, signed refusal and verified prefix")
}
