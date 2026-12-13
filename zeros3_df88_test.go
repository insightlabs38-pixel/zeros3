package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ---- DF88 section 1: remote admission and fill lifetime -----------------------------------------------------

// TestDF88ReserveBudgetLinearizable: reserveBudget admits by compare-and-swap. A reservation that loses the race
// to a competitor re-checks against the new total; a refused one never shows in the counter; limits may differ
// per caller; an oversized or overflowing request is refused without changing the counter.
func TestDF88ReserveBudgetLinearizable(t *testing.T) {
	t.Cleanup(func() { reserveBudgetHook = nil })
	var c atomic.Int64
	const win, limit = 256 << 10, 256 << 10

	// Controlled interleaving: A loads 0; before A's swap, B reserves the only window. A must retry and refuse.
	var seen []int64
	step := 0
	reserveBudgetHook = func() {
		seen = append(seen, c.Load())
		step++
		if step == 1 {
			if !reserveBudget(&c, win, limit) { // B, nested inside A's window
				t.Fatal("B refused on an empty budget")
			}
		}
	}
	if reserveBudget(&c, win, limit) {
		t.Fatal("A admitted although B took the whole budget between A's load and swap")
	}
	if got := c.Load(); got != win {
		t.Fatalf("counter %d, want %d (B only)", got, win)
	}
	for _, v := range append(seen, c.Load()) {
		if v > limit {
			t.Fatalf("counter showed %d over limit %d", v, limit)
		}
	}
	reserveBudgetHook = nil

	// A refused reservation never shows: a caller under a smaller limit, an oversized request and an
	// overflowing one leave the counter alone, and a fitting reservation afterwards succeeds.
	c.Store(0)
	if reserveBudget(&c, 2*win, limit) || reserveBudget(&c, math.MaxInt64, limit) || c.Load() != 0 {
		t.Fatalf("oversized reservation admitted or counted: %d", c.Load())
	}
	if !reserveBudget(&c, win/2, limit/2) || reserveBudget(&c, 1, limit/2) || !reserveBudget(&c, win/2, limit) {
		t.Fatalf("per-caller limits: counter %d", c.Load())
	}
	c.Store(math.MaxInt64 - 1)
	if reserveBudget(&c, 2, math.MaxInt64) || c.Load() != math.MaxInt64-1 {
		t.Fatal("overflow admitted")
	}

	// Invariant under contention: no observer ever sees the counter above the limit, every admission is
	// released exactly once, and the counter returns to zero.
	c.Store(0)
	stop := make(chan struct{})
	var max atomic.Int64
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			if v := c.Load(); v > max.Load() {
				max.Store(v)
			}
		}
	}()
	var wg sync.WaitGroup
	var admitted atomic.Int64
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewPCG(uint64(g), 88))
			for range 20000 {
				n := int64(1+rng.IntN(4)) * (64 << 10)
				lim := int64(limit)
				if rng.IntN(2) == 0 {
					lim = limit / 2
				}
				if reserveBudget(&c, n, lim) {
					admitted.Add(1)
					c.Add(-n)
				}
			}
		}()
	}
	wg.Wait()
	close(stop)
	if max.Load() > limit || c.Load() != 0 || admitted.Load() == 0 {
		t.Fatalf("max observed %d (limit %d), final %d, admitted %d", max.Load(), limit, c.Load(), admitted.Load())
	}
}

// df88Origin is a controllable S3 range origin for one object: it can hold GETs until released, fail them
// with 500, or cut their bodies short.
type df88Origin struct {
	data    []byte
	mu      sync.Mutex
	mode    string // "", "block", "500", "short"
	gate    chan struct{}
	arrived chan string
	gets    atomic.Int64
}

func (o *df88Origin) set(mode string) {
	o.mu.Lock()
	o.mode = mode
	o.mu.Unlock()
}

