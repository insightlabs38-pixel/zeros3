package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type ma1473Peer struct {
	s    *Store
	srv  *Server
	path string
	reqs []*http.Request
	want [][]byte
}

func TestMA1473IndependentPresetFlights(t *testing.T) {
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_MANIFEST_CACHE_MIB", "16")
	var peers [2]ma1473Peer
	defer func() { ma1473Shared = false; ma1473Load = nil; ma1473DictRead = nil; ma1473ParsedManifest = nil }()
	serve := func(p *ma1473Peer, i int) bool {
		req := p.reqs[i].Clone(p.reqs[i].Context())
		w := httptest.NewRecorder()
		p.srv.ServeHTTP(w, req)
		return w.Code == http.StatusOK && bytes.Equal(w.Body.Bytes(), p.want[i])
	}
	purge := func(path string) {
		packDicts.Lock()
		for k := range packDicts.m {
			if k.path == path {
				delete(packDicts.m, k)
			}
		}
		packDicts.order = slices.DeleteFunc(packDicts.order, func(k packDictKey) bool { return k.path == path })
		packDicts.Unlock()
	}
	for i, n := range []int{420, 800} {
		root := t.TempDir()
		first, e := OpenStore(root)
		mustOK(t, e)
		mustOK(t, first.CreateBucket("valid"))
		objs := df47SmallObjects(n)
		for j := 0; j < n; j++ {
			k := fmt.Sprintf("o%03d", j)
			_, e = first.PutObject("valid", k, objs[k], "application/json", nil)
			mustOK(t, e)
		}
		first.sealSegments()
		mustOK(t, first.Close())
		_, e = repackStore(root, repackOptions{Compress: true, Recompress: true, MaxLivePercent: 100, TargetBytes: 64 << 20})
		mustOK(t, e)
		ss, e := OpenStore(root)
		mustOK(t, e)
		defer ss.Close()
		p := &peers[i]
		p.s = ss
		var signer testSigner
		p.srv, signer = newTestServerAndSignerFor(t, ss)
		for _, x := range ss.packSnap().packs {
			if x.presetDict {
				if p.path != "" {
					t.Fatal("more than one doc fixture pack")
				}
				p.path = x.path
			}
		}
		if p.path == "" {
			t.Fatal("fixture has no paid preset")
		}
		defer purge(p.path)
		for _, j := range []int{0, 7, 19, 36, 64, 100, 123, 150, 172, 244, 313, 388} {
			k := fmt.Sprintf("o%03d", j)
			uri := "/valid/" + k
			r := httptest.NewRequest("GET", uri, nil)
			signTestRequest(t, r, signer, uri, "", nil, time.Now(), nil)
			p.reqs = append(p.reqs, r)
			p.want = append(p.want, objs[k])
			id := len(p.reqs) - 1
			if !serve(p, id) {
				t.Fatal("valid preset warmup returned wrong bytes")
			}
			calls := 0
			purge(p.path)
			ma1473Load = func(_ string) { calls++ }
			if !serve(p, id) {
				t.Fatal("valid cold preset proof failed")
			}
			ma1473Load = nil
			if calls != 1 {
				p.reqs = p.reqs[:id]
				p.want = p.want[:id]
			}
		}
		if len(p.reqs) < 4 {
			t.Fatal("no cold dictionary hits in fixture")
		}
	}
	for _, delay := range []time.Duration{0, 3 * time.Millisecond} {
		for pair := 0; pair < 5; pair++ {
			for order := 0; order < 2; order++ {
				arm := (pair + order) % 2
				ma1473Shared = arm == 1
				for _, p := range &peers {
					purge(p.path)
				}
				var load [2]atomic.Int64
				var layout, miss atomic.Int64
				var wrong atomic.Bool
				ma1473Load = func(path string) {
					if path == peers[0].path {
						load[0].Add(1)
						if delay > 0 {
							time.Sleep(delay)
						}
					} else if path == peers[1].path {
						load[1].Add(1)
					} else {
						wrong.Store(true)
					}
				}
				ma1473DictRead = func(part, n int) {
					if part == 0 {
						layout.Add(int64(n))
					}
				}
				ma1473ParsedManifest = func() { miss.Add(1) }
				var ready, done sync.WaitGroup
				const clients = 16
				ready.Add(clients)
				done.Add(clients)
				start := make(chan struct{})
				span := make([]int64, clients)
				for i := range clients {
					go func(j int) {
						defer done.Done()
						p := &peers[j%2]
						idx := (j / 2) % len(p.reqs)
						ready.Done()
						<-start
						x := time.Now()
						if !serve(p, idx) {
							wrong.Store(true)
						}
						span[j] = time.Since(x).Nanoseconds()
					}(i)
				}
				ready.Wait()
				close(start)
				done.Wait()
				ma1473Load = nil
				ma1473DictRead = nil
				ma1473ParsedManifest = nil
				if wrong.Load() || miss.Load() != 0 {
					t.Fatal("valid read or manifest-cache control failed")
				}
				if arm == 1 && (load[0].Load() != 1 || load[1].Load() != 1) {
					t.Fatal("did not keep one distinct flight per path", load[0].Load(), load[1].Load())
				}
				first, second := int64(0), int64(0)
				for i, x := range span {
					if i%2 == 0 {
						first = max(first, x)
					} else {
						second = max(second, x)
					}
				}
				t.Logf("MA1473 pair=%d arm=%d delay=%d loads=%d/%d index_bytes=%d max_ns=%d/%d",
					pair, arm, delay.Nanoseconds(), load[0].Load(), load[1].Load(), layout.Load(), first, second)
			}
		}
	}
}
