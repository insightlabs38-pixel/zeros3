package main

// DF24: the content-addressed plan cache. A pass that reuses cached analysis must build exactly the
// graph a pass without the cache builds, recompute only what a change affects, treat every damaged
// entry as a miss, and never let a cached option publish without the ordinary re-encode and proof.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// df24Lab is a small multi-family store: an edited text history, a history with a moved fragment and
// an appended tail, two keys sharing one section, and incompressible controls.
func df24Lab(t *testing.T) *authLab {
	l := newAuthLab(t)
	v := b5Text(241, 300<<10)
	for i := range 4 {
		l.put("doc", v)
		v = b5Mutate(v, uint64(2400+i), 12)
	}
	w := b5Text(242, 200<<10)
	l.put("moved", w)
	l.put("moved", append(append(slices.Clone(w[100<<10:]), w[:100<<10]...), b5Text(243, 20<<10)...))
	shared := b5Text(244, 160<<10)
	l.put("left", append(slices.Clone(shared), b5Text(245, 30<<10)...))
	l.put("right", append(b5Text(246, 30<<10), shared...))
	rnd := rand.New(rand.NewPCG(24, 24))
	for i := range 2 {
		b := make([]byte, 90<<10)
		for k := range b {
			b[k] = byte(rnd.Uint32())
		}
		l.put(fmt.Sprintf("rand%d", i), b)
	}
	l.reclaim()
	return l
}

func df24Policy(p OptimizePolicy) OptimizePolicy {
	p = b6Policy(p)
	p.MaxBases = 3
	return p
}

// df24Graph builds and generates the graph a pass would search.
func df24Graph(t *testing.T, s *Store, p OptimizePolicy) *rgGraph {
	t.Helper()
	g, err := s.rgBuild(context.Background(), df24Policy(p).norm())
	if err != nil {
		t.Fatal(err)
	}
	if err := g.generate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return g
}

