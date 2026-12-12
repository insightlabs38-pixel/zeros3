package main

import (
	"fmt"
	"maps"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

type ma2020Sample struct {
	alloc   uint64
	cpu, ns int64
	rs      RemoteStatsSnapshot
}

func ma2020ReadSample(rs *remoteStore) ma2020Sample {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return ma2020Sample{m.TotalAlloc, r.Utime.Nano() + r.Stime.Nano(), time.Now().UnixNano(), rs.snapshot()}
}
func ma2020Output(t *testing.T, stage string, rep int, stock bool, a, b ma2020Sample) {
	t.Helper()
	t.Logf("MA2020 row stage=%s rep=%d stock=%t writes=%d gets=%d wire=%d alloc=%d cpu_ms=%.2f elapsed_ms=%.2f",
		stage, rep, stock, b.rs.DiskWrites-a.rs.DiskWrites, b.rs.Gets-a.rs.Gets, b.rs.GetBytes-a.rs.GetBytes, b.alloc-a.alloc, float64(b.cpu-a.cpu)/1e6, float64(b.ns-a.ns)/1e6)
}
func TestMA2020DiskWritesScratchExact(t *testing.T) {
	t.Setenv("TMPDIR", os.Getenv("MA2020_EXT4"))
	remote := newDF22Remote(t)
	oldDisk, oldMem := remoteDiskCacheBytes, remoteCacheBytes
	defer func() { remoteDiskCacheBytes, remoteCacheBytes = oldDisk, oldMem; ma2020Stock.Store(false) }()
	remoteCacheBytes = 1 << 20
	for rep := range 3 {
		for _, stock := range []bool{rep%2 != 0, rep%2 == 0} {
			ma2020Stock.Store(stock)
			remoteDiskCacheBytes = 0
			label := fmt.Sprintf("ma2020-%d-%t", rep, stock)
			dir, want := auditExt4Setup(t, remote, label, 12, 0, os.Getenv("MA2020_EXT4"))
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
			a := ma2020ReadSample(rs)
			for _, k := range keys[:4] {
				lr642SignedCurrent(t, s, k, want[k])
			}
			df80Idle(t, rs)
			b := ma2020ReadSample(rs)
			ma2020Output(t, "signed-whole", rep, stock, a, b)
			if b.rs.DiskWrites-a.rs.DiskWrites <= 0 {
				t.Fatal("signed fills did not write disk")
			}
			runtime.GC()
			a = ma2020ReadSample(rs)
			verify, e := s.Verify(true)
			df80Idle(t, rs)
			b = ma2020ReadSample(rs)
			ma2020Output(t, "verify-deep", rep, stock, a, b)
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