func (o *df88Origin) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var a, b int64
	if _, err := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &a, &b); r.Method != http.MethodGet || err != nil {
		http.Error(w, "range GETs only", http.StatusBadRequest)
		return
	}
	o.gets.Add(1)
	select {
	case o.arrived <- r.Header.Get("Range"):
	default:
	}
	o.mu.Lock()
	mode := o.mode
	o.mu.Unlock()
	switch mode {
	case "block":
		select {
		case <-o.gate:
		case <-r.Context().Done():
			return
		}
	case "500":
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	body := o.data[a : b+1]
	w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", a, b, len(o.data)))
	w.Header().Set("Content-Length", fmt.Sprint(len(body)))
	w.WriteHeader(http.StatusPartialContent)
	if mode == "short" {
		w.Write(body[:len(body)/2])
		panic(http.ErrAbortHandler)
	}
	w.Write(body)
}

const df88Key = "obj"

// df88RemoteStore is a remote client for a df88Origin object of size bytes, with a disk cache in diskDir.
func df88RemoteStore(t *testing.T, size int, diskDir string) (*remoteStore, *df88Origin) {
	t.Helper()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", "AKIADF88LIFECYCLE001")
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", "DF88LifecycleSecretKeyForZeroS3Tests0123")
	data := make([]byte, size)
	rng := rand.New(rand.NewPCG(88, uint64(size)))
	for i := range data {
		data[i] = byte(rng.IntN(256))
	}
	o := &df88Origin{data: data, gate: make(chan struct{}), arrived: make(chan string, 64)}
	ts := httptest.NewServer(o)
	t.Cleanup(func() { o.release(); ts.Close() })
	rs := newRemoteStore(remoteConfig{StoreID: "df88", Endpoint: ts.URL, Bucket: "b", Region: "us-east-1"})
	if diskDir != "" {
		rs.disk = openRemoteDiskCache(diskDir, 64<<20, &rs.stats)
		rs.noteObject(remoteSidecar{Key: df88Key, ObjectSHA256: "df88"})
	}
	t.Cleanup(func() { o.release(); rs.close() })
	return rs, o
}

func (o *df88Origin) release() {
	o.mu.Lock()
	defer o.mu.Unlock()
	if !closedChan(o.gate) {
		close(o.gate)
	}
}

// df88Quiet asserts that nothing the store admitted is left: no prefetch budget, fan-out slot or admitted
// fill, and no page still pending (a waiter would be stranded on it).
func df88Quiet(t *testing.T, rs *remoteStore) {
	t.Helper()
	rs.fills.mu.Lock()
	active, demand := len(rs.fills.active), rs.fills.demand
	rs.fills.mu.Unlock()
	pending := 0
	rs.mu.Lock()
	for _, p := range rs.pages {
		if !closedChan(p.ready) {
			pending++
		}
	}
	rs.mu.Unlock()
	if rs.ahead.Load() != 0 || len(rs.sem) != 0 || len(rs.bg) != 0 || active != 0 || demand != 0 || pending != 0 {
		t.Fatalf("left behind: ahead %d, slots %d/%d, fills %d+%d, pending pages %d", rs.ahead.Load(), len(rs.sem), len(rs.bg), active, demand, pending)
	}
}

// df88DiskHas reports which of pages [first, last] of the object a reopened disk cache holds intact.
func df88DiskHas(t *testing.T, dir string, rs *remoteStore, o *df88Origin, first, last int64) []bool {
	t.Helper()
	var st remoteStats
	c := openRemoteDiskCache(dir, 64<<20, &st)
	defer c.close()
	name := rs.diskName(df88Key)
	var have []bool
	for i := first; i <= last; i++ {
		n := min(remotePageBytes, int64(len(o.data))-i*remotePageBytes)
		got, ok := c.get(name, i, int(n))
		if ok && !bytes.Equal(got, o.data[i*remotePageBytes:i*remotePageBytes+n]) {
			t.Fatalf("page %d persisted with the wrong bytes", i)
		}
		have = append(have, ok)
	}
	return have
}

func df88Hooks(t *testing.T) (shutStarted chan struct{}) {
	shutStarted = make(chan struct{})
	var once sync.Once
	remoteShutHook = func() { once.Do(func() { close(shutStarted) }) }
	t.Cleanup(func() { remoteShutHook, remoteAdmitHook = nil, nil })
	return shutStarted
}

