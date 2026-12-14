package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type ma3275Target struct {
	key         string
	body        *remoteBody
	lo, at, end int64
}

func ma3275Fixture(t *testing.T, s *Store, bodies map[string][]byte) ma3275Target {
	keys := make([]string, 0, len(bodies))
	for k := range bodies {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	st := s.packSnap()
	for _, k := range keys {
		_, m, err := s.headServed("b", k)
		mustOK(t, err)
		for i := 0; i < m.chunkCount(); i++ {
			loc, ok := st.lookup(m.sum(i))
			if !ok || m.length(i) < 32<<10 {
				continue
			}
			b := remoteBodyAt(st.packs[loc.pack].path)
			if b == nil {
				continue
			}
			lo, hi, ok := st.remoteSpanRange(loc, b, 8192, 8192+4096)
			if !ok {
				continue
			}
			at := (lo + b.side.Offset) / remotePageBytes * remotePageBytes
			end := (hi + b.side.Offset + remotePageBytes - 1) / remotePageBytes * remotePageBytes
			if at < 2*remotePageBytes || end-at > 2*remotePageBytes || end > b.side.ObjectSize {
				continue
			}
			return ma3275Target{k, b, m.start(i) + 8192, at, end}
		}
	}
	t.Fatal("fixture has no qualifying small remotely authenticated span")
	return ma3275Target{}
}

func TestMA3275SignedOffloadedRangeCohort(t *testing.T) {
	t.Run("same physical span", func(t *testing.T) { ma3275SignedCohort(t, false) })
	t.Run("default serving cache", func(t *testing.T) { ma3275SignedCohort(t, true) })
}
func ma3275SignedCohort(t *testing.T, defaults bool) {
	if !defaults {
		// Ordinary repeated ranges can promote to a full chunk after
		// the admission door. Isolate the unchanged same-span case.
		t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	}
	r := newDF22Remote(t)
	oldH, oldFirst := remoteHedge, remoteHedgeFirst
	remoteHedge, remoteHedgeFirst = true, 20*time.Millisecond
	defer func() { remoteHedge, remoteHedgeFirst = oldH, oldFirst }()
	u, err := url.Parse(r.url)
	mustOK(t, err)
	p := httputil.NewSingleHostReverseProxy(u) // preserve signed Host
	var enabled atomic.Bool
	var ownerN, hedgeN, otherN atomic.Int64
	observed := make(chan string, 64)
	ownerSeen, hedgeSeen := make(chan struct{}, 1), make(chan struct{}, 16)
	owner, hedge := make(chan struct{}), make(chan struct{})
	var oOnce, hOnce sync.Once
	releaseOwner := func() { oOnce.Do(func() { close(owner) }) }
	releaseHedge := func() { hOnce.Do(func() { close(hedge) }) }
	var spec ma3275Target
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if enabled.Load() && req.Method == "GET" {
			select {
			case observed <- req.URL.Path + ":" + req.Header.Get("Range"):
			default:
			}
			var a, b int64
			_, e := fmt.Sscanf(req.Header.Get("Range"), "bytes=%d-%d", &a, &b)
			if e == nil && a == spec.at-remotePageBytes && b+1 == spec.end {
				ownerN.Add(1)
				select {
				case ownerSeen <- struct{}{}:
				default:
				}
				select {
				case <-owner:
				case <-req.Context().Done():
					return
				}
			} else if e == nil && a == spec.at && b+1 <= spec.end {
				hedgeN.Add(1)
				select {
				case hedgeSeen <- struct{}{}:
				default:
				}
				select {
				case <-hedge:
				case <-req.Context().Done():
					return
				}
			} else {
				otherN.Add(1)
			}
		}
		p.ServeHTTP(w, req)
	}))
	defer proxy.Close()
	defer releaseOwner()
	defer releaseHedge()
	dir, bodies := df22Store(t, 5, 1_200_000)
	mustOK(t, RemoteInit(dir, remoteConfig{Endpoint: proxy.URL, Bucket: r.bucket, Prefix: "ma3275", Region: "us-east-1"}))
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer func() { releaseOwner(); releaseHedge(); s.Close() }()
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	rep, err := s.remoteOffload(opt)
	mustOK(t, err)
	if rep.Packs == 0 {
		t.Fatal("no packs offloaded")
	}
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	rs.fills.settle()
	spec = ma3275Fixture(t, s, bodies)
	body := bodies[spec.key]
	srv, signer := newTestServerAndSignerFor(t, s)
	front := httptest.NewServer(srv)
	defer func() { releaseOwner(); releaseHedge(); front.Close() }()
	h := fmt.Sprintf("bytes=%d-%d", spec.lo, spec.lo+4095)
	cr := fmt.Sprintf("bytes %d-%d/%d", spec.lo, spec.lo+4095, len(body))
	read := func(req *http.Request) error {
		res, e := front.Client().Do(req)
		if e != nil {
			return e
		}
		defer res.Body.Close()
		got, e := io.ReadAll(res.Body)
		if e != nil || res.StatusCode != 206 || res.Header.Get("Content-Range") != cr ||
			!bytes.Equal(got, body[spec.lo:spec.lo+4096]) {
			return fmt.Errorf("signed GET: status=%d range=%q bytes=%d err=%v", res.StatusCode, res.Header.Get("Content-Range"), len(got), e)
		}
		return nil
	}
	newReq := func() *http.Request {
		req := mustSignedRequest(t, signer, "GET", front.URL+"/b/"+spec.key, nil)
		req.Header.Set("Range", h)
		return req
	}
	specKey, size := spec.body.side.Key, spec.body.side.ObjectSize
	for page := spec.at/remotePageBytes - 1; page < spec.end/remotePageBytes; page++ {
		rs.mu.Lock()
		pg := rs.pages[remotePageKey{key: specKey, idx: page}]
		rs.mu.Unlock()
		if pg != nil {
			t.Fatal("fixture range seeded before test")
		}
	}
	enabled.Store(true)
	rs.prefetch(specKey, size, [][2]int64{{spec.at - remotePageBytes, spec.end}})
	select {
	case <-ownerSeen:
	case <-time.After(5 * time.Second):
		t.Fatal("no held real-pack prefetch")
	}
	beforeWaits := rs.stats.Waits.Load()
	const readers = 16
	done := make(chan error, readers)
	for range readers {
		req := newReq()
		go func() { done <- read(req) }()
	}
	df98WaitWaits(t, rs, beforeWaits+readers)
	want := int64(2)
	if ma3275Grouped || defaults {
		want = 1
	}
	for range want {
		select {
		case <-hedgeSeen:
		case <-time.After(5 * time.Second):
			var log []string
			for len(observed) > 0 {
				log = append(log, <-observed)
			}
			t.Fatalf("expected %d alternates, got %d, others %d reads=%v target=%d:%d waits=%d hedges=%d hedgebytes=%d",
				want, hedgeN.Load(), otherN.Load(), log, spec.at, spec.end, rs.stats.Waits.Load()-beforeWaits, rs.stats.Hedges.Load(), rs.stats.HedgeBytes.Load())
		}
	}
	// Let the cohorts already waiting on the fill observe the held alternate.
	// Gates establish order; elapsed time is not a benchmark.
	time.Sleep(100 * time.Millisecond)
	releaseHedge()
	early := 0
	if ma3275Grouped && !defaults {
		for range readers {
			select {
			case e := <-done:
				mustOK(t, e)
				early++
			case <-time.After(5 * time.Second):
				t.Fatal("signed reader did not finish before owner release")
			}
		}
	} else {
		for range want {
			select {
			case e := <-done:
				mustOK(t, e)
				early++
			case <-time.After(5 * time.Second):
				t.Fatal("stock hedge did not finish")
			}
		}
	}
	if ownerN.Load() != 1 || (!defaults && (hedgeN.Load() != want || otherN.Load() != 0)) || (defaults && (hedgeN.Load() < 1 || otherN.Load() < 1)) {
		t.Fatalf("unexpected origin requests owner=%d alternate=%d other=%d", ownerN.Load(), hedgeN.Load(), otherN.Load())
	}
	rs.mu.Lock()
	pg := rs.pages[remotePageKey{key: specKey, idx: spec.at / remotePageBytes}]
	pending := pg != nil && !closedChan(pg.ready)
	rs.mu.Unlock()
	if !pending {
		t.Fatal("alternate published the held fill")
	}
	releaseOwner()
	for i := early; i < readers; i++ {
		select {
		case e := <-done:
			mustOK(t, e)
		case <-time.After(5 * time.Second):
			t.Fatal("signed reader did not finish after owner release")
		}
	}
	rs.fills.settle()
	df88Quiet(t, rs)
	mustOK(t, read(newReq()))
	if !defaults && (hedgeN.Load() != want || ownerN.Load() != 1 || otherN.Load() != 0) {
		t.Fatal("warm control made origin requests")
	}
	t.Logf("MA3275 exact signed=%d defaults=%v pre-owner=%d owner=%d hedge=%d other=%d bytes=%d", readers+1, defaults, early, ownerN.Load(), hedgeN.Load(), otherN.Load(), rs.stats.HedgeBytes.Load())
}
