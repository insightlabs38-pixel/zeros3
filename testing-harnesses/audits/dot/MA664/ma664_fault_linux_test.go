package main

import (
	"bytes"
	"errors"
	"os"
	"syscall"
	"testing"
)

func cache664(t *testing.T, limit int64) (*remoteDiskCache, *remoteStats) {
	t.Helper()
	concurrentReceipts660 = true
	t.Cleanup(func() {
		concurrentReceipts660 = false
		cacheSpare664 = cacheSpare
		cacheWrite664 = (*os.File).WriteAt
		cacheStat664 = (*os.File).Stat
	})
	stats := new(remoteStats)
	c := openRemoteDiskCache(t.TempDir(), limit, stats)
	if c == nil {
		t.Fatal("cache unavailable")
	}
	t.Cleanup(c.close)
	return c, stats
}
func exact664(t *testing.T, c *remoteDiskCache) {
	t.Helper()
	d, err := os.ReadDir(c.dir)
	if err != nil {
		t.Fatal(err)
	}
	var actual int64
	for _, e := range d {
		i, err := e.Info()
		if err != nil {
			t.Fatal(err)
		}
		actual += i.Sys().(*syscall.Stat_t).Blocks * 512
	}
	if c.used != actual || c.pending660 != 0 || actual > c.limit {
		t.Fatalf("charge=%d actual=%d pending=%d limit=%d", c.used, actual, c.pending660, c.limit)
	}
}
func TestMA664SimulatedFloorKeepsAndReleases(t *testing.T) {
	for _, allow := range []bool{false, true} {
		name := "still-low"
		if allow {
			name = "recovered"
		}
		t.Run(name, func(t *testing.T) {
			c, s := cache664(t, 8<<20)
			data := genRandomBytes(664, int(remotePageBytes))
			for _, file := range []string{"old.rpc", "next.rpc", "newer.rpc", "keep.rpc"} {
				c.put(file, 0, data)
			}
			exact664(t, c)
			before := c.bytes()
			probes := 0
			cacheSpare664 = func(_ string, n int64) bool {
				probes++
				if n <= 0 {
					t.Fatal("missing reservation")
				}
				return allow && probes > 1
			}
			c.put("keep.rpc", 1, data)
			if probes != 2 || s.DiskEvictions.Load() < 2 || s.DiskWrites.Load() != 4+map[bool]int64{true: 1, false: 0}[allow] || s.DiskSkips.Load() != map[bool]int64{true: 0, false: 1}[allow] {
				t.Fatalf("calls=%d evictions=%d writes=%d skips=%d", probes, s.DiskEvictions.Load(), s.DiskWrites.Load(), s.DiskSkips.Load())
			}
			if c.bytes() >= before {
				t.Fatalf("cache failed to release physical bytes: %d -> %d", before, c.bytes())
			}
			if got, ok := c.get("keep.rpc", 0, len(data)); !ok || !bytes.Equal(got, data) {
				t.Fatal("kept page changed")
			}
			if got, ok := c.get("keep.rpc", 1, len(data)); ok != allow || (ok && !bytes.Equal(got, data)) {
				t.Fatal("unexpected result after controlled space check")
			}
			exact664(t, c)
		})
	}
}
func TestMA664PartialWriteAndStatFailureReceipts(t *testing.T) {
	c, s := cache664(t, 4<<20)
	data := genRandomBytes(665, int(remotePageBytes))
	c.put("pack.rpc", 0, data)
	baseline := c.bytes()
	cacheWrite664 = func(f *os.File, buf []byte, off int64) (int, error) {
		n, e := f.WriteAt(buf[:len(buf)/2], off)
		if e != nil {
			return n, e
		}
		return n, syscall.ENOSPC
	}
	c.put("pack.rpc", 2, data)
	if s.DiskWrites.Load() != 1 || c.bytes() <= baseline {
		t.Fatal("partial write was admitted as success or left uncharged")
	}
	if _, ok := c.get("pack.rpc", 2, len(data)); ok {
		t.Fatal("uncommitted partial page read as present")
	}
	if got, ok := c.get("pack.rpc", 0, len(data)); !ok || !bytes.Equal(got, data) {
		t.Fatal("old page changed")
	}
	exact664(t, c)
	cacheWrite664 = (*os.File).WriteAt
	cacheStat664 = func(*os.File) (os.FileInfo, error) { return nil, errors.New("injected stat failure") }
	c.put("pack.rpc", 2, data)
	fallback := c.bytes()
	i, e := os.Stat(c.dir + "/pack.rpc")
	if e != nil {
		t.Fatal(e)
	}
	if actual := i.Sys().(*syscall.Stat_t).Blocks * 512; fallback < actual || fallback > c.limit || c.pending660 != 0 {
		t.Fatalf("fallback=%d actual=%d pending=%d", fallback, actual, c.pending660)
	}
	cacheStat664 = (*os.File).Stat
	c.put("pack.rpc", 2, data)
	exact664(t, c)
	if got, ok := c.get("pack.rpc", 2, len(data)); !ok || !bytes.Equal(got, data) {
		t.Fatal("retry did not replace partial bytes")
	}
}