// df24Sig is a canonical digest of every node's options: what the solver sees, by content identity.
func df24Sig(g *rgGraph) [32]byte {
	h := sha256.New()
	nodes := slices.Clone(g.nodes)
	slices.SortFunc(nodes, func(a, b *rgNode) int { return bytes.Compare(a.sha[:], b.sha[:]) })
	shas := func(vs []int32) (out []string) {
		for _, v := range vs {
			out = append(out, fmt.Sprintf("%x", g.nodes[v].sha[:8]))
		}
		return
	}
	comp := func(ids []int32) (out []string) {
		for _, id := range ids {
			out = append(out, fmt.Sprintf("%x/%d/%d/%v", g.csha[id][:8], g.clen[id], g.cphys[id], g.craw[id]))
		}
		return
	}
	for _, nd := range nodes {
		fmt.Fprintf(h, "node %x %d cur=%d sk=%v\n", nd.sha[:8], nd.size, nd.curOpt, nd.sk)
		for _, o := range nd.opts {
			copies := make([]rgCopy, o.copyCount())
			for i := range copies {
				copies[i] = o.copyAt(i)
			}
			fmt.Fprintf(h, " %d %s %x b=%v e=%v loc=%d win=%v union=%v sparse=%v depth=%d meta=%d write=%d chunky=%v\n  p=%v\n  c=%v\n  h=%v\n  u=%v\n  cp=%v\n  d=%v %v\n",
				o.kind, o.label, o.sum[:8], shas(o.bases), shas(o.enc), o.loc, o.win, o.union, o.sparse, o.depth, o.meta, o.write, o.chunky,
				comp(o.pieces), comp(o.comps), comp(o.hdr), o.units, copies, o.dicts, o.dictN)
		}
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func df24Optimize(t *testing.T, l *authLab, p OptimizePolicy) OptimizeReport {
	t.Helper()
	rep, err := l.s.AuthorityOptimize(context.Background(), df24Policy(p))
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func df24NoCache(p OptimizePolicy) OptimizePolicy {
	p.noPlanCache = true
	return p
}

// TestDF24PlanCacheExact: the cold pass (filling the cache) and the warm pass (reusing it) build the
// graph a pass without the cache builds, for several generation policies; the warm pass encodes and
// verifies nothing and reads no content. After a transition (kept delta records) the same holds.
func TestDF24PlanCacheExact(t *testing.T) {
	l := df24Lab(t)
	for _, p := range []OptimizePolicy{
		{},
		{Discovery: "sketch"},
		{SparseFiles: true, Locality: []int{0, 32}},
		{AuthPolicy: AuthPolicy{Order: "newest"}},
	} {
		want := df24Sig(df24Graph(t, l.s, df24NoCache(p)))
		cold := df24Graph(t, l.s, p)
		if df24Sig(cold) != want {
			t.Fatalf("%+v: cold pass differs from the uncached graph", p)
		}
		if cold.pc.st.Written == 0 || cold.encs == 0 {
			t.Fatalf("%+v: cold pass wrote %d entries, encoded %d", p, cold.pc.st.Written, cold.encs)
		}
		warm := df24Graph(t, l.s, p)
		if df24Sig(warm) != want {
			t.Fatalf("%+v: warm pass differs from the uncached graph", p)
		}
		st := warm.pc.st
		if p.Discovery == "sketch" { // its multi-base refinement needs every single's index: not cached
			if st.FeatureMisses != 0 || st.Corrupt != 0 {
				t.Fatalf("sketch warm pass: %+v", st)
			}
			continue
		}
		if warm.encs != 0 || st.FeatureMisses != 0 || st.OptionMisses != 0 || st.EstimateMisses != 0 || st.Corrupt != 0 || st.OptionHits == 0 {
			t.Fatalf("%+v: warm pass encoded %d: %+v", p, warm.encs, st)
		}
	}
	rep := df24Optimize(t, l, OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}})
	if rep.Applied == 0 || rep.Failed != 0 || rep.Reuse == nil || rep.Reuse.OptionHits == 0 {
		t.Fatalf("apply: %+v reuse %+v", rep.Changes, rep.Reuse)
	}
	l.exact("applied")
	l.reclaim()
	want := df24Sig(df24Graph(t, l.s, df24NoCache(OptimizePolicy{})))
	df24Graph(t, l.s, OptimizePolicy{}) // fills the kept records' layouts
	warm := df24Graph(t, l.s, OptimizePolicy{})
	if df24Sig(warm) != want || warm.pc.st.LayoutHits == 0 || warm.pc.st.LayoutMisses != 0 || warm.encs != 0 {
		t.Fatalf("after apply: equal=%v %+v encs %d", df24Sig(warm) == want, warm.pc.st, warm.encs)
	}
	l.verifyOK("applied")
}

// TestDF24PlanCacheApplyEquivalent: optimizing with a warm cache publishes exactly the records an
// uncached optimization of an identical store publishes.
func TestDF24PlanCacheApplyEquivalent(t *testing.T) {
	a, b := df24Lab(t), df24Lab(t)
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}}
	ra := df24Optimize(t, a, df24NoCache(pol))
	df24Optimize(t, b, OptimizePolicy{}) // dry run: fills the cache
	rb := df24Optimize(t, b, pol)
	if rb.Encodes != 0 || rb.Reuse.OptionMisses != 0 {
		t.Fatalf("warm apply encoded %d: %+v", rb.Encodes, rb.Reuse)
	}
	if ra.Applied == 0 || ra.Applied != rb.Applied || ra.Planned.Bytes != rb.Planned.Bytes || len(ra.Changes) != len(rb.Changes) {
		t.Fatalf("uncached %d %d, cached %d %d", ra.Applied, ra.Planned.Bytes, rb.Applied, rb.Planned.Bytes)
	}
	for i := range ra.Changes {
		if x, y := ra.Changes[i], rb.Changes[i]; x.SHA != y.SHA || x.To != y.To || !slices.Equal(x.Bases, y.Bases) || x.Status != y.Status {
			t.Fatalf("change %d: %+v vs %+v", i, x, y)
		}
	}
	fa, err := a.s.authFiles()
	mustOK(t, err)
	fb, err := b.s.authFiles()
	mustOK(t, err)
	if len(fa) != len(fb) {
		t.Fatalf("records %d vs %d", len(fa), len(fb))
	}
	for _, sha := range fa {
		x, err := a.s.authLoad(sha)
		mustOK(t, err)
		y, err := b.s.authLoad(sha)
		mustOK(t, err)
		xb, _ := x.marshal()
		yb, _ := y.marshal()
		if !bytes.Equal(xb, yb) {
			t.Fatalf("record %x differs", sha[:6])
		}
	}
	b.exact("cached apply")
	b.verifyOK("cached apply")
}

