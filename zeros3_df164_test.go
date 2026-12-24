package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df164Delay adds a round trip to every object GET that passes and counts them.
type df164Delay struct {
	h    http.Handler
	rtt  atomic.Int64
	gets atomic.Int64
	bad  atomic.Bool // flips a byte of every answer
}

func (d *df164Delay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.Header.Get("Range") != "" {
		d.gets.Add(1)
		time.Sleep(time.Duration(d.rtt.Load()))
		if d.bad.Load() {
			w = &df164Flip{ResponseWriter: w}
		}
	}
	d.h.ServeHTTP(w, r)
}

type df164Flip struct{ http.ResponseWriter }

func (f *df164Flip) Write(p []byte) (int, error) {
	q := slices.Clone(p)
	for i := 0; i < len(q); i += 512 {
		q[i] ^= 1
	}
	return f.ResponseWriter.Write(q)
}

// df164Store holds versions of one text as an authority history (a pin and deltas over it, two deep where the optimizer
// finds that cheaper), recoded cold and offloaded behind a df164Delay.
func df164Store(t *testing.T) (dir string, bodies map[string][]byte, net *df164Delay) {
	t.Helper()
	r := newDF22Remote(t)
	net = &df164Delay{h: http.DefaultServeMux}
	ts := httptest.NewServer(net)
	t.Cleanup(ts.Close)
	net.h = http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		NewServer(r.store, Credentials{AccessKeyID: "AKIADF22REMOTEACCESS1", SecretAccessKey: "DF22RemoteSecretKeyForZeroS3Tests012345"}, "us-east-1").ServeHTTP(w, q)
	})
	r.url = ts.URL
	dir = t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(164, 1))
	words := make([]string, 4096)
	for i := range words {
		words[i] = fmt.Sprintf("%x", rng.Uint64()>>(8*rng.IntN(7)))
	}
	var text []byte
	for len(text) < 3<<20 {
		text = append(append(text, words[rng.IntN(len(words))]...), " \n"[rng.IntN(8)/7])
	}
	bodies = map[string][]byte{}
	for v := range 4 {
		for range 300 { // edits all over the text: every frame of a delta names scattered base pieces
			at := rng.IntN(len(text) - 200)
			text = slices.Concat(text[:at], []byte(words[rng.IntN(len(words))]), text[at+rng.IntN(60):])
		}
		k := fmt.Sprintf("v%d", v)
		bodies[k] = text
		_, err := s.PutObject("b", k, text, "text/plain", nil)
		mustOK(t, err)
	}
	pol := defaultServeOptimizePolicy()
	pol.Profile, pol.Order, pol.MaxDepth, pol.MinSaving = "archive", "oldest", 4, 0.02
	_, err = s.AuthorityOptimize(context.Background(), pol)
	mustOK(t, err)
	mustOK(t, s.Close())
	past := time.Now().Add(-72 * time.Hour)
	mustOK(t, filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			err = os.Chtimes(p, past, past)
		}
		return err
	}))
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	_, err = compactStore(dir, authCompactOpts())
	mustOK(t, err)
	_, err = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, err)
	df22Init(t, dir, r, "")
	s, err = OpenStore(dir)
	mustOK(t, err)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	rep, err := s.remoteOffload(opt)
	mustOK(t, err)
	if rep.Packs == 0 {
		t.Fatal("nothing was offloaded")
	}
	mustOK(t, s.Close())
	closeRemoteStore(dir)
	return dir, bodies, net
}

func df164Read(s *Store, key string, lo, n int64) ([]byte, error) {
	_, sm, err := s.headServed("b", key)
	if err != nil {
		return nil, err
	}
	rd := s.openServedReader(sm, byteRange{lo, lo + n - 1})
	defer rd.close()
	var got []byte
	for {
		d, err := rd.next()
		if err == io.EOF {
			return got, nil
		}
		if err != nil {
			return got, err
		}
		got = append(got, d...)
	}
}

