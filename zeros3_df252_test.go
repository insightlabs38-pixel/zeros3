package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df252Source makes a collection of the rows of a model: field v is binary, or a vector of section 16zz10.
func df252Source(t testing.TB, s *Store, rows df249Model, typ string) string {
	t.Helper()
	x := df244Schema(t, strings.Replace(df249Schema, `"type":"binary"`, `"type":"`+typ+`"`, 1))
	id := must2(s.TypedCreate(x, "")).ID
	df252Put(t, s, id, rows, nil)
	return id
}

func df252Put(t testing.TB, s *Store, id string, rows df249Model, del []int64) {
	t.Helper()
	rd := must2(s.TypedOpen(id, 0))
	x := rd.schema
	rd.Close()
	b := &TypedBatch{}
	flush := func() {
		if len(b.Ops) > 0 {
			must2(s.TypedCommit(id, b))
		}
		b = &TypedBatch{}
	}
	for _, k := range slices.Sorted(maps.Keys(rows)) {
		if b.Ops = append(b.Ops, df249Op(x, k, fmt.Sprint("row ", k), rows[k])); len(b.Ops) == 20000 {
			flush()
		}
	}
	for _, k := range del {
		b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: []TypedValue{TypedInt(k)}})
	}
	flush()
}

func df252Small(t testing.TB) {
	df249Set(t, &annFlat, 60)
	df249Set(t, &cellCentrePage, 300)
	df249Set(t, &annTail, func(n int) int { return 24 })
}

// df252Check holds a generation of an index against the model of its source's: the check finds nothing, answers over all cells are the truth, other
// answers show true distances of rows that may be given, and nothing of a row that is not there. It gives the recall of four cells.
func df252Check(t *testing.T, s *Store, ann, id string, gen uint64, m df249Model, r *rand.Rand, metric string, ask func() []float32) float64 {
	t.Helper()
	src := must2(s.RecordsOpen(id, gen))
	defer src.Close()
	x, err := s.AnnFor(ann, src.root)
	mustOK(t, err)
	defer x.Close()
	c := must2(s.AnnVerify(ann, x.Root().Gen))
	if len(c.Problems) > 0 {
		t.Fatalf("generation %d: %v", gen, c.Problems)
	}
	if c.Compared != int64(len(m)) {
		t.Fatalf("generation %d: compared %d rows of %d", gen, c.Compared, len(m))
	}
	found, of := 0, 0
	for i := range 16 {
		q, k := ask(), 1+r.IntN(12)
		for !slices.ContainsFunc(q, func(x float32) bool { return x != 0 }) { // it has no cosine
			q = ask()
		}
		var match func(int64) bool
		var by annMatch
		if i%4 == 1 {
			n := int64(2 + r.IntN(40))
			match = func(id int64) bool { return id%n == 0 }
			by = df252Match(t, m, match)
		}
		truth, at := df249Truth(m, metric, q, match)
		for _, o := range []AnnQuery{{Scan: true, Read: 4 * (len(m) + 1)}, {Effort: 4}, {Effort: 1}, {}} {
			o.Vector, o.K, o.Match = q, k, by
			a, err := x.Search(t.Context(), src, o)
			mustOK(t, err)
			if a.How != "cells" && a.How != "codes" || o.Scan && !a.Complete || len(a.Hits) > k {
				t.Fatalf("%+v of %+v", a, o)
			}
			if rows := max(o.Read, annEffort(k)); a.Complete && len(truth) > rows {
				t.Fatalf("complete, of %d rows, and it kept %d: %+v", len(truth), rows, a)
			}
			if want := min(k, len(truth)); a.Complete && len(a.Hits) != want || len(a.Hits) < want && a.Cells < x.State().Cells {
				t.Fatalf("%d hits of %d: %+v", len(a.Hits), want, a)
			}
			seen := map[string]bool{}
			for j, h := range a.Hits {
				d, ok := at[h.Key]
				if !ok || !df249Near(d, h.Distance) || seen[h.Key] || j > 0 && annHitCmp(a.Hits[j-1], h) >= 0 {
					t.Fatalf("hit %d %q at %v, truly %v %v", j, h.Key, h.Distance, d, ok)
				}
				if seen[h.Key] = true; a.Complete && !df249Near(truth[j], h.Distance) {
					t.Fatalf("hit %d at %v, the truth has %v (%+v)", j, h.Distance, truth[j], a)
				}
				if o.Effort == 4 && match == nil {
					found += b2i(h.Distance <= truth[min(k, len(truth))-1]*(1+1e-9)+1e-9)
				}
			}
			if o.Effort == 4 && match == nil {
				of += min(k, len(truth))
			}
		}
	}
	return float64(found) / float64(max(1, of))
}

// df252Match makes a filter of keys from one of the model's.
func df252Match(t testing.TB, m df249Model, match func(int64) bool) annMatch {
	may := map[string]bool{}
	for id := range m {
		may[df249Key(id)] = match(id)
	}
	return func(keys []string, ok []bool) error {
		for i, k := range keys {
			v, is := may[k]
			if !is {
				t.Errorf("asked about %q, which is no row", k)
			}
			ok[i] = v
		}
		return nil
	}
}

