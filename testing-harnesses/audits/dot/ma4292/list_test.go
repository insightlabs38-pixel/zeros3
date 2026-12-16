package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma4292Mode atomic.Uint32
var ma4292Borrows atomic.Int64

type ma4292Writer struct {
	*httptest.ResponseRecorder
	before func()
}

func (w *ma4292Writer) Write(p []byte) (int, error) {
	if w.before != nil {
		w.before()
		w.before = nil
	}
	return w.ResponseRecorder.Write(p)
}

func ma4292CPU(t *testing.T) int64 {
	t.Helper()
	var m syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &m))
	return m.Utime.Nano() + m.Stime.Nano()
}
func TestMA4292ListManifestPage(t *testing.T) {
	useProductionLayout(t)
	defer ma4292Mode.Store(0)
	e := p2New(t)
	body := bytes.Repeat([]byte("same data, different object metadata.\n"), 91)
	put := func(k string) {
		_, e := e.s.PutObject("b", k, body, "text/plain", nil)
		mustOK(t, e)
	}
	for i := range 640 {
		put(fmt.Sprintf("dense/row-%03d", i))
	}
	e.s.sealSegments()
	for group := range 12 {
		for row := range 64 {
			put(fmt.Sprintf("spread/row-%03d-%02d", row, group))
		}
		if group < 6 {
			for j := range 4 {
				put(fmt.Sprintf("folder/p%02d/子-%d", group, j))
			}
		}
		e.s.sealSegments()
	}
	packCount := len(e.s.packSnap().packs)
	if packCount <= 8 {
		t.Fatal("need more variegated sealed manifest segment paths", packCount)
	}
	inactive := func() {
		c := &e.s.fds
		c.mu.Lock()
		defer c.mu.Unlock()
		for _, f := range c.m {
			if f.refs != 0 {
				t.Error("held manifest FD before response write", f.refs)
			}
		}
	}
	type q struct {
		name, query string
		keys        int
	}
	panels := []q{
		{"dense", "list-type=2&prefix=dense%2F&max-keys=512", 512},
		{"spread", "list-type=2&prefix=spread%2F&max-keys=512", 512},
		{"small", "list-type=2&prefix=dense%2F&max-keys=8", 8},
		{"delimiter", "list-type=2&prefix=folder%2F&delimiter=%2F&max-keys=8&encoding-type=url", 0},
		{"empty", "list-type=2&prefix=absent%2F&max-keys=512", 0},
	}
	reps, rounds := 4, 6
	if testRace {
		reps, rounds = 1, 1
	}
	for _, cache := range []string{"cold", "some-hit"} {
		if cache == "some-hit" {
			for j := range 24 {
				_, _, err := e.s.HeadObject("b", fmt.Sprintf("dense/row-%03d", j))
				mustOK(t, err)
				_, _, err = e.s.HeadObject("b", fmt.Sprintf("spread/row-%03d-%02d", j/12, j%12))
				mustOK(t, err)
			}
			if e.s.mcache.stats().Entries == 0 {
				t.Fatal("warm cache control did not seed")
			}
		}
		for _, p := range panels {
			call := func() []byte {
				req := mustSignedRequest(t, e.signer, http.MethodGet, "http://test.invalid/b?"+p.query, nil)
				req.RequestURI = req.URL.RequestURI()
				w := &ma4292Writer{ResponseRecorder: httptest.NewRecorder(), before: inactive}
				e.srv.ServeHTTP(w, req)
				if w.Code != 200 || w.before != nil {
					t.Fatal("failed LIST or no cleanup boundary", p.name, w.Code, w.Body.String())
				}
				return w.Body.Bytes()
			}
			ma4292Mode.Store(0)
			start := ma4292Borrows.Load()
			want := call()
			borrows := ma4292Borrows.Load() - start
			if bytes.Count(want, []byte("<LastModified>")) != p.keys {
				t.Fatal("wrong signed page cardinality", p.name, p.keys)
			}
			if cache == "cold" && p.keys > 0 && borrows != int64(p.keys) || p.keys == 0 && borrows != 0 {
				t.Fatal("projection did not use planned sealed manifests", p.name, cache, borrows, p.keys)
			}
			if p.name == "delimiter" && bytes.Count(want, []byte("<CommonPrefixes>")) != 6 {
				t.Fatal("missing groups")
			}
			cached := e.s.mcache.stats()
			for r := range rounds {
				for a := range 4 {
					mode := uint32((a + r) & 3)
					ma4292Mode.Store(mode)
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					d0, c0, now := ma4292Borrows.Load(), ma4292CPU(t), time.Now()
					for range reps {
						if !bytes.Equal(call(), want) {
							t.Fatal("signed XML differs", p.name, mode)
						}
					}
					ns, cpu := time.Since(now).Nanoseconds(), ma4292CPU(t)-c0
					runtime.ReadMemStats(&m1)
					n := ma4292Borrows.Load() - d0
					if mode&1 == 0 && n != borrows*int64(reps) || p.keys == 0 && n != 0 || n > borrows*int64(reps) {
						t.Fatal("unexpected descriptor count", cache, p.name, mode, n, borrows)
					}
					next := e.s.mcache.stats()
					if cached.Entries != next.Entries || cached.Loads != next.Loads {
						t.Fatal("listing polluted serving manifest cache")
					}
					t.Logf("MA4292 listing placement=%s cache=%s round=%d arm=%d n=%d keys=%d acquires=%d cpu_ns=%d wall_ns=%d alloc=%d", p.name, cache, r, mode, reps, p.keys, n, cpu, ns, m1.TotalAlloc-m0.TotalAlloc)
				}
			}
		}
	}
	t.Logf("MA4292 exact lists and released manifest resources packs=%d", packCount)
}