// Every read of an offloaded history returns the bytes that were written, with and without plans, for a page cache of
// ordinary size, one smaller than a plan's window and none; planned reads cost fewer requests than the control.
func TestDF164PlannedReads(t *testing.T) {
	dir, bodies, net := df164Store(t)
	old, oldCache := remotePlanned, remoteCacheBytes
	defer func() { remotePlanned, remoteCacheBytes = old, oldCache }()
	count := map[string]int64{}
	for _, c := range []struct {
		name    string
		planned bool
		cache   int64
	}{{"control", false, 64 << 20}, {"planned", true, 64 << 20}, {"small control", false, 512 << 10}, {"small", true, 512 << 10}, {"none", true, 0}} {
		remotePlanned, remoteCacheBytes = c.planned, c.cache
		rng := rand.New(rand.NewPCG(164, 2))
		for _, k := range []string{"v0", "v1", "v2", "v3"} {
			body := bodies[k]
			size := int64(len(body))
			for _, n := range []int64{1, 4 << 10, 100 << 10, 300 << 10, 1<<20 + 1, size} {
				for i := range 2 {
					lo := rng.Int64N(size - n + 1)
					if i == 1 && n < size { // a range at the end
						lo = size - n
					}
					s, err := OpenStore(dir)
					mustOK(t, err)
					before := net.gets.Load()
					got, err := df164Read(s, k, lo, n)
					if err != nil || !bytes.Equal(got, body[lo:lo+n]) {
						t.Fatalf("%s: %s [%d, +%d): %d bytes, %v", c.name, k, lo, n, len(got), err)
					}
					rs, err := remoteStoreFor(dir)
					mustOK(t, err)
					df80Idle(t, rs)
					count[c.name] += net.gets.Load() - before
					if n := rs.ahead.Load(); n != 0 {
						t.Fatalf("%s: %d bytes of plans still charged", c.name, n)
					}
					mustOK(t, s.Close())
					closeRemoteStore(dir)
				}
			}
		}
	}
	t.Logf("GETs: %v", count)
	if authCommitHook == nil && 3*count["planned"] > 2*count["control"] {
		t.Fatalf("planned reads made %d GETs, the control %d", count["planned"], count["control"])
	}
	if authCommitHook == nil && count["small"] > count["small control"] {
		t.Fatalf("with a small cache planned reads made %d GETs, the control %d", count["small"], count["small control"])
	}
}

// Damaged answers fail a planned read or are replaced; they never become data.
func TestDF164DamagedPlan(t *testing.T) {
	dir, bodies, net := df164Store(t)
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer func() { s.Close(); closeRemoteStore(dir) }()
	net.bad.Store(true)
	for _, n := range []int64{4 << 10, int64(len(bodies["v0"]))} {
		if got, err := df164Read(s, "v0", 0, n); err == nil {
			t.Fatalf("%d bytes read through damaged answers without an error (equal: %v)", n, bytes.Equal(got, bodies["v0"][:n]))
		} else if !bytes.Equal(got, bodies["v0"][:len(got)]) {
			t.Fatal("damaged bytes were returned before the error")
		}
	}
	net.bad.Store(false)
	for k, body := range bodies { // nothing damaged stayed in a cache
		if got, err := df164Read(s, k, 0, int64(len(body))); err != nil || !bytes.Equal(got, body) {
			t.Fatalf("%s after the damage: %d bytes, %v", k, len(got), err)
		}
	}
}

