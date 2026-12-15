package main

import (
	"bytes"
	"compress/flate"
	"context"
	"fmt"
	"net/http/httptest"
	"testing"
)

func TestMA3465NativeWireScratch(t *testing.T) {
	_, srv, creds, region := newSyncTestServer(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	cfg := mustPeerConfig(ts, creds, region)
	for _, shape := range []string{"tiny", "mixed", "full", "deflate", "header"} {
		n := 8
		if shape == "header" {
			n = maxNativeStreamRecords
		}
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
		if shape == "header" {
			head, _, _ := encodeNativeStreamPlan(recs)
			if len(recs) != maxNativeStreamRecords || len(head) <= len(wire[0]) {
				t.Fatal("header-dominant cap control not exercised")
			}
		}
		mustOK(t, send())
		for i, x := range recs {
			got, e := srv.store.casRead(x.sum)
			mustOK(t, e)
			if !bytes.Equal(got, raw[i]) {
				t.Fatalf("shape %s content differs", shape)
			}
		}
	}
	t.Log("MA3465 exact: genuine signed raw and compressed transport with byte-exact stored bodies")
}