// TestDF88CloseDrainsFillInFlight: close while a prefetch fill is in flight and a demand reader waits on its
// page. Admission is closed first: a later prefetch acquires no page and sends no request. close returns only
// once the fill has published and persisted its pages, so a warm restart finds them; the reader is served.
func TestDF88CloseDrainsFillInFlight(t *testing.T) {
	dir := t.TempDir()
	rs, o := df88RemoteStore(t, 512<<10, dir)
	shutStarted := df88Hooks(t)
	o.set("block")
	rs.prefetch(df88Key, int64(len(o.data)), [][2]int64{{0, 64 << 10}})
	<-o.arrived
	got := make([]byte, 16<<10)
	read := make(chan error, 1)
	go func() { read <- rs.readAt(df88Key, int64(len(o.data)), got, 4<<10, true) }()
	for rs.stats.Waits.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	closed := make(chan struct{})
	go func() { rs.close(); close(closed) }()
	<-shutStarted
	before := o.gets.Load()
	rs.prefetch(df88Key, int64(len(o.data)), [][2]int64{{256 << 10, 320 << 10}})
	rs.mu.Lock()
	_, acquired := rs.pages[remotePageKey{df88Key, 16}]
	rs.mu.Unlock()
	if acquired || o.gets.Load() != before {
		t.Fatal("a prefetch after close began acquired pages or sent a request")
	}
	select {
	case <-closed:
		t.Fatal("close returned with a fill in flight")
	case <-time.After(50 * time.Millisecond):
	}
	o.release()
	<-closed
	if err := <-read; err != nil || !bytes.Equal(got, o.data[4<<10:20<<10]) {
		t.Fatalf("joined reader: %v", err)
	}
	df88Quiet(t, rs)
	for i, ok := range df88DiskHas(t, dir, rs, o, 0, 3) {
		if !ok {
			t.Fatalf("page %d fetched before close finished but not persisted", i)
		}
	}
}

// TestDF88CloseAdmissionInProgress: a prefetch admitted just before close began, still on its way to acquire
// pages, is waited for: its pages are fetched, published and persisted, and nothing is stranded.
func TestDF88CloseAdmissionInProgress(t *testing.T) {
	dir := t.TempDir()
	rs, o := df88RemoteStore(t, 256<<10, dir)
	shutStarted := df88Hooks(t)
	admitted, proceed := make(chan struct{}), make(chan struct{})
	remoteAdmitHook = func() { close(admitted); <-proceed }
	go rs.prefetch(df88Key, int64(len(o.data)), [][2]int64{{0, 32 << 10}})
	<-admitted
	closed := make(chan struct{})
	go func() { rs.close(); close(closed) }()
	<-shutStarted
	select {
	case <-closed:
		t.Fatal("close returned before an admitted prefetch acquired its pages")
	case <-time.After(50 * time.Millisecond):
	}
	close(proceed)
	<-closed
	df88Quiet(t, rs)
	if have := df88DiskHas(t, dir, rs, o, 0, 1); !have[0] || !have[1] {
		t.Fatalf("admitted fill not persisted: %v", have)
	}
}

// TestDF88CloseBoundsFailedRemote: a stalled GET and a remote failing every attempt both end at close after
// remoteCloseGrace instead of the full retry budget; waiters are woken with the failure, the failed pages
// leave the cache and every reservation is returned.
func TestDF88CloseBoundsFailedRemote(t *testing.T) {
	old := remoteCloseGrace
	remoteCloseGrace = 100 * time.Millisecond
	t.Cleanup(func() { remoteCloseGrace = old })
	for _, mode := range []string{"block", "500"} {
		t.Run(mode, func(t *testing.T) {
			rs, o := df88RemoteStore(t, 256<<10, t.TempDir())
			o.set(mode)
			rs.prefetch(df88Key, int64(len(o.data)), [][2]int64{{0, 32 << 10}})
			<-o.arrived
			read := make(chan error, 1)
			go func() { read <- rs.readAt(df88Key, int64(len(o.data)), make([]byte, 100), 0, true) }()
			for rs.stats.Waits.Load() == 0 {
				time.Sleep(time.Millisecond)
			}
			start := time.Now()
			rs.close()
			if d := time.Since(start); d > 5*time.Second {
				t.Fatalf("close took %v on a failed remote", d)
			}
			if err := <-read; err == nil {
				t.Fatal("a reader of a cancelled fill was served")
			}
			df88Quiet(t, rs)
			rs.mu.Lock()
			n := len(rs.pages)
			rs.mu.Unlock()
			if n != 0 {
				t.Fatalf("%d failed pages left in the cache", n)
			}
		})
	}
}

