package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	id, _ := rs.diskID(df88Key)
	var have []bool
	for i := first; i <= last; i++ {
		n := min(remotePageBytes, int64(len(o.data))-i*remotePageBytes)
		got, ok := c.get(id, i, int(n), 1)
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
	if id, ok := rs.diskID(df88Key); !ok || id == (remoteObjID{}) {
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
	old := wholePlanRefs
	t.Cleanup(func() { wholePlanRefs = old })
	forEachLayout(t, func(t *testing.T) {
		for _, b := range df87Budgets {
			for _, run := range []struct {
				w    string
				refs int
			}{{"1", 1 << 18}, {"1", 1}, {"4", 1 << 18}, {"4", 1}} { // one plan, or windows of one group
				w := run.w
				wholePlanRefs = run.refs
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

// ---- DF88 section 3: pipelined recursive authority replication ---------------------------------------------

// df88AuthNamespace is a source whose cur/ namespace holds the newest revision of each of chains
// histories (migrated to authority; older revisions under hist/) plus cur/c00same, a copy of cur/c00, and a
// destination factory: base=true imports, at each cur/ key, the revision its source body is based on.
func df88AuthNamespace(t *testing.T, chains int) (src *authLab, cur map[string][]byte, newDest func(base bool) *authLab) {
	src = newAuthLab(t)
	cur = map[string][]byte{}
	for c := range chains {
		h := authHistory(uint64(700+c), 3, 200_000)
		for i, v := range h[:len(h)-1] {
			src.put(fmt.Sprintf("hist/c%02d/v%d", c, i), v)
		}
		cur[fmt.Sprintf("cur/c%02d", c)] = h[len(h)-1]
	}
	cur["cur/c00same"] = cur["cur/c00"] // planned while cur/c00 is still in flight
	for key, v := range cur {
		src.put(key, v)
	}
	src.migrate(AuthPolicy{MinSaving: 0.05})
	newDest = func(base bool) *authLab {
		dst := newAuthLab(t)
		for key, v := range cur {
			target := mustLoad(t, src.s, sha256.Sum256(v))
			if !base || len(target.Bases) == 0 {
				continue
			}
			for _, b := range src.want {
				if sha256.Sum256(b) == target.Bases[0].SHA {
					var frame bytes.Buffer
					mustOK(t, src.s.ExportAuthorityClosure(target.Bases[0].SHA, &frame))
					mustOK(t, dst.s.ImportAuthorityClosure(&frame))
					dst.put(key, b)
					break
				}
			}
		}
		return dst
	}
	return src, cur, newDest
}

// df88Versions is the number of versions b/key has (0 when it does not exist).
func df88Versions(s *Store, key string) int {
	hist, cur, err := s.ListVersions("b", key)
	if err != nil {
		return 0
	}
	if cur != nil {
		return len(hist) + 1
	}
	return len(hist)
}

// df88ReplicateCur replicates src's cur/ into dst's cur/ with the given lookahead; intercept (optional)
// sees destination requests first. It returns the result and the keys imports were sent for, in order.
func df88ReplicateCur(t *testing.T, src, dst *authLab, lookahead int, intercept func(w http.ResponseWriter, r *http.Request, key string) bool) (nsReplicateResult, []string) {
	t.Helper()
	old := authReplLookahead
	authReplLookahead = lookahead
	t.Cleanup(func() { authReplLookahead = old })
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	sts := httptest.NewServer(NewServer(src.s, creds, defaultRegion))
	defer sts.Close()
	inner := NewServer(dst.s, creds, defaultRegion)
	var mu sync.Mutex
	var imports []string
	dts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := "" // the object a publishing request (closure import or chunk-path commit) is for
		switch r.URL.Path {
		case zeros3AuthImportPath:
			body, err := io.ReadAll(r.Body)
			mustOK(t, err)
			var head authImportRequest
			mustOK(t, json.Unmarshal(body[4:4+binary.BigEndian.Uint32(body)], &head))
			key = head.Key
			mu.Lock()
			imports = append(imports, key)
			mu.Unlock()
			r.Body = io.NopCloser(bytes.NewReader(body))
		case zeros3SyncCommitPath:
			body, err := io.ReadAll(r.Body)
			mustOK(t, err)
			var req syncCommitRequest
			mustOK(t, json.Unmarshal(body, &req))
			key = req.Key
			r.Body = io.NopCloser(bytes.NewReader(body))
		}
		if intercept != nil && r.URL.Path == zeros3SyncInfoPath {
			// The interceptor injects faults into per-object publishing requests, so this destination
			// keeps them per object by offering neither batched imports nor native batches (DF99, whose
			// tests inject the same faults into batches and native windows).
			rec := httptest.NewRecorder()
			if !intercept(rec, r, key) {
				inner.ServeHTTP(rec, r)
			}
			var d syncDiscoveryResponse
			mustOK(t, json.Unmarshal(rec.Body.Bytes(), &d))
			d.AuthorityImportBatch, d.AuthorityImportBatchBytes = 0, 0
			d.NativeBatchVersion, d.MaxBatchObjects = 0, 0
			writeSyncJSON(w, rec.Code, d)
			return
		}
		if intercept != nil && intercept(w, r, key) {
			return
		}
		inner.ServeHTTP(w, r)
	}))
	defer dts.Close()
	res, err := replicateNamespace(namespaceReplicateConfig{
		Source:       syncClientConfig{Endpoint: sts.URL, Bucket: "b", Creds: creds, Region: defaultRegion},
		SourcePrefix: "cur",
		Dest:         syncClientConfig{Endpoint: dts.URL, Bucket: "b", Creds: creds, Region: defaultRegion},
		DestPrefix:   "cur", PreferAuthority: true, NativeBatch: true,
	})
	mustOK(t, err)
	return res, imports
}

// TestDF88AuthorityPipelineEquivalent: the pipelined namespace replication publishes what the sequential
// loop publishes, with the same stats, one new version per key, and imports in listing order -- for
// destinations holding each object's base (closures used), fresh destinations (every closure declined:
// chunks, where cur/c00same must reuse cur/c00's chunks sent earlier in the run), and an identical rerun.
func TestDF88AuthorityPipelineEquivalent(t *testing.T) {
	src, cur, newDest := df88AuthNamespace(t, 5)
	keys := slices.Sorted(maps.Keys(cur))
	for _, base := range []bool{true, false} {
		t.Run(fmt.Sprintf("base=%v", base), func(t *testing.T) {
			var want [2]nsReplicateResult
			for i, la := range []int{1, 4} {
				dst := newDest(base)
				before := map[string]int{}
				for _, k := range keys {
					before[k] = df88Versions(dst.s, k)
				}
				res, imports := df88ReplicateCur(t, src, dst, la, nil)
				if !res.OK() || res.Replicated != len(keys) {
					t.Fatalf("lookahead %d: %+v", la, res)
				}
				// Natively the bases make closures win; with every manifest retired (ZEROS3_G1_RETIRE_ALL)
				// the source descriptors differ and objects go by chunks: equivalence is checked either way.
				if base && authCommitHook == nil && res.Stats.AuthorityBytes == 0 || !base && res.Stats.UniqueChunksUploaded == 0 {
					t.Fatalf("lookahead %d did not take the intended path: %+v", la, res.Stats)
				}
				if !slices.IsSorted(imports) {
					t.Fatalf("lookahead %d: imports out of listing order: %v", la, imports)
				}
				for _, k := range keys {
					if _, got, err := dst.s.GetObject("b", k); err != nil || !bytes.Equal(got, cur[k]) {
						t.Fatalf("lookahead %d: %s differs: %v", la, k, err)
					}
					if n := df88Versions(dst.s, k); n != before[k]+1 {
						t.Fatalf("lookahead %d: %s has %d versions, was %d", la, k, n, before[k])
					}
				}
				want[i] = res
				again, _ := df88ReplicateCur(t, src, dst, la, nil)
				if !again.OK() || again.Stats.Unchanged != len(keys) && base && authCommitHook == nil {
					t.Fatalf("lookahead %d rerun: %+v", la, again)
				}
			}
			if want[0].Stats != want[1].Stats {
				t.Fatalf("stats differ:\nsequential %+v\npipelined  %+v", want[0].Stats, want[1].Stats)
			}
		})
	}
}

// TestDF88AuthorityPipelineLegacyDestination: a destination that does not advertise authority import
// (an older peer) receives chunks from the pipelined loop, exactly as from the sequential one.
func TestDF88AuthorityPipelineLegacyDestination(t *testing.T) {
	src, cur, newDest := df88AuthNamespace(t, 3)
	var want [2]syncStats
	for i, la := range []int{1, 4} {
		dst := newDest(true)
		res, imports := df88ReplicateCur(t, src, dst, la, func(w http.ResponseWriter, r *http.Request, _ string) bool {
			if r.URL.Path != zeros3SyncInfoPath {
				return false
			}
			rec := httptest.NewRecorder()
			NewServer(dst.s, Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}, defaultRegion).ServeHTTP(rec, r)
			var d syncDiscoveryResponse
			mustOK(t, json.Unmarshal(rec.Body.Bytes(), &d))
			d.AuthorityImport = nil
			writeSyncJSON(w, http.StatusOK, d)
			return true
		})
		if !res.OK() || len(imports) != 0 || res.Stats.AuthorityBytes != 0 {
			t.Fatalf("lookahead %d: %+v, imports %v", la, res, imports)
		}
		for k, v := range cur {
			if _, got, err := dst.s.GetObject("b", k); err != nil || !bytes.Equal(got, v) {
				t.Fatalf("%s differs", k)
			}
		}
		want[i] = res.Stats
	}
	if want[0] != want[1] {
		t.Fatalf("stats differ: %+v vs %+v", want[0], want[1])
	}
}

// TestDF88AuthorityPipelineConflictAndFailure: another writer replaces a destination key after the
// pipeline observed it, and one object's publishing request (import, or commit on the chunk path) fails. The changed key reports a conflict and keeps the other
// writer's version; the failed key reports its error; every other key replicates; failures are in
// listing order.
func TestDF88AuthorityPipelineConflictAndFailure(t *testing.T) {
	src, cur, newDest := df88AuthNamespace(t, 5)
	dst := newDest(true)
	keys := slices.Sorted(maps.Keys(cur))
	changed, broken := "cur/c01", "cur/c03" // both publish (natively by a closure import)
	res, _ := df88ReplicateCur(t, src, dst, 4, func(w http.ResponseWriter, r *http.Request, key string) bool {
		switch key {
		case changed:
			if _, err := dst.s.PutObject("b", changed, []byte("another writer"), "text/plain", nil); err != nil {
				t.Error(err)
			}
		case broken:
			writeSyncError(w, http.StatusInternalServerError, "InternalError", "injected")
			return true
		}
		return false
	})
	if res.Replicated != len(keys)-2 || res.Failed != 2 || res.Failures[0].Key != changed || res.Failures[1].Key != broken ||
		!errors.Is(res.Failures[0].Err, errSyncRemoteConflict) {
		t.Fatalf("%+v", res)
	}
	for _, k := range keys {
		_, got, err := dst.s.GetObject("b", k)
		if k == broken && errors.Is(err, errNoSuchKey) { // no base was placed there: still not replicated
			continue
		}
		mustOK(t, err)
		switch k {
		case changed:
			if string(got) != "another writer" {
				t.Fatalf("%s: the other writer's version was replaced", k)
			}
		case broken:
			if bytes.Equal(got, cur[k]) {
				t.Fatalf("%s replicated although its import failed", k)
			}
		default:
			if !bytes.Equal(got, cur[k]) {
				t.Fatalf("%s differs", k)
			}
		}
	}
}

// TestDF88CommitVerifiesEveryChunk: a sync commit re-reads and checks every chunk and derives the object's
// SHA-256 and ETag from the bytes it read, for one chunk (whose digest is the object's) as for several: a
// wrong object digest is refused, a chunk damaged on disk is refused, and the published identity is the
// content's.
func TestDF88CommitVerifiesEveryChunk(t *testing.T) {
	forEachLayout(t, func(t *testing.T) {
		for _, parts := range []int{1, 3} {
			s := newTestStore(t)
			mustOK(t, s.CreateBucket("b"))
			srv := NewServer(s, Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}, defaultRegion)
			var content []byte
			var descs []syncChunkDescriptor
			var sums [][32]byte
			for i := range parts {
				part := genRandomBytes(int64(880+10*parts+i), 20_000+i)
				sum := sha256.Sum256(part)
				_, err := s.casWriteSum(sum, part)
				mustOK(t, err)
				content = append(content, part...)
				descs = append(descs, syncChunkDescriptor{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(part))})
				sums = append(sums, sum)
			}
			objSHA := sha256.Sum256(content)
			commit := func(key, digest string) *httptest.ResponseRecorder {
				rec := httptest.NewRecorder()
				srv.commitSyncRequest(rec, syncCommitRequest{Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat,
					Hash: zeros3SyncHashAlgorithm, Bucket: "b", Key: key, Chunks: descs, ObjectSHA256: digest})
				return rec
			}
			wrong := objSHA
			wrong[0] ^= 1
			if rec := commit("wrong", hex.EncodeToString(wrong[:])); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "ObjectDigestMismatch") {
				t.Fatalf("%d chunks: a wrong object digest was accepted: %d %s", parts, rec.Code, rec.Body)
			}
			if rec := commit("good", hex.EncodeToString(objSHA[:])); rec.Code != http.StatusOK {
				t.Fatalf("%d chunks: %d %s", parts, rec.Code, rec.Body)
			}
			entry, man, err := s.HeadObject("b", "good")
			mustOK(t, err)
			if man.ObjectSHA256 != hex.EncodeToString(objSHA[:]) || entry.etag != fmt.Sprintf("%x", md5.Sum(content)) {
				t.Fatalf("%d chunks: published identity %s / %s", parts, man.ObjectSHA256, entry.etag)
			}
			corruptChunkAnyLayout(t, s, sums[parts-1])
			if rec := commit("damaged", ""); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "MissingChunk") {
				t.Fatalf("%d chunks: a commit over a damaged chunk was accepted: %d %s", parts, rec.Code, rec.Body)
			}
		}
	})
}

