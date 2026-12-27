package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
)

// df180Site is one store with its server, which can be switched off, and made to fail.
type df180Site struct {
	name, dir string
	s         *Store
	cfg       syncClientConfig
	mu        sync.Mutex
	off       bool
	fail      func(r *http.Request) bool
}

func (x *df180Site) set(off bool, fail func(r *http.Request) bool) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.off, x.fail = off, fail
}

func df180Serve(t *testing.T, name string) *df180Site {
	t.Helper()
	x := &df180Site{name: name, dir: t.TempDir()}
	x.s = df163Open(t, x.dir)
	x.s.space.statfs = func(string) (int64, int64, error) { return 900 << 20, 1000 << 20, nil }
	srv, signer := newTestServerAndSignerFor(t, x.s)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		x.mu.Lock()
		off, fail := x.off, x.fail
		x.mu.Unlock()
		if off {
			panic(http.ErrAbortHandler)
		}
		if fail != nil && fail(r) {
			w.WriteHeader(http.StatusForbidden) // final: the client does not try again
			return
		}
		srv.ServeHTTP(w, r)
	}))
	t.Cleanup(ts.Close)
	x.cfg = syncClientConfig{Endpoint: ts.URL, Creds: Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}, Region: signer.region}
	return x
}

func (x *df180Site) member() PoolMember {
	return PoolMember{Name: x.name, Endpoint: x.cfg.Endpoint, Domain: "of-" + x.name}
}

// df180Pool makes a pool of the sites, the first being home.
func df180Pool(t *testing.T, copies int, sites ...*df180Site) *poolClient {
	t.Helper()
	p := &poolClient{base: sites[0].cfg, workers: 3}
	var ms []PoolMember
	for _, x := range sites {
		ms = append(ms, x.member())
	}
	mustOK(t, p.create("test", copies, poolSlack, ms, true))
	return p
}

func df180Open(t *testing.T, at *df180Site) *poolClient {
	t.Helper()
	p := &poolClient{base: at.cfg, workers: 3}
	mustOK(t, p.open(at.cfg.Endpoint, ""))
	return p
}

// df180App has one more member, which never changes: every capture names the same generation of it.
func df180App(t *testing.T, s *Store, rng *rand.Rand) *df179App {
	t.Helper()
	x := df179Make(t, s, rng)
	still := df179Volume(t, s, 2<<20)
	df179WriteVolume(t, s, still, rng)
	x.members = append(x.members, CaptureMember{Name: "still", Kind: "volume", ID: still})
	return x
}

// df180Roots are the names of all roots of a store.
func df180Roots(t *testing.T, s *Store) []string {
	t.Helper()
	l, err := s.archiveRoots()
	mustOK(t, err)
	out := []string{}
	for _, r := range l {
		out = append(out, (&CaptureMember{Kind: r.Kind, ID: r.ID, Generation: r.Generation}).Kind+":"+volKeyOf(r.ID, r.Generation))
	}
	slices.Sort(out)
	return out
}

func df180Whole(t *testing.T, p *poolClient, roots int) PoolStatus {
	t.Helper()
	st, err := p.status(true)
	if err != nil || st.Whole != roots || st.Roots != roots {
		t.Fatalf("%v: %+v", err, st)
	}
	for li := range p.cat.Lineages {
		for _, r := range p.cat.Lineages[li].Roots {
			for _, c := range r.Copies {
				if c.Verified.IsZero() || !slices.Contains(p.cat.Lineages[li].Members, c.Member) {
					t.Fatalf("%s: %+v", r.Name, c)
				}
			}
		}
	}
	return st
}

