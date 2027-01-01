package main

// Vector indexes that are built in parts and kept up by repair and packing (section 16zz16). The model of the rows, the truth and the check of answers are DF249's.

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"errors"
	"maps"
	"math/rand/v2"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// df254Wants says whether the newest generation of an index is due for more than a refresh that changes nothing would do.
func df254Wants(s *Store, id string) bool {
	r := must2(s.AnnOpen(id, 0))
	defer r.Close()
	up := must2(annUpkeepOf(r.rd, &r.g.st))
	build, link, repair, pack := r.g.wants(up, r.g.st.Vertices, 1, false)
	return build || link || repair || pack
}

// df254Small makes parts, runs, pages and steps small.
func df254Small(t *testing.T, part int64) {
	df249Set(t, &annPartBytes, part)
	df249Set(t, &annFlat, 100)
	df249Set(t, &annRunBytes, 4<<10)
	df249Set(t, &annSampleRows, 300)
	df249Set(t, &annPageLinks, 7)
	df249Set(t, &annPageBytes, 700)
}

// df254Pages is an index without its definition and state, which name the source.
func df254Pages(s *Store, id string) map[string]string {
	rd := must2(s.RecordsOpen(id, 0))
	defer rd.Close()
	out := map[string]string{}
	must2(rd.Scan(RecordsScan{From: "\x00t", Values: true}, func(r Record) error { out[r.Key] = string(r.Value); return nil }))
	return out
}

func df254Recall(t *testing.T, s *Store, ann, id string, m df249Model, metric string, effort int, ask func(i int) []float32) float64 {
	t.Helper()
	src := must2(s.RecordsOpen(id, 0))
	defer src.Close()
	ix := must2(s.AnnFor(ann, src.root))
	defer ix.Close()
	found, of := 0, 0
	for i := range 100 {
		q := ask(i)
		d, at := df249Truth(m, metric, q, nil)
		a := must2(ix.Search(t.Context(), src, AnnQuery{Vector: q, K: 10, Effort: effort}))
		for _, h := range a.Hits {
			if at[h.Key] != h.Distance {
				t.Fatalf("row %q at %v, truly %v", h.Key, h.Distance, at[h.Key])
			}
			found += b2i(h.Distance <= d[9])
		}
		of += 10
	}
	return float64(found) / float64(of)
}

func df254Sound(t *testing.T, s *Store, ann string, gen uint64) *AnnCheck {
	t.Helper()
	c := must2(s.AnnVerify(ann, gen))
	if len(c.Problems) > 0 {
		t.Fatalf("generation %d: %v", gen, c.Problems[:min(5, len(c.Problems))])
	}
	return c
}

