//go:build df261lab

package main

// DF261 lab, in process (go test -tags df261lab -run TestDF261Lab -v). DF261_DATA: an edge list, one "from to [label]" a line, gzipped or not. DF261_KEY: "id" (edges are numbered as they
// come, the default) or "ends" (the primary key is from, to and a number). DF261_IDS: "int", or "url" (vertices are texts of some 40 bytes). DF261_ARMS: adj, idx (two indexes of section 16zz7).
// DF261_PAGE: bytes of a page.

import (
	"bufio"
	"cmp"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type df261LabEdge struct {
	from, to uint64
	label    string
}

func init() {
	if n, err := strconv.Atoi(os.Getenv("DF261_PAGE")); err == nil {
		adjPageBytes = n
	}
}

func df261LabRead(t testing.TB, name string) (l []df261LabEdge) {
	f, err := os.Open(name)
	mustOKTB(t, err)
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(name, ".gz") {
		r, err = gzip.NewReader(f)
		mustOKTB(t, err)
	}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		if p := strings.Fields(sc.Text()); len(p) >= 2 && p[0][0] != '#' {
			a, _ := strconv.ParseUint(p[0], 10, 64)
			b, _ := strconv.ParseUint(p[1], 10, 64)
			e := df261LabEdge{from: a, to: b}
			if len(p) > 2 {
				e.label = p[2]
			}
			l = append(l, e)
		}
	}
	return l
}

func df261LabEnv(name, def string) string { return cmp.Or(os.Getenv("DF261_"+name), def) }

func df261LabName(v uint64) string {
	return fmt.Sprintf("https://site-%03d.example.org/page/%d", v*2654435761>>20%997, v)
}

// df261LabLoad makes the typed collection of edges.
func df261LabLoad(t testing.TB, s *Store, l []df261LabEdge, urls, ends bool) string {
	typ := "uint64"
	if urls {
		typ = "text"
	}
	key := `"id"`
	if ends {
		key = `"from","to","id"`
	}
	x := &TypedSchema{}
	mustOKTB(t, x.UnmarshalJSON([]byte(fmt.Sprintf(`{"fields":[{"id":1,"name":"from","type":"%s"},{"id":2,"name":"to","type":"%[1]s"},{"id":3,"name":"id","type":"uint64"},{"id":4,"name":"label","type":"text"}],"key":[%s]}`, typ, key))))
	id := must2(s.TypedCreate(x, "")).ID
	df261LabPut(t, s, id, l, 0, urls, ends)
	return id
}

func df261LabOp(e *df261LabEdge, id uint64, urls, ends bool) TypedOp {
	from, to := TypedUint(e.from), TypedUint(e.to)
	if urls {
		from, to = TypedBytes(df261LabName(e.from)), TypedBytes(df261LabName(e.to))
	}
	label := TypedCell{4, TypedBytes(e.label)}
	if ends {
		return TypedOp{Op: "put", Key: []TypedValue{from, to, TypedUint(id)}, Set: []TypedCell{label}}
	}
	return TypedOp{Op: "put", Key: []TypedValue{TypedUint(id)}, Set: []TypedCell{{1, from}, {2, to}, label}}
}

func df261LabPut(t testing.TB, s *Store, id string, l []df261LabEdge, first int, urls, ends bool) {
	for at := 0; at < len(l); at += 1 << 16 {
		b := &TypedBatch{}
		for i := at; i < min(len(l), at+1<<16); i++ {
			b.Ops = append(b.Ops, df261LabOp(&l[i], uint64(first+i), urls, ends))
		}
		must2(s.TypedCommit(id, b))
	}
}

func df261LabDisk(dir string) (n int64) {
	filepath.Walk(dir, func(_ string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			n += fi.Size()
		}
		return nil
	})
	return n
}