// TestDF88WholeWindowsEqualOnePlan: the whole-object pass planned and run in windows of groups (down to
// one group a window) reports exactly what one whole plan and the serial incumbent report, under logical
// damage (a wrong length, a wrong digest) and physical damage to the most shared chunk, for every budget
// and worker count, in every layout.
func TestDF88WholeWindowsEqualOnePlan(t *testing.T) {
	g1CDCSpecific(t, "corruption")
	forEachLayout(t, func(t *testing.T) {
		s := df87Fixture(t)
		rr := df87Scan(t, s)
		ids := slices.Sorted(maps.Keys(rr.manifests))
		var multi []string
		count := map[[32]byte]int{}
		for _, id := range ids {
			m := rr.manifests[id]
			if len(m.ends) >= 4 {
				multi = append(multi, id)
			}
			for i := range len(m.ends) {
				count[[32]byte(m.sums[i*32:i*32+32])]++
			}
		}
		if len(multi) < 2 {
			t.Fatalf("only %d manifests of 4+ chunks", len(multi))
		}
		for i, id := range multi[:2] {
			m := *rr.manifests[id]
			if i == 0 {
				m.total++
			} else {
				m.objSHA = strings.Repeat("cd", 32)
			}
			rr.manifests[id] = &m
		}
		var victim [32]byte
		for sum, n := range count {
			if n > count[victim] || n == count[victim] && bytes.Compare(sum[:], victim[:]) < 0 {
				victim = sum
			}
		}
		corruptChunkAnyLayout(t, s, victim)
		want := df87Fmt(df87WholeIncumbent(s, &rr))
		if strings.Count(want, "\n") < 3 {
			t.Fatalf("the incumbent found too little: %s", want)
		}
		old := wholePlanRefs
		t.Cleanup(func() { wholePlanRefs = old })
		for _, refs := range []int{1, 7, 1 << 18} {
			wholePlanRefs = refs
			for _, b := range df87Budgets {
				for _, w := range []string{"1", "4"} {
					if got := df87Fmt(df87Whole(s, &rr, b, w, t)); got != want {
						t.Fatalf("window %d budget %d workers %s:\n got %s\nwant %s", refs, b, w, got, want)
					}
				}
			}
		}
	})
}

