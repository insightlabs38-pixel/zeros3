package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func cachePhysical656(t *testing.T, dir string) (int64, int) {
	t.Helper()
	es, err := os.ReadDir(dir)
	mustOK(t, err)
	var bytes int64
	for _, e := range es {
		var st syscall.Stat_t
		mustOK(t, syscall.Stat(filepath.Join(dir, e.Name()), &st))
		bytes += st.Blocks * 512
	}
	return bytes, len(es)
}
func TestMA656NativeSparseAndDensePressure(t *testing.T) {
	for _, mode := range []string{"one-page-per-file", "many-pages-per-file", "stride-four-pages"} {
		for _, cap := range []int64{4 << 20, 16 << 20, 64 << 20} {
			t.Run(fmt.Sprintf("%s/%d", mode, cap>>20), func(t *testing.T) {
				dir := t.TempDir()
				var stats remoteStats
				c := openRemoteDiskCache(dir, cap, &stats)
				if c == nil {
					t.Fatal("native store cache unavailable")
				}
				blob := genRandomBytes(656, int(remotePageBytes))
				per, stride := 1, 1
				if mode != "one-page-per-file" {
					per = 64
				}
				if mode == "stride-four-pages" {
					stride = 4
				}
				pages := int((cap + cap/4) / c.slot())
				var last string
				var final int64
				for i := range pages {
					last = fmt.Sprintf("bounded-%08d.rpc", i/per)
					final = int64(i % per * stride)
					c.put(last, final, blob)
				}
				logical := c.bytes()
				physical, files := cachePhysical656(t, dir)
				if logical <= 0 || physical <= 0 || stats.DiskWrites.Load() <= 0 || stats.DiskEvictions.Load() <= 0 || files == 0 {
					t.Fatal("fixture did not exert real cache pressure")
				}
				b, ok := c.get(last, final, len(blob))
				if !ok || !bytes.Equal(b, blob) {
					t.Fatal("live cache CRC or data not exact")
				}
				c.close()
				reopen := openRemoteDiskCache(dir, cap, &stats)
				defer reopen.close()
				if reopen.bytes() != physical {
					t.Fatalf("reopened charge=%d physical=%d", reopen.bytes(), physical)
				}
				t.Logf("MA656 mode=%s cap=%d logical=%d physical=%d reopen=%d files=%d writes=%d evictions=%d exact=true", mode, cap, logical, physical, reopen.bytes(), files, stats.DiskWrites.Load(), stats.DiskEvictions.Load())
			})
		}
	}
}
func TestMA656NativeSignedVerifyPressure(t *testing.T) {
	useProductionLayout(t)
	for _, cap := range []int64{4 << 20, 16 << 20, 64 << 20} {
		t.Run(fmt.Sprint(cap>>20), func(t *testing.T) {
			r := newDF22Remote(t)
			remoteDiskCacheBytes = cap
			root, bodies := df22Store(t, 24, 1_200_000)
			s := df23Offload(t, root, r, "")
			defer s.Close()
			rs, err := remoteStoreFor(root)
			mustOK(t, err)
			if rs.disk == nil {
				t.Fatal("cache lane unavailable")
			}
			v, err := s.Verify(true)
			mustOK(t, err)
			if !v.OK() {
				t.Fatalf("signed proof failed %+v", v)
			}
			before := rs.snapshot()
			p, n := cachePhysical656(t, rs.disk.dir)
			time.Sleep(20 * time.Millisecond)
			after := rs.snapshot()
			p2, n2 := cachePhysical656(t, rs.disk.dir)
			if after.DiskWrites != before.DiskWrites || p2 != p || n2 != n {
				t.Fatalf("proof census still changing at quiescence")
			}
			if after.GetBytes <= 0 || after.DiskWrites <= 0 || after.DiskBytes <= 0 || p <= 0 {
				t.Fatal("verify pressure fixture did not use actual remote cache")
			}
			df22ReadAll(t, s, bodies)
			t.Logf("MA656 signed cap=%d charged=%d physical=%d files=%d writes=%d evicts=%d remote=%d exact=true", cap, after.DiskBytes, p, n, after.DiskWrites, after.DiskEvictions, after.GetBytes)
		})
	}
}
