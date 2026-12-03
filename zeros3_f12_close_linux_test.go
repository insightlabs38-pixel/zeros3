package main

// F12-002 regression: Store.Close releases the store's remote client (disk
// page-cache file handles, idle HTTP connections). No network: the remote is
// an in-process ZeroS3 server, as in the DF22 tests.

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func f12OpenFDsUnder(dir string) int {
	ents, _ := os.ReadDir("/proc/self/fd")
	n := 0
	for _, e := range ents {
		if target, err := os.Readlink(filepath.Join("/proc/self/fd", e.Name())); err == nil && strings.HasPrefix(target, dir) {
			n++
		}
	}
	return n
}

func f12ClientConns() int {
	buf := make([]byte, 8<<20)
	return strings.Count(string(buf[:runtime.Stack(buf, true)]), "net/http.(*persistConn).readLoop")
}

func TestF12CloseReleasesRemoteClient(t *testing.T) {
	r := newDF22Remote(t) // turns the disk cache off and restores it at cleanup
	remoteDiskCacheBytes = 64 << 20
	dir, bodies := df22Store(t, 16, 1_200_000)
	df22Init(t, dir, r, "f12")
	s, err := OpenStore(dir)
	mustOK(t, err)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 2<<20, 5<<20 // as TestDF22RemoteOffloadReadRecallCollect
	rep, err := s.remoteOffload(opt)
	mustOK(t, err)
	if rep.Packs == 0 {
		t.Fatalf("nothing offloaded: %+v", rep)
	}
	mustOK(t, s.Close())
	cache := filepath.Join(dir, remoteDiskCacheDir)
	// the offload client's connections close asynchronously after Close: settle before the baseline
	base := f12ClientConns()
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if n := f12ClientConns(); n == base {
			break
		} else {
			base = n
		}
	}
	var leakedFDs, leakedConns int
	for round := range 4 {
		s, err := OpenStore(dir)
		mustOK(t, err)
		df22ReadAll(t, s, bodies)
		openFDs, openConns := f12OpenFDsUnder(cache), f12ClientConns()-base
		mustOK(t, s.Close())
		afterFDs, afterConns := f12OpenFDsUnder(cache), f12ClientConns()-base
		for deadline := time.Now().Add(2 * time.Second); afterConns > 0 && time.Now().Before(deadline); {
			time.Sleep(10 * time.Millisecond) // closed idle connections end their read loops asynchronously
			afterConns = f12ClientConns() - base
		}
		runtime.GC()
		time.Sleep(50 * time.Millisecond)
		gcFDs, gcConns := f12OpenFDsUnder(cache), f12ClientConns()-base
		t.Logf("round %d: cache fds open/after-close/after-gc %d/%d/%d; client conns %d/%d/%d", round, openFDs, afterFDs, gcFDs, openConns, afterConns, gcConns)
		leakedFDs, leakedConns = afterFDs, afterConns
	}
	if leakedFDs != 0 || leakedConns > 0 { // other tests' connections may close meanwhile (negative)
		t.Errorf("after Close: %d remote disk-cache file handles and %d client connections are still open", leakedFDs, leakedConns)
	}
}
