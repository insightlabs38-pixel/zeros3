package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestMA650ReopenedEvictionClean(t *testing.T) {
	for _, n := range []int{128, 1024, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			var stats remoteStats
			initial := openRemoteDiskCache(dir, 512<<20, &stats)
			if initial == nil {
				t.Fatal("scratch cache unavailable")
			}
			page := genRandomBytes(650, int(remotePageBytes))
			name := func(i int) string { return fmt.Sprintf("old-%06d.rpc", i) }
			for i := range n {
				initial.put(name(i), 0, page)
			}
			initial.close()
			if stats.DiskWrites.Load() != int64(n) {
				t.Fatal("seed writes incomplete")
			}
			getBlocks := func(name string) int64 {
				var st syscall.Stat_t
				mustOK(t, syscall.Stat(filepath.Join(dir, name), &st))
				return st.Blocks * 512
			}
			block := getBlocks(name(0))
			var before int64
			for i := range n {
				v := getBlocks(name(i))
				if v != block || v <= 0 {
					t.Fatal("incomparable seed block geometry")
				}
				before += v
			}
			limit := before - initial.slot()
			var active remoteStats
			c := openRemoteDiskCache(dir, limit, &active)
			defer c.close()
			if c.used != before || len(c.files) != 0 {
				t.Fatal("not a clean restart")
			}
			keep := "write-000001.rpc"
			c.put(keep, 0, page)
			nRemoved := int((before - limit*9/10 + block - 1) / block)
			if active.DiskWrites.Load() != 1 || active.DiskEvictions.Load() != int64(nRemoved) || c.used != before-int64(nRemoved)*block+c.slot() || c.used > limit {
				t.Fatalf("wrong removal/accounting writes=%d evictions=%d want=%d account=%d", active.DiskWrites.Load(), active.DiskEvictions.Load(), nRemoved, c.used)
			}
			var physical int64
			for i := range n {
				if i < nRemoved {
					if _, err := os.Stat(filepath.Join(dir, name(i))); !os.IsNotExist(err) {
						t.Fatalf("wrong ordered victim %d", i)
					}
				} else {
					physical += getBlocks(name(i))
				}
			}
			physical += getBlocks(keep)
			for _, x := range []string{name(nRemoved), name(n - 1), keep} {
				got, ok := c.get(x, 0, len(page))
				if !ok || !bytes.Equal(got, page) {
					t.Fatalf("CRC/payload mismatch %s", x)
				}
			}
			if physical != c.used-c.slot()+getBlocks(keep) {
				t.Fatalf("survivor physical=%d usage=%d", physical, c.used)
			}
		})
	}
}
