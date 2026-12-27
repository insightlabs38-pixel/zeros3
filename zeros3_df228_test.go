package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df228Net is a benign network between proposers and acceptors that delays, loses, repeats and reorders messages, and
// members that stop and restart (their acceptor forgets all but its file).
type df228Net struct {
	t      *testing.T
	stores []*Store
	dirs   []string
	mu     sync.Mutex
	rng    *rand.Rand
	down   []bool
	// chances, in thousandths
	lose, loseReply, twice int
	delay                  time.Duration
	msgs, bytes            atomic.Int64
}

func df228Cluster(t *testing.T, n int, seed uint64) *df228Net {
	t.Helper()
	x := &df228Net{t: t, rng: rand.New(rand.NewPCG(seed, 228)), down: make([]bool, n)}
	for range n {
		dir := t.TempDir()
		x.dirs = append(x.dirs, dir)
		x.stores = append(x.stores, df163Open(t, dir))
	}
	return x
}

func (x *df228Net) config(name string) DecisionConfig {
	cfg := DecisionConfig{Format: decisionFormat, Name: name}
	for i, s := range x.stores {
		cfg.Members = append(cfg.Members, DecisionMember{Name: fmt.Sprint("m", i), Endpoint: fmt.Sprint("mem://", i), StoreID: s.formatSnapshot().StoreID})
	}
	cfg.Group = decisionGroup(name, cfg.Members)
	return cfg
}

func (x *df228Net) roll(per int) bool {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.rng.IntN(1000) < per
}

func (x *df228Net) wait() {
	x.mu.Lock()
	d := time.Duration(0)
	if x.delay > 0 {
		d = time.Duration(x.rng.Int64N(int64(x.delay)))
	}
	x.mu.Unlock()
	time.Sleep(d)
}

var errDF228Lost = errors.New("lost")

func (x *df228Net) client(cfg DecisionConfig) *DecisionClient {
	c := newDecisionClient(cfg)
	c.ask = func(ctx context.Context, i int, req DecisionRequest) (DecisionReply, error) {
		b, err := json.Marshal(req) // as on the wire
		if err != nil {
			return DecisionReply{}, err
		}
		x.msgs.Add(1)
		x.bytes.Add(int64(len(b)))
		x.wait()
		x.mu.Lock()
		down, s := x.down[i], x.stores[i]
		x.mu.Unlock()
		if down || x.roll(x.lose) {
			return DecisionReply{}, errDF228Lost
		}
		var in DecisionRequest
		if err := volJSON(b, &in); err != nil {
			return DecisionReply{}, err
		}
		res, err := s.DecisionAnswer(in)
		if x.roll(x.twice) { // a retry that got through as well
			res, err = s.DecisionAnswer(in)
		}
		x.wait()
		if err != nil {
			return DecisionReply{}, err
		}
		if x.roll(x.loseReply) {
			return DecisionReply{}, errDF228Lost // done, and nobody knows
		}
		out, _ := json.Marshal(res)
		x.bytes.Add(int64(len(out)))
		var back DecisionReply
		return back, json.Unmarshal(out, &back)
	}
	return c
}

// restart is a member that stops and starts again: what it remembers is its file.
func (x *df228Net) restart(i int) {
	x.mu.Lock()
	s := x.stores[i]
	x.mu.Unlock()
	d := &s.decisions
	d.mu.Lock()
	for _, n := range d.names {
		n.mu.Lock()
		n.st = nil
		n.mu.Unlock()
	}
	d.mu.Unlock()
}

// df228Op is one call of a client, as a history records it.
type df228Op struct {
	who        int
	change     string // "": a read
	begin, end time.Time
	err        error
	list       []string // the body of the value it returned
	version    uint64
}

func df228Body(v *Decision) []string {
	var l []string
	if v != nil && v.Body != nil {
		json.Unmarshal(v.Body, &l)
	}
	return l
}

