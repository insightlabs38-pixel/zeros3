package main

// DF147: small writes that share publications. Appends of one object that are under way together become
// one root and are answered as if each had been alone; an append never overtakes or replaces the one it
// follows; ingest slots do not bound a commit group; a leader waits only for clients that are coming back.

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// df147Gate holds segment fsyncs back while it is shut.
type df147Gate struct {
	mu      sync.Mutex
	shut    chan struct{}
	waiting atomic.Int32
	syncs   atomic.Int32
	fail    atomic.Bool
}

func newDF147Gate(t *testing.T) *df147Gate {
	g := &df147Gate{}
	old := segSync
	segSync = func(f *os.File) error {
		g.mu.Lock()
		c := g.shut
		g.mu.Unlock()
		if c != nil {
			g.waiting.Add(1)
			<-c
			g.waiting.Add(-1)
		}
		g.syncs.Add(1)
		if g.fail.CompareAndSwap(true, false) {
			return syscall.EIO
		}
		return old(f)
	}
	t.Cleanup(func() { g.open(); segSync = old })
	return g
}

func (g *df147Gate) close() { g.mu.Lock(); g.shut = make(chan struct{}); g.mu.Unlock() }
func (g *df147Gate) open() {
	g.mu.Lock()
	if g.shut != nil {
		close(g.shut)
		g.shut = nil
	}
	g.mu.Unlock()
}

func df147Until(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); !ok(); time.Sleep(200 * time.Microsecond) {
		if time.Now().After(end) {
			t.Fatalf("timed out: %s", what)
		}
	}
}

// queued counts the appends waiting in the lane of b/key.
func df147Queued(s *Store, key string) int {
	s.lanes.mu.Lock()
	defer s.lanes.mu.Unlock()
	if l := s.lanes.m[nsKey("b", key)]; l != nil {
		return len(l.q)
	}
	return 0
}

func df147Idle(t *testing.T, s *Store) {
	t.Helper()
	s.lanes.mu.Lock()
	defer s.lanes.mu.Unlock()
	if len(s.lanes.m) != 0 || s.lanes.held.Load() != 0 {
		t.Fatalf("%d lanes and %d held bytes remain", len(s.lanes.m), s.lanes.held.Load())
	}
}

type df147Part struct {
	off  int64
	id   string
	body []byte
	hdr  map[string]string
}

// df147Chain cuts data into parts of the given sizes from off on, each naming the one before it.
func df147Chain(off int64, prev *df147Part, id string, bodies ...[]byte) []*df147Part {
	var out []*df147Part
	for i, b := range bodies {
		p := &df147Part{off: off, id: fmt.Sprintf("%s-%d", id, i), body: b}
		p.hdr = map[string]string{appendIDHeader: p.id}
		if prev != nil {
			p.hdr[appendAfterHeader] = fmt.Sprintf("%d %s", prev.off, prev.id)
		}
		out, prev, off = append(out, p), p, off+int64(len(b))
	}
	return out
}

func df147ETag(b []byte) string { m := md5.Sum(b); return `"` + hex.EncodeToString(m[:]) + `"` }

func skipUnlessUnits(t *testing.T, s *Store) {
	t.Helper()
	if !s.txnOn() {
		t.Skip("this store does not publish through units")
	}
}

