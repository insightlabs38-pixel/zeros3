package main

import (
	"bytes"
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

func TestMA157NativeRemote(t *testing.T) {
	r := newDF22Remote(t)
	target, e := url.Parse(r.url)
	if e != nil {
		t.Fatal(e)
	}
	reverse := httputil.NewSingleHostReverseProxy(target)
	var ranges atomic.Uint64
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.Method == "GET" && q.Header.Get("Range") != "" {
			ranges.Add(1)
			time.Sleep(6 * time.Millisecond)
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
	temp, _, d := makeNative157(t, s, dict, dict[25<<10:105<<10])
	p := temp.packs[0].path
	_, en, e := verifyPackFile(p)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.publishPack(tierCold, p, en); e != nil {
		t.Fatal(e)
	}
	s.Close()
	s = df23Offload(t, dir, r, ts.URL)
	defer s.Close()
	st := s.packSnap()
	i := -1
	for j, pack := range st.packs {
		if remoteBodyAt(pack.path) != nil {
			i = j
			break
		}
	}
	if i < 0 {
		t.Fatal("no offloaded dictionary fixture")
	}
	rb := remoteBodyAt(st.packs[i].path)
	if rb.readIndex(st.packs[i].path) == nil {
		t.Fatal("missing authentic read index")
	}
	for _, indexed := range []bool{true, false} {
		if !indexed {
			rb.side.ReadIndexBytes, rb.side.ReadIndexSHA256 = 0, ""
		}

		for _, level := range []struct {
			name    string
			workers int
		}{{"solo", 1}, {"burst", 32}} {
			for _, m := range modeList157() {
				m.reset()
				if !indexed {
					remoteStores.Delete(dir)
				}
				before := ranges.Load()
				access := m.call(st, int32(i))
				var wg sync.WaitGroup
				ready := make(chan struct{})
				errs := make(chan error, level.workers)
				for j := 0; j < level.workers; j++ {
					wg.Go(func() {
						<-ready
						v, e := access(d.sha)
						if e == nil && !bytes.Equal(v.data, d.data) {
							e = fmt.Errorf("dictionary did not match")
						}
						errs <- e
					})
				}
				start := time.Now()
				close(ready)
				wg.Wait()
				ns := time.Since(start).Nanoseconds()
				close(errs)
				for e := range errs {
					if e != nil {
						t.Fatal(e)
					}
				}
				fmt.Printf("MA157REMOTE %t %s %s %d %d %d\n", indexed, level.name, m.name, m.loads(), ns, ranges.Load()-before)
				if (m.name == "both" || m.name == "share") && m.loads() != 1 {
					t.Fatal("dictionary was decoded redundantly")
				}
			}
		}
	}
}