// df228Check proves the invariants of a history against the final value: one chain of values, every acknowledged change
// in it once, nothing invented, every returned value a state of the chain, and real-time order kept.
func df228Check(t *testing.T, ops []df228Op, final *Decision) {
	t.Helper()
	chain := df228Body(final)
	at := map[string]int{}
	for i, id := range chain {
		if j, ok := at[id]; ok {
			t.Fatalf("change %s is in the chain twice, at %d and %d", id, j, i)
		}
		at[id] = i
	}
	if final.Version != uint64(len(chain))+1 {
		t.Fatalf("version %d after %d changes", final.Version, len(chain))
	}
	known := map[string]bool{}
	for _, o := range ops {
		known[o.change] = true
	}
	for _, id := range chain {
		if !known[id] {
			t.Fatalf("change %s was made by nobody", id)
		}
	}
	for _, o := range ops {
		if o.err != nil {
			if !errors.Is(o.err, errDecisionUnknown) {
				t.Fatalf("op %+v: %v", o, o.err)
			}
			continue
		}
		if !slices.Equal(o.list, chain[:min(len(o.list), len(chain))]) || len(o.list) > len(chain) {
			t.Fatalf("op %s returned %v, which is no state of the chain %v", o.change, o.list, chain)
		}
		if o.version != uint64(len(o.list))+1 {
			t.Fatalf("op %s: version %d with %d changes", o.change, o.version, len(o.list))
		}
		if o.change != "" {
			// The last value, or a later one when an earlier try had taken effect already.
			if i, ok := at[o.change]; !ok || i >= len(o.list) {
				t.Fatalf("acknowledged change %s is not where its value put it (%d of %v)", o.change, i, o.list)
			}
		}
	}
	// Real time: what ended before another began is not later in the chain.
	for _, a := range ops {
		for _, b := range ops {
			if a.err != nil || b.err != nil || !a.end.Before(b.begin) {
				continue
			}
			if len(b.list) < len(a.list) {
				t.Fatalf("%q ended before %q began, and saw more (%d > %d)", a.change, b.change, len(a.list), len(b.list))
			}
		}
	}
}