// Twenty appends that arrive in any order while the first is being published become one root. Each reply
// is its own prefix's size and ETag, the bytes are exact, also after a reopen, and the last id answers a retry.
func TestDF147AppendRun(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	skipUnlessUnits(t, s)
	l, g := newDF143Lab(t, s), newDF147Gate(t)
	r := rand.New(rand.NewSource(147))
	var lastText *df147Part
	for _, kind := range []string{"text", "random"} {
		key := "s/" + kind
		var bodies [][]byte
		for i := range 21 {
			bodies = append(bodies, df143Bytes(r, []int{1, 90, 700, 5000, 30000}[i%5]+r.Intn(50), kind == "text"))
		}
		parts := df147Chain(0, nil, kind, bodies...)
		whole := bytes.Join(bodies, nil)
		g.close()
		seq0, joined0 := s.journal.nextSeq, s.lanes.joined.Load()
		var wg sync.WaitGroup
		send := func(p *df147Part) {
			wg.Go(func() {
				code, msg, h := l.appendAt(key, p.off, p.body, p.hdr)
				end := p.off + int64(len(p.body))
				if code != 200 || h.Get("X-Amz-Object-Size") != strconv.FormatInt(end, 10) || h.Get("Etag") != df147ETag(whole[:end]) {
					t.Errorf("%s at %d: %d %s size %s etag %s", kind, p.off, code, msg, h.Get("X-Amz-Object-Size"), h.Get("Etag"))
				}
			})
		}
		send(parts[0])
		df147Until(t, "the first append reaches its barrier", func() bool { return g.waiting.Load() == 1 })
		for _, i := range r.Perm(20) {
			send(parts[i+1])
		}
		df147Until(t, "the others wait", func() bool { return df147Queued(s, key) == 20 })
		if _, err := s.lookupObject("b", key); !errors.Is(err, errNoSuchKey) {
			t.Fatalf("visible before its barrier: %v", err)
		}
		g.open()
		wg.Wait()
		if n, j := s.journal.nextSeq-seq0, s.lanes.joined.Load()-joined0; n != 2 || j != 19 {
			t.Fatalf("%d journal records and %d joined appends, want 2 and 19", n, j)
		}
		l.check(key, whole)
		if kind == "text" {
			lastText = parts[len(parts)-1]
		}
	}
	df147Idle(t, s)
	want := l.get("s/text")
	l.ts.Close()
	s.Close()
	if s, err = OpenStore(dir); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	l = newDF143Lab(t, s)
	l.check("s/text", want)
	// The root's identity is its last append's; a follower may name it after the restart.
	next := df147Chain(int64(len(want)), lastText, "next", []byte("next\n"))[0]
	code, msg, _ := l.appendAt("s/text", next.off, next.body, next.hdr)
	if code != 200 {
		t.Fatalf("follower after a reopen: %d %s", code, msg)
	}
	l.check("s/text", append(want, next.body...))
}

// What an append may not do: start before, or without, the append it names; follow another append of the
// same length; share its offset; or decide a precondition on a state that is not there yet.
func TestDF147AppendAfterRefusals(t *testing.T) {
	defer func(d time.Duration) { appendAfterWait = d }(appendAfterWait)
	s := newTestStore(t)
	l := newDF143Lab(t, s)
	want := func(what string, code int, msg string, status int, sub string) {
		t.Helper()
		if code != status || !strings.Contains(msg, sub) {
			t.Fatalf("%s: got %d %s, want %d %s", what, code, msg, status, sub)
		}
	}
	id := func(id, after string) map[string]string {
		h := map[string]string{appendIDHeader: id}
		if after != "" {
			h[appendAfterHeader] = after
		}
		return h
	}
	for _, h := range []map[string]string{
		{appendAfterHeader: "0 a"}, // no id of its own
		id("b", "0"), id("b", "a"), id("b", "04 a"), id("b", "-1 a"), id("b", "4 a"), id("b", "9 a"), id("b", "0 "), id("b", "0 "+strings.Repeat("x", 129)),
	} {
		code, msg, _ := l.appendAt("k", 4, []byte("x"), h)
		want(fmt.Sprint(h), code, msg, 400, "InvalidArgument")
	}
	code, msg, _ := l.appendAt("k", 0, []byte("one\n"), id("w-0", ""))
	want("create", code, msg, 200, "")
	code, msg, _ = l.appendAt("k", 4, []byte("two\n"), id("other-1", "0 other-0"))
	want("the object ends there, but by another append", code, msg, 400, "InvalidWriteOffset")
	code, msg, _ = l.appendAt("k", 9, []byte("x"), nil)
	want("ahead without naming an append", code, msg, 400, "InvalidWriteOffset")

	appendAfterWait = 30 * time.Millisecond
	code, msg, _ = l.appendAt("k", 8, []byte("three\n"), id("w-2", "4 w-1"))
	want("its predecessor never comes", code, msg, 400, "InvalidWriteOffset")
	df147Idle(t, s)
	appendAfterWait = 20 * time.Second

	// Waiting, then: an append of the same length by somebody else takes the place; the follower is refused at once.
	var wg sync.WaitGroup
	wg.Go(func() {
		code, msg, _ := l.appendAt("k", 8, []byte("three\n"), id("w-2", "4 w-1"))
		if code != 400 || !strings.Contains(msg, "InvalidWriteOffset") {
			t.Errorf("follower of a lost append: %d %s", code, msg)
		}
	})
	df147Until(t, "the follower waits", func() bool { return df147Queued(s, "k") == 1 })
	code, msg, _ = l.appendAt("k", 4, []byte("TWO\n"), id("other-1", ""))
	want("the other writer", code, msg, 200, "")
	wg.Wait()

	// A client that leaves takes its waiting append with it.
	ctx, cancel := context.WithCancel(t.Context())
	wg.Go(func() {
		_, err := s.appendObject(appendRequest{bucket: "b", key: "k", off: 12, size: 1, id: "w-3", afterID: "w-2", afterOff: 8, gone: ctx.Done()}, strings.NewReader("x"))
		if !errors.Is(err, errInvalidWriteOffset) {
			t.Errorf("abandoned append: %v", err)
		}
	})
	df147Until(t, "the append waits", func() bool { return df147Queued(s, "k") == 1 })
	cancel()
	wg.Wait()

	// A PUT or DELETE under a waiting append: it never lands on the new object.
	wg.Go(func() {
		if code, _, _ := l.appendAt("k", 12, []byte("x"), id("w-3", "8 w-2")); code != 400 {
			t.Errorf("append on a replaced object: %d", code)
		}
	})
	df147Until(t, "the append waits", func() bool { return df147Queued(s, "k") == 1 })
	if code, msg, _ := l.do(http.MethodPut, "k", []byte("twelve bytes"), nil); code != 200 {
		t.Fatal(code, msg)
	}
	code, msg, _ = l.appendAt("k", 12, []byte("!"), nil) // makes the lane look again
	want("append to the replacement", code, msg, 200, "")
	wg.Wait()
	l.check("k", []byte("twelve bytes!"))
	df147Idle(t, s)
}