// Readers that stop early beside readers that do not: the latter get exact bytes though pages they need may belong to
// plans that are given up, and in the end nothing is in flight or charged.
func TestDF164EarlyClose(t *testing.T) {
	dir, bodies, net := df164Store(t)
	net.rtt.Store(int64(3 * time.Millisecond))
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer func() { s.Close(); closeRemoteStore(dir) }()
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	oldCache := remoteCacheBytes
	remoteCacheBytes = 4 << 20 // pages are fetched again and again
	defer func() { remoteCacheBytes = oldCache }()
	var wg sync.WaitGroup
	fail := make(chan error, 64)
	for w := range 6 {
		wg.Go(func() {
			rng := rand.New(rand.NewPCG(164, uint64(w)))
			for range 12 {
				k := fmt.Sprintf("v%d", rng.IntN(4))
				body := bodies[k]
				if w%2 == 0 { // stops after the first piece
					_, sm, err := s.headServed("b", k)
					if err != nil {
						fail <- err
						return
					}
					rd := s.openServedReader(sm, byteRange{0, int64(len(body)) - 1})
					d, err := rd.next()
					if err != nil || !bytes.Equal(d, body[:len(d)]) {
						fail <- fmt.Errorf("%s: first piece: %v", k, err)
					}
					rd.close()
					continue
				}
				n := []int64{4 << 10, 200 << 10, int64(len(body))}[rng.IntN(3)]
				lo := rng.Int64N(int64(len(body)) - n + 1)
				if got, err := df164Read(s, k, lo, n); err != nil || !bytes.Equal(got, body[lo:lo+n]) {
					fail <- fmt.Errorf("%s [%d, +%d): %d bytes, %v", k, lo, n, len(got), err)
				}
			}
		})
	}
	wg.Wait()
	close(fail)
	for err := range fail {
		t.Error(err)
	}
	df80Idle(t, rs)
	if n := rs.ahead.Load(); n != 0 {
		t.Fatalf("%d bytes of plans still charged", n)
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	for k, p := range rs.pages {
		if p.prev == nil {
			t.Fatalf("page %v is still pending", k)
		}
	}
}

// drop ends a fill nobody waits for, not one with a reader, nor one that is nearly over; a reader that comes to a page
// as its plan is given up fetches the page itself.
func TestDF164Drop(t *testing.T) {
	plan := func(rs *remoteStore, size int64, lo, hi int64) *remoteGroup {
		g := &remoteGroup{}
		rs.prefetchAs(df98Key, size, [][2]int64{{lo, hi}}, false, g)
		return g
	}
	settled := func(t *testing.T, rs *remoteStore) {
		t.Helper()
		done := make(chan struct{})
		go func() { rs.fills.settle(); close(done) }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatal("a fill nobody waits for is still under way")
		}
		if n := rs.ahead.Load(); n != 0 {
			t.Fatalf("%d bytes still charged", n)
		}
	}
	t.Run("unwanted", func(t *testing.T) {
		rs, o := df98Store(t, 2<<20)
		size := int64(len(o.data))
		o.holdAt(0)
		g := plan(rs, size, 0, 1<<20)
		<-o.seen
		g.drop() // the GET is held by the origin: only the drop can end it
		settled(t, rs)
		if d := rs.stats.Dropped.Load(); d != 1 {
			t.Fatalf("%d GETs given up", d)
		}
		o.release(0)
		got := make([]byte, 64<<10)
		mustOK(t, rs.readAt(df98Key, size, got, 100, true))
		if !bytes.Equal(got, o.data[100:100+len(got)]) {
			t.Fatal("wrong bytes after a drop")
		}
	})
	t.Run("wanted", func(t *testing.T) {
		rs, o := df98Store(t, 2<<20)
		remoteHedge = false
		size := int64(len(o.data))
		o.holdAt(0)
		g := plan(rs, size, 0, 1<<20)
		<-o.seen
		got, done := make([]byte, 4<<10), make(chan error, 1)
		go func() { done <- rs.readAt(df98Key, size, got, 5000, true) }()
		waiting := func() bool {
			rs.mu.Lock()
			defer rs.mu.Unlock()
			return rs.pages[remotePageKey{df98Key, 0}].waiting.Load() > 0
		}
		for deadline := time.Now().Add(5 * time.Second); !waiting(); time.Sleep(time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatal("the reader never waited")
			}
		}
		g.drop()
		o.release(0)
		mustOK(t, <-done)
		if !bytes.Equal(got, o.data[5000:5000+len(got)]) || rs.stats.Dropped.Load() != 0 || o.gets.Load() != 1 {
			t.Fatalf("dropped %d, %d GETs", rs.stats.Dropped.Load(), o.gets.Load())
		}
		settled(t, rs)
	})
	t.Run("small", func(t *testing.T) {
		rs, o := df98Store(t, 2<<20)
		o.holdAt(0)
		g := plan(rs, int64(len(o.data)), 0, remoteDropMin/2)
		<-o.seen
		g.drop()
		o.release(0)
		settled(t, rs)
		if rs.stats.Dropped.Load() != 0 {
			t.Fatal("a fill that was nearly over was given up")
		}
	})
	t.Run("lost race", func(t *testing.T) {
		rs, o := df98Store(t, 2<<20)
		remoteHedge = false
		size := int64(len(o.data))
		o.holdAt(0)
		ctx, cancel := context.WithCancelCause(rs.life)
		pages, owned := rs.acquire(df98Key, 0, 31)
		filled := make(chan struct{})
		go func() { rs.fill(ctx, df98Key, size, pages, owned, 0, false); close(filled) }()
		<-o.seen
		got, done := make([]byte, 4<<10), make(chan error, 1)
		go func() { done <- rs.readAt(df98Key, size, got, 70000, true) }()
		df98WaitWaits(t, rs, 1)
		cancel(errRemoteDropped) // whatever the waiters
		<-filled
		o.release(0)
		mustOK(t, <-done)
		if !bytes.Equal(got, o.data[70000:70000+len(got)]) {
			t.Fatal("wrong bytes")
		}
	})
	t.Run("real failure", func(t *testing.T) { // an error is not a drop
		rs, o := df98Store(t, 2<<20)
		oldA := remoteAttempts
		remoteAttempts = 1
		defer func() { remoteAttempts = oldA }()
		o.mu.Lock()
		o.fail = true
		o.mu.Unlock()
		if err := rs.readAt(df98Key, int64(len(o.data)), make([]byte, 10), 0, true); err == nil || errors.Is(err, errRemoteDropped) {
			t.Fatalf("got %v", err)
		}
	})
}