// TestDF88CloseAfterShortResponses: fills whose bodies are cut short are retried within their bound, fail,
// and close waits for them without stranding a page; then a closed client still serves a demand read,
// fetching it without touching the closed disk cache, and a scan seed acquires nothing.
func TestDF88CloseAfterShortResponses(t *testing.T) {
	rs, o := df88RemoteStore(t, 256<<10, t.TempDir())
	o.set("short")
	rs.prefetch(df88Key, int64(len(o.data)), [][2]int64{{0, 32 << 10}})
	rs.close()
	df88Quiet(t, rs)
	o.set("")
	writes := rs.stats.DiskWrites.Load()
	got := make([]byte, 40<<10)
	if err := rs.readAt(df88Key, int64(len(o.data)), got, 100, true); err != nil || !bytes.Equal(got, o.data[100:100+40<<10]) {
		t.Fatalf("read on a closed client: %v", err)
	}
	rs.mu.Lock()
	n := len(rs.pages)
	rs.mu.Unlock()
	rs.seed(df88Key, int64(len(o.data)), 128<<10, o.data[128<<10:192<<10])
	rs.mu.Lock()
	after := len(rs.pages)
	rs.mu.Unlock()
	if rs.stats.DiskWrites.Load() != writes || after != n {
		t.Fatalf("closed client: %d disk writes, seed acquired %d pages", rs.stats.DiskWrites.Load()-writes, after-n)
	}
	df88Quiet(t, rs)
}

// TestDF88SettleAndCloseConcurrent: a deep verify's settle and a close wait for the same in-flight fill
// without deadlock; both return once it completes, and it is persisted.
func TestDF88SettleAndCloseConcurrent(t *testing.T) {
	dir := t.TempDir()
	rs, o := df88RemoteStore(t, 256<<10, dir)
	o.set("block")
	rs.prefetch(df88Key, int64(len(o.data)), [][2]int64{{0, 16 << 10}})
	<-o.arrived
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); rs.fills.settle() }()
	go func() { defer wg.Done(); rs.close() }()
	time.Sleep(20 * time.Millisecond)
	o.release()
	wg.Wait()
	df88Quiet(t, rs)
	if have := df88DiskHas(t, dir, rs, o, 0, 0); !have[0] {
		t.Fatal("fill settled by verify and close not persisted")
	}
}

// TestDF88WarmRestartAfterReadahead: the DF23 warm-restart contract with read-ahead fills deliberately in
// flight when the store closes: the first pass ends with sequential readers whose read-ahead is still being
// fetched (the origin is slowed), close drains them, and the reopened client serves the same reads and the
// same read-ahead from the disk cache with no GET.
func TestDF88WarmRestartAfterReadahead(t *testing.T) {
	dir := t.TempDir()
	rs, o := df88RemoteStore(t, 2<<20, dir)
	size := int64(len(o.data))
	pass := func(rs *remoteStore) {
		buf := make([]byte, 8<<10)
		for off := int64(0); off < 1<<20; off += int64(len(buf)) {
			if err := rs.readAt(df88Key, size, buf, off, true); err != nil || !bytes.Equal(buf, o.data[off:off+int64(len(buf))]) {
				t.Fatalf("read %d: %v", off, err)
			}
		}
	}
	pass(rs)
	if rs.stats.Readaheads.Load() == 0 {
		t.Fatal("no read-ahead started")
	}
	rs.close()
	df88Quiet(t, rs)
	gets := o.gets.Load()
	rs2 := newRemoteStore(rs.cfg)
	rs2.disk = openRemoteDiskCache(dir, 64<<20, &rs2.stats)
	rs2.noteObject(remoteSidecar{Key: df88Key, ObjectSHA256: "df88"})
	t.Cleanup(rs2.close)
	pass(rs2)
	rs2.fills.settle()
	if n := o.gets.Load() - gets; n != 0 {
		t.Fatalf("warm restart fetched %d ranges remotely (disk hits %d)", n, rs2.stats.DiskHits.Load())
	}
	if !strings.HasSuffix(rs.diskName(df88Key), ".rpc") {
		t.Fatal("no disk cache name")
	}
}