// TestDF24PlanCacheIncremental: a new version, an overwrite and a deletion recompute only the
// analysis whose inputs changed, and the graph still equals the uncached one.
func TestDF24PlanCacheIncremental(t *testing.T) {
	l := df24Lab(t)
	df24Graph(t, l.s, OptimizePolicy{})
	full := df24Graph(t, l.s, df24NoCache(OptimizePolicy{}))
	check := func(stage string, maxFeat int) *rgGraph {
		t.Helper()
		want := df24Sig(df24Graph(t, l.s, df24NoCache(OptimizePolicy{})))
		g := df24Graph(t, l.s, OptimizePolicy{})
		if df24Sig(g) != want {
			t.Fatalf("%s: incremental graph differs", stage)
		}
		st := g.pc.st
		if st.FeatureMisses > maxFeat || st.OptionMisses >= st.OptionHits || g.encs >= full.encs {
			t.Fatalf("%s: %+v encs %d (full %d)", stage, st, g.encs, full.encs)
		}
		t.Logf("%s: %+v encs %d of %d", stage, st, g.encs, full.encs)
		return g
	}
	doc, _ := l.want["doc"]
	l.put("doc", b5Mutate(doc, 2499, 9)) // a new version
	check("new version", 1)
	l.put("left", append(b5Text(244, 160<<10), b5Text(2450, 30<<10)...)) // overwrite: same section, new tail
	check("overwrite", 1)
	mustOK(t, l.s.DeleteObject("b", "right"))
	delete(l.want, "right")
	g := check("delete", 0)
	if g.pc.st.OptionMisses == 0 && g.encs == 0 {
		return // the deletion removed only bases nothing else chose
	}
}

// TestDF24PlanCacheParams: generation parameters bind every entry; search and pricing weights do not.
func TestDF24PlanCacheParams(t *testing.T) {
	l := df24Lab(t)
	df24Graph(t, l.s, OptimizePolicy{})
	g := df24Graph(t, l.s, OptimizePolicy{ReadWeight: 7, MigrationWeight: 3, Algorithm: "local", Profile: "mixed"})
	if g.pc.st.FeatureMisses != 0 || g.pc.st.OptionMisses != 0 {
		t.Fatalf("weights invalidated the cache: %+v", g.pc.st)
	}
	g = df24Graph(t, l.s, OptimizePolicy{Locality: []int{0, 64}})
	if g.pc.st.FeatureHits != 0 || g.pc.st.OptionHits != 0 {
		t.Fatalf("a different locality sweep reused entries: %+v", g.pc.st)
	}
	g = df24Graph(t, l.s, OptimizePolicy{Region: rsParams{MinLevel: 6, MaxFeat: 1 << 14, Rare: 16, Short: 24, Verify: 8, Multi: true}})
	if g.pc.st.FeatureHits != 0 {
		t.Fatalf("different fingerprint parameters reused features: %+v", g.pc.st)
	}
}

// TestDF24PlanCacheDamage: torn, flipped, foreign and misnamed entries are misses that are removed and
// rewritten; the graph stays exact.
func TestDF24PlanCacheDamage(t *testing.T) {
	l := df24Lab(t)
	want := df24Sig(df24Graph(t, l.s, df24NoCache(OptimizePolicy{})))
	df24Graph(t, l.s, OptimizePolicy{})
	dir := filepath.Join(l.dir, rgPlanCacheDir)
	ents, err := os.ReadDir(dir)
	mustOK(t, err)
	if len(ents) < 8 {
		t.Fatalf("%d entries", len(ents))
	}
	for i, e := range ents {
		p := filepath.Join(dir, e.Name())
		b, err := os.ReadFile(p)
		mustOK(t, err)
		switch i % 4 {
		case 0:
			b = b[:len(b)/2]
		case 1:
			b[len(b)/2] ^= 0x40
		case 2:
			b[4] = 'Z' // an unknown kind
		case 3:
			// another entry's valid bytes under this name
			o, err := os.ReadFile(filepath.Join(dir, ents[(i+1)%len(ents)].Name()))
			mustOK(t, err)
			b = o
		}
		mustOK(t, os.WriteFile(p, b, 0o644))
	}
	g := df24Graph(t, l.s, OptimizePolicy{})
	if df24Sig(g) != want || g.pc.st.Corrupt == 0 {
		t.Fatalf("damaged cache: equal=%v %+v", df24Sig(g) == want, g.pc.st)
	}
	g = df24Graph(t, l.s, OptimizePolicy{})
	if df24Sig(g) != want || g.pc.st.Corrupt != 0 || g.encs != 0 {
		t.Fatalf("rewritten cache: equal=%v %+v encs %d", df24Sig(g) == want, g.pc.st, g.encs)
	}
	// An emptied directory and a file where the directory belongs are plain misses.
	mustOK(t, os.RemoveAll(dir))
	mustOK(t, os.WriteFile(dir, []byte("x"), 0o644))
	if g = df24Graph(t, l.s, OptimizePolicy{}); df24Sig(g) != want {
		t.Fatal("unusable cache directory changed the graph")
	}
	mustOK(t, os.Remove(dir))
}