// While a root is published: of several appends at one offset one wins, a precondition is decided on the
// object it finds, and a streamed append keeps its place between small ones.
func TestDF147AppendLaneMix(t *testing.T) {
	s := newTestStore(t)
	skipUnlessUnits(t, s)
	l, g := newDF143Lab(t, s), newDF147Gate(t)
	r := rand.New(rand.NewSource(1))
	big := df143Bytes(r, appendBufferedBytes+12345, true)
	parts := df147Chain(0, nil, "p", []byte("a\n"), []byte("b\n"), big, []byte("c\n"), []byte("d\n"))
	parts[3].hdr["If-Match"] = df147ETag(append([]byte("a\nb\n"), big...))
	parts[4].hdr["If-Match"] = df147ETag([]byte("not this")) // refused; nothing follows it
	g.close()
	var wg sync.WaitGroup
	codes := make([]int, len(parts))
	send := func(i int) {
		wg.Go(func() { codes[i], _, _ = l.appendAt("k", parts[i].off, parts[i].body, parts[i].hdr) })
	}
	send(0)
	df147Until(t, "the first append reaches its barrier", func() bool { return g.waiting.Load() >= 1 })
	for i := len(parts) - 1; i > 0; i-- {
		send(i)
	}
	var rivals atomic.Int32
	for i := range 3 { // at the first append's own offset
		wg.Go(func() {
			if _, err := s.appendObject(appendRequest{bucket: "b", key: "k", size: 2}, strings.NewReader(fmt.Sprintf("%d\n", i))); errors.Is(err, errInvalidWriteOffset) {
				rivals.Add(1)
			}
		})
	}
	df147Until(t, "the others wait", func() bool { return df147Queued(s, "k") == 7 })
	g.open()
	wg.Wait()
	if fmt.Sprint(codes) != "[200 200 200 200 412]" || rivals.Load() != 3 {
		t.Fatalf("answers %v, %d rivals refused", codes, rivals.Load())
	}
	l.check("k", append(append([]byte("a\nb\n"), big...), "c\n"...))
	df147Idle(t, s)
}

