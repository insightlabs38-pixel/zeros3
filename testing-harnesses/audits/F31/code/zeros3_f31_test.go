package main

// F31 research prototypes: lifecycle, barrier and accounting tests for the
// background CPU governor (bgGov) and the shared byte ledger (memGov).

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"math/rand/v2"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func f31GovManual(t *testing.T, capN int32) {
	t.Helper()
	g := &bgGov
	if g.on.Load() {
		t.Fatal("governor already on")
	}
	g.gen.Add(1) // retire any controller
	g.capN.Store(capN)
	g.inflight.Store(0)
	g.paused.Store(false)
	g.on.Store(true)
	t.Cleanup(func() { g.on.Store(false); g.gen.Add(1); g.inflight.Store(0); g.paused.Store(false) })
}

func TestF31GovOffIsNoop(t *testing.T) {
	if bgGov.on.Load() {
		t.Skip("on")
	}
	rel := bgAdmit(bgClassMaint)
	rel()
	if bgGov.inflight.Load() != 0 || bgGov.Admits[bgClassMaint].Load() != 0 {
		t.Fatal("off governor counted")
	}
}

// A second quantum waits for the first token's release (barrier), never beyond the bound.
func TestF31GovBarrierAndBound(t *testing.T) {
	f31GovManual(t, 1)
	defer func(w time.Duration) { bgGovMaxWait = w }(bgGovMaxWait)
	bgGovMaxWait = 2 * time.Second
	rel1 := bgAdmit(bgClassMaint)
	got := make(chan time.Time, 1)
	go func() {
		rel2 := bgAdmit(bgClassVerify)
		got <- time.Now()
		rel2()
	}()
	select {
	case <-got:
		t.Fatal("second quantum admitted over the cap")
	case <-time.After(100 * time.Millisecond):
	}
	t0 := time.Now()
	rel1()
	select {
	case at := <-got:
		if d := at.Sub(t0); d > 50*time.Millisecond {
			t.Fatalf("release woke the waiter after %v", d)
		}
	case <-time.After(time.Second):
		t.Fatal("waiter not released")
	}
	// bounded wait: a holder that never releases cannot starve another class past the bound
	bgGovMaxWait = 80 * time.Millisecond
	hold := bgAdmit(bgClassMaint)
	t1 := time.Now()
	rel3 := bgAdmit(bgClassOpt)
	if d := time.Since(t1); d < 70*time.Millisecond || d > 400*time.Millisecond {
		t.Fatalf("bounded wait %v", d)
	}
	if bgGov.Forced[bgClassOpt].Load() == 0 {
		t.Fatal("forced admission not counted")
	}
	// nesting on one goroutine is deadlock-free (forced after the bound)
	rel4 := bgAdmit(bgClassMaint)
	rel4()
	rel3()
	hold()
	if n := bgGov.inflight.Load(); n != 0 {
		t.Fatalf("inflight %d after all releases", n)
	}
}

// Pausing holds new quanta; unpausing releases them; the cap is never exceeded except by forced admissions.
func TestF31GovStressAccounting(t *testing.T) {
	f31GovManual(t, 2)
	defer func(w time.Duration) { bgGovMaxWait = w }(bgGovMaxWait)
	bgGovMaxWait = 20 * time.Millisecond
	var maxSeen, over atomic.Int64
	var cur atomic.Int64
	stop := make(chan struct{})
	go func() { // a hostile controller: random caps and pauses
		r := rand.New(rand.NewPCG(1, 2))
		for {
			select {
			case <-stop:
				return
			default:
			}
			bgGov.capN.Store(int32(1 + r.IntN(4)))
			bgGov.paused.Store(r.IntN(5) == 0)
			bgGov.wakeAll()
			time.Sleep(time.Millisecond)
		}
	}()
	var wg sync.WaitGroup
	forced0 := int64(0)
	for c := 0; c < bgClasses; c++ {
		forced0 += bgGov.Forced[c].Load()
	}
	for w := 0; w < 32; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 300; i++ {
				rel := bgAdmit(w % bgClasses)
				n := cur.Add(1)
				if n > maxSeen.Load() {
					maxSeen.Store(n)
				}
				if n > 4 {
					over.Add(1)
				}
				time.Sleep(time.Duration(i%3) * 10 * time.Microsecond)
				cur.Add(-1)
				rel()
			}
		}(w)
	}
	wg.Wait()
	close(stop)
	forced := int64(0)
	for c := 0; c < bgClasses; c++ {
		forced += bgGov.Forced[c].Load()
	}
	if n := bgGov.inflight.Load(); n != 0 {
		t.Fatalf("inflight %d at rest", n)
	}
	if over.Load() > 0 && forced == forced0 {
		t.Fatalf("%d quanta above the largest cap with no forced admission", over.Load())
	}
	t.Logf("max concurrent %d, forced %d, over-cap observations %d", maxSeen.Load(), forced-forced0, over.Load())
}

