package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df216Consumers makes n consumers of random boxes: some ask for what another asks for (a replica), some for a part of
// it, some for something else. Priorities are random.
func df216Consumers(rng *rand.Rand, state df162State, n int) []CheckpointConsumer {
	var out []CheckpointConsumer
	for k := range n {
		c := CheckpointConsumer{Name: fmt.Sprintf("rank%d", k), Priority: rng.IntN(3) - 1}
		switch {
		case k > 0 && rng.IntN(3) == 0: // a replica of an earlier one
			c.Tensors = slices.Clone(out[rng.IntN(k)].Tensors)
		case rng.IntN(5) == 0:
			c.Match = `^layers\.[` + fmt.Sprint(rng.IntN(7)) + `-6]\.`
		default:
			for i := range 1 + rng.IntN(9) {
				x := state[rng.IntN(len(state))]
				r0, c0 := rng.IntN(x.shape[0]), rng.IntN(x.shape[1])
				r1, c1 := r0+rng.IntN(x.shape[0]-r0+1), c0+rng.IntN(x.shape[1]-c0+1)
				b := CheckpointBox{Name: x.name, As: fmt.Sprintf("b%d", i), From: []int64{int64(r0), int64(c0)}, To: []int64{int64(r1), int64(c1)}}
				if rng.IntN(4) == 0 {
					b.From, b.To = nil, nil
				}
				c.Tensors = append(c.Tensors, b)
			}
		}
		out = append(out, c)
	}
	return out
}

// df216Alone is what each consumer gets by itself.
func df216Alone(t testing.TB, c *CheckpointReader, cons []CheckpointConsumer) map[string][]byte {
	t.Helper()
	want := map[string][]byte{}
	for _, x := range cons {
		var boxes []ckBox
		var err error
		if len(x.Tensors) > 0 {
			boxes, err = c.Boxes(x.Tensors)
		} else {
			match, _ := ckMatch(x.Match, x.Format)
			boxes, err = c.Match(match)
		}
		mustOKTB(t, err)
		var b bytes.Buffer
		mustOKTB(t, c.WriteSafetensors(&b, boxes, nil))
		want[x.Name] = b.Bytes()
	}
	return want
}

func df216Group(t testing.TB, c *CheckpointReader, cons []CheckpointConsumer, budget int64) (map[string][]byte, CheckpointGroup) {
	t.Helper()
	bufs, w := map[string]*bytes.Buffer{}, map[string]io.Writer{}
	for _, x := range cons {
		bufs[x.Name] = &bytes.Buffer{}
		w[x.Name] = bufs[x.Name]
	}
	d, err := c.WriteGroup(cons, budget, w)
	mustOKTB(t, err)
	got := map[string][]byte{}
	for n, b := range bufs {
		got[n] = b.Bytes()
	}
	return got, d
}

func df216Same(t testing.TB, what string, got, want map[string][]byte) {
	t.Helper()
	for n, b := range want {
		if !bytes.Equal(got[n], b) {
			t.Fatalf("%s: consumer %s: %d bytes, want %d", what, n, len(got[n]), len(b))
		}
	}
	if len(got) != len(want) {
		t.Fatalf("%s: %d consumers, want %d", what, len(got), len(want))
	}
}