// Rows of every kind and metric, built in parts: sound, found nearly as with one graph, and the same pages on one core, after cuts at any step, and by steps of a call each.
func TestDF254AnnParts(t *testing.T) {
	df254Small(t, 400*400)
	df249Set(t, &annStepOps, annStepOps)
	r := rand.New(rand.NewPCG(254, 1))
	var centers [][]float32
	for range 40 {
		centers = append(centers, df249Vec(r, 20, nil, 50))
	}
	few := [][]float32{df249Vec(r, 20, nil, 1), df249Vec(r, 20, nil, 1), df249Vec(r, 20, nil, 1)}
	free := func(int) []float32 { return df249Vec(r, 20, nil, 1) }
	for i, c := range []struct {
		name, metric string
		bits         int
		row, ask     func(i int) []float32
	}{
		{"free", "l2sq", 0, free, free},
		{"islands", "l2sq", 0, func(i int) []float32 { return df249Vec(r, 20, centers[:1+i/50%40], 1) }, func(i int) []float32 { return df249Vec(r, 20, centers[:1+i%40], 1) }},
		{"copies", "cosine", 8, func(i int) []float32 {
			if i%2 == 0 {
				return few[i/2%3]
			}
			return free(i)
		}, free},
		{"products", "ip", 16, func(i int) []float32 { return df249Vec(r, 20, nil, 1+float64(i%5)) }, free},
		{"equal", "l2sq", 0, func(int) []float32 { return few[0] }, free},
	} {
		s := newTestStore(t)
		rows := df249Model{}
		for i := range 2000 {
			rows[int64(i*7%2000)] = c.row(i)
			if i%97 == 0 {
				rows[int64(i*7%2000)] = nil
			}
		}
		id := df249Create(t, s, rows)
		def := VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Dim: 20, Metric: c.metric, Bits: c.bits, Degree: 12, Effort: 50}
		x := must2(s.AnnCreate(def, AnnRefreshOptions{}))
		if x.How != "built" || x.State.Rows != 1979 || x.State.Linked != 1979 || x.Stage != nil || x.Steps < 6 {
			t.Fatalf("%s: %+v", c.name, x)
		}
		v := df254Sound(t, s, x.ID, 0)
		want := df254Pages(s, x.ID)
		for k := range want {
			if strings.HasPrefix(k, annStaged) {
				t.Fatalf("%s: %x stays", c.name, k)
			}
		}
		if g := must2(s.RecordsGenerations(x.ID)); len(g) != 1 {
			t.Fatalf("%s: generations %v", c.name, g)
		}
		recall := df254Recall(t, s, x.ID, id, rows, c.metric, 64, c.ask)
		part := annPartBytes
		annPartBytes = 1 << 30
		one := must2(s.AnnCreate(def, AnnRefreshOptions{}))
		annPartBytes = part
		w := df254Sound(t, s, one.ID, 0)
		whole := df254Recall(t, s, one.ID, id, rows, c.metric, 64, c.ask)
		t.Logf("%s: %d steps, links %d and %d, twins %d, recall %.3f, in one piece %.3f", c.name, x.Steps, v.Links, w.Links, v.Twins, recall, whole)
		if c.name == "products" && recall < .88 { // .83 without the links that another part found for a border
			t.Errorf("%s: recall %.3f", c.name, recall)
		}
		if recall < whole-.06 || v.Twins != w.Twins || one.Steps != 2 {
			t.Errorf("%s: recall %.3f, in one piece %.3f; twins %d, %d", c.name, recall, whole, v.Twins, w.Twins)
		}
		if i > 1 {
			continue
		}
		// By a call for each step, on one core.
		old := runtime.GOMAXPROCS(1)
		y, err := s.AnnCreate(def, AnnRefreshOptions{Steps: 1})
		calls := 0
		for ; errors.Is(err, errAnnPaused); calls++ {
			if y.Stage == nil || y.Stage.Parts < 4 || y.Steps > 3 {
				t.Fatalf("%s: paused at %+v", c.name, y)
			}
			if _, err := s.AnnOpen(y.ID, 0); !errors.Is(err, errAnnStale) {
				t.Fatalf("a partial index opens: %v", err)
			}
			y, err = s.AnnRefresh(y.ID, AnnRefreshOptions{Steps: 1})
		}
		runtime.GOMAXPROCS(old)
		mustOK(t, err)
		if calls < x.Steps-3 || !maps.Equal(want, df254Pages(s, y.ID)) {
			t.Fatalf("%s: another index after %d calls, of %d steps", c.name, calls, x.Steps)
		}
		if i > 0 {
			continue
		}
		// Cut after every step, also those within one (they are smaller here), and the store opened again.
		all := annStepOps
		for _, ops := range []int{all, 150} {
			if annStepOps = ops; ops < all { // and a step of rows ends before the source does
				df249Set(t, &annStageRows, 300)
				df249Set(t, &annStepBytes, 32<<10)
			}
			ann, cuts := "", 0
			for done := false; !done; {
				func() {
					defer func() {
						if x := recover(); x != nil && x != "cut" {
							panic(x)
						}
						testHook = nil
					}()
					n := 0
					testHook = func(p string) {
						if p == hookIndexStep {
							if n++; n == 2+cuts%3 {
								cuts++
								panic("cut")
							}
						}
					}
					if ann == "" {
						ann = newUUIDv7()
						s.annCreateAs(ann, def, AnnRefreshOptions{})
					} else {
						must2(s.AnnRefresh(ann, AnnRefreshOptions{}))
					}
					done = true
				}()
				if cuts > 900 {
					t.Fatal("it does not get on")
				}
				if cuts%8 == 0 && !done { // publishing is done over after a cut: let it
					testHook = nil
					r := must2(s.RecordsOpen(ann, 0))
					base, _, _, m, err := s.annBase(r)
					mustOK(t, err)
					base.Close()
					r.Close()
					if m != nil && m.Phase == "publish" {
						must2(s.AnnRefresh(ann, AnnRefreshOptions{}))
						done = true
					}
				}
			}
			if cuts < 5 || !maps.Equal(want, df254Pages(s, ann)) {
				t.Fatalf("another index after %d cuts", cuts)
			}
			if g := must2(s.RecordsGenerations(ann)); len(g) != 1 {
				t.Fatalf("generations %v", g)
			}
		}
		annStepOps, annStageRows, annStepBytes = all, 1<<13, 64<<20
	}
}