// ---- DF88 section 2: bounded directory-sync windows ---------------------------------------------------------

// TestDF88DirSyncReleasesPlansUnderSkew: a skewed tree (runs of tiny files, files near the window bound and
// files above it) under a small window bound. Every window stays within the bound unless it is one file;
// completed windows' chunk lists are released, so the descriptors held at once never exceed three windows'
// worth and fall to zero, while the run as a whole scans many times that; content is exact.
func TestDF88DirSyncReleasesPlansUnderSkew(t *testing.T) {
	oldW := dirSyncWindowBytes
	dirSyncWindowBytes = 256 << 10
	t.Cleanup(func() { dirSyncWindowBytes = oldW; dirSyncTestHookWindow = nil })
	files := map[string][]byte{}
	for g := range 12 {
		for i := range 20 {
			files[fmt.Sprintf("g%02d/a%02d.bin", g, i)] = genRandomBytes(int64(g*1000+i), 3000+i*50)
		}
		files[fmt.Sprintf("g%02d/b.bin", g)] = genRandomBytes(int64(g*1000+500), 200_000)
		files[fmt.Sprintf("g%02d/c.bin", g)] = genRandomBytes(int64(g*1000+600), 250_000)
		files[fmt.Sprintf("g%02d/d.bin", g)] = genRandomBytes(int64(g*1000+700), 700_000) // above the window bound
	}
	root := t.TempDir()
	writeDirSyncTree(t, root, files)
	p := newDF86Peer(t, "b")
	type win struct {
		files int
		bytes int64
	}
	var mu sync.Mutex
	var wins []win
	dirSyncTestHookWindow = func(files int, bytes int64) {
		mu.Lock()
		wins = append(wins, win{files, bytes})
		mu.Unlock()
	}
	if dirSyncHeld.Load() != 0 {
		t.Fatalf("%d descriptors held before the run", dirSyncHeld.Load())
	}
	dirSyncHeldPeak.Store(0)
	result, err := syncDirectory(root, "b", "", p.cfg())
	mustOK(t, err)
	if !result.OK() || result.Synced != len(files) {
		t.Fatalf("%+v", result)
	}
	df86CheckTree(t, p, "b", files)
	var maxWin int64
	for _, w := range wins {
		if w.bytes > dirSyncWindowBytes && w.files != 1 {
			t.Fatalf("window of %d files holds %d bytes, over the %d bound", w.files, w.bytes, dirSyncWindowBytes)
		}
		maxWin = max(maxWin, w.bytes)
	}
	// A window of b bytes names at most b/16 KiB + files chunks (CDC's minimum chunk; one short tail per file).
	bound := 3 * (maxWin/cdcMinChunkSize + int64(len(files)))
	peak, total := dirSyncHeldPeak.Load(), int64(result.Stats.TotalChunks)
	if dirSyncHeld.Load() != 0 || peak > bound || peak*3 > total {
		t.Fatalf("descriptors: %d still held, peak %d (bound %d), %d scanned in %d windows", dirSyncHeld.Load(), peak, bound, total, len(wins))
	}
	t.Logf("%d windows, peak %d of %d descriptors held", len(wins), peak, total)
}

// df88VersionCount is the number of versions bucket/key has on the peer (history plus current).
func df88VersionCount(t *testing.T, p *df86Peer, bucket, key string) int {
	t.Helper()
	hist, cur, err := p.srv.store.ListVersions(bucket, key)
	mustOK(t, err)
	n := len(hist)
	if cur != nil {
		n++
	}
	return n
}