// df261LabCost runs fn and says what it took.
func df261LabCost(fn func()) string {
	runtime.GC()
	debug.FreeOSMemory()
	heap := func() uint64 {
		m := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
		metrics.Read(m)
		return m[0].Value.Uint64()
	}
	base, most := heap(), uint64(0)
	stop, done := make(chan bool), make(chan bool)
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			case <-time.After(5 * time.Millisecond):
				most = max(most, heap())
			}
		}
	}()
	var a, b syscall.Rusage
	var ma, mb runtime.MemStats
	runtime.ReadMemStats(&ma)
	syscall.Getrusage(0, &a)
	at := time.Now()
	fn()
	wall := time.Since(at)
	syscall.Getrusage(0, &b)
	runtime.ReadMemStats(&mb)
	close(stop)
	<-done
	cpu := time.Duration(b.Utime.Nano() + b.Stime.Nano() - a.Utime.Nano() - a.Stime.Nano())
	return fmt.Sprintf("%.2f s, CPU %.2f s, heap +%d MiB, allocated %d MiB", wall.Seconds(), cpu.Seconds(), (int64(most)-int64(base))>>20, (mb.TotalAlloc-ma.TotalAlloc)>>20)
}

func df261LabP(l []time.Duration) string {
	slices.Sort(l)
	at := func(p float64) float64 { return float64(l[int(p*float64(len(l)-1))].Nanoseconds()) / 1000 }
	return fmt.Sprintf("p50 %.1f p95 %.1f p99 %.1f us", at(.5), at(.95), at(.99))
}

func df261LabCold(s *Store) {
	s.purgeReadCaches()
	s.vols.adj.mu.Lock()
	clear(s.vols.adj.m)
	s.vols.adj.lru.Init()
	s.vols.adj.bytes = 0
	s.vols.adj.mu.Unlock()
}

