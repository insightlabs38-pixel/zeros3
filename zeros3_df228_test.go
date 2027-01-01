package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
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
	over   sync.RWMutex // held by a message while a member answers it
	ended  bool         // the test is over: messages are lost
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
	// A client goes on with the answers of a majority: the message to the last member may still be on its way when a test ends, and write into a
	// directory that is being removed. Runs before the stores are closed.
	t.Cleanup(func() {
		x.over.Lock()
		x.ended = true
		x.over.Unlock()
	})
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

// roll says whether a message meets a chance per thousand, read with x.mu held.
func (x *df228Net) roll(per func() int) bool {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.rng.IntN(1000) < per()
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
		if down || x.roll(func() int { return x.lose }) {
			return DecisionReply{}, errDF228Lost
		}
		var in DecisionRequest
		if err := volJSON(b, &in); err != nil {
			return DecisionReply{}, err
		}
		x.over.RLock()
		if x.ended {
			x.over.RUnlock()
			return DecisionReply{}, errDF228Lost
		}
		res, err := s.DecisionAnswer(in)
		if x.roll(func() int { return x.twice }) { // a retry that got through as well
			res, err = s.DecisionAnswer(in)
		}
		x.over.RUnlock()
		x.wait()
		if err != nil {
			return DecisionReply{}, err
		}
		if x.roll(func() int { return x.loseReply }) {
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
						if cur == nil {
							t.Error("a change saw an empty register after init")
							return nil, errDF228Lost
						}
						next := *cur
						next.Body, _ = json.Marshal(append(df228Body(cur), o.change))
						return &next, nil
					})
				}
				o.end = time.Now()
				if o.err == nil && v == nil {
					t.Error("an operation succeeded with no value after init")
					o.err = errDF228Lost
				}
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

// ---- volumes with a live session in a transaction (section 16zx) ----

const df228Blk = 64 << 10

func df228At(t *testing.T, s *Store, vol string, gen uint64, off int64, n int) string {
	t.Helper()
	rd, err := s.VolumeOpenReader(vol, gen)
	mustOK(t, err)
	defer rd.Close()
	b := make([]byte, n)
	_, err = rd.ReadAt(b, off)
	mustOK(t, err)
	return string(b)
}

func df228SessAt(t *testing.T, d *VolumeSession, off int64, n int) string {
	t.Helper()
	b := make([]byte, n)
	_, err := d.ReadAt(b, off)
	mustOK(t, err)
	return string(b)
}

func df228SessWrite(t *testing.T, d *VolumeSession, off int64, x string) {
	t.Helper()
	_, err := d.WriteAt([]byte(x), off)
	mustOK(t, err)
}