// A failed barrier fails every append of the run and none is visible; the lane and the store go on.
func TestDF147AppendRunFails(t *testing.T) {
	s := newTestStore(t)
	skipUnlessUnits(t, s)
	l, g := newDF143Lab(t, s), newDF147Gate(t)
	parts := df147Chain(0, nil, "p", []byte("a\n"), []byte("b\n"), []byte("c\n"), []byte("d\n"))
	g.close()
	codes := make([]int, len(parts))
	var wg sync.WaitGroup
	send := func(i int) {
		wg.Go(func() { codes[i], _, _ = l.appendAt("k", parts[i].off, parts[i].body, parts[i].hdr) })
	}
	send(0)
	df147Until(t, "the first append reaches its barrier", func() bool { return g.waiting.Load() == 1 })
	send(1)
	send(2)
	send(3)
	df147Until(t, "the others wait", func() bool { return df147Queued(s, "k") == 3 })
	testHook = func(p string) {
		if p == hookBeforeChunkWrite { // of the run's own chunk: the first append is durable
			g.fail.Store(true)
		}
	}
	defer func() { testHook = nil }()
	g.open()
	wg.Wait()
	testHook = nil
	if fmt.Sprint(codes) != "[200 500 500 500]" {
		t.Fatalf("answers %v", codes)
	}
	l.check("k", []byte("a\n"))
	for i := 1; i < len(parts); i++ {
		if code, msg, _ := l.appendAt("k", parts[i].off, parts[i].body, parts[i].hdr); code != 200 {
			t.Fatalf("again: %d %s", code, msg)
		}
	}
	l.check("k", []byte("a\nb\nc\nd\n"))
	df147Idle(t, s)
}

// Appends waiting for the barrier hold no ingest slot, so a group takes more of them than there are
// slots. Beyond the byte bound they keep their slots, or are sent away if they came early.
func TestDF147AppendGroupBeyondSlots(t *testing.T) {
	s := newTestStore(t)
	skipUnlessUnits(t, s)
	s.ingestSlots.n = 2
	l, g := newDF143Lab(t, s), newDF147Gate(t)
	if code, _, _ := l.do(http.MethodPut, "warm", []byte("x"), nil); code != 200 {
		t.Fatal("PUT")
	}
	const streams = 24
	syncs := g.syncs.Load()
	g.close()
	var wg sync.WaitGroup
	for i := range streams {
		wg.Go(func() {
			if code, msg, _ := l.appendAt(fmt.Sprint("k", i), 0, []byte("record\n"), nil); code != 200 {
				t.Errorf("%d %s", code, msg)
			}
		})
	}
	df147Until(t, "all appends wait for a commit", func() bool {
		s.commits.mu.Lock()
		defer s.commits.mu.Unlock()
		return g.waiting.Load() == 1 && len(s.commits.q) >= streams-8
	})
	g.open()
	wg.Wait()
	if n := g.syncs.Load() - syncs; n > 5 {
		t.Fatalf("%d barriers for %d appends", n, streams)
	}
	for i := range streams {
		l.check(fmt.Sprint("k", i), []byte("record\n"))
	}
	s.lanes.held.Add(appendHeldBytes)
	if code, msg, _ := l.appendAt("k0", 7, []byte("more\n"), nil); code != 200 {
		t.Fatalf("an append in order over the bound: %d %s", code, msg)
	}
	if code, _, _ := l.appendAt("k0", 100, []byte("x"), map[string]string{appendIDHeader: "b", appendAfterHeader: "50 a"}); code != http.StatusServiceUnavailable {
		t.Fatalf("an early append over the bound: %d", code)
	}
	s.lanes.held.Add(-appendHeldBytes)
	df147Idle(t, s)
}