func df228Run(t *testing.T, x *df228Net, cfg DecisionConfig, clients, each int, chaos func(step int)) ([]df228Op, *Decision) {
	t.Helper()
	if _, err := x.client(cfg).Init(context.Background()); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var ops []df228Op
	var wg sync.WaitGroup
	for w := range clients {
		c := x.client(cfg)
		wg.Go(func() {
			rng := rand.New(rand.NewPCG(uint64(w), 7))
			for i := range each {
				o := df228Op{who: w, begin: time.Now()}
				var v *Decision
				if rng.IntN(3) == 0 {
					v, o.err = c.Read(context.Background())
				} else {
					o.change = fmt.Sprintf("c%d-%d", w, i)
					v, o.err = c.Change(context.Background(), o.change, func(cur *Decision) (*Decision, error) {
						next := *cur
						next.Body, _ = json.Marshal(append(df228Body(cur), o.change))
						return &next, nil
					})
				}
				o.end = time.Now()
				if o.err == nil {
					o.list, o.version = df228Body(v), v.Version
				}
				mu.Lock()
				ops = append(ops, o)
				if chaos != nil {
					chaos(len(ops))
				}
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	x.mu.Lock()
	for i := range x.down {
		x.down[i] = false
	}
	x.lose, x.loseReply, x.twice = 0, 0, 0
	x.mu.Unlock()
	final, err := x.client(cfg).Read(context.Background())
	mustOK(t, err)
	return ops, final
}

// Proposers that compete, over messages that are late, lost, repeated, with members that stop and restart: the history is
// linearizable and no acknowledged change is lost or applied twice.
func TestDF228Register(t *testing.T) {
	for _, tc := range []struct {
		members int
		seed    uint64
	}{{3, 1}, {3, 2}, {5, 3}} {
		t.Run(fmt.Sprint(tc.members, "-", tc.seed), func(t *testing.T) {
			x := df228Cluster(t, tc.members, tc.seed)
			x.lose, x.loseReply, x.twice, x.delay = 60, 60, 30, 2*time.Millisecond
			cfg := x.config("reg")
			minority := (tc.members - 1) / 2
			ops, final := df228Run(t, x, cfg, 4, 40, func(step int) {
				x.mu.Lock()
				defer x.mu.Unlock()
				if step%9 == 0 { // a minority goes down, another comes back; who restarts forgets its memory
					i := x.rng.IntN(tc.members)
					if x.down[i] {
						x.down[i] = false
					} else if n := len(slices.DeleteFunc(slices.Clone(x.down), func(d bool) bool { return !d })); n < minority {
						x.down[i] = true
					}
				}
				if step%7 == 0 {
					go x.restart(x.rng.IntN(tc.members))
				}
			})
			df228Check(t, ops, final)
			n, failed := 0, 0
			for _, o := range ops {
				if o.change != "" {
					n++
				}
				if o.err != nil {
					failed++
				}
			}
			t.Logf("%d members: %d ops (%d changes, %d failed), %d decided, %d messages, %d bytes", tc.members, len(ops), n, failed,
				len(df228Body(final)), x.msgs.Load(), x.bytes.Load())
			if len(df228Body(final)) < n-failed {
				t.Fatal("changes are missing")
			}
		})
	}
}

// What a member keeps survives its restart from disk; damage is refused, not taken for an empty memory; another group is refused.
func TestDF228Acceptor(t *testing.T) {
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	g := decisionGroup("a", []DecisionMember{{Name: "m", StoreID: "x"}})
	ask := func(s *Store, op string, n uint64, v string) DecisionReply {
		t.Helper()
		req := DecisionRequest{Version: decisionVersion, Op: op, Name: "a", Group: g, Ballot: DecisionBallot{N: n, By: "0123456789abcdef0123456789abcdef"}}
		if v != "" {
			req.Value = json.RawMessage(v)
		}
		res, err := s.DecisionAnswer(req)
		mustOK(t, err)
		return res
	}
	if r := ask(s, "prepare", 5, ""); !r.OK {
		t.Fatal(r)
	}
	if r := ask(s, "prepare", 5, ""); r.OK { // not twice the same ballot
		t.Fatal(r)
	}
	if r := ask(s, "accept", 4, `{"x":1}`); r.OK || r.Promised.N != 5 {
		t.Fatal(r)
	}
	if r := ask(s, "accept", 5, `{"x":2}`); !r.OK {
		t.Fatal(r)
	}
	syncs := s.decisions.syncs.Load()
	mustOK(t, s.Close())
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	r := ask(s, "state", 0, "")
	if r.Promised.N != 5 || r.Accepted.N != 5 || string(r.Value) != `{"x":2}` || syncs != 2 {
		t.Fatalf("%+v, %d syncs", r, syncs)
	}
	if r := ask(s, "prepare", 5, ""); r.OK {
		t.Fatal("promised again after a restart")
	}
	_, err = s.DecisionAnswer(DecisionRequest{Version: decisionVersion, Op: "prepare", Name: "a", Group: decisionGroup("a", nil), Ballot: DecisionBallot{N: 9, By: "0123456789abcdef0123456789abcdef"}})
	if !errors.Is(err, errDecisionGroup) {
		t.Fatal(err)
	}
	mustOK(t, s.Close())
	path := df228Path(dir, "a")
	b, err := os.ReadFile(path)
	mustOK(t, err)
	b[len(b)/2] ^= 1
	mustOK(t, os.WriteFile(path, b, 0o644))
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer s.Close()
	if _, err := s.DecisionAnswer(DecisionRequest{Version: decisionVersion, Op: "prepare", Name: "a", Group: g, Ballot: DecisionBallot{N: 9, By: "0123456789abcdef0123456789abcdef"}}); !errors.Is(err, errDecision) {
		t.Fatalf("damaged state: %v", err)
	}
}

func df228Path(dir, name string) string { return dir + "/" + decisionDir + "/" + name + decisionExt }

// A writer commits generations; another member takes over only with what was committed; the old writer's later commits are
// refused, its own later generation is never selected, and without a majority nothing is decided.
func TestDF228Generations(t *testing.T) {
	a, b, c := df180Serve(t, "a"), df180Serve(t, "b"), df180Serve(t, "c")
	base := a.cfg
	cfg, err := decisionConfigure("app", []string{"a=" + a.cfg.Endpoint, "b=" + b.cfg.Endpoint, "c=" + c.cfg.Endpoint}, base, nil)
	mustOK(t, err)
	cl, err := NewDecisionClient(cfg, base, nil)
	mustOK(t, err)
	ctx := context.Background()
	_, err = cl.Init(ctx)
	mustOK(t, err)
	if _, err := cl.Init(ctx); !errors.Is(err, errDecision) {
		t.Fatalf("a second init: %v", err)
	}
	peer := map[string]*df180Site{"a": a, "b": b, "c": c}
	holds := func(m *DecisionMember, roots []PoolPart) error { return decisionHolds(peer[m.Name].cfg, m, roots) }
	tree := func(x *df180Site, id string, body string) PoolPart {
		t.Helper()
		var w *FileTree
		var err error
		if gens, _ := x.s.FileTreeGenerations(id); len(gens) == 0 {
			w, err = x.s.fileTreeNewAs(id)
		} else {
			w, err = x.s.FileTreeOpen(id, 0)
		}
		mustOK(t, err)
		df150Put(t, w, "f", []byte(body))
		r := df150Commit(t, w)
		mustOK(t, w.Close())
		return PoolPart{Kind: "tree", ID: id, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.commit)}
	}
	id := newUUIDv7()
	v, err := cl.Take(ctx, "a", "t1", holds)
	mustOK(t, err)
	if v.Epoch != 1 || v.Writer != "a" {
		t.Fatalf("%+v", v)
	}
	g1 := tree(a, id, "one")
	parts, err := decisionParts(a.cfg, []string{"tree:" + id})
	mustOK(t, err)
	if len(parts) != 1 || parts[0] != g1 {
		t.Fatalf("%+v %+v", parts, g1)
	}
	if v, err = cl.Commit(ctx, "a", 1, parts, "c1"); err != nil || len(v.Roots) != 1 {
		t.Fatalf("%+v %v", v, err)
	}
	if _, err := cl.Take(ctx, "b", "t2", holds); !errors.Is(err, errDecisionFenced) {
		t.Fatalf("b without the generation: %v", err)
	}
	_, err = transferRoot(rootTransferConfig{Source: a.cfg, Dest: b.cfg, Kind: fileTreeKind, ID: id, Generation: 1, Workers: 1})
	mustOK(t, err)
	g2a := tree(a, id, "two, by a") // a's own, not committed
	if v, err = cl.Take(ctx, "b", "t2", holds); err != nil || v.Epoch != 2 || v.Writer != "b" {
		t.Fatalf("%+v %v", v, err)
	}
	if v, err = cl.Take(ctx, "b", "t2", holds); err != nil || v.Epoch != 2 { // the same change again: once
		t.Fatalf("again: %+v %v", v, err)
	}
	if _, err := cl.Commit(ctx, "a", 1, []PoolPart{g2a}, "c2"); !errors.Is(err, errDecisionFenced) {
		t.Fatalf("the old writer: %v", err)
	}
	g2b := tree(b, id, "two, by b")
	if v, err = cl.Commit(ctx, "b", 2, []PoolPart{g2b}, "c3"); err != nil {
		t.Fatal(err)
	}
	if got := v.root("tree", id); got == nil || *got != g2b || g2a == g2b {
		t.Fatalf("selected %+v, b's %+v, a's %+v", got, g2b, g2a)
	}
	if err := holds(v.member("a"), v.Roots); err == nil { // a has its own generation 2
		t.Fatal("a holds b's generation")
	}
	if _, err := cl.Commit(ctx, "b", 2, []PoolPart{g1}, "c4"); !errors.Is(err, errDecision) {
		t.Fatalf("back to an older generation: %v", err)
	}

	// A minority away: decisions go on. A majority away: nothing is decided, and the client says it does not know.
	c.set(true, nil)
	other := newUUIDv7()
	g := tree(b, other, "x")
	if _, err := cl.Commit(ctx, "b", 2, []PoolPart{g}, "c5"); err != nil {
		t.Fatal(err)
	}
	a.set(true, nil)
	short, stop := context.WithTimeout(ctx, 3*time.Second)
	defer stop()
	if _, err := cl.Read(short); err == nil {
		t.Fatal("decided without a majority")
	}
	a.set(false, nil)
	c.set(false, nil)
	v, err = cl.Read(ctx)
	mustOK(t, err)
	if v.Version != 6 || len(v.Roots) != 2 || v.Epoch != 2 {
		t.Fatalf("%+v", v)
	}
	// Another store at a member's address is not counted.
	d := df180Serve(t, "d")
	bad := cfg
	bad.Members = slices.Clone(cfg.Members)
	bad.Members[2].Endpoint = d.cfg.Endpoint
	cl2, err := NewDecisionClient(bad, base, nil)
	mustOK(t, err)
	a.set(true, nil)
	if _, err := cl2.Read(short); err == nil {
		t.Fatal("a stranger made the majority")
	}
	a.set(false, nil)
	t.Logf("stats: %+v", cl.Stats())
}
