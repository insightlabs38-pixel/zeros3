package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogNativeRepInterest2864(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	s.setRepMode(repModeOff)
	for i := 0; i < 8192; i++ {
		at := i * 503 % (len(raw) - 128)
		_, e = s.PutObject("fixture", fmt.Sprintf("ordinary/%05d", i), raw[at:at+128], "", nil)
		must(e)
	}
	type item struct {
		r     *repRoot
		floor int
		key   string
		body  []byte
	}
	var roots []item
	for i := 0; i < 3; i++ {
		var z bytes.Buffer
		w := gzip.NewWriter(&z)
		at := i * 2 << 20
		_, e = w.Write(raw[at : at+2<<20])
		must(e)
		must(w.Close())
		data := z.Bytes()
		key := fmt.Sprintf("rep/%d", i)
		n, e := s.PutObject("fixture", key, data, "application/gzip", nil)
		must(e)
		m, e := s.readVerifiedManifest(n.manifestUUID, n.manifestSHA256)
		must(e)
		r, f, e := s.repConstructAt(m, nil, nil, 0, true)
		must(e)
		roots = append(roots, item{r, f, key, bytes.Clone(data)})
		if i < 2 {
			must(s.publishRepRootAt(r, f))
			s.repAdopt(r)
		}
	}
	hold := s.maintRun.hold()
	defer hold()
	s.sealSegments()
	compare := func() {
		t.Helper()
		stock, e := s.liveManifestUUIDs()
		must(e)
		files, e := s.repRootFiles()
		must(e)
		live, got, e := s.repLiveRootInventory()
		must(e)
		if len(live) > len(files) || len(got) != len(files) {
			t.Fatal("small interest inventory not used", len(live), len(files), len(got))
		}
		for i, f := range files {
			if f != got[i] || live[f] != stock[f] {
				t.Fatal("exact live root intersection")
			}
		}
	}
	compare()
	for rep := 0; rep < 3; rep++ {
		for j := 0; j < 2; j++ {
			arm := (rep + j) % 2
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			at := time.Now()
			var live map[string]bool
			var files []string
			if arm == 0 {
				live, e = s.liveManifestUUIDs()
				must(e)
				files, e = s.repRootFiles()
				must(e)
			} else {
				live, files, e = s.repLiveRootInventory()
				must(e)
			}
			elapsed := time.Since(at)
			runtime.ReadMemStats(&m1)
			runtime.KeepAlive(live)
			runtime.KeepAlive(files)
			t.Logf("native actual root interest arm=%d rep=%d map=%d roots=%d allocation=%d wall=%s", arm, rep, len(live), len(files), m1.TotalAlloc-m0.TotalAlloc, elapsed)
		}
	}
	// A real new root is published after the builder's inventory is captured.
	// Its adoption must wait for the same derived rebuild and then add it.
	s.repInvalidate()
	ready, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var once sync.Once
	testHook = func(point string) {
		if point == "rep-interest-inventory-ready" {
			once.Do(func() { close(ready); <-release })
		}
	}
	go func() { s.repEnsure(); close(done) }()
	select {
	case <-ready:
	case <-time.After(30 * time.Second):
		close(release)
		<-done
		testHook = nil
		t.Fatal("native inventory hook not reached")
	}
	err := s.publishRepRootAt(roots[2].r, roots[2].floor)
	if err != nil {
		close(release)
		<-done
		testHook = nil
		t.Fatal(err)
	}
	adopted := make(chan struct{})
	go func() { s.repAdopt(roots[2].r); close(adopted) }()
	close(release)
	<-done
	<-adopted
	testHook = nil
	s.rep.catMu.RLock()
	_, ok := s.rep.cat.roots[roots[2].r.Rep]
	s.rep.catMu.RUnlock()
	if !ok || !s.rep.built.Load() {
		t.Fatal("published during build root missing from derived state")
	}
	for id := range roots[2].r.Descs {
		if s.repDescLookup(id) == nil {
			t.Fatal("new root descriptor absent")
		}
	}
	compare()
	// An actual retirement while a rebuild is in flight must not be
	// overwritten by that rebuild's final built marker.
	s.repInvalidate()
	ready, release, done = make(chan struct{}), make(chan struct{}), make(chan struct{})
	once = sync.Once{}
	testHook = func(point string) {
		if point == "rep-interest-inventory-ready" {
			once.Do(func() { close(ready); <-release })
		}
	}
	go func() { s.repEnsure(); close(done) }()
	select {
	case <-ready:
	case <-time.After(30 * time.Second):
		close(release)
		<-done
		testHook = nil
		t.Fatal("native inventory hook not reached")
	}
	err = s.retireRepRoot(roots[0].r.ManifestUUID)
	close(release)
	<-done
	testHook = nil
	must(err)
	if s.rep.built.Load() {
		t.Fatal("concurrent retirement invalidation overwritten")
	}
	s.repEnsure()
	if !s.rep.built.Load() {
		t.Fatal("native rebuild retry failed")
	}
	s.rep.catMu.RLock()
	_, retired := s.rep.cat.roots[roots[0].r.Rep]
	_, keep := s.rep.cat.roots[roots[2].r.Rep]
	s.rep.catMu.RUnlock()
	if retired || !keep {
		t.Fatal("exact derived catalog after retirement")
	}
	compare()
	for _, r := range roots {
		_, b, e := s.GetObject("fixture", r.key)
		must(e)
		if !bytes.Equal(b, r.body) {
			t.Fatal("exact original current object")
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
