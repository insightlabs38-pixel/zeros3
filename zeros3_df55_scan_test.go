package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

// DF55 scan windows (F23-P1, bounded) and the streamed deep proof of offloaded packs. The window tests are
// adapted from the F23 audit (testing-harnesses/audits/F23/patches/zeros3_f23_scan_test.go at 50ec6ae2).

// df55Offloaded builds an offloaded store of n objects of size bytes behind a
// fault proxy and returns the store, its bodies and the proxy.
func df55Offloaded(t *testing.T, n, size int) (*Store, string, map[string][]byte, *df22Fault, *remoteStore) {
	t.Helper()
	r := newDF22Remote(t)
	fault := &df22Fault{upstream: r.url}
	proxy := httptest.NewServer(fault)
	t.Cleanup(proxy.Close)
	dir, bodies := df22Store(t, n, size)
	if err := RemoteInit(dir, remoteConfig{Endpoint: proxy.URL, Bucket: r.bucket, Prefix: "df55", Region: "us-east-1"}); err != nil {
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

func df55RemotePacks(s *Store) (n int, bytes int64) {
	for _, p := range s.packSnap().packs {
		if remoteBodyAt(p.path) != nil {
			n++
			bytes += p.size
		}
	}
	return
}

func TestDF55ScanWindowRecallExactAndFewGets(t *testing.T) {
	for _, win := range []int64{0, 8 << 20, 4 << 20, 1 << 20} {
		t.Run(map[int64]string{0: "pre-DF55", 8 << 20: "window-8MiB", 4 << 20: "window-4MiB", 1 << 20: "window-1MiB"}[win], func(t *testing.T) {
			old := remoteScanWindow
			remoteScanWindow = win
			t.Cleanup(func() { remoteScanWindow = old })
			s, _, bodies, _, rs := df55Offloaded(t, 8, 2_500_000)
			packs, size := df55RemotePacks(s)
			before := rs.snapshot()
			rep, err := s.remoteRecall(nil, true)
			if err != nil || rep.Packs != packs {
				t.Fatalf("recall: %+v %v", rep, err)
			}
			d := remoteStatsDelta(rs.snapshot(), before)
			if err := s.reloadPacks(); err != nil {
				t.Fatal(err)
			}
			if n, _ := df55RemotePacks(s); n != 0 {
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
func TestDF55ScanWindowFaults(t *testing.T) {
	for _, mode := range []string{"429", "500", "short", "ignore", "badrange", "long", "corrupt", "416"} {
		t.Run(mode, func(t *testing.T) {
			s, dir, bodies, fault, _ := df55Offloaded(t, 4, 2_500_000)
			packs, _ := df55RemotePacks(s)
			fault.set(mode, 1)
			_, err := s.remoteRecall(nil, true)
			fault.set("", 0)
			if rerr := s.reloadPacks(); rerr != nil {
				t.Fatal(rerr)
			}
			left, _ := df55RemotePacks(s)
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
func TestDF55ScanWindowSeekAndCancel(t *testing.T) {
	old := remoteScanWindow
	remoteScanWindow = 256 << 10 // several windows per pack
	t.Cleanup(func() { remoteScanWindow = old })
	s, _, _, _, rs := df55Offloaded(t, 3, 2_500_000)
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

// forwardReader answers any ReadAt order exactly; forward order streams.
func TestDF55ForwardReaderAnyOrder(t *testing.T) {
	s, _, _, _, _ := df55Offloaded(t, 2, 2_500_000)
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


// TestDF55ScanBudgetBounded: with a budget of one window, concurrent scans still read exactly (those
// without a window read directly) and every window's budget is returned.
func TestDF55ScanBudgetBounded(t *testing.T) {
	oldW, oldB := remoteScanWindow, remoteScanBudget
	remoteScanWindow, remoteScanBudget = 256<<10, 256<<10
	t.Cleanup(func() { remoteScanWindow, remoteScanBudget = oldW, oldB })
	s, _, _, _, _ := df55Offloaded(t, 4, 2_500_000)
	var paths []string
	for _, p := range s.packSnap().packs {
		if remoteBodyAt(p.path) != nil {
			paths = append(paths, p.path)
		}
	}
	if len(paths) < 2 {
		t.Fatalf("%d remote packs", len(paths))
	}
	var wg sync.WaitGroup
	errs := make([]error, len(paths)*3)
	for k := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			path := paths[k%len(paths)]
			if held := remoteScanHeld.Load(); held > remoteScanBudget {
				errs[k] = fmt.Errorf("budget exceeded: %d held", held)
				return
			}
			_, _, errs[k] = verifyPackFile(path)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if held := remoteScanHeld.Load(); held != 0 {
		t.Fatalf("%d window bytes still held after every scan closed", held)
	}
}

// TestDF55DeepVerifyFewGetsAndExact: the streamed proof gives the same verdict and chunk count as the
// per-chunk walk with far fewer GETs, and holds no fan-out slot or window afterwards.
func TestDF55DeepVerifyFewGetsAndExact(t *testing.T) {
	gets := map[string]int64{}
	for _, c := range []struct {
		name   string
		stream bool
		win    int64
	}{{"pre-DF55", false, 0}, {"stream-direct", true, 0}, {"stream-windows", true, 4 << 20}} {
		t.Run(c.name, func(t *testing.T) {
			oldS, oldW := remoteDeepStream, remoteScanWindow
			remoteDeepStream, remoteScanWindow = c.stream, c.win
			t.Cleanup(func() { remoteDeepStream, remoteScanWindow = oldS, oldW })
			s, _, bodies, _, rs := df55Offloaded(t, 8, 2_500_000)
			before := rs.snapshot()
			res, err := s.Verify(true)
			if err != nil || !res.OK() || res.ChunksChecked == 0 {
				t.Fatalf("deep verify: %+v %v", res, err)
			}
			d := remoteStatsDelta(rs.snapshot(), before)
			gets[c.name] = d.Gets
			t.Logf("%s: %d chunks, %d packs, %d GETs, %d GET bytes", c.name, res.ChunksChecked, res.PacksChecked, d.Gets, d.GetBytes)
			if len(rs.sem) != 0 || remoteScanHeld.Load() != 0 {
				t.Fatalf("%d fan-out slots, %d window bytes held", len(rs.sem), remoteScanHeld.Load())
			}
			df22ReadAll(t, s, bodies)
		})
	}
	if gets["stream-windows"]*4 > gets["pre-DF55"] {
		t.Fatalf("deep verify GETs: pre-DF55 %d, streamed %d", gets["pre-DF55"], gets["stream-windows"])
	}
}

// TestDF55DeepVerifyFaults: persistent damage on every ranged GET fails deep verification; one damaged or
// transient answer is retried or refetched and passes; nothing is held afterwards.
func TestDF55DeepVerifyFaults(t *testing.T) {
	for _, mode := range []string{"corrupt", "ignore", "badrange", "short", "500"} {
		for _, n := range []int{1, 1 << 20} {
			t.Run(fmt.Sprintf("%s/n=%d", mode, n), func(t *testing.T) {
				s, _, bodies, fault, rs := df55Offloaded(t, 4, 2_500_000)
				fault.set(mode, n)
				res, err := s.Verify(true)
				fault.set("", 0)
				persistent := n > 1
				transient := mode == "500" || mode == "short"
				switch {
				case persistent && err == nil && res.OK():
					t.Fatalf("%s on every GET: deep verify passed", mode)
				case !persistent && transient && (err != nil || !res.OK()):
					t.Fatalf("one %s answer: deep verify failed: %+v %v", mode, res, err)
				}
				if len(rs.sem) != 0 || remoteScanHeld.Load() != 0 {
					t.Fatalf("%d fan-out slots, %d window bytes held", len(rs.sem), remoteScanHeld.Load())
				}
				df22ReadAll(t, s, bodies)
				if res, err := s.Verify(true); err != nil || !res.OK() {
					t.Fatalf("clean deep verify after the fault: %+v %v", res, err)
				}
			})
		}
	}
}