// TestDF216Groups: in every layout, plain and woven, and for any budget, every consumer of a group gets exactly the file
// that its boxes give alone; what several consumers need is read once if the budget holds it.
func TestDF216Groups(t *testing.T) {
	rng := rand.New(rand.NewPCG(216, 1))
	state := df162Make(rng)
	s := df163Open(t, t.TempDir())
	host, id := t.TempDir(), ""
	for n, kind := range []int{0, 5, 8, 9, 1} { // woven from the second on
		res, err := s.CheckpointSave(state.layout(t, host, kind), id, 0, nil, false, false)
		mustOK(t, err)
		id = res.Root.Tree
		c, err := s.CheckpointOpen(id, uint64(n+1))
		mustOK(t, err)
		for round := range 8 {
			cons := df216Consumers(rng, state, 1+rng.IntN(9))
			want := df216Alone(t, c, cons)
			budget := []int64{1 << 30, 64 << 10, 1 << 20, 1}[round%4]
			got, d := df216Group(t, c, cons, budget)
			what := fmt.Sprintf("layout %d round %d budget %d", kind, round, budget)
			df216Same(t, what, got, want)
			if d.Read < d.Planned || d.Read != d.Planned+d.Reread || budget == 1<<30 && d.Reread != 0 || d.Planned > d.Demand && d.Demand > 0 {
				t.Fatalf("%s: %+v", what, d)
			}
			for _, x := range d.Consumers {
				if x.State != "done" || x.Sent != int64(len(want[x.Name])) || x.Size != x.Sent {
					t.Fatalf("%s: %+v", what, x)
				}
			}
		}
		// Replicas of everything: read once, whatever their number.
		all := []CheckpointConsumer{{Name: "a", CheckpointRequest: CheckpointRequest{Match: "."}}, {Name: "b", CheckpointRequest: CheckpointRequest{Match: "."}},
			{Name: "c", CheckpointRequest: CheckpointRequest{Match: "."}, Priority: -5}}
		got, d := df216Group(t, c, all, 1<<30)
		df216Same(t, "replicas", got, df216Alone(t, c, all))
		if d.Demand != 3*d.Planned || d.Read != d.Planned {
			t.Fatalf("replicas: %+v", d)
		}
		mustOK(t, c.Close())
	}
	if n := len(s.vols.readers); n != 0 {
		t.Errorf("%d generations are still held", n)
	}
}

// df216Writer gives its bytes to an inner writer, and can wait before its first write and fail after some bytes.
type df216Writer struct {
	bytes.Buffer
	before chan struct{} // closed: may write
	fail   int           // > 0: fail after so many bytes
	n      atomic.Int64  // written
}

func (w *df216Writer) Write(p []byte) (int, error) {
	if w.before != nil {
		<-w.before
	}
	if w.fail > 0 && w.Len()+len(p) > w.fail {
		return 0, errors.New("the consumer went away")
	}
	n, err := w.Buffer.Write(p)
	w.n.Add(int64(n))
	return n, err
}

// TestDF216Slow: a consumer that does not take its bytes holds nobody back, a consumer that goes away gives up what it
// needed, and the budget is kept but for the units being copied.
func TestDF216Slow(t *testing.T) {
	rng := rand.New(rand.NewPCG(216, 2))
	state := df162Make(rng)
	s := df163Open(t, t.TempDir())
	res, err := s.CheckpointSave(state.layout(t, t.TempDir(), 9), "", 0, nil, false, false) // 2 x 2 ranks
	mustOK(t, err)
	c, err := s.CheckpointOpen(res.Root.Tree, 0)
	mustOK(t, err)
	defer c.Close()
	all := CheckpointRequest{Match: "."}
	cons := []CheckpointConsumer{{Name: "slow", CheckpointRequest: all}, {Name: "gone", CheckpointRequest: all}}
	for k := range 4 {
		cons = append(cons, CheckpointConsumer{Name: fmt.Sprint("fast", k), CheckpointRequest: all})
	}
	want := df216Alone(t, c, cons)[cons[0].Name]
	wait := make(chan struct{})
	w := map[string]io.Writer{}
	ws := map[string]*df216Writer{}
	for _, x := range cons {
		ws[x.Name] = &df216Writer{}
		w[x.Name] = ws[x.Name]
	}
	ws["slow"].before, ws["gone"].fail = wait, len(want)/3
	var fast sync.WaitGroup
	fast.Add(4)
	for k := range 4 {
		f := ws[fmt.Sprint("fast", k)]
		go func() { // the slow one may begin when every fast one has its whole file
			for f.n.Load() < int64(len(want)) {
				time.Sleep(time.Millisecond)
			}
			fast.Done()
		}()
	}
	go func() { fast.Wait(); close(wait) }()
	const budget = 256 << 10
	d, err := c.WriteGroup(cons, budget, w)
	if err == nil || !strings.Contains(err.Error(), "went away") {
		t.Fatalf("want the error of the consumer that went away: %v", err)
	}
	for n, x := range ws {
		if n != "gone" && !bytes.Equal(x.Bytes(), want) {
			t.Fatalf("%s: %d bytes, want %d", n, x.Len(), len(want))
		}
	}
	states := map[string]string{}
	for _, x := range d.Consumers {
		states[x.Name] = x.State
	}
	if d.Reread == 0 || states["gone"] != "gone" || states["slow"] != "done" {
		t.Errorf("%+v %v", d, states)
	}
	// What a consumer copies from may stand beyond the budget: a piece of each, at most.
	g, err := c.ckPlan(cons, budget)
	mustOK(t, err)
	most := int64(0)
	for _, k := range g.cons {
		for _, p := range k.pieces {
			n := int64(0)
			for _, u := range p.units {
				n += g.units[u].hi - g.units[u].lo
			}
			most = max(most, n)
		}
	}
	g.close()
	if d.Peak > budget+int64(len(cons))*most {
		t.Errorf("held %d bytes; budget %d, pieces up to %d", d.Peak, budget, most)
	}
}