// A volume open in a session takes part: the generation has every edit that returned before, flushed or not, with the
// transaction's own ranges over them; the session goes on from it. A stale expectation, a from that would drop edits and a
// failed condition leave the session as it was.
func TestDF228Session(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	mustOK(t, s.CreateBucket("b"))
	r, err := s.VolumeCreate(64*df228Blk, VolumeGeometry{})
	mustOK(t, err)
	vol := r.Volume
	d, err := s.VolumeOpenSession(vol, 0, [16]byte{7})
	mustOK(t, err)
	defer d.Close()
	df228SessWrite(t, d, 0, "flushed")
	mustOK(t, d.Flush())
	df228SessWrite(t, d, df228Blk, "only in memory")
	ctx := context.Background()
	txn := func(q TransactionRequest) (TransactionResult, error) {
		q.Version = 2
		return s.Transact(ctx, q)
	}
	ptr := func(x string) TransactionChange { return df204Obj("ptr", x) }
	res, err := txn(TransactionRequest{Do: []TransactionChange{ptr("2")}, Roots: []TransactionRoot{{Volume: vol, Expect: 1, Write: []TransactionWrite{df204Write(2*df228Blk, "txn")}}}})
	mustOK(t, err)
	if len(res.Roots) != 1 || res.Roots[0].Generation != 2 {
		t.Fatalf("%+v", res)
	}
	for _, c := range []struct {
		off  int64
		want string
	}{{0, "flushed"}, {df228Blk, "only in memory"}, {2 * df228Blk, "txn"}} {
		if got := df228At(t, s, vol, 2, c.off, len(c.want)); got != c.want {
			t.Fatalf("generation 2 at %d: %q", c.off, got)
		}
		if got := df228SessAt(t, d, c.off, len(c.want)); got != c.want {
			t.Fatalf("the session at %d: %q", c.off, got)
		}
	}
	seq := d.Info().Sequence
	if i := d.Info(); i.Generation != 2 || i.Durable != seq {
		t.Fatalf("%+v", i)
	}
	df228SessWrite(t, d, 0, "after   ")
	g3, _, err := d.Publish()
	mustOK(t, err)
	if g3.Gen != 3 || df228At(t, s, vol, 3, 0, 8) != "after   " || df228At(t, s, vol, 3, 2*df228Blk, 3) != "txn" {
		t.Fatalf("generation %d", g3.Gen)
	}
	// Refusals: the session is as it was.
	df228SessWrite(t, d, 0, "pending ")
	if _, err := txn(TransactionRequest{Roots: []TransactionRoot{{Volume: vol, Expect: 2, Write: []TransactionWrite{df204Write(0, "x")}}}}); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("stale: %v", err)
	}
	if _, err := txn(TransactionRequest{Roots: []TransactionRoot{{Volume: vol, Expect: 3, From: &TransactionFrom{ID: vol, Generation: 1}}}}); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("from over edits: %v", err)
	}
	no := false
	if _, err := txn(TransactionRequest{If: []TransactionCondition{{Object: "s3://b/ptr", Exists: &no}},
		Roots: []TransactionRoot{{Volume: vol, Expect: 3, Write: []TransactionWrite{df204Write(3*df228Blk, "never")}}}}); !errors.Is(err, errTransactionCond) {
		t.Fatalf("condition: %v", err)
	}
	if got := df228SessAt(t, d, 0, 8); got != "pending " || df228SessAt(t, d, 3*df228Blk, 5) != "\x00\x00\x00\x00\x00" || d.Info().Generation != 3 {
		t.Fatalf("after refusals: %q %+v", got, d.Info())
	}
	if gens, _ := s.VolumeGenerations(vol); !slices.Equal(gens, []uint64{1, 2, 3}) {
		t.Fatal(gens)
	}
	g4, _, err := d.Publish()
	mustOK(t, err)
	if g4.Gen != 4 || df228At(t, s, vol, 4, 0, 8) != "pending " {
		t.Fatal(g4.Gen)
	}
	// from, with nothing pending: the session shows the older state at once.
	res, err = txn(TransactionRequest{Do: []TransactionChange{ptr("5")}, Roots: []TransactionRoot{{Volume: vol, Expect: 4, From: &TransactionFrom{ID: vol, Generation: 2}}}})
	mustOK(t, err)
	if got := df228SessAt(t, d, 0, 7); got != "flushed" || d.Info().Generation != 5 {
		t.Fatalf("after from: %q %+v", got, d.Info())
	}
	df228SessWrite(t, d, 4*df228Blk, "goes on")
	mustOK(t, d.Flush())
	mustOK(t, d.Close())
	if df228At(t, s, vol, 6, 4*df228Blk, 7) != "goes on" || df228At(t, s, vol, 6, 0, 7) != "flushed" {
		t.Fatal("the close after")
	}
}