// Batches of every kind on a source, each followed by a refresh, a transaction that takes the index along, or nothing; then every generation
// that was indexed is asked again after a reopen.
func TestDF252CellsModel(t *testing.T) {
	df252Small(t)
	for seed, metric := range []string{"l2sq", "cosine", "ip"} {
		t.Run(metric, func(t *testing.T) {
			r := rand.New(rand.NewPCG(252, uint64(seed)))
			dir := t.TempDir()
			s := must2(OpenStore(dir))
			const dim = 12
			typ := []string{"binary", "vector(float32,12)", "binary"}[seed]
			vec := func() []float32 {
				v := df249Vec(r, dim, nil, 1)
				if r.IntN(3) == 0 { // near one of few places
					c := rand.New(rand.NewPCG(7, r.Uint64N(6)))
					for i := range v {
						v[i] = v[i]*.05 + float32(c.NormFloat64()*3)
					}
				}
				if r.IntN(15) == 0 {
					clear(v)
				}
				return v
			}
			m := df249Model{}
			for i := range 30 {
				m[int64(i)] = vec()
			}
			id := df252Source(t, s, m, typ)
			def := VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Metric: metric, Layout: "cells", Cell: 8, Copies: 1 + seed*2}
			if typ == "binary" {
				def.Dim = dim
			}
			res := must2(s.AnnCreate(def, AnnRefreshOptions{}))
			past, how := map[uint64]df249Model{}, map[string]int{}
			recall, rounds := 0.0, 0
			for step := range 40 {
				rows, del := df249Model{}, []int64(nil)
				n := 1 + r.IntN(12)
				if step == 4 || step == 25 {
					n = 150
				}
				for range n {
					k := int64(r.IntN(700))
					switch {
					case r.IntN(4) == 0 && m[k] != nil:
						if _, twice := rows[k]; !twice && !slices.Contains(del, k) {
							del = append(del, k)
						}
					case slices.Contains(del, k):
					case r.IntN(10) == 0:
						rows[k] = nil
					case r.IntN(5) == 0: // the vector that it has, or another row's
						if v := m[k-k%3]; v != nil {
							rows[k] = v
						}
					default:
						rows[k] = vec()
					}
				}
				if step == 20 { // most go at once
					for k := range m {
						if k%8 != 0 && !slices.Contains(del, k) {
							del = append(del, k)
							delete(rows, k)
						}
					}
				}
				maps.Copy(m, rows)
				for _, k := range del {
					delete(m, k)
				}
				if len(rows)+len(del) == 0 {
					continue
				}
				if step%5 == 3 {
					b := &TypedBatch{}
					rd := must2(s.TypedOpen(id, 0))
					for k, v := range rows {
						b.Ops = append(b.Ops, df249Op(rd.schema, k, "txn", v))
					}
					rd.Close()
					for _, k := range del {
						b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: []TypedValue{TypedInt(k)}})
					}
					_, err := s.Transact(t.Context(), TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: id, Typed: b, Indexes: []string{res.ID}}}})
					if errors.Is(err, errAnnStale) { // it has to be built again: nothing was committed
						df252Put(t, s, id, rows, del)
					} else {
						mustOK(t, err)
						how["transaction"]++
						if src := must2(s.RecordsOpen(id, 0)); true { // it answers at once
							x := must2(s.AnnFor(res.ID, src.root))
							x.Close()
							src.Close()
						}
					}
					must2(s.AnnRefresh(res.ID, AnnRefreshOptions{}))
				} else {
					df252Put(t, s, id, rows, del)
					src := must2(s.RecordsOpen(id, 0))
					if _, err := s.AnnFor(res.ID, src.root); err != nil && !errors.Is(err, errAnnStale) {
						t.Fatalf("a stale index: %v", err)
					}
					src.Close()
					if step%7 == 6 {
						continue // the index lags
					}
					if step%11 == 10 { // what the index was made from is gone
						must2(s.RecordsRetain(id, 1))
						clear(past)
					}
					x := must2(s.AnnRefresh(res.ID, AnnRefreshOptions{}))
					how[x.How+" by "+x.Compared]++
					if x.Linked > 0 && x.How == "refreshed" {
						how["entered"]++
					}
				}
				g := must2(s.RecordsRootAt(id, 0)).Gen
				past[g] = maps.Clone(m)
				recall += df252Check(t, s, res.ID, id, g, m, r, metric, vec)
				rounds++
			}
			t.Log(how, "recall with 4 cells", recall/float64(rounds))
			for _, k := range []string{"refreshed by difference", "refreshed by rows", "rebuilt by rows", "entered", "transaction"} {
				if how[k] == 0 {
					t.Errorf("never %s", k)
				}
			}
			mustOK(t, s.Close())
			s = b4OpenMaint(t, dir)
			for g, was := range past {
				df252Check(t, s, res.ID, id, g, was, r, metric, vec)
			}
			df249GC(t, s)
			df252Check(t, s, res.ID, id, 0, m, r, metric, vec)
			mustOK(t, s.Close())
		})
	}
}

// Islands of very different sizes, many equal rows, and a corpus where means are short: recall is had from few cells, rows lie in no more cells than they
// may, and equal sources give equal indexes, on one core or four, whatever the history.
func TestDF252CellsBuild(t *testing.T) {
	r := rand.New(rand.NewPCG(2, 52))
	rows := df249Model{}
	centers := make([][]float32, 40)
	for i := range centers {
		centers[i] = df249Vec(r, 24, nil, 4)
	}
	for i := range 6000 {
		c := centers[r.IntN(1+r.IntN(len(centers)))]
		rows[int64(i)] = df249Vec(r, 24, [][]float32{c}, 1)
		if i%5 == 0 {
			rows[int64(i)] = centers[i%3]
		}
	}
	for _, metric := range []string{"cosine", "ip", "l2sq"} {
		s := newTestStore(t)
		id := df252Source(t, s, rows, "vector(float32,24)")
		def := VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Metric: metric, Layout: "cells"}
		x := must2(s.AnnCreate(def, AnnRefreshOptions{}))
		st := x.State
		if st.Cells < 50 || st.Recent != 0 || st.Entered <= st.Rows+50 || st.Entered > 4*st.Rows || x.How != "built" {
			t.Fatalf("%s: %+v", metric, st)
		}
		ask := func() []float32 { return df249Vec(r, 24, [][]float32{centers[r.IntN(len(centers))]}, 1) }
		src := must2(s.RecordsOpen(id, 0))
		rd := must2(s.AnnFor(x.ID, src.root))
		for i := range rd.g.cells.centres {
			if c := &rd.g.cells.centres[i]; metric == "cosine" && math.Abs(c.pt.norm-1) > .02 {
				t.Fatalf("centre %d has the squared length %v", i, c.pt.norm)
			}
		}
		found := 0
		for range 100 {
			q := ask()
			truth, _ := df249Truth(rows, metric, q, nil)
			a := must2(rd.Search(t.Context(), src, AnnQuery{Vector: q, K: 10, Effort: 12}))
			for _, h := range a.Hits {
				found += b2i(h.Distance <= truth[9]+1e-9)
			}
			if a.Cells != 12 || a.Complete {
				t.Fatalf("%+v", a)
			}
		}
		if t.Logf("%s: %d cells, %d entries, recall %.3f with 12", metric, st.Cells, st.Entered, float64(found)/1000); found < 950 {
			t.Errorf("%s: %d of 1000 found", metric, found)
		}
		rd.Close()
		src.Close()
		df252Check(t, s, x.ID, id, 0, rows, r, metric, ask)
		// Another history: half of the rows first, others that go again, one core.
		half := df249Model{}
		for k, v := range rows {
			if k%2 == 0 || k > 5500 {
				half[k] = v
			}
		}
		half[70000], half[1] = ask(), ask()
		id2 := df252Source(t, s, half, "vector(float32,24)")
		def.Source = id2
		y := must2(s.AnnCreate(def, AnnRefreshOptions{}))
		df252Put(t, s, id2, rows, []int64{70000})
		func() {
			defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
			y = must2(s.AnnRefresh(y.ID, AnnRefreshOptions{Rebuild: true}))
		}()
		if !slices.EqualFunc(df252Pages(t, s, x.ID), df252Pages(t, s, y.ID), bytes.Equal) {
			t.Errorf("%s: another index of the same rows", metric)
		}
	}
}

