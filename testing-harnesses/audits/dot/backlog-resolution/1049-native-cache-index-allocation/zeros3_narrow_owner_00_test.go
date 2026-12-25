package main

// Exact owner test helper declarations extracted from zeros3_df175_test.go.
import (
	"encoding/base64"
	"bufio"
	"bytes"
	"cmp"
	"context"
	"path/filepath"
	"fmt"
	"encoding/hex"
	"net/http"
	"io"
	"encoding/json"
	"maps"
	"os"
	"math/rand/v2"
	"crypto/sha256"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type df175Go struct {
	t     *testing.T
	in    *io.PipeWriter
	mu    sync.Mutex
	id    int64
	wait  map[int64]chan gocacheResponse
	stats chan GocacheStats
}

func df175Start(t *testing.T, cfg gocacheConfig) *df175Go {
	t.Helper()
	ir, iw := io.Pipe()
	or, ow := io.Pipe()
	g := &df175Go{t: t, in: iw, wait: map[int64]chan gocacheResponse{0: make(chan gocacheResponse, 1)}, stats: make(chan GocacheStats, 1)}
	cfg.Job, cfg.Dir, cfg.Log = cmp.Or(cfg.Job, "default"), cmp.Or(cfg.Dir, t.TempDir()), cmp.Or[io.Writer](cfg.Log, io.Discard)
	hello := g.wait[0]
	go func() {
		st, err := runGocacheProtocol(cfg, ir, ow)
		if err != nil {
			t.Errorf("client: %v", err)
		}
		ow.Close()
		g.stats <- st
	}()
	go func() {
		d := json.NewDecoder(or)
		for {
			var r gocacheResponse
			if d.Decode(&r) != nil {
				return
			}
			g.mu.Lock()
			ch := g.wait[r.ID]
			delete(g.wait, r.ID)
			g.mu.Unlock()
			if ch == nil {
				t.Errorf("an answer to no request: %+v", r)
				return
			}
			ch <- r
		}
	}()
	if r := <-hello; !slices.Equal(r.KnownCommands, []string{"get", "put", "close"}) {
		t.Fatalf("%+v", r)
	}
	return g
}

func (g *df175Go) call(cmd string, action, out [32]byte, body []byte) gocacheResponse {
	ch := make(chan gocacheResponse, 1)
	g.mu.Lock()
	g.id++
	g.wait[g.id] = ch
	req := map[string]any{"ID": g.id, "Command": cmd}
	if cmd != "close" {
		req["ActionID"] = action[:]
	}
	if cmd == "put" {
		req["OutputID"], req["BodySize"] = out[:], len(body)
	}
	b, _ := json.Marshal(req)
	w := bufio.NewWriter(g.in)
	w.Write(append(b, '\n', '\n'))
	if cmd == "put" && len(body) > 0 {
		w.WriteString(`"` + base64.StdEncoding.EncodeToString(body) + "\"\n")
	}
	w.Flush()
	g.mu.Unlock()
	return <-ch
}

func (g *df175Go) put(key string, body []byte) {
	g.t.Helper()
	r := g.call("put", sha256.Sum256([]byte(key)), sha256.Sum256(body), body)
	if have, err := os.ReadFile(r.DiskPath); r.Err != "" || err != nil || !bytes.Equal(have, body) {
		g.t.Errorf("put %s: %+v %v", key, r, err)
	}
}

func (g *df175Go) get(key string, body []byte) {
	g.t.Helper()
	r := g.call("get", sha256.Sum256([]byte(key)), [32]byte{}, nil)
	if body == nil {
		if !r.Miss {
			g.t.Errorf("get %s: %+v, want a miss", key, r)
		}
		return
	}
	sum := sha256.Sum256(body)
	if have, err := os.ReadFile(r.DiskPath); r.Miss || err != nil || !bytes.Equal(have, body) || !bytes.Equal(r.OutputID, sum[:]) || r.Size != int64(len(body)) || r.Time == nil {
		g.t.Errorf("get %s: %+v %v", key, r, err)
	}
}

func (g *df175Go) close() GocacheStats {
	g.call("close", [32]byte{}, [32]byte{}, nil)
	g.in.Close()
	return <-g.stats
}

func df175Bodies(rng *rand.Rand) map[string][]byte {
	text := func(n int) []byte {
		var b bytes.Buffer
		for b.Len() < n {
			fmt.Fprintf(&b, "symbol %d of package %d\n", rng.IntN(5000), rng.IntN(40))
		}
		return b.Bytes()[:n]
	}
	holes := make([]byte, 700_000)
	copy(holes[300_000:], text(90_000))
	return map[string][]byte{"empty": {}, "one": {7}, "small": text(300), "inline": text(int(ftInlineMax)), "above": text(int(ftInlineMax) + 1),
		"zeros": make([]byte, 400_000), "smallzeros": make([]byte, 500), "holes": holes, "text": text(3 << 20), "opaque": df150Bytes(rng, 1<<20+77)}
}

func df175Disk(t *testing.T, s *Store, tree string, gen uint64, want map[string][]byte) {
	t.Helper()
	rd, err := s.FileTreeOpenReader(tree, gen)
	mustOK(t, err)
	defer rd.Close()
	mustOK(t, rd.Check())
	files := map[string][]byte{}
	for p, e := range df150Through(t, rd) {
		if e.typ == 0 {
			files[p] = []byte(e.data)
		}
	}
	outs := map[string]bool{}
	for key, body := range want {
		a, o := sha256.Sum256([]byte(key)), sha256.Sum256(body)
		ap, op := fmt.Sprintf("%02x/%x-a", a[0], a), fmt.Sprintf("%02x/%x-d", o[0], o)
		var at int64
		var x, y string
		var size int
		if n, err := fmt.Sscanf(string(files[ap]), "v1 %s %s %d %d\n", &x, &y, &size, &at); n != 4 || err != nil || len(files[ap]) != 175 ||
			x != hex.EncodeToString(a[:]) || y != hex.EncodeToString(o[:]) || size != len(body) {
			t.Errorf("%s: entry %q", key, files[ap])
		}
		if have, ok := files[op]; !ok || !bytes.Equal(have, body) {
			t.Errorf("%s: the output is missing or differs", key)
		}
		delete(files, ap)
		outs[op] = true
	}
	for p := range files {
		if !outs[p] && !strings.HasPrefix(p, "zeros3/") {
			t.Errorf("unexpected file %s", p)
		}
	}
}

func df175Cache(t *testing.T, cfg syncClientConfig) string {
	t.Helper()
	resp, data, err := cfg.signAndDo(context.Background(), http.MethodPost, zeros3GocachePath+"?create=1", nil, nil)
	mustOK(t, err)
	var res BuildCommit
	mustOK(t, json.Unmarshal(data, &res))
	if resp.StatusCode != http.StatusOK || res.Generation != 1 {
		t.Fatalf("%d %s", resp.StatusCode, data)
	}
	return res.Tree
}

func df175Set(bodies map[string][]byte, at time.Time) *buildSet {
	set := &buildSet{}
	outs := map[[32]byte]int{}
	for _, key := range slices.Sorted(maps.Keys(bodies)) {
		id := sha256.Sum256(bodies[key])
		i, ok := outs[id]
		if !ok {
			o, _ := buildCut(id, bodies[key], "")
			i = len(set.outputs)
			outs[id], set.outputs = i, append(set.outputs, *o)
		}
		set.actions = append(set.actions, buildAction{sha256.Sum256([]byte(key)), i, at.UnixNano()})
	}
	set.used = len(set.actions)
	return set
}

func df175Store(t *testing.T, s *Store, bodies map[string][]byte) {
	t.Helper()
	k := s.newArrivalSink(0)
	for _, b := range bodies {
		_, at := buildCut([32]byte{}, b, "")
		for _, x := range at {
			mustOK(t, k.Put(x.sum, b[x.off:x.off+x.n]))
		}
	}
	mustOK(t, k.Flush())
}

func TestDF175Commit(t *testing.T) {
	s := df163Open(t, t.TempDir())
	tree := df175Cache(t, df145Serve(t, s))
	rng := rand.New(rand.NewPCG(175, 2))
	want := df175Bodies(rng)
	now := time.Now()
	set := df175Set(want, now)
	head := func(gen uint64) {
		t.Helper()
		if r, err := s.FileTreeRootAt(tree, 0); err != nil || r.Gen != gen {
			t.Fatalf("head %+v %v, want generation %d", r, err, gen)
		}
	}
	res, err := s.buildCommit(tree, "j", set, 0, 0)
	if err != nil || res.Status != "missing" || len(res.Missing) == 0 {
		t.Fatalf("%+v %v", res, err)
	}
	head(1)
	df175Store(t, s, want)
	for name, spoil := range map[string]func(b *buildSet){ // everything is stored now, and one claim is wrong
		"other bytes": func(b *buildSet) {
			i := slices.IndexFunc(b.outputs, func(o buildOutput) bool { return len(o.pieces) > 3 })
			b.outputs[i].pieces[0], b.outputs[i].pieces[1] = b.outputs[i].pieces[1], b.outputs[i].pieces[0]
		},
		"other inline": func(b *buildSet) {
			i := slices.IndexFunc(b.outputs, func(o buildOutput) bool { return len(o.data) > 3 })
			b.outputs[i].data = append([]byte{b.outputs[i].data[0] ^ 1}, b.outputs[i].data[1:]...)
		},
		"part of a chunk": func(b *buildSet) {
			i := slices.IndexFunc(b.outputs, func(o buildOutput) bool { return len(o.pieces) > 3 })
			b.outputs[i].pieces[0].n--
		},
	} {
		bad := df175Set(want, now)
		spoil(bad)
		if res, err := s.buildCommit(tree, "j", bad, 0, 0); err == nil {
			t.Fatalf("%s: %+v", name, res)
		}
		head(1)
	}
	named := df175Set(want, now)
	for i := range named.outputs {
		named.outputs[i] = buildOutput{id: named.outputs[i].id, size: named.outputs[i].size, how: buildNamed}
	}
	if res, err := s.buildCommit(tree, "j", named, 0, 0); err != nil || res.Status != "missing" || len(res.Unknown) != len(named.outputs) {
		t.Fatalf("%+v %v", res, err)
	}
	head(1)
	res, err = s.buildCommit(tree, "j", set, 0, 0)
	if err != nil || res.Status != "committed" || res.Generation != 2 || res.Added != len(want) {
		t.Fatalf("%+v %v", res, err)
	}
	df175Disk(t, s, tree, 2, want)
	for _, again := range []*buildSet{set, named} {
		slices.Reverse(again.actions) // steps ran in another order
		if res, err := s.buildCommit(tree, "j", again, 0, 0); err != nil || res.Status != "unchanged" || res.Generation != 2 {
			t.Fatalf("%+v %v", res, err)
		}
	}
	// A step that gives another output: the later one counts, whichever comes last.
	for i, x := range []struct {
		body string
		at   time.Time
	}{{"later", now.Add(time.Hour)}, {"earlier", now.Add(-time.Hour)}} {
		res, err := s.buildCommit(tree, "j2", df175Set(map[string][]byte{"one": []byte(x.body)}, x.at), 0, 0)
		if err != nil || res.Added != 1-i {
			t.Fatalf("%+v %v", res, err)
		}
	}
	rd, err := s.FileTreeOpenReader(tree, 0)
	mustOK(t, err)
	ix, err := s.buildIndex(rd, "j")
	mustOK(t, err)
	mustOK(t, rd.Close())
	a := sha256.Sum256([]byte("one"))
	i := slices.IndexFunc(ix.actions, func(x buildAction) bool { return x.id == a })
	if string(ix.outputs[ix.actions[i].out].data) != "later" || ix.used != len(want) {
		t.Fatalf("%+v", ix.actions[i])
	}

	want["one"] = []byte("later")
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := range 8 {
		wg.Go(func() {
			mine := map[string][]byte{"shared": []byte("shared"), fmt.Sprint("own", i): fmt.Appendf(nil, "%d", i)}
			res, err := s.buildCommit(tree, fmt.Sprint("job", i), df175Set(mine, now), 0, 0)
			if err != nil || res.Status != "committed" {
				t.Errorf("%+v %v", res, err)
			}
			mu.Lock()
			defer mu.Unlock()
			maps.Copy(want, mine)
		})
	}
	wg.Wait()
	rd, err = s.FileTreeOpenReader(tree, 0)
	mustOK(t, err)
	defer rd.Close()
	mustOK(t, rd.Check())
	ix, err = s.buildIndex(rd, "job3")
	mustOK(t, err)
	if len(ix.actions) != len(want) || ix.used != 2 {
		t.Fatalf("%d actions, %d of the job; want %d and 2", len(ix.actions), ix.used, len(want))
	}
}

func TestDF175Trim(t *testing.T) {
	clock := time.Now()
	ftNow = func() time.Time { return clock }
	t.Cleanup(func() { ftNow = time.Now })
	dir := t.TempDir()
	s := df163Open(t, dir)
	peer := df145Serve(t, s)
	rng := rand.New(rand.NewPCG(175, 3))
	// An existing directory of the go command, with what it leaves beside its entries.
	host := t.TempDir()
	want := df175Bodies(rng)
	for key, body := range want {
		a, o := sha256.Sum256([]byte(key)), sha256.Sum256(body)
		for name, b := range map[string][]byte{fmt.Sprintf("%02x/%x-a", a[0], a): buildEntry(a, o, int64(len(body)), clock.UnixNano()), fmt.Sprintf("%02x/%x-d", o[0], o): body} {
			mustOK(t, os.MkdirAll(filepath.Join(host, name[:2]), 0o755))
			mustOK(t, os.WriteFile(filepath.Join(host, name), b, 0o644))
			mustOK(t, os.Chtimes(filepath.Join(host, name), clock, clock))
		}
	}
	mustOK(t, os.WriteFile(filepath.Join(host, "README"), []byte("a cache"), 0o644))
	orphan := sha256.Sum256([]byte("no output"))
	mustOK(t, os.MkdirAll(filepath.Join(host, fmt.Sprintf("%02x", orphan[0])), 0o755))
	mustOK(t, os.WriteFile(filepath.Join(host, fmt.Sprintf("%02x/%x-a", orphan[0], orphan)), buildEntry(orphan, orphan, 5, 5), 0o644))
	w := df150New(t, s)
	_, err := w.SyncDir(host, "", FileTreeSyncOptions{})
	mustOK(t, err)
	tree := df150Commit(t, w).Tree
	mustOK(t, w.Close())

	pin := df175Start(t, gocacheConfig{Peer: peer, Tree: tree, Gen: 1})
	pin.get("text", want["text"])
	pin.get("no output", nil) // an action without its output is not offered

	clock = clock.Add(4 * 24 * time.Hour)
	g := df175Start(t, gocacheConfig{Peer: peer, Tree: tree, Trim: 5 * 24 * time.Hour})
	g.get("text", want["text"])
	g.get("inline", want["inline"])
	g.put("again", want["opaque"]) // an old output, now of a new action
	if st := g.close(); st.Status != "committed" {
		t.Fatalf("%+v", st)
	}
	clock = clock.Add(2 * 24 * time.Hour)
	g = df175Start(t, gocacheConfig{Peer: peer, Tree: tree, Trim: 5 * 24 * time.Hour, Keep: 1})
	g.put("new", []byte("new"))
	if st := g.close(); st.Status != "committed" {
		t.Fatalf("%+v", st)
	}
	r, err := s.FileTreeRootAt(tree, 0)
	mustOK(t, err)
	gens, err := s.FileTreeGenerations(tree)
	mustOK(t, err)
	if !slices.Equal(gens, []uint64{1, 2, r.Gen}) || r.Gen != 3 { // the build itself still held 2, the pinned one 1
		t.Fatalf("generations %v", gens)
	}
	rd, err := s.FileTreeOpenReader(tree, 0)
	mustOK(t, err)
	if i, err := rd.Stat("README"); err != nil || i.Size != 7 {
		t.Fatal("a foreign file is gone")
	}
	mustOK(t, rd.Close())
	if ww, err := s.FileTreeOpen(tree, 0); err != nil {
		t.Fatal(err)
	} else {
		mustOK(t, ww.Remove("README"))
		df150Commit(t, ww)
		mustOK(t, ww.Close())
	}
	df175Disk(t, s, tree, 0, map[string][]byte{"text": want["text"], "inline": want["inline"], "again": want["opaque"], "new": []byte("new")})

	_, err = s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20, Compress: true})
	mustOK(t, err)
	for key, body := range want {
		pin.get(key, body)
	}
	pin.get("new", nil)
	pin.put("mine", []byte("mine"))
	pin.get("mine", []byte("mine"))
	if st := pin.close(); st.Status != "read-only" || st.Generation != 1 {
		t.Fatalf("%+v", st)
	}
	if n, err := s.FileTreeRetain(tree, 1); err != nil || n != 3 {
		t.Fatalf("%d %v: the hold is not gone", n, err)
	}
}

