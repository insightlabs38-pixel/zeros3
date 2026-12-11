package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// df26FakeSpace is a statfs seam: avail is what the filesystem reports.
type df26FakeSpace struct {
	avail, total atomic.Int64
	fail         atomic.Bool
}

func (f *df26FakeSpace) statfs(string) (int64, int64, error) {
	if f.fail.Load() {
		return 0, 0, syscall.EIO
	}
	return f.avail.Load(), f.total.Load(), nil
}

func newDF26Gate(avail, floor int64) (*spaceGate, *df26FakeSpace) {
	f := &df26FakeSpace{}
	f.avail.Store(avail)
	f.total.Store(1 << 40)
	return &spaceGate{floor: floor, statfs: f.statfs}, f
}

// TestDF26SpaceGateAdmission: a body is admitted only if the floor survives
// it and every body still being read; its reservation shrinks as it is read
// (written bytes show up in statfs instead) and is released on any exit.
func TestDF26SpaceGateAdmission(t *testing.T) {
	g, fs := newDF26Gate(100, 10)
	a, err := g.admit("", 50)
	mustOK(t, err)
	if g.inflight.Load() != 50 {
		t.Fatalf("inflight %d", g.inflight.Load())
	}
	if _, err := g.admit("", 41); !errors.Is(err, syscall.ENOSPC) || !errors.Is(err, errSpaceFloor) {
		t.Fatalf("a body that would cross the floor was admitted: %v", err)
	}
	// Read 30 bytes of the first body; the filesystem now has them.
	n, err := io.Copy(io.Discard, io.LimitReader(a.wrap(bytes.NewReader(make([]byte, 50))), 30))
	mustOK(t, err)
	fs.avail.Add(-n)
	if g.inflight.Load() != 20 {
		t.Fatalf("inflight after reading 30: %d", g.inflight.Load())
	}
	b, err := g.admit("", 40) // 70 - 20 - 40 = 10: exactly the floor
	mustOK(t, err)
	if _, err := g.admit("", 1); err == nil {
		t.Fatal("admitted below the floor")
	}
	// Unknown length: admitted while the floor holds, reserves nothing.
	b.release()
	u, err := g.admit("", -1)
	mustOK(t, err)
	if u.wrap(nil) != nil || g.inflight.Load() != 20 {
		t.Fatalf("an unknown length reserved: %d", g.inflight.Load())
	}
	u.release()
	a.release()
	a.release()
	if g.inflight.Load() != 0 || g.refused.Load() != 2 {
		t.Fatalf("inflight %d refused %d", g.inflight.Load(), g.refused.Load())
	}
	// statfs failure is advisory; floor 0 disables the gate.
	fs.fail.Store(true)
	_, err = g.admit("", 1<<50)
	mustOK(t, err)
	fs.fail.Store(false)
	g.floor = 0
	_, err = g.admit("", 1<<50)
	mustOK(t, err)
	// Automatic floor.
	for _, c := range [][2]int64{{24 << 20, 4 << 20}, {1 << 30, 10737418}, {100 << 30, 256 << 20}, {4 << 20, 1 << 20}} {
		if got := spaceFloorAuto(c[0]); got != c[1] {
			t.Fatalf("auto floor of %d: %d, want %d", c[0], got, c[1])
		}
	}
	// spare: bulk output keeps floor/div free, counting admitted bodies.
	g, fs = newDF26Gate(100, 40)
	a, err = g.admit("", 20)
	mustOK(t, err)
	if g.spare("", 41, 1) == nil || g.spare("", 40, 1) != nil || g.spare("", 70, 4) != nil || g.spare("", 71, 4) == nil {
		t.Fatal("spare does not keep floor/div")
	}
	a.release()
	g.floor = 0
	mustOK(t, g.spare("", 1<<50, 1))
	g, _ = newDF26Gate(1<<40, -1)
	_, err = g.admit("", 0)
	mustOK(t, err)
	if g.floor != 256<<20 {
		t.Fatalf("auto floor %d", g.floor)
	}
}

// TestDF26SpaceGateConcurrent: concurrent admissions never jointly cross the
// floor, and every reservation returns to zero.
func TestDF26SpaceGateConcurrent(t *testing.T) {
	g, fs := newDF26Gate(1000, 100)
	var wg sync.WaitGroup
	var admitted, peak atomic.Int64
	for i := range 64 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			size := int64(10 + i%40)
			a, err := g.admit("", size)
			if err != nil {
				return
			}
			admitted.Add(1)
			for {
				p := peak.Load()
				if in := g.inflight.Load(); in <= p || peak.CompareAndSwap(p, in) {
					break
				}
			}
			r := a.wrap(bytes.NewReader(make([]byte, size)))
			buf := make([]byte, 7)
			for {
				n, err := r.Read(buf)
				fs.avail.Add(-int64(n))
				if err != nil {
					break
				}
			}
			a.release()
			fs.avail.Add(size) // the object is deleted again
		}()
	}
	wg.Wait()
	if g.inflight.Load() != 0 || admitted.Load() == 0 || peak.Load() > 900 {
		t.Fatalf("inflight %d admitted %d peak %d", g.inflight.Load(), admitted.Load(), peak.Load())
	}
}

