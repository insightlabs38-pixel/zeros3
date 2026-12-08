package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA647RealMaintenanceReport(t *testing.T) {
	useProductionLayout(t)
	for _, n := range []int{8, 24} {
		t.Run(fmt.Sprintf("cold-%d", n), func(t *testing.T) {
			backend := newDF22Remote(t)
			root, bodies := df22Store(t, n, 1200000)
			df22Init(t, root, backend, "ma647")
			s, err := OpenStore(root)
			mustOK(t, err)
			defer s.Close()
			r, err := remoteStoreFor(root)
			mustOK(t, err)
			const tracked = 4096
			r.disk = openRemoteDiskCache(filepath.Join(t.TempDir(), "cache"), 128<<20, &r.stats)
			if r.disk == nil {
				t.Fatal("disposable native cache did not open")
			}
			for i := range tracked {
				r.disk.put(fmt.Sprintf("owned-%08d.rpc", i), 0, genRandomBytes(int64(i)+647, int(remotePageBytes)))
			}
			physical := r.disk.bytes()
			if physical <= 0 || len(r.disk.files) != tracked {
				t.Fatal("test cache not physically sized")
			}
			var scans, visits int
			var elapsedStats time.Duration
			profileReconcile638 = func(d time.Duration, n, _ int) { scans++; visits += n; elapsedStats += d }
			defer func() { profileReconcile638 = nil }()
			s.remoteCollected = time.Now() // no unrelated collection on this pass
			var pr PlacementReport
			begin := time.Now()
			busy := s.maintRemote(context.Background(), &pr)
			elapsed := time.Since(begin)
			profileReconcile638 = nil
			rep := pr.Offload
			if !busy || rep == nil || pr.OffloadError != "" || pr.RemoteError != "" || pr.Collect != nil {
				t.Fatalf("unexpected actual maint result: %+v", pr)
			}
			if rep.Packs != n || rep.Objects < 4 || rep.ObjectBytes <= 0 || rep.VerifyBytes != rep.ObjectBytes || rep.Remote.DiskBytes != physical {
				t.Fatalf("inexact actual maintenance report: %+v", rep)
			}
			want := rep.Objects + 1
			if os.Getenv("MA647_ACTIVE") == "1" {
				want = 2
			}
			if scans != want || visits != scans*tracked {
				t.Fatalf("maintenance report scans=%d visits=%d want %d/%d", scans, visits, want, want*tracked)
			}
			df22ReadAll(t, s, bodies)
			t.Logf("MA647 versions=%d groups=%d packs=%d visits=%d scans=%d verified=%d disk=%d nativeNS=%d scanNS=%d exact=true", n, rep.Objects, rep.Packs, visits, scans, rep.VerifyBytes, rep.Remote.DiskBytes, elapsed.Nanoseconds(), elapsedStats.Nanoseconds())
		})
	}
}
