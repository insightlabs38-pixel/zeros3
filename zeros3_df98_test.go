package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df98Origin serves ranged GETs of one object. A GET whose range starts at an
// offset in hold waits until release (or its client goes away); fail makes
// every other GET answer 500.
type df98Origin struct {
	data  []byte
	mu    sync.Mutex
	hold  map[int64]chan struct{}
	fail  bool
	gets  atomic.Int64
	seen  chan int64
	delay time.Duration // added to every GET not held
}

func (o *df98Origin) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var a, b int64
	if _, err := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &a, &b); r.Method != http.MethodGet || err != nil {
		http.Error(w, "range GETs only", http.StatusBadRequest)
		return
	}
	o.gets.Add(1)
	select {
	case o.seen <- a:
	default:
	}
	o.mu.Lock()
	gate, fail, delay := o.hold[a], o.fail, o.delay
	o.mu.Unlock()
	if gate != nil {
		select {
		case <-gate:
		case <-r.Context().Done():
			return
		}
	} else if fail {
		w.WriteHeader(http.StatusInternalServerError)
		return
	} else if delay > 0 {
		time.Sleep(delay)
	}
	body := o.data[a : b+1]
	w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", a, b, len(o.data)))
	w.Header().Set("Content-Length", fmt.Sprint(len(body)))
	w.WriteHeader(http.StatusPartialContent)
	w.Write(body)
}

func (o *df98Origin) holdAt(off int64) {
	o.mu.Lock()
	o.hold[off] = make(chan struct{})
	o.mu.Unlock()
}

func (o *df98Origin) release(off int64) {
	o.mu.Lock()
	if g := o.hold[off]; g != nil {
		close(g)
		delete(o.hold, off)
	}
	o.mu.Unlock()
}

func df98Store(t *testing.T, size int) (*remoteStore, *df98Origin) {
	t.Helper()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", "AKIADF98HEDGE0000001")
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", "DF98HedgeSecretKeyForZeroS3Tests01234567")
	old, oldFirst := remoteHedge, remoteHedgeFirst
	remoteHedge, remoteHedgeFirst = true, 20*time.Millisecond
	t.Cleanup(func() { remoteHedge, remoteHedgeFirst = old, oldFirst })
	data := make([]byte, size)
	rng := rand.New(rand.NewPCG(98, uint64(size)))
	for i := range data {
		data[i] = byte(rng.IntN(256))
	}
	o := &df98Origin{data: data, hold: map[int64]chan struct{}{}, seen: make(chan int64, 64)}
	ts := httptest.NewServer(o)
	rs := newRemoteStore(remoteConfig{StoreID: "df98", Endpoint: ts.URL, Bucket: "b", Region: "us-east-1"})
	t.Cleanup(func() {
		o.mu.Lock()
		for k, g := range o.hold {
			close(g)
			delete(o.hold, k)
		}
		o.mu.Unlock()
		rs.close()
		ts.Close()
	})
	return rs, o
}

func df98WaitWaits(t *testing.T, rs *remoteStore, n int64) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); rs.stats.Waits.Load() < n; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("reader never waited on the pending page")
		}
	}
}