// df252Pages are all records of an index but what names its source.
func df252Pages(t testing.TB, s *Store, id string) (out [][]byte) {
	rd := must2(s.RecordsOpen(id, 0))
	defer rd.Close()
	it := rd.view.iter("")
	for it.next() {
		if it.key[0] != 0 {
			out = append(out, []byte(it.key), it.val)
		}
	}
	mustOKTB(t, it.err())
	return out
}

// A small refresh writes little and is found at once; what is recent goes into cells later; forks, stages, files and deletions are those of any
// collection; a row that comes back, or changes twice, is there once.
func TestDF252CellsLifecycle(t *testing.T) {
	s := b4OpenMaint(t, t.TempDir())
	r := rand.New(rand.NewPCG(6, 52))
	rows := df249Model{}
	ask := func() []float32 { return df249Vec(r, 300, nil, 1) } // codes too large for a leaf: recent rows have chunks
	for i := range 2500 {
		rows[int64(i)] = ask()
	}
	id := df252Source(t, s, rows, "vector(float32,300)")
	x := must2(s.AnnCreate(VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Metric: "cosine", Layout: "cells", Bits: 16}, AnnRefreshOptions{}))
	must2(s.AnnSetReport(x.ID, []byte("measured")))
	some := df249Model{9001: ask(), 9002: ask(), 17: ask()}
	step := func(rows df249Model, put df249Model, del []int64) *AnnResult {
		t.Helper()
		maps.Copy(rows, put)
		for _, k := range del {
			delete(rows, k)
		}
		df252Put(t, s, id, put, del)
		y := must2(s.AnnRefresh(x.ID, AnnRefreshOptions{}))
		df252Check(t, s, x.ID, id, 0, rows, r, "cosine", ask)
		return y
	}
	y := step(rows, some, []int64{30})
	if y.Added != 3 || y.Gone != 2 || y.Linked != 0 || y.State.Recent != 3 || y.State.Gone != 2 || y.Bytes+y.NodeBytes > 80<<10 {
		t.Fatalf("few rows: %+v", y)
	}
	if y = step(rows, df249Model{17: ask(), 30: rows[31], 9002: nil}, []int64{9001}); y.State.Recent != 2 || y.State.Gone != 2 {
		t.Fatalf("changed twice, back again, gone while recent: %+v", y)
	}
	src := must2(s.RecordsOpen(id, 0))
	rd := must2(s.AnnFor(x.ID, src.root))
	if b := must2(rd.Report()); string(b) != "measured" {
		t.Fatalf("report %q", b)
	}
	if a := must2(rd.Search(t.Context(), src, AnnQuery{Vector: rows[17], K: 1, Effort: 1})); a.Hits[0].Key != df249Key(17) || a.Cells != 1 {
		t.Fatalf("a recent row: %+v", a)
	}
	// Nothing more is read for who has given up.
	late, stop := context.WithCancel(t.Context())
	stop()
	if err := s.recLoad(late, 50, func(i int) *recVal { return &rd.g.cells.refs[i] }, func(int, []byte) error { t.Error("a page was read"); return nil }); !errors.Is(err, context.Canceled) {
		t.Errorf("given up: %v", err)
	}
	// A budget ends the question early and says so; one that is too small still reads a cell.
	full := must2(rd.Search(t.Context(), src, AnnQuery{Vector: rows[40], K: 5, Effort: 20}))
	if a := must2(rd.Search(t.Context(), src, AnnQuery{Vector: rows[40], K: 5, Effort: 20, Budget: 100 << 10})); !a.Short || a.Cells == 0 || a.Cells >= full.Cells || a.Complete || full.Short || len(a.Hits) != 5 {
		t.Fatalf("a budget: %+v, without %+v", a, full)
	}
	if a := must2(rd.Search(t.Context(), src, AnnQuery{Vector: rows[40], K: 5, Budget: 1})); !a.Short || a.Cells != 1 || a.Hits[0].Key != df249Key(40) {
		t.Fatalf("a small budget: %+v", a)
	}
	// What walks over links need is not there, and says so.
	if rd.Nodes() != 0 || len(rd.Entries()) != 0 {
		t.Fatal("vertices")
	}
	rd.Close()
	src.Close()
	stage := must2(s.RecordsFork(id, 0, ""))
	more := df249Model{}
	for i := range 400 {
		more[int64(20000+i)] = ask()
	}
	df252Put(t, s, stage.ID, more, []int64{17, 40})
	if y = must2(s.AnnRefresh(x.ID, AnnRefreshOptions{Source: stage.ID})); y.State.Source != stage.ID || y.Linked != 401 || y.State.Recent+y.State.Gone != 0 {
		t.Fatalf("a stage: %+v", y)
	}
	if y = step(rows, more, []int64{17, 40}); y.Changes != 0 || y.State.Source != id {
		t.Fatalf("the same rows under another name: %+v", y)
	}
	must2(s.RecordsRetain(id, 1))
	df252Put(t, s, id, nil, []int64{20399})
	delete(rows, 20399)
	must2(s.RecordsRetain(id, 1))
	if y = must2(s.AnnRefresh(x.ID, AnnRefreshOptions{})); y.Compared != "rows" || y.Gone != 1 || y.Added != 0 || y.How != "refreshed" {
		t.Fatalf("by rows: %+v", y)
	}
	df252Check(t, s, x.ID, id, 0, rows, r, "cosine", ask)
	o := newTestStore(t)
	for _, c := range []string{id, x.ID} {
		var f bytes.Buffer
		must2(s.RecordsExport(&f, c, 0, 0))
		must2(o.RecordsImport(&f, false))
	}
	df252Check(t, o, x.ID, id, 0, rows, r, "cosine", ask)
	mustOK(t, s.RecordsDelete(x.ID))
	df249GC(t, s)
}