// coalesce covers every range, never adds a gap over the limit, keeps requests that have slots apart, and bridges the
// narrowest gaps first once they have not.
func TestDF164Coalesce(t *testing.T) {
	const k = 1 << 10
	r := &remoteStore{}
	r.link.rtt, r.link.bw = 0.02, 125e6       // 2.5 MB: gapBytes 625 kB, 1.2 MB of link time over the slots at 2
	at := func(xs ...int64) (rs [][2]int64) { // ranges of 16 KiB at xs KiB
		for _, x := range xs {
			rs = append(rs, [2]int64{x * k, (x + 16) * k})
		}
		return rs
	}
	for _, c := range []struct {
		name  string
		in    [][2]int64
		slots int
		want  [][2]int64
	}{
		{"near", at(0, 80, 200), 6, [][2]int64{{0, 96 * k}, {200 * k, 216 * k}}},
		{"apart while slots last", at(0, 300, 600), 6, at(0, 300, 600)},
		{"unsorted and overlapping", [][2]int64{{500 * k, 600 * k}, {0, 10 * k}, {550 * k, 560 * k}}, 6, [][2]int64{{0, 10 * k}, {500 * k, 600 * k}}},
		{"narrowest first", at(0, 200, 300, 700), 3, [][2]int64{{0, 16 * k}, {200 * k, 316 * k}, {700 * k, 716 * k}}},
		{"never wide", at(0, 9000, 18000), 1, at(0, 9000, 18000)},
		{"one", at(7), 1, at(7)},
	} {
		if got := r.coalesce(slices.Clone(c.in), c.slots); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	rng := rand.New(rand.NewPCG(164, 3))
	for range 300 {
		in := make([][2]int64, 1+rng.IntN(40))
		for i := range in {
			lo := rng.Int64N(64 << 20)
			in[i] = [2]int64{lo, lo + 1 + rng.Int64N(200<<10)}
		}
		out := r.coalesce(slices.Clone(in), 1+rng.IntN(8))
		for _, x := range in {
			if !slices.ContainsFunc(out, func(o [2]int64) bool { return o[0] <= x[0] && x[1] <= o[1] }) {
				t.Fatalf("%v is not covered by %v", x, out)
			}
		}
		for i := 1; i < len(out); i++ {
			if out[i][0] <= out[i-1][1] {
				t.Fatalf("%v and %v touch", out[i-1], out[i])
			}
		}
	}
}

// A store with nothing offloaded has no planner, so local reads take none of these paths.
func TestDF164LocalHasNoPlanner(t *testing.T) {
	dir, _ := df22Store(t, 2, 1_200_000)
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	if s.newRemotePlanner(nil) != nil || s.newAuthCtx().planner() != nil {
		t.Fatal("a local store plans remote reads")
	}
	var p *remotePlanner // all of it is safe on a nil planner
	p.roll([]remoteWant{{len: 1, hi: 1}}, true).at(3)
	if n := p.start(make([]remoteWant, 3), 1, false); n != 3 {
		t.Fatal(n)
	}
	p.close()
}

// What a request plans is not held beyond its use: a whole read returns its share of the window budget, and its group
// keeps no page of a fill that is over.
func TestDF164ReleasesWhatItHolds(t *testing.T) {
	rs, o := df98Store(t, 4<<20)
	size := int64(len(o.data))
	g := &remoteGroup{}
	for i := range int64(8) {
		rs.prefetchAs(df98Key, size, [][2]int64{{i << 19, i<<19 + 100}}, i%2 == 0, g)
	}
	rs.fills.settle()
	g.mu.Lock()
	n := len(g.fills)
	g.mu.Unlock()
	if n != 0 {
		t.Fatalf("%d finished fills are still held", n)
	}
	dir, bodies, _ := df164Store(t)
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer func() { s.Close(); closeRemoteStore(dir) }()
	held := authLongHeld.Load()
	for k, body := range bodies {
		if got, err := df164Read(s, k, 0, int64(len(body))); err != nil || !bytes.Equal(got, body) {
			t.Fatal(k, err)
		}
	}
	c := s.newAuthCtx()
	if !c.holdRun(1<<20) || authLongHeld.Load() != held+1<<20 {
		t.Fatal("a run window was not charged")
	}
	c.holdRun(-1 << 30) // never more than it holds
	c.holdRun(300)
	if c.holdRun(authLongBudget) {
		t.Fatal("a window beyond the budget was granted")
	}
	c.close()
	if n := authLongHeld.Load(); n != held {
		t.Fatalf("%d window bytes held, %d before", n, held)
	}
}

// Sequential readers of one offloaded base, interleaved as a decoder's workers are, with skips, short and long steps and
// more readers than are told apart: every read is exact, and reading on takes fewer requests than it did.
func TestDF164RunWindows(t *testing.T) {
	dir, bodies, net := df164Store(t)
	var body []byte
	var gets [2]int64
	for i, planned := range []bool{false, true} {
		old := remotePlanned
		remotePlanned = planned
		s, err := OpenStore(dir)
		mustOK(t, err)
		c := s.newAuthCtx()
		for k, b := range bodies { // a delta, so that a window costs more than one request
			sha := sha256.Sum256(b)
			if rec, err := s.authLoad(sha); err == nil && rec != nil && rec.Form == authFormDelta && (body == nil || bytes.Equal(body, b)) {
				body = bodies[k]
			}
		}
		if body == nil {
			t.Fatal("no delta in the history")
		}
		b, _, err := c.body(sha256.Sum256(body), int64(len(body)), 1)
		mustOK(t, err)
		l := &authLockedAt{b: b, x: &authLong{c: c}}
		before := net.gets.Load()
		rng := rand.New(rand.NewPCG(164, 5))
		size := int64(len(body))
		at := make([]int64, authRuns+1)
		for r := range at {
			at[r] = size * int64(r) / int64(len(at))
		}
		for range 60 {
			r := rng.IntN(len(at))
			n := min([]int64{1, 700, 64 << 10, authReadPiece, authReadPiece, 700 << 10}[rng.IntN(6)], size-at[r])
			if rng.IntN(12) == 0 {
				at[r] = rng.Int64N(size)
				n = min(n, size-at[r])
			}
			p := make([]byte, n)
			if k, err := l.ReadAt(p, at[r]); err != nil && err != io.EOF || int64(k) != n || !bytes.Equal(p, body[at[r]:at[r]+n]) {
				t.Fatalf("planned %v: [%d, +%d): %d bytes, %v", planned, at[r], n, k, err)
			}
			if at[r] += n; at[r] >= size {
				at[r] = 0
			}
		}
		c.close()
		if n := c.runHeld.Load(); n != 0 {
			t.Fatalf("%d bytes of run windows still charged", n)
		}
		gets[i] = net.gets.Load() - before
		mustOK(t, s.Close())
		closeRemoteStore(dir)
		remotePlanned = old
	}
	t.Logf("GETs: %d without plans, %d with", gets[0], gets[1])
	if gets[1] >= gets[0] {
		t.Fatal("run windows and plans saved no request")
	}
}

// A bundle of an offloaded store is the same with plans as without, for fewer requests, and an export that fails gives
// up what it planned.
func TestDF164BundleExport(t *testing.T) {
	r := newDF22Remote(t)
	dir, _ := df22Store(t, 6, 2_500_000)
	df22Init(t, dir, r, "")
	s, err := OpenStore(dir)
	mustOK(t, err)
	entries, _ := s.captureSnapshotEntries("b", "")
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
	mustOK(t, s.publishSnapshot(d))
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	rep, err := s.remoteOffload(opt)
	mustOK(t, err)
	if rep.Packs == 0 {
		t.Fatal("nothing was offloaded")
	}
	old := remotePlanned
	defer func() { remotePlanned = old }()
	var out [2][]byte
	var gets [2]int64
	for i, planned := range []bool{false, true} {
		mustOK(t, s.Close())
		closeRemoteStore(dir)
		remotePlanned = planned
		s, err = OpenStore(dir)
		mustOK(t, err)
		var b bytes.Buffer
		_, err = s.exportBundle(d.SnapshotID, &b, true)
		mustOK(t, err)
		rs, err := remoteStoreFor(dir)
		mustOK(t, err)
		df80Idle(t, rs)
		out[i], gets[i] = b.Bytes(), rs.stats.Gets.Load()
		if n := rs.ahead.Load(); n != 0 {
			t.Fatalf("%d bytes of plans still charged", n)
		}
	}
	t.Logf("%d bytes, GETs: %d without plans, %d with", len(out[1]), gets[0], gets[1])
	if !bytes.Equal(out[0], out[1]) {
		t.Fatal("the bundles differ")
	}
	// Under the retire-everything hook most chunks are rebuilt from few body pieces, whose requests are few already.
	if gets[1] >= gets[0] || authCommitHook == nil && 3*gets[1] > gets[0] {
		t.Fatal("plans saved too few requests")
	}
	mustOK(t, s.Close())
	closeRemoteStore(dir)
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer func() { s.Close(); closeRemoteStore(dir) }()
	if _, err := s.exportBundle(d.SnapshotID, &df164Full{n: 1 << 20}, true); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("an export to a full destination: %v", err)
	}
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	df80Idle(t, rs)
	if n := rs.ahead.Load(); n != 0 {
		t.Fatalf("%d bytes of plans still charged after a failure", n)
	}
}