// TestDF98HedgeServesBuriedPage: a 4 KiB demand read whose page is owned by a
// speculative fill that has not answered is served by one hedge GET, exactly;
// the fill still publishes its pages once it answers, and nothing is left
// admitted, held or pending. With the control (remoteHedge false) the read
// waits for the fill.
func TestDF98HedgeServesBuriedPage(t *testing.T) {
	for _, on := range []bool{true, false} {
		t.Run(fmt.Sprint(on), func(t *testing.T) {
			rs, o := df98Store(t, 1<<20)
			remoteHedge = on
			size := int64(len(o.data))
			o.holdAt(0)
			rs.prefetch(df98Key, size, [][2]int64{{0, 512 << 10}})
			<-o.seen
			got := make([]byte, 4<<10)
			off := int64(300<<10 + 123)
			start := time.Now()
			read := make(chan error, 1)
			go func() { read <- rs.readAt(df98Key, size, got, off, true) }()
			if !on {
				df98WaitWaits(t, rs, 1)
				select {
				case err := <-read:
					t.Fatalf("control returned before the fill: %v", err)
				case <-time.After(60 * time.Millisecond):
				}
				o.release(0)
			}
			select {
			case err := <-read:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("the read waited for the held fill instead of hedging")
			}
			if !bytes.Equal(got, o.data[off:off+int64(len(got))]) {
				t.Fatal("hedged read returned the wrong bytes")
			}
			want := int64(1)
			if !on {
				want = 0
			}
			if h, w := rs.stats.Hedges.Load(), rs.stats.HedgeWins.Load(); h != want || w != want {
				t.Fatalf("hedges %d, wins %d after %v", h, w, time.Since(start))
			}
			o.release(0)
			rs.fills.settle()
			df88Quiet(t, rs)
			if rs.hedging.Load() != 0 {
				t.Fatal("a hedge slot was left held")
			}
			// The fill owned and published the pages; a later read hits them.
			misses, gets := rs.stats.PageMisses.Load(), o.gets.Load()
			if err := rs.readAt(df98Key, size, got, off, true); err != nil || rs.stats.PageMisses.Load() != misses || o.gets.Load() != gets {
				t.Fatalf("fill pages not published: %v", err)
			}
		})
	}
}

const df98Key = "obj"

// TestDF98HedgeLosesToFill: when the speculative fill answers while the hedge
// is still out, the read takes the pages, the hedge is cancelled and its slot
// returned; the read is exact.
func TestDF98HedgeLosesToFill(t *testing.T) {
	rs, o := df98Store(t, 1<<20)
	size := int64(len(o.data))
	o.holdAt(0)
	o.holdAt(256 << 10) // the hedge's range starts at the read's page
	rs.prefetch(df98Key, size, [][2]int64{{0, 512 << 10}})
	<-o.seen
	got := make([]byte, 4<<10)
	off := int64(256 << 10)
	read := make(chan error, 1)
	go func() { read <- rs.readAt(df98Key, size, got, off, true) }()
	for rs.stats.Hedges.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	o.release(0)
	if err := <-read; err != nil || !bytes.Equal(got, o.data[off:off+int64(len(got))]) {
		t.Fatalf("read: %v", err)
	}
	if rs.stats.HedgeWins.Load() != 0 {
		t.Fatal("a held hedge was counted as a win")
	}
	rs.fills.settle()
	df88Quiet(t, rs)
	if rs.hedging.Load() != 0 {
		t.Fatal("a hedge slot was left held")
	}
}

// TestDF98HedgeFailureWaits: a hedge that fails leaves the read to the fill,
// which owns the pages; the read is exact.
func TestDF98HedgeFailureWaits(t *testing.T) {
	rs, o := df98Store(t, 1<<20)
	size := int64(len(o.data))
	o.holdAt(0)
	o.mu.Lock()
	o.fail = true
	o.mu.Unlock()
	rs.prefetch(df98Key, size, [][2]int64{{0, 512 << 10}})
	<-o.seen
	got := make([]byte, 4<<10)
	off := int64(400 << 10)
	read := make(chan error, 1)
	go func() { read <- rs.readAt(df98Key, size, got, off, true) }()
	for rs.stats.Failures.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	select {
	case err := <-read:
		t.Fatalf("read returned before its pages: %v", err)
	case <-time.After(20 * time.Millisecond):
	}
	o.release(0)
	if err := <-read; err != nil || !bytes.Equal(got, o.data[off:off+int64(len(got))]) {
		t.Fatalf("read: %v", err)
	}
	rs.fills.settle()
	df88Quiet(t, rs)
}

