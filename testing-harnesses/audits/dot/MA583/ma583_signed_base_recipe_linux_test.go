package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA583SignedStructuredBaseRecipe(t *testing.T) {
	gi, paths := os.Getenv("MA522_DATA"), os.Getenv("MA550_DATA")
	if gi == "" || paths == "" {
		t.Fatal("require pinned native input sets")
	}
	for _, cfg := range []struct{ base, alt string }{
		{filepath.Join(gi, "gisette-dict-1024-snappy-v2.parquet"), filepath.Join(gi, "gisette-dict-1024-none-v2.parquet")},
		{filepath.Join(paths, "curl-paths-arrow.parquet"), filepath.Join(paths, "curl-paths-duckdb.parquet")},
	} {
		t.Run(filepath.Base(cfg.base), func(t *testing.T) {
			a, e := os.ReadFile(cfg.base)
			mustOK(t, e)
			alt, e := os.ReadFile(cfg.alt)
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("base", a)
			h := sha256.Sum256(a)
			root, _, e := l.s.repConstructAt(l.man("base"), nil, nil, 0, true)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			src.close()
			mustOK(t, e)
			if call.Rep.Kind != repKindParquet || call.Rep.Size != int64(len(a)) {
				t.Fatal("wrong base kind")
			}
			ctx := context.Background()
			rec := &authRecord{SHA: h, Size: int64(len(a)), Gen: 1, Form: authFormRep, Root: root}
			_, _, e = l.s.authProveContext(ctx, rec, nil, 0)
			mustOK(t, e)
			mustOK(t, l.s.authPublish(rec))
			var tiled []byte
			for j := range 32 {
				at := int64((j*11)%32) * int64(len(a)-2048) / 32
				tiled = append(tiled, a[at:at+2048]...)
			}
			values := []struct {
				label string
				data  []byte
			}{{"adjacent", a[4096 : 4096+(64<<10)]}, {"tiled", tiled}, {"writer-control", alt}}
			creds := Credentials{AccessKeyID: "audit-fixture-key", SecretAccessKey: "ephemeral-local-test-only"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: defaultRegion}
			var calls, bytesRead, chunks atomic.Int64
			old := repSourceObserver
			repSourceObserver = func(st repReadStats, _ repCodecTrace) {
				calls.Add(1)
				bytesRead.Add(st.LogicalBytes)
				chunks.Add(st.Chunks)
			}
			defer func() { repSourceObserver = old }()

			fallback := l.s.auth.fallbacks.Load()
			ts := httptest.NewServer(NewServer(l.s, creds, defaultRegion))
			defer ts.Close()

			for _, v := range values {
				l.put(v.label, v.data)
				envelope, refs, e := xdEncode([]xdSrc{{h, a}}, v.data, 64<<10)
				mustOK(t, e)
				if len(refs) != 1 {
					t.Fatalf("expected one declared base: got %d", len(refs))
				}
				pieces, e := l.s.authWritePieces(ctx, envelope)
				mustOK(t, e)
				sum := sha256.Sum256(v.data)
				rr := &authRecord{SHA: sum, Size: int64(len(v.data)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs, Pieces: pieces}
				_, _, e = l.s.authProveContext(ctx, rr, nil, 0)
				mustOK(t, e)
				mustOK(t, l.s.authPublish(rr))
				for _, n := range []int{1024, 4096, 8192, 16384} {
					calls.Store(0)
					bytesRead.Store(0)
					chunks.Store(0)
					runtime.GC()
					var mem0, mem1 runtime.MemStats
					runtime.ReadMemStats(&mem0)
					cpu0, t0 := ma483CPU(t), time.Now()
					const count = 16
					for i := range count {
						off := (i * 104729) % (len(v.data) - n + 1)
						if i == 1 {
							off = len(v.data) - n
						}
						r := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/"+v.label, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+n-1)})
						got, e := io.ReadAll(r.Body)
						r.Body.Close()
						mustOK(t, e)
						if r.StatusCode != http.StatusPartialContent || r.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", off, off+n-1, len(v.data)) || !bytes.Equal(got, v.data[off:off+n]) {
							t.Fatalf("exact signed byte range failed for %s off=%d n=%d", v.label, off, n)
						}
					}
					pc, wall := ma483CPU(t)-cpu0, time.Since(t0)
					runtime.ReadMemStats(&mem1)
					t.Logf("MA583 base=%s plan=%s sha=%x n=%d receipts=%d sources=%d chunkReads=%d sourceBytes=%d root=%x xdBytes=%d cpuNS=%d wallNS=%d allocB=%d allocs=%d", filepath.Base(cfg.base), v.label, sum, n, count, calls.Load(), chunks.Load(), bytesRead.Load(), root.Rep, len(envelope), pc.Nanoseconds(), wall.Nanoseconds(), mem1.TotalAlloc-mem0.TotalAlloc, mem1.Mallocs-mem0.Mallocs)
				}
			}
			ts.Close()
			if l.s.auth.fallbacks.Load() != fallback {
				t.Fatal("unexpected authority probe fallback")
			}
		})
	}
}
