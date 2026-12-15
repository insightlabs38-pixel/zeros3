package main

import (
	"bytes"
	"compress/flate"
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"testing"
)

func ma3475Frame(t *testing.T, n, seed int) ([][]byte, [][]byte, []nativeStreamRecord) {
	t.Helper()
	raw := make([][]byte, n)
	for i := range raw {
		n := (48 + i%5*4) << 10
		if i%12 == 6 {
			n = maxSyncChunkBytes
		}
		raw[i] = make([]byte, n)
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
		if i%5 == 4 {
			wire[i] = body
			continue
		}
		if packed.Len() >= len(body) {
			t.Fatal("not a real compressed wire control")
		}
		wire[i] = packed.Bytes()
		recs[i].wire = uint32(len(wire[i]))
		recs[i].codec = packCodecDeflate
	}
	return raw, wire, recs
}
func ma3475Send(t *testing.T, cfg syncClientConfig, wire [][]byte, recs []nativeStreamRecord) {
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
func TestMA3475ColdStagedDistinctData(t *testing.T) {
	useProductionLayout(t)
	old := casBatchMaxBytes
	casBatchMaxBytes = 256 << 10
	defer func() { casBatchMaxBytes = old }()
	_, srv, creds, region := newSyncTestServer(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	cfg := mustPeerConfig(ts, creds, region)
	for mode := 1; mode <= 2; mode++ {
		raw, wire, recs := ma3475Frame(t, 25, mode)
		total := 0
		rawN, capN := 0, 0
		for i, body := range raw {
			total += len(body)
			if recs[i].codec == packCodecRaw {
				rawN++
			}
			if recs[i].codec == packCodecDeflate && len(body) == maxSyncChunkBytes {
				capN++
			}
		}
		if rawN == 0 || capN == 0 {
			t.Fatal("mixed and maximum decoded frames required")
		}
		if total < 4*casBatchMaxBytes {
			t.Fatal("needs several distinct flushes")
		}
		for _, x := range recs {
			if _, e := srv.store.casStat(x.sum); !os.IsNotExist(e) {
				t.Fatal("expected entirely new signed bodies")
			}
		}
		ma3475Send(t, cfg, wire, recs)
		for i, x := range recs {
			got, e := srv.store.casRead(x.sum)
			mustOK(t, e)
			if !bytes.Equal(got, raw[i]) {
				t.Fatalf("stage/flush reused caller bytes: %d", i)
			}
		}
	}
	t.Log("MA3475 exact: 50 distinct compressed records staged cold through repeated flush boundaries in two independent batches")
}
