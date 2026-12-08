package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
)

func TestMA644OnlineReportOnCancel(t *testing.T) {
	useProductionLayout(t)
	for _, deferReport := range []bool{false, true} {
		for _, afterOne := range []bool{false, true} {
			t.Run(fmt.Sprintf("defer-%v/after-one-%v", deferReport, afterOne), func(t *testing.T) {
				remote := newDF22Remote(t)
				local, body := df22Store(t, 8, 1200000)
				df22Init(t, local, remote, "ma644-cancel")
				s, e := OpenStore(local)
				mustOK(t, e)
				defer s.Close()
				backend, e := remoteStoreFor(local)
				mustOK(t, e)
				backend.disk = openRemoteDiskCache(filepath.Join(t.TempDir(), "cache"), 4<<20, &backend.stats)
				if backend.disk == nil {
					t.Fatal("test cache did not open")
				}
				for i := range 8 {
					backend.disk.put(fmt.Sprintf("n-%d.rpc", i), 0, genRandomBytes(int64(i)+644, int(remotePageBytes)))
				}
				physical := backend.disk.bytes()
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				seen := 0
				if afterOne {
					testHook = func(point string) {
						if point == hookRemoteAfterStub {
							seen++
							cancel()
						}
					}
					defer func() { testHook = nil }()
				} else {
					cancel()
				}
				o := DefaultRemoteOffloadOptions()
				o.Apply, o.online, o.BundleBelow, o.ctx, o.reportOnce644 = true, true, 0, ctx, deferReport
				rep, e := s.remoteOffload(o)
				if !errors.Is(e, context.Canceled) {
					t.Fatalf("offload returned %v, want cancellation", e)
				}
				if afterOne {
					if seen != 1 || rep.Remote.Puts != 1 || rep.VerifyBytes <= 0 || rep.ObjectBytes != rep.VerifyBytes || rep.StubBytes <= 0 || rep.Remote.DiskBytes != physical {
						t.Fatalf("partial report differs: published=%d %+v", seen, rep)
					}
				} else {
					if seen != 0 || rep.Remote != (RemoteStatsSnapshot{}) || rep.ObjectBytes != 0 || rep.StubBytes != 0 {
						t.Fatalf("no attempts must leave empty outcome: %+v", rep)
					}
				}
				testHook = nil
				df22ReadAll(t, s, body)
			})
		}
	}
}
