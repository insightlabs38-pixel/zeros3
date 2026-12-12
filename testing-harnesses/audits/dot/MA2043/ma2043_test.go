package main

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestMA2043CoalesceConcurrentFirstSignedCacheOpen(t *testing.T) {
	root := os.Getenv("MA2043_EXT4")
	if root == "" {
		t.Fatal("explicit ext4 required")
	}
	r := newDF22Remote(t)
	disk, mem := remoteDiskCacheBytes, remoteCacheBytes
	defer func() { remoteDiskCacheBytes, remoteCacheBytes = disk, mem }()
	remoteCacheBytes = 4 << 20
	for _, prior := range []int{1024} {
		for _, readers := range []int{1, 8, 16} {
			for rep := range 3 {
				for step := range 2 {
					gate := (rep+step)%2 == 1
					ma2043InitEnabled.Store(gate)
					remoteDiskCacheBytes = 0
					dir, want := auditExt4Setup(t, r, fmt.Sprintf("cache-open-%d-%d-r%d-%t", prior, readers, rep, gate), 16, 0, root)
					var fs syscall.Statfs_t
					if e := syscall.Statfs(dir, &fs); e != nil || fs.Type != 0xef53 {
						t.Fatalf("ext4 %#x %v", fs.Type, e)
					}
					closeRemoteStore(dir)
					cacheDir := filepath.Join(dir, remoteDiskCacheDir)
					if e := os.MkdirAll(cacheDir, 0700); e != nil {
						t.Fatal(e)
					}
					for i := range prior {
						p := filepath.Join(cacheDir, fmt.Sprintf("old-%05d.rpc", i))
						if e := os.WriteFile(p, make([]byte, 4096), 0600); e != nil {
							t.Fatal(e)
						}
					}
					remoteDiskCacheBytes = 24 << 20
					first := ma2043Opened.Load()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					preHTTP := ma2043Opened.Load()
					f, sign := newTestServerAndSignerFor(t, s)
					front := httptest.NewServer(f)
					keys := slices.Sorted(maps.Keys(want))
					open := make(chan struct{})
					errs := make(chan error, readers)
					var wg sync.WaitGroup
					for _, k := range keys[:readers] {
						wg.Go(func() {
							<-open
							reply := doSignedRequest(t, front.Client(), front.URL, sign, http.MethodGet, "/b/"+k, nil, map[string]string{"Range": "bytes=4096-8191"})
							got, e := io.ReadAll(reply.Body)
							reply.Body.Close()
							if e != nil || reply.StatusCode != http.StatusPartialContent || !bytes.Equal(got, want[k][4096:8192]) {
								errs <- fmt.Errorf("signed %s status=%d error=%v", k, reply.StatusCode, e)
							}
						})
					}
					now := time.Now()
					close(open)
					wg.Wait()
					elapsed := time.Since(now)
					close(errs)
					for e := range errs {
						t.Fatal(e)
					}
					final := ma2043Opened.Load()
					if gate && final-first != 1 {
						t.Fatalf("gate opened %d disk caches", final-first)
					}
					rs, e := remoteStoreFor(dir)
					if e != nil {
						t.Fatal(e)
					}
					df80Idle(t, rs)
					end := rs.snapshot()
					if end.GetBytes <= 0 || final-first == 0 {
						t.Fatal("no genuine cold cache open or remote data")
					}
					front.Close()
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					closeRemoteStore(dir)
					t.Logf("MA2043 row prior=%d readers=%d rep=%d gate=%t opened_before_http=%d opened_first_http=%d signed_gets=%d signed_bytes=%d elapsed_ns=%d", prior, readers, rep, gate, preHTTP-first, final-preHTTP, end.Gets, end.GetBytes, elapsed.Nanoseconds())
				}
			}
		}
	}
}