// The gather's decision: how long after a release the next group starts.
func TestDF147GatherDelay(t *testing.T) {
	ms := time.Millisecond
	at := func(steps ...float64) (b [gatherSteps]float64) { copy(b[:], steps); return b }
	for _, c := range []struct {
		name   string
		g      commitGather
		queued int
		since  time.Duration
		lo, hi time.Duration
	}{
		{"nobody comes back", commitGather{barrier: 8 * ms}, 5, 0, 0, 0},
		{"half the clients are back within 2 steps", commitGather{barrier: 8 * ms, back: at(4, 4)}, 8, 0, 500 * time.Microsecond, 500 * time.Microsecond},
		{"they are all here already", commitGather{barrier: 8 * ms, back: at(4, 4)}, 16, 600 * time.Microsecond, 0, 0},
		{"a trickle beside a long queue", commitGather{barrier: 8 * ms, back: at(0, 0, 0, 0, 0, 0, 0, 1)}, 60, 0, 0, 0},
		// n requests in every step, and so 32 n queued after a barrier: an even stream.
		{"an even stream", commitGather{barrier: 8 * ms, back: at(2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2)}, 64, 0, 0, 0},
		{"a very long barrier", commitGather{barrier: time.Second, back: at(0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 50)}, 1, 0, gatherMaxWait, gatherMaxWait},
	} {
		if d := c.g.delay(c.queued, c.since); d < c.lo || d > c.hi {
			t.Errorf("%s: %v, want %v to %v", c.name, d, c.lo, c.hi)
		}
	}
	// The estimate of the barrier follows a slow one slowly and a fast one quickly.
	g := commitGather{barrier: 4 * ms}
	if g.took(time.Second); g.barrier > 5*ms {
		t.Errorf("one slow barrier moved the estimate to %v", g.barrier)
	}
	for range 4 {
		g.took(200 * time.Microsecond)
	}
	if g.barrier > ms {
		t.Errorf("four fast ones left it at %v", g.barrier)
	}
}

// With slow barriers, closed-loop clients end up sharing them; a lone one never waits.
func TestDF147GatherSharesBarriers(t *testing.T) {
	s := newTestStore(t)
	skipUnlessUnits(t, s)
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	old := segSync
	segSync = func(f *os.File) error { time.Sleep(8 * time.Millisecond); return old(f) }
	defer func() { segSync = old }()
	put := func(c, i int) {
		if _, err := s.PutObject("b", fmt.Sprintf("%d/%d", c, i), []byte(fmt.Sprint(c, i)), "", nil); err != nil {
			t.Error(err)
		}
	}
	for i := range 6 {
		put(0, i)
	}
	if n := s.commits.gather.waits; n != 0 {
		t.Fatalf("a lone client's commits waited %d times", n)
	}
	var wg sync.WaitGroup
	for c := range 8 {
		wg.Go(func() {
			for i := range 25 {
				put(c+1, i)
			}
		})
	}
	wg.Wait()
	if s.commits.gather.waits == 0 {
		t.Fatal("no leader waited for the returning clients")
	}
	for c := range 8 {
		for i := range 25 {
			if _, b, err := s.GetObject("b", fmt.Sprintf("%d/%d", c+1, i)); err != nil || string(b) != fmt.Sprint(c+1, i) {
				t.Fatal(c, i, err)
			}
		}
	}
}