// Crash images at the moments of a transaction over a session: before its decision the volume is at its head with what was
// flushed; after it, at the new generation, and a reopened session knows the edits that the generation holds.
func TestDF228SessionCrash(t *testing.T) {
	for _, point := range []string{hookRootTxnStaged, hookRootTxnDecided, hookRootTxnInstalled} {
		t.Run(point, func(t *testing.T) {
			dir := t.TempDir() + "/s"
			s := df163Open(t, dir)
			mustOK(t, s.CreateBucket("b"))
			r, err := s.VolumeCreate(16*df228Blk, VolumeGeometry{})
			mustOK(t, err)
			vol := r.Volume
			d, err := s.VolumeOpenSession(vol, 0, [16]byte{9})
			mustOK(t, err)
			df228SessWrite(t, d, 0, "flushed")
			mustOK(t, d.Flush())
			df228SessWrite(t, d, df228Blk, "unflushed")
			seq := d.Info().Sequence
			image := ""
			testHook = func(p string) {
				if p == point && image == "" {
					image = t.TempDir() + "/c"
					mustOK(t, os.CopyFS(image, os.DirFS(dir)))
					os.Remove(image + "/LOCK")
				}
			}
			_, err = s.Transact(context.Background(), TransactionRequest{Version: 2, Do: []TransactionChange{df204Obj("ptr", "2")},
				Roots: []TransactionRoot{{Volume: vol, Expect: 1, Write: []TransactionWrite{df204Write(2*df228Blk, "txn")}}}})
			testHook = nil
			mustOK(t, err)
			mustOK(t, d.Close())
			c := df163Open(t, image)
			h, err := c.VolumeRootAt(vol, 0)
			mustOK(t, err)
			x, err := c.VolumeOpenSession(vol, 0, [16]byte{10})
			mustOK(t, err)
			who, last := x.Recovered()
			got := df228SessAt(t, x, 0, 7) + "|" + df228SessAt(t, x, 2*df228Blk, 3)
			mustOK(t, x.Close())
			if point == hookRootTxnStaged {
				if h.Gen != 1 || got != "flushed|\x00\x00\x00" || who != [16]byte{9} || last != 1 {
					t.Fatalf("not decided: generation %d, %q, %x %d", h.Gen, got, who[:1], last)
				}
				return
			}
			if h.Gen != 2 || got != "flushed|txn" || df228At(t, c, vol, 2, df228Blk, 9) != "unflushed" || who != [16]byte{9} || last != seq {
				t.Fatalf("decided: generation %d, %q, %x %d (want %d)", h.Gen, got, who[:1], last, seq)
			}
		})
	}
}

// Edits that run beside transactions: each generation has every edit that returned before the transaction began, and the
// session's last state has them all.
func TestDF228SessionBeside(t *testing.T) {
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	const blocks = 8
	r, err := s.VolumeCreate(2*blocks*df228Blk, VolumeGeometry{})
	mustOK(t, err)
	vol := r.Volume
	d, err := s.VolumeOpenSession(vol, 0, [16]byte{1})
	mustOK(t, err)
	var mu sync.Mutex
	acked := make([]int, blocks)
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := 1; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			b := i % blocks
			if _, err := d.WriteAt([]byte(fmt.Sprintf("%08d", i)), int64(b)*df228Blk); err != nil {
				t.Error(err)
				return
			}
			if i%5 == 0 {
				d.Flush()
			}
			mu.Lock()
			acked[b] = i
			mu.Unlock()
		}
	})
	gen := uint64(1)
	for k := range 30 {
		mu.Lock()
		before := slices.Clone(acked)
		mu.Unlock()
		res, err := s.Transact(context.Background(), TransactionRequest{Version: 2, Do: []TransactionChange{df204Obj("ptr", fmt.Sprint(k))},
			Roots: []TransactionRoot{{Volume: vol, Expect: d.Info().Generation, Write: []TransactionWrite{df204Write(int64(blocks+k%blocks)*df228Blk, fmt.Sprintf("t%07d", k))}}}})
		if errors.Is(err, errVolumeConflict) { // a checkpoint came between
			continue
		}
		mustOK(t, err)
		gen = res.Roots[0].Generation
		for b := range blocks {
			var n int
			n, _ = strconv.Atoi(df228At(t, s, vol, gen, int64(b)*df228Blk, 8))
			if n < before[b] {
				var all []string
				for x := range 2 * blocks {
					all = append(all, df228At(t, s, vol, gen, int64(x)*df228Blk, 8))
				}
				t.Fatalf("generation %d (k %d), block %d: %d, and %d had returned before; %q; before %v", gen, k, b, n, before[b], all, before)
			}
		}
	}
	close(stop)
	wg.Wait()
	last, _, err := d.Publish()
	mustOK(t, err)
	for b := range blocks {
		var n int
		n, _ = strconv.Atoi(df228At(t, s, vol, last.Gen, int64(b)*df228Blk, 8))
		if n != acked[b] {
			t.Fatalf("block %d: %d, acknowledged %d", b, n, acked[b])
		}
	}
	mustOK(t, d.Close())
	t.Logf("%d generations, last transaction made %d", last.Gen, gen)
}