// While an index is built anew by steps, it answers, follows its source by refreshes and transactions, and readers of old generations keep theirs; in the end it
// answers for the newest generation, as one built at once does. A build goes on in another store; given up, nothing is left of it.
func TestDF254AnnStage(t *testing.T) {
	df254Small(t, 500*400)
	df249Set(t, &annTail, func(n int) int { return 60 })
	s := b4OpenMaint(t, t.TempDir())
	r := rand.New(rand.NewPCG(254, 2))
	ask := func() []float32 { return df249Vec(r, 16, nil, 1) }
	rows := df249Model{}
	for i := range 1500 {
		rows[int64(i)] = ask()
	}
	id := df249Create(t, s, rows)
	x := must2(s.AnnCreate(VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Dim: 16, Degree: 10, Effort: 40}, AnnRefreshOptions{}))
	must2(s.AnnSetReport(x.ID, []byte("kept")))
	first, firstRows := must2(s.RecordsOpen(id, 0)), maps.Clone(rows)
	change := func(n int) (some df249Model, del []int64) {
		some = df249Model{}
		for range n {
			some[int64(r.IntN(2500))] = ask()
		}
		for _, k := range slices.Sorted(maps.Keys(rows)) {
			if some[k] == nil && len(del) < n/3 && r.IntN(100) == 0 {
				del = append(del, k)
			}
		}
		maps.Copy(rows, some)
		for _, k := range del {
			delete(rows, k)
		}
		return some, del
	}
	y, err := s.AnnRefresh(x.ID, AnnRefreshOptions{Rebuild: true, Steps: 1})
	phases := map[string]bool{}
	txns, linked := 0, 0
	var live []string
	for n := 0; errors.Is(err, errAnnPaused); n++ {
		phases[y.Stage.Phase] = true
		if y.Stage.Source != 2 {
			t.Fatalf("it builds for %d", y.Stage.Source)
		}
		live = append(live, y.How)
		some, del := change(12)
		if n%3 == 1 {
			b := &TypedBatch{}
			sc := df244Schema(t, df249Schema)
			for k, v := range some {
				b.Ops = append(b.Ops, df249Op(sc, k, "txn", v))
			}
			for _, k := range del {
				b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: []TypedValue{TypedInt(k)}})
			}
			must2(s.Transact(t.Context(), TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: id, Typed: b, Indexes: []string{x.ID}}}}))
			txns++
		} else {
			df249Put(t, s, id, some, del)
		}
		if n == 4 {
			must2(s.RecordsRetain(id, 3)) // the generation it is built for: rows are in their parts
		}
		y, err = s.AnnRefresh(x.ID, AnnRefreshOptions{Steps: 1})
		if y != nil && y.Linked > 0 {
			linked++
		}
		if n%4 == 0 || err == nil {
			df249Check(t, s, x.ID, id, 0, rows, r, "l2sq", ask)
			if a, _, err := s.AnnNearest(t.Context(), x.ID, first, AnnQuery{Vector: firstRows[3], K: 1}, false); err != nil || a.Hits[0].Distance != 0 {
				t.Fatalf("the first generation: %v", err)
			}
		}
	}
	mustOK(t, err)
	if y.How != "rebuilt" || !y.Resumed || txns < 3 || linked < 2 || len(phases) < 5 || y.State.Built != 1500 || y.State.Gen != must2(s.RecordsRootAt(id, 0)).Gen {
		t.Fatalf("%+v; phases %v, %d transactions, %d times linked", y, phases, txns, linked)
	}
	rd := must2(s.AnnOpen(x.ID, 0))
	if b := must2(rd.Report()); string(b) != "kept" {
		t.Fatalf("report %q", b)
	}
	rd.Close()
	first.Close()
	// A build goes on in another store, which has no generation of the source but the newest; before rows are in their parts it has to begin anew.
	for _, steps := range []int{1, 4} {
		y, err = s.AnnRefresh(x.ID, AnnRefreshOptions{Rebuild: true, Steps: steps})
		if !errors.Is(err, errAnnPaused) {
			t.Fatalf("%v %+v", err, y)
		}
		some, del := change(25)
		df249Put(t, s, id, some, del)
		must2(s.RecordsRetain(id, 1))
		o := newTestStore(t)
		for _, c := range []string{id, x.ID} {
			var f bytes.Buffer
			must2(s.RecordsExport(&f, c, 0, 0))
			must2(o.RecordsImport(&f, false))
		}
		z := must2(o.AnnRefresh(x.ID, AnnRefreshOptions{}))
		if z.How != "rebuilt" || z.Resumed != (steps == 4) || z.Stage != nil {
			t.Fatalf("after %d steps: %+v", steps, z)
		}
		df249Check(t, o, x.ID, id, 0, rows, r, "l2sq", ask)
		if steps == 1 {
			if !must2(s.AnnAbandon(x.ID)) || must2(s.AnnAbandon(x.ID)) {
				t.Fatal("given up not once")
			}
			for k := range df254Pages(s, x.ID) {
				if k == annKeyStage || strings.HasPrefix(k, annStaged) {
					t.Fatalf("%x stays", k)
				}
			}
			if z := must2(s.AnnRefresh(x.ID, AnnRefreshOptions{})); z.How != "refreshed" {
				t.Fatalf("after giving up: %+v", z)
			}
		}
	}
	// More die beside the build than an index bears: it is not packed, for its generations have what is staged.
	del := slices.Sorted(maps.Keys(rows))[:len(rows)*2/5]
	for _, k := range del {
		delete(rows, k)
	}
	df249Put(t, s, id, nil, del)
	if y, err = s.AnnRefresh(x.ID, AnnRefreshOptions{Steps: 1}); !errors.Is(err, errAnnPaused) || !y.Resumed || y.Packed || y.State.Dead < len(del) {
		t.Fatalf("%v %+v", err, y)
	}
	z := must2(s.AnnRefresh(x.ID, AnnRefreshOptions{}))
	if z.How != "rebuilt" || !z.Resumed || z.State.Dead*annDeadShare > z.State.Vertices {
		t.Fatalf("%+v", z)
	}
	df249GC(t, s)
	df249Check(t, s, x.ID, id, 0, rows, r, "l2sq", ask)
	for _, g := range must2(s.RecordsGenerations(x.ID)) {
		rd := must2(s.RecordsOpen(x.ID, g))
		if _, ready, _ := annNoteParse(rd.root.Note); !ready {
			t.Errorf("generation %d is partial", g)
		}
		rd.Close()
	}
}

