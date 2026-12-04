package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
)

func TestMA22RetainedSnapshot(t *testing.T) {
	for rep := range 3 {
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		rows := 16 << 10
		out := make([]*snapshotIndex, 8)
		for i := range out {
			v, e := newSnapshotIndex("id", ma22Snapshot(rows), nil)
			if e != nil {
				t.Fatal(e)
			}
			out[i] = v
		}
		runtime.GC()
		runtime.ReadMemStats(&after)
		fmt.Printf("HEAP,%d,%d,%d,%d,%d\n", rep, len(out), rows, int64(after.Alloc)-int64(before.Alloc), int64(after.HeapObjects)-int64(before.HeapObjects))
		runtime.KeepAlive(out)
	}
}
func BenchmarkMA22PeerShaped(b *testing.B) {
	for _, want := range []struct{ decl, body int }{
		{8 << 10, 8 << 10}, {64 << 10, 64 << 10}, {256 << 10, 256 << 10}, {256 << 10, 111}, {256 << 10, 4096},
	} {
		b.Run(fmt.Sprintf("%d/%d", want.decl, want.body), func(b *testing.B) {
			p := bytes.Repeat([]byte{52}, want.body)
			b.ReportAllocs()
			for b.Loop() {
				data, e := readPeerBody(&http.Response{ContentLength: int64(want.decl), Body: io.NopCloser(bytes.NewReader(p))}, 1<<20)
				if e != nil || len(data) != len(p) {
					b.Fatal(e, len(data))
				}
				ma22Sink = data
			}
		})
	}
}
func BenchmarkMA22WorkerLoopback(b *testing.B) {
	for _, w := range []int{1, 4} {
		b.Run(fmt.Sprint(w), func(b *testing.B) {
			s, e := OpenStore(b.TempDir())
			if e != nil {
				b.Fatal(e)
			}
			defer s.Close()
			creds := Credentials{AccessKeyID: "ma22-local", SecretAccessKey: "fixture-only"}
			srv := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			defer srv.Close()
			cfg := syncClientConfig{Endpoint: srv.URL, Region: "us-east-1", Creds: creds, HTTPClient: srv.Client()}
			data := bytes.Repeat([]byte("MA22 verified local transfer fixture"), 1720)
			sum, e := s.casWrite(data)
			if e != nil {
				b.Fatal(e)
			}
			path := fmt.Sprintf("%s%x", zeros3SyncChunksPrefix, sum)
			items := make([]transferWork, 24)
			for i := range items {
				items[i] = transferWork{SHA256: fmt.Sprintf("%x", sum), Length: int64(len(data)), Do: func(ctx context.Context) error {
					resp, p, e := cfg.signAndDo(ctx, http.MethodGet, path, nil, nil)
					if e != nil {
						return e
					}
					if resp.StatusCode != 200 || sha256.Sum256(p) != sum {
						return fmt.Errorf("native transfer: %d, %d", resp.StatusCode, len(p))
					}
					return nil
				}}
			}
			b.ReportAllocs()
			b.SetBytes(int64(len(items) * len(data)))
			for b.Loop() {
				out := runTransferWorkers(context.Background(), w, items, true)
				if e := firstTransferError(out); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