// The rule itself: the same question has the same answer, no two copies share a domain, content attracts, fullness repels, what does
// not fit is not chosen, and a new member takes its share and nothing else moves.
func TestDF180Choose(t *testing.T) {
	base := func(n int) []PoolScore {
		var c []PoolScore
		for i := range n {
			c = append(c, PoolScore{Member: fmt.Sprint("m", i), Domain: fmt.Sprint("d", i), Weight: 1000, Used: 100, Free: 900})
		}
		return c
	}
	at := func(c []PoolScore, m string) *PoolScore {
		return &c[slices.IndexFunc(c, func(s PoolScore) bool { return s.Member == m })]
	}
	const n = 4000
	count := map[string]int{}
	moved, toNew := 0, 0
	for i := range n {
		name := fmt.Sprint("lineage", i)
		a := poolChoose(name, 10, base(4), nil, 2, 25)
		c := base(4)
		slices.Reverse(c)
		if b := poolChoose(name, 10, c, nil, 2, 25); !slices.Equal(a, b) || len(a) != 2 || a[0] == a[1] {
			t.Fatal(a, b)
		}
		count[a[0]]++
		c = base(5)
		c[4].Weight, c[4].Free, c[4].Used = 2000, 1800, 200
		b := poolChoose(name, 10, c, nil, 1, 25)
		if b[0] != a[0] {
			moved++
			if b[0] == "m4" {
				toNew++
			}
		}
	}
	for m, k := range count {
		if math.Abs(float64(k)-n/4) > 5*math.Sqrt(n*3/16) {
			t.Errorf("%s got %d of %d", m, k, n)
		}
	}
	if moved != toNew || math.Abs(float64(moved)-n/3.) > 5*math.Sqrt(n*2/9) { // 2 of 6 shares
		t.Errorf("%d moved, %d of them to the new member", moved, toNew)
	}

	first := poolChoose("x", 10, base(4), nil, 1, 25)[0]
	other := map[bool]string{true: "m1", false: "m0"}[first == "m0"]
	ask := func(want int, fn func(c []PoolScore)) []string {
		c := base(4)
		fn(c)
		return poolChoose("x", 100, c, nil, want, 25)
	}
	check := func(what string, got []string, want ...string) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", what, got, want)
		}
	}
	check("content", ask(1, func(c []PoolScore) { at(c, other).Held = 0.3 }), other)
	check("too little of it", ask(1, func(c []PoolScore) { at(c, other).Held = 0.04 }), first)
	check("overloaded", ask(1, func(c []PoolScore) { at(c, other).Held, at(c, other).Used = 0.9, 500 }), first)
	check("fuller, but not much", ask(1, func(c []PoolScore) { at(c, other).Held, at(c, other).Used = 0.9, 400 }), other)
	check("overloaded, but it has all", ask(1, func(c []PoolScore) { at(c, other).Held, at(c, other).Used = 1, 500 }), other)
	check("no room", ask(1, func(c []PoolScore) { at(c, first).Free = 105; at(c, other).Held = 0.1 }), other)
	check("room for what it lacks", ask(1, func(c []PoolScore) { at(c, first).Free, at(c, first).Held = 105, 0.5 }), first)
	check("capacity", ask(4, func(c []PoolScore) {
		for i := range c {
			c[i].Weight = 150
		}
	}))
	same := ask(4, func(c []PoolScore) {
		for i := range c {
			c[i].Domain = fmt.Sprint(i % 2)
		}
	})
	if len(same) != 2 || (same[0] < "m2") == (same[1] < "m2") && (same[0][1]-same[1][1])%2 == 0 {
		t.Error("domains:", same)
	}
	check("a domain that is taken", poolChoose("x", 1, base(1), []string{"d0"}, 1, 25))
}

