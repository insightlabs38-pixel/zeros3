package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"sync"
	"testing"
	"time"
)

// A research-only cohort spool. It is not a persistent cache, does not issue
// any server requests, and shares only one pinned owner fixture manifest.
type fan105Result struct {
	data  []byte
	err   error
	first time.Duration
}

func fan105Read(s *Store, sm *servedManifest, size int, want [32]byte, span bool, started time.Time) (r fan105Result) {
	if size > 2<<20 {
		r.err = fmt.Errorf("experiment spool budget")
		return
	}
	var rd objectReader
	if span {
		rd = s.openServedReaderFor(sm, byteRange{0, int64(size) - 1}, false)
	} else {
		rd = s.openBodyReaderFor(sm, byteRange{0, int64(size) - 1}, false)
	}
	defer rd.close()
	r.data = make([]byte, 0, size)
	for {
		b, e := rd.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			r.err = e
			return
		}
		if len(r.data) == 0 {
			r.first = time.Since(started)
		}
		if len(b) > size-len(r.data) {
			r.err = fmt.Errorf("size mismatch")
			return
		}
		r.data = append(r.data, b...)
	}
	if len(r.data) != size || sha256.Sum256(r.data) != want {
		r.err = fmt.Errorf("whole proof mismatch")
	}
	return
}
func TestBacklogFan105(t *testing.T) {
	root := os.Getenv("ZEROS3_FAN105_ROOT")
	objs := heat93Source(t, root)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	s.writeBinaryManifests = true
	for _, o := range objs {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(o.raw), true, ingestOptions{size: int64(len(o.raw)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", o.key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	opt := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true}, Profile: "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true}
	if _, e = s.AuthorityOptimize(t.Context(), opt); e != nil {
		t.Fatal(e)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	heat93Verify(t, s)
	sms := make([]*servedManifest, len(objs))
	for i, o := range objs {
		a, e := s.authLoad(o.sha)
		if e != nil || a == nil || a.Form != authFormRep {
			t.Fatal("canonical form", a, e)
		}
		m, e := s.lookupObject("b", o.key)
		if e != nil {
			t.Fatal(e)
		}
		sms[i], e = s.servedManifest(m.manifestUUID, m.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, mode := range []string{"independent", "span64MiB", "verified-cohort"} {
		for _, n := range []int{1, 2, 4} {
			for _, shape := range []string{"same", "mixed"} {
				if n == 1 && shape == "mixed" {
					continue
				}
				s.SetWindowCache(0)
				if mode == "span64MiB" {
					s.SetWindowCache(64 << 20)
				}
				at, cpu := time.Now(), heat93CPU()
				var wg sync.WaitGroup
				start := make(chan struct{})
				results := make([]fan105Result, n)
				type flight struct {
					once   sync.Once
					done   chan struct{}
					result fan105Result
				}
				flights := make([]flight, len(objs))
				for i := range flights {
					flights[i].done = make(chan struct{})
				}
				var producerCount int
				var cmu sync.Mutex
				for j := 0; j < n; j++ {
					wg.Add(1)
					go func(j int) {
						defer wg.Done()
						<-start
						i := 0
						if shape == "mixed" {
							i = j % len(objs)
						}
						o := objs[i]
						read := func() fan105Result {
							cmu.Lock()
							producerCount++
							cmu.Unlock()
							return fan105Read(s, sms[i], len(o.raw), o.sha, mode == "span64MiB", at)
						}
						if mode == "verified-cohort" {
							f := &flights[i]
							f.once.Do(func() { f.result = read(); close(f.done) })
							<-f.done
							results[j] = f.result
							results[j].first = time.Since(at)
						} else {
							results[j] = read()
						}
					}(j)
				}
				close(start)
				wg.Wait()
				used, wall := heat93CPU()-cpu, time.Since(at)
				var first time.Duration
				for j, r := range results {
					i := 0
					if shape == "mixed" {
						i = j % len(objs)
					}
					if r.err != nil || !bytes.Equal(r.data, objs[i].raw) {
						t.Fatal(mode, n, shape, j, r.err)
					}
					first += r.first
				}
				st := s.WindowCacheStats()
				t.Logf("mode=%s clients=%d shape=%s physical_producers=%d wall=%s cpu=%s first_mean=%s span_hits=%d span_misses=%d", mode, n, shape, producerCount, wall, used, first/time.Duration(n), st.SpanHits, st.SpanMisses)
			}
		}
	}
	// Two independent waiters on the same observed flight. The departed
	// waiter must return before the producer, while the other still receives
	// exact verified content. The explicit start barrier makes the ordering deterministic.
	ctx, cancel := context.WithCancel(context.Background())
	ready, release := make(chan struct{}), make(chan struct{})
	var result fan105Result
	go func() {
		<-release
		result = fan105Read(s, sms[0], len(objs[0].raw), objs[0].sha, false, time.Now())
		close(ready)
	}()
	wait := func(c context.Context) (fan105Result, error) {
		select {
		case <-c.Done():
			return fan105Result{}, c.Err()
		case <-ready:
			return result, result.err
		}
	}
	gone := make(chan error, 1)
	go func() { _, e := wait(ctx); gone <- e }()
	stayed := make(chan fan105Result, 1)
	go func() { r, _ := wait(context.Background()); stayed <- r }()
	cancel()
	if e := <-gone; e != context.Canceled {
		t.Fatal("follower cancellation", e)
	}
	close(release)
	other := <-stayed
	if other.err != nil || !bytes.Equal(other.data, objs[0].raw) {
		t.Fatal("remaining reader lost exact result", other.err)
	}
	t.Log("canceled follower did not block or own one separately verified producer")
	heat93Verify(t, s)
}
