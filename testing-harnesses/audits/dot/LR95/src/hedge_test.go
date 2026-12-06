package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type dictOutcome195 struct {
	d packDictValue
	e error
}

// Audit surrogate: one flight with at most one hedge, no cancellation.
// Return verified data only; wait for loser separately for instrumentation.
func raceDict195(wait time.Duration, load func(int) (packDictValue, error)) (packDictValue, error, func() int) {
	var wg sync.WaitGroup
	results := make(chan dictOutcome195, 2)
	sent := 0
	start := func() {
		lane := sent
		sent++
		wg.Go(func() { d, err := load(lane); results <- dictOutcome195{d, err} })
	}
	start()
	// A nil channel means this is a strict single-leader control.
	var tc <-chan time.Time
	var t *time.Timer
	if wait > 0 {
		t = time.NewTimer(wait)
		tc = t.C
		defer t.Stop()
	}
	finish := func() int { wg.Wait(); return sent }
	var failures int
	for {
		select {
		case <-tc:
			tc = nil
			if sent == 1 {
				start()
			}
		case r := <-results:
			if r.e == nil {
				return r.d, nil, finish
			}
			failures++
			if wait > 0 && sent == 1 {
				tc = nil
				start()
			}
			if failures == sent {
				return packDictValue{}, r.e, finish
			}
		}
	}
}

func TestLR95VerifiedHedge(t *testing.T) {
	r := newDF22Remote(t)
	target, e := url.Parse(r.url)
	if e != nil {
		t.Fatal(e)
	}
	reverse := httputil.NewSingleHostReverseProxy(target)
	var ranges, delay atomic.Int64
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.Method == "GET" && q.Header.Get("Range") != "" {
			ranges.Add(1)
			time.Sleep(time.Duration(delay.Load()))
		}
		reverse.ServeHTTP(w, q)
	}))
	defer ts.Close()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	dict := want157(t)
	temp, _, data := makeNative157(t, s, dict, dict[25<<10:105<<10])
	path := temp.packs[0].path
	_, entries, e := verifyPackFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.publishPack(tierCold, path, entries); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = df23Offload(t, dir, r, ts.URL)
	defer s.Close()
	st := s.packSnap()
	var loc packLoc
	found := false
	for _, l := range st.appendLocs(nil, data.sha) {
		if l.codec == packCodecNativeDict && remoteBodyAt(st.packs[l.pack].path) != nil {
			loc, found = l, true
			break
		}
	}
	if !found {
		t.Fatal("no offloaded dictionary")
	}
	bp := st.packs[loc.pack].path
	rb := remoteBodyAt(bp)
	if rb.readIndex(bp) == nil {
		t.Fatal("missing verified read index")
	}
	idxBytes, idxSHA := rb.side.ReadIndexBytes, rb.side.ReadIndexSHA256
	for _, lane := range []struct {
		name           string
		index, failure bool
		delay, lone    time.Duration
	}{
		{"flat-index", true, false, 0, 0},
		{"flat-fallback", false, false, 6 * time.Millisecond, 0},
		{"shared-wire", false, false, 24 * time.Millisecond, 0},
		{"private-leader", false, false, 6 * time.Millisecond, 20 * time.Millisecond},
		{"failed-leader", false, true, 6 * time.Millisecond, 0},
	} {
		if lane.index {
			rb.side.ReadIndexBytes, rb.side.ReadIndexSHA256 = idxBytes, idxSHA
		} else {
			rb.side.ReadIndexBytes, rb.side.ReadIndexSHA256 = 0, ""
		}
		delay.Store(int64(lane.delay))
		widths := []time.Duration{0, 2 * time.Millisecond, 8 * time.Millisecond, 16 * time.Millisecond}
		for rep := range 5 {
			for j := range widths {
				width := widths[(j+rep)%len(widths)]
				remoteStores.Delete(dir)
				from := ranges.Load()
				var decoded atomic.Int64
				start := time.Now()
				v, e, drain := raceDict195(width, func(which int) (packDictValue, error) {
					if which == 0 && lane.lone != 0 {
						time.Sleep(lane.lone)
					}
					if which == 0 && lane.failure {
						return packDictValue{}, errors.New("test-only unavailable leader")
					}
					decoded.Add(1)
					return st.readNativeDict(data.sha, loc)
				})
				response := time.Since(start).Nanoseconds()
				if lane.failure && width == 0 {
					if e == nil || len(v.data) != 0 {
						t.Fatal("failed leader supplied data")
					}
				} else if e != nil || !bytes.Equal(v.data, dict) || v.model == nil {
					t.Fatalf("%s: incorrect verified result %v", lane.name, e)
				}
				attempts := drain()
				work := time.Since(start).Nanoseconds()
				fmt.Printf("LR95WIRE %s %d %d %d %d %d %d %d %t\n", lane.name, rep, width.Milliseconds(), response, work, attempts, decoded.Load(), ranges.Load()-from, e == nil)
			}
		}
	}
}
