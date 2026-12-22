package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ---- DF84: bounded reuse of windowed sources, anchor indexes and envelopes ----------

func df84Key(i byte, kind byte) rgWinKey {
	return rgWinKey{sha: sha256.Sum256([]byte{i}), size: int64(i), kind: kind}
}

func df84Src(n int) func() ([]byte, *dwDcoreWIndex, error) {
	return func() ([]byte, *dwDcoreWIndex, error) { return make([]byte, n), nil, nil }
}

// checkUsed asserts the pool's count is the sum of its entries' costs and stays within budget once nothing is
// borrowed.
func df84CheckUsed(t *testing.T, p *rgWinPool, stage string) {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	var sum int64
	borrowed := false
	for _, e := range p.m {
		sum += e.cost
		borrowed = borrowed || e.refs > 0
	}
	if sum != p.used || p.used < 0 {
		t.Fatalf("%s: used %d, entries hold %d", stage, p.used, sum)
	}
	if !borrowed && p.used > p.budget {
		t.Fatalf("%s: %d bytes retained over a budget of %d", stage, p.used, p.budget)
	}
}

// TestDF84WinPool: admission under the budget, eviction of unborrowed entries only (least recently released,
// envelopes last), refusal of an optional entry that does not fit, admission of a single oversize entry, failed
// builds never served, cancellation of a waiter, envelopes taken once, and close.
func TestDF84WinPool(t *testing.T) {
	p := &rgWinPool{budget: 100, m: map[rgWinKey]*rgWinEnt{}}
	a, err := p.acquire(df84Key(1, 's'), 40, false, df84Src(40))
	mustOK(t, err)
	b, err := p.acquire(df84Key(2, 's'), 40, false, df84Src(40))
	mustOK(t, err)
	// both borrowed: an optional third does not fit and is not built
	if _, err := p.acquire(df84Key(3, 's'), 40, true, func() ([]byte, *dwDcoreWIndex, error) {
		t.Fatal("refused entry built")
		return nil, nil, nil
	}); err != errRGWinNoFit {
		t.Fatalf("optional over budget: %v", err)
	}
	// a required one is admitted beside the borrowed ones (the pair's floor) and dropped at release
	c, err := p.acquire(df84Key(4, 's'), 40, false, df84Src(40))
	mustOK(t, err)
	df84CheckUsed(t, p, "oversubscribed by borrowers")
	p.release(c)
	if p.m[df84Key(4, 's')] != nil {
		t.Fatal("entry over budget retained after release")
	}
	df84CheckUsed(t, p, "after release")
	p.release(a)
	p.release(b)
	if len(p.m) != 2 || p.used != 80 {
		t.Fatalf("released entries not retained: %d entries, %d bytes", len(p.m), p.used)
	}
	// a hit borrows the same bytes
	a2, err := p.acquire(df84Key(1, 's'), 40, true, df84Src(40))
	mustOK(t, err)
	if &a2.src[0] != &a.src[0] || p.st.SourceHits != 1 {
		t.Fatal("hit did not share the decoded bytes")
	}
	// admission evicts the least recently released unborrowed entry (2), never the borrowed one (1)
	d, err := p.acquire(df84Key(5, 's'), 50, false, df84Src(50))
	mustOK(t, err)
	if p.m[df84Key(1, 's')] == nil || p.m[df84Key(2, 's')] != nil || p.st.Evicted != 2 { // 4 at its release, then 2
		t.Fatalf("eviction order: %v", p.st)
	}
	df84CheckUsed(t, p, "after eviction")
	p.release(a2)
	p.release(d)
	df84CheckUsed(t, p, "all released")
	// envelopes are evicted after sources and indexes, and taken once
	p.keepPlan([32]byte{9}, make([]byte, 5), []int{5})
	if p.m[rgWinKey{sha: [32]byte{9}, kind: 'p'}] == nil {
		t.Fatal("envelope not kept")
	}
	e, err := p.acquire(df84Key(6, 's'), 50, false, df84Src(50))
	mustOK(t, err)
	if p.m[rgWinKey{sha: [32]byte{9}, kind: 'p'}] == nil {
		t.Fatal("envelope evicted before a content")
	}
	p.release(e)
	if blob, ends := p.takePlan([32]byte{9}); len(blob) != 5 || !slices.Equal(ends, []int{5}) {
		t.Fatal("envelope not returned")
	}
	if blob, _ := p.takePlan([32]byte{9}); blob != nil {
		t.Fatal("envelope returned twice")
	}
	df84CheckUsed(t, p, "envelopes")
	// an envelope displaces unborrowed indexes and contents (indexes first), never a borrowed one or another
	// envelope
	x, err := p.acquire(df84Key(10, 'x'), 30, false, df84Src(30))
	mustOK(t, err)
	p.release(x)
	s, err := p.acquire(df84Key(11, 's'), 30, false, df84Src(30))
	mustOK(t, err)
	p.release(s)
	p.keepPlan([32]byte{10}, make([]byte, 40), nil)
	p.keepPlan([32]byte{11}, make([]byte, 30), nil)
	if p.m[df84Key(10, 'x')] != nil || p.m[rgWinKey{sha: [32]byte{10}, kind: 'p'}] == nil || p.m[rgWinKey{sha: [32]byte{11}, kind: 'p'}] == nil {
		t.Fatalf("envelope admission order: %d entries", len(p.m))
	}
	held, err := p.acquire(df84Key(12, 's'), 30, false, df84Src(30))
	mustOK(t, err)
	p.keepPlan([32]byte{12}, make([]byte, 30), nil)
	if p.m[rgWinKey{sha: [32]byte{12}, kind: 'p'}] != nil || p.m[df84Key(12, 's')] == nil {
		t.Fatal("an envelope displaced a borrowed content or another envelope")
	}
	p.release(held)
	p.takePlan([32]byte{10})
	p.takePlan([32]byte{11})
	df84CheckUsed(t, p, "envelope admission")
	// a single entry larger than the whole budget is admitted alone (no deadlock) and not retained
	big, err := p.acquire(df84Key(7, 'x'), 500, false, df84Src(500))
	mustOK(t, err)
	p.release(big)
	if p.m[df84Key(7, 'x')] != nil {
		t.Fatal("oversize entry retained")
	}
	df84CheckUsed(t, p, "oversize")
	// a failed build is not served: the next acquirer builds again
	boom := errors.New("boom")
	if _, err := p.acquire(df84Key(8, 's'), 10, false, func() ([]byte, *dwDcoreWIndex, error) { return nil, nil, boom }); err != boom {
		t.Fatalf("failed build: %v", err)
	}
	if p.m[df84Key(8, 's')] != nil {
		t.Fatal("failed build kept")
	}
	f, err := p.acquire(df84Key(8, 's'), 10, false, df84Src(10))
	mustOK(t, err)
	p.release(f)
	df84CheckUsed(t, p, "after failure")
	// close drops everything unborrowed
	p.close()
	if len(p.m) != 0 || p.used != 0 {
		t.Fatalf("close kept %d entries, %d bytes", len(p.m), p.used)
	}
}

