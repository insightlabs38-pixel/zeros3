package main

// F23 (audit/df-f7-f14, testing-harnesses/audits/F23): whole-pack scans of
// offloaded packs read the body in pipelined windows of remoteScanWindow, one
// ranged GET each, instead of one serial GET per caller buffer.

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// f23Offloaded builds an offloaded store of n objects of size bytes behind a
// fault proxy and returns the store, its bodies and the proxy.
func f23Offloaded(t *testing.T, n, size int) (*Store, string, map[string][]byte, *df22Fault, *remoteStore) {
	t.Helper()
	r := newDF22Remote(t)
	fault := &df22Fault{upstream: r.url}
	proxy := httptest.NewServer(fault)
	t.Cleanup(proxy.Close)
	dir, bodies := df22Store(t, n, size)
	if err := RemoteInit(dir, remoteConfig{Endpoint: proxy.URL, Bucket: r.bucket, Prefix: "f23", Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	if rep, err := s.remoteOffload(opt); err != nil || rep.Packs == 0 {
		t.Fatalf("offload: %+v %v", rep, err)
	}
	rs, err := remoteStoreFor(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s, dir, bodies, fault, rs
}

func f23RemotePacks(s *Store) (n int, bytes int64) {
	for _, p := range s.packSnap().packs {
		if remoteBodyAt(p.path) != nil {
			n++
			bytes += p.size
		}
	}
	return
}

func TestF23ScanWindowRecallExactAndFewGets(t *testing.T) {
	for _, win := range []int64{0, 8 << 20, 1 << 20} {
		t.Run(map[int64]string{0: "pre-F23", 8 << 20: "window-8MiB", 1 << 20: "window-1MiB"}[win], func(t *testing.T) {
			old := remoteScanWindow
			remoteScanWindow = win
			t.Cleanup(func() { remoteScanWindow = old })
			s, _, bodies, _, rs := f23Offloaded(t, 8, 2_500_000)
			packs, size := f23RemotePacks(s)
			before := rs.snapshot()
			rep, err := s.remoteRecall(nil, true)
			if err != nil || rep.Packs != packs {
				t.Fatalf("recall: %+v %v", rep, err)
			}
			d := remoteStatsDelta(rs.snapshot(), before)
			if err := s.reloadPacks(); err != nil {
				t.Fatal(err)
			}
			if n, _ := f23RemotePacks(s); n != 0 {
				t.Fatalf("%d packs still remote after recall", n)
			}
			df22ReadAll(t, s, bodies)
			if res, err := s.Verify(true); err != nil || !res.OK() {
				t.Fatalf("verify: %+v %v", res, err)
			}
			// Every recalled pack is local and exact; the GET count follows the window.
			bound := int64(packs) // each pack's last window
			if win > 0 {
				bound += size / win
			} else {
				bound = 1 << 40
			}
			t.Logf("window %d: %d packs, %d bytes, %d GETs, %d GET bytes", win, packs, size, d.Gets, d.GetBytes)
			if d.Gets > bound || win == 0 && d.Gets < size/(64<<10) {
				t.Fatalf("window %d: %d GETs for %d packs of %d bytes (bound %d)", win, d.Gets, packs, size, bound)
			}
			if d.GetBytes > size {
				t.Fatalf("recall fetched %d bytes for %d bytes of packs", d.GetBytes, size)
			}
		})
	}
}

// Faults during a windowed recall: transient ones are retried and the recall
// is exact; malformed answers and corrupt bytes fail it before anything is
// published, the stubs stay, and every object still reads exactly.
func TestF23ScanWindowFaults(t *testing.T) {
	for _, mode := range []string{"429", "500", "short", "ignore", "badrange", "long", "corrupt", "416"} {
		t.Run(mode, func(t *testing.T) {
			s, dir, bodies, fault, _ := f23Offloaded(t, 4, 2_500_000)
			packs, _ := f23RemotePacks(s)
			fault.set(mode, 1)
			_, err := s.remoteRecall(nil, true)
			fault.set("", 0)
			if rerr := s.reloadPacks(); rerr != nil {
				t.Fatal(rerr)
			}
			left, _ := f23RemotePacks(s)
			switch mode {
			case "429", "500", "short":
				if err != nil || left != 0 {
					t.Fatalf("transient %s: recall %v, %d packs left remote", mode, err, left)
				}
			default:
				if err == nil {
					t.Fatalf("%s: recall succeeded through a damaged response", mode)
				}
				if left == 0 || left > packs {
					t.Fatalf("%s: %d of %d packs remote after a failed recall", mode, left, packs)
				}
			}
			tmp, _ := filepath.Glob(filepath.Join(tierTmpDir(dir, tierCold), "recall-*.tmp"))
			if len(tmp) != 0 {
				t.Fatalf("%s: recall left %v", mode, tmp)
			}
			df22ReadAll(t, s, bodies)
			if _, err := s.remoteRecall(nil, true); err != nil {
				t.Fatalf("%s: clean recall after the fault: %v", mode, err)
			}
			if err := s.reloadPacks(); err != nil {
				t.Fatal(err)
			}
			df22ReadAll(t, s, bodies)
		})
	}
}

// A scan read in odd pieces, with seeks, returns exactly the pack's bytes;
// closing it mid-scan cancels its window GETs and leaves no goroutine or
// fan-out slot behind.
func TestF23ScanWindowSeekAndCancel(t *testing.T) {
	old := remoteScanWindow
	remoteScanWindow = 256 << 10 // several windows per pack
	t.Cleanup(func() { remoteScanWindow = old })
	s, _, _, _, rs := f23Offloaded(t, 3, 2_500_000)
	var pack packInfo
	for _, p := range s.packSnap().packs {
		if remoteBodyAt(p.path) != nil {
			pack = p
			break
		}
	}
	if pack.path == "" {
		t.Fatal("no remote pack")
	}
	// Reference: the cached path's bytes, read with ReadAt in one piece.
	ref := make([]byte, pack.size)
	rf, err := openPack(pack.path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rf.ReadAt(ref, 0); err != nil {
		t.Fatal(err)
	}
	rf.Close()
	f, err := openPackScan(pack.path)
	if err != nil {
		t.Fatal(err)
	}
	var got bytes.Buffer
	buf := make([]byte, 7919)
	for {
		n, err := f.Read(buf[:1+got.Len()%len(buf)])
		got.Write(buf[:n])
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(got.Bytes(), ref) {
		t.Fatal("scan read differs from the pack")
	}
	for _, off := range []int64{pack.size / 3, 5, pack.size - 100, pack.size / 2} {
		if _, err := f.Seek(off, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		part := make([]byte, min(int64(300_000), pack.size-off))
		if _, err := io.ReadFull(f, part); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(part, ref[off:off+int64(len(part))]) {
			t.Fatalf("read after seek to %d differs", off)
		}
	}
	f.Close()
	g0 := runtime.NumGoroutine()
	for range 20 {
		f, err := openPackScan(pack.path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Read(make([]byte, 10)); err != nil {
			t.Fatal(err)
		}
		f.Close() // the next window is in flight or done: cancelled and waited for
	}
	deadline := time.Now().Add(5 * time.Second)
	for runtime.NumGoroutine() > g0+2 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if g := runtime.NumGoroutine(); g > g0+2 {
		t.Fatalf("goroutines %d after closing scans, %d before", g, g0)
	}
	if n := len(rs.sem); n != 0 {
		t.Fatalf("%d fan-out slots held after closing scans", n)
	}
	if _, err := os.Stat(pack.path); err != nil {
		t.Fatal(err)
	}
}

// F23-P2: the deep chunk walk plans remote ranges ahead of itself and the
// record-header pass streams each offloaded pack forward through its scan
// windows; the verdict and the bytes proved are the same, the GETs are few.
func TestF23DeepVerifyFewGetsAndExact(t *testing.T) {
	type cfg struct {
		name     string
		prefetch bool
		win      int64
	}
	gets := map[string]int64{}
	for _, c := range []cfg{{"pre-F23", false, 0}, {"P1-only", false, 8 << 20}, {"P1+P2", true, 8 << 20}} {
		t.Run(c.name, func(t *testing.T) {
			oldP, oldW := remoteDeepPrefetch, remoteScanWindow
			remoteDeepPrefetch, remoteScanWindow = c.prefetch, c.win
			t.Cleanup(func() { remoteDeepPrefetch, remoteScanWindow = oldP, oldW })
			s, _, bodies, _, rs := f23Offloaded(t, 8, 2_500_000)
			before := rs.snapshot()
			res, err := s.Verify(true)
			if err != nil || !res.OK() || res.ChunksChecked == 0 {
				t.Fatalf("deep verify: %+v %v", res, err)
			}
			d := remoteStatsDelta(rs.snapshot(), before)
			gets[c.name] = d.Gets
			t.Logf("%s: %d chunks, %d GETs, %d GET bytes", c.name, res.ChunksChecked, d.Gets, d.GetBytes)
			if len(rs.sem) != 0 {
				t.Fatalf("%d remote requests still hold the fan-out", len(rs.sem))
			}
			df22ReadAll(t, s, bodies)
		})
	}
	if gets["P1+P2"]*4 > gets["pre-F23"] {
		t.Fatalf("deep verify GETs: pre-F23 %d, P1+P2 %d", gets["pre-F23"], gets["P1+P2"])
	}
}

// Persistent damage on every ranged GET fails deep verification with and
// without the planned walk; a single damaged answer is refetched and passes.
func TestF23DeepVerifyFaults(t *testing.T) {
	for _, prefetch := range []bool{false, true} {
		for _, mode := range []string{"corrupt", "ignore", "badrange", "short", "500"} {
			for _, n := range []int{1, 1 << 20} {
				t.Run(fmt.Sprintf("prefetch=%v/%s/n=%d", prefetch, mode, n), func(t *testing.T) {
					old := remoteDeepPrefetch
					remoteDeepPrefetch = prefetch
					t.Cleanup(func() { remoteDeepPrefetch = old })
					s, _, bodies, fault, rs := f23Offloaded(t, 4, 2_500_000)
					fault.set(mode, n)
					res, err := s.Verify(true)
					fault.set("", 0)
					persistent := n > 1
					transient := mode == "500" || mode == "short"
					switch {
					case persistent && err == nil && res.OK():
						t.Fatalf("%s on every GET: deep verify passed", mode)
					case !persistent && (mode == "corrupt" || transient) && (err != nil || !res.OK()):
						t.Fatalf("one %s answer: deep verify failed: %+v %v", mode, res, err)
					}
					if len(rs.sem) != 0 {
						t.Fatalf("%d remote requests still hold the fan-out", len(rs.sem))
					}
					df22ReadAll(t, s, bodies)
					if res, err := s.Verify(true); err != nil || !res.OK() {
						t.Fatalf("clean deep verify after the fault: %+v %v", res, err)
					}
				})
			}
		}
	}
}

// forwardReader answers any ReadAt order exactly; forward order streams.
func TestF23ForwardReaderAnyOrder(t *testing.T) {
	s, _, _, _, _ := f23Offloaded(t, 2, 2_500_000)
	for _, p := range s.packSnap().packs {
		if remoteBodyAt(p.path) == nil {
			continue
		}
		ref, err := openPack(p.path)
		if err != nil {
			t.Fatal(err)
		}
		f, err := openPackScan(p.path)
		if err != nil {
			t.Fatal(err)
		}
		fw := &forwardReader{f: f}
		size := p.size
		offs := []int64{0, 10, 5, 70000, 69990, 1 << 20, size - 100, size - 10, 3}
		for i, off := range offs {
			want := make([]byte, 4096)
			got := make([]byte, 4096)
			wn, werr := ref.ReadAt(want, off)
			gn, gerr := fw.ReadAt(got, off)
			if wn != gn || (werr == nil) != (gerr == nil) || !bytes.Equal(want[:wn], got[:gn]) {
				t.Fatalf("read %d at %d: ref %d %v, forward %d %v", i, off, wn, werr, gn, gerr)
			}
		}
		f.Close()
		ref.Close()
	}
}

// F23-P3: an offline offload with remoteOffloadAhead > 0 uploads and reads
// back the next group while it publishes the current one. Same objects, same
// bytes, same verification; publication stays serial and ordered.
func TestF23OffloadPipelinedExact(t *testing.T) {
	r := newDF22Remote(t)
	var base RemoteStatsSnapshot
	for _, ahead := range []int{0, 1, 2} {
		t.Run(fmt.Sprintf("ahead=%d", ahead), func(t *testing.T) {
			old := remoteOffloadAhead
			remoteOffloadAhead = ahead
			t.Cleanup(func() { remoteOffloadAhead = old })
			dir, bodies := df22Store(t, 12, 1_200_000)
			df22Init(t, dir, r, fmt.Sprintf("f23p3/exact%d", ahead))
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			opt := DefaultRemoteOffloadOptions()
			opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 2<<20, 5<<20
			rep, err := s.remoteOffload(opt)
			if err != nil || rep.Packs == 0 || rep.VerifyBytes != rep.ObjectBytes {
				t.Fatalf("offload: %+v %v", rep, err)
			}
			if ahead == 0 {
				base = rep.Remote
			} else if rep.Remote.PutBytes != base.PutBytes || rep.Remote.GetBytes != base.GetBytes || rep.Remote.Heads != base.Heads {
				t.Fatalf("ahead %d moved other bytes: %+v vs %+v", ahead, rep.Remote, base)
			}
			s.reloadPacks()
			if st := s.remoteStatus(); st.RemotePacks != rep.Packs {
				t.Fatalf("status: %+v after %+v", st, rep)
			}
			df22ReadAll(t, s, bodies)
			if res, err := s.Verify(true); err != nil || !res.OK() {
				t.Fatalf("verify: %+v %v", res, err)
			}
		})
	}
}

// A crash at any offload boundary of a pipelined run leaves legal states:
// every object reads exactly, deep verify passes, collect deletes only
// unreferenced objects (at most ahead+1 staged ones), and a rerun converges.
func TestF23OffloadPipelinedCrashes(t *testing.T) {
	// The in-process endpoint's handlers read the global testHook too, and a request the
	// crashed offload cancelled can still be draining there. So the global hook is set once,
	// before the endpoint exists, and reset only after the endpoint has closed (cleanups run
	// last-in first-out); each subtest arms and disarms its crash function atomically.
	var armed atomic.Pointer[func(string)]
	oldHook := testHook
	testHook = func(p string) {
		if f := armed.Load(); f != nil {
			(*f)(p)
		}
	}
	t.Cleanup(func() { testHook = oldHook })
	r := newDF22Remote(t)
	for _, point := range []string{hookRemoteBeforeUpload, hookRemoteAfterUpload, hookRemoteVerified, hookRemoteAfterSidecar, hookRemoteAfterStub} {
		t.Run(point, func(t *testing.T) {
			old := remoteOffloadAhead
			remoteOffloadAhead = 1
			t.Cleanup(func() { remoteOffloadAhead = old; armed.Store(nil) })
			dir, bodies := df22Store(t, 12, 1_200_000)
			df22Init(t, dir, r, "f23p3/crash/"+strings.ReplaceAll(point, "-", ""))
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			opt := DefaultRemoteOffloadOptions()
			opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 2<<20, 5<<20
			var mu sync.Mutex
			n := 0
			crash := func(p string) {
				if p != point {
					return
				}
				mu.Lock()
				n++
				fire := n == 2
				mu.Unlock()
				if fire {
					panic(simulatedCrash{point: p})
				}
			}
			armed.Store(&crash)
			func() {
				defer func() {
					if r := recover(); r == nil {
						t.Fatalf("%s was never reached twice", point)
					} else if _, ok := r.(simulatedCrash); !ok {
						panic(r)
					}
				}()
				s.remoteOffload(opt)
			}()
			armed.Store(nil)
			s.Close()
			s, err = OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			df22ReadAll(t, s, bodies)
			if res, err := s.Verify(true); err != nil || !res.OK() {
				t.Fatalf("verify after crash: %+v %v", res, err)
			}
			rep, err := s.remoteCollect(0, true)
			if err != nil || len(rep.Deleted) > remoteOffloadAhead+1 {
				t.Fatalf("collect after crash: %+v %v", rep, err)
			}
			again, err := s.remoteOffload(opt)
			if err != nil {
				t.Fatal(err)
			}
			s.reloadPacks()
			if st := s.remoteStatus(); st.LocalCold != again.KeptMetadata {
				t.Fatalf("after rerun: %+v", st)
			}
			df22ReadAll(t, s, bodies)
			if res, err := s.Verify(true); err != nil || !res.OK() {
				t.Fatalf("verify after rerun: %+v %v", res, err)
			}
		})
	}
}

// The endpoint fails while groups are staged ahead: the offload returns the
// error, what was published stays exact, staged work is cancelled and closed
// (no requests left holding the fan-out), and a rerun completes.
func TestF23OffloadPipelinedEndpointFailure(t *testing.T) {
	r := newDF22Remote(t)
	var down atomic.Bool
	gate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if down.Load() {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		(&df22Fault{upstream: r.url}).ServeHTTP(w, q)
	}))
	t.Cleanup(gate.Close)
	old, oldAttempts, oldHook := remoteOffloadAhead, remoteAttempts, testHook
	remoteOffloadAhead, remoteAttempts = 1, 2
	t.Cleanup(func() { remoteOffloadAhead, remoteAttempts, testHook = old, oldAttempts, oldHook })
	dir, bodies := df22Store(t, 12, 1_200_000)
	if err := RemoteInit(dir, remoteConfig{Endpoint: gate.URL, Bucket: r.bucket, Prefix: "f23p3/down", Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	df38Manage(t, dir)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	testHook = func(p string) {
		if p == hookRemoteAfterStub {
			down.Store(true)
		}
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 2<<20, 5<<20
	if _, err := s.remoteOffload(opt); err == nil {
		t.Fatal("offload succeeded with the endpoint down")
	}
	testHook = oldHook
	rs, _ := remoteStoreFor(dir)
	if len(rs.sem) != 0 {
		t.Fatalf("%d requests still hold the fan-out", len(rs.sem))
	}
	down.Store(false)
	s.reloadPacks()
	df22ReadAll(t, s, bodies)
	if _, err := s.remoteOffload(opt); err != nil {
		t.Fatal(err)
	}
	s.reloadPacks()
	df22ReadAll(t, s, bodies)
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %+v %v", res, err)
	}
}