// df164Full takes n bytes.
type df164Full struct{ n int }

func (w *df164Full) Write(p []byte) (int, error) {
	if w.n -= len(p); w.n < 0 {
		return 0, io.ErrShortWrite
	}
	return len(p), nil
}

// A plan covers its window and one want more at most, and a roll starts the next part only when its reader comes to the
// middle of the last.
func TestDF164PlanWindow(t *testing.T) {
	r := newDF22Remote(t)
	dir, _ := df22Store(t, 4, 2_500_000)
	df22Init(t, dir, r, "")
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer func() { s.Close(); closeRemoteStore(dir) }()
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	_, err = s.remoteOffload(opt)
	mustOK(t, err)
	var ws []remoteWant
	st := s.packSnap()
	most := int64(0) // pages of one want
	for i := range st.packs {
		if remoteBodyAt(st.packs[i].path) == nil {
			continue
		}
		_, entries, err := loadPackFile(st.packs[i].path)
		mustOK(t, err)
		for _, e := range entries {
			n := int64(e.logical)
			ws = append(ws, remoteWant{sum: e.sha, len: n, hi: n})
			most = max(most, (int64(e.stored)/remotePageBytes+2)*remotePageBytes)
		}
	}
	if len(ws) < 20 {
		t.Fatalf("%d chunks", len(ws))
	}
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	p := s.newRemotePlanner(nil)
	defer p.close()
	const window = 512 << 10
	fetched := func() int64 { rs.fills.settle(); return rs.stats.GetBytes.Load() }
	base := fetched()
	roll := p.rollOf(ws, window, false)
	first, mid := fetched()-base, int(roll.mid.Load())
	if first == 0 || first > window+most+remoteGapFloor*int64(cap(rs.bg)) || roll.next >= len(ws) || mid <= 0 || mid >= roll.next {
		t.Fatalf("a window of %d fetched %d bytes, %d of %d wants, middle %d", window, first, roll.next, len(ws), mid)
	}
	next := roll.next
	if roll.at(mid - 1); fetched()-base != first || roll.next != next {
		t.Fatal("the next part began before the reader came to the middle")
	}
	if roll.at(mid); roll.next <= next {
		t.Fatal("the next part did not begin at the middle")
	}
	for i := range ws {
		roll.at(i)
		rs.fills.settle()
	}
	if roll.next != len(ws) {
		t.Fatalf("%d of %d wants planned", roll.next, len(ws))
	}
}