// df26Do serves one signed request in process and reports its status, the
// S3 error code and how many body bytes the server read.
func df26Do(t *testing.T, srv *Server, signer testSigner, method, target string, body []byte) (int, string, int64) {
	t.Helper()
	req, rawPath, rawQuery := mustAuthTestRequest(method, target, body)
	signTestRequest(t, req, signer, rawPath, rawQuery, body, time.Now(), nil)
	var read atomic.Int64
	req.Body = io.NopCloser(&df26CountReader{r: bytes.NewReader(body), n: &read})
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	code := ""
	if i := strings.Index(rec.Body.String(), "<Code>"); i >= 0 {
		code = rec.Body.String()[i+6:]
		code = code[:strings.Index(code, "<")]
	}
	return rec.Code, code, read.Load()
}

type df26CountReader struct {
	r io.Reader
	n *atomic.Int64
}

func (c *df26CountReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n.Add(int64(n))
	return n, err
}

// TestDF26InsufficientStorage: at the floor, PUT and UploadPart are refused
// with 507 before the body is read; DELETE, abort and reads still work; a
// journal append that runs out of space answers 507, does not poison the
// journal, and the next write is acknowledged and survives reopen.
func TestDF26InsufficientStorage(t *testing.T) {
	splitJournalWriter(t) // DF75: the split writer's journal barrier is the subject
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	fs := &df26FakeSpace{}
	fs.avail.Store(1 << 40)
	fs.total.Store(1 << 41)
	s.space.statfs = fs.statfs
	srv, signer := newTestServerAndSignerFor(t, s)
	mustOK(t, s.CreateBucket("b"))
	keep := genRandomBytes(1, 300<<10)
	if st, _, _ := df26Do(t, srv, signer, "PUT", "/b/keep", keep); st != 200 {
		t.Fatalf("PUT keep: %d", st)
	}
	data, _, err := srv.initiateForTest(t, signer)
	mustOK(t, err)
	fs.avail.Store(s.space.floor + 1000)
	body := genRandomBytes(2, 64<<10)
	if st, code, read := df26Do(t, srv, signer, "PUT", "/b/big", body); st != 507 || code != "InsufficientStorage" || read != 0 {
		t.Fatalf("PUT at the floor: %d %s, %d body bytes read", st, code, read)
	}
	if st, code, read := df26Do(t, srv, signer, "PUT", "/b/mp?partNumber=1&uploadId="+data, body); st != 507 || code != "InsufficientStorage" || read != 0 {
		t.Fatalf("UploadPart at the floor: %d %s, %d read", st, code, read)
	}
	if st, _, _ := df26Do(t, srv, signer, "PUT", "/b/tiny", []byte("small enough")); st != 200 {
		t.Fatalf("a body that fits above the floor: %d", st)
	}
	if st, _, _ := df26Do(t, srv, signer, "DELETE", "/b/mp?uploadId="+data, nil); st != 204 {
		t.Fatalf("abort at the floor: %d", st)
	}
	if st, _, _ := df26Do(t, srv, signer, "DELETE", "/b/tiny", nil); st != 204 {
		t.Fatalf("delete at the floor: %d", st)
	}
	if _, got, err := s.GetObject("b", "keep"); err != nil || !bytes.Equal(got, keep) {
		t.Fatalf("read at the floor: %v", err)
	}
	fs.avail.Store(1 << 40)
	// The journal runs out of space mid-append: 507, rolled back, not poisoned.
	testJournalFault = func(p string, n int) (int, error) {
		if p == faultJournalWrite {
			return n / 3, syscall.ENOSPC
		}
		return 0, nil
	}
	st, code, _ := df26Do(t, srv, signer, "PUT", "/b/lost", []byte("never acknowledged"))
	testJournalFault = nil
	if st != 507 || code != "InsufficientStorage" {
		t.Fatalf("journal ENOSPC: %d %s", st, code)
	}
	if st, _, _ := df26Do(t, srv, signer, "PUT", "/b/after", []byte("acknowledged")); st != 200 {
		t.Fatalf("PUT after a rolled-back append: %d", st)
	}
	// A failed fsync still poisons (and is not storage-full).
	testJournalFault = func(p string, n int) (int, error) {
		if p == faultJournalSync {
			return 0, syscall.EIO
		}
		return 0, nil
	}
	st, code, _ = df26Do(t, srv, signer, "PUT", "/b/sync", []byte("x"))
	testJournalFault = nil
	if st != 500 || code != "InternalError" {
		t.Fatalf("journal fsync failure: %d %s", st, code)
	}
	if st, _, _ := df26Do(t, srv, signer, "PUT", "/b/poisoned", []byte("x")); st != 500 {
		t.Fatalf("PUT after a failed fsync: %d", st)
	}
	mustOK(t, s.Close())
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	for k, want := range map[string]string{"after": "acknowledged", "keep": string(keep)} {
		_, got, err := s.GetObject("b", k)
		if err != nil || string(got) != want {
			t.Fatalf("%s after reopen: %v", k, err)
		}
	}
	for _, k := range []string{"lost", "sync", "poisoned", "big", "tiny"} {
		if _, _, err := s.GetObject("b", k); !errors.Is(err, errNoSuchKey) {
			t.Fatalf("%s visible after reopen: %v", k, err)
		}
	}
	res, err := s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("verify: %v %v", err, res.Issues)
	}
}