func TestDF175Edges(t *testing.T) {
	clock := time.Now()
	ftNow = func() time.Time { return clock }
	t.Cleanup(func() { ftNow = time.Now })
	s := df163Open(t, t.TempDir())
	peer := df145Serve(t, s)
	tree, dir := df175Cache(t, peer), t.TempDir()
	want := map[string][]byte{"again": []byte("used again"), "young": []byte("its output looks old"), "gone": []byte("unused"), "lost": []byte("without output")}
	commit := func(set *buildSet) BuildCommit {
		t.Helper()
		res, err := s.buildCommit(tree, "j", set, 5*24*time.Hour, 0)
		mustOK(t, err)
		return res
	}
	commit(df175Set(want, clock))
	index := func() (keys []string) {
		t.Helper()
		rd, err := s.FileTreeOpenReader(tree, 0)
		mustOK(t, err)
		defer rd.Close()
		set, err := s.buildIndex(rd, "j")
		mustOK(t, err)
		for key := range want {
			a := sha256.Sum256([]byte(key))
			if slices.ContainsFunc(set.actions, func(x buildAction) bool { return x.id == a }) {
				keys = append(keys, key)
			}
		}
		slices.Sort(keys)
		return keys
	}
	w, err := s.FileTreeOpen(tree, 0)
	mustOK(t, err)
	path := func(id [32]byte, kind byte) string { d, n := buildName(id, kind); return d + "/" + n }
	mustOK(t, w.Remove(path(sha256.Sum256(want["lost"]), 'd')))
	later := clock.Add(5 * 24 * time.Hour)
	mustOK(t, w.SetAttr(path(sha256.Sum256([]byte("young")), 'a'), FileTreeAttr{Mtime: &later}))
	df150Commit(t, w)
	mustOK(t, w.Close())
	if k := index(); !slices.Equal(k, []string{"again", "gone", "young"}) {
		t.Fatalf("offered: %v", k)
	}
	clock = clock.Add(6 * 24 * time.Hour)
	if res := commit(df175Set(map[string][]byte{"again": want["again"]}, clock)); res.Trimmed != 2 {
		t.Fatalf("%+v", res)
	}
	if k := index(); !slices.Equal(k, []string{"again", "young"}) {
		t.Fatalf("left: %v", k)
	}

	g := df175Start(t, gocacheConfig{Peer: peer, Tree: tree, Dir: dir})
	g.put("newer", []byte("newer"))
	g.close()
	g = df175Start(t, gocacheConfig{Peer: peer, Tree: tree, Dir: dir, Gen: 4})
	g.get("newer", nil)
	g.get("young", want["young"])
	g.close()
}