func TestDF261Lab(t *testing.T) {
	l := df261LabRead(t, os.Getenv("DF261_DATA"))
	urls, ends := df261LabEnv("IDS", "int") == "url", df261LabEnv("KEY", "id") == "ends"
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	src := ""
	say := func(f string, a ...any) { fmt.Printf("  "+f+"\n", a...) }
	fmt.Printf("%s: %d edges, ids %s, key %s, pages of %d\n", filepath.Base(os.Getenv("DF261_DATA")), len(l), df261LabEnv("IDS", "int"), df261LabEnv("KEY", "id"), adjPageBytes)
	say("load: %s", df261LabCost(func() { src = df261LabLoad(t, s, l, urls, ends) }))
	per := func(n int64) float64 { return float64(n) / float64(len(l)) }
	disk := df261LabDisk(dir)
	say("source: %.1f bytes an edge on disk", per(disk))
	deg := map[uint64]int{}
	for _, e := range l {
		deg[e.from]++
	}
	vs := make([]uint64, 0, len(deg))
	for v := range deg {
		vs = append(vs, v)
	}
	slices.Sort(vs)
	r := rand.New(rand.NewPCG(1, 1))
	some := make([]uint64, 4000) // half by vertex, half by edge: hubs
	for i := range some {
		if some[i] = vs[r.IntN(len(vs))]; i%2 == 1 {
			some[i] = l[r.IntN(len(l))].from
		}
	}
	elem := func(v uint64) IndexValue {
		if urls {
			return IndexText(df261LabName(v))
		}
		return IndexInt(false, v)
	}
	arms := df261LabEnv("ARMS", "adj,idx")
	if strings.Contains(arms, "adj") {
		var res *AdjResult
		say("adjacency: build %s", df261LabCost(func() {
			res = must2(s.AdjCreate(AdjacencyDef{Source: src, From: IndexField{Path: "from"}, To: IndexField{Path: "to"}, Label: &IndexField{Path: "label"}}, AdjRefreshOptions{}))
		}))
		now := df261LabDisk(dir)
		x := must2(s.AdjOpen(res.ID, 0))
		pages, bytes, by := 0, int64(0), map[byte]int64{}
		it := x.rd.view.iter("")
		for it.next() {
			v := must2(recDecode(it.val))
			pages++
			bytes += v.length()
			by[it.key[0]] += v.length()
		}
		say("adjacency: %.2f bytes an edge on disk (both ways); pages %.2f, names %.2f; %d rows, %d steps, form %s, %d vertices", per(now-disk), per(by[6]), per(bytes-by[6]), pages, res.Steps, x.st.Form, max(x.st.Named, int64(len(deg))))
		disk = now
		var sum uint64
		ask := func(l []uint64, cold, keys bool) (out []time.Duration) {
			it := x.Iter(false)
			for _, v := range l {
				if cold {
					df261LabCold(s)
					it = x.Iter(false)
				}
				at := time.Now()
				n, ok, err := x.Vertex(elem(v))
				if !ok || err != nil {
					t.Fatal(v, err)
				}
				k := 0
				for it.Seek(n, nil); it.Next(); k++ {
					sum += it.Neighbor()
					if keys {
						e, err := it.Edge()
						mustOK(t, err)
						sum += uint64(len(e))
					}
				}
				out = append(out, time.Since(at))
				if k != deg[v] {
					t.Fatalf("%d edges of %d, want %d: %v", k, v, deg[v], it.Err())
				}
			}
			return out
		}
		say("adjacency: neighbourhoods, cold caches: %s", df261LabP(ask(some[:400], true, false)))
		ask(some, false, true)
		say("adjacency: neighbourhoods, warm: %s; again %s; with keys %s", df261LabP(ask(some, false, false)), df261LabP(ask(some, false, false)), df261LabP(ask(some, false, true)))
		for _, in := range []bool{false, true} {
			for _, keys := range []bool{false, true} {
				n := 0
				nums := make([]uint64, 0, len(vs))
				for _, v := range vs {
					k, _, err := x.Vertex(elem(v))
					mustOK(t, err)
					nums = append(nums, k)
				}
				at := time.Now()
				mustOK(t, x.Expand(context.Background(), in, nums, nil, func(i int, it *AdjIter) error {
					for it.Next() {
						n++
						if keys {
							if _, err := it.Edge(); err != nil {
								return err
							}
						}
					}
					return nil
				}))
				say("adjacency: all lists in order, in %v, keys %v: %.1f M edges/s (%d)", in, keys, float64(n)/time.Since(at).Seconds()/1e6, n)
			}
		}
		x.Close()
		// Changes that are all over the graph.
		first := len(l)
		for _, n := range []int{1, 20, 1000, 1, 20, 1000, 20000} {
			var b []df261LabEdge
			for range n {
				b = append(b, df261LabEdge{l[r.IntN(len(l))].from, l[r.IntN(len(l))].to, "new"})
			}
			df261LabPut(t, s, src, b, first, urls, ends)
			first += n
			d := df261LabDisk(dir)
			at := time.Now()
			res := must2(s.AdjRefresh(res.ID, AdjRefreshOptions{}))
			say("adjacency: %d new edges: %.1f ms, %d bytes of nodes and pages, %d on disk, %d runs, %d folded", n, time.Since(at).Seconds()*1000, res.Written, df261LabDisk(dir)-d, len(res.State.Runs), res.Folded)
		}
		var none []time.Duration
		x = must2(s.AdjOpen(res.ID, 0))
		for i := range 3000 { // vertices without edges
			at := time.Now()
			if n, ok, err := x.Vertex(elem(1<<40 + uint64(i)*7919)); err != nil || ok && must2(x.Degree(false, n, nil)) != 0 {
				t.Fatal(ok, err)
			}
			none = append(none, time.Since(at))
		}
		say("adjacency: vertices that have no edges: %s", df261LabP(none))
		x.Close()
		x = must2(s.AdjOpen(res.ID, 0))
		clear(deg)
		for _, v := range some {
			deg[v] = int(must2(x.Degree(false, df261Sure(x.Vertex(elem(v))), nil)))
		}
		ask(some, false, false)
		say("adjacency: neighbourhoods with %d runs, warm: %s", len(x.st.Runs), df261LabP(ask(some, false, false)))
		at := time.Now()
		must2(s.AdjVerify(t.Context(), res.ID, 0))
		say("adjacency: proof %.1f s", time.Since(at).Seconds())
		x.Close()
		disk = df261LabDisk(dir)
	}
	if strings.Contains(arms, "idx") {
		var id [2]string
		def := func(a, b string) IndexDef {
			return IndexDef{Source: src, Fields: []IndexField{{Path: a}, {Path: "label"}, {Path: b}}}
		}
		say("postings: build %s", df261LabCost(func() {
			id[0] = must2(s.IndexCreate(def("from", "to"), IndexRefreshOptions{})).ID
			id[1] = must2(s.IndexCreate(def("to", "from"), IndexRefreshOptions{})).ID
		}))
		say("postings: %.2f bytes an edge on disk (both ways)", per(df261LabDisk(dir)-disk))
		ix := must2(s.IndexOpen(id[0], 0))
		ask := func(l []uint64, cold bool) (out []time.Duration) {
			for _, v := range l {
				if cold {
					df261LabCold(s)
				}
				at := time.Now()
				lo, hi, err := ix.bounds(&IndexQuery{Eq: []IndexValue{elem(v)}})
				mustOK(t, err)
				m := ix.merge(nil, lo, hi, false)
				for e, ok := m.live(); ok; e, ok = m.live() {
					if _, err := ix.entry(e); err != nil {
						t.Fatal(err)
					}
				}
				mustOK(t, m.err)
				out = append(out, time.Since(at))
			}
			return out
		}
		say("postings: neighbourhoods, cold caches: %s", df261LabP(ask(some[:400], true)))
		ask(some, false)
		say("postings: neighbourhoods, warm: %s; again %s", df261LabP(ask(some, false)), df261LabP(ask(some, false)))
		at, n := time.Now(), 0
		m := ix.merge(nil, "", "", false)
		for e, ok := m.live(); ok; e, ok = m.live() {
			ix.entry(e)
			n++
		}
		say("postings: all in order: %.1f M edges/s", float64(n)/time.Since(at).Seconds()/1e6)
		ix.Close()
		first := 1 << 30
		for _, n := range []int{1, 20, 1000, 1, 20, 1000, 20000} {
			var b []df261LabEdge
			for range n {
				b = append(b, df261LabEdge{l[r.IntN(len(l))].from, l[r.IntN(len(l))].to, "new"})
			}
			df261LabPut(t, s, src, b, first, urls, ends)
			first += n
			d := df261LabDisk(dir)
			at := time.Now()
			w := int64(0)
			for _, x := range id {
				res := must2(s.IndexRefresh(x, IndexRefreshOptions{}))
				w += res.NodeBytes
			}
			say("postings: %d new edges: %.1f ms, %d bytes of nodes, %d on disk", n, time.Since(at).Seconds()*1000, w, df261LabDisk(dir)-d)
		}
	}
}