// The whole way: an application's captures, a second volume and snapshots are placed from a server that is no member, state after state,
// with maintenance on the members in between. The server is deleted, then a member; the pool repairs itself, a member is
// drained, and a new store gets everything back exactly. What is forgotten leaves nothing behind.
func TestDF180Lifecycle(t *testing.T) {
	rng := rand.New(rand.NewPCG(180, 1))
	src := df180Serve(t, "src")
	var m []*df180Site
	for _, n := range []string{"a", "b", "c", "d"} {
		m = append(m, df180Serve(t, n))
	}
	p := df180Pool(t, 2, m...)
	x := df180App(t, src.s, rng)
	vol := df179Volume(t, src.s, 2<<20)
	mustOK(t, src.s.CreateBucket("other"))
	collect := func() {
		for _, y := range m {
			if !y.off {
				for range 2 {
					_, err := y.s.maintainOnline(t.Context(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20})
					mustOK(t, err)
				}
			}
		}
	}
	series := ""
	var names []string
	want := map[string]map[string]string{}
	host := t.TempDir()
	put := func(name string) PoolPut {
		t.Helper()
		r, err := p.put(src.cfg, name, false)
		mustOK(t, err)
		names = append(names, r.Root)
		return r
	}
	var sent []int64
	for round := range 3 {
		c := df179Take(t, src.s, series, x.members[:len(x.members)*(1-min(round, 1))]...)
		series = c.Series
		dir := filepath.Join(host, fmt.Sprint("want", round))
		_, err := src.s.CaptureRestore(series, c.Generation, dir, nil, false)
		mustOK(t, err)
		r := put("capture:" + series)
		want[r.Root] = df179Dir(t, dir)
		var n int64
		for _, q := range r.Moved {
			n += q.Bytes
			if round > 0 && q.Verified > r.Bytes/2 {
				t.Errorf("round %d: %d of %d bytes were read again to verify", round, q.Verified, r.Bytes)
			}
		}
		if sent = append(sent, n); len(r.Moved) != 2 || len(r.Members) != 2 {
			t.Fatalf("%+v", r)
		}
		df179WriteVolume(t, src.s, vol, rng)
		put("volume:" + vol)
		_, err = src.s.PutObject("other", "k", df150Bytes(rng, 200_000+round), "", nil)
		mustOK(t, err)
		put("snapshot:" + df140Snap(t, src.s, "other"))
		x.step(t, rng)
		collect()
	}
	if sent[1]*2 > sent[0] || sent[2]*2 > sent[0] {
		t.Errorf("sent per state: %v", sent)
	}
	st := df180Whole(t, p, 9)
	if len(st.Notes) != 1 || !strings.Contains(st.Notes[0], "a, b, c, d") {
		t.Errorf("four stores of one device: %q", st.Notes)
	}
	if again, err := p.put(src.cfg, names[0], false); err != nil || len(again.Moved) != 0 {
		t.Fatalf("again: %+v %v", again, err)
	}
	mustOK(t, src.s.Close())
	mustOK(t, os.RemoveAll(src.dir))
	src.set(true, nil)

	// A member is lost. It is not the home, and has something.
	dead := m[slices.IndexFunc(m, func(y *df180Site) bool { return y != m[0] && slices.Contains(p.cat.Lineages[0].Members, y.name) })]
	dead.set(true, nil)
	p = df180Open(t, m[0])
	if st, err := p.status(false); !errors.Is(err, errPoolShort) || len(st.Short) == 0 || st.Short[0].Lost || st.Short[0].Why[dead.name] == "" {
		t.Fatalf("%v: %+v", err, st)
	}
	if moved, err := p.repair(nil); err == nil || len(moved) > 0 {
		t.Fatalf("an unreachable member is not a lost one: %+v %v", moved, err)
	}
	mustOK(t, p.change(func(c *PoolCatalog) error { c.member(dead.name).State = "lost"; return nil }))
	_, err := p.repair(nil)
	mustOK(t, err)
	df180Whole(t, p, 9)
	collect()

	// Another one is drained: it keeps what it has until the others have it, and then nothing.
	out := m[slices.IndexFunc(m, func(y *df180Site) bool {
		return y != m[0] && y != dead && slices.ContainsFunc(p.cat.Lineages, func(l PoolLineage) bool { return slices.Contains(l.Members, y.name) })
	})]
	mustOK(t, p.change(func(c *PoolCatalog) error { c.member(out.name).State = "draining"; return nil }))
	others := func(fail func(r *http.Request) bool) {
		for _, y := range m {
			if y != out && y != dead {
				y.set(false, fail)
			}
		}
	}
	had := df180Roots(t, out.s)
	others(func(r *http.Request) bool {
		return r.Method == http.MethodPost && (strings.HasPrefix(r.RequestURI, zeros3RootPath+"?") || strings.Contains(r.RequestURI, "import=") ||
			strings.Contains(r.RequestURI, poolFetchQuery)) // a member that fetches by itself imports in its own process (DF229)
	})
	if _, err := p.repair(nil); err == nil || !slices.Equal(df180Roots(t, out.s), had) {
		t.Fatalf("a drained member gave up what the others could not take: %v", err)
	}
	if st, err := p.status(false); err != nil || !slices.ContainsFunc(st.Notes, func(n string) bool { return strings.HasPrefix(n, out.name+" is draining") }) {
		t.Fatalf("%v %+v", err, st)
	}
	others(nil)
	if _, err := p.repair(nil); err != nil { // with four members and two copies, two are left
		t.Fatal(err)
	}
	df180Whole(t, p, 9)
	if r := df180Roots(t, out.s); len(r) > 0 {
		t.Errorf("a drained member still has %v", r)
	}
	collect()

	fresh := df180Serve(t, "fresh")
	moved, err := df180Open(t, m[0]).get(fresh.cfg, nil)
	mustOK(t, err)
	if len(moved) != 9 {
		t.Fatalf("%+v", moved)
	}
	for _, name := range names {
		if w := want[name]; w != nil {
			_, id, _ := strings.Cut(name, ":")
			s, gen, err := captureArg(id)
			mustOK(t, err)
			dir := filepath.Join(host, "got"+fmt.Sprint(gen))
			_, err = fresh.s.CaptureRestore(s, gen, dir, nil, false)
			mustOK(t, err)
			if got := df179Dir(t, dir); !equalMaps(got, w) {
				t.Fatalf("%s is restored differently", name)
			}
		}
	}
	df145Verify(t, fresh.s)

	// The first capture shares roots with the later ones, which stay whole.
	mustOK(t, p.change(func(c *PoolCatalog) error { c.lineage("capture:" + series).Roots[0].Drop = true; return nil }))
	mustOK(t, p.sweep("capture:"+series))
	df180Whole(t, p, 8)
	for _, l := range slices.Clone(p.cat.Lineages) {
		mustOK(t, p.change(func(c *PoolCatalog) error {
			for i := range c.lineage(l.Name).Roots {
				c.lineage(l.Name).Roots[i].Drop = true
			}
			return nil
		}))
		mustOK(t, p.sweep(l.Name))
	}
	for _, y := range m {
		if y != dead {
			if r := df180Roots(t, y.s); len(r) > 0 {
				t.Errorf("%s still has %v", y.name, r)
			}
			collect()
			df145Verify(t, y.s)
		}
	}
	if len(p.cat.Lineages) != 0 {
		t.Errorf("%+v", p.cat.Lineages)
	}
}