// TestDF84WinPoolConcurrent: concurrent acquirers of one absent key share one build (built outside the lock:
// other keys proceed meanwhile), waiters on a failed build all see the failure and none is served, and the count
// balances at the end.
func TestDF84WinPoolConcurrent(t *testing.T) {
	p := &rgWinPool{budget: 1 << 20, m: map[rgWinKey]*rgWinEnt{}}
	var builds atomic.Int32
	gate := make(chan struct{})
	build := func() ([]byte, *dwDcoreWIndex, error) {
		builds.Add(1)
		<-gate
		return make([]byte, 1000), nil, nil
	}
	var wg sync.WaitGroup
	got := make([]*rgWinEnt, 8)
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e, err := p.acquire(df84Key(1, 'x'), 1000, false, build)
			if err != nil {
				t.Error(err)
				return
			}
			got[i] = e
		}()
	}
	// another key builds while the first is in flight (no lock held across a build)
	other, err := p.acquire(df84Key(2, 's'), 10, false, df84Src(10))
	mustOK(t, err)
	p.release(other)
	refs := func(k rgWinKey) int {
		p.mu.Lock()
		defer p.mu.Unlock()
		if e := p.m[k]; e != nil {
			return e.refs
		}
		return 0
	}
	for refs(df84Key(1, 'x')) != 8 {
		time.Sleep(time.Millisecond)
	}
	// a later acquirer waits for the build too (no second build)
	done := make(chan *rgWinEnt)
	go func() {
		e, err := p.acquire(df84Key(1, 'x'), 1000, false, build)
		if err != nil {
			t.Error(err)
		}
		done <- e
	}()
	for refs(df84Key(1, 'x')) != 9 {
		time.Sleep(time.Millisecond)
	}
	close(gate)
	wg.Wait()
	got = append(got, <-done)
	if builds.Load() != 1 {
		t.Fatalf("%d builds of one key", builds.Load())
	}
	for _, e := range got {
		if e != got[0] {
			t.Fatal("acquirers got different entries")
		}
		p.release(e)
	}
	if e := p.m[df84Key(1, 'x')]; e == nil || e.refs != 0 {
		t.Fatal("borrows did not balance")
	}
	df84CheckUsed(t, p, "concurrent")

	// a failed build: every waiter fails, nothing is cached, and a later acquirer builds anew
	gate2 := make(chan struct{})
	var fails atomic.Int32
	fail := func() ([]byte, *dwDcoreWIndex, error) {
		<-gate2
		return nil, nil, errors.New("damaged")
	}
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := p.acquire(df84Key(3, 's'), 100, false, fail); err != nil {
				fails.Add(1)
			}
		}()
	}
	for refs(df84Key(3, 's')) != 4 {
		time.Sleep(time.Millisecond)
	}
	close(gate2)
	wg.Wait()
	if fails.Load() != 4 || p.m[df84Key(3, 's')] != nil {
		t.Fatalf("failed build: %d failures, cached=%v", fails.Load(), p.m[df84Key(3, 's')] != nil)
	}
	df84CheckUsed(t, p, "failed build")
}

