package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// df175Go talks to a client as the go command does, over pipes.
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

// get wants body for key, or a miss if body is nil.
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

// df175Bodies are outputs of every shape: empty, inline, at the bounds, with holes, many chunks, easy and opaque.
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

// df175Disk checks that a generation, exported as plain files, is a cache in the go command's layout holding exactly want.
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

// TestDF175GocacheProtocol: results of one machine reach another exactly, over fast and slow links, and every
// generation is a whole cache directory.
func TestDF175GocacheProtocol(t *testing.T) {
	for _, mbit := range []int{0, 50, -1} {
		t.Run(fmt.Sprint(mbit), func(t *testing.T) {
			s := df163Open(t, t.TempDir())
			peer := df145Serve(t, s)
			tree := df175Cache(t, peer)
			cfg := gocacheConfig{Peer: peer, Tree: tree, Mbit: mbit}
			want := df175Bodies(rand.New(rand.NewPCG(175, 1)))
			g := df175Start(t, cfg)
			var wg sync.WaitGroup
			for key, body := range want {
				wg.Go(func() {
					g.get(key, nil)
					g.put(key, body)
					g.get(key, body)
				})
			}
			wg.Wait()
			want["same"] = want["text"] // two actions, one output
			g.put("same", want["same"])
			st := g.close()
			if st.Status != "committed" || st.Published != 2 || st.Puts != int64(len(want)) || (mbit != 0) != (st.SentWire < st.SentBytes*3/4) {
				t.Fatalf("%+v", st)
			}
			df175Disk(t, s, tree, 2, want)

			g = df175Start(t, cfg)
			for key, body := range want {
				wg.Go(func() { g.get(key, body) })
			}
			wg.Go(func() { g.get("unheard of", nil) })
			wg.Wait()
			if st := g.close(); st.Status != "unchanged" || st.Published != 2 || st.Hits != int64(len(want)) || st.SentBytes != 0 || mbit > 0 && st.FetchedWire >= st.FetchedBytes*3/4 {
				t.Fatalf("%+v", st)
			}
			// An interrupted build publishes nothing.
			g = df175Start(t, cfg)
			g.put("lost", []byte("x"))
			g.in.Close()
			if st := <-g.stats; st.Status == "committed" {
				t.Fatalf("%+v", st)
			}
			if r, err := s.FileTreeRootAt(tree, 0); err != nil || r.Gen != 2 {
				t.Fatalf("%v %v", r, err)
			}
			if res, err := s.Verify(true); err != nil || !res.OK() {
				t.Fatalf("%v %+v", err, res)
			}
		})
	}
}

// TestDF175GoCommand: the go command itself is the client's other end, and then reads an exported generation with its own code.
func TestDF175GoCommand(t *testing.T) {
	gobin, err := exec.LookPath("go")
	mustOK(t, err)
	s := df163Open(t, t.TempDir())
	peer := df145Serve(t, s)
	tree := df175Cache(t, peer)
	conf := t.TempDir() // without it a first run of the go command starts a process of its own for telemetry
	mustOK(t, os.MkdirAll(filepath.Join(conf, "go", "telemetry"), 0o755))
	mustOK(t, os.WriteFile(filepath.Join(conf, "go", "telemetry", "mode"), []byte("off"), 0o644))
	src := t.TempDir()
	mustOK(t, os.WriteFile(filepath.Join(src, "go.mod"), []byte("module m\n"), 0o644))
	for _, p := range []string{"a", "b"} { // no imports: nothing of the standard library is built
		mustOK(t, os.Mkdir(filepath.Join(src, p), 0o755))
		mustOK(t, os.WriteFile(filepath.Join(src, p, p+".go"), fmt.Appendf(nil, "package %s\n\nfunc F(x int) int { return x + %d }\n", p, len(p)), 0o644))
	}
	build := func(env ...string) string {
		t.Helper()
		cmd := exec.Command(gobin, "build", "-x", "./...")
		cmd.Dir = src
		cmd.Env = append(slices.DeleteFunc(os.Environ(), func(e string) bool { return strings.HasPrefix(e, "GOCACHE") || strings.HasPrefix(e, "GOFLAGS") }),
			append(env, "GOTOOLCHAIN=local", "GOWORK=off", "CGO_ENABLED=0", "XDG_CONFIG_HOME="+conf)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go build: %v\n%s", err, out)
		}
		return string(out)
	}
	self, err := os.Executable()
	mustOK(t, err)
	prog := func(dir string) []string {
		return []string{"GOCACHE=" + t.TempDir(), "GOCACHEPROG=" + self + " -test.run=^TestDF175HelperProcess$", "DF175_HELPER=" + strings.Join([]string{peer.Endpoint, tree, dir, peer.Creds.AccessKeyID, peer.Creds.SecretAccessKey, peer.Region}, " ")}
	}
	if out := build(prog(t.TempDir())...); strings.Count(out, "/compile ") != 2 {
		t.Fatalf("first build:\n%s", out)
	}
	if out := build(prog(t.TempDir())...); strings.Contains(out, "/compile ") {
		t.Fatalf("the second machine compiled again:\n%s", out)
	}
	rd, err := s.FileTreeOpenReader(tree, 0)
	mustOK(t, err)
	defer rd.Close()
	dir := filepath.Join(t.TempDir(), "cache")
	_, err = rd.Export("", dir, false)
	mustOK(t, err)
	if out := build("GOCACHE=" + dir); strings.Contains(out, "/compile ") {
		t.Fatalf("the exported directory is not a cache:\n%s", out)
	}
}