// TestDF261LabRevisions follows real revisions of a graph: DF261_DIR has edge lists, one a file, in the order of their names; edges are keyed by their ends, so the label of one may change. It compares
// runs and folds with writing everything again and with postings, and writes what the index says of some generations to DF261_OUT for code/judge.py.
func TestDF261LabRevisions(t *testing.T) {
	files := must2(filepath.Glob(os.Getenv("DF261_DIR") + "/*.txt"))
	slices.Sort(files)
	s := must2(OpenStore(t.TempDir()))
	defer s.Close()
	x := &TypedSchema{}
	mustOK(t, x.UnmarshalJSON([]byte(`{"fields":[{"id":1,"name":"from","type":"uint64"},{"id":2,"name":"to","type":"uint64"},{"id":4,"name":"label","type":"text"}],"key":["from","to"]}`)))
	src := must2(s.TypedCreate(x, "")).ID
	out := bufio.NewWriter(must2(os.Create(os.Getenv("DF261_OUT"))))
	defer out.Flush()
	type ends struct{ from, to uint64 }
	was := map[ends]string{}
	var id, plain string
	var post [2]string
	var wrote, again, posted, changed, edges int64
	var took, tookPost, tookAgain time.Duration
	hows, mostRuns := map[string]int{}, 0
	gens := map[int]uint64{}
	for i, f := range files {
		now := map[ends]string{}
		for _, e := range df261LabRead(t, f) {
			now[ends{e.from, e.to}] = e.label
		}
		b := &TypedBatch{}
		for k, l := range now {
			if old, ok := was[k]; !ok || old != l {
				b.Ops = append(b.Ops, TypedOp{Op: "put", Key: []TypedValue{TypedUint(k.from), TypedUint(k.to)}, Set: []TypedCell{{4, TypedBytes(l)}}})
			}
		}
		for k := range was {
			if _, ok := now[k]; !ok {
				b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: []TypedValue{TypedUint(k.from), TypedUint(k.to)}})
			}
		}
		was = now
		if len(b.Ops) == 0 {
			continue
		}
		gens[i] = must2(s.TypedCommit(src, b)).Root.Gen
		def := AdjacencyDef{Source: src, From: IndexField{Path: "from"}, To: IndexField{Path: "to"}, Label: &IndexField{Path: "label"}}
		postings := func(a, b string) IndexDef {
			return IndexDef{Source: src, Fields: []IndexField{{Path: a}, {Path: "label"}, {Path: b}}}
		}
		if id == "" {
			id, plain = must2(s.AdjCreate(def, AdjRefreshOptions{})).ID, must2(s.AdjCreate(def, AdjRefreshOptions{})).ID
			post = [2]string{must2(s.IndexCreate(postings("from", "to"), IndexRefreshOptions{})).ID, must2(s.IndexCreate(postings("to", "from"), IndexRefreshOptions{})).ID}
			continue
		}
		changed += int64(len(b.Ops))
		at := time.Now()
		res := must2(s.AdjRefresh(id, AdjRefreshOptions{}))
		took += time.Since(at)
		wrote += res.Written
		hows[res.How]++
		mostRuns = max(mostRuns, len(res.State.Runs))
		edges = res.State.Records
		at = time.Now()
		again += must2(s.AdjRefresh(plain, AdjRefreshOptions{Rebuild: true})).Written
		tookAgain += time.Since(at)
		at = time.Now()
		for _, p := range post {
			posted += must2(s.IndexRefresh(p, IndexRefreshOptions{})).NodeBytes
		}
		tookPost += time.Since(at)
	}
	n := float64(len(gens) - 1)
	fmt.Printf("%d revisions, the last of %d edges; %.0f changed a revision; %v, at most %d runs\n", len(gens), edges, float64(changed)/n, hows, mostRuns)
	fmt.Printf("  adjacency:           %8.0f bytes and %6.1f ms a revision\n", float64(wrote)/n, took.Seconds()*1000/n)
	fmt.Printf("  adjacency, all new:  %8.0f bytes and %6.1f ms\n", float64(again)/n, tookAgain.Seconds()*1000/n)
	fmt.Printf("  two postings:        %8.0f bytes and %6.1f ms\n", float64(posted)/n, tookPost.Seconds()*1000/n)
	for _, i := range []int{1, len(files) / 3, len(files) / 2, len(files) - 1} {
		root := must2(s.RecordsRootAt(src, gens[i]))
		x := must2(s.AdjFor(t.Context(), id, root, -1))
		for dir := range 2 {
			for v := range uint64(1 << 16) {
				it := x.Iter(dir == 1)
				for it.Seek(v, nil); it.Next(); {
					l := must2(x.Label(it.Label()))
					fmt.Fprintln(out, filepath.Base(files[i]), dir, v, it.Neighbor(), l.bytes())
				}
				mustOK(t, it.Err())
			}
		}
		fmt.Printf("  %s: %s, %d edges\n", filepath.Base(files[i]), x.Answers(root), x.Source().Records)
		x.Close()
	}
}