// initiateForTest starts a multipart upload of b/mp through the signed path.
func (srv *Server) initiateForTest(t *testing.T, signer testSigner) (string, int, error) {
	req, rawPath, rawQuery := mustAuthTestRequest("POST", "/b/mp?uploads", nil)
	signTestRequest(t, req, signer, rawPath, rawQuery, nil, time.Now(), nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	b := rec.Body.String()
	i := strings.Index(b, "<UploadId>")
	if rec.Code != http.StatusOK || i < 0 {
		return "", rec.Code, fmt.Errorf("initiate: %d %s", rec.Code, b)
	}
	b = b[i+10:]
	return b[:strings.Index(b, "<")], rec.Code, nil
}

// TestDF26SlotGate: at most n ingests run; waiters are served in arrival
// order; a waiter that times out or whose client leaves gets SlowDown (503)
// and holds nothing; -1 is unbounded.
func TestDF26SlotGate(t *testing.T) {
	g := &slotGate{n: 2, wait: time.Hour}
	r1, err := g.acquire(t.Context())
	mustOK(t, err)
	r2, err := g.acquire(t.Context())
	mustOK(t, err)
	order := make(chan int, 3)
	var wg sync.WaitGroup
	for i := range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rel, err := g.acquire(t.Context())
			if err != nil {
				t.Error(err)
				return
			}
			order <- i
			rel()
		}()
		for g.waits.Load() != int64(i+1) {
			time.Sleep(time.Millisecond)
		}
	}
	r1()
	wg.Wait()
	close(order)
	want := 0
	for i := range order {
		if i != want {
			t.Fatalf("waiter %d served before %d", i, want)
		}
		want++
	}
	// Timeout and cancellation shed without taking a slot.
	g2 := &slotGate{n: 1, wait: 20 * time.Millisecond}
	held, err := g2.acquire(t.Context())
	mustOK(t, err)
	if _, err := g2.acquire(t.Context()); !errors.Is(err, errSlowDown) {
		t.Fatalf("timeout: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	g2.wait = time.Hour
	if _, err := g2.acquire(ctx); !errors.Is(err, errSlowDown) || g2.shed.Load() != 2 {
		t.Fatalf("cancel: %v shed %d", err, g2.shed.Load())
	}
	held()
	rel, err := g2.acquire(t.Context())
	mustOK(t, err)
	rel()
	r2()
	u := &slotGate{n: -1}
	for range 100 {
		_, err := u.acquire(t.Context())
		mustOK(t, err)
	}
	// Over HTTP: a shed PUT is 503 SlowDown and reads none of its body.
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	s.ingestSlots.n, s.ingestSlots.wait = 1, 10*time.Millisecond
	srv, signer := newTestServerAndSignerFor(t, s)
	hold, err := s.ingestSlots.acquire(t.Context())
	mustOK(t, err)
	if st, code, read := df26Do(t, srv, signer, "PUT", "/b/k", []byte("body")); st != 503 || code != "SlowDown" || read != 0 {
		t.Fatalf("shed PUT: %d %s read %d", st, code, read)
	}
	hold()
	if st, _, _ := df26Do(t, srv, signer, "PUT", "/b/k", []byte("body")); st != 200 {
		t.Fatalf("PUT with a free slot: %d", st)
	}
}
