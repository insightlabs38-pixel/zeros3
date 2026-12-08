package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestMA648ExactDiskCacheReopen(t *testing.T) {
	for _, n := range []int{128, 4096, 12288} {
		t.Run(fmt.Sprintf("%d-files", n), func(t *testing.T) {
			dir := t.TempDir()
			var stats remoteStats
			const limit = 512 << 20
			initial := openRemoteDiskCache(dir, limit, &stats)
			if initial == nil {
				t.Fatal("owned cache not open")
			}
			name := func(j int) string { return fmt.Sprintf("old-%06d.rpc", j) }
			page := func(j int) []byte { return genRandomBytes(int64(j)+648, int(remotePageBytes)) }
			for j := range n {
				initial.put(name(j), 0, page(j))
			}
			if stats.DiskWrites.Load() != int64(n) {
				t.Fatal("physically incomplete cache fixture")
			}
			initial.close()
			paths, e := os.ReadDir(dir)
			mustOK(t, e)
			if len(paths) != n {
				t.Fatal("cache fixture wrong count")
			}
			var physical int64
			for _, p := range paths {
				fi, e := os.Lstat(filepath.Join(dir, p.Name()))
				mustOK(t, e)
				physical += fi.Sys().(*syscall.Stat_t).Blocks * 512
			}
			if physical <= 0 || physical > limit {
				t.Fatal("fixture physically outside budget")
			}
			var ns, enum, receipt, allocation, objects []int64
			for range 6 {
				junk := filepath.Join(dir, "owned-new-scratch")
				mustOK(t, os.WriteFile(junk, []byte("owned non-cache tester"), 0600))
				var readDir, account time.Duration
				receiveStartup648 = func(d, a time.Duration, count int) {
					if count != n+1 {
						t.Fatal("unexpected startup directory entries")
					}
					readDir, account = d, a
				}
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				start := time.Now()
				c := openRemoteDiskCache(dir, limit, &stats)
				took := time.Since(start)
				runtime.ReadMemStats(&m1)
				receiveStartup648 = nil
				if c == nil || c.used != physical || len(c.files) != 0 || c.open != 0 {
					t.Fatal("physical budget or lazy handles changed on open")
				}
				if _, e := os.Lstat(junk); !os.IsNotExist(e) {
					t.Fatal("native owned debris was not cleared")
				}
				for j := 0; j < n; j += max(1, n/16) {
					want := page(j)
					got, ok := c.get(name(j), 0, len(want))
					if !ok || !bytes.Equal(got, want) {
						t.Fatalf("unreadable reopened cache data %d", j)
					}
				}
				c.close()
				ns = append(ns, took.Nanoseconds())
				enum = append(enum, readDir.Nanoseconds())
				receipt = append(receipt, account.Nanoseconds())
				allocation = append(allocation, int64(m1.TotalAlloc-m0.TotalAlloc))
				objects = append(objects, int64(m1.Mallocs-m0.Mallocs))
			}
			slices.Sort(ns)
			slices.Sort(enum)
			slices.Sort(receipt)
			slices.Sort(allocation)
			slices.Sort(objects)
			t.Logf("MA648 files=%d physical=%d ns=%v dirNS=%v receiptNS=%v alloc=%v objects=%v exact=true", n, physical, ns, enum, receipt, allocation, objects)
		})
	}
}