// TestDF88BodyProofsWithinBudget: deep body proofs hold their contexts' caches within one byte budget
// whatever the worker count (a body larger than the budget alone), and report exactly what the serial
// incumbent reports, healthy and with a shared base chunk damaged.
func TestDF88BodyProofsWithinBudget(t *testing.T) {
	for _, damage := range []string{"none", "base-chunk"} {
		t.Run(damage, func(t *testing.T) {
			l := authHistoryLab(t, 88, 6, 900_000)
			l.migrate(AuthPolicy{MinSaving: 0.05, MaxDepth: 2, AllowDelta: true})
			l.reclaim()
			s := l.s
			rr := df87Scan(t, s)
			var largest int64
			deps := map[[32]byte]int{}
			var base [32]byte
			for _, hx := range rr.AuthLive {
				sha, _ := decodeHexSHA256(hx)
				rec, err := s.authLoad(sha)
				if err != nil || rec == nil {
					t.Fatal(err)
				}
				if rec.Size > authWindowMin {
					t.Fatalf("windowed body %x: the overlap rendezvous below assumes none", sha[:4])
				}
				largest = max(largest, bodyProofBytes(rec))
				for _, b := range rec.Bases {
					if deps[b.SHA]++; deps[b.SHA] > deps[base] {
						base = b.SHA
					}
				}
			}
			if damage == "base-chunk" {
				rec, err := s.authLoad(base)
				if err != nil || rec == nil || len(rec.Pieces) == 0 {
					t.Fatalf("shared base has no pieces: %+v %v", rec, err)
				}
				corruptChunkAnyLayout(t, s, rec.Pieces[len(rec.Pieces)/2].SHA)
			}
			wantN, want := df87BodiesIncumbent(s, rr)
			if len(rr.AuthLive) < 2 || 2*largest > 64<<20 {
				t.Fatalf("%d live bodies, largest %d: two must fit the default budget", len(rr.AuthLive), largest)
			}
			var gate *byteGate
			var rendezvous bool
			verifyBodyGateHook = func(g *byteGate) {
				gate = g
				if !rendezvous || 2*largest > g.cap {
					return // (a memory limit can shrink the budget below two bodies: the overlap check then fails)
				}
				// The first admitted proof keeps its bytes until a second one is admitted beside it, so
				// whether the gate lets proofs overlap does not depend on the scheduler (GOMAXPROCS=1
				// may otherwise finish each body before the next worker reaches the gate). Armed only
				// where a second admission must come: eight workers, at least two non-windowed bodies,
				// and room in the gate for any two of them.
				var admits atomic.Int32
				second := make(chan struct{})
				g.admitted = func() {
					switch admits.Add(1) {
					case 1:
						<-second
					case 2:
						close(second)
					}
				}
			}
			t.Cleanup(func() { verifyBodyGateHook = nil })
			for _, b := range []int64{0, 3 << 20, 64 << 20} {
				for _, w := range []string{"1", "8"} {
					rendezvous = w == "8" && b == 64<<20
					n, got := df87Bodies(t, s, rr, b, w)
					if n != wantN || df87Fmt(got) != df87Fmt(want) {
						t.Fatalf("budget %d workers %s: %d verified, want %d\n got %s\nwant %s", b, w, n, wantN, df87Fmt(got), df87Fmt(want))
					}
					// every body passes the gate; a small budget serializes them, the default keeps them parallel
					if gate == nil || gate.used != 0 || gate.peak < largest || gate.peak > max(b, largest) ||
						w == "8" && b == 64<<20 && gate.peak <= largest {
						t.Fatalf("budget %d workers %s: gate peak %d, largest body %d", b, w, gate.peak, largest)
					}
				}
			}
		})
	}
}