// ---- trees with a writable mount in a transaction ----

func df228Files(t *testing.T, s *Store, tree string, gen uint64) map[string]string {
	t.Helper()
	st, err := df204Tree(s, tree, gen)
	mustOK(t, err)
	return st.files
}

// A tree mounted for writing takes part through the mount's writer: what the kernel handed over and was not committed
// yet is in the generation, under the operations; the mount goes on from it and does not remove it as one of its own.
// A refused transaction leaves the working state as it was, uncommitted writes included.
func TestDF228Mount(t *testing.T) {
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	w := df150New(t, s)
	df150Put(t, w, "f", []byte("one"))
	tree := df150Commit(t, w).Tree
	mustOK(t, w.Close())
	m := df161Mount(t, s, "tree:"+tree, MountOptions{Writable: true}).m
	df150Put(t, m.w, "unsaved", []byte("by the kernel"))
	ctx := context.Background()
	q := TransactionRequest{Version: 2, Do: []TransactionChange{df204Obj("ptr", "2")},
		Roots: []TransactionRoot{{Tree: tree, Expect: 1, Do: []FileTreeOp{df204Put("f", "two"), df204Put("new", "txn")}}}}
	res, err := s.Transact(ctx, q)
	mustOK(t, err)
	if g := res.Roots[0].Generation; g != 2 || !maps.Equal(df228Files(t, s, tree, 2), map[string]string{"f": "two", "new": "txn", "unsaved": "by the kernel"}) {
		t.Fatalf("generation %d: %v", g, df228Files(t, s, tree, 2))
	}
	df150Put(t, m.w, "later", []byte("x"))
	mustOK(t, m.commit())
	df150Put(t, m.w, "later", []byte("y"))
	mustOK(t, m.commit())
	mustOK(t, m.prune())
	if gens, _ := s.FileTreeGenerations(tree); !slices.Equal(gens, []uint64{1, 2, 4}) { // 3 was the mount's own
		t.Fatalf("generations %v", gens)
	}
	// Refused, after its operations were applied: everything is as before.
	df150Put(t, m.w, "pending", []byte("p"))
	no := false
	for _, bad := range []TransactionRequest{
		{If: []TransactionCondition{{Object: "s3://b/ptr", Exists: &no}}, Roots: []TransactionRoot{{Tree: tree, Expect: 4, Do: []FileTreeOp{df204Put("f", "never"), {Op: "remove", Path: "later"}}}}},
		{Roots: []TransactionRoot{{Tree: tree, Expect: 4, Do: []FileTreeOp{df204Put("f", "never"), {Op: "remove", Path: "none"}}}}},
		{Roots: []TransactionRoot{{Tree: tree, Expect: 3, Do: []FileTreeOp{df204Put("f", "never")}}}},
		{Roots: []TransactionRoot{{Tree: tree, Expect: 4, From: &TransactionFrom{ID: tree, Generation: 1}}}},
	} {
		bad.Version = 2
		if _, err := s.Transact(ctx, bad); err == nil {
			t.Fatal("it took effect")
		}
	}
	r, err := m.w.Commit()
	mustOK(t, err)
	if !maps.Equal(df228Files(t, s, tree, r.Gen), map[string]string{"f": "two", "new": "txn", "unsaved": "by the kernel", "later": "y", "pending": "p"}) {
		t.Fatalf("after refusals, generation %d: %v", r.Gen, df228Files(t, s, tree, r.Gen))
	}
	// The mount's own commits and the transaction's beside each other.
	var wg sync.WaitGroup
	stop := make(chan struct{})
	wg.Go(func() {
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			m.gate.RLock() // as a request at work
			f, err := m.w.OpenFile(fmt.Sprint("k", i%7), os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o644)
			if err == nil {
				_, err = f.WriteAt([]byte(fmt.Sprint(i)), 0)
				err = errors.Join(err, f.Close())
			}
			m.gate.RUnlock()
			if err != nil {
				t.Error(err)
				return
			}
			if i%3 == 0 {
				m.gate.RLock()
				m.commit()
				m.gate.RUnlock()
			}
		}
	})
	for k := range 20 {
		res, err := s.Transact(ctx, TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: tree, Expect: m.w.Head().Gen, Do: []FileTreeOp{df204Put("t", fmt.Sprint(k))}}}})
		if errors.Is(err, errVolumeConflict) {
			continue
		}
		mustOK(t, err)
		if got := df228Files(t, s, tree, res.Roots[0].Generation)["t"]; got != fmt.Sprint(k) {
			t.Fatalf("%d: %q", k, got)
		}
	}
	close(stop)
	wg.Wait()
	r, err = m.w.Commit()
	mustOK(t, err)
	rd, err := s.FileTreeOpenReader(tree, r.Gen)
	mustOK(t, err)
	mustOK(t, rd.Check())
	mustOK(t, rd.Close())
}

