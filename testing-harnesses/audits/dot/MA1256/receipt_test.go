package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type ma1256ScanKey struct{}
type ma1256Gate struct {
	dynamic                        *ma1256Arbiter
	same                           string
	scan                           chan struct{}
	hits, sameScan, sameForeground atomic.Int64
}

var ma1256Limit atomic.Pointer[ma1256Gate]

type ma1256Arbiter struct {
	mu                   sync.Mutex
	wake                 chan struct{}
	active, scans, wants int
}

func (a *ma1256Arbiter) notify() {
	close(a.wake)
	a.wake = make(chan struct{})
}
func (a *ma1256Arbiter) take(ctx context.Context, bg bool) (func(), error) {
	a.mu.Lock()
	if !bg {
		a.wants++
	}
	for {
		if e := ctx.Err(); e != nil {
			if !bg {
				a.wants--
				a.notify()
			}
			a.mu.Unlock()
			return nil, e
		}
		if a.active < remoteFanout && (!bg || a.wants == 0 || a.scans < remoteFanout-2) {
			a.active++
			if bg {
				a.scans++
			} else {
				a.wants--
			}
			a.mu.Unlock()
			return func() {
				a.mu.Lock()
				a.active--
				if bg {
					a.scans--
				}
				a.notify()
				a.mu.Unlock()
			}, nil
		}
		ch := a.wake
		a.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
		}
		a.mu.Lock()
	}
}
func (a *ma1256Arbiter) empty() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.active == 0 && a.scans == 0 && a.wants == 0
}

type ma1256Delayer struct {
	base    http.RoundTripper
	d       time.Duration
	started chan struct{}
	once    sync.Once
	gets    atomic.Int64
}

func (del *ma1256Delayer) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method == http.MethodGet && r.Header.Get("Range") != "" {
		del.gets.Add(1)
		del.once.Do(func() { close(del.started) })
		if del.d > 0 {
			timer := time.NewTimer(del.d)
			defer timer.Stop()
			select {
			case <-timer.C:
			case <-r.Context().Done():
				return nil, r.Context().Err()
			}
		}
	}
	return del.base.RoundTrip(r)
}

type ma1256Pack struct {
	path string
	size int64
	sha  [32]byte
}