// TestDF88DirSyncAmbiguousCommit: the window's batch commit reaches the server and its reply is lost (the
// connection drops), possibly with another writer changing one destination after the window described it.
// Every file the batch committed is recognised without a second version; the file the other writer changed
// reports a conflict and keeps the other writer's version; nothing else is overwritten; the stats equal a
// clean run's. When the batch never reached the server, every file commits once with the window's
// precondition.
func TestDF88DirSyncAmbiguousCommit(t *testing.T) {
	files := df86Tree(15)
	root := t.TempDir()
	writeDirSyncTree(t, root, files)
	ref := newDF86Peer(t, "b")
	want, err := syncDirectory(root, "b", "", ref.cfg())
	mustOK(t, err)
	var other string
	for rel := range files {
		if strings.HasPrefix(rel, "big") && (other == "" || rel < other) {
			other = rel
		}
	}
	for _, c := range []struct {
		name            string
		forward, writer bool
	}{{"committed-reply-lost", true, false}, {"partial-other-writer", true, true}, {"never-arrived", false, false}} {
		t.Run(c.name, func(t *testing.T) {
			p := newDF86Peer(t, "b")
			var once sync.Once
			p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
				if r.URL.Path != nativeBatchCommit {
					return false
				}
				hit := false
				once.Do(func() { hit = true })
				if !hit {
					return false
				}
				if c.writer {
					if _, err := p.srv.store.PutObject("b", other, []byte("another writer"), "text/plain", nil); err != nil {
						t.Error(err)
					}
				}
				if c.forward {
					p.srv.ServeHTTP(httptest.NewRecorder(), r)
				}
				panic(http.ErrAbortHandler) // the client sees the connection drop
			}
			result, err := syncDirectory(root, "b", "", p.cfg())
			mustOK(t, err)
			for rel, body := range files {
				got := getSyncObjectBytes(t, p.ts, p.creds, p.region, "b", rel)
				n := df88VersionCount(t, p, "b", rel)
				switch {
				case c.writer && rel == other:
					if string(got) != "another writer" || n != 1 {
						t.Fatalf("%s: the other writer's version was overwritten (%d versions)", rel, n)
					}
				case !bytes.Equal(got, body) || n != 1:
					t.Fatalf("%s: %d versions, content equal %v", rel, n, bytes.Equal(got, body))
				}
			}
			if c.writer {
				if result.Failed != 1 || !errors.Is(result.Failures[0].Err, errSyncRemoteConflict) || result.Synced != len(files)-1 {
					t.Fatalf("%+v", result)
				}
				return
			}
			if !result.OK() || result.Synced != len(files) || result.Stats != want.Stats {
				t.Fatalf("stats %+v, a clean run %+v", result.Stats, want.Stats)
			}
		})
	}
}

// TestDF88DirSyncUploadFailureAccounting: a shared upload fails after other batches of the window arrived;
// the files fall back to syncFile, which finds those chunks present. An upload in flight when another fails
// completes (it is not cancelled into an unknown outcome). The run still reports what a clean run reports
// (the chunks were uploaded by this run), and the content is exact.
func TestDF88DirSyncUploadFailureAccounting(t *testing.T) {
	old := bulkTargetBytes
	bulkTargetBytes = 64 << 10
	t.Cleanup(func() { bulkTargetBytes = old })
	files := df86Tree(15)
	root := t.TempDir()
	writeDirSyncTree(t, root, files)
	ref := newDF86Peer(t, "b")
	want, err := syncDirectory(root, "b", "", ref.cfg())
	mustOK(t, err)
	p := newDF86Peer(t, "b")
	var n atomic.Int64
	fourth, failed := make(chan struct{}), make(chan struct{})
	p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path != zeros3BulkUploadPath {
			return false
		}
		switch n.Add(1) {
		case 3: // fails while the fourth upload is in flight
			select {
			case <-fourth:
			case <-time.After(5 * time.Second):
			}
			writeSyncError(w, http.StatusInternalServerError, "InternalError", "injected")
			w.(http.Flusher).Flush()
			close(failed)
			return true
		case 4: // arrives only after the third failed
			close(fourth)
			<-failed
			time.Sleep(20 * time.Millisecond)
		}
		return false
	}
	result, err := syncDirectory(root, "b", "", p.cfg())
	mustOK(t, err)
	if n.Load() < 3 || !result.OK() || result.Stats != want.Stats {
		t.Fatalf("uploads %d; stats %+v, a clean run %+v", n.Load(), result.Stats, want.Stats)
	}
	df86CheckTree(t, p, "b", files)
}