func TestDF228MountKernel(t *testing.T) { df161InNamespace(t, "transaction") }

// df228Kernel: a transaction changes files of a mounted tree that processes read and write through the kernel, which
// kept them in its caches; the kernel forgets what changed, and the processes see it and go on writing.
func df228Kernel(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	w := df150New(t, s)
	df150Put(t, w, "f", []byte("first content"))
	df150Put(t, w, "gone", []byte("x"))
	tree := df150Commit(t, w).Tree
	mustOK(t, w.Close())
	dir := t.TempDir()
	m := df161Mounted(t, s, "tree:"+tree, dir, MountOptions{Writable: true, Commit: time.Hour})
	read := func(name string) string {
		b, err := os.ReadFile(dir + "/" + name)
		if err != nil {
			return "error: " + err.Error()
		}
		return string(b)
	}
	if read("f") != "first content" || read("gone") != "x" { // now in the kernel's caches
		t.Fatal("before")
	}
	mustOK(t, os.WriteFile(dir+"/written", []byte("by a process"), 0o644))
	res, err := s.Transact(context.Background(), TransactionRequest{Version: 2, Do: []TransactionChange{df204Obj("ptr", "2")},
		Roots: []TransactionRoot{{Tree: tree, Expect: m.w.Head().Gen, Do: []FileTreeOp{df204Put("f", "the transaction's"), {Op: "remove", Path: "gone"}, df204Put("new", "n")}}}})
	mustOK(t, err)
	if got := df228Files(t, s, tree, res.Roots[0].Generation); got["written"] != "by a process" || got["f"] != "the transaction's" {
		t.Fatalf("%v", got)
	}
	for name, want := range map[string]string{"f": "the transaction's", "new": "n", "written": "by a process"} {
		if got := read(name); got != want {
			t.Fatalf("%s through the kernel: %q", name, got)
		}
	}
	if _, err := os.Stat(dir + "/gone"); !os.IsNotExist(err) {
		t.Fatal("a removed file is still there for the kernel:", err)
	}
	f, err := os.OpenFile(dir+"/f", os.O_WRONLY|os.O_APPEND, 0)
	mustOK(t, err)
	_, err = f.WriteString(", then more")
	mustOK(t, err)
	mustOK(t, f.Sync())
	mustOK(t, f.Close())
	if got := df228Files(t, s, tree, m.w.Head().Gen)["f"]; got != "the transaction's, then more" {
		t.Fatalf("after: %q", got)
	}
	mustOK(t, m.Shutdown())
	mustOK(t, m.Wait())
}