// TestDF88DeepChunkCheckScratchReads: the deep chunk check reads each record into its workers' reused
// buffers. With several chunks damaged (one at the start of a pack run, so the next read reuses the
// buffer a failed read used), it flags exactly the chunks an independent fresh read rejects, with 1 and 4
// workers, in every layout; a second check after the first agrees (no state survives in the buffers).
func TestDF88DeepChunkCheckScratchReads(t *testing.T) {
	g1CDCSpecific(t, "corruption")
	forEachLayout(t, func(t *testing.T) {
		s := df87Fixture(t)
		rr := df87Scan(t, s)
		if rr.tbl.len() < 6 {
			t.Fatalf("only %d chunks", rr.tbl.len())
		}
		for _, i := range []int{0, rr.tbl.len() / 2, rr.tbl.len() - 1} {
			corruptChunkAnyLayout(t, s, rr.tbl.keys[i])
		}
		want := map[int]bool{}
		for i := range rr.tbl.len() {
			if _, err := s.casRead(rr.tbl.keys[i]); err != nil {
				want[i] = true
			}
		}
		if len(want) != 3 {
			t.Fatalf("fresh reads reject %d chunks, want 3", len(want))
		}
		for _, w := range []string{"1", "4", "4"} {
			t.Setenv("ZEROS3_MAINT_WORKERS", w)
			bad, _ := s.checkChunksProven(rr.tbl, true)
			got := map[int]bool{}
			for _, f := range bad {
				got[int(f.idx)] = true
			}
			if !maps.Equal(got, want) {
				t.Fatalf("workers %s: flagged %v, fresh reads reject %v", w, got, want)
			}
		}
	})
}