// TestDF216Session: a group over the wire. Consumers come by their own requests, one goes on after an interruption,
// one is given up before it comes; the group holds its generation, which stays deletable after it has ended; another
// owner sees nothing of it.
func TestDF216Session(t *testing.T) {
	rng := rand.New(rand.NewPCG(216, 3))
	state := df162Make(rng)
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	host := t.TempDir()
	res, err := s.CheckpointSave(state.layout(t, host, 5), "", 0, nil, false, false)
	mustOK(t, err)
	id := res.Root.Tree
	_, err = s.CheckpointSave(state.layout(t, host, 8), id, 0, nil, false, false)
	mustOK(t, err)
	c, err := s.CheckpointOpen(id, 1) // an older generation
	mustOK(t, err)
	cons := df216Consumers(rng, state, 5)
	cons = append(cons, CheckpointConsumer{Name: "late", CheckpointRequest: CheckpointRequest{Match: "."}})
	cons[0].Tensors, cons[0].Match = nil, "" // the one that is cut: larger than what sockets hold, so that the server sees the cut
	for i := range 12 {
		for _, x := range state {
			cons[0].Tensors = append(cons[0].Tensors, CheckpointBox{Name: x.name, As: fmt.Sprint(x.name, i)})
		}
	}
	want := df216Alone(t, c, cons)
	mustOK(t, c.Close())
	d, err := openCheckpointGroup(cfg, id, 1, &CheckpointGroupRequest{Consumers: cons, BufferMiB: 4, Wait: 2})
	mustOK(t, err)
	if d.Generation != 1 || len(d.Consumers) != len(cons) || d.Group == "" {
		t.Fatalf("%+v", d)
	}
	if err := s.FileTreeDeleteGeneration(id, 1); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("a generation that a group reads was deleted: %v", err)
	}
	got := map[string][]byte{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, x := range cons[:5] {
		wg.Go(func() {
			var b bytes.Buffer
			cut := x.Name == cons[0].Name
			ctx, stop := context.WithCancel(context.Background())
			defer stop()
			w := io.Writer(&b)
			if cut { // the first request ends after a third
				w = &df216Cut{w: &b, n: len(want[x.Name]) / 3, stop: stop}
			}
			n, err := fetchCheckpointConsumer(ctx, cfg, d.Group, x.Name, 0, w)
			if cut {
				if err == nil {
					t.Errorf("an interrupted request ended well")
				}
				for i := 0; ; i++ { // it has fallen behind, and keeps what it needs
					st, err := describeCheckpointGroup(cfg, d.Group)
					mustOKTB(t, err)
					if j := slices.IndexFunc(st.Consumers, func(c CheckpointGroupConsumer) bool { return c.Name == x.Name }); st.Consumers[j].State == "waiting" {
						break
					} else if i == 200 {
						t.Errorf("an interrupted consumer is %s", st.Consumers[j].State)
						break
					}
					time.Sleep(5 * time.Millisecond)
				}
				_, err = fetchCheckpointConsumer(context.Background(), cfg, d.Group, x.Name, n, &b)
			}
			mustOKTB(t, err)
			mu.Lock()
			got[x.Name] = b.Bytes()
			mu.Unlock()
		})
	}
	wg.Wait()
	delete(want, "late")
	df216Same(t, "over the wire", got, want)
	// The same consumer twice at once, a consumer that is not there, groups of nobody and of nonsense.
	for _, x := range []struct {
		method, query string
		status        int
	}{
		{"GET", ckGroupQuery(d.Group, "nobody"), 404},
		{"GET", ckGroupQuery(newUUIDv7(), ""), 404},
		{"GET", ckGroupQuery(d.Group, "") + "&tree=" + id, 400},
		{"POST", ckQuery(id, 1) + "&group=2", 400},
		{"PUT", ckGroupQuery(d.Group, ""), 404},
	} {
		if r := df178Do(t, cfg, x.method, x.query, []byte(`{}`), nil); r.status != x.status {
			t.Errorf("%s %s: %d %s, want %d", x.method, x.query, r.status, r.body, x.status)
		}
	}
	for _, body := range []string{`{}`, `{"consumers":[{"name":"a/b","match":"."}]}`, `{"consumers":[{"name":"a","match":"."},{"name":"a","match":"."}]}`,
		`{"consumers":[{"name":"a","match":"("}]}`, `{"consumers":[{"name":"a","tensors":[{"name":"none"}]}]}`, `{"consumers":[{"name":"a"}],"buffer_mib":2}`,
		`{"consumers":[{"name":"a"}],"wait_seconds":100000}`, `{"consumers":[{"name":"a"}],"other":1}`} {
		if r := df178Do(t, cfg, "POST", ckQuery(id, 1)+"&group=1", []byte(body), nil); r.status != 400 {
			t.Errorf("%s: %d %s", body, r.status, r.body)
		}
	}
	if r := df178Do(t, cfg, "DELETE", ckGroupQuery(d.Group, "late"), nil, nil); r.status != 204 {
		t.Fatal(r.status)
	}
	st, err := describeCheckpointGroup(cfg, d.Group)
	mustOK(t, err)
	for _, x := range st.Consumers {
		if x.State != map[bool]string{true: "gone", false: "done"}[x.Name == "late"] {
			t.Errorf("%+v", x)
		}
	}
	// Nobody reads for the group's wait: it ends, and its generation can go.
	for i := 0; ; i++ {
		if _, err := describeCheckpointGroup(cfg, d.Group); err != nil {
			var no *peerRefusal
			if !errors.As(err, &no) || no.status != 404 {
				t.Fatal(err)
			}
			break
		}
		if i > 100 {
			t.Fatal("the group did not end")
		}
		time.Sleep(100 * time.Millisecond)
	}
	mustOK(t, s.FileTreeDeleteGeneration(id, 1))
	// A group that is ended while a consumer reads: that consumer is cut off; the store's groups end with it.
	d, err = openCheckpointGroup(cfg, id, 0, &CheckpointGroupRequest{Consumers: cons[:2], BufferMiB: 4})
	mustOK(t, err)
	if r := df178Do(t, cfg, "DELETE", ckGroupQuery(d.Group, ""), nil, nil); r.status != 204 {
		t.Fatal(r.status)
	}
	if _, err := fetchCheckpointConsumer(context.Background(), cfg, d.Group, cons[0].Name, 0, io.Discard); err == nil {
		t.Fatal("an ended group was read")
	}
	_, err = openCheckpointGroup(cfg, id, 0, &CheckpointGroupRequest{Consumers: cons[:2], BufferMiB: 4})
	mustOK(t, err)
	if n := len(s.ckGroups.m); n != 1 {
		t.Fatal(n)
	}
	s.ckGroups.closeAll(s)
	if n := len(s.vols.readers); n != 0 || s.ckGroups.budget != 0 {
		t.Errorf("%d generations are still held, %d bytes of budget", n, s.ckGroups.budget)
	}
}