func df179WriteVolume(t *testing.T, s *Store, vol string, rng *rand.Rand) {
	t.Helper()
	w, err := s.VolumeOpenWriter(vol, 0)
	mustOK(t, err)
	_, err = w.WriteAt(df150Bytes(rng, 100_000), int64(rng.IntN(1<<20)))
	mustOK(t, err)
	_, err = w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
}

// Requests fail for good at random places, of every step, until one run after the other has done everything. The pool never says
// that a copy is there which is not, and still knows which roots it made: what the members had before stays, also when the pool forgets it.
func TestDF180Interrupted(t *testing.T) {
	for seed := range uint64(4) {
		rng := rand.New(rand.NewPCG(180, 10+seed))
		src, a, b, c := df180Serve(t, "src"), df180Serve(t, "a"), df180Serve(t, "b"), df180Serve(t, "c")
		x := df180App(t, src.s, rng)
		df180Pool(t, 2+int(seed%2), a, b, c) // with three copies b always has one
		var names []string
		series := ""
		for range 2 {
			r := df179Take(t, src.s, series, x.members[:len(x.members)*min(1, 1-len(names))]...)
			series = r.Series
			names = append(names, fmt.Sprintf("capture:%s@%d", series, r.Generation))
			x.step(t, rng)
		}
		// b has one member of the first capture already, for reasons of its own.
		_, err := transferRoot(rootTransferConfig{Source: src.cfg, Dest: b.cfg, Kind: fileTreeKind, ID: x.tree, Generation: 2, Workers: 2})
		mustOK(t, err)
		before := df180Roots(t, b.s)
		var mu sync.Mutex
		bad := func(r *http.Request) bool {
			mu.Lock()
			defer mu.Unlock()
			return rng.IntN(40) == 0 && r.Method != http.MethodDelete // a hold that is not given up lasts two minutes
		}
		run := func(fn func(p *poolClient) error) {
			t.Helper()
			for try := 0; ; try++ {
				for _, y := range []*df180Site{a, b, c} {
					y.set(false, bad)
				}
				p := &poolClient{base: a.cfg, workers: 3}
				err := p.open(a.cfg.Endpoint, "")
				if err == nil {
					err = fn(p)
				}
				for _, y := range []*df180Site{a, b, c} {
					y.set(false, nil)
				}
				if err == nil {
					t.Logf("%d tries", try+1)
					return
				}
				if try == 300 {
					t.Fatal(err)
				}
				st, err := df180Open(t, a).status(false)
				if err != nil && !errors.Is(err, errPoolShort) {
					t.Fatal(err)
				}
				for _, s := range st.Short {
					for m, why := range s.Why {
						if why != "not verified yet" && !strings.HasSuffix(why, "is absent") {
							t.Fatalf("%s: %s", m, why)
						}
					}
				}
			}
		}
		for _, n := range names {
			run(func(p *poolClient) error { _, err := p.put(src.cfg, n, false); return err })
		}
		p := df180Open(t, b)
		df180Whole(t, p, 2)
		for _, l := range p.cat.Lineages {
			for _, r := range l.Roots {
				for _, cp := range r.Copies {
					if had := slices.ContainsFunc(r.Parts, func(x PoolPart) bool {
						return cp.Member == "b" && slices.Contains(before, x.Kind+":"+volKeyOf(x.ID, x.Generation))
					}); had && len(cp.Made) == len(r.Parts) {
						t.Errorf("%s: the pool claims what b had: %+v", r.Name, cp)
					}
				}
			}
		}
		run(func(p *poolClient) error {
			if len(p.cat.Lineages) == 0 {
				return nil
			}
			if err := p.change(func(c *PoolCatalog) error {
				for i := range c.Lineages[0].Roots {
					c.Lineages[0].Roots[i].Drop = true
				}
				return nil
			}); err != nil {
				return err
			}
			return p.sweep(p.cat.Lineages[0].Name)
		})
		for _, y := range []*df180Site{a, b, c} {
			w := []string{}
			got := df180Roots(t, y.s)
			if y == b {
				w = before
				if len(got) > len(w) || seed%2 == 1 { // brought on top of what b had, so it stays
					w = append(slices.Clone(w), "tree:"+volKeyOf(x.tree, 3))
				}
			}
			if !slices.Equal(got, w) {
				t.Errorf("seed %d: %s has %v, want %v", seed, y.name, got, w)
			}
		}
	}
}