// df84History is a related history of four ~3 MiB versions (each edits the previous: relocations, scattered
// byte changes, an insertion) plus an unrelated control. Sizes are not multiples of the window, so every
// target ends in a short window.
func df84History(t *testing.T) (*authLab, map[string][]byte) {
	t.Helper()
	old := [3]int64{authWindowMin, authWindowSize, authSegmentSize}
	t.Cleanup(func() { authWindowMin, authWindowSize, authSegmentSize = old[0], old[1], old[2] })
	authWindowMin, authWindowSize, authSegmentSize = 1<<20, 256<<10, 32<<10
	v0, v1 := df25Reloc(8401, 3<<20+4097)
	r := rand.New(rand.NewPCG(84, 1))
	v2 := slices.Clone(v1)
	for i := 7000; i < len(v2); i += 30011 + r.IntN(5000) {
		v2[i] ^= byte(1 + r.IntN(255))
	}
	v3 := slices.Concat(v2[:len(v2)/3], genRandomBytes(85, 70_001), v2[len(v2)/3:])
	l := newAuthLab(t)
	want := map[string][]byte{"v0": v0, "v1": v1, "v2": v2, "v3": v3, "x": genRandomBytes(86, 1_500_003)}
	for _, k := range []string{"v0", "v1", "v2", "v3", "x"} {
		l.put(k, want[k])
	}
	return l, want
}

// df84Records is the store's authority records, marshalled and sorted.
func df84Records(t *testing.T, s *Store) [][]byte {
	t.Helper()
	files, err := s.authFiles()
	mustOK(t, err)
	var all [][]byte
	for _, f := range files {
		r, err := s.authLoad(f)
		mustOK(t, err)
		if r == nil {
			continue
		}
		b, err := r.marshal()
		mustOK(t, err)
		all = append(all, b)
	}
	slices.SortFunc(all, bytes.Compare)
	return all
}