// Staged pages that are not what the steps left are not taken: the build is given up, which the error says, the index answers on, and the next refresh builds.
func TestDF254AnnStageRefusals(t *testing.T) {
	df254Small(t, 500*400)
	r := rand.New(rand.NewPCG(254, 3))
	rows := df249Model{}
	for i := range 1500 {
		rows[int64(i)] = df249Vec(r, 16, nil, 1)
	}
	s := newTestStore(t)
	id := df249Create(t, s, rows)
	x := must2(s.AnnCreate(VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Dim: 16, Degree: 10, Effort: 40}, AnnRefreshOptions{}))
	tried := 0
	run := func(fn func(r *annRun)) func(b []byte) []byte {
		return func(b []byte) []byte {
			r := must2(annRunOf(b, 16, 1000, 1000))
			fn(r)
			return r.encode()
		}
	}
	for _, c := range []struct {
		phase, key string
		how        func(b []byte) []byte // nil: it is gone
	}{
		{"place", "r", func(b []byte) []byte { return b[:len(b)-1] }},
		{"place", "r", nil},
		{"place", "r", func(b []byte) []byte { b[1] = 120; return b }}, // another entry
		{"place", "r", run(func(r *annRun) { // a row less
			n := len(r.keys) - 1
			r.keys, r.pts, r.entry, r.border, r.d = r.keys[:n], r.pts[:n], r.entry[:n], r.border[:n], r.d[:n]
		})},
		{"place", "r", run(func(r *annRun) { r.entry[3] = 37 })}, // of the last part
		{"place", "r", run(func(r *annRun) { r.keys[3] = r.keys[2] })},
		{"graph", "\x02", nil},
		{"graph", "x", func(b []byte) []byte { b[1] = 0; return b }},
		{"graph", "n", func(b []byte) []byte { return b[:1] }},
		{"merge", "l", nil},
		{"merge", "l", func(b []byte) []byte { b[len(b)-1] = 0xff; return b }},
		{"merge", annPartKey("l", 0, 1), nil}, // what another part says of the first one's border
		{"join", "\x03", func(b []byte) []byte { return append(b, 0) }},
		{"publish", "k", nil},
		{"publish", "k", func(b []byte) []byte { // a key less
			n, k := binary.Uvarint(b)
			out, r := binary.AppendUvarint(nil, n-1), ftReader{b: b[k:]}
			for range n - 1 {
				r.take(int(r.uint(recMaxKey)))
				r.uint(1 << 32)
			}
			return append(out, b[k:len(b)-len(r.b)]...)
		}},
		{"publish", "k", func(b []byte) []byte { b[len(b)-1]++; return b[:len(b)-1] }},
		{"publish", "\x05", func(b []byte) []byte { b[0]++; return b }},
		{"place", "", func(b []byte) []byte { return bytes.Replace(b, []byte(`"rows":1500`), []byte(`"rows":1400`), 1) }},
	} {
		y, err := s.AnnRefresh(x.ID, AnnRefreshOptions{Rebuild: true, Steps: 1})
		for errors.Is(err, errAnnPaused) && y.Stage.Phase != c.phase {
			y, err = s.AnnRefresh(x.ID, AnnRefreshOptions{Steps: 1})
		}
		if !errors.Is(err, errAnnPaused) {
			t.Fatalf("%s: %v", c.phase, err)
		}
		rd := must2(s.RecordsOpen(x.ID, 0))
		key := annKeyStage
		if c.key != "" {
			key = ""
			must2(rd.Scan(RecordsScan{From: annStaged + c.key}, func(r Record) error { key = cmp.Or(key, r.Key); return nil }))
			if !strings.HasPrefix(key, annStaged+c.key) {
				t.Fatalf("nothing staged under %q: %q", c.key, key)
			}
		}
		b, _, err := rd.Get(key)
		mustOK(t, err)
		op := RecordOp{Op: "delete", Key: key}
		if c.how != nil {
			op = RecordOp{Op: "put", Key: key, Value: c.how(slices.Clone(b))}
			if bytes.Equal(op.Value, b) {
				t.Fatalf("%s %q is as it was", c.phase, c.key)
			}
		}
		must2(s.RecordsCommit(x.ID, &RecordBatch{Ops: []RecordOp{op}, Note: rd.root.Note, index: true}))
		rd.Close()
		if _, err = s.AnnRefresh(x.ID, AnnRefreshOptions{}); !errors.Is(err, errAnnCorrupt) {
			t.Fatalf("%s: %q altered: %v", c.phase, c.key, err)
		}
		df254Sound(t, s, x.ID, 0)
		if y = must2(s.AnnRefresh(x.ID, AnnRefreshOptions{})); y.How != "current" {
			t.Fatalf("%s: %q altered, then %+v", c.phase, c.key, y)
		}
		tried++
	}
	// The plan of another definition or version is none.
	y, err := s.AnnRefresh(x.ID, AnnRefreshOptions{Rebuild: true, Steps: 3})
	if !errors.Is(err, errAnnPaused) {
		t.Fatal(err)
	}
	rd := must2(s.RecordsOpen(x.ID, 0))
	b, _, _ := rd.Get(annKeyStage)
	must2(s.RecordsCommit(x.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: annKeyStage, Value: bytes.Replace(b, []byte(`"version":1`), []byte(`"version":2`), 1)}}, Note: rd.root.Note, index: true}))
	rd.Close()
	if y = must2(s.AnnRefresh(x.ID, AnnRefreshOptions{Rebuild: true})); y.Resumed || y.How != "rebuilt" {
		t.Fatalf("%+v", y)
	}
	df254Sound(t, s, x.ID, 0)
	for k := range df254Pages(s, x.ID) {
		if strings.HasPrefix(k, annStaged) {
			t.Fatalf("%x stays", k)
		}
	}
	// One that began with other contents under the name and number of its source's generation is not gone on with.
	if _, err = s.AnnRefresh(x.ID, AnnRefreshOptions{Rebuild: true, Steps: 1}); !errors.Is(err, errAnnPaused) {
		t.Fatal(err)
	}
	rd = must2(s.RecordsOpen(x.ID, 0))
	b, _, _ = rd.Get(annKeyStage)
	at := bytes.Index(b, []byte(`"contents":"`)) + 12
	b[at] = "1234567890abcdef0"[bytes.IndexByte([]byte("0123456789abcdef"), b[at])]
	must2(s.RecordsCommit(x.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: annKeyStage, Value: b}}, Note: rd.root.Note, index: true}))
	rd.Close()
	if y = must2(s.AnnRefresh(x.ID, AnnRefreshOptions{})); y.Resumed || y.How != "rebuilt" {
		t.Fatalf("other contents: %+v", y)
	}
	df254Sound(t, s, x.ID, 0)
	// A row that is no vector stops a build before anything is staged.
	df249Put(t, s, id, df249Model{4242: make([]float32, 3)}, nil)
	g := must2(s.RecordsRootAt(x.ID, 0)).Gen
	if _, err := s.AnnRefresh(x.ID, AnnRefreshOptions{Rebuild: true}); !errors.Is(err, errAnnVector) || must2(s.RecordsRootAt(x.ID, 0)).Gen != g {
		t.Fatalf("a row that is no vector: %v", err)
	}
	if tried != 18 {
		t.Fatal(tried)
	}
}