// TestDF24PlanCacheCannotHideRot: a cached option whose base rots after it was cached is still chosen
// by the plan, but its publication re-encodes from verified reads, fails closed, and publishes nothing
// wrong; deep verify reports the damage independently of the cache.
func TestDF24PlanCacheCannotHideRot(t *testing.T) {
	g1CDCSpecific(t, "corruption") // DF39: injects damage into a CDC chunk, pack record or cached page that the authority-served content no longer reads
	l := df24Lab(t)
	dry := df24Optimize(t, l, OptimizePolicy{})
	if len(dry.Changes) == 0 {
		t.Fatal("nothing planned")
	}
	// rot a chunk that only a base the plan uses holds
	var base string
	for _, c := range dry.Changes {
		if len(c.Bases) > 0 {
			base = c.Bases[0]
			break
		}
	}
	g := df24Graph(t, l.s, df24NoCache(OptimizePolicy{}))
	holders := map[string]int{}
	for _, nd := range g.nodes {
		if nd.obj != nil {
			for _, c := range nd.obj.man.Chunks {
				holders[c.SHA256]++
			}
		}
	}
	var sum [32]byte
	found := false
	for _, nd := range g.nodes {
		if nd.obj == nil || fmt.Sprintf("%x", nd.sha[:6]) != base {
			continue
		}
		for _, c := range nd.obj.man.Chunks {
			if holders[c.SHA256] == 1 {
				sum, found = chunkSumHex(t, c.SHA256), true
				break
			}
		}
	}
	if !found {
		t.Fatalf("base %s has no chunk of its own", base)
	}
	corruptChunkAnyLayout(t, l.s, sum)
	// A fresh process: the in-memory verified chunk cache of this one still holds the good bytes, and
	// a publication proven through it would make the target depend on the rotten base (pre-existing,
	// independent of the plan cache: DF24_ROT_SAMEPROCESS=1 shows it with the cache off as well).
	if os.Getenv("DF24_ROT_SAMEPROCESS") == "" {
		l.offline(func() {})
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}}
	if os.Getenv("DF24_ROT_NOCACHE") != "" {
		pol = df24NoCache(pol)
	}
	rep, err := l.s.AuthorityOptimize(context.Background(), df24Policy(pol))
	if !pol.noPlanCache && (rep.Reuse == nil || rep.Reuse.OptionHits == 0) {
		t.Fatalf("expected a cached plan: %+v", rep.Reuse)
	}
	if err == nil && rep.Failed == 0 {
		for _, c := range rep.Changes {
			if slices.Contains(c.Bases, base) && c.Status == "done" {
				t.Fatalf("published a delta on a rotten base: %+v", c)
			}
		}
	}
	// every key either reads exactly or fails: never wrong bytes
	for k, want := range l.want {
		rd := l.s.openObjectReader(l.man(k), byteRange{0, int64(len(want)) - 1})
		var got []byte
		var rerr error
		for {
			b, err := rd.next()
			if err != nil {
				if err != io.EOF {
					rerr = err
				}
				break
			}
			got = append(got, b...)
		}
		rd.close()
		if rerr == nil && !bytes.Equal(got, want) {
			t.Fatalf("%s reads wrong bytes", k)
		}
	}
	res, err := l.s.Verify(true)
	if err == nil && res.OK() {
		t.Fatal("deep verify missed the rotten chunk")
	}
}