// The client: appends under way together, lost replies, a source in small pieces, another writer, an older server.
func TestDF147AppendStreamClient(t *testing.T) {
	df124FastRetry(t)
	_, srv, creds, region := newSyncTestServer(t)
	if err := srv.store.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	f := &df147Lossy{h: srv, r: rand.New(rand.NewSource(3))}
	ts := httptest.NewServer(f)
	defer ts.Close()
	run := func(key string, window int, in io.Reader, batch int) (*appendClient, error) {
		t.Helper()
		c, err := newAppendClient(t.Context(), syncClientConfig{Endpoint: ts.URL, Bucket: "b", Key: key, Creds: creds, Region: region, HTTPClient: ts.Client(), ContentType: "text/plain"})
		if err != nil {
			t.Fatal(err)
		}
		if c.window != appendWindow {
			t.Fatalf("announced window %d", c.window)
		}
		c.window = window
		return c, c.stream(t.Context(), in, batch)
	}
	r := rand.New(rand.NewSource(2))
	data := df143Bytes(r, 300_000, true)
	for _, c := range []struct {
		name          string
		window, batch int
		lose          float64
		small         bool
	}{{"clean", 8, 4000, 0, false}, {"lossy", 8, 4000, .3, false}, {"serial-lossy", 0, 20000, .3, false}, {"pieces", 8, 4000, 0, true}} {
		f.set(c.lose)
		var in io.Reader = bytes.NewReader(data)
		if c.small {
			in = &df147Pieces{b: data, r: r}
		}
		a, err := run(c.name, c.window, in, c.batch)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		e, got, err := srv.store.GetObject("b", c.name)
		if err != nil || !bytes.Equal(got, data) || e.contentType != "text/plain" || a.size != int64(len(data)) || a.etag != `"`+e.etag+`"` {
			t.Fatalf("%s: %v, %d of %d bytes, client at %d", c.name, err, len(got), len(data), a.size)
		}
	}
	f.set(0)
	if a, err := run("clean", 8, strings.NewReader("tail\n"), 4000); err != nil || a.n != 1 { // continues what it finds
		t.Fatal(err)
	}
	// Another writer gets in between: reported, and nothing of this run lands after it.
	f.mu.Lock()
	f.before = func(n int) {
		if n == 5 {
			cur, err := srv.store.lookupObject("b", "taken")
			if err == nil {
				_, err = srv.store.appendObject(appendRequest{bucket: "b", key: "taken", off: cur.size, size: 5}, strings.NewReader("other"))
			}
			if err != nil {
				t.Error(err)
			}
		}
	}
	f.n = 0
	f.mu.Unlock()
	defer func(d time.Duration) { appendAfterWait = d }(appendAfterWait)
	appendAfterWait = 200 * time.Millisecond
	if _, err := run("taken", 1, bytes.NewReader(data), 4000); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("overtaken by another writer: %v", err)
	}
	if _, got, err := srv.store.GetObject("b", "taken"); err != nil || !bytes.Equal(got[:len(got)-5], data[:len(got)-5]) || string(got[len(got)-5:]) != "other" {
		t.Fatalf("object after another writer: %v", err)
	}
	df147Idle(t, srv.store)
}

type df147Pieces struct {
	b []byte
	r *rand.Rand
}

func (p *df147Pieces) Read(b []byte) (int, error) {
	if len(p.b) == 0 {
		return 0, io.EOF
	}
	n := copy(b[:min(len(b), 1+p.r.Intn(900))], p.b)
	p.b = p.b[n:]
	return n, nil
}

// df147Lossy serves requests side by side and loses some appends' replies.
type df147Lossy struct {
	h      http.Handler
	mu     sync.Mutex
	r      *rand.Rand
	p      float64
	n      int
	before func(n int)
}

func (f *df147Lossy) set(p float64) { f.mu.Lock(); f.p = p; f.mu.Unlock() }

func (f *df147Lossy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, zeros3AppendPath) {
		f.h.ServeHTTP(w, r)
		return
	}
	f.mu.Lock()
	f.n++
	lose := f.r.Float64() < f.p
	if f.before != nil {
		f.before(f.n)
	}
	f.mu.Unlock()
	if !lose {
		f.h.ServeHTTP(w, r)
		return
	}
	f.h.ServeHTTP(httptest.NewRecorder(), r)
	panic(http.ErrAbortHandler)
}