// df252Link is a remote tier a round trip away. A wave is a time in which requests are under way: what is asked for together is one.
type df252Link struct {
	h           http.Handler
	rtt         atomic.Int64
	bad         atomic.Bool
	mu          sync.Mutex
	busy        int
	gets, waves int
	bytes       int64
	hook        atomic.Pointer[func()]
}

func (l *df252Link) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet || r.Header.Get("Range") == "" {
		l.h.ServeHTTP(w, r)
		return
	}
	var a, b int64
	fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &a, &b)
	l.mu.Lock()
	if l.busy++; l.busy == 1 {
		l.waves++
	}
	l.gets++
	l.bytes += b - a + 1
	l.mu.Unlock()
	if f := l.hook.Load(); f != nil {
		(*f)()
	}
	time.Sleep(time.Duration(l.rtt.Load()))
	if l.bad.Load() {
		w = &df164Flip{ResponseWriter: w}
	}
	l.h.ServeHTTP(w, r)
	l.mu.Lock()
	l.busy--
	l.mu.Unlock()
}

func (l *df252Link) take() (gets, waves int, bytes int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	gets, waves, bytes = l.gets, l.waves, l.bytes
	l.gets, l.waves, l.bytes = 0, 0, 0
	return
}

// df252Far moves every chunk of a store into packs of a remote tier behind a link.
func df252Far(t *testing.T, dir string) *df252Link {
	t.Helper()
	rem := newDF22Remote(t)
	l := &df252Link{h: http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		NewServer(rem.store, Credentials{AccessKeyID: "AKIADF22REMOTEACCESS1", SecretAccessKey: "DF22RemoteSecretKeyForZeroS3Tests012345"}, "us-east-1").ServeHTTP(w, q)
	})}
	ts := httptest.NewServer(l)
	t.Cleanup(ts.Close)
	_, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, err)
	mustOK(t, RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: rem.bucket, Prefix: "df252", Region: "us-east-1"}))
	s := df167Open(t, dir)
	rep := must2(s.remoteOffload(df167Opt()))
	if rep.Packs == 0 {
		t.Fatal("nothing was offloaded")
	}
	mustOK(t, s.Close())
	closeRemoteStore(dir)
	return l
}

// df252Ask answers questions over a store just opened, and counts what they took: the first (opening included), and the mean of the others.
func df252Ask(t *testing.T, dir string, l *df252Link, ann, id string, qs [][]float32, o AnnQuery) (out []string, first, each [3]float64) {
	t.Helper()
	s := df167Open(t, dir)
	defer func() { s.Close(); closeRemoteStore(dir) }()
	l.take()
	for i, q := range qs {
		src := must2(s.RecordsOpen(id, 0))
		x := must2(s.AnnFor(ann, src.root))
		o.Vector, o.K = q, 10
		a, err := x.Search(t.Context(), src, o)
		mustOK(t, err)
		out = append(out, fmt.Sprint(a.Hits, a.Complete, a.Cells))
		x.Close()
		src.Close()
		n, w, b := l.take()
		if got := [3]float64{float64(n), float64(w), float64(b)}; i == 0 {
			first = got
		} else {
			for j := range each {
				each[j] += got[j] / float64(len(qs)-1)
			}
		}
	}
	return out, first, each
}

// On a remote tier: the same answers as from the local store, plans or not, graph or cells, for a cache of any size; a question over cells takes few
// waves; what comes damaged, or not at all, is an error and nothing else; a question that is given up ends, and the next is answered.
func TestDF252Remote(t *testing.T) {
	oldTarget, oldSeal := segTargetBytes, segMinSealBytes
	segTargetBytes, segMinSealBytes = 1<<20, 1 // segments roll and are sealed at close: packs to offload
	t.Cleanup(func() { segTargetBytes, segMinSealBytes = oldTarget, oldSeal })
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	r := rand.New(rand.NewPCG(252, 9))
	rows := df249Model{}
	places := make([][]float32, 60)
	for i := range places {
		places[i] = df249Vec(r, 64, nil, 2)
	}
	vec := func() []float32 { return df249Vec(r, 64, [][]float32{places[r.IntN(len(places))]}, 1) }
	for i := range 12000 {
		rows[int64(i)] = vec()
	}
	id := df252Source(t, s, rows, "vector(float32,64)")
	cells := must2(s.AnnCreate(VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Layout: "cells"}, AnnRefreshOptions{})).ID
	graph := must2(s.AnnCreate(VectorIndexDef{Source: id, Field: IndexField{Path: "v"}}, AnnRefreshOptions{})).ID
	qs := make([][]float32, 7)
	for i := range qs {
		qs[i] = vec()
	}
	want := map[string][]string{}
	o := map[string]AnnQuery{cells: {Effort: 12}, graph: {Effort: 40}}
	for _, ann := range []string{cells, graph} {
		src := must2(s.RecordsOpen(id, 0))
		x := must2(s.AnnFor(ann, src.root))
		for _, q := range qs {
			a := must2(x.Search(t.Context(), src, AnnQuery{Vector: q, K: 10, Effort: o[ann].Effort}))
			want[ann] = append(want[ann], fmt.Sprint(a.Hits, a.Complete, a.Cells))
		}
		x.Close()
		src.Close()
	}
	mustOK(t, s.Close())
	l := df252Far(t, dir)
	l.rtt.Store(int64(8 * time.Millisecond))
	waves := map[string]float64{}
	for _, ann := range []string{cells, graph} {
		for _, arm := range []string{"planned", "one by one", "small caches"} {
			func() {
				cellRemotePlans = arm != "one by one"
				defer func(a, b int64) { cellRemotePlans, cellCacheBytes, annCacheBytes = true, a, b }(cellCacheBytes, annCacheBytes)
				if arm == "small caches" {
					cellCacheBytes, annCacheBytes = 1, 1
				}
				got, first, each := df252Ask(t, dir, l, ann, id, qs, o[ann])
				if !slices.Equal(got, want[ann]) {
					t.Fatalf("%s: other answers than the local store's:\n%v\n%v", arm, got, want[ann])
				}
				name := map[string]string{cells: "cells", graph: "graph"}[ann] + ", " + arm
				waves[name], waves[name+", first"] = each[1], first[1]
				t.Logf("%s: the first question %.0f requests in %.0f waves, %.0f KiB; others %.1f in %.1f, %.0f KiB", name, first[0], first[1], first[2]/1024, each[0], each[1], each[2]/1024)
			}()
		}
	}
	if waves["cells, planned"] > 4 || waves["cells, one by one"] < 2*waves["cells, planned"] || waves["graph, planned"] > .5*waves["graph, one by one"] || waves["graph, planned, first"] > .4*waves["graph, one by one, first"] {
		t.Errorf("waves: %v", waves)
	}
	// Damage, and a question that is given up.
	s = df167Open(t, dir)
	src := must2(s.RecordsOpen(id, 0))
	x := must2(s.AnnFor(cells, src.root))
	var far []uint32 // cells that do not lie side by side
	for c := 0; c < x.State().Cells; c += 9 {
		far = append(far, uint32(c))
	}
	l.take()
	must2(x.g.cellPages(t.Context(), far, &annIO{}))
	if n, w, _ := l.take(); w > 4 || len(far) < 15 {
		t.Errorf("%d pages in %d requests and %d waves", len(far), n, w)
	}
	mustOK(t, s.Close())
	s = df167Open(t, dir)
	src = must2(s.RecordsOpen(id, 0))
	x = must2(s.AnnFor(cells, src.root))
	l.bad.Store(true)
	if _, err := x.Search(t.Context(), src, AnnQuery{Vector: qs[0], K: 10, Effort: 12}); err == nil || !strings.Contains(err.Error(), "corrupt") && !strings.Contains(err.Error(), "sha256") && !strings.Contains(err.Error(), "digest") {
		t.Fatalf("damaged pages gave %v", err)
	}
	l.bad.Store(false)
	ctx, cancel := context.WithCancel(t.Context())
	stop := func() { cancel() }
	l.hook.Store(&stop)
	if _, err := x.Search(ctx, src, AnnQuery{Vector: qs[1], K: 10, Effort: 40}); !errors.Is(err, context.Canceled) {
		t.Fatalf("given up: %v", err)
	}
	l.hook.Store(nil)
	for i, q := range qs {
		if a := must2(x.Search(t.Context(), src, AnnQuery{Vector: q, K: 10, Effort: 12})); fmt.Sprint(a.Hits, a.Complete, a.Cells) != want[cells][i] {
			t.Fatalf("after damage and a question given up: %+v", a)
		}
	}
	x.Close()
	src.Close()
}