// TestDF175HelperProcess is the program that TestDF175GoCommand gives the go command.
func TestDF175HelperProcess(t *testing.T) {
	f := strings.Fields(os.Getenv("DF175_HELPER"))
	if len(f) != 6 {
		return
	}
	peer := syncClientConfig{Endpoint: f[0], Creds: Credentials{AccessKeyID: f[3], SecretAccessKey: f[4]}, Region: f[5]}
	if _, err := runGocacheProtocol(gocacheConfig{Peer: peer, Tree: f[1], Dir: f[2], Job: "t", Log: os.Stderr}, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0) // before the test framework writes to the go command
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

// TestDF175Commit: what a commit refuses, that it is all or nothing, and what concurrent ones make.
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

// TestDF175Trim: only what no build used for the time goes, no action is left without its output, foreign files stay, and
// a generation somebody holds stays whole through trims, retention and collection.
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

// TestDF175Edges: the server itself offers no action without its output; an action used again after the limit stays, and so does an
// output that looks older than its action; a pinned build takes nothing newer from a local directory it shares.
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

// TestDF175Outage: without the server a build goes on, and the next one with the same directory publishes its results. Also a
// server that loses an output between the index and the commit is given it again.
func TestDF175Outage(t *testing.T) {
	s := df163Open(t, t.TempDir())
	peer := df145Serve(t, s)
	tree, dir := df175Cache(t, peer), t.TempDir()
	want := df175Bodies(rand.New(rand.NewPCG(175, 4)))
	down := peer
	dead := httptest.NewServer(nil)
	down.Endpoint = dead.URL
	dead.Close()
	g := df175Start(t, gocacheConfig{Peer: down, Tree: tree, Dir: dir})
	for key, body := range want {
		g.get(key, nil)
		g.put(key, body)
	}
	if st := g.close(); st.Status != "offline" {
		t.Fatalf("%+v", st)
	}
	g = df175Start(t, gocacheConfig{Peer: peer, Tree: tree, Dir: dir})
	for key, body := range want {
		g.get(key, body)
	}
	if st := g.close(); st.Status != "committed" || st.Hits != int64(len(want)) {
		t.Fatalf("%+v", st)
	}
	df175Disk(t, s, tree, 2, want)

	g = df175Start(t, gocacheConfig{Peer: peer, Tree: tree})
	for key, body := range want {
		g.get(key, body)
	}
	w, err := s.FileTreeOpen(tree, 0)
	mustOK(t, err)
	o := sha256.Sum256(want["text"])
	mustOK(t, w.Remove(fmt.Sprintf("%02x/%x-d", o[0], o)))
	df150Commit(t, w)
	mustOK(t, w.Close())
	if st := g.close(); st.Status != "committed" || st.Published != 4 {
		t.Fatalf("%+v", st)
	}
	df175Disk(t, s, tree, 4, want)
}

// TestDF175CrashCuts: a process that dies in a commit leaves the old generation or the whole new one, and the same commit again ends in the new one.
func TestDF175CrashCuts(t *testing.T) {
	for _, point := range []string{hookVolumeBlocksStored, hookVolumeRootStaged, hookVolumeRootRenamed} {
		t.Run(point, func(t *testing.T) {
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			r, err := s.FileTreeCreate()
			mustOK(t, err)
			want := df175Bodies(rand.New(rand.NewPCG(175, 5)))
			df175Store(t, s, want)
			set := df175Set(want, time.Now())
			crashed := false
			func() {
				defer func() { testHook = nil; crashed = recover() != nil }()
				testHook = func(p string) {
					if p == point {
						panic("crash")
					}
				}
				s.buildCommit(r.Tree, "j", set, 0, 0)
			}()
			if !crashed {
				t.Fatal("the cut was not reached")
			}
			s.Close()
			s.vols.trees = nil // the lock ends with its process
			s = OpenStoreT(t, dir)
			head, err := s.FileTreeRootAt(r.Tree, 0)
			mustOK(t, err)
			if (head.Gen == 2) != (point == hookVolumeRootRenamed) {
				t.Fatalf("generation %d", head.Gen)
			}
			df175Store(t, s, want)
			if res, err := s.buildCommit(r.Tree, "j", set, 0, 0); err != nil || res.Generation != 2 {
				t.Fatalf("%+v %v", res, err)
			}
			df175Disk(t, s, r.Tree, 2, want)
		})
	}
}

// TestDF175WireFetch: a compressed bulk fetch gives the bytes a plain one gives, sends stored DEFLATE records as they are, and an old
// server's plain answer is understood. Chunks that arrive compressed are stored so.
func TestDF175WireFetch(t *testing.T) {
	a, b := OpenStoreT(t, t.TempDir()), OpenStoreT(t, t.TempDir())
	bodies := df175Bodies(rand.New(rand.NewPCG(175, 6)))
	df175Store(t, a, bodies)
	ca, cb := df145Serve(t, a), df145Serve(t, b)
	var descs []syncChunkDescriptor
	want := map[string][]byte{}
	for _, key := range slices.Sorted(maps.Keys(bodies)) {
		_, at := buildCut([32]byte{}, bodies[key], "")
		for _, x := range at {
			h := hex.EncodeToString(x.sum[:])
			if want[h] == nil {
				want[h] = bodies[key][x.off : x.off+x.n]
				descs = append(descs, syncChunkDescriptor{h, x.n})
			}
		}
	}
	fetch := func(cfg syncClientConfig, mbit int) (wire int64) {
		t.Helper()
		n := 0
		wire, err := fetchWireChunks(context.Background(), cfg, descs, mbit, func(i int, data []byte) error {
			if n++; !bytes.Equal(data, want[descs[i].SHA256]) {
				t.Errorf("chunk %d differs", i)
			}
			return nil
		})
		if err != nil || n != len(descs) {
			t.Fatalf("%d of %d: %v", n, len(descs), err)
		}
		return wire
	}
	plain := fetch(ca, 0)
	made := fetch(ca, 50)
	if made > plain*3/4 {
		t.Fatalf("%d bytes instead of %d", made, plain)
	}
	old := df175Proxy(t, ca, func(r *http.Request) { r.Header.Del(wireMbitHeader) }, nil) // a server that never heard of the header
	if n := fetch(old, 50); n != plain {
		t.Fatalf("%d", n)
	}

	c := &gocacheClient{ctx: context.Background(), cfg: gocacheConfig{Peer: cb, Mbit: -1}, caps: bulkCaps{maxRecords: 256, maxBytes: maxNativeStreamLogical}}
	dir := t.TempDir()
	for key, body := range bodies {
		p := filepath.Join(dir, key)
		mustOK(t, os.WriteFile(p, body, 0o644))
		if _, at := buildCut([32]byte{}, body, p); len(at) > 0 {
			mustOK(t, c.sendAll(at))
		}
	}
	coded := 0
	h := &packHandles{fds: &b.fds}
	defer h.close()
	for _, d := range descs {
		sum, _ := decodeHexSHA256(d.SHA256)
		loc, ok := b.packLookup(sum)
		if !ok || loc.codec != packCodecDeflate {
			continue
		}
		coded++
		_, stored, err := b.packSnap().readPackedRecordP(sum, loc, h, nil, false)
		mustOK(t, err)
		if wire, codec, _, err := b.casReadWire(sum, h, nil); err != nil || codec != packCodecDeflate || !bytes.Equal(wire, stored) {
			t.Fatalf("a stored record is coded again: %v", err)
		}
	}
	if coded < 10 {
		t.Fatalf("%d of %d records were stored as they came", coded, len(descs))
	}
	fetch(cb, 50)
	fetch(cb, 0)
	if res, err := b.Verify(true); err != nil || !res.OK() {
		t.Fatalf("%v %+v", err, res)
	}
}

// df175Proxy passes requests on, changed by in, and answers changed by out.
func df175Proxy(t *testing.T, to syncClientConfig, in func(*http.Request), out func(*http.Request, []byte) []byte) syncClientConfig {
	target := to.Endpoint
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if in != nil {
			in(r)
		}
		body, _ := io.ReadAll(r.Body)
		q, _ := http.NewRequest(r.Method, target+r.URL.RequestURI(), bytes.NewReader(body))
		q.Header, q.Host = r.Header, r.Host
		resp, err := http.DefaultClient.Do(q)
		if err != nil {
			t.Error(err)
			return
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		if out != nil {
			data = out(r, data)
		}
		w.WriteHeader(resp.StatusCode)
		w.Write(data)
	}))
	t.Cleanup(srv.Close)
	to.Endpoint = srv.URL
	return to
}

