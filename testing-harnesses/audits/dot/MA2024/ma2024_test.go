package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

type ma2024Sample struct {
	alloc   uint64
	cpu, ns int64
	rs      RemoteStatsSnapshot
}

func ma2024ReadSample(rs *remoteStore) ma2024Sample {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return ma2024Sample{m.TotalAlloc, r.Utime.Nano() + r.Stime.Nano(), time.Now().UnixNano(), rs.snapshot()}
}
func ma2024Output(t *testing.T, stage string, rep int, stock bool, a, b ma2024Sample) {
	t.Helper()
	t.Logf("MA2024 row stage=%s rep=%d stock=%t writes=%d gets=%d wire=%d alloc=%d cpu_ms=%.2f elapsed_ms=%.2f",
		stage, rep, stock, b.rs.DiskWrites-a.rs.DiskWrites, b.rs.Gets-a.rs.Gets, b.rs.GetBytes-a.rs.GetBytes, b.alloc-a.alloc, float64(b.cpu-a.cpu)/1e6, float64(b.ns-a.ns)/1e6)
}
func TestMA2024DiskWritesScratchExact(t *testing.T) {
	t.Setenv("TMPDIR", os.Getenv("MA2024_EXT4"))
	remote := newDF22Remote(t)
	oldDisk, oldMem := remoteDiskCacheBytes, remoteCacheBytes
	defer func() { remoteDiskCacheBytes, remoteCacheBytes = oldDisk, oldMem }()
	remoteCacheBytes = 1 << 20
	for rep := range 1 {
		for _, stock := range []bool{false} {

			remoteDiskCacheBytes = 0
			label := fmt.Sprintf("ma2024-%d-%t", rep, stock)
			dir, want := auditExt4Setup(t, remote, label, 12, 0, os.Getenv("MA2024_EXT4"))
			closeRemoteStore(dir)
			remoteDiskCacheBytes = 16 << 20
			var fs syscall.Statfs_t
			if e := syscall.Statfs(dir, &fs); e != nil || fs.Type != 0xef53 {
				t.Fatalf("ext4 required: %#x %v", fs.Type, e)
			}
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			rs, e := remoteStoreFor(dir)
			if e != nil {
				t.Fatal(e)
			}
			keys := slices.Sorted(maps.Keys(want))
			runtime.GC()
			a := ma2024ReadSample(rs)
			for _, k := range keys[:4] {
				lr642SignedCurrent(t, s, k, want[k])
			}
			df80Idle(t, rs)
			b := ma2024ReadSample(rs)
			ma2024Output(t, "signed-whole", rep, stock, a, b)
			if b.rs.DiskWrites-a.rs.DiskWrites <= 0 {
				t.Fatal("signed fills did not write disk")
			}
			runtime.GC()
			a = ma2024ReadSample(rs)
			verify, e := s.Verify(true)
			df80Idle(t, rs)
			b = ma2024ReadSample(rs)
			ma2024Output(t, "verify-deep", rep, stock, a, b)
			if e != nil || !verify.OK() || b.rs.DiskWrites-a.rs.DiskWrites <= 0 {
				t.Fatalf("deep verify or write counts: %v %v", e, verify.Issues)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			closeRemoteStore(dir)
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			rs, e = remoteStoreFor(dir)
			if e != nil {
				t.Fatal(e)
			}
			before := rs.snapshot()
			for _, k := range keys {
				lr642SignedCurrent(t, s, k, want[k])
			}
			df80Idle(t, rs)
			after := rs.snapshot()
			if after.GetBytes != before.GetBytes || after.DiskHits <= before.DiskHits {
				t.Fatalf("reopened exact cache: %d wire and %d hits", after.GetBytes-before.GetBytes, after.DiskHits-before.DiskHits)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			closeRemoteStore(dir)
		}
	}
}

func TestMA2024DiskScratchOnDiskParity(t *testing.T) {
	root := os.Getenv("MA2024_EXT4")
	if root == "" {
		t.Fatal("ext4 scratch missing")
	}
	a, e := os.MkdirTemp(root, "direct-stock-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(a)
	b, e := os.MkdirTemp(root, "direct-reuse-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(b)
	var ac, bc remoteStats
	c, d := openRemoteDiskCache(a, 2<<20, &ac), openRemoteDiskCache(b, 2<<20, &bc)
	defer c.close()
	defer d.close()
	var scratch []byte
	name := "fixture.rpc"
	cases := []struct{ idx, n int64 }{{0, remotePageBytes}, {1, remotePageBytes}, {2, 37}, {1, remotePageBytes}, {3, remotePageBytes}}
	for i, x := range cases {
		data := bytes.Repeat([]byte{byte(i + 1)}, int(x.n))
		c.put(name, x.idx, data)
		d.putWithScratch(name, x.idx, data, &scratch)
		for _, xcache := range []*remoteDiskCache{c, d} {
			page, ok := xcache.get(name, x.idx, int(x.n))
			if !ok || !bytes.Equal(page, data) {
				t.Fatalf("page %d length %d differs", x.idx, x.n)
			}
		}
	}
	for _, m := range []string{a, b} {
		var f syscall.Statfs_t
		if e := syscall.Statfs(m, &f); e != nil || f.Type != 0xef53 {
			t.Fatalf("ext4 required: %#x %v", f.Type, e)
		}
	}
	ca, e := os.ReadFile(filepath.Join(a, name))
	if e != nil {
		t.Fatal(e)
	}
	cb, e := os.ReadFile(filepath.Join(b, name))
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(ca, cb) || c.bytes() != d.bytes() || ac.DiskWrites.Load() != bc.DiskWrites.Load() {
		t.Fatal("disk format or accounting changed")
	}
}