// Questions side by side, for the same cells and for others, while generations come and the cache holds little: each answers as it does alone, and a page that
// several want at once is read once.
func TestDF252CellsConcurrent(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(3, 52))
	rows := df249Model{}
	for i := range 4000 {
		rows[int64(i)] = df249Vec(r, 32, nil, 1)
	}
	id := df252Source(t, s, rows, "vector(float32,32)")
	ann := must2(s.AnnCreate(VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Layout: "cells"}, AnnRefreshOptions{})).ID
	src := must2(s.RecordsOpen(id, 0))
	defer src.Close()
	x := must2(s.AnnFor(ann, src.root))
	defer x.Close()
	ask := func(q []float32) (string, int) {
		a := must2(x.Search(t.Context(), src, AnnQuery{Vector: q, K: 10, Effort: 10}))
		return fmt.Sprint(a.Hits), a.Pages
	}
	qs := make([][]float32, 12)
	want := make([]string, len(qs))
	for i := range qs {
		qs[i] = df249Vec(r, 32, nil, 1)
		want[i], _ = ask(qs[i])
	}
	for _, room := range []int64{1, 200 << 10, 64 << 20} {
		df249Set(t, &cellCacheBytes, room)
		s.vols.pages.mu.Lock()
		s.vols.pages.m, s.vols.pages.bytes = nil, 0
		s.vols.pages.lru.Init()
		s.vols.pages.mu.Unlock()
		var wg sync.WaitGroup
		var read atomic.Int64
		start := make(chan struct{})
		for w := range 8 {
			wg.Go(func() {
				<-start
				for i := range 40 {
					j := (i + w%2*w) % len(qs) // half of them ask the same at the same time
					got, n := ask(qs[j])
					if read.Add(int64(n)); got != want[j] {
						t.Errorf("question %d: another answer", j)
						return
					}
				}
			})
		}
		close(start)
		for i := range 4 {
			df252Put(t, s, id, df249Model{int64(50000 + i): df249Vec(r, 32, nil, 1)}, nil)
			must2(s.AnnRefresh(ann, AnnRefreshOptions{}))
		}
		wg.Wait()
		c := &s.vols.pages
		total := int64(0)
		for at := c.lru.Front(); at != nil; at = at.Next() {
			total += at.Value.(*cellKept).page.size
		}
		if c.bytes != total || total > room || len(c.m) != c.lru.Len() {
			t.Fatalf("the cache has %d bytes, says %d, may have %d", total, c.bytes, room)
		}
		if room > 1<<20 && read.Load() > int64(x.State().Cells) {
			t.Errorf("%d pages read, of %d cells", read.Load(), x.State().Cells)
		}
	}
}