// The controller halves under pressure, reserves a CPU for requests, and returns to the quota when quiet.
func TestF31GovControllerLifecycle(t *testing.T) {
	if bgGov.on.Load() {
		t.Skip("on")
	}
	defer func(a, b, c time.Duration) { bgGovTick, bgGovQuiet, bgGovTarget = a, b, c }(bgGovTick, bgGovQuiet, bgGovTarget)
	bgGovTick, bgGovQuiet = 10*time.Millisecond, 60*time.Millisecond
	bgGovTarget = 0 // every window with any scheduling counts as pressure
	s := newTestStore(t)
	enableBGGov(s)
	full := int32(max(1, int(bgGovEffCPU()+0.999)))
	if bgGov.capN.Load() != full {
		t.Fatalf("initial cap %d want %d", bgGov.capN.Load(), full)
	}
	stop := make(chan struct{})
	go func() { // requests in flight and goroutine churn so the scheduler reports latency
		for {
			select {
			case <-stop:
				return
			default:
			}
			s.fg.enter()
			var wg sync.WaitGroup
			for i := 0; i < 8; i++ {
				wg.Add(1)
				go func() { defer wg.Done(); time.Sleep(50 * time.Microsecond) }()
			}
			wg.Wait()
			s.fg.exit()
		}
	}()
	time.Sleep(300 * time.Millisecond)
	busy := bgGov.capN.Load()
	ceil := int32(max(1, int(bgGovEffCPU())-1))
	if busy > ceil {
		t.Fatalf("cap %d above the request-reserving ceiling %d", busy, ceil)
	}
	close(stop)
	time.Sleep(200 * time.Millisecond)
	if q := bgGov.capN.Load(); q != full {
		t.Fatalf("quiet cap %d want %d", q, full)
	}
	s.Close()
	if bgGov.on.Load() {
		t.Fatal("closing the last store left the governor on")
	}
	if bgGov.TickNs.Load()/max(1, bgGov.Ticks.Load()) > int64(2*time.Millisecond) {
		t.Fatalf("controller tick costs %v", time.Duration(bgGov.TickNs.Load()/bgGov.Ticks.Load()))
	}
	t.Logf("busy cap %d, ticks %d, mean tick %v, decs %d", busy, bgGov.Ticks.Load(), time.Duration(bgGov.TickNs.Load()/max(1, bgGov.Ticks.Load())), bgGov.Decs.Load())
}

func f31Key(i int) [32]byte { return sha256.Sum256([]byte(fmt.Sprint("k", i))) }

// Capacity evictions leave ghosts; a miss on a ghost is counted once; shrink honours the cap.
func TestF31GhostAndShrink(t *testing.T) {
	var sh clockShard[[]byte]
	sh.init(10 * 100)
	sh.ghost = newMemGhost()
	for i := 0; i < 30; i++ {
		sh.insertLocked(f31Key(i), nil, 100, sh.gen)
	}
	if sh.bytes > sh.cap {
		t.Fatalf("bytes %d over cap %d", sh.bytes, sh.cap)
	}
	if sh.ghost.bytes != 2000 {
		t.Fatalf("ghost bytes %d want 2000", sh.ghost.bytes)
	}
	sh.ghost.probe(f31Key(0))
	sh.ghost.probe(f31Key(0))
	if h := sh.ghost.hits.Load(); h != 1 {
		t.Fatalf("ghost hits %d want 1", h)
	}
	sh.cap = 300
	n, freed := sh.shrinkLocked()
	if sh.bytes > 300 || n != 7 || freed != 700 {
		t.Fatalf("shrink: bytes %d n %d freed %d", sh.bytes, n, freed)
	}
}