// df216Cut passes on n bytes and then ends the request.
type df216Cut struct {
	w    io.Writer
	n    int
	stop func()
}

func (c *df216Cut) Write(p []byte) (int, error) {
	if c.n <= 0 {
		c.stop()
		return 0, context.Canceled
	}
	k := min(len(p), c.n)
	c.n -= k
	c.w.Write(p[:k])
	if k < len(p) {
		c.stop()
		return k, context.Canceled
	}
	return k, nil
}

// TestDF216Owners: a group made at an owner's address is that owner's; the store sees all; groups have limits.
func TestDF216Owners(t *testing.T) {
	rng := rand.New(rand.NewPCG(216, 4))
	state := df162Make(rng)
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	res, err := s.CheckpointSave(state.layout(t, t.TempDir(), 0), "", 0, nil, false, false)
	mustOK(t, err)
	id := res.Root.Tree
	df184Owner(t, s, rng, "beta", nil)
	df184Do(t, s, OwnerRequest{Op: "create", Name: "alpha"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "alpha", Roots: []string{"tree:" + id}})
	at := func(o string) syncClientConfig { x := cfg; x.Endpoint += zeros3OwnerPrefix + o; return x }
	a, b := at("alpha"), at("beta")
	cons := []CheckpointConsumer{{Name: "x", CheckpointRequest: CheckpointRequest{Match: "."}}}
	if _, err := openCheckpointGroup(b, id, 0, &CheckpointGroupRequest{Consumers: cons}); err == nil || !strings.Contains(err.Error(), "NoSuch") {
		t.Fatalf("a group of another owner's tree: %v", err)
	}
	d, err := openCheckpointGroup(a, id, 0, &CheckpointGroupRequest{Consumers: cons})
	mustOK(t, err)
	for _, x := range []syncClientConfig{cfg, a} {
		if d, err := discoverZeroS3(x); err != nil || d.CheckpointGroups != 1 {
			t.Errorf("discovery: %v %+v", err, d)
		}
	}
	for _, x := range []syncClientConfig{b} {
		if _, err := describeCheckpointGroup(x, d.Group); err == nil || !strings.Contains(err.Error(), "NoSuchGroup") {
			t.Errorf("another owner sees the group: %v", err)
		}
		if r := df178Do(t, x, "DELETE", ckGroupQuery(d.Group, ""), nil, nil); r.status != 404 {
			t.Errorf("another owner ends the group: %d", r.status)
		}
	}
	var out bytes.Buffer
	_, err = fetchCheckpointConsumer(context.Background(), a, d.Group, "x", 0, &out)
	mustOK(t, err)
	_, err = describeCheckpointGroup(cfg, d.Group) // the store's own credentials
	mustOK(t, err)
	// Limits: the store's budget for groups, and their number.
	n := 1
	for ; ; n++ {
		_, err := openCheckpointGroup(cfg, id, 0, &CheckpointGroupRequest{Consumers: cons, BufferMiB: 256})
		var no *peerRefusal
		if errors.As(err, &no) && no.status == 503 {
			break
		}
		mustOK(t, err)
	}
	if n != int(ckGroupMaxBudget/(256<<20)) {
		t.Errorf("%d groups of 256 MiB", n)
	}
	s.ckGroups.closeAll(s)
	for n = 0; ; n++ {
		_, err := openCheckpointGroup(cfg, id, 0, &CheckpointGroupRequest{Consumers: cons, BufferMiB: 4})
		if err != nil {
			break
		}
	}
	if n != ckGroupMax {
		t.Errorf("%d groups", n)
	}
	s.ckGroups.closeAll(s)
}