// Definitions that are none, an older build's view of one, indexes whose records were changed, and pages that are missing or damaged.
func TestDF252CellsRefusals(t *testing.T) {
	df252Small(t)
	df249Set(t, &segMinSealBytes, 1) // a closed store has packs, where damage is of one chunk
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	r := rand.New(rand.NewPCG(4, 52))
	rows := df249Model{}
	for i := range 400 {
		rows[int64(i)] = df249Vec(r, 40, nil, 1)
	}
	id := df252Source(t, s, rows, "vector(float32,40)")
	def := VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Metric: "ip", Layout: "cells", Cell: 40, Bits: 8}
	for name, f := range map[string]func(d *VectorIndexDef){
		"layout": func(d *VectorIndexDef) { d.Layout = "tree" }, "version": func(d *VectorIndexDef) { d.Version = 1 }, "degree": func(d *VectorIndexDef) { d.Degree = 32 },
		"effort": func(d *VectorIndexDef) { d.Effort = 100 }, "cell": func(d *VectorIndexDef) { d.Cell = 2 }, "copies": func(d *VectorIndexDef) { d.Copies = 17 }, "cells of a graph": func(d *VectorIndexDef) { d.Layout = "" },
	} {
		d := def
		if f(&d); name != "" {
			if _, err := s.AnnCreate(d, AnnRefreshOptions{}); !errors.Is(err, errAnn) {
				t.Errorf("%s: %v", name, err)
			}
		}
	}
	g := VectorIndexDef{Source: id, Field: IndexField{Path: "v"}} // the hash of a graph's definition is what it was
	gp := must2(s.annPlanOf(g, id, 0))
	if b, _ := json.Marshal(gp.def); gp.def.Version != 1 || strings.Contains(string(b), "layout") || strings.Contains(string(b), "cop") {
		t.Errorf("the definition of a graph: %s", b)
	}
	x := must2(s.AnnCreate(def, AnnRefreshOptions{}))
	df252Put(t, s, id, df249Model{1000: rows[3], 7: rows[9]}, []int64{5})
	x = must2(s.AnnRefresh(x.ID, AnnRefreshOptions{}))
	if x.State.Recent != 2 || x.State.Gone != 2 {
		t.Fatalf("%+v", x.State)
	}
	src := must2(s.RecordsOpen(id, 0))
	ask := func(ann string) (err error) {
		rd, err := s.AnnFor(ann, src.root)
		if err != nil {
			return err
		}
		defer rd.Close()
		_, err = rd.Search(t.Context(), src, AnnQuery{Vector: rows[1], K: 5, Scan: true})
		return err
	}
	mustOK(t, ask(x.ID))
	root := must2(s.RecordsRootAt(x.ID, 0))
	rd := must2(s.RecordsOpen(x.ID, 0))
	get := func(k string) []byte { b, _, _ := rd.Get(k); return b }
	at := 0 // a cell of several rows, none of them gone
	for p := (&cellPage{}); len(p.encode()) <= recInlineMax || slices.Contains(p.keys, df249Key(5)) || slices.Contains(p.keys, df249Key(7)); at++ {
		p = must2(cellPageOf(get(annPageKey(cellPageKey, at)), 40, 8))
	}
	at--
	page := func(f func(p *cellPage)) []byte {
		p := must2(cellPageOf(bytes.Clone(get(annPageKey(cellPageKey, at))), 40, 8))
		f(p)
		return p.encode()
	}
	point := get(cellRecentKey + df249Key(1000))
	where := get(annRowKey + df249Key(100))
	st := x.State
	state := func(f func(st *AnnState)) []byte { y := st; f(&y); b, _ := json.Marshal(&y); return b }
	flip := func(b []byte, at int) []byte { b = bytes.Clone(b); b[(at+len(b))%len(b)] ^= 1; return b }
	refused, seen := 0, 0
	for name, op := range map[string]RecordOp{
		"a cell less":             {Op: "delete", Key: annPageKey(cellPageKey, at)},
		"the last cell less":      {Op: "delete", Key: annPageKey(cellPageKey, st.Cells-1)},
		"a cell more":             {Op: "put", Key: annPageKey(cellPageKey, st.Cells), Value: page(func(p *cellPage) {})},
		"a cell short":            {Op: "put", Key: annPageKey(cellPageKey, at), Value: get(annPageKey(cellPageKey, at))[:60]},
		"a cell longer":           {Op: "put", Key: annPageKey(cellPageKey, at), Value: append(get(annPageKey(cellPageKey, at)), 0)},
		"a cell with other codes": {Op: "put", Key: annPageKey(cellPageKey, at), Value: flip(get(annPageKey(cellPageKey, at)), -1)},
		"a cell without a row": {Op: "put", Key: annPageKey(cellPageKey, at), Value: page(func(p *cellPage) {
			p.keys, p.pts = p.keys[1:], p.pts[1:]
		})},
		"a cell out of order": {Op: "put", Key: annPageKey(cellPageKey, at), Value: page(func(p *cellPage) { p.keys[0], p.keys[1] = p.keys[1], p.keys[0] })},
		"a cell with a row that is none": {Op: "put", Key: annPageKey(cellPageKey, at), Value: page(func(p *cellPage) {
			p.keys, p.pts = append(p.keys, df249Key(1<<40)), append(p.pts, p.pts[0])
		})},
		"no centres":              {Op: "delete", Key: annPageKey(cellCentreKey, 0)},
		"centres short":           {Op: "put", Key: annPageKey(cellCentreKey, 0), Value: get(annPageKey(cellCentreKey, 0))[:50]},
		"a centre elsewhere":      {Op: "put", Key: annPageKey(cellCentreKey, 0), Value: flip(get(annPageKey(cellCentreKey, 0)), 4)},
		"a recent row less":       {Op: "delete", Key: cellRecentKey + df249Key(1000)},
		"a recent row short":      {Op: "put", Key: cellRecentKey + df249Key(1000), Value: point[:20]},
		"a recent row elsewhere":  {Op: "put", Key: cellRecentKey + df249Key(1000), Value: flip(point, -1)},
		"a row gone for nothing":  {Op: "put", Key: cellGoneKey + df249Key(100), Value: []byte{1, 2}},
		"a row that is not gone":  {Op: "delete", Key: cellGoneKey + df249Key(5)},
		"gone from no cell":       {Op: "put", Key: cellGoneKey + df249Key(5), Value: []byte{1, 200, 200, 3}},
		"a row in other cells":    {Op: "put", Key: annRowKey + df249Key(100), Value: cellPutWhere([]uint32{uint32(st.Cells) - 1}, 7)},
		"a row with another code": {Op: "put", Key: annRowKey + df249Key(100), Value: flip(where, -1)},
		"a row without its cells": {Op: "delete", Key: annRowKey + df249Key(100)},
		"the state, cells":        {Op: "put", Key: annKeyState, Value: state(func(s *AnnState) { s.Cells++ })},
		"the state, rows":         {Op: "put", Key: annKeyState, Value: state(func(s *AnnState) { s.Rows++ })},
		"the state, entries":      {Op: "put", Key: annKeyState, Value: state(func(s *AnnState) { s.Entered-- })},
		"the state, recent":       {Op: "put", Key: annKeyState, Value: state(func(s *AnnState) { s.Recent = -1 })},
		"the state, vertices":     {Op: "put", Key: annKeyState, Value: state(func(s *AnnState) { s.Vertices = 3 })},
		"the state, bits":         {Op: "put", Key: annKeyState, Value: state(func(s *AnnState) { s.Bits = 7 })},
	} {
		f := must2(s.RecordsFork(x.ID, 0, ""))
		_, err := s.RecordsCommit(f.ID, &RecordBatch{Ops: []RecordOp{op}, Note: root.Note, Expect: f.Gen, index: true})
		mustOK(t, err)
		c, err := s.AnnVerify(f.ID, 0)
		switch {
		case err != nil && errors.Is(err, errAnnCorrupt):
			if refused++; !errors.Is(ask(f.ID), errAnnCorrupt) {
				t.Errorf("%s: a check refuses it (%v), a question does not", name, err)
			}
		case err != nil || len(c.Problems) == 0:
			t.Errorf("%s: %v, nothing found", name, err)
		default:
			seen++
		}
		mustOK(t, s.RecordsDelete(f.ID))
	}
	t.Logf("%d refused at once, %d found by the check", refused, seen)
	// An older build knows version 1 alone: such a definition is refused before its state is looked at.
	old := def
	old.Version, old.Layout = 2, ""
	if _, err := old.plan(); !errors.Is(err, errAnn) {
		t.Errorf("version 2 without cells: %v", err)
	}
	if _, err := cellPageOf(page(func(p *cellPage) { p.keys[0], p.keys[1] = p.keys[1], p.keys[0] }), 40, 8); !errors.Is(err, errAnnCorrupt) {
		t.Errorf("a page out of order: %v", err)
	}
	// A page that is missing, or damaged where it lies.
	c, _ := recDecode(df252Row(rd.view.get(annPageKey(cellPageKey, at))))
	rd.Close()
	if !c.chunked() {
		t.Fatal("no page is a chunk")
	}
	src.Close()
	mustOK(t, s.Close())
	n := df252Spoil(t, dir, c.chunks[0].sum)
	s = must2(OpenStore(dir))
	defer s.Close()
	src = must2(s.RecordsOpen(id, 0))
	defer src.Close()
	if err := ask(x.ID); err == nil || n == 0 || !strings.Contains(err.Error(), fmt.Sprintf("%x", c.chunks[0].sum)) {
		t.Errorf("a damaged page (%d places): %v", n, err)
	} else {
		t.Log(err)
	}
	y := must2(s.AnnRefresh(x.ID, AnnRefreshOptions{Rebuild: true})) // the rows are as they were: the index is made again
	if y.How != "rebuilt" {
		t.Errorf("%+v", y)
	}
}