// The ledger re-grants a live store's caches and a windowed pool, revokes eagerly, refuses no-fit bytes
// as demand, and detaches without leaving caps, ghosts or pools behind.
func TestF31MemGovLifecycle(t *testing.T) {
	if memGov.on.Load() {
		t.Skip("on")
	}
	defer func(d time.Duration) { memGovTick = d }(memGovTick)
	memGovTick = 10 * time.Millisecond
	s := newTestStore(t)
	if s.ccache == nil || s.mcache == nil {
		t.Skip("caches off")
	}
	// fill the chunk cache through its admission door (two sightings each)
	for i := 0; i < 2000; i++ {
		k := f31Key(i)
		data := bytes.Repeat([]byte{byte(i)}, 32<<10)
		s.ccache.offer(&k, data, s.ccache.epoch.Load())
		s.ccache.offer(&k, data, s.ccache.epoch.Load())
	}
	before := s.ccache.stats().Bytes
	enableMemGov(s, 1)
	g := &rgGraph{s: s}
	p := g.winPool()
	time.Sleep(60 * time.Millisecond)
	if _, ok := memGov.pools[p]; !ok {
		t.Fatal("pool not registered")
	}
	// a large no-fit request becomes demand: the caches give way and the pool's grant grows
	big := memGov.Total.Load()
	_, err := p.acquire(rgWinKey{size: 1, kind: 's'}, big, true, func() ([]byte, *dwDcoreWIndex, error) { return make([]byte, 1), nil, nil })
	if err != errRGWinNoFit {
		t.Fatalf("want no-fit, got %v", err)
	}
	time.Sleep(80 * time.Millisecond)
	if gw := memGov.Grant[memRGWin].Load(); gw <= memGovWinBudget()/2 {
		t.Fatalf("windowed grant %d did not grow after refused demand", gw)
	}
	after := s.ccache.stats().Bytes
	if after > memGov.Grant[memChunk].Load()+int64(chunkCacheShards)*(32<<10+128) {
		t.Fatalf("chunk cache %d above its grant %d", after, memGov.Grant[memChunk].Load())
	}
	if memGov.Revoked.Load() == 0 && after >= before {
		t.Fatalf("no revocation: before %d after %d", before, after)
	}
	// a fitting build is counted while borrowed, then retained, never twice
	e, err := p.acquire(rgWinKey{size: 2, kind: 's'}, 1<<20, true, func() ([]byte, *dwDcoreWIndex, error) { return make([]byte, 1<<20), nil, nil })
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(40 * time.Millisecond)
	if memGov.Borrowed.Load() != 1<<20 || memGov.Used[memRGWin].Load() != 1<<20 {
		t.Fatalf("borrowed %d used %d", memGov.Borrowed.Load(), memGov.Used[memRGWin].Load())
	}
	p.release(e)
	time.Sleep(40 * time.Millisecond)
	if memGov.Borrowed.Load() != 0 || memGov.Retained.Load()+memGov.Used[memRGWin].Load() == 0 {
		t.Fatalf("after release: borrowed %d retained %d", memGov.Borrowed.Load(), memGov.Retained.Load())
	}
	g.close()
	if _, ok := memGov.pools[p]; ok {
		t.Fatal("closed pool still registered")
	}
	s.Close()
	if memGov.on.Load() {
		t.Fatal("ledger still on after the last store closed")
	}
	for i := range s.ccache.shards {
		if sh := &s.ccache.shards[i]; sh.ghost != nil || sh.cap != s.ccache.budget/chunkCacheShards {
			t.Fatal("chunk cache shard not restored")
		}
	}
	t.Logf("ticks %d mean %v revoked %d MiB", memGov.Ticks.Load(), time.Duration(memGov.TickNs.Load()/max(1, memGov.Ticks.Load())), memGov.Revoked.Load()>>20)
}

