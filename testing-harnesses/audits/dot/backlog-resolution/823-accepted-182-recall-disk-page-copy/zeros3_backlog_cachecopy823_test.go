package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func (r *remoteStore) stockFromCache823(key string, size int64, p []byte, off int64) (runs [][2]int64) {
	id, disk := r.diskID(key)
	gap, end := r.gapBytes(), off+int64(len(p))
	for at := off; at < end; {
		idx := at / remotePageBytes
		start := idx * remotePageBytes
		stop := min(start+remotePageBytes, size)
		next := min(stop, end)
		r.mu.Lock()
		var data []byte
		if pg := r.pages[remotePageKey{key, idx}]; pg != nil && pg.prev != nil {
			data = pg.data
		}
		r.mu.Unlock()
		if data == nil && disk {
			data, _ = r.disk.get(id, idx, int(stop-start), 0) // a recall is no sign of further use
		}
		if int64(len(data)) == stop-start {
			copy(p[at-off:next-off], data[at-start:])
		} else if k := len(runs) - 1; k >= 0 && at-off-runs[k][1] < gap {
			runs[k][1] = next - off
		} else {
			runs = append(runs, [2]int64{at - off, next - off})
		}
		at = next
	}
	return runs
}

func cpu823() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogCacheCopy823(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_823_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || int64(len(raw)) < 129*remotePageBytes {
		t.Fatal(e)
	}
	raw = raw[:128*remotePageBytes+197]
	size := int64(len(raw))
	const key = "owned-cache-fixture"
	for _, fixture := range []string{"full", "sparse", "mixed", "empty"} {
		t.Run(fixture, func(t *testing.T) {
			var originGets atomic.Int64
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
				if q.Method != http.MethodGet {
					http.Error(w, "test expects GET", http.StatusMethodNotAllowed)
					return
				}
				originGets.Add(1)
				http.ServeContent(w, q, key, time.Unix(1, 0), bytes.NewReader(raw))
			}))
			defer srv.Close()
			dir := t.TempDir()
			r := newRemoteStore(remoteConfig{StoreID: "owned-copy823", Endpoint: srv.URL, Bucket: "b", Region: "us-east-1"})
			r.creds = Credentials{AccessKeyID: "TESTOWNED", SecretAccessKey: "owned-test-credential-not-real"}
			defer func() {
				if r != nil {
					r.close()
				}
			}()
			r.disk = openRemoteDiskCache(dir, 16<<20, &r.stats)
			if r.disk == nil {
				t.Fatal("native disk cache")
			}
			r.noteObject(remoteSidecar{Key: key, ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(raw))})
			id, ok := r.diskID(key)
			if !ok {
				t.Fatal("native cache id")
			}
			for i := int64(0); i < 129; i++ {
				if fixture == "empty" || fixture == "sparse" && i%3 != 0 {
					continue
				}
				r.disk.put(id, i, raw[i*remotePageBytes:min(size, (i+1)*remotePageBytes)], 5)
			}
			if fixture == "mixed" {
				r.seed(key, size, 0, raw[:8*remotePageBytes])
			}
			if fixture != "empty" {
				if data, ok := r.disk.get(id, 0, int(remotePageBytes), 0); !ok || !bytes.Equal(data, raw[:remotePageBytes]) {
					t.Fatal("actual disk residency")
				}
			}
			r.disk.setQuiet(id, 1)
			for _, span := range [][2]int64{{0, size}, {17, size - 33}, {remotePageBytes * 32, remotePageBytes * 64}, {size - 197, 197}} {
				off, n := span[0], span[1]
				a, b := make([]byte, n), make([]byte, n)
				runs0 := r.stockFromCache823(key, size, a, off)
				runs1 := r.fromCache(key, size, b, off)
				if !reflect.DeepEqual(runs0, runs1) {
					t.Fatal("same missing runs", fixture, span, runs0, runs1)
				}
				before := originGets.Load()
				for _, g := range runs0 {
					if e = r.getInto(context.Background(), key, size, off+g[0], [][]byte{a[g[0]:g[1]]}, nil); e != nil {
						t.Fatal(e)
					}
				}
				g0 := originGets.Load() - before
				before = originGets.Load()
				var have atomic.Bool
				ctx := context.WithValue(context.Background(), remoteHaveKey{}, &have)
				if e = r.readAtCtx(ctx, key, size, b, off, false); e != nil {
					t.Fatal(e)
				}
				g1 := originGets.Load() - before
				if !bytes.Equal(a, b) || !bytes.Equal(b, raw[off:off+n]) || g0 != g1 {
					t.Fatal("native exact reconstructed read/count", fixture, span, g0, g1)
				}
				t.Logf("cache823 fixture=%s off=%d n=%d missing_runs=%d origin_gets=%d", fixture, off, n, len(runs0), g1)
				if os.Getenv("ZEROS3_823_RACE_SMALL") == "" && n > 32768 {
					for rep := 0; rep < 6; rep++ {
						for j := 0; j < 2; j++ {
							m := (j + rep) % 2
							dst := make([]byte, n)
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							at := time.Now()
							cpu := cpu823()
							hits := r.stats.DiskHits.Load()
							miss := r.stats.DiskMisses.Load()
							var runs [][2]int64
							for q := 0; q < 16; q++ {
								if m == 0 {
									runs = r.stockFromCache823(key, size, dst, off)
								} else {
									runs = r.fromCache(key, size, dst, off)
								}
							}
							elapsed, used := time.Since(at), cpu823()-cpu
							dh, dm := r.stats.DiskHits.Load()-hits, r.stats.DiskMisses.Load()-miss
							runtime.ReadMemStats(&b)
							if !reflect.DeepEqual(runs, runs0) {
								t.Fatal("stable miss geometry")
							}
							t.Logf("cache823 fixture=%s off=%d n=%d rep=%d mode=%d diskhits=%d diskmiss=%d alloc=%d allocs=%d cpu=%s wall=%s", fixture, off, n, rep, m, dh, dm, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, used, elapsed)
						}
					}
				}
			}
			if fixture == "full" {
				var wg sync.WaitGroup
				for j := 0; j < 3; j++ {
					wg.Add(1)
					go func() {
						defer wg.Done()
						for k := 0; k < 8; k++ {
							off := int64(k) * remotePageBytes * 3
							dst := make([]byte, remotePageBytes*8)
							var have atomic.Bool
							if e := r.readAtCtx(context.WithValue(context.Background(), remoteHaveKey{}, &have), key, size, dst, off, false); e != nil || !bytes.Equal(dst, raw[off:off+int64(len(dst))]) {
								t.Error("concurrent owned read", e)
								return
							}
						}
					}()
				}
				for i := int64(0); i < 24; i++ {
					r.disk.drop(id, i)
					r.disk.put(id, i, raw[i*remotePageBytes:(i+1)*remotePageBytes], 5)
				}
				wg.Wait()
			}
			// Independent close/reopen: ordinary cache API still returns exact contents.
			r.disk.setQuiet(id, -1)
			r.close()
			r = nil
			var st remoteStats
			c := openRemoteDiskCache(dir, 16<<20, &st)
			if c == nil {
				t.Fatal("reopen native disk")
			}
			defer c.close()
			if fixture != "empty" {
				data, ok := c.get(id, 0, int(remotePageBytes), 1)
				if !ok || !bytes.Equal(data, raw[:remotePageBytes]) {
					t.Fatal("exact persisted cache page")
				}
			}
		})
	}
}