// TestDF98HedgeDemandOwnerLargeReads: a small read waiting on a page that
// another reader's demand run owns hedges like one on a speculative run; a
// read over remoteHedgeMax waits. Every read is exact.
func TestDF98HedgeDemandOwnerLargeReads(t *testing.T) {
	rs, o := df98Store(t, 1<<20)
	size := int64(len(o.data))
	o.holdAt(0)
	first := make(chan error, 1)
	big := make([]byte, 512<<10)
	go func() { first <- rs.readAt(df98Key, size, big, 0, true) }()
	<-o.seen
	small := make([]byte, 4<<10)
	if err := rs.readAt(df98Key, size, small, 300<<10, true); err != nil || !bytes.Equal(small, o.data[300<<10:304<<10]) {
		t.Fatalf("small: %v", err)
	}
	if rs.stats.HedgeWins.Load() != 1 {
		t.Fatal("a small read behind a demand run did not hedge")
	}
	o.release(0)
	if err := <-first; err != nil || !bytes.Equal(big, o.data[:len(big)]) {
		t.Fatalf("first: %v", err)
	}
	// A large read on a held speculative page waits.
	o.holdAt(512 << 10)
	rs.prefetch(df98Key, size, [][2]int64{{512 << 10, 1 << 20}})
	<-o.seen
	mid := make([]byte, 128<<10)
	go func() { first <- rs.readAt(df98Key, size, mid, 600<<10, true) }()
	df98WaitWaits(t, rs, 2)
	time.Sleep(60 * time.Millisecond)
	if rs.stats.Hedges.Load() != 1 {
		t.Fatal("a large read hedged")
	}
	o.release(512 << 10)
	if err := <-first; err != nil || !bytes.Equal(mid, o.data[600<<10:728<<10]) {
		t.Fatalf("large: %v", err)
	}
	rs.fills.settle()
	df88Quiet(t, rs)
}