// TestDF261LabRemote has the packs of a store with an index behind a link of DF261_RTT ms and asks for neighbourhoods with empty caches: one vertex, then the edges of all its
// neighbours, by Expand and one after the other.
func TestDF261LabRemote(t *testing.T) {
	l := df261LabRead(t, os.Getenv("DF261_DATA"))
	rtt := must2(strconv.Atoi(df261LabEnv("RTT", "20")))
	dir := t.TempDir()
	local := must2(OpenStore(dir))
	urls := df261LabEnv("IDS", "int") == "url"
	src := df261LabLoad(t, local, l, urls, false)
	id := must2(local.AdjCreate(AdjacencyDef{Source: src, From: IndexField{Path: "from"}, To: IndexField{Path: "to"}, Label: &IndexField{Path: "label"}}, AdjRefreshOptions{})).ID
	mustOK(t, local.Close())
	s, link := df261Offload(t, dir, time.Duration(rtt)*time.Millisecond)
	defer s.Close()
	remoteDiskCacheBytes = 0
	x := must2(s.AdjOpen(id, 0))
	defer x.Close()
	elem := func(v uint64) IndexValue {
		if urls {
			return IndexText(df261LabName(v))
		}
		return IndexInt(false, v)
	}
	r := rand.New(rand.NewPCG(2, 2))
	for _, way := range []string{"one vertex", "its neighbours, Expand", "its neighbours, one by one"} {
		var took []time.Duration
		var reqs, bytes, edges int64
		const asks = 40
		for range asks {
			v := df261Sure(x.Vertex(elem(l[r.IntN(len(l))].from)))
			var near []uint64
			it := x.Iter(false)
			for it.Seek(v, nil); it.Next(); {
				near = append(near, it.Neighbor())
			}
			mustOK(t, it.Err())
			if len(near) > 200 {
				near = near[:200]
			}
			df261LabCold(s)
			closeRemoteStore(dir)
			a, b := link.n.Load(), link.bytes.Load()
			at := time.Now()
			count := func(it *AdjIter) error {
				for it.Next() {
					edges++
				}
				return it.Err()
			}
			switch way {
			case "one vertex":
				it = x.Iter(false)
				it.Seek(v, nil)
				mustOK(t, count(it))
			case "its neighbours, Expand":
				mustOK(t, x.Expand(t.Context(), false, near, nil, func(_ int, it *AdjIter) error { return count(it) }))
			default:
				it = x.Iter(false)
				for _, n := range near {
					it.Seek(n, nil)
					mustOK(t, count(it))
				}
			}
			took = append(took, time.Since(at))
			reqs, bytes = reqs+link.n.Load()-a, bytes+link.bytes.Load()-b
		}
		fmt.Printf("  %-28s %s; %.1f requests, %.0f KB, %.0f edges\n", way, df261LabP(took), float64(reqs)/asks, float64(bytes)/asks/1000, float64(edges)/asks)
	}
}