func df252Row[T any](v T, _ bool, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// df252Spoil changes the bytes of a chunk wherever they lie in the files of a store that is closed.
func df252Spoil(t *testing.T, dir string, sum [32]byte) (n int) {
	s := must2(OpenStore(dir))
	b := must2(s.casRead(sum))
	mustOK(t, s.Close())
	some := b[len(b)/2 : len(b)/2+64]
	mustOK(t, filepathWalk(dir, func(p string, data []byte) {
		if at := bytes.Index(data, some); at >= 0 {
			data[at] ^= 0x10
			mustOK(t, os.Chmod(p, 0o600))
			mustOK(t, os.WriteFile(p, data, 0o600))
			n++
		}
	}))
	return n
}

func filepathWalk(dir string, fn func(p string, data []byte)) error {
	l, err := os.ReadDir(dir)
	for _, e := range l {
		p := dir + "/" + e.Name()
		if e.IsDir() {
			err = errors.Join(err, filepathWalk(p, fn))
		} else if e.Type().IsRegular() {
			b, e := os.ReadFile(p)
			fn(p, b)
			err = errors.Join(err, e)
		}
	}
	return err
}

// The operations of section 16zz13 over an index of cells: made and measured, asked by recall, with expressions of any width, compared, refreshed,
// looked at; the walk of section 16zz12 passes it over and says why.
func TestDF252Vectors(t *testing.T) {
	df249Set(t, &vtOnly, "cells") // of so few rows mode auto would compare all codes (DF255)
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(13, 52))
	schema := `{"fields":[{"name":"id","type":"int64"},{"name":"tag","type":"text","nullable":true},{"name":"v","type":"vector(float32,16)","nullable":true}],"key":["id"]}`
	id := must2(s.TypedCreate(df244Schema(t, schema), "")).ID
	rows := df249Model{}
	places := make([][]float32, 30)
	for i := range places {
		places[i] = df249Vec(r, 16, nil, 3)
	}
	for i := range 9000 {
		rows[int64(i)] = df249Vec(r, 16, [][]float32{places[r.IntN(30)]}, 1)
	}
	df252Put(t, s, id, rows, nil)
	op := func(op string, q url.Values, body, to any) {
		t.Helper()
		b, _ := json.Marshal(body)
		got, err := s.vectorsOp(t.Context(), nil, op, q.Encode(), b)
		mustOK(t, err)
		b, err = json.Marshal(got)
		mustOK(t, err)
		mustOK(t, json.Unmarshal(b, to))
	}
	var x VectorIndexStatus
	op("POST vectors/index-build", url.Values{"id": {id}}, map[string]any{"field": "v", "layout": "cells"}, &x)
	if !x.Measured || !x.Head || x.Def.Layout != "cells" || x.Def.Version != 2 || x.Recall[len(x.Recall)-1].Recall < .99 {
		t.Fatalf("%+v", x)
	}
	t.Logf("measured %+v", x.Recall)
	at := RecordsAt{ID: id}
	asks := []json.RawMessage{df251JSON(rows[5]), df251JSON(df249Vec(r, 16, [][]float32{places[3]}, 1))}
	for _, c := range []struct {
		where string
		mode  string
		how   string
	}{{"", "approx", "approx"}, {"", "auto", "approx"}, {`{"field":"id","op":"lt","value":40}`, "auto", "exact"}, {`{"field":"id","op":"lt","value":7000}`, "approx", "approx"}, {`{"field":"id","op":"ge","value":9000}`, "approx", "exact"}} {
		q := VectorQuery{Version: vqVersion, From: at, Field: "v", K: 10, Mode: c.mode, Vectors: asks, Recall: .9}
		if c.where != "" {
			mustOK(t, json.Unmarshal([]byte(c.where), &q.Where))
		}
		a := must2(s.VectorsQuery(t.Context(), &q))
		q.Mode, q.Recall = "exact", 0
		e := must2(s.VectorsQuery(t.Context(), &q))
		same, of := 0, 0
		for i := range e.Hits {
			of += len(e.Hits[i])
			for _, h := range a.Hits[i] {
				same += b2i(slices.ContainsFunc(e.Hits[i], func(x VectorHit) bool { return string(x.Key) == string(h.Key) && x.Distance == h.Distance }))
			}
		}
		if a.Stats.Mode != c.how || float64(same) < .8*float64(of) || c.how == "exact" && same != of {
			t.Errorf("%s %s: %d of %d rows, %+v", c.where, c.mode, same, of, a.Stats)
		}
	}
	// Section 16zz12 has nothing to walk over, and measures all.
	near := &RecordsNearest{Version: nearVersion, From: at, Near: "v", Vector: asks[0], Metric: "l2sq", K: 5, Approximate: true}
	mustOK(t, json.Unmarshal([]byte(`{"field":"id","op":"lt","value":8000}`), &near.Where))
	if n, err := s.RecordsNearest(t.Context(), near); err != nil || !n.Complete || !strings.Contains(fmt.Sprintf("%+v", *n), "no links") {
		t.Errorf("records nearest: %+v %v", n, err)
	}
	df252Put(t, s, id, df249Model{20000: rows[5]}, []int64{5})
	var l []VectorIndexStatus
	if op("GET vectors/index-status", url.Values{"id": {id}}, nil, &l); len(l) != 1 || l[0].Head {
		t.Fatalf("%+v", l)
	}
	if op("POST vectors/index-refresh", url.Values{"id": {x.ID}}, nil, &x); !x.Head || x.Tail != 1 || x.Dead != 1 || !x.Measured {
		t.Fatalf("%+v", x)
	}
	a := must2(s.VectorsQuery(t.Context(), &VectorQuery{Version: vqVersion, From: at, Field: "v", K: 1, Mode: "approx", Vectors: asks[:1], Against: 2}))
	if string(a.Hits[0][0].Key) != "[20000]" || a.Hits[0][0].Distance != 0 || len(a.Moved[0].Came) != 1 {
		t.Fatalf("%+v", a)
	}
	var c AnnCheck
	if op("GET vectors/index-check", url.Values{"id": {x.ID}}, nil, &c); len(c.Problems) > 0 || c.Compared != 9000 {
		t.Fatalf("%+v", c)
	}
	var gone map[string]string
	op("POST vectors/index-drop", url.Values{"id": {x.ID}}, nil, &gone)
	if op("GET vectors/index-status", url.Values{"id": {id}}, nil, &l); len(l) != 0 {
		t.Fatalf("%+v", l)
	}
}