// TestDF175WrongIndex: what an index says an output consists of is not believed: the bytes must have the output's digest.
func TestDF175WrongIndex(t *testing.T) {
	s := df163Open(t, t.TempDir())
	peer := df145Serve(t, s)
	tree := df175Cache(t, peer)
	want := df175Bodies(rand.New(rand.NewPCG(175, 7)))
	df175Store(t, s, want)
	_, err := s.buildCommit(tree, "default", df175Set(want, time.Now()), 0, 0)
	mustOK(t, err)
	text, small := sha256.Sum256(want["text"]), sha256.Sum256(want["small"])
	g := df175Start(t, gocacheConfig{Tree: tree, Peer: df175Proxy(t, peer, nil, func(r *http.Request, b []byte) []byte {
		if r.Method != http.MethodGet || r.URL.Path != zeros3GocachePath {
			return b
		}
		set, err := parseBuildSet(b)
		if err != nil {
			t.Error(err)
			return b
		}
		for i := range set.outputs {
			switch o := &set.outputs[i]; o.id {
			case text:
				o.pieces[0], o.pieces[1] = o.pieces[1], o.pieces[0]
			case small:
				o.data[5] ^= 1
			}
		}
		return set.encode()
	})})
	g.get("text", nil)
	g.get("small", nil)
	g.get("opaque", want["opaque"])
	g.put("text", want["text"]) // built again
	g.put("small", want["small"])
	if st := g.close(); st.Hits != 1 || st.Status != "committed" || st.Published != 3 { // the job used other actions than before
		t.Fatalf("%+v", st)
	}
	df175Disk(t, s, tree, 3, want)
}