// Rows come and go for many generations, of islands that vanish whole, of copies whose first row goes; the index is repaired and packed, never built again, and finds
// what one that is built anew finds, for no more work.
func TestDF254AnnUpkeep(t *testing.T) {
	df249Set(t, &annFlat, 100)
	df249Set(t, &annPageLinks, 16)
	df249Set(t, &annPageBytes, 1500)
	df249Set(t, &annTail, func(n int) int { return 80 })
	for seed, metric := range []string{"l2sq", "cosine", "ip"} {
		r := rand.New(rand.NewPCG(254, uint64(40+seed)))
		place := func(kind int) []float32 {
			c := df249Vec(rand.New(rand.NewPCG(12, uint64(kind))), 16, nil, 4)
			v := df249Vec(r, 16, [][]float32{c}, 1)
			if r.IntN(6) == 0 { // copies
				v = df249Vec(rand.New(rand.NewPCG(13, uint64(kind*100+r.IntN(4)))), 16, [][]float32{c}, 1)
			}
			return v
		}
		s := newTestStore(t)
		rows, kind := df249Model{}, map[int64]int{}
		next := int64(0)
		add := func(some df249Model, k int) {
			some[next], kind[next] = place(k), k
			next++
		}
		for i := range 1200 {
			add(rows, i%12)
		}
		x, id := df249Graph(t, s, rows, VectorIndexDef{Dim: 16, Metric: metric, Degree: 12, Effort: 50})
		built := x.State.Built
		old, oldRows := must2(s.RecordsOpen(id, 0)), maps.Clone(rows)
		repaired, packed, entriesDead := int64(0), 0, 0
		for step := range 30 {
			some, del := df249Model{}, []int64(nil)
			for range 60 {
				add(some, step/3+r.IntN(12))
			}
			for _, k := range slices.Sorted(maps.Keys(rows)) {
				if step%10 == 5 && kind[k] == step/3 || len(del) < 60 && r.IntN(8) == 0 {
					del = append(del, k)
				}
			}
			maps.Copy(rows, some)
			for _, k := range del {
				delete(rows, k)
			}
			df249Put(t, s, id, some, del)
			y := must2(s.AnnRefresh(x.ID, AnnRefreshOptions{}))
			if y.How != "refreshed" || y.State.Built != built {
				t.Fatalf("%s, step %d: %+v", metric, step, y)
			}
			repaired += y.Repaired
			packed += b2i(y.Packed)
			if y.Packed && (y.State.Dead != 0 || y.State.Linked != len(rows)) {
				t.Fatalf("packed: %+v", y.State)
			}
			if df254Wants(s, x.ID) {
				t.Fatalf("step %d: more is due at once", step)
			}
			if step%3 == 0 || y.Repaired > 0 || y.Packed {
				df254Sound(t, s, x.ID, 0)
			}
			rd := must2(s.AnnOpen(x.ID, 0))
			for _, e := range rd.g.entries {
				entriesDead += b2i(y.Repaired > 0 && rd.g.isDead(e))
			}
			rd.Close()
		}
		kinds := 21
		ask := func(i int) []float32 { return place(8 + i%(kinds-8)) }
		got := df254Recall(t, s, x.ID, id, rows, metric, 40, ask)
		fresh := must2(s.AnnCreate(must2(s.AnnOpen(x.ID, 0)).Def(), AnnRefreshOptions{}))
		want := df254Recall(t, s, fresh.ID, id, rows, metric, 40, ask)
		t.Logf("%s: repaired %d, packed %d times, recall %.3f, built anew %.3f", metric, repaired, packed, got, want)
		if repaired < 500 || packed < 2 || entriesDead > 0 || got < want-.03 {
			t.Errorf("%s: repaired %d, packed %d, dead entries %d, recall %.3f, built anew %.3f", metric, repaired, packed, entriesDead, got, want)
		}
		if a, _, err := s.AnnNearest(t.Context(), x.ID, old, AnnQuery{Vector: oldRows[7], K: 1}, false); err != nil || metric != "ip" && a.Hits[0].Distance > 1e-9 {
			t.Fatalf("the first generation: %v %+v", err, a)
		}
		df249Check(t, s, x.ID, id, old.root.Gen, oldRows, r, metric, func() []float32 { return place(3) })
		old.Close()
		df249Check(t, s, x.ID, id, 0, rows, r, metric, func() []float32 { return place(15) })
	}
}