// What is read as a page of a cell is its one form.
func FuzzDF252Page(f *testing.F) {
	r := rand.New(rand.NewPCG(1, 52))
	p := must2(VectorIndexDef{Source: "00000000-0000-7000-8000-000000000000", Format: "typed", Schema: hex.EncodeToString(make([]byte, 32)), Dim: 3, Layout: "cells",
		Field: IndexField{ID: 2, Path: "v", Type: "vector(float32,3)"}}.plan())
	for _, bits := range []int{8, 16} {
		c := &cellPage{}
		for i := range 5 {
			q := p.code(df249Vec(r, 3, nil, 1))
			if bits == 8 {
				q = q.narrow()
			}
			c.keys, c.pts = append(c.keys, fmt.Sprintf("row%d", i*i)), append(c.pts, q)
		}
		slices.Sort(c.keys)
		f.Add(c.encode(), bits == 8)
	}
	f.Add([]byte{0}, true)
	f.Fuzz(func(t *testing.T, b []byte, narrow bool) {
		bits := 16 - 8*b2i(narrow)
		c, err := cellPageOf(bytes.Clone(b), 3, bits)
		if err != nil {
			if !errors.Is(err, errAnnCorrupt) {
				t.Fatal(err)
			}
			return
		}
		again := must2(cellPageOf(c.encode(), 3, bits))
		if !slices.Equal(c.keys, again.keys) || !slices.IsSorted(c.keys) {
			t.Fatal("other keys")
		}
		for i := range c.pts {
			if !c.pts[i].same(&again.pts[i]) || c.pts[i].norm != c.pts[i].norm || math.IsInf(c.pts[i].norm, 0) && c.pts[i].hi < math.MaxFloat32 {
				t.Fatal("another code")
			}
		}
	})
}

// A question waits for the page that another one reads, takes it from there, and reads it itself when the other failed; it does not wait when it is given up.
func TestDF252CellsShared(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(5, 52))
	rows := df249Model{}
	for i := range 2000 {
		rows[int64(i)] = df249Vec(r, 32, nil, 1)
	}
	id := df252Source(t, s, rows, "vector(float32,32)")
	ann := must2(s.AnnCreate(VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Layout: "cells"}, AnnRefreshOptions{})).ID
	src := must2(s.RecordsOpen(id, 0))
	defer src.Close()
	x := must2(s.AnnFor(ann, src.root))
	defer x.Close()
	q := df249Vec(r, 32, nil, 1)
	p := x.g.p.code(q)
	if x.g.st.Bits == 8 {
		p = p.narrow()
	}
	ref := &x.g.cells.refs[x.g.cells.near(&p, 1)[0].c]
	key := cellCacheKey{ref.sum(), 32, x.g.st.Bits}
	full := must2(cellPageOf(must2(s.recValue(ref)), 32, x.g.st.Bits))
	want := ""
	for i, page := range []*cellPage{nil, full, nil} {
		s.vols.pages = cellCache{}
		e, mine := s.vols.pages.claim(key)
		if !mine {
			t.Fatal("a page that nobody read is there")
		}
		ctx, cancel := context.WithCancel(t.Context())
		type got struct {
			a   *AnnAnswer
			err error
		}
		done := make(chan got)
		go func() {
			a, err := x.Search(ctx, src, AnnQuery{Vector: q, K: 10, Effort: 6})
			done <- got{a, err}
		}()
		select {
		case g := <-done:
			t.Fatalf("it did not wait: %+v", g)
		case <-time.After(50 * time.Millisecond):
		}
		if i == 2 {
			cancel()
			if g := <-done; !errors.Is(g.err, context.Canceled) {
				t.Fatalf("given up while it waits: %v", g.err)
			}
			s.vols.pages.settle(e, nil)
			continue
		}
		s.vols.pages.settle(e, page)
		g := <-done
		cancel()
		mustOK(t, g.err)
		if g.a.Pages != 6-i {
			t.Errorf("%d pages read, %d by another", g.a.Pages, i)
		}
		if h := fmt.Sprint(g.a.Hits); i == 0 {
			want = h
		} else if h != want {
			t.Error("another answer")
		}
	}
	if len(s.vols.pages.m) != s.vols.pages.lru.Len() {
		t.Error("the cache lost count")
	}
}