// Crash images of a transaction over a mounted tree: before the decision the tree is at its head; after it, at the
// generation with the kernel's uncommitted writes and the operations.
func TestDF228MountCrash(t *testing.T) {
	for _, point := range []string{hookRootTxnStaged, hookRootTxnDecided} {
		t.Run(point, func(t *testing.T) {
			dir := t.TempDir() + "/s"
			s := df163Open(t, dir)
			mustOK(t, s.CreateBucket("b"))
			w := df150New(t, s)
			df150Put(t, w, "f", []byte("one"))
			tree := df150Commit(t, w).Tree
			mustOK(t, w.Close())
			m := df161Mount(t, s, "tree:"+tree, MountOptions{Writable: true}).m
			df150Put(t, m.w, "unsaved", []byte("k"))
			image := ""
			testHook = func(p string) {
				if p == point && image == "" {
					image = t.TempDir() + "/c"
					mustOK(t, os.CopyFS(image, os.DirFS(dir)))
					os.Remove(image + "/LOCK")
				}
			}
			_, err := s.Transact(context.Background(), TransactionRequest{Version: 2, Do: []TransactionChange{df204Obj("ptr", "2")},
				Roots: []TransactionRoot{{Tree: tree, Expect: 1, Do: []FileTreeOp{df204Put("f", "two")}}}})
			testHook = nil
			mustOK(t, err)
			c := df163Open(t, image)
			gens, err := c.FileTreeGenerations(tree)
			mustOK(t, err)
			got := df228Files(t, c, tree, gens[len(gens)-1])
			want := map[string]string{"f": "two", "unsaved": "k"}
			if point == hookRootTxnStaged {
				want = map[string]string{"f": "one"}
			}
			if !maps.Equal(got, want) {
				t.Fatalf("generations %v: %v", gens, got)
			}
		})
	}
}

// ---- buckets with versions in transactions (section 16zq) ----

func df228Get(t *testing.T, s *Store, bucket, key string) string {
	t.Helper()
	_, man, err := s.HeadObject(bucket, key)
	mustOK(t, err)
	b, err := s.manifestBytes(man)
	mustOK(t, err)
	return string(b)
}

// df228VersionList is what S3 clients see of a key: version IDs and markers, newest first, and the current one's ID.
func df228VersionList(t *testing.T, s *Store, bucket, key string) string {
	t.Helper()
	rows, cur, err := s.ListVersions(bucket, key)
	mustOK(t, err)
	var out []string
	if cur != nil {
		out = append(out, "cur:"+cur.manifestUUID)
	}
	for _, r := range slices.Backward(rows) {
		if !versionShown(r) {
			continue
		}
		if versionMarker(r) {
			out = append(out, "marker:"+r.versionID)
		} else {
			out = append(out, "v:"+r.versionID)
		}
	}
	return strings.Join(out, " ")
}

