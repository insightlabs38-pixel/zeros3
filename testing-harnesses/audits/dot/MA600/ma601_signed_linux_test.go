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
	"runtime/metrics"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA601ConcurrentSignedRecipe(t *testing.T) {
	gi, paths := os.Getenv("MA522_DATA"), os.Getenv("MA550_DATA")
	if gi == "" || paths == "" {
		t.Fatal("require pinned native input sets")
	}
	for _, cfg := range []struct{ base, alt string }{
		{filepath.Join(gi, "gisette-dict-1024-snappy-v2.parquet"), filepath.Join(gi, "gisette-dict-1024-none-v2.parquet")},
		{filepath.Join(paths, "curl-paths-arrow.parquet"), filepath.Join(paths, "curl-paths-duckdb.parquet")},
		{filepath.Join(paths, "go-src-paths-arrow.parquet"), filepath.Join(paths, "go-src-paths-duckdb.parquet")},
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
			wide := filepath.Base(cfg.base) == "gisette-dict-1024-snappy-v2.parquet"
			if (len(call.Rep.Recipe) >= 32<<10) != wide {
				t.Fatal("did not exercise the preregistered narrow/wide gate")
			}

			ctx := context.Background()
			rec := &authRecord{SHA: h, Size: int64(len(a)), Gen: 1, Form: authFormRep, Root: root}
			_, _, e = l.s.authProveContext(ctx, rec, nil, 0)
			mustOK(t, e)
			mustOK(t, l.s.authPublish(rec))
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
			l.put("alternate", alt)
			envelope, refs, e := xdEncode([]xdSrc{{h, a}}, alt, 64<<10)
			mustOK(t, e)
			if len(refs) != 1 {
				t.Fatal("expected one declared base")
			}
			pieces, e := l.s.authWritePieces(ctx, envelope)
			mustOK(t, e)
			sum := sha256.Sum256(alt)
			rr := &authRecord{SHA: sum, Size: int64(len(alt)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs, Pieces: pieces}
			_, _, e = l.s.authProveContext(ctx, rr, nil, 0)
			mustOK(t, e)
			mustOK(t, l.s.authPublish(rr))
			fallback := l.s.auth.fallbacks.Load()
			ts := httptest.NewServer(NewServer(l.s, creds, defaultRegion))
			defer ts.Close()
			client := ts.Client()
			tr := client.Transport.(*http.Transport)
			tr.MaxIdleConnsPerHost = 16
			tr.MaxConnsPerHost = 16
			const n = 4096
			count := 96
			if !wide {
				count = 384
			}
			for _, workers := range []int{1, 4, 16} {
				tr.CloseIdleConnections()
				calls.Store(0)
				bytesRead.Store(0)
				chunks.Store(0)
				runtime.GC()
				var prior, post, ending runtime.MemStats
				runtime.ReadMemStats(&prior)
				stop := make(chan struct{})
				peak := make(chan uint64, 1)
				stat := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
				go func() {
					tick := time.NewTicker(2 * time.Millisecond)
					defer tick.Stop()
					var highest uint64
					for {
						metrics.Read(stat)
						highest = max(highest, stat[0].Value.Uint64())
						select {
						case <-stop:
							peak <- highest
							return
						case <-tick.C:
						}
					}
				}()
				start := make(chan struct{})
				var wg sync.WaitGroup
				var exact atomic.Int64
				latency := make([]int64, count)
				for w := range workers {
					wg.Add(1)
					go func() {
						defer wg.Done()
						<-start
						for i := w; i < count; i += workers {
							off := (i * 104729) % (len(alt) - n + 1)
							if i == 1 {
								off = len(alt) - n
							}
							one := time.Now()
							r := doSignedRequest(t, client, ts.URL, signer, http.MethodGet, "/b/alternate", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+n-1)})
							got, e := io.ReadAll(r.Body)
							r.Body.Close()
							if e != nil || r.StatusCode != http.StatusPartialContent || r.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", off, off+n-1, len(alt)) || !bytes.Equal(got, alt[off:off+n]) {
								t.Errorf("signed receipt did not match: off=%d size=%d err=%v", off, n, e)
								return
							}
							latency[i] = time.Since(one).Nanoseconds()
							exact.Add(1)
						}
					}()
				}
				cpu0, t0 := ma483CPU(t), time.Now()
				close(start)
				wg.Wait()
				cpu, wall := ma483CPU(t)-cpu0, time.Since(t0)
				close(stop)
				highest := <-peak
				runtime.ReadMemStats(&post)
				tr.CloseIdleConnections()
				runtime.GC()
				runtime.ReadMemStats(&ending)
				if exact.Load() != int64(count) {
					t.Fatal("receipt count mismatch")
				}
				slices.Sort(latency[:])
				t.Logf("MA601 base=%s workers=%d n=%d receipts=%d sources=%d chunkReads=%d sourceBytes=%d root=%x sha=%x xdBytes=%d cpuNS=%d wallNS=%d p95NS=%d allocB=%d deltaSampleHeap=%d deltaEndLive=%d", filepath.Base(cfg.base), workers, n, count, calls.Load(), chunks.Load(), bytesRead.Load(), root.Rep, sum, len(envelope), cpu.Nanoseconds(), wall.Nanoseconds(), latency[(95*count+99)/100-1], post.TotalAlloc-prior.TotalAlloc, int64(highest)-int64(prior.HeapAlloc), int64(ending.HeapAlloc)-int64(prior.HeapAlloc))
			}
			ts.Close()
			if l.s.auth.fallbacks.Load() != fallback {
				t.Fatal("unexpected authority probe fallback")
			}
		})
	}
}