// TestDF98HedgePricing: with a bandwidth estimate (80 ms, 12.5 MB/s) a page
// 4 MiB into a GET that has not answered is hedged at once, and its first page
// is waited for; without one, that GET is waited for (re-priced) until it is
// late, then hedged, unless a per-flow rate from completed GETs prices it. A page 3 MiB behind a GET flowing at 1.2 MB/s is hedged
// at once, the page it delivers next is waited out, and a page whose GET has
// not been handed out yet is never hedged.
func TestDF98HedgePricing(t *testing.T) {
	rs := newRemoteStore(remoteConfig{StoreID: "df98", Endpoint: "http://127.0.0.1:1", Bucket: "b", Region: "us-east-1"})
	defer rs.close()
	rs.link.rtt, rs.link.bw = 0.08, 12.5e6
	page := func(idx int64, rr *remoteRun) *remotePage {
		p := &remotePage{k: remotePageKey{"k", idx}, ready: make(chan struct{})}
		if rr != nil {
			p.run.Store(rr)
		}
		return p
	}
	fresh := &remoteRun{first: 0, sent: time.Now()}
	if _, now, _ := rs.hedgeDelay([]*remotePage{page(256, fresh)}, remotePageBytes); !now {
		t.Fatal("a page 4 MiB into an unanswered GET was not hedged at once")
	}
	if d, now, reprice := rs.hedgeDelay([]*remotePage{page(0, fresh)}, remotePageBytes); now || d <= 0 || !reprice {
		t.Fatalf("the first page of a fresh GET was hedged, or not re-checked for a stall (%v %v %v)", d, now, reprice)
	}
	rs.link.bw = 0
	if d, now, reprice := rs.hedgeDelay([]*remotePage{page(256, fresh)}, remotePageBytes); now || !reprice || d <= 0 || d > 21*time.Millisecond {
		t.Fatalf("without an estimate a fresh GET was not re-checked within a quarter round trip: %v %v %v", d, now, reprice)
	}
	// A per-flow rate from completed GETs prices it again without bw.
	rs.link.sampleFlow(1<<20, 400*time.Millisecond) // 2.6 MB/s
	if _, now, _ := rs.hedgeDelay([]*remotePage{page(256, fresh)}, remotePageBytes); !now {
		t.Fatal("a page 4 MiB into an unanswered GET was not hedged at a measured flow rate")
	}
	rs.link.sampleFlow(32<<10, time.Millisecond) // below remoteFlowMin: ignored
	if f := rs.link.flow; f < 2e6 || f > 3e6 {
		t.Fatalf("flow %v after a small GET", f)
	}
	rs.link.flow = 0
	late := &remoteRun{first: 0, sent: time.Now().Add(-130 * time.Millisecond)}
	if _, now, _ := rs.hedgeDelay([]*remotePage{page(0, late)}, remotePageBytes); !now {
		t.Fatal("a GET unanswered after 1.5 round trips was not hedged")
	}
	rs.link.bw = 12.5e6
	slow := &remoteRun{first: 0, sent: time.Now().Add(-time.Second)}
	slow.firstAt.Store(time.Now().Add(-900 * time.Millisecond).UnixNano())
	slow.arrived.Store(64 * remotePageBytes) // ~1.2 MB/s
	if _, now, _ := rs.hedgeDelay([]*remotePage{page(256, slow)}, remotePageBytes); !now {
		t.Fatal("a page 3 MiB behind a slow flowing GET was not hedged")
	}
	if d, now, _ := rs.hedgeDelay([]*remotePage{page(64, slow)}, remotePageBytes); now || d >= 0 {
		t.Fatalf("the page a flowing GET delivers next was not waited out (%v, %v)", d, now)
	}
	// On a fast link (1 ms) a hedge must still save remoteHedgeMinGain:
	// an owner unanswered for 5 ms is re-checked, not duplicated.
	rs.link.rtt = 0.001
	quick := &remoteRun{first: 0, sent: time.Now().Add(-5 * time.Millisecond)}
	if _, now, reprice := rs.hedgeDelay([]*remotePage{page(0, quick)}, remotePageBytes); now || !reprice {
		t.Fatal("a GET 5 ms unanswered on a 1 ms link was hedged")
	}
	quick.sent = time.Now().Add(-30 * time.Millisecond)
	if _, now, _ := rs.hedgeDelay([]*remotePage{page(0, quick)}, remotePageBytes); !now {
		t.Fatal("a GET 30 ms unanswered on a 1 ms link was not hedged")
	}
	rs.link.rtt = 0.08
	if b, _ := rs.hedge("k", 8<<20, []*remotePage{page(256, nil)}); b != nil {
		t.Fatal("a page whose GET was not handed out was hedged")
	}
	if rs.stats.Hedges.Load() != 0 {
		t.Fatal("pricing sent a request")
	}
}

