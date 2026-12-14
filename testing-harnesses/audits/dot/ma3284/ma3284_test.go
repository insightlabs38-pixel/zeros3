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
	"sync/atomic"
	"testing"
	"time"
)

type ma3284Outcome struct {
	dt  time.Duration
	err error
}

func ma3284Replay(t *testing.T, shape string, delay time.Duration, change bool) {
	t.Helper()
	ma3282DeferredDoor.Store(change)
	defer ma3282DeferredDoor.Store(false)
	r := newDF22Remote(t)
	u, e := url.Parse(r.url)
	mustOK(t, e)
	p := httputil.NewSingleHostReverseProxy(u)
	var active atomic.Bool
	var calls, requested, wrote atomic.Int64
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if !active.Load() || req.Method != "GET" {
			p.ServeHTTP(w, req)
			return
		}
		calls.Add(1)
		var lo, hi int64
		if _, err := fmt.Sscanf(req.Header.Get("Range"), "bytes=%d-%d", &lo, &hi); err == nil && hi >= lo {
			requested.Add(hi - lo + 1)
		}
		if delay > 0 {
			select {
			case <-time.After(delay):
			case <-req.Context().Done():
				return
			}
		}
		c := &ma3282WriteCounter{ResponseWriter: w}
		p.ServeHTTP(c, req)
		wrote.Add(c.bytes)
	}))
	defer origin.Close()
	dir, data := df22Store(t, 5, 1_200_000)
	mustOK(t, RemoteInit(dir, remoteConfig{Endpoint: origin.URL, Bucket: r.bucket, Prefix: "ma3284", Region: "us-east-1"}))
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	rep, e := s.remoteOffload(opt)
	mustOK(t, e)
	if rep.Packs == 0 {
		t.Fatal("no offloaded packs")
	}
	rs, e := remoteStoreFor(dir)
	mustOK(t, e)
	rs.fills.settle()
	f := ma3275Fixture(t, s, data)
	srv, signer := newTestServerAndSignerFor(t, s)
	front := httptest.NewServer(srv)
	c := front.Client()
	c.Timeout = 8 * time.Second
	defer front.Close()
	var offsets []int64
	switch shape {
	case "cohort", "serial":
		for range 16 {
			offsets = append(offsets, f.lo)
		}
	case "two-spans":
		for i := range 16 {
			offsets = append(offsets, f.lo+int64(i%2)*16<<10)
		}
	case "spread":
		_, m, e := s.headServed("b", f.key)
		mustOK(t, e)
		for i := 0; i < m.chunkCount() && len(offsets) < 16; i++ {
			if m.length(i) >= 12288 {
				off := m.start(i) + 4096
				offsets = append(offsets, off, off)
			}
		}
		if len(offsets) != 16 {
			t.Fatal("spread fixture needs at least eight chunks")
		}
	default:
		t.Fatal("unknown scenario")
	}
	body := data[f.key]
	read := func(req *http.Request, off int64) ma3284Outcome {
		start := time.Now()
		res, e := c.Do(req)
		if e != nil {
			return ma3284Outcome{err: e}
		}
		defer res.Body.Close()
		got, e := io.ReadAll(res.Body)
		span := fmt.Sprintf("bytes %d-%d/%d", off, off+4095, len(body))
		if e != nil || res.StatusCode != 206 || res.Header.Get("Content-Range") != span || !bytes.Equal(got, body[off:off+4096]) {
			return ma3284Outcome{err: fmt.Errorf("signed range %d code %d len %d %v", off, res.StatusCode, len(got), e)}
		}
		return ma3284Outcome{dt: time.Since(start)}
	}
	active.Store(true)
	start := make(chan struct{})
	done := make(chan ma3284Outcome, len(offsets))
	all := make([]time.Duration, 0, len(offsets))
	for _, off := range offsets {
		if off < 0 || off+4096 > int64(len(body)) {
			t.Fatal("range outside fixture", off)
		}
		req := mustSignedRequest(t, signer, "GET", front.URL+"/b/"+f.key, nil)
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+4095))
		if shape == "serial" {
			v := read(req, off)
			mustOK(t, v.err)
			all = append(all, v.dt)
		} else {
			go func() { <-start; done <- read(req, off) }()
		}
	}
	close(start)
	if shape != "serial" {
		for range offsets {
			v := <-done
			mustOK(t, v.err)
			all = append(all, v.dt)
		}
	}
	rs.fills.settle()
	df88Quiet(t, rs)
	active.Store(false)
	sort.Slice(all, func(i, j int) bool { return all[i] < all[j] })
	if len(all) != 16 || calls.Load() == 0 || wrote.Load() == 0 {
		t.Fatal("empty transport receipt", shape)
	}
	t.Logf("MA3284 exact scenario=%s origin_delay_ms=%d defer=%v replies=%d calls=%d ranges=%d bodies=%d hedges=%d p50=%d max=%d",
		shape, delay.Milliseconds(), change, len(all), calls.Load(), requested.Load(), wrote.Load(), rs.stats.Hedges.Load(), all[len(all)/2].Nanoseconds(), all[len(all)-1].Nanoseconds())
}
func TestMA3284NaturalSignedRangeReplay(t *testing.T) {
	for _, shape := range []string{"cohort", "two-spans", "serial", "spread"} {
		for _, delay := range []time.Duration{0, 8 * time.Millisecond} {
			t.Run(fmt.Sprintf("%s/%s", shape, delay), func(t *testing.T) {
				for _, change := range []bool{false, true, false} {
					ma3284Replay(t, shape, delay, change)
				}
			})
		}
	}
}
