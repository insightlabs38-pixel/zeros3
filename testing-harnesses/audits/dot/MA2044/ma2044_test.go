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
	"syscall"
	"testing"
	"time"
)

func TestMA2044FirstSignedReadOverfullPersistentCache(t *testing.T) {
	root := os.Getenv("MA2044_EXT4")
	if root == "" {
		t.Fatal("explicit ext4 required")
	}
	r := newDF22Remote(t)
	oldDisk, oldMem := remoteDiskCacheBytes, remoteCacheBytes
	defer func() { remoteDiskCacheBytes, remoteCacheBytes = oldDisk, oldMem; ma2044Batch.Store(false) }()
	remoteCacheBytes = 1 << 20
	for _, n := range []int{1024, 4096} {
		for rep := range 2 {
			for _, batch := range []bool{rep%2 != 0, rep%2 == 0} {
				name := fmt.Sprintf("overfull-%d-r%d-b%t", n, rep, batch)
				t.Run(name, func(t *testing.T) {
					remoteDiskCacheBytes = 0
					dir, want := auditExt4Setup(t, r, name, 8, 0, root)
					closeRemoteStore(dir)
					cachePath := filepath.Join(dir, remoteDiskCacheDir)
					if e := os.MkdirAll(cachePath, 0700); e != nil {
						t.Fatal(e)
					}
					var fs syscall.Statfs_t
					if e := syscall.Statfs(cachePath, &fs); e != nil || fs.Type != 0xef53 {
						t.Fatalf("ext4 required %x %v", fs.Type, e)
					}
					p := make([]byte, 4096)
					for j := range n {
						if e := os.WriteFile(filepath.Join(cachePath, fmt.Sprintf("old-%05d.rpc", j)), p, 0600); e != nil {
							t.Fatal(e)
						}
					}
					remoteDiskCacheBytes = int64(n) * 4096 / 2
					ma2044Batch.Store(batch)
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					front, sign := newTestServerAndSignerFor(t, s)
					app := httptest.NewServer(front)
					defer app.Close()
					k := slices.Sorted(maps.Keys(want))[0]
					begin := time.Now()
					a := ma2044Scans.Load()
					resp := doSignedRequest(t, app.Client(), app.URL, sign, http.MethodGet, "/b/"+k, nil, map[string]string{"Range": "bytes=4096-8191"})
					got, e := io.ReadAll(resp.Body)
					resp.Body.Close()
					elapsed := time.Since(begin)
					if e != nil || resp.StatusCode != http.StatusPartialContent || !bytes.Equal(got, want[k][4096:8192]) {
						t.Fatalf("signed exact failed status %d err %v", resp.StatusCode, e)
					}
					rs, e := remoteStoreFor(dir)
					if e != nil {
						t.Fatal(e)
					}
					df80Idle(t, rs)
					c := rs.snapshot()
					scans := ma2044Scans.Load() - a
					if c.DiskEvictions < int64(n/2) || c.Gets != 1 || c.GetBytes != remotePageBytes || scans < 1 {
						t.Fatalf("unexpected cold startup flow %+v scans %d", c, scans)
					}
					files, e := os.ReadDir(cachePath)
					if e != nil {
						t.Fatal(e)
					}
					for _, entry := range files {
						if entry.Name() == fmt.Sprintf("old-%05d.rpc", 0) {
							t.Fatal("oldest capacity victim survived")
						}
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					closeRemoteStore(dir)
					t.Logf("MA2044 row files=%d rep=%d batch=%t scans=%d evictions=%d bytes_after=%d get_bytes=%d cold_ns=%d",
						n, rep, batch, scans, c.DiskEvictions, c.DiskBytes, c.GetBytes, elapsed.Nanoseconds())
				})
			}
		}
	}
}
