//go:build linux && amd64

package main

import (
	"os"
	"runtime/debug"
	"strconv"
	"testing"
	"time"
)

func lr26PeakOpen(t *testing.T, dir string) (*Store, int64, int64) {
	t.Helper()
	debug.FreeOSMemory()
	baseline := df10RSS()
	stop := make(chan struct{})
	done := make(chan int64, 1)
	go func() {
		high := baseline
		tick := time.NewTicker(2 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				done <- max(high, df10RSS())
				return
			case <-tick.C:
				high = max(high, df10RSS())
			}
		}
	}()
	// Use the same writer-capable reopen; both phases finish index work.
	s, _ := lr26Single(t, dir)
	close(stop)
	return s, baseline, <-done
}
func TestLR26DecoupleBuildAndSteadyGeometry(t *testing.T) {
	const n = 131072
	build, e := strconv.Atoi(os.Getenv("LR26_BUILD_LIMIT"))
	if e != nil || build < 512 {
		t.Fatal("set LR26_BUILD_LIMIT >=512")
	}
	d := t.TempDir()
	df18Fixture(t, d, df18Spec{Records: n, PackRecords: 1024, DupPermille: 125, Seed: 2629})
	df21Resident(t, build)
	s, base, peak := lr26PeakOpen(t, d)
	one := s.LocatorStats()
	lr26Meta(t, s, "transition-build")
	t.Logf("LR26PEAK buildCap=%d baseRSS=%d sampledPeakRSS=%d", build, base, peak)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	locResidentRecords = 512
	s, _ = lr26Single(t, d)
	defer s.Close()
	two := s.LocatorStats()
	lr26Meta(t, s, "transition-steady")
	if one.Runs != two.Runs || one.RunFileBytes != two.RunFileBytes || one.RunRows != two.RunRows || two.Builds != 0 || two.BytesWritten != 0 {
		t.Fatal("existing geometry not bound exactly")
	}
	for i := 0; i < n; i += 79 {
		sum := df18Digest(i)
		r := s.packSnap().best(&sum)
		if r == nil || r.sum != sum {
			t.Fatal("reopened index differs")
		}
	}
	// Use ordinary object PUT and signed route on bound index after the change.
	if e = s.CreateBucket("verified"); e != nil {
		t.Fatal(e)
	}
	b := df18Payload(5251)
	if _, e = s.PutObject("verified", "body", b, "application/octet-stream", nil); e != nil {
		t.Fatal(e)
	}
	lr26Signed(t, s, "verified", map[string][]byte{"body": b})
}
