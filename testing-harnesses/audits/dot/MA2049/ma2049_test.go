package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA2049ServingReadaheadIsolation(t *testing.T) {
	r := newDF22Remote(t)
	oldD, oldM := remoteDiskCacheBytes, remoteCacheBytes
	defer func() { remoteDiskCacheBytes, remoteCacheBytes = oldD, oldM }()
	remoteDiskCacheBytes, remoteCacheBytes = 0, 1<<20
	for _, family := range []string{"curl", "zstd"} {
		t.Run(family, func(t *testing.T) {
			dir, _, older := lr642Seed(t, family)
			df22Init(t, dir, r, "readahead-ab-"+family)
			var delay atomic.Int64
			backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
				if q.Method == http.MethodGet && q.Header.Get("Range") != "" {
					time.Sleep(time.Duration(delay.Load()) * time.Millisecond)
				}
				df38Forward(w, q, r.url)
			}))
			defer backend.Close()
			df38Repoint(t, dir, backend.URL)
			out, e := tierRebalance(dir, rebalanceOptions{Apply: true, Offload: true, Compress: true, TargetBytes: 512 << 10})
			if e != nil || out.Offload == nil || out.Offload.Packs < 2 {
				t.Fatalf("remote fixture %v %+v", e, out)
			}
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			var keys []string
			for k, b := range older {
				if len(b) > 512<<10 {
					keys = append(keys, k)
				}
			}
			slices.Sort(keys)
			keys = keys[:min(5, len(keys))]
			if len(keys) < 3 {
				t.Fatal("need retained release files")
			}
			for _, k := range keys {
				h := historyFor(t, s, "b", k)
				if len(h) < 2 {
					t.Fatal("need old history")
				}
				if _, _, e = s.RestoreObjectVersion("b", k, h[0].versionID); e != nil {
					t.Fatal(e)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			for _, pattern := range []struct {
				name    string
				size, n int
			}{{"sparse", 4096, 20}, {"clustered", 64 << 10, 18}, {"whole", 0, 5}} {
				for _, ms := range []int64{0, 30} {
					for rep := range 2 {
						for _, disable := range []bool{rep%2 != 0, rep%2 == 0} {
							closeRemoteStore(dir)
							delay.Store(ms)
							s, e = OpenStore(dir)
							if e != nil {
								t.Fatal(e)
							}
							rs, e := remoteStoreFor(dir)
							if e != nil {
								t.Fatal(e)
							}
							rs.ma2049NoAhead = disable
							f, sig := newTestServerAndSignerFor(t, s)
							front := httptest.NewServer(f)
							before := rs.snapshot()
							aheadBefore := rs.stats.Readaheads.Load()
							var durations []int64
							var clientBytes int64
							for i := range pattern.n {
								k := keys[i%len(keys)]
								check := older[k]
								h := map[string]string{}
								expected := http.StatusOK
								if pattern.size > 0 {
									var off int
									if pattern.name == "sparse" {
										off = (i*131253 + 4099) % (len(check) - pattern.size)
									} else {
										off = i / len(keys) * pattern.size
									}
									expected = http.StatusPartialContent
									h["Range"] = fmt.Sprintf("bytes=%d-%d", off, off+pattern.size-1)
									check = check[off : off+pattern.size]
								}
								now := time.Now()
								re := doSignedRequest(t, front.Client(), front.URL, sig, http.MethodGet, "/b/"+k, nil, h)
								got, e := io.ReadAll(re.Body)
								re.Body.Close()
								durations = append(durations, time.Since(now).Nanoseconds())
								if e != nil || re.StatusCode != expected || !bytes.Equal(got, check) {
									t.Fatalf("signed %s/%s %d %v", family, pattern.name, re.StatusCode, e)
								}
								clientBytes += int64(len(got))
							}
							df80Idle(t, rs)
							after := rs.snapshot()
							if after.GetBytes == before.GetBytes {
								t.Fatal("test did not reach actual signed backend")
							}
							front.Close()
							if e = s.Close(); e != nil {
								t.Fatal(e)
							}
							closeRemoteStore(dir)
							slices.Sort(durations)
							t.Logf("MA2049 row %s %s delay_ms=%d rep=%d disabled=%t requests=%d client_bytes=%d gets=%d wire=%d readahead=%d median_ns=%d p95_ns=%d",
								family, pattern.name, ms, rep, disable, pattern.n, clientBytes, after.Gets-before.Gets, after.GetBytes-before.GetBytes, rs.stats.Readaheads.Load()-aheadBefore, durations[len(durations)/2], durations[(95*len(durations)+99)/100-1])
						}
					}
				}
			}
		})
	}
}