// TestDF84WindowedReuseExact: the windowed pool changes no output. The same history optimized with no
// pool budget and every source streamed (the pre-DF84 reads, nothing reused), with the default budget (decoded
// sources, indexes and envelopes reused), and with one and four encoder workers writes byte-identical authority
// records; each store reads back exactly and verifies deep; the pool counts balance, and reuse happened.
// Bases that may be streamed (above rgMemSource) use the dense index, others the stepped one (DF128), so each index
// has its own reference: the dense one is asked for with a slack the stepped index does not serve.
func TestDF84WindowedReuseExact(t *testing.T) {
	type run struct {
		name    string
		budget  int64
		mem     int64
		workers int
		dense   bool
	}
	refs := map[bool][][]byte{}
	for _, c := range []run{
		{"streamed-nopool", 0, 0, 2, true},
		{"dense", 384 << 20, xdMaxObject, 2, true},
		{"dense-w1", 384 << 20, xdMaxObject, 1, true},
		{"dense-small", 12 << 20, xdMaxObject, 4, true},
		{"nopool", 0, xdMaxObject, 2, false},
		{"default", 384 << 20, xdMaxObject, 2, false},
		{"default-w1", 384 << 20, xdMaxObject, 1, false},
		{"small", 12 << 20, xdMaxObject, 4, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			ob, om := rgWinBudget, rgMemSource
			t.Cleanup(func() { rgWinBudget, rgMemSource = ob, om })
			rgWinBudget, rgMemSource = c.budget, c.mem
			l, _ := df84History(t)
			pol := defaultServeOptimizePolicy()
			pol.Workers = c.workers
			if c.dense {
				pol.Locality = []int{24}
			}
			if step := (&rgGraph{pol: pol.norm()}).wparams(3 << 20).Anchor.Step; (step == 0) != c.dense {
				t.Fatalf("index step %d", step)
			}
			rep := l.optimize(pol)
			if rep.Failed != 0 || rep.Applied == 0 {
				t.Fatalf("optimize: %+v", rep)
			}
			st := rep.Windowed
			if st == nil {
				t.Fatal("no windowed report")
			}
			t.Logf("%s: applied=%d windowed=%+v", c.name, rep.Applied, *st)
			switch {
			case c.mem == 0 && (st.Streamed == 0 || st.SourceDecodes != 0):
				t.Fatalf("sources not streamed: %+v", *st)
			case c.budget == 0 && (st.SourceHits+st.IndexHits+st.PlanHits != 0 || st.PlansKept != 0):
				t.Fatalf("reuse without a budget: %+v", *st)
			case c.budget >= 384<<20 && (st.IndexHits == 0 || st.SourceHits == 0 || st.PlanHits == 0):
				t.Fatalf("no reuse: %+v", *st)
			}
			if st.PeakBytes > max(c.budget, 3*(3<<20+80_000)+(64<<20)) {
				t.Fatalf("peak %d over the budget and a pair's floor", st.PeakBytes)
			}
			l.exact(c.name)
			l.verifyOK(c.name)
			recs := df84Records(t, l.s)
			if ref := refs[c.dense]; ref == nil {
				refs[c.dense] = recs
			} else if !slices.EqualFunc(ref, recs, bytes.Equal) {
				t.Fatalf("%s: authority records differ from the unpooled pass", c.name)
			}
			// the pass's pool died with its graph: a warm pass starts empty and reads back exactly
			rep2 := l.optimize(pol)
			if rep2.Failed != 0 {
				t.Fatalf("reoptimize: %+v", rep2)
			}
			l.exact(c.name + " reoptimized")
		})
	}
}