// A refresh that repairs, links and packs in several generations and is cut at each of them: what answered answers, and the next refresh goes on from there, without a build.
func TestDF254AnnUpkeepCut(t *testing.T) {
	df249Set(t, &annFlat, 100)
	df249Set(t, &annTail, func(n int) int { return 50 })
	r := rand.New(rand.NewPCG(254, 5))
	rows := df249Model{}
	ask := func() []float32 { return df249Vec(r, 12, nil, 1) }
	for i := range 1000 {
		rows[int64(i)] = ask()
	}
	s := newTestStore(t)
	x, id := df249Graph(t, s, rows, VectorIndexDef{Dim: 12, Degree: 10, Effort: 40})
	some, del := df249Model{}, []int64(nil)
	for i := range 265 {
		if i < 30 {
			some[int64(2000+i)] = ask()
		}
		del = append(del, int64(3*i))
		delete(rows, int64(3*i))
	}
	before := must2(s.RecordsOpen(id, 0))
	defer before.Close()
	maps.Copy(rows, some)
	df249Put(t, s, id, some, del)
	df249Set(t, &annStepOps, 200)
	var want map[string]string
	for cut := 0; ; cut++ {
		ann := must2(s.RecordsFork(x.ID, 0, "")).ID
		done := false
		func() {
			defer func() { recover(); testHook = nil }()
			n := 0
			testHook = func(p string) {
				if p == hookIndexStep {
					if n++; n == cut {
						panic("cut")
					}
				}
			}
			y := must2(s.AnnRefresh(ann, AnnRefreshOptions{}))
			if done = true; !y.Packed || y.Repaired != 265 || y.Linked != 30 {
				t.Errorf("%+v", y)
			}
		}()
		if !done {
			if _, _, err := s.AnnNearest(t.Context(), ann, before, AnnQuery{Vector: ask(), K: 3}, false); err != nil {
				t.Fatalf("cut at %d: %v", cut, err)
			}
			if y := must2(s.AnnRefresh(ann, AnnRefreshOptions{})); y.How == "rebuilt" {
				t.Fatalf("cut at %d: %+v", cut, y)
			}
		}
		p := df254Pages(s, ann)
		if want == nil {
			want = p
		}
		if !maps.Equal(want, p) {
			t.Fatalf("cut at %d: another index", cut)
		}
		if done && cut > 0 {
			if cut < 5 {
				t.Fatalf("only %d steps", cut)
			}
			break
		}
	}
	df249Check(t, s, x.ID, id, before.root.Gen, func() df249Model {
		m := maps.Clone(rows)
		for k := range some {
			delete(m, k)
		}
		rd := must2(s.RecordsOpen(id, before.root.Gen))
		defer rd.Close()
		for _, k := range del {
			v, ok, err := s.df249Row(rd, df249Key(k))
			if err != nil || !ok {
				t.Fatal(k, ok, err)
			}
			m[k] = v
		}
		return m
	}(), r, "l2sq", ask)
}