// TestDF24PlanCacheRestart: the cache outlives the process; a reopened store reuses it.
func TestDF24PlanCacheRestart(t *testing.T) {
	l := df24Lab(t)
	df24Graph(t, l.s, OptimizePolicy{})
	l.offline(func() {})
	g := df24Graph(t, l.s, OptimizePolicy{})
	if g.encs != 0 || g.pc.st.OptionMisses != 0 || g.pc.st.FeatureMisses != 0 {
		t.Fatalf("after reopen: %+v encs %d", g.pc.st, g.encs)
	}
}

// TestDF24PlanCacheEvict: a later pass with a smaller budget evicts entries it does not use, least
// recently used first; one whose working set fills the budget stops writing instead of thrashing; the
// graph stays exact either way.
func TestDF24PlanCacheEvict(t *testing.T) {
	l := df24Lab(t)
	want := df24Sig(df24Graph(t, l.s, df24NoCache(OptimizePolicy{})))
	g := df24Graph(t, l.s, OptimizePolicy{})
	g.pc.finish(false)
	total := g.pc.st.Bytes
	later := l.s.newPlanCache(df24Policy(OptimizePolicy{}).norm())
	later.budget = total / 2
	later.finish(false)
	if later.st.Evicted == 0 || later.st.Bytes > total/2 {
		t.Fatalf("evict: %+v of %d", later.st, total)
	}
	t.Setenv("ZEROS3_PLAN_CACHE", "0") // a pass whose budget its own reads already fill
	g = df24Graph(t, l.s, OptimizePolicy{})
	if df24Sig(g) != want || g.pc.st.Written != 0 || g.pc.st.Skipped == 0 {
		t.Fatalf("full budget: equal=%v %+v", df24Sig(g) == want, g.pc.st)
	}
	t.Setenv("ZEROS3_PLAN_CACHE", "")
	if df24Sig(df24Graph(t, l.s, OptimizePolicy{})) != want {
		t.Fatal("partially evicted cache changed the graph")
	}
}

// FuzzDF24PlanEntry drives the entry codecs with arbitrary bytes: they must fail closed, never panic,
// and never allocate beyond the entry's own size.
func FuzzDF24PlanEntry(f *testing.F) {
	fe := rgFeatEntry{sk: []uint64{1, 2}, feats: []rsFeat{{5, 9, 7}, {6, 20, 8}}, lvl: 7, region: true, prices: []int64{-1, 300}}
	f.Add(fe.encode())
	g := &rgGraph{idx: map[[32]byte]int32{}, cid: map[[32]byte]int32{}, block: 4096, s: &Store{}}
	var a, b [32]byte
	a[0], b[0] = 1, 2
	g.nodes = []*rgNode{{sha: a, size: 100}, {sha: b, size: 100}}
	g.idx[a], g.idx[b] = 0, 1
	var w rgPW
	w.u(1)
	w.str("delta")
	w.u(0)
	w.bool(false)
	w.bool(false)
	w.bool(false)
	w.sha(a)
	w.shas([][32]byte{b})
	w.bool(false)
	w.shas(nil)
	w.u(0)
	w.layout(&rgOpt{})
	f.Add(w.b)
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		if e, ok := decodeRGFeatEntry(data); ok {
			if !bytes.Equal(e.encode(), data) && len(data) < 1<<16 {
				// re-encoding need not be canonical (varint padding), but must decode alike
				if e2, ok := decodeRGFeatEntry(e.encode()); !ok || !slices.Equal(e2.sk, e.sk) || !slices.Equal(e2.feats, e.feats) {
					t.Fatal("feature entry does not round-trip")
				}
			}
		}
		g.decodeCandSet(data)
		r := rgPR{b: data}
		o := &rgOpt{pieces: []int32{0, 0}, bases: []int32{0}}
		r.layout(o)
		if len(o.units)+o.copyCount()+len(o.dicts) > len(data) {
			t.Fatal("layout decoder allocated beyond its input")
		}
		var k [32]byte
		rgPlanCacheOpen(data, 'G', k)
	})
}