// TestDF216Commands: `checkpoint group` writes every consumer's file, offline and from a server; `fetch` reads one.
func TestDF216Commands(t *testing.T) {
	rng := rand.New(rand.NewPCG(216, 5))
	state := df162Make(rng)
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	res, err := s.CheckpointSave(state.layout(t, t.TempDir(), 9), "", 0, nil, false, false)
	mustOK(t, err)
	id := res.Root.Tree
	c, err := s.CheckpointOpen(id, 0)
	mustOK(t, err)
	cons := df216Consumers(rng, state, 4)
	want := df216Alone(t, c, cons)
	mustOK(t, c.Close())
	dir := t.TempDir()
	file := filepath.Join(dir, "group.json")
	b, _ := json.Marshal(map[string]any{"consumers": cons, "buffer_mib": 8})
	mustOK(t, os.WriteFile(file, b, 0o644))
	read := func(out string) {
		t.Helper()
		got := map[string][]byte{}
		for n := range want {
			b, err := os.ReadFile(filepath.Join(out, n+".safetensors"))
			mustOK(t, err)
			got[n] = b
		}
		df216Same(t, out, got, want)
	}
	var log bytes.Buffer
	mustOK(t, s.checkpointCommand("group", []string{id}, checkpointArgs{group: file, out: filepath.Join(dir, "offline")}, &log))
	read(filepath.Join(dir, "offline"))
	if err := s.checkpointCommand("group", []string{id}, checkpointArgs{group: file, out: filepath.Join(dir, "offline")}, &log); err == nil {
		t.Error("a directory that exists was written over")
	}
	mustOK(t, remoteCheckpointCommand(cfg, "group", []string{id}, checkpointArgs{group: file, out: filepath.Join(dir, "online")}, 4, 0, &log))
	read(filepath.Join(dir, "online"))
	log.Reset()
	mustOK(t, remoteCheckpointCommand(cfg, "group", []string{id}, checkpointArgs{group: file}, 4, 0, &log))
	var d CheckpointGroup
	mustOK(t, json.Unmarshal(log.Bytes(), &d))
	out := filepath.Join(dir, "one.safetensors")
	mustOK(t, remoteCheckpointCommand(cfg, "fetch", nil, checkpointArgs{group: d.Group, consumer: cons[1].Name, out: out}, 4, 0, io.Discard))
	if b, _ := os.ReadFile(out); !bytes.Equal(b, want[cons[1].Name]) {
		t.Error("fetch")
	}
	q := url.Values{"group": {d.Group}}
	if r := df178Do(t, cfg, "DELETE", zeros3CheckpointPath+"?"+q.Encode(), nil, nil); r.status != 204 {
		t.Error(r.status)
	}
}

