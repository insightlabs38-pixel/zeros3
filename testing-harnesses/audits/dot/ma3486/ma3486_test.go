package main

import (
	"bytes"
	"compress/flate"
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"
)

func TestMA3486IndependentSignedStreams(t *testing.T) {
	useProductionLayout(t)
	_, srv, creds, region := newSyncTestServer(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	cfg := mustPeerConfig(ts, creds, region)
	const peers = 16
	type stream struct {
		raw, wire [][]byte
		recs      []nativeStreamRecord
	}
	var input [peers]stream
	for i := range input {
		large := make([]byte, maxSyncChunkBytes)
		pattern := []byte(fmt.Sprintf("peer %04d verified repeating bytes ", i))
		for j := 0; j < len(large); j += len(pattern) {
			copy(large[j:], pattern)
		}
		raw := [][]byte{large, genRandomBytes(int64(3486000+i), 4096+i)}
		recs, _ := fb08StreamRecords(raw)
		var packed bytes.Buffer
		w, e := flate.NewWriter(&packed, flate.BestSpeed)
		mustOK(t, e)
		_, e = w.Write(large)
		mustOK(t, e)
		mustOK(t, w.Close())
		if packed.Len() >= len(large) {
			t.Fatal("compression control not eligible")
		}
		recs[0].codec, recs[0].wire = packCodecDeflate, uint32(packed.Len())
		input[i] = stream{raw: raw, wire: [][]byte{packed.Bytes(), raw[1]}, recs: recs}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	ready, results := make(chan struct{}, peers), make(chan error, peers)
	release := make(chan struct{})
	var once sync.Once
	defer once.Do(func() { close(release) })
	for _, d := range input {
		go func() {
			results <- postNativeStream(ctx, cfg, d.recs, func(_ context.Context, emit func(int, []byte) error) error {
				if e := emit(0, d.wire[0]); e != nil {
					return e
				}
				ready <- struct{}{}
				select {
				case <-release:
				case <-ctx.Done():
					return ctx.Err()
				}
				return emit(1, d.wire[1])
			})
		}()
	}
	for i := 0; i < peers; i++ {
		select {
		case <-ready:
		case e := <-results:
			t.Fatalf("premature result: %v", e)
		case <-ctx.Done():
			t.Fatal("not all sender bodies reached pause")
		}
	}
	for {
		srv.nativeStreams.mu.Lock()
		active := len(srv.nativeStreams.active)
		srv.nativeStreams.mu.Unlock()
		if active == peers {
			break
		}
		select {
		case <-time.After(time.Millisecond):
		case <-ctx.Done():
			t.Fatalf("%d streams admitted, want %d", active, peers)
		}
	}
	once.Do(func() { close(release) })
	for i := 0; i < peers; i++ {
		select {
		case e := <-results:
			mustOK(t, e)
		case <-ctx.Done():
			t.Fatal("concurrent signed stream did not finish")
		}
	}
	for _, d := range input {
		for i, x := range d.recs {
			got, e := srv.store.casRead(x.sum)
			mustOK(t, e)
			if !bytes.Equal(got, d.raw[i]) {
				t.Fatal("scratch leaked across signed peers")
			}
		}
	}
	t.Log("MA3486 exact: 16 concurrently active signed peers and 32 byte-identical distinct stored bodies")
}

func TestMA3486VerifiedCompressedPrefix(t *testing.T) {
	useProductionLayout(t)
	_, srv, creds, region := newSyncTestServer(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	cfg := mustPeerConfig(ts, creds, region)
	repeat := func(s string) []byte {
		return bytes.Repeat([]byte(s), 4096)
	}
	body := [][]byte{repeat("prefix for verification "), repeat("second expected member! "), repeat("third later data member ")}
	wrong := repeat("wrong digest but valid! ")
	if len(wrong) != len(body[1]) || bytes.Equal(wrong, body[1]) {
		t.Fatal("control must be a different valid equal-length decoded body")
	}
	encode := func(data []byte) []byte {
		var b bytes.Buffer
		w, e := flate.NewWriter(&b, flate.BestSpeed)
		mustOK(t, e)
		_, e = w.Write(data)
		mustOK(t, e)
		mustOK(t, w.Close())
		return b.Bytes()
	}
	makeWire := func(bad bool) ([][]byte, []nativeStreamRecord) {
		recs, _ := fb08StreamRecords(body)
		wire := make([][]byte, len(body))
		for i, data := range body {
			if bad && i == 1 {
				data = wrong
			}
			wire[i] = encode(data)
			recs[i].codec, recs[i].wire = packCodecDeflate, uint32(len(wire[i]))
		}
		return wire, recs
	}
	run := func(payloads [][]byte, recs []nativeStreamRecord) error {
		return postNativeStream(t.Context(), cfg, recs, func(_ context.Context, emit func(int, []byte) error) error {
			for i, payload := range payloads {
				if err := emit(i, payload); err != nil {
					return err
				}
			}
			return nil
		})
	}
	wire, recs := makeWire(true)
	if e := run(wire, recs); e == nil {
		t.Fatal("decoded content digest mismatch was not rejected")
	}
	got, e := srv.store.casRead(recs[0].sum)
	mustOK(t, e)
	if !bytes.Equal(got, body[0]) {
		t.Fatal("verified compressed prefix was not retained exactly")
	}
	for _, x := range recs[1:] {
		if _, e := srv.store.casStat(x.sum); !os.IsNotExist(e) {
			t.Fatalf("unverified suffix unexpectedly visible: %v", e)
		}
	}
	wire, recs = makeWire(false)
	mustOK(t, run(wire, recs))
	for i, x := range recs {
		got, e := srv.store.casRead(x.sum)
		mustOK(t, e)
		if !bytes.Equal(got, body[i]) {
			t.Fatal("retry changed a signed member")
		}
	}
	t.Log("MA3486 exact: protected verified compressed prefix and exact subsequent valid retry")
}