// TestDF24WorkBudget: a bounded pass defers fresh analysis past its budget and still plans validly;
// repeated bounded passes converge on the unbounded graph, each within budget plus one unit.
func TestDF24WorkBudget(t *testing.T) {
	l := df24Lab(t)
	want := df24Sig(df24Graph(t, l.s, df24NoCache(OptimizePolicy{})))
	const budget = 400 << 10
	var passes int
	for passes = 1; passes < 40; passes++ {
		g := df24Graph(t, l.s, OptimizePolicy{WorkBudget: budget})
		if g.work > budget+2*(320<<10) {
			t.Fatalf("pass %d analysed %d bytes", passes, g.work)
		}
		if g.deferred == 0 {
			if df24Sig(g) != want {
				t.Fatal("converged graph differs from the unbounded one")
			}
			break
		}
	}
	if passes < 3 || passes == 40 {
		t.Fatalf("converged after %d passes", passes)
	}
	// A bounded applying pass on a fresh store publishes only proven records.
	m := df24Lab(t)
	rep := df24Optimize(t, m, OptimizePolicy{WorkBudget: budget, AuthPolicy: AuthPolicy{Apply: true}})
	if rep.Deferred == 0 || rep.Failed != 0 {
		t.Fatalf("bounded apply: deferred %d failed %d", rep.Deferred, rep.Failed)
	}
	m.exact("bounded apply")
	m.verifyOK("bounded apply")
}

// TestDF24IncrementalLifecycle: twin stores take the same changes; one optimizes without any reuse,
// the other with the plan cache and settled partitions. Every step publishes the same records.
func TestDF24IncrementalLifecycle(t *testing.T) {
	a, b := df24Lab(t), df24Lab(t)
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}}
	step := func(name string, change func(l *authLab)) {
		t.Helper()
		for _, l := range []*authLab{a, b} {
			change(l)
		}
		ra := df24Optimize(t, a, df24NoCache(pol))
		rb := df24Optimize(t, b, pol)
		if ra.Failed != 0 || rb.Failed != 0 || len(ra.Changes) != len(rb.Changes) {
			t.Fatalf("%s: uncached %+v\ncached %+v", name, ra.Changes, rb.Changes)
		}
		for i := range ra.Changes {
			if x, y := ra.Changes[i], rb.Changes[i]; x.SHA != y.SHA || x.To != y.To || !slices.Equal(x.Bases, y.Bases) || x.Status != y.Status {
				t.Fatalf("%s: change %d: %+v vs %+v", name, i, x, y)
			}
		}
		for _, st := range [][2]OptimizeState{{ra.Planned, rb.Planned}, {ra.Current, rb.Current}, {ra.Local, rb.Local}, {ra.CDCOnly, rb.CDCOnly}} {
			if fmt.Sprintf("%+v", st[0]) != fmt.Sprintf("%+v", st[1]) {
				t.Fatalf("%s: modeled state differs:\n%+v\n%+v", name, st[0], st[1])
			}
		}
		t.Logf("%s: %d changes, encodes %d vs %d, reuse %+v", name, len(rb.Changes), ra.Encodes, rb.Encodes, *rb.Reuse)
		for _, l := range []*authLab{a, b} {
			l.reclaim()
		}
	}
	step("initial", func(*authLab) {})
	step("unchanged", func(*authLab) {})
	step("new version", func(l *authLab) { l.put("doc", b5Mutate(l.want["doc"], 2499, 9)) })
	step("new family", func(l *authLab) {
		l.put("fresh", b5Text(2470, 120<<10))
		l.put("fresh", b5Mutate(b5Text(2470, 120<<10), 3, 8))
	})
	step("delete", func(l *authLab) { mustOK(t, l.s.DeleteObject("b", "rand1")); delete(l.want, "rand1") })
	step("overwrite", func(l *authLab) { l.put("moved", b5Mutate(l.want["moved"], 2488, 30)) })
	rb := df24Optimize(t, b, OptimizePolicy{})
	if len(rb.Changes) != 0 || rb.Reuse.SettledHits == 0 || rb.Encodes != 0 || rb.Reuse.ReadHits == 0 {
		t.Fatalf("settled store: changes %d reuse %+v encodes %d", len(rb.Changes), rb.Reuse, rb.Encodes)
	}
	fa, err := a.s.authFiles()
	mustOK(t, err)
	fb, err := b.s.authFiles()
	mustOK(t, err)
	if !slices.Equal(fa, fb) {
		t.Fatalf("record sets differ: %d vs %d", len(fa), len(fb))
	}
	for _, l := range []*authLab{a, b} {
		l.exact("lifecycle")
		l.verifyOK("lifecycle")
	}
}