func FuzzDF175BuildSet(f *testing.F) {
	s := df175Set(map[string][]byte{"a": []byte("inline"), "b": bytes.Repeat([]byte("chunked "), 40_000), "c": append(make([]byte, 300_000), 1), "d": {}}, time.Unix(5, 6))
	s.outputs = append(s.outputs, buildOutput{id: [32]byte{9}, size: 77, how: buildNamed})
	s.gen, s.used = 3, 2
	enc := s.encode()
	f.Add(enc[:len(enc)-32])
	f.Fuzz(func(t *testing.T, b []byte) {
		sum := sha256.Sum256(b)
		if _, err := parseBuildSet(b); err == nil && len(b) > 32 && sha256.Sum256(b[:len(b)-32]) != [32]byte(b[len(b)-32:]) {
			t.Fatal("no digest was needed")
		}
		s, err := parseBuildSet(append(slices.Clip(b), sum[:]...))
		if err != nil {
			return
		}
		if !bytes.Equal(s.encode(), append(slices.Clip(b), sum[:]...)) {
			t.Fatal("two encodings of one message")
		}
		for _, o := range s.outputs {
			n := int64(len(o.data))
			for _, p := range o.pieces {
				n += p.n
			}
			if o.how != buildNamed && n != o.size {
				t.Fatalf("an output of %d bytes with %d", o.size, n)
			}
		}
	})
}