// What a repair leaves: live vertices that lost neighbours have as many again, some that they never had and that link back; dead ones have none and nothing leads to them;
// a live twin has the place of a dead vertex; entries are live and no more than they should be. And rows that are not in the graph yet, however near, hide none that are.
func TestDF254AnnRepair(t *testing.T) {
	df249Set(t, &annTail, func(n int) int { return 500 })
	r := rand.New(rand.NewPCG(254, 6))
	rows := df249Model{}
	ask := func() []float32 { return df249Vec(r, 16, nil, 1) }
	for i := range 3000 {
		rows[int64(i)] = ask()
	}
	for i := range 20 { // five copies each of four rows, the first of which die
		rows[int64(3000+i)] = rows[int64(i%4)]
	}
	s := newTestStore(t)
	x, id := df249Graph(t, s, rows, VectorIndexDef{Dim: 16, Degree: 12, Effort: 50})
	graph := func() (*AnnReader, map[string][]string) {
		rd := must2(s.AnnOpen(x.ID, 0))
		out := map[string][]string{}
		for v := range uint32(rd.g.st.Linked) {
			_, l, _, err := rd.g.linksOf(v, &annIO{})
			mustOK(t, err)
			k := must2(rd.g.key(v, &annIO{}))
			if rd.g.isDead(v) {
				if len(l) > 0 && rd.g.deadBefore(rd.g.st.Linked) == must2(annUpkeepOf(rd.rd, &rd.g.st)).Free {
					t.Errorf("dead row %q has links", k)
				}
				continue
			}
			for _, y := range l {
				out[k] = append(out[k], must2(rd.g.key(y, &annIO{})))
			}
		}
		return rd, out
	}
	rd, before := graph()
	rd.Close()
	var del []int64
	dead := map[string]bool{}
	for i := range 420 {
		del, dead[df249Key(int64(i))] = append(del, int64(i)), true
		delete(rows, int64(i))
	}
	df249Put(t, s, id, nil, del)
	y := must2(s.AnnRefresh(x.ID, AnnRefreshOptions{}))
	if y.Repaired != 420 || y.Linked != 0 || y.Packed || y.State.Dead != 420 {
		t.Fatalf("%+v", y)
	}
	if c := df254Sound(t, s, x.ID, 0); c.Twins != 16 {
		t.Errorf("%d twins", c.Twins)
	}
	rd, after := graph()
	lost, have, fresh, both := 0, 0, 0, 0
	for k, l := range before {
		if dead[k] || !slices.ContainsFunc(l, func(x string) bool { return dead[x] }) {
			continue
		}
		lost += len(l)
		have += len(after[k])
		for _, y := range after[k] {
			if !slices.Contains(l, y) {
				fresh++
				both += b2i(slices.Contains(after[y], k))
			}
		}
	}
	t.Logf("vertices that lost neighbours had %d links and have %d, %d of them new and %d both ways; %d entries", lost, have, fresh, both, rd.State().Entries)
	if have < lost*9/10 || fresh < lost/20 || both < fresh/2 {
		t.Errorf("links: %d, then %d, %d new, %d both ways", lost, have, fresh, both)
	}
	rd.Close()
	// Entries come with every tail, and go again.
	most := 0
	for range 12 {
		some, del := df249Model{}, []int64(nil)
		for _, k := range slices.Sorted(maps.Keys(rows))[:510] {
			del = append(del, k)
			delete(rows, k)
		}
		for range 510 {
			some[int64(10000+r.IntN(1<<30))] = ask()
		}
		maps.Copy(rows, some)
		df249Put(t, s, id, some, del)
		most = max(most, must2(s.AnnRefresh(x.ID, AnnRefreshOptions{})).State.Entries)
	}
	if most > 52*5/4+2*52 {
		t.Errorf("%d entries of %d rows", most, len(rows))
	}
	// 400 rows around a question wait in the tail, all but one of its ten nearest are in the graph.
	q := make([]float32, 16)
	some := df249Model{}
	near := func(i int, d float32) []float32 {
		v := slices.Clone(q)
		v[i%16] = d
		return v
	}
	for i := range 9 {
		some[int64(-1-i)] = near(i, .1+float32(i)/100)
	}
	for i := range 500 {
		some[int64(-100-i)] = ask()
	}
	df249Put(t, s, id, some, nil)
	maps.Copy(rows, some)
	if y = must2(s.AnnRefresh(x.ID, AnnRefreshOptions{})); y.State.Linked != y.State.Vertices {
		t.Fatalf("%+v", y)
	}
	some = df249Model{}
	for i := range 400 {
		some[int64(-1000-i)] = near(i, .5+float32(i)/1000)
	}
	df249Put(t, s, id, some, nil)
	maps.Copy(rows, some)
	if y = must2(s.AnnRefresh(x.ID, AnnRefreshOptions{})); y.State.Vertices-y.State.Linked != 400 {
		t.Fatalf("%+v", y)
	}
	if got := df254Recall(t, s, x.ID, id, rows, "l2sq", 20, func(int) []float32 { return q }); got != 1 {
		t.Errorf("beside a tail that is near: recall %.2f", got)
	}
}