// The catalog has one home. Clients that change it at once all succeed; a home that is gone is replaced from a copy, and when it returns it follows;
// one that lost its newest state gets that back; what this build cannot read it refuses.
func TestDF180Catalog(t *testing.T) {
	rng := rand.New(rand.NewPCG(180, 3))
	src, a, b, c := df180Serve(t, "src"), df180Serve(t, "a"), df180Serve(t, "b"), df180Serve(t, "c")
	df180Pool(t, 2, a, b, c)
	var snaps []string
	for i := range 6 {
		n := fmt.Sprint("bucket", i)
		mustOK(t, src.s.CreateBucket(n))
		_, err := src.s.PutObject(n, "k", df150Bytes(rng, 100_000), "", nil)
		mustOK(t, err)
		snaps = append(snaps, "snapshot:"+df140Snap(t, src.s, n))
	}
	var wg sync.WaitGroup
	errs := make([]error, len(snaps))
	for i := range snaps {
		p := df180Open(t, []*df180Site{a, b, c}[i%3])
		wg.Go(func() { _, errs[i] = p.put(src.cfg, snaps[i], false) })
	}
	wg.Wait()
	mustOK(t, errors.Join(errs...))
	df180Whole(t, df180Open(t, a), 6)

	// A plain move of the home, then a loss.
	p := df180Open(t, c)
	mustOK(t, p.rehome("b", false))
	mustOK(t, p.change(func(c *PoolCatalog) error { c.Name = "by b"; return nil }))
	if q := df180Open(t, a); q.cat.Home != "b" || q.cat.Epoch != 2 || q.cat.Name != "by b" || q.stamps["a"].seq != q.cat.Seq {
		t.Fatalf("%+v", q.cat)
	}
	if err := df180Open(t, a).rehome("c", true); err == nil || !strings.Contains(err.Error(), "answers") {
		t.Fatal(err)
	}
	alone := df180Open(t, b) // the home changes more than it can copy before it is cut off
	a.set(true, nil)
	c.set(true, nil)
	for range 8 {
		mustOK(t, alone.change(func(c *PoolCatalog) error { c.Name = "b alone"; return nil }))
	}
	if len(alone.stale) != 2 {
		t.Fatalf("%v", alone.stale)
	}
	a.set(false, nil)
	c.set(false, nil)
	b.set(true, nil)
	p = df180Open(t, a)
	if err := p.change(func(c *PoolCatalog) error { return nil }); err == nil || !strings.Contains(err.Error(), "pool home -unreachable") {
		t.Fatal(err)
	}
	if st, err := p.status(false); !errors.Is(err, errPoolShort) || st.Roots != 6 { // reading needs no home
		t.Fatal(err)
	}
	mustOK(t, p.rehome("c", true))
	mustOK(t, p.change(func(c *PoolCatalog) error { c.Name = "by c"; return nil }))
	b.set(false, nil)
	q := df180Open(t, b)
	if q.cat.Home != "c" || q.cat.Epoch != 3 || q.cat.Name != "by c" {
		t.Fatalf("the old home says %+v", q.cat)
	}
	_, err := q.repair(nil)
	mustOK(t, err)
	if q = df180Open(t, b); q.stamps["b"].epoch != 3 {
		t.Fatalf("%+v", q.stamps)
	}

	// The home is put back to an older state behind the pool's back.
	old, err := json.Marshal(q.cat)
	mustOK(t, err)
	stamp := q.cat.stamp()
	for range 3 * poolVersionsKept {
		mustOK(t, q.change(func(c *PoolCatalog) error { c.Name = "newer"; return nil }))
	}
	mustOK(t, q.change(func(c *PoolCatalog) error { c.Name = "newest"; return nil }))
	for _, y := range []*df180Site{a, b, c} {
		if l, _, err := y.s.ListVersions(poolBucket, q.cat.ID+".json"); err != nil || len(l) < poolVersionsKept || len(l) >= 2*poolVersionsKept {
			t.Fatalf("%s keeps %d old versions of the catalog: %v", y.name, len(l), err)
		}
	}
	_, err = c.s.PutObject(poolBucket, q.cat.ID+".json", old, "application/json", map[string]string{"zeros3-pool": stamp})
	mustOK(t, err)
	if q = df180Open(t, c); q.cat.Name != "newest" || q.stamps["c"].seq != q.cat.Seq {
		t.Fatalf("%+v", q.cat)
	}

	// Two homes in one epoch are not decided by the program.
	two := *q.cat
	two.Home = "a"
	b2, err := json.Marshal(two)
	mustOK(t, err)
	_, err = a.s.PutObject(poolBucket, two.ID+".json", b2, "", map[string]string{"zeros3-pool": two.stamp()})
	mustOK(t, err)
	if err := (&poolClient{base: b.cfg}).open(b.cfg.Endpoint, ""); err == nil || !strings.Contains(err.Error(), "both say") {
		t.Fatal(err)
	}

	// Another store at a member's address.
	three := *q.cat
	three.Members = slices.Clone(three.Members)
	three.member("b").Endpoint = src.cfg.Endpoint
	three.Seq++
	for _, y := range []*df180Site{a, c} {
		x, err := json.Marshal(three)
		mustOK(t, err)
		_, err = y.s.PutObject(poolBucket, three.ID+".json", x, "", map[string]string{"zeros3-pool": three.stamp()})
		mustOK(t, err)
	}
	if q = df180Open(t, c); q.away["b"] == nil || !strings.Contains(q.away["b"].Error(), "another store") {
		t.Fatalf("%v", q.away)
	}
	if h := q.holders(&PoolRoot{Copies: []PoolCopy{{Member: "b", Verified: q.cat.Updated}}}); len(h) != 0 {
		t.Fatalf("%v", h)
	}

	for what, fn := range map[string]func(m map[string]any){
		"version 2": func(m map[string]any) { m["version"] = 2 },
		"damaged":   func(m map[string]any) { m["added_later"] = 1 },
		"not a":     func(m map[string]any) { m["format"] = "x" },
		"no member": func(m map[string]any) {
			m["lineages"].([]any)[0].(map[string]any)["members"] = []string{"zz"}
		},
		"without credentials": func(m map[string]any) {
			m["members"].([]any)[0].(map[string]any)["endpoint"] = "http://u:p@h"
		},
	} {
		m := map[string]any{}
		mustOK(t, json.Unmarshal(old, &m))
		fn(m)
		x, err := json.Marshal(m)
		mustOK(t, err)
		if _, err := parsePoolCatalog(x); err == nil || !strings.Contains(err.Error(), what) {
			t.Errorf("%s: %v", what, err)
		}
	}
}