// TestDF98HedgeBounded: many readers waiting on one held speculative run send
// at most remoteDemandSlots hedges at once (a reader refused a slot waits for
// the fill), and once hedges have moved 1 MiB plus 1/16 of the other GET
// bytes no further hedge is sent; every read is exact.
func TestDF98HedgeBounded(t *testing.T) {
	rs, o := df98Store(t, 4<<20)
	size := int64(len(o.data))
	o.holdAt(0)
	rs.prefetch(df98Key, size, [][2]int64{{0, 4 << 20}})
	<-o.seen
	o.mu.Lock()
	o.delay = 30 * time.Millisecond
	o.mu.Unlock()
	var peak atomic.Int64
	stop := make(chan struct{})
	go func() {
		for !closedChan(stop) {
			if h := rs.hedging.Load(); h > peak.Load() {
				peak.Store(h)
			}
			time.Sleep(100 * time.Microsecond)
		}
	}()
	read := func(off int64) error {
		got := make([]byte, 64<<10)
		if err := rs.readAt(df98Key, size, got, off, true); err != nil || !bytes.Equal(got, o.data[off:off+int64(len(got))]) {
			return fmt.Errorf("read at %d: %v", off, err)
		}
		return nil
	}
	// Concurrent readers of disjoint ranges.
	var wg sync.WaitGroup
	errs := make(chan error, 64)
	for i := range 24 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := read(int64(i) * (80 << 10)); err != nil {
				errs <- err
			}
		}()
	}
	for deadline := time.Now().Add(5 * time.Second); rs.stats.HedgeWins.Load() < 2 && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
	}
	// Sequential readers past them spend the byte budget: once it is spent
	// a reader waits for the held fill.
	for i := int64(24); i < 48; i++ {
		wg.Add(1)
		done := make(chan struct{})
		go func() {
			defer wg.Done()
			defer close(done)
			if err := read(i * (80 << 10)); err != nil {
				errs <- err
			}
		}()
		select {
		case <-done:
			continue
		case <-time.After(300 * time.Millisecond):
		}
		break
	}
	hb, h := rs.stats.HedgeBytes.Load(), rs.stats.Hedges.Load()
	o.release(0)
	wg.Wait()
	close(stop)
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if p := peak.Load(); p > int64(max(1, remoteDemandSlots)) || p == 0 {
		t.Fatalf("peak hedges in flight %d (bound %d)", p, remoteDemandSlots)
	}
	// Each hedge is 5 pages (80 KiB); the budget admits 1 MiB while hedges
	// are the only GETs that finished.
	if hb > 1<<20+(80<<10) || hb < 1<<20-(80<<10) || h >= 48 {
		t.Fatalf("hedges %d moved %d bytes: budget is 1 MiB", h, hb)
	}
	rs.fills.settle()
	df88Quiet(t, rs)
}

// TestDF98NoHedgeWhileClosing: a reader waiting on a speculative page while
// the store closes sends nothing; close drains the fill and the reader is served.
func TestDF98NoHedgeWhileClosing(t *testing.T) {
	rs, o := df98Store(t, 1<<20)
	size := int64(len(o.data))
	shut := df88Hooks(t)
	o.holdAt(0)
	rs.prefetch(df98Key, size, [][2]int64{{0, 512 << 10}})
	<-o.seen
	closed := make(chan struct{})
	go func() { rs.close(); close(closed) }()
	<-shut
	got := make([]byte, 4<<10)
	read := make(chan error, 1)
	go func() { read <- rs.readAt(df98Key, size, got, 300<<10, true) }()
	time.Sleep(80 * time.Millisecond)
	if rs.stats.Hedges.Load() != 0 || o.gets.Load() != 1 {
		t.Fatalf("hedges %d, GETs %d while closing", rs.stats.Hedges.Load(), o.gets.Load())
	}
	o.release(0)
	<-closed
	if err := <-read; err != nil || !bytes.Equal(got, o.data[300<<10:304<<10]) {
		t.Fatalf("read: %v", err)
	}
}

// TestDF98CloseDuringHedge: close while a hedge and the fill it races are
// both held. close waits for the fill (DF88's fence), the reader is served
// exactly by whichever answers, the hedge is cancelled or finished, and no
// slot, budget or page is left behind.
func TestDF98CloseDuringHedge(t *testing.T) {
	rs, o := df98Store(t, 1<<20)
	size := int64(len(o.data))
	o.holdAt(0)
	o.holdAt(300 << 10 &^ (remotePageBytes - 1))
	rs.prefetch(df98Key, size, [][2]int64{{0, 512 << 10}})
	<-o.seen
	got := make([]byte, 4<<10)
	read := make(chan error, 1)
	go func() { read <- rs.readAt(df98Key, size, got, 300<<10, true) }()
	for rs.stats.Hedges.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	closed := make(chan struct{})
	go func() { rs.close(); close(closed) }()
	select {
	case <-closed:
		t.Fatal("close returned with a fill in flight")
	case <-time.After(30 * time.Millisecond):
	}
	o.release(0)
	<-closed
	if err := <-read; err != nil || !bytes.Equal(got, o.data[300<<10:304<<10]) {
		t.Fatalf("read: %v", err)
	}
	if rs.hedging.Load() != 0 {
		t.Fatal("a hedge slot was left held")
	}
	df88Quiet(t, rs)
}