// TestDF216Race: consumers of one group on many goroutines, with a small budget, slow and fast writers.
func TestDF216Race(t *testing.T) {
	rng := rand.New(rand.NewPCG(216, 6))
	state := df162Make(rng)
	s := df163Open(t, t.TempDir())
	res, err := s.CheckpointSave(state.layout(t, t.TempDir(), 7), "", 0, nil, false, false)
	mustOK(t, err)
	c, err := s.CheckpointOpen(res.Root.Tree, 0)
	mustOK(t, err)
	defer c.Close()
	for round := range 4 {
		cons := df216Consumers(rng, state, 8)
		want := df216Alone(t, c, cons)
		w := map[string]io.Writer{}
		bufs := map[string]*df216Slowly{}
		for i, x := range cons {
			bufs[x.Name] = &df216Slowly{every: i % 3}
			w[x.Name] = bufs[x.Name]
		}
		d, err := c.WriteGroup(cons, int64(round+1)*32<<10, w)
		mustOK(t, err)
		got := map[string][]byte{}
		for n, b := range bufs {
			got[n] = b.Bytes()
		}
		df216Same(t, fmt.Sprint("round ", round), got, want)
		if d.Read != d.Planned+d.Reread {
			t.Fatalf("%+v", d)
		}
	}
}

type df216Slowly struct {
	bytes.Buffer
	every int
	n     atomic.Int64
}

func (w *df216Slowly) Write(p []byte) (int, error) {
	if w.every > 0 && w.n.Add(1)%int64(w.every) == 0 {
		time.Sleep(time.Millisecond)
	}
	return w.Buffer.Write(p)
}

// FuzzDF216Plan: any consumers of any boxes get what they would alone, for any budget.
func FuzzDF216Plan(f *testing.F) {
	f.Add(uint64(1), uint8(3), uint32(1<<16))
	f.Add(uint64(2), uint8(9), uint32(1))
	f.Add(uint64(3), uint8(1), uint32(1<<30))
	rng := rand.New(rand.NewPCG(216, 7))
	state := df162Make(rng)
	dir, host := f.TempDir(), f.TempDir()
	var once sync.Once
	var c *CheckpointReader
	f.Cleanup(func() {
		if c != nil {
			c.Close()
			c.r.st.s.Close()
		}
	})
	f.Fuzz(func(t *testing.T, seed uint64, n uint8, budget uint32) {
		once.Do(func() {
			s, err := openStoreWith(dir, true, true, true)
			mustOK(t, err)
			res, err := s.CheckpointSave(state.layout(t, host, 5), "", 0, nil, false, false)
			mustOK(t, err)
			c, err = s.CheckpointOpen(res.Root.Tree, 0)
			mustOK(t, err)
		})
		rng := rand.New(rand.NewPCG(seed, 216))
		cons := df216Consumers(rng, state, 1+int(n%12))
		got, d := df216Group(t, c, cons, int64(budget)+1)
		df216Same(t, "fuzz", got, df216Alone(t, c, cons))
		if d.Read != d.Planned+d.Reread {
			t.Fatalf("%+v", d)
		}
	})
}