// What is refused, by the server and before anything is sent.
func TestDF180Refusals(t *testing.T) {
	rng := rand.New(rand.NewPCG(180, 4))
	src, a, b := df180Serve(t, "src"), df180Serve(t, "a"), df180Serve(t, "b")
	expect := func(err error, what string) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), what) {
			t.Errorf("%v, want %q", err, what)
		}
	}
	fresh := func() *poolClient { return &poolClient{base: a.cfg, workers: 2} }
	expect(fresh().create("x", 2, 25, []PoolMember{a.member(), b.member()}, false), "on a device that domain of-a uses")
	twin := a.member()
	twin.Name = "twin"
	expect(fresh().create("x", 2, 25, []PoolMember{a.member(), twin}, true), "the same store")
	old := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeSyncError(w, http.StatusNotFound, "UnknownOperation", "unknown")
	}))
	defer old.Close()
	expect(fresh().create("x", 1, 25, []PoolMember{{Name: "o", Endpoint: old.URL, Domain: "o"}}, true), "does not offer pools")
	expect(fresh().open(a.cfg.Endpoint, ""), "is not a member")

	p := df180Pool(t, 2, a, b)
	vol := df179Volume(t, src.s, 1<<20)
	df179WriteVolume(t, src.s, vol, rng)
	df179WriteVolume(t, src.s, vol, rng)
	for _, n := range []string{"x", "volume:" + vol + "@0", "volume:zz", "snapshot:" + vol + "@1", "bucket:" + vol} {
		_, err := p.put(src.cfg, n, false)
		expect(err, "is none of")
	}
	_, err := p.put(src.cfg, "volume:"+newUUIDv7(), false)
	expect(err, "NoSuchVolume")
	res, err := p.put(src.cfg, "volume:"+vol+"@2", true)
	if mustOK(t, err); len(res.Members) != 2 || len(df180Roots(t, a.s)) > 0 || len(p.cat.Lineages) > 0 {
		t.Fatalf("a dry run: %+v", res)
	}
	_, err = p.put(src.cfg, "volume:"+vol+"@2", false)
	mustOK(t, err)
	_, err = p.put(src.cfg, "volume:"+vol+"@1", false)
	expect(err, "a later generation")
	if st := df180Whole(t, p, 1); st.Copies != 2 {
		t.Fatalf("%+v", st)
	}
	// Three copies asked of two members: two are made, and it is said that one is missing.
	mustOK(t, p.change(func(c *PoolCatalog) error { c.Copies = 3; return nil }))
	_, err = p.put(src.cfg, "volume:"+vol+"@3", false)
	expect(err, "1 more members")
	if st, err := p.status(false); !errors.Is(err, errPoolShort) || len(st.Short) != 2 || len(st.Short[0].Have) != 2 {
		t.Fatalf("%v %+v", err, st)
	}
	// Other content under a generation's name.
	bad := p.cat.Lineages[0].Roots[0].Parts[0]
	bad.Commitment = strings.Repeat("0", 64)
	r, err := poolAsk(a.cfg, PoolRequest{Op: "look", Parts: []PoolPart{bad}})
	if mustOK(t, err); r.States[0] != "other" {
		t.Fatalf("%+v", r)
	}
	if r, err = poolAsk(a.cfg, PoolRequest{Op: "drop", Parts: []PoolPart{bad}}); err != nil || r.States[0] != "other" || len(df180Roots(t, a.s)) != 2 {
		t.Fatalf("%+v %v", r, err)
	}
	for _, req := range []PoolRequest{{Op: "what"}, {Op: "look", Parts: []PoolPart{{Kind: "tree"}}}, {Op: "verify", From: 7}, {Op: "sample", Sample: make([]syncChunkDescriptor, poolSampleMax+1)}} {
		_, err := poolAsk(a.cfg, req)
		expect(err, "InvalidArgument")
	}

	path := filepath.Join(t.TempDir(), "c")
	mustOK(t, os.WriteFile(path, []byte(`{"a": {"access_key": "k", "secret_key": "s3cret"}}`), 0o644))
	_, err = readPoolCredentials(path)
	expect(err, "chmod 600")
	mustOK(t, os.Chmod(path, 0o600))
	c, err := readPoolCredentials(path)
	if mustOK(t, err); c["a"] != (Credentials{AccessKeyID: "k", SecretAccessKey: "s3cret"}) {
		t.Fatal("credentials are read differently")
	}
	mustOK(t, os.WriteFile(path, []byte(`{"a": {"access_key": "k", "secret_key": "s3cret"`), 0o600))
	if _, err = readPoolCredentials(path); err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Fatal(err)
	}
	for _, x := range []string{"a", "a=", "=http://h", "a=http://h,capacity=-1", "a=http://h,color=red", "a=http://h,domain="} {
		if m, err := parsePoolMember(x); err == nil && (&PoolCatalog{Format: poolFormat, Version: 1, ID: vol, Epoch: 1, Seq: 1, Home: m.Name, Copies: 1, Members: []PoolMember{{Name: m.Name, Endpoint: m.Endpoint, StoreID: "s", Domain: m.Domain}}}).check() == nil {
			t.Errorf("%q is taken: %+v", x, m)
		}
	}
}