// A transaction over a bucket with versions leaves what the single operations would: what it replaces stays as the version
// it was, removals leave markers, copies are versions of their own. Replay after a reopen gives the same; a marker can be
// deleted by its ID to bring the object back.
func TestDF228Versions(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	for _, b := range []string{"v", "plain"} {
		mustOK(t, s.CreateBucket(b))
	}
	mustOK(t, s.KeepVersions("v"))
	put := func(b, k, x string) string {
		e, err := s.PutObject(b, k, []byte(x), "", nil)
		mustOK(t, err)
		return e.manifestUUID
	}
	a1, b1, _ := put("v", "a", "a1"), put("v", "b", "b1"), put("v", "d", "d1")
	put("plain", "y", "y1")
	res, err := s.Transact(context.Background(), TransactionRequest{Do: []TransactionChange{
		{Put: "s3://v/a", Text: df188Text("a2")},
		{Move: "s3://v/b", To: "s3://v/c"},
		{Delete: "s3://v/d"},
		{Copy: "s3://v/a", To: "s3://plain/x"},
		{Copy: "s3://plain/y", To: "s3://v/e"},
	}})
	mustOK(t, err)
	if res.Markers != 2 || res.Objects[0].VersionID == a1 {
		t.Fatalf("%+v", res)
	}
	a2 := res.Objects[0].VersionID
	_, c, err := s.ListVersions("v", "c")
	mustOK(t, err)
	_, e, err := s.ListVersions("v", "e")
	mustOK(t, err)
	if c.manifestUUID == b1 || df228Get(t, s, "v", "c") != "b1" || df228Get(t, s, "v", "e") != "y1" || df228Get(t, s, "plain", "x") != "a1" {
		t.Fatal("contents")
	}
	got := map[string]string{}
	for _, k := range []string{"a", "b", "c", "d", "e"} {
		got[k] = df228VersionList(t, s, "v", k)
	}
	for k, w := range map[string]string{"a": "cur:" + a2 + " v:" + a1, "c": "cur:" + c.manifestUUID, "e": "cur:" + e.manifestUUID} {
		if got[k] != w {
			t.Fatalf("%s: %s, want %s", k, got[k], w)
		}
	}
	for _, k := range []string{"b", "d"} {
		if f := strings.Fields(got[k]); len(f) != 2 || !strings.HasPrefix(f[0], "marker:") || !strings.HasPrefix(f[1], "v:") {
			t.Fatalf("%s: %s", k, got[k])
		}
	}
	if !strings.HasSuffix(got["b"], " v:"+b1) {
		t.Fatal(got["b"])
	}
	if _, err := s.Transact(context.Background(), TransactionRequest{Do: []TransactionChange{{Put: "s3://plain/z", Text: df188Text("z")}}}); err != nil {
		t.Fatal(err)
	}
	if l := df228VersionList(t, s, "plain", "x"); strings.Contains(l, "v:") { // a bucket without versions is as before
		t.Fatal(l)
	}
	// The same after replay.
	mustOK(t, s.Close())
	s = df163Open(t, dir)
	for k, w := range got {
		if g := df228VersionList(t, s, "v", k); g != w {
			t.Fatalf("after a reopen %s: %s, was %s", k, g, w)
		}
	}
	// A marker deleted by its ID: the object is back, as the version it was.
	marker := strings.TrimPrefix(strings.Fields(got["b"])[0], "marker:")
	l := newDF196Lab(t, s)
	l.want(204, "DELETE", "/v/b?versionId="+marker, "")
	if h, body := l.want(200, "GET", "/v/b", ""); body != "b1" || h.Get("x-amz-version-id") != b1 {
		t.Fatal(h, body)
	}
}

// ---- grouped journal frames (J2) and transactions over trees and volumes ----

// A store with grouped journal frames takes trees and volumes in transactions: decided, a crash image at any point is
// completed by the next open, and before the decision forgotten.
func TestDF228Grouped(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	for _, point := range []string{"", hookRootTxnStaged, hookRootTxnDecided, hookRootTxnInstalled} {
		t.Run(cmp.Or(point, "whole"), func(t *testing.T) {
			dir := t.TempDir() + "/s"
			s, m := df204Open(t, dir)
			if s.journal.group == nil {
				t.Fatal("not a grouped journal")
			}
			tree, vol := df204Pair(t, s, m)
			before := m.clone()
			q := TransactionRequest{Do: []TransactionChange{df204Obj("now", "2")}, Roots: []TransactionRoot{{Tree: tree, Expect: 1, Do: []FileTreeOp{df204Put("n", "2")}},
				{Volume: vol, Expect: 1, Write: []TransactionWrite{df204Write(0, "2")}}}}
			image := ""
			testHook = func(p string) {
				if p == point && image == "" {
					image = t.TempDir() + "/c"
					mustOK(t, os.CopyFS(image, os.DirFS(dir)))
					os.Remove(image + "/LOCK")
				}
			}
			df204Do(t, s, m, q)
			testHook = nil
			df204Check(t, "done", s, m)
			mustOK(t, s.Close())
			s = df163Open(t, dir)
			df204Check(t, "reopened", s, m)
			if point == "" {
				return
			}
			c := df163Open(t, image)
			want := m
			if point == hookRootTxnStaged {
				want = before
			}
			df204Check(t, "crash image", c, want)
		})
	}
}