// TestDF84FrameSumsMemo: encoding one target against several bases and localities with the shared frame-digest
// memo produces the same envelopes as encoding each without it, and a memo filled at another framing is not
// used.
func TestDF84FrameSumsMemo(t *testing.T) {
	old := [3]int64{authWindowMin, authWindowSize, authSegmentSize}
	t.Cleanup(func() { authWindowMin, authWindowSize, authSegmentSize = old[0], old[1], old[2] })
	authWindowMin, authWindowSize, authSegmentSize = 1<<20, 256<<10, 32<<10
	base0, tgt := df25Reloc(8402, 2<<20+333)
	base1 := slices.Clone(tgt)
	for i := 100; i < len(base1); i += 50_000 {
		base1[i]++
	}
	g := &rgGraph{pol: defaultServeOptimizePolicy().norm()}
	enc := func(base []byte, idx *dwDcoreWIndex, wp dwDcoreWParams, s *dwDcoreWSums) []byte {
		t.Helper()
		var w bytes.Buffer
		wp.Sums = s
		_, err := dwDcoreWEncode(&w, dwDcore_mem(tgt), int64(len(tgt)), dwDcore_mem(base), int64(len(base)), idx, wp)
		mustOK(t, err)
		return w.Bytes()
	}
	sums := &dwDcoreWSums{}
	for _, base := range [][]byte{base0, base1} {
		wp := g.wparams(int64(len(base)))
		bsha := sha256.Sum256(base)
		idx, err := dwDcoreBuildWIndex(dwDcore_mem(base), int64(len(base)), wp.Anchor, wp.Workers, &bsha)
		mustOK(t, err)
		for _, loc := range []int{0, 32, 256} {
			wp.Locality = loc
			if a, b := enc(base, idx, wp, sums), enc(base, idx, wp, nil); !bytes.Equal(a, b) {
				t.Fatalf("loc %d: memoized frame digests changed the envelope", loc)
			}
		}
	}
	if !sums.done {
		t.Fatal("memo not filled")
	}
	full := *sums
	// a memo filled at one window is not used at another
	wp := g.wparams(int64(len(base0)))
	bsha := sha256.Sum256(base0)
	idx, err := dwDcoreBuildWIndex(dwDcore_mem(base0), int64(len(base0)), wp.Anchor, wp.Workers, &bsha)
	mustOK(t, err)
	wp.Window /= 2
	if a, b := enc(base0, idx, wp, sums), enc(base0, idx, wp, nil); !bytes.Equal(a, b) {
		t.Fatal("a memo of another framing was used")
	}
	// the memo is trusted for its target (windowedOpts keeps one per target): a wrong digest in it reaches the
	// envelope, whose frame check (and the apply's independent proof) then rejects it
	forged := full
	forged.frame = slices.Clone(full.frame)
	forged.frame[0][0] ^= 1
	wp.Window *= 2
	var w bytes.Buffer
	wp.Sums = &forged
	_, err = dwDcoreWEncode(&w, dwDcore_mem(tgt), int64(len(tgt)), dwDcore_mem(base0), int64(len(base0)), idx, wp)
	mustOK(t, err)
	rec, err := dwDcoreOpenWRecord(bytes.NewReader(w.Bytes()), int64(w.Len()))
	mustOK(t, err)
	if _, err := rec.Decode(io.Discard, bytes.NewReader(base0), wp); !errors.Is(err, dwDcoreErrWindowAuth) {
		t.Fatalf("an envelope with a wrong frame digest decoded: %v", err)
	}
}

// TestDF84RetainedEnvelopeChecked: apply uses a retained windowed envelope only when its digest is the planned
// option's; a damaged one is dropped and the option re-encoded from verified bytes, giving the same pieces.
func TestDF84RetainedEnvelopeChecked(t *testing.T) {
	l, _ := df84History(t)
	pol := defaultServeOptimizePolicy()
	pol.noPlanCache = true // a cached option carries no envelope (apply re-encodes it)
	pick := func(g *rgGraph) (*rgNode, *rgOpt) {
		for _, nd := range g.nodes {
			for _, o := range nd.opts {
				if o.win && g.wpool.m[rgWinKey{sha: o.sum, kind: 'p'}] != nil {
					return nd, o
				}
			}
		}
		t.Fatalf("no retained windowed envelope: %+v", g.wpool.report())
		return nil, nil
	}
	ctx := context.Background()
	g1 := b6Graph(t, l, pol)
	defer g1.close()
	nd, o := pick(g1)
	var rep OptimizeReport
	want, err := g1.encodeFor(ctx, nd, o, &rep)
	mustOK(t, err)
	if g1.wpool.st.PlanHits != 1 {
		t.Fatalf("retained envelope not used: %+v", g1.wpool.st)
	}

	g2 := b6Graph(t, l, pol)
	defer g2.close()
	nd, o = pick(g2)
	g2.wpool.m[rgWinKey{sha: o.sum, kind: 'p'}].src[7] ^= 0x40
	got, err := g2.encodeFor(ctx, nd, o, &rep)
	mustOK(t, err)
	if g2.wpool.st.PlanHits != 0 || g2.wpool.m[rgWinKey{sha: o.sum, kind: 'p'}] != nil {
		t.Fatalf("damaged envelope used or kept: %+v", g2.wpool.st)
	}
	if !slices.Equal(want, got) {
		t.Fatal("re-encoded pieces differ from the retained envelope's")
	}
	df84CheckUsed(t, g2.wpool, "after apply")
}