// df261Link delays ranged reads as a link does and counts them.
type df261Link struct {
	h        http.Handler
	rtt      time.Duration
	on       atomic.Bool
	n, bytes atomic.Int64
}

func (l *df261Link) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if l.on.Load() && r.Method == http.MethodGet {
		l.n.Add(1)
		time.Sleep(l.rtt)
		w = &df261Count{w, l}
	}
	l.h.ServeHTTP(w, r)
}

type df261Count struct {
	http.ResponseWriter
	l *df261Link
}

func (w *df261Count) Write(p []byte) (int, error) {
	w.l.bytes.Add(int64(len(p)))
	return w.ResponseWriter.Write(p)
}

// df261Offload moves all packs of a closed store behind a link and opens it.
func df261Offload(t *testing.T, dir string, rtt time.Duration) (*Store, *df261Link) {
	far := must2(OpenStore(filepath.Join(t.TempDir(), "far")))
	t.Cleanup(func() { far.Close() })
	mustOK(t, far.CreateBucket("remote-packs"))
	creds := Credentials{AccessKeyID: "AKIADF22REMOTEACCESS1", SecretAccessKey: "DF22RemoteSecretKeyForZeroS3Tests012345"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	l := &df261Link{h: NewServer(far, creds, "us-east-1"), rtt: rtt}
	ts := httptest.NewServer(l)
	t.Cleanup(ts.Close)
	must2(tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}))
	mustOK(t, RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Prefix: "df261", Region: "us-east-1"}))
	s := must2(OpenStore(dir))
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	rep := must2(s.remoteOffload(opt))
	fmt.Printf("  %d packs, %.1f MB offloaded\n", rep.Packs, float64(rep.PackBytes)/1e6)
	mustOK(t, s.Close())
	l.on.Store(true)
	return must2(OpenStore(dir)), l
}

func df261Sure[T any](v T, ok bool, err error) T {
	if !ok || err != nil {
		panic(fmt.Sprint(ok, err))
	}
	return v
}
