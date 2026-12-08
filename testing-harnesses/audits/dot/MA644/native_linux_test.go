package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA644OnlineReportCadence(t *testing.T) {
	useProductionLayout(t)
	for _, count := range []int{8, 24} {
		for _, live := range []bool{false, true} {
			t.Run(fmt.Sprintf("versions-%d/live-%t", count, live), func(t *testing.T) {
				backend := newDF22Remote(t)
				local, bodies := df22Store(t, count, 1200000)
				df22Init(t, local, backend, "ma643")
				const tracked = 4096
				dir := filepath.Join(local, remoteDiskCacheDir)
				rs, err := remoteStoreFor(local)
				mustOK(t, err)
				disk := openRemoteDiskCache(dir, 512<<20, &rs.stats)
				if disk == nil {
					t.Fatal("cache open failed")
				}
				for i := range tracked {
					disk.put(fmt.Sprintf("previous-%08d.rpc", i), 0, genRandomBytes(int64(i)+643, int(remotePageBytes)))
				}
				physical := disk.bytes()
				if physical <= 0 || len(disk.files) != tracked {
					t.Fatal("physical seed invalid")
				}
				if live {
					rs.disk = disk
				} else {
					disk.close()
					closeRemoteStore(local)
					old := remoteDiskCacheBytes
					remoteDiskCacheBytes = 512 << 20
					defer func() { remoteDiskCacheBytes = old }()
				}
				s, err := OpenStore(local)
				mustOK(t, err)
				defer s.Close()
				rs, err = remoteStoreFor(local)
				mustOK(t, err)
				if rs.disk == nil {
					t.Fatal("persistent cache did not reopen")
				}
				loaded := len(rs.disk.files)
				if live && loaded != tracked || !live && loaded != 0 || rs.disk.bytes() != physical {
					t.Fatalf("cache unexpectedly tracked %d files (live=%v)", loaded, live)
				}
				var scans, visits int
				var elapsedStats time.Duration
				profileReconcile638 = func(d time.Duration, n, _ int) { scans++; visits += n; elapsedStats += d }
				defer func() { profileReconcile638 = nil }()
				opt := DefaultRemoteOffloadOptions()
				opt.Apply = true
				opt.BundleBelow = 0
				if live {
					opt.online = true
					opt.reportOnce644 = os.Getenv("MA644_REPORT_ONCE") == "1"
					opt.ctx = context.Background()
					opt.maxBytes = maintOffloadBytes
				}
				start := time.Now()
				rep, err := s.remoteOffload(opt)
				elapsed := time.Since(start)
				profileReconcile638 = nil
				mustOK(t, err)
				if rep.Packs != count || rep.Objects != count || rep.VerifyBytes != rep.ObjectBytes || rep.Remote.DiskBytes != physical {
					t.Fatalf("offload receipt changed: %+v", rep)
				}
				expected := 1 + count
				if live && opt.reportOnce644 {
					expected = 2
				}
				if scans != expected || visits != scans*loaded {
					t.Fatalf("wrong group scan/visit counters: %d %d tracked %d", scans, visits, loaded)
				}
				df22ReadAll(t, s, bodies)
				t.Logf("MA644 versions=%d live=%v tracked=%d groups=%d visits=%d scans=%d reportDisk=%d nativeNS=%d scanNS=%d exact=true", count, live, loaded, rep.Objects, visits, scans, physical, elapsed.Nanoseconds(), elapsedStats.Nanoseconds())
			})
		}
	}
}