// A planning cache joins the ledger, is shrunk to its grant under pressure, keeps a floor, and gets its
// incumbent budget back when the ledger stops.
func TestF31MemGovPlanCache(t *testing.T) {
	if memGov.on.Load() {
		t.Skip("on")
	}
	defer func(d time.Duration) { memGovTick = d }(memGovTick)
	memGovTick = 10 * time.Millisecond
	s := newTestStore(t)
	enableMemGov(s, 2)
	c := newAuthWinCache(128 << 20)
	memGov.addPlan(c)
	for i := 0; i < 100; i++ {
		c.load(authWinKey{sha: f31Key(i), off: -1}, func() ([]byte, error) { return make([]byte, 1<<20), nil })
	}
	if c.used != 100<<20 {
		t.Fatalf("used %d", c.used)
	}
	// force pressure: a GOMEMLIMIT below the current footprint
	old := debug.SetMemoryLimit(1 << 20)
	defer debug.SetMemoryLimit(old)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		c.mu.Lock()
		u, b := c.used, c.budget
		c.mu.Unlock()
		if b <= rgPlanSrcCacheMin && u <= b {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	c.mu.Lock()
	u, b := c.used, c.budget
	c.mu.Unlock()
	if b > rgPlanSrcCacheMin || u > b || b < rgPlanSrcCacheMin/2 {
		t.Fatalf("under pressure: budget %d used %d", b, u)
	}
	if memGov.PressureTicks.Load() == 0 {
		t.Fatal("no pressure ticks")
	}
	debug.SetMemoryLimit(old)
	memGov.dropStore(s)
	if c.budget != 128<<20 {
		t.Fatalf("budget %d not restored", c.budget)
	}
	t.Logf("pressure ticks %d, shrunk to %d MiB", memGov.PressureTicks.Load(), b>>20)
}

// Post-hoc mode 3: the cache grants never exceed the incumbent caps (no lending), even when ghosts
// show one cache would benefit, and an unpressured store keeps its incumbent caps.
func TestF31MemGovMode3NoLending(t *testing.T) {
	if memGov.on.Load() {
		t.Skip("on")
	}
	defer func(d time.Duration) { memGovTick = d }(memGovTick)
	memGovTick = 10 * time.Millisecond
	old := debug.SetMemoryLimit(math.MaxInt64)
	defer debug.SetMemoryLimit(old)
	s := newTestStore(t)
	if s.ccache == nil || s.mcache == nil {
		t.Skip("caches off")
	}
	enableMemGov(s, 3)
	cb, mb := s.ccache.budget, s.mcache.budget
	// overfill the chunk cache, then re-probe evicted keys so its ghosts report a high marginal benefit
	for r := 0; r < 3; r++ {
		for i := 0; i < 3000; i++ {
			k := f31Key(i)
			data := bytes.Repeat([]byte{byte(i)}, 32<<10)
			s.ccache.offer(&k, data, s.ccache.epoch.Load())
			s.ccache.offer(&k, data, s.ccache.epoch.Load())
			s.ccache.get(&k)
		}
		time.Sleep(120 * time.Millisecond)
	}
	var maxC, maxM int64
	for i := 0; i < 30; i++ {
		maxC = max(maxC, memGov.Grant[memChunk].Load())
		maxM = max(maxM, memGov.Grant[memManifest].Load())
		time.Sleep(10 * time.Millisecond)
	}
	if maxC > cb || maxM > mb {
		t.Fatalf("lent: chunk grant %d > %d or manifest grant %d > %d", maxC, cb, maxM, mb)
	}
	if maxC < cb*9/10 {
		t.Fatalf("unpressured chunk grant %d fell below incumbent %d", maxC, cb)
	}
	for i := range s.ccache.shards {
		sh := &s.ccache.shards[i]
		sh.mu.RLock()
		over := sh.bytes > cb/chunkCacheShards+(32<<10+128)
		sh.mu.RUnlock()
		if over {
			t.Fatalf("shard %d over the incumbent cap", i)
		}
	}
	memGov.dropStore(s)
	s.Close()
	if memGov.on.Load() {
		t.Fatal("still on")
	}
	t.Logf("chunk grant max %d MiB (incumbent %d), ghost hits %d", maxC>>20, cb>>20, memGov.GhostHits[memChunk].Load())
}