// The same through the operations that the CLI and the server have: an index made by steps says how far it is, is measured when it is done, is made anew beside itself, or not.
func TestDF254Vectors(t *testing.T) {
	df254Small(t, 400*400)
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(254, 7))
	id := must2(s.TypedCreate(df244Schema(t, df251Schema(df251Dim)), "")).ID
	df251Load(t, s, id, df251Islands(r, 1500), VectorLoad{})
	op := func(name, query, body string) *VectorIndexStatus {
		t.Helper()
		x, err := s.vectorsOp(t.Context(), nil, name, query, []byte(body))
		if err != nil {
			t.Fatalf("%s?%s: %v", name, query, err)
		}
		return x.(*VectorIndexStatus)
	}
	x := op("POST vectors/index-build", "id="+id, `{"field":"emb","steps":2,"tune":{"sample":40}}`)
	if x.Ready || x.Head || x.Measured || x.Building == nil || x.Building.Parts < 3 || x.Building.Of != 1500-38 {
		t.Fatalf("%+v", x)
	}
	at := x.ID
	calls := 0
	for ; x.Building != nil; calls++ {
		x = op("POST vectors/index-refresh", "steps=2&id="+at, "")
	}
	if calls < 4 || !x.Ready || !x.Head || !x.Measured || len(x.Recall) == 0 || x.Recall[0].Questions != 40 {
		t.Fatalf("after %d calls: %+v", calls, x)
	}
	x = op("POST vectors/index-refresh", "steps=3&rebuild=1&id="+at, "")
	if !x.Ready || !x.Head || !x.Measured || x.Building == nil {
		t.Fatalf("beside itself: %+v", x)
	}
	if l := must2(s.vectorsOp(t.Context(), nil, "GET vectors/index-status", "id="+id, nil)).([]VectorIndexStatus); len(l) != 1 || l[0].Building == nil || l[0].ID != at {
		t.Fatalf("%+v", l)
	}
	if x = op("POST vectors/index-refresh", "abandon=1&id="+at, ""); !x.Ready || !x.Measured || x.Building != nil {
		t.Fatalf("given up: %+v", x)
	}
	if x = op("POST vectors/index-refresh", "rebuild=1&id="+at, ""); !x.Ready || !x.Measured || x.Building != nil || x.Dead != 0 {
		t.Fatalf("at once: %+v", x)
	}
	df254Sound(t, s, at, 0)
}

// A page of a run is read in the one form that it is written in, or refused.
func FuzzDF254Decode(f *testing.F) {
	r := annRun{annVerts: annVerts{keys: []string{"a", "bc"}, pts: []annPoint{{lo: -1, hi: 2, c16: []uint16{0, 65535}}, {lo: 1, hi: 1, c16: []uint16{0, 0}}}}, entry: []uint32{0, 4}, border: []uint32{0, 3}, d: []float64{0, 1.5}}
	f.Add(r.encode())
	f.Fuzz(func(t *testing.T, b []byte) {
		x, err := annRunOf(b, 2, 5, 3)
		if err != nil {
			if !errors.Is(err, errAnnCorrupt) {
				t.Fatal(err)
			}
			return
		}
		for i := range x.keys {
			if x.entry[i] >= 5 || x.border[i] > 3 {
				t.Fatalf("%+v", x)
			}
		}
		if !bytes.Equal(x.encode(), b) {
			t.Fatalf("%x is another form of %x", b, x.encode())
		}
	})
}
