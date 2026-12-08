package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestMA640OffloadSnapshotCost(t *testing.T) {
	useLooseLayout(t, "force an ordinary chunk-only offload workload distinct from live manifest packs")
	for _, count := range []int{8, 24} {
		for _, tracked := range []int{96, 768} {
			t.Run(fmt.Sprintf("versions-%d/tracked-%d", count, tracked), func(t *testing.T) {
				remote := newDF22Remote(t)
				local, bodies := df22Store(t, count, 1200000)
				df22Init(t, local, remote, "ma640")
				s, err := OpenStore(local)
				mustOK(t, err)
				defer s.Close()
				rs, err := remoteStoreFor(local)
				mustOK(t, err)
				if rs.disk != nil {
					t.Fatal("expected explicit controlled disk cache")
				}
				rs.disk = openRemoteDiskCache(filepath.Join(t.TempDir(), "pages"), 128<<20, &rs.stats)
				if rs.disk == nil {
					t.Fatal("test disk cache not opened")
				}
				for i := range tracked {
					rs.disk.put(fmt.Sprintf("previous-%08d.rpc", i), 0, genRandomBytes(int64(i)+640, int(remotePageBytes)))
				}
				initial := rs.disk.bytes()
				if initial <= 0 || len(rs.disk.files) != tracked {
					t.Fatal("cache fill not exact")
				}
				var observed int
				var scanned int
				var cost time.Duration
				profileReconcile638 = func(e time.Duration, n, _ int) { observed++; scanned += n; cost += e }
				defer func() { profileReconcile638 = nil }()
				opt := DefaultRemoteOffloadOptions()
				opt.BundleBelow = 0
				dry, err := s.remoteOffload(opt)
				mustOK(t, err)
				if observed != 0 || dry.Objects < 3 || dry.Packs != dry.Objects {
					t.Fatalf("dry is not a many-group control: scans=%d %+v", observed, dry)
				}
				opt.Apply = true
				start := time.Now()
				rep, err := s.remoteOffload(opt)
				elapsed := time.Since(start)
				profileReconcile638 = nil
				mustOK(t, err)
				if rep.Packs != dry.Packs || rep.ObjectBytes <= 0 || rep.ObjectBytes != rep.VerifyBytes || rep.Remote.GetBytes < rep.VerifyBytes || rep.Remote.DiskBytes != initial {
					t.Fatalf("native report not exact: %+v initialCache=%d", rep, initial)
				}
				if observed != 1+rep.Objects || scanned != observed*tracked {
					t.Fatalf("unexpected snapshot proof count: got %d/%d for %d groups and %d files", observed, scanned, rep.Objects, tracked)
				}
				df22ReadAll(t, s, bodies)
				t.Logf("MA640 versions=%d tracked=%d packs=%d groups=%d scans=%d visits=%d uploadVerifyBytes=%d diskBytes=%d nativeNS=%d reconcileNS=%d exact=true", count, tracked, rep.Packs, rep.Objects, observed, scanned, rep.VerifyBytes, rep.Remote.DiskBytes, elapsed.Nanoseconds(), cost.Nanoseconds())
			})
		}
	}
}