// TestDF147HelperProcess is the child of TestDF147AppendWindowKilled: a server that reports each
// acknowledged append on standard output.
func TestDF147HelperProcess(t *testing.T) {
	dir := os.Getenv("DF147_HELPER_DIR")
	if dir == "" {
		return
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	var ack sync.Mutex
	sem := make(chan struct{}, 16)
	var prevOff int64
	prev := ""
	r := rand.New(rand.NewSource(7))
	for i, off := 0, int64(0); ; i++ {
		b := df147Record(r, i)
		req := appendRequest{bucket: "b", key: "k", off: off, size: int64(len(b)), id: fmt.Sprint("r", i), afterID: prev, afterOff: prevOff}
		prev, prevOff, off = req.id, off, off+int64(len(b))
		sem <- struct{}{}
		go func() {
			if _, err := s.appendObject(req, bytes.NewReader(b)); err != nil {
				fmt.Printf("ERR %v\n", err)
			} else {
				ack.Lock()
				fmt.Printf("ACK %d\n", req.off+req.size)
				ack.Unlock()
			}
			<-sem
		}()
	}
}

func df147Record(r *rand.Rand, i int) []byte {
	return fmt.Appendf(nil, "%06d %s\n", i, strings.Repeat("x", r.Intn(300)))
}

// A process killed with a window of appends under way: after the reopen the object holds every acknowledged
// append, and ends between two records of the stream.
func TestDF147AppendWindowKilled(t *testing.T) {
	for _, after := range []int{1, 40, 400} {
		dir := filepath.Join(t.TempDir(), "store")
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.CreateBucket("b"); err != nil {
			t.Fatal(err)
		}
		s.Close()
		cmd := exec.Command(os.Args[0], "-test.run=^TestDF147HelperProcess$")
		cmd.Env = append(os.Environ(), "DF147_HELPER_DIR="+dir)
		out, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		var acked int64
		var buf bytes.Buffer
		chunk := make([]byte, 4096)
		killed := false
		for {
			n, err := out.Read(chunk)
			buf.Write(chunk[:n])
			if !killed && bytes.Count(buf.Bytes(), []byte("ACK ")) >= after {
				cmd.Process.Kill()
				killed = true
			}
			if err != nil {
				break
			}
		}
		cmd.Wait()
		lines := strings.Split(buf.String(), "\n")
		for _, line := range lines[:len(lines)-1] {
			if strings.HasPrefix(line, "ERR") {
				t.Fatal(line)
			}
			if v, ok := strings.CutPrefix(line, "ACK "); ok {
				n, _ := strconv.ParseInt(v, 10, 64)
				acked = max(acked, n)
			}
		}
		if !killed || acked == 0 {
			t.Fatalf("the child ended by itself: %s", buf.String())
		}
		if s, err = OpenStore(dir); err != nil {
			t.Fatal(err)
		}
		_, got, err := s.GetObject("b", "k")
		if err != nil {
			t.Fatal(err)
		}
		var want []byte
		r := rand.New(rand.NewSource(7))
		for i := 0; len(want) < len(got); i++ {
			want = append(want, df147Record(r, i)...)
		}
		if !bytes.Equal(got, want) || int64(len(got)) < acked {
			t.Fatalf("after %d replies: %d bytes, %d acknowledged, whole records of the stream: %v", after, len(got), acked, bytes.Equal(got, want))
		}
		if vr, err := s.Verify(true); err != nil || !vr.OK() {
			t.Fatalf("verify -deep: %v %+v", err, vr)
		}
		s.Close()
	}
}

// Many streams with windows of their own, rivals and overwrites beside maintenance: every object is exactly
// what its acknowledged appends say.
func TestDF147AppendStreamsTogether(t *testing.T) {
	s := newTestStore(t)
	l := newDF143Lab(t, s)
	stop := make(chan struct{})
	var bg sync.WaitGroup
	bg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			if _, err := s.maintainPass(t.Context(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 50, TargetBytes: 1 << 20}); err != nil {
				t.Error(err)
				return
			}
		}
	})
	var wg sync.WaitGroup
	for c := range 6 {
		wg.Go(func() {
			r := rand.New(rand.NewSource(int64(c)))
			key := fmt.Sprint("stream", c)
			var bodies [][]byte
			for range 60 {
				bodies = append(bodies, df143Bytes(r, 1+r.Intn(3000), c%2 == 0))
			}
			parts := df147Chain(0, nil, key, bodies...)
			sem := make(chan struct{}, 1+c*3)
			var in sync.WaitGroup
			for i, p := range parts {
				sem <- struct{}{}
				in.Go(func() {
					if code, msg, _ := l.appendAt(key, p.off, p.body, p.hdr); code != 200 {
						t.Errorf("%s %d: %d %s", key, i, code, msg)
					}
					if i%7 == 0 { // a rival that never knows the size
						if code, _, _ := l.appendAt(key, p.off, []byte("rival"), nil); code != 400 {
							t.Errorf("rival: %d", code)
						}
						l.do(http.MethodPut, fmt.Sprint("side", c), p.body, nil)
					}
					<-sem
				})
			}
			in.Wait()
			l.check(key, bytes.Join(bodies, nil))
		})
	}
	wg.Wait()
	close(stop)
	bg.Wait()
	for c := range 6 {
		if _, _, err := s.GetObject("b", fmt.Sprint("side", c)); err != nil {
			t.Fatal(err)
		}
	}
	df147Idle(t, s)
}