// Damage at one member: its commitments still look right, reading finds it, and the content comes from the other member. A capture kept in optimized
// bodies is verified in that form, and a sample finds content in either.
func TestDF180Damage(t *testing.T) {
	rng := rand.New(rand.NewPCG(180, 5))
	src, a, b := df180Serve(t, "src"), df180Serve(t, "a"), df180Serve(t, "b")
	p := df180Pool(t, 2, a, b)
	x := df179Make(t, src.s, rng)
	c := df179Take(t, src.s, "", x.members...)
	name := fmt.Sprintf("capture:%s@%d", c.Series, c.Generation)
	_, err := p.put(src.cfg, name, false)
	mustOK(t, err)
	_, err = p.put(src.cfg, "volume:"+x.vol, false)
	mustOK(t, err)
	for range 2 {
		_, err := a.s.maintainOnline(t.Context(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20})
		mustOK(t, err)
	}
	r := &p.cat.Lineages[0].Roots[0]
	about, err := poolAsk(src.cfg, PoolRequest{Op: "describe", Parts: r.Parts})
	mustOK(t, err)
	if got, err := poolAsk(a.cfg, PoolRequest{Op: "sample", Sample: about.Sample}); err != nil || got.Chunks != int64(len(about.Sample)) {
		t.Fatalf("%+v %v", got, err)
	}
	df180Damage(t, a.dir)
	if _, err := p.status(false); err != nil {
		t.Fatal(err)
	}
	st, err := p.status(true)
	if !errors.Is(err, errPoolShort) || len(st.Short) != 2 || slices.ContainsFunc(st.Short, func(s PoolShort) bool {
		return !slices.Equal(s.Have, []string{"b"}) || !strings.Contains(s.Why["a"], "damaged")
	}) {
		t.Fatalf("%v %+v", err, st)
	}
	p.reports["b"].Used = p.reports["a"].Used + 1 // a is asked first
	// What arrives and is then damaged on the disk does not become a copy.
	d := df180Serve(t, "d")
	q := df180Pool(t, 1, d)
	defer func() { testHook = nil }()
	testHook = func(at string) {
		if at == hookPoolBrought {
			testHook = nil
			df180Damage(t, d.dir)
		}
	}
	if _, err := q.put(src.cfg, name, false); err == nil || !strings.Contains(err.Error(), "damaged") {
		t.Fatalf("%v", err)
	}
	if st, err := q.status(false); !errors.Is(err, errPoolShort) || !st.Short[0].Lost {
		t.Fatalf("%v %+v", err, st)
	}

	fresh := df180Serve(t, "fresh")
	moved, err := p.get(fresh.cfg, []string{name})
	if mustOK(t, err); moved[0].From != "b" {
		t.Fatalf("%+v", moved)
	}
	got, err := fresh.s.CaptureVerify(c.Series, c.Generation)
	if mustOK(t, err); got.Commitment != c.Commitment || len(got.Missing) > 0 {
		t.Fatalf("%+v", got)
	}
	df145Verify(t, fresh.s)
	if _, err = p.get(fresh.cfg, []string{"tree:none"}); err == nil {
		t.Fatal("got what the pool does not have")
	}
}

