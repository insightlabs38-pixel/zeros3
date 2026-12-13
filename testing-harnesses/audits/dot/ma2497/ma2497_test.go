package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func TestMA2497SignedMetadataHeavyReplication(t *testing.T) {
	_, src, _, dst, creds, region := newReplicateTestServerPair(t)
	mustCreateReplicateBucket(t, src, "src")
	mustCreateReplicateBucket(t, dst, "dst")
	a := httptest.NewServer(v1OnlyHandler(src))
	defer a.Close()
	b := httptest.NewServer(v1OnlyHandler(dst))
	defer b.Close()
	defer func() { ma2497Mode = 0 }()
	for _, n := range []int{320, 8192} {
		key := fmt.Sprintf("source-%d", n)
		chunk := b4Body(2497+n, 257)
		sum, e := src.store.casWrite(chunk)
		mustOK(t, e)
		ir := hex.EncodeToString(sum[:])
		content := bytes.Repeat(chunk, n)
		whole := sha256.Sum256(content)
		refs := make([]chunkRef, n)
		for i := range refs {
			refs[i] = chunkRef{SHA256: ir, Length: int64(len(chunk))}
		}
		m := buildManifestV1FromRefs(refs, int64(len(content)), whole, "replicate-fixture", "application/octet-stream", nil)
		id, manifest, e := src.store.publishManifest(m)
		mustOK(t, e)
		_, e = src.store.commitObjectRoot("src", key, id, manifest, m)
		mustOK(t, e)
		cfg := replicateConfig{
			Source: syncClientConfig{Endpoint: a.URL, Bucket: "src", Key: key, Creds: creds, Region: region, HTTPClient: a.Client()},
			Dest:   syncClientConfig{Endpoint: b.URL, Bucket: "dst", Key: "prime-" + key, Creds: creds, Region: region, HTTPClient: b.Client()},
		}
		seed, e := replicateObject(cfg)
		mustOK(t, e)
		if seed.UniqueChunksUploaded != 1 {
			t.Fatal("need one initial payload transfer")
		}
		for rep := range 5 {
			for j := range 3 {
				mode := (rep + j) % 3
				ma2497Mode = mode
				cfg.Dest.Key = fmt.Sprintf("copy-%d-%d-%d", n, rep, mode)
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				enc := ma2497Encode.Load()
				start := time.Now()
				report, e := replicateObject(cfg)
				elapsed := time.Since(start).Nanoseconds()
				mustOK(t, e)
				runtime.ReadMemStats(&after)
				ns := ma2497Encode.Load() - enc
				if ns <= 0 || report.TotalChunks != n || report.ChunksReused != n || report.UploadedBytes != 0 {
					t.Fatalf("wrong metadata-only replication stats: %+v", report)
				}
				_, exact, e := dst.store.GetObject("dst", cfg.Dest.Key)
				mustOK(t, e)
				if !bytes.Equal(exact, content) {
					t.Fatal("duplicated result differs")
				}
				t.Logf("MA2497 row refs=%d rep=%d mode=%d ns=%d encode_ns=%d allocated=%d allocs=%d", n, rep, mode, elapsed, ns, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
			}
		}
	}
}