func TestMA1256NativeVerifyReserve(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "8")
	old := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = old })
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	add := func(k string, body []byte) {
		_, e = s.PutObject("b", k, body, "application/octet-stream", nil)
		mustOK(t, e)
		s.sealSegments()
	}
	for i := range 22 {
		add(fmt.Sprintf("short-%d", i), genRandomBytes(int64(123810+i), 768<<10))
	}
	reach, e := s.reachabilityScan(false, nil)
	mustOK(t, e)
	_, e = s.repack(reach, repackOptions{MaxLivePercent: 100, TargetBytes: 256 << 10, ConsolidateBelow: 850 << 10, ConsolidateMin: 2})
	mustOK(t, e)
	for i := range 10 {
		add(fmt.Sprintf("medium-%d", i), genRandomBytes(int64(123850+i), 1200<<10))
	}
	for i := range 3 {
		add(fmt.Sprintf("wide-%d", i), genRandomBytes(int64(123870+i), 5<<20))
	}
	release, e := os.ReadFile("../../ma1171/inputs/sqlite-autoconf-3550000.tar.gz")
	mustOK(t, e)
	add("foreground", release)
	mustOK(t, s.Close())
	_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, e)
	origin := newDF22Remote(t)
	df22Init(t, root, origin, "ma1256")
	s, e = OpenStore(root)
	mustOK(t, e)
	var all []ma1256Pack
	for _, p := range s.packSnap().packs {
		if p.tier != tierCold {
			continue
		}
		f, e := os.Open(p.path)
		mustOK(t, e)
		sum := sha256.New()
		size, e := io.Copy(sum, f)
		mustOK(t, e)
		mustOK(t, f.Close())
		all = append(all, ma1256Pack{p.path, size, [32]byte(sum.Sum(nil))})
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	opt.BundleBelow = 0
	report, e := s.remoteOffload(opt)
	mustOK(t, e)
	if report.VerifyBytes != report.ObjectBytes {
		t.Fatal("offload proof incomplete")
	}
	var short, medium, wide []ma1256Pack
	for _, p := range all {
		if remoteBodyAt(p.path) == nil {
			continue
		}
		if p.size <= 512<<10 {
			short = append(short, p)
		} else if p.size < 2<<20 {
			medium = append(medium, p)
		} else if p.size > 4<<20 {
			wide = append(wide, p)
		}
	}
	if len(short) < 22 || len(medium) < 10 || len(wide) < 3 {
		t.Fatal("physical controls unavailable", len(short), len(medium), len(wide))
	}
	targets := append(slices.Clone(short[:22]), medium[:10]...)
	targets = append(targets, wide[:3]...)
	_, man, e := s.HeadObject("b", "foreground")
	mustOK(t, e)
	if len(man.Chunks) == 0 {
		t.Fatal("missing physical foreground body")
	}
	sum, e := decodeHexSHA256(man.Chunks[0].SHA256)
	mustOK(t, e)
	st := s.packSnap()
	loc, ok := st.lookup(sum)
	if !ok {
		t.Fatal("foreground record not packed")
	}
	sharedPath := st.packs[loc.pack].path
	if remoteBodyAt(sharedPath) == nil {
		t.Fatal("foreground pack not remote")
	}
	found := false
	for _, p := range targets {
		found = found || p.path == sharedPath
	}
	if !found {
		for _, p := range all {
			if p.path == sharedPath {
				targets = append(targets, p)
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("same-pack scan control not selected")
	}
	ma1231Mode.Store(0)
	ma1256Limit.Store(nil)
	truth, e := s.Verify(true)
	mustOK(t, e)
	if !truth.OK() {
		t.Fatal(truth.Issues)
	}
	expect, e := json.Marshal(truth)
	mustOK(t, e)
	mustOK(t, s.Close())
	closeRemoteStore(root)
	for _, lane := range []struct {
		delay time.Duration
		peers int
	}{{3 * time.Millisecond, 32}, {12 * time.Millisecond, 32}, {12 * time.Millisecond, 0}} {
		delay := lane.delay
		t.Run(fmt.Sprintf("%s/%d", delay, lane.peers), func(t *testing.T) {
			for pair := range 3 {
				for j := range 5 {
					mode := (pair + j) % 5
					if mode == 0 {
						ma1231Mode.Store(0)
					} else {
						ma1231Mode.Store(2)
					}
					s, e = OpenStore(root)
					mustOK(t, e)
					rs, e := remoteStoreFor(root)
					mustOK(t, e)
					ma1256Limit.Store(nil)
					if mode > 1 {
						b := remoteBodyAt(sharedPath)
						if b == nil {
							t.Fatal("shared pack URL missing")
						}
						gate := &ma1256Gate{same: rs.objectURL(b.side.Key, "")}
						if mode == 4 {
							gate.dynamic = &ma1256Arbiter{wake: make(chan struct{})}
						} else {
							gate.scan = make(chan struct{}, remoteFanout-(mode-1))
						}
						ma1256Limit.Store(gate)
					}
					base := rs.http.Transport
					if base == nil {
						base = http.DefaultTransport
					}
					track := &ma1256Delayer{base: base, d: delay, started: make(chan struct{})}
					original := rs.http
					copyClient := *rs.http
					copyClient.Transport = track
					rs.http = &copyClient
					h, signer := newTestServerAndSignerFor(t, s)
					server := httptest.NewServer(h)
					ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
					reqs := make([]*http.Request, lane.peers)
					want := make([][]byte, len(reqs))
					lat := make([]int64, len(reqs))
					for i := range reqs {
						lo := 1024 + (79189*i)%(len(release)-4096-1024)
						r := mustSignedRequest(t, signer, http.MethodGet, server.URL+"/b/foreground", nil).WithContext(ctx)
						r.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", lo, lo+4095))
						reqs[i], want[i] = r, release[lo:lo+4096]
					}
					runtime.GC()
					ma1231ActualPeak.Store(0)
					ma1231ChargedPeak.Store(0)
					before := rs.snapshot()
					start := time.Now()
					var scans, peers sync.WaitGroup
					scans.Go(func() {
						r, e := s.Verify(true)
						if e != nil || !r.OK() {
							t.Errorf("native deep verification differs %v %v", e, r.Issues)
							return
						}
						raw, e := json.Marshal(r)
						if e != nil || !bytes.Equal(raw, expect) {
							t.Errorf("native Verify receipt differs %v", e)
						}
					})
					select {
					case <-track.started:
					case <-ctx.Done():
						t.Error("no scan dispatch")
					}
					for w := range 4 {
						peers.Go(func() {
							for i := w; i < len(reqs); i += 4 {
								t0 := time.Now()
								rsp, e := server.Client().Do(reqs[i])
								if e != nil {
									t.Error(e)
									return
								}
								got, e := io.ReadAll(rsp.Body)
								rsp.Body.Close()
								lat[i] = time.Since(t0).Nanoseconds()
								if e != nil || rsp.StatusCode != 206 || !bytes.Equal(got, want[i]) {
									t.Errorf("exact peer range mismatch %d %v", i, e)
									return
								}
							}
						})
					}
					scans.Wait()
					scan := time.Since(start)
					peers.Wait()
					deadline := time.Now().Add(5 * time.Second)
					for rs.ahead.Load() != 0 && time.Now().Before(deadline) {
						time.Sleep(time.Millisecond)
					}
					if rs.ahead.Load() != 0 || remoteScanHeld.Load() != 0 || ma1231Actual.Load() != 0 {
						t.Fatal("scan or prefetch unsettled")
					}
					done := rs.snapshot()
					last := time.Since(start)
					sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
					if track.gets.Load() == 0 {
						t.Fatal("missing control")
					}
					mid, tail, end := int64(0), int64(0), int64(0)
					if len(lat) > 0 {
						mid, tail, end = lat[15], lat[30], lat[31]
						if lat[0] == 0 {
							t.Fatal("missing signed peer")
						}
					}
					hits, marked, unmarked := int64(0), int64(0), int64(0)
					if cap := ma1256Limit.Load(); cap != nil {
						hits, marked, unmarked = cap.hits.Load(), cap.sameScan.Load(), cap.sameForeground.Load()
						if len(cap.scan) != 0 || cap.dynamic != nil && !cap.dynamic.empty() || hits == 0 || marked == 0 || lane.peers > 0 && unmarked == 0 {
							t.Fatal("same-pack classification or release was not exercised", hits, marked, unmarked, truth.ChunksChecked)
						}
					}
					ma1256Limit.Store(nil)
					t.Logf("delay=%d pair=%d mode=%d peers=%d peak=%d charged=%d get=%d bytes=%d peer_p50=%d peer_p95=%d peer_max=%d scan_end=%d settled=%d gate_hits=%d same_scan=%d same_foreground=%d verified_chunks=%d",
						delay.Nanoseconds(), pair, mode, len(reqs), ma1231ActualPeak.Load(), ma1231ChargedPeak.Load(), done.Gets-before.Gets, done.GetBytes-before.GetBytes, mid, tail, end, scan.Nanoseconds(), last.Nanoseconds(), hits, marked, unmarked, truth.ChunksChecked)
					cancel()
					server.Close()
					rs.http = original
					mustOK(t, s.Close())
					closeRemoteStore(root)
				}
			}
		})
	}
}