// df180Damage changes some bytes in every file of a store that holds content.
func df180Damage(t *testing.T, dir string) {
	t.Helper()
	n := 0
	mustOK(t, filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if i, _ := e.Info(); err == nil && e.Type().IsRegular() && i.Size() > 60_000 && !strings.Contains(path, "journal") {
			f, err := os.OpenFile(path, os.O_RDWR, 0)
			if errors.Is(err, syscall.EACCES) {
				return nil
			}
			mustOK(t, err)
			defer f.Close()
			for off := int64(8000); off < i.Size()-20_000; off += 40_000 { // the ends keep the file readable as such
				var x [512]byte
				_, err = f.ReadAt(x[:], off)
				mustOK(t, err)
				for k := range x {
					x[k] ^= 0x55
				}
				_, err = f.WriteAt(x[:], off)
				mustOK(t, err)
			}
			n++
		}
		return err
	}))
	if n == 0 {
		t.Fatal("nothing to damage")
	}
}

func FuzzDF180Catalog(f *testing.F) {
	id := "0198c1a2-0000-7000-8000-000000000001"
	c := &PoolCatalog{Format: poolFormat, Version: 1, ID: id, Epoch: 1, Seq: 2, Home: "a", Copies: 1,
		Members: []PoolMember{{Name: "a", Endpoint: "http://h", StoreID: "s", Domain: "d"}},
		Lineages: []PoolLineage{{Name: "volume:" + id, Members: []string{"a"}, Roots: []PoolRoot{{Name: "volume:" + id + "@1",
			Parts: []PoolPart{{"volume", id, 1, strings.Repeat("ab", 32)}}, Copies: []PoolCopy{{Member: "a", Made: []int{0}}}}}}}}
	b, err := json.Marshal(c)
	if err == nil {
		_, err = parsePoolCatalog(b)
	}
	if err != nil {
		f.Fatal(err)
	}
	f.Add(b)
	f.Fuzz(func(t *testing.T, b []byte) {
		c, err := parsePoolCatalog(b)
		if err != nil {
			return
		}
		again, err := json.Marshal(c)
		mustOK(t, err)
		d, err := parsePoolCatalog(again)
		mustOK(t, err)
		if x, err := json.Marshal(d); err != nil || string(x) != string(again) {
			t.Fatal("a catalog changes when it is written and read")
		}
		for _, m := range slices.Collect(maps.Keys(map[string]bool{c.Home: true})) {
			if c.member(m) == nil {
				t.Fatal("no home")
			}
		}
	})
}