// A client that reaches a minority decides nothing and reads nothing, while the majority goes on; and a writer of an earlier
// epoch is fenced even when the same member became the writer again.
func TestDF228Partition(t *testing.T) {
	x := df228Cluster(t, 3, 5)
	cfg := x.config("part")
	ctx := context.Background()
	a, b := x.client(cfg), x.client(cfg)
	_, err := a.Init(ctx)
	mustOK(t, err)
	_, err = a.Take(ctx, "m0", "t1", nil)
	mustOK(t, err)
	inner := a.ask
	a.ask = func(ctx context.Context, i int, req DecisionRequest) (DecisionReply, error) {
		if i != 0 { // a cannot reach m1 and m2: silence, so that m0's answer comes first
			<-ctx.Done()
			return DecisionReply{}, errDF228Lost
		}
		return inner(ctx, i, req)
	}
	short, stop := context.WithTimeout(ctx, time.Second)
	defer stop()
	if _, err := a.Commit(short, "m0", 1, nil, "minority"); !errors.Is(err, errDecisionUnknown) {
		t.Fatalf("a change decided by one member of three: %v", err)
	}
	// Accepted by m0 alone, the change is not decided; whether it takes effect is up to the next majority (it does when
	// m0 answers b's prepare first), and either way all who read after b agree.
	v, err := b.Take(ctx, "m1", "t2", nil)
	mustOK(t, err)
	if w, err := x.client(cfg).Read(ctx); err != nil || w.Version != v.Version || w.has("minority") != v.has("minority") {
		t.Fatalf("read after the take: %v %v", w, err)
	}
	if _, err := a.Read(short); err == nil {
		t.Fatal("a read from one member of three")
	}
	// Promised by all, accepted by one: not decided.
	a.ask = func(ctx context.Context, i int, req DecisionRequest) (DecisionReply, error) {
		if i != 0 && req.Op == "accept" {
			<-ctx.Done()
			return DecisionReply{}, errDF228Lost
		}
		return inner(ctx, i, req)
	}
	short2, stop2 := context.WithTimeout(ctx, time.Second)
	defer stop2()
	if _, err := a.Commit(short2, "m1", 2, nil, "accepted-once"); !errors.Is(err, errDecisionUnknown) {
		t.Fatalf("a change accepted by one member of three: %v", err)
	}
	if _, err := b.Take(ctx, "m0", "t3", nil); err != nil { // m0 again, at epoch 3
		t.Fatal(err)
	}
	if _, err := b.Commit(ctx, "m0", 1, nil, "stale"); !errors.Is(err, errDecisionFenced) {
		t.Fatalf("the writer of epoch 1: %v", err)
	}
	if v, err := b.Commit(ctx, "m0", 3, nil, "now"); err != nil || v.Epoch != 3 {
		t.Fatal(v, err)
	}
}

// FuzzDF228State: an acceptor's state file either parses to what encodes back to the same bytes or is refused, and a
// register value taken from any JSON is checked without a panic.
func FuzzDF228State(f *testing.F) {
	group := strings.Repeat("a", 64)
	good := &decisionState{Format: decisionFormat, Name: "g", Group: group, Store: "s",
		Promised: DecisionBallot{N: 3, By: "p"}, Accepted: DecisionBallot{N: 2, By: "p"},
		Value: json.RawMessage(`{"format":"` + decisionFormat + `","name":"g","group":"` + group + `","version":1,"members":[{"name":"m0"}],"writer":"m0","roots":[{"kind":"tree","id":"t","generation":1}]}`)}
	b, err := encodeDecisionState(good)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(b)
	f.Add(b[:len(b)-1])
	f.Add([]byte(decisionMagic))
	f.Add([]byte(nil))
	f.Fuzz(func(t *testing.T, b []byte) {
		if st, err := parseDecisionState(b); err == nil {
			again, err := encodeDecisionState(st)
			if err != nil {
				t.Fatal(err)
			}
			st2, err := parseDecisionState(again)
			if err != nil || st2.Name != st.Name || st2.Promised != st.Promised || st2.Accepted != st.Accepted {
				t.Fatalf("not stable: %v", err)
			}
			if third, err := encodeDecisionState(st2); err != nil || string(third) != string(again) {
				t.Fatalf("encoding not stable: %v", err)
			}
			var v Decision
			if json.Unmarshal(st.Value, &v) == nil {
				_ = v.check(st.Name, st.Group)
			}
		}
		var v Decision // the bytes as a value, without the frame
		if json.Unmarshal(b, &v) == nil {
			_ = v.check("g", group)
		}
	})
}
