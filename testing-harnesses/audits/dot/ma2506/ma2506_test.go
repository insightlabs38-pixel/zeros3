package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA2506V1SignedLocalRanges(t *testing.T) {
	defer func() { ma2506Share = false }()
	corpus, e := os.ReadFile(filepath.Join(os.Getenv("LR735_FIXTURE"), "curl-8.24.0.tar.gz"))
	mustOK(t, e)
	file := filepath.Join(t.TempDir(), "body")
	mustOK(t, os.WriteFile(file, corpus, 0600))
	var shape syncStats
	for rep := range 4 {
		for j := range 3 {
			mode := (rep + j) % 3
			ma2506Share = mode == 2
			_, _, _, dst, creds, region := newReplicateTestServerPair(t)
			if e := dst.store.CreateBucket("dst"); e != nil {
				t.Fatal(e)
			}
			ts := httptest.NewServer(v1OnlyHandler(dst))
			a, b, c := ma2506Reopen.Load(), ma2506Guarded.Load(), ma2506SharedOpen.Load()
			cfg := syncClientConfig{Endpoint: ts.URL, Bucket: "dst", Key: "payload", Creds: creds, Region: region, HTTPClient: ts.Client(), LocalPath: file, Workers: 4}
			start := time.Now()
			got, e := syncFile(cfg)
			ns := time.Since(start).Nanoseconds()
			mustOK(t, e)
			reopen, guarded, opens := ma2506Reopen.Load()-a, ma2506Guarded.Load()-b, ma2506SharedOpen.Load()-c
			if mode == 2 {
				if reopen != 0 || opens != 1 || guarded != uint64(got.UniqueChunksUploaded) {
					t.Fatalf("shared reader mode not matched: %d/%d/%d", reopen, guarded, opens)
				}
			} else if reopen != uint64(got.UniqueChunksUploaded) || opens != 0 || guarded != 0 {
				t.Fatal("stock read mode unexpected")
			}
			if shape.TotalChunks == 0 {
				shape = got
			}
			if shape != got || got.UploadedBytes != int64(len(corpus)) || got.UniqueChunksUploaded <= 8 {
				t.Fatalf("native transfer statistics differ: %+v", got)
			}
			_, out, e := dst.store.GetObject("dst", "payload")
			mustOK(t, e)
			if !bytes.Equal(out, corpus) {
				t.Fatal("signed local upload result differs")
			}
			ts.Close()
			t.Logf("MA2506 row rep=%d arm=%d ns=%d chunks=%d opens=%d matched_reads=%d", rep, mode, ns, got.UniqueChunksUploaded, reopen+opens, guarded)
		}
	}
}