// ---- DF88 section 4: whole-object proof freshness ---------------------------------------------------------

// TestDF88WholeDamageBetweenReads: damage injected between reads of the planned whole-object proof, at the hook
// of a member in the middle of the pass, on the chunk most manifests share. The plan says which fresh read
// serves each reference; every manifest with a reference served by a read issued after the damage reports it
// (with one worker: exactly those), whatever the reuse budget. A reference served by bytes read and verified
// earlier in the same pass (a kept read) shares that observation, as with budget 0 no reference does.
func TestDF88WholeDamageBetweenReads(t *testing.T) {
	g1CDCSpecific(t, "corruption")
	forEachLayout(t, func(t *testing.T) {
		for _, b := range df87Budgets {
			for _, w := range []string{"1", "4"} {
				s := df87Fixture(t)
				rr := df87Scan(t, s)
				uuids := slices.Sorted(maps.Keys(rr.manifests))
				bad := make([]bool, rr.tbl.len())
				var ms []wholeMember
				var refBuf []uint32
				for k, id := range uuids {
					var found []VerifyIssue
					ms = s.wholeCollect(&rr, bad, id, k, &refBuf, &found, ms)
				}
				p := planWhole(rr.tbl, ms, s.wholeOrder(rr.tbl, ms), b)
				first := make([]int32, len(ms))
				for j := range first {
					first[j] = math.MaxInt32
				}
				for q, j := range p.seqM {
					first[j] = min(first[j], p.seqR[q])
				}
				order := slices.Sorted(slices.Values(first))
				at := order[len(order)/2] // the damage lands just before this read is issued
				hookNo := len(uuids) - len(ms) + len(order)/2
				// the chunk with references both before and after the damage, else the most shared
				refsOf := map[uint32]int{}
				for _, c := range p.reads {
					refsOf[c] += 0
				}
				for q := range p.seqM {
					refsOf[p.reads[p.seqR[q]]]++
				}
				victim, score := uint32(0), -1
				for c, n := range refsOf {
					before, after := false, false
					for q := range p.seqM {
						if r := p.seqR[q]; p.reads[r] == c {
							before, after = before || r < at, after || r >= at
						}
					}
					sc := n
					if before && after {
						sc += 1 << 20
					}
					if !after {
						sc = -1
					}
					if sc > score || sc == score && c < victim {
						victim, score = c, sc
					}
				}
				want, namers := map[string]bool{}, map[string]bool{}
				for q, j := range p.seqM {
					if r := p.seqR[q]; p.reads[r] == victim {
						namers["manifest "+uuids[ms[j].k]] = true
						if r >= at {
							want["manifest "+uuids[ms[j].k]] = true
						}
					}
				}
				n := 0
				testHook = func(point string) {
					if point == hookVerifyWholeObj {
						if n == hookNo {
							corruptChunkAnyLayout(t, s, rr.tbl.keys[victim])
						}
						n++
					}
				}
				got := map[string]bool{}
				for _, iss := range df87Whole(s, &rr, b, w, t) {
					if !strings.Contains(iss.Detail, hex.EncodeToString(rr.tbl.keys[victim][:])) {
						t.Fatalf("unexpected finding %+v", iss)
					}
					got[iss.Subject] = true
				}
				testHook = nil
				if n != len(uuids) {
					t.Fatalf("hook fired %d times for %d manifests", n, len(uuids))
				}
				for m := range want {
					if !got[m] {
						t.Fatalf("budget %d workers %s: %s reads the damaged chunk after the damage but did not report it", b, w, m)
					}
				}
				for m := range got {
					if !namers[m] || w == "1" && !want[m] {
						t.Fatalf("budget %d workers %s: %s reported without a read after the damage", b, w, m)
					}
				}
				if len(want) == 0 || w == "1" && len(want) != len(got) {
					t.Fatalf("budget %d workers %s: want %v got %v", b, w, want, got)
				}
			}
		}
	})
}
