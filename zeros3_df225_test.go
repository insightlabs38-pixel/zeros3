package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// DF225: an explicit pass compares the live graph with its full scan. Snapshots published or removed between the
// scan's listing and the graph's are not a difference of the two (DF204 saw the graph dropped 9 to 14 times in 1.5 s).
func TestDF225GraphAuditSnapshotCut(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // as DF49's: the graph is compared with an oracle that counts no records
	df49Verify(t)
	s, _ := df48Store(t)
	defer s.Close()
	put := func(k string, i int) {
		_, err := s.PutObject("b", k, b4Body(i, 700), "application/octet-stream", nil)
		mustOK(t, err)
	}
	snap := func() string {
		id := newUUIDv7()
		_, err := s.publishSnapshotRetry(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b"})
		mustOK(t, err)
		return id
	}
	for i := range 8 {
		put(fmt.Sprintf("k%d", i), i)
	}
	old := snap() // the only root of k0's first version, once k0 changes
	put("k0", 100)
	df49Mark(t, s, true)
	if _, rep := df49Mark(t, s, true); rep.GraphMark != "delta" {
		t.Fatalf("second mark: %q", rep.GraphMark)
	}
	young := snap() // published after the graph's last mark: new to it
	put("k1", 101)
	step := 0
	cases := []struct {
		name  string
		after func()
		audit string // the pass's GraphAudit
	}{
		{"published after the scan", func() { put("k2", 102); snap() }, ""},
		{"counted, removed after the scan", func() { mustOK(t, s.deleteSnapshot(old)) }, ""},
		{"listed by the scan only", func() { mustOK(t, s.deleteSnapshot(young)) }, "inconclusive"},
	}
	for _, c := range cases {
		if c.name == "listed by the scan only" { // a snapshot the graph has not counted yet
			put("k3", 103)
			young = snap()
		}
		testHook = func(p string) {
			if p == "graph audit" {
				c.after()
				step++
			}
		}
		_, rep := df49Mark(t, s, false)
		testHook = nil
		if rep.GraphMark != "audit" || !strings.HasPrefix(rep.GraphAudit, c.audit) || (c.audit == "") != (rep.GraphAudit == "") {
			t.Fatalf("%s: graph %q, audit %q", c.name, rep.GraphMark, rep.GraphAudit)
		}
		rr, rep := df49Mark(t, s, true)
		if rep.GraphMark != "delta" {
			t.Fatalf("%s, the next mark: %q", c.name, rep.GraphMark)
		}
		df49Check(t, s, c.name+", the next mark", rr)
	}
	if step != len(cases) {
		t.Fatalf("the hook ran %d times", step)
	}
}

// ---- state of a stream (section 16zh2) ----

var df225Rule = streamRule{Time: "t", Series: "k", TimeFormat: "unix_us"}

func df225Config() StreamAppendConfig {
	return StreamAppendConfig{Rule: df225Rule, Segment: 48 << 10, Block: 4 << 10, Batch: 3000, At: -1}
}

// df225Lines makes JSON records: keys of a skewed or flat distribution, late times, repeated ids and lines, deletes,
// values that are not numbers, gaps of time (empty windows), lines that are no records.
func df225Lines(rnd *rand.Rand, n int, at *int64, nextID *int) []byte {
	var b bytes.Buffer
	var last []byte
	for range n {
		*at += int64(rnd.IntN(3000))
		t := *at
		switch rnd.IntN(25) {
		case 0:
			t -= int64(rnd.IntN(400000)) // late
		case 1:
			*at += 5_000_000 // windows with nothing in them
		case 2:
			if last != nil {
				b.Write(last) // the same line again
				continue
			}
		case 3:
			b.WriteString("not a record {\n")
			continue
		case 4:
			fmt.Fprintf(&b, `{"note":"no time","k":"x%d"}`+"\n", rnd.IntN(3))
			continue
		}
		var k string
		switch rnd.IntN(4) {
		case 0, 1:
			k = fmt.Sprintf("hot%d", rnd.IntN(3))
		case 2:
			k = fmt.Sprintf("k%d", rnd.IntN(200))
		default:
			k = fmt.Sprintf("rare%d", rnd.IntN(5000))
		}
		id := fmt.Sprintf("e%d", *nextID)
		if rnd.IntN(12) == 0 && *nextID > 10 {
			id = fmt.Sprintf("e%d", *nextID-1-rnd.IntN(10)) // a duplicate with other content
		} else {
			*nextID++
		}
		var v string
		switch rnd.IntN(8) {
		case 0:
			v = `"n/a"`
		case 1:
			v = fmt.Sprintf(`"%d.%03d"`, rnd.IntN(2000)-1000, rnd.IntN(1000))
		case 2:
			v = fmt.Sprintf("%de-%d", rnd.IntN(9000), rnd.IntN(4))
		default:
			v = strconv.Itoa(rnd.IntN(100000) - 3000)
		}
		op := "put"
		if rnd.IntN(10) == 0 {
			op = "delete"
		}
		keyField := fmt.Sprintf(`"k":%q,`, k)
		if rnd.IntN(40) == 0 {
			keyField = "" // no key
		}
		line := fmt.Sprintf(`{"t":%d,%s"id":%q,"op":%q,"v":%s}`+"\n", t, keyField, id, op, v)
		last = []byte(line)
		b.WriteString(line)
	}
	return b.Bytes()
}

// df225Ref is a state by its definition, from the bytes read and the offset each piece began at, without the engine's code.
func df225Ref(t *testing.T, sp StreamStateSpec, pieces [][]byte, offs []int64) []StateEntry {
	type latest struct {
		off, time int64
		del       bool
		val       string
	}
	type window struct {
		count, values, late int64
		sum, lo, hi         *big.Rat
	}
	lat := map[string]*latest{}
	win := map[[2]string]*window{}
	ids := map[string]bool{}
	var mark *int64
	field := func(o map[string]json.RawMessage, name string) (string, bool) {
		raw, ok := o[name]
		if !ok || string(raw) == "null" {
			return "", false
		}
		var s string
		if json.Unmarshal(raw, &s) == nil {
			return s, true
		}
		return string(raw), true
	}
	for p, data := range pieces {
		off := offs[p]
		for _, line := range bytes.SplitAfter(data, []byte("\n")) {
			if len(line) == 0 {
				continue
			}
			at := off
			off += int64(len(line))
			line = bytes.TrimSuffix(line, []byte("\n"))
			var o map[string]json.RawMessage
			if json.Unmarshal(line, &o) != nil {
				continue
			}
			ts, ok := field(o, "t")
			tm, err := strconv.ParseInt(ts, 10, 64)
			if !ok || err != nil {
				continue // no record
			}
			key, hasKey := field(o, "k")
			if sp.Key != "" && !hasKey {
				continue
			}
			if sp.Key == "" {
				key = ""
			}
			if sp.ID != "" {
				if id, ok := field(o, "id"); ok {
					if ids[id] {
						continue
					}
					ids[id] = true
				}
			}
			val, hasVal := "", false
			if sp.Value != "" {
				val, hasVal = field(o, sp.Value)
			} else {
				val, hasVal = string(line), true
			}
			if sp.Kind == "latest" {
				op, _ := field(o, "op")
				n := &latest{off: at, time: tm, del: sp.Op != "" && op == "delete", val: val}
				if cur := lat[key]; cur == nil || (sp.Order == "time" && n.time != cur.time && n.time > cur.time) || ((sp.Order != "time" || n.time == cur.time) && n.off > cur.off) {
					lat[key] = n
				}
				continue
			}
			start := tm / sp.Width * sp.Width
			if tm < 0 && start != tm {
				start -= sp.Width
			}
			wk := [2]string{fmt.Sprintf("%020d", start+1<<62), key}
			w := win[wk]
			if w == nil {
				w = &window{}
				win[wk] = w
			}
			if sp.Lateness != nil && mark != nil && tm < *mark-*sp.Lateness {
				w.late++
			} else {
				w.count++
				if r, ok := new(big.Rat).SetString(val); hasVal && ok && !strings.ContainsAny(val, "/ ") {
					if w.values == 0 {
						w.sum, w.lo, w.hi = new(big.Rat), new(big.Rat).Set(r), new(big.Rat).Set(r)
					}
					w.sum.Add(w.sum, r)
					if r.Cmp(w.lo) < 0 {
						w.lo.Set(r)
					}
					if r.Cmp(w.hi) > 0 {
						w.hi.Set(r)
					}
					w.values++
				}
			}
			if mark == nil || tm > *mark {
				m := tm
				mark = &m
			}
		}
	}
	var out []StateEntry
	if sp.Kind == "latest" {
		keys := slices.Sorted(maps.Keys(lat))
		for _, k := range keys {
			l := lat[k]
			e := StateEntry{Key: k, Offset: &l.off, Time: &l.time, Deleted: l.del}
			if !l.del {
				e.Value = &l.val
			}
			out = append(out, e)
		}
		return out
	}
	keys := slices.SortedFunc(maps.Keys(win), func(a, b [2]string) int { return cmp.Or(strings.Compare(a[0], b[0]), strings.Compare(a[1], b[1])) })
	dec := func(r *big.Rat) string {
		s, _ := new(big.Float).SetPrec(0).SetRat(r).MarshalText()
		_ = s
		for n := 0; n <= 40; n++ {
			if x, _ := new(big.Rat).SetString(r.FloatString(n)); x.Cmp(r) == 0 {
				return r.FloatString(n)
			}
		}
		t.Fatalf("no finite decimal for %v", r)
		return ""
	}
	for _, k := range keys {
		w := win[k]
		n, _ := strconv.ParseInt(k[0], 10, 64)
		start := n - 1<<62
		e := StateEntry{Key: k[1], Window: &start, Count: &w.count, Values: w.values, Late: w.late}
		if w.values > 0 {
			e.Sum, e.Min, e.Max = dec(w.sum), dec(w.lo), dec(w.hi)
		}
		out = append(out, e)
	}
	return out
}

func df225Same(t *testing.T, what string, got, want []StateEntry) {
	t.Helper()
	a, b := streamLine(got), streamLine(want)
	if bytes.Equal(a, b) {
		return
	}
	for i := range min(len(got), len(want)) {
		if x, y := streamLine(got[i]), streamLine(want[i]); !bytes.Equal(x, y) {
			t.Fatalf("%s: entry %d of %d/%d:\n got %s want %s", what, i, len(got), len(want), x, y)
		}
	}
	t.Fatalf("%s: %d entries, want %d", what, len(got), len(want))
}

func df225State(l *df177Lab, stream, name string) *streamStateClient {
	c, err := newStreamStateClient(l.client(stream), name)
	if err != nil {
		l.t.Fatal(err)
	}
	return c
}

var df225Specs = map[string]StreamStateSpec{
	"last":    {Kind: "latest", Key: "k", Value: "v", Op: "op"},
	"newest":  {Kind: "latest", Key: "k", ID: "id", Op: "op", Order: "time"},
	"minutes": {Kind: "window", Key: "k", Value: "v", ID: "id", Width: 60_000_000, Lateness: new(int64(200_000))},
	"all":     {Kind: "window", Value: "v", Width: 10_000_000},
}

// Every generation equals the definition over its exact prefix, by key, by window range and whole; older generations stay
// as they were; a build of the whole prefix in memory agrees; compaction changes no entry.
func TestDF225StateExact(t *testing.T) {
	l := newDF177Lab(t)
	rnd := rand.New(rand.NewPCG(225, 1))
	var data []byte
	at, id := int64(1_700_000_000_000_000), 0
	gens := map[string][]int64{} // name -> end of each generation
	for step := range 5 {
		part := df225Lines(rnd, 300+rnd.IntN(900), &at, &id)
		data = append(data, part...)
		if l.add("s", part, df225Config()) != int64(len(data)) {
			t.Fatal("the stream does not end where the lines do")
		}
		for name, sp := range df225Specs {
			c := df225State(l, "s", name)
			g, err := c.build(context.Background(), StreamStateBuild{Spec: &sp, Compact: step == 4 && name == "minutes"})
			if err != nil {
				t.Fatalf("%s, build %d: %v", name, step, err)
			}
			if g.End != int64(len(data)) || g.Generation != uint64(step+1) {
				t.Fatalf("%s, build %d: %+v", name, step, g)
			}
			gens[name] = append(gens[name], g.End)
			want := df225Ref(t, sp, [][]byte{data}, []int64{0})
			got, _, _, err := c.query(context.Background(), StateQuery{Deleted: true})
			mustOK(t, err)
			df225Same(t, fmt.Sprintf("%s, generation %d", name, g.Generation), got, want)
			if sp.Kind == "latest" { // by key, a few present and absent
				keys := []string{"hot0", "k7", "rare1", "absent"}
				got, _, _, err := c.query(context.Background(), StateQuery{Keys: keys, Deleted: true})
				mustOK(t, err)
				df225Same(t, name+" by key", got, slices.DeleteFunc(slices.Clone(want), func(e StateEntry) bool { return !slices.Contains(keys, e.Key) }))
			} else {
				from, to := at-40_000_000, at-5_000_000
				got, _, _, err := c.query(context.Background(), StateQuery{From: &from, To: &to})
				mustOK(t, err)
				df225Same(t, name+" by window", got, slices.DeleteFunc(slices.Clone(want), func(e StateEntry) bool { return *e.Window < from || *e.Window >= to }))
			}
		}
	}
	for name, sp := range df225Specs { // history, and a build of the whole prefix
		c := df225State(l, "s", name)
		for g, end := range gens[name] {
			got, _, _, err := c.query(context.Background(), StateQuery{Generation: uint64(g + 1), Deleted: true})
			mustOK(t, err)
			df225Same(t, fmt.Sprintf("%s, generation %d later", name, g+1), got, df225Ref(t, sp, [][]byte{data[:end]}, []int64{0}))
		}
		v, err := c.verify(context.Background(), 0)
		if err != nil || !v.Rebuilt || len(v.Problems) > 0 {
			t.Fatalf("%s: verify %+v %v", name, v, err)
		}
		st, err := c.status(context.Background())
		mustOK(t, err)
		if n := st[len(st)-1]; n.Behind != 0 || n.Counts.Records == 0 || name == "newest" && n.Counts.Duplicates == 0 || name == "minutes" && (n.Counts.Late == 0 || n.Runs != 1) {
			t.Fatalf("%s: status %+v", name, n)
		}
		t.Logf("%s: %+v", name, st[len(st)-1])
	}
}

func df225Lab(t *testing.T, dir string) *df177Lab {
	t.Helper()
	store, err := OpenStore(dir)
	mustOK(t, err)
	l := &df177Lab{df143Lab: newDF143Lab(t, store)}
	l.cfg = syncClientConfig{Endpoint: l.ts.URL, Region: defaultRegion, Creds: Credentials{l.signer.accessKey, l.signer.secretKey}}
	t.Cleanup(func() { store.Close() })
	return l
}

// Builds beside appends, two builders at once, a restart of the server, retention of the stream before and after what a
// state read, and retention of generations.
func TestDF225StateLifecycle(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	l := df225Lab(t, dir)
	rnd := rand.New(rand.NewPCG(225, 2))
	at, id := int64(1_700_000_000_000_000), 0
	sp := df225Specs["minutes"]
	var data []byte
	part := df225Lines(rnd, 800, &at, &id)
	data = append(data, part...)
	l.add("s", part, df225Config())
	check := func(c *streamStateClient, g StateGeneration, pieces [][]byte, offs []int64) {
		t.Helper()
		got, _, _, err := c.query(ctx, StateQuery{Generation: g.Generation})
		mustOK(t, err)
		df225Same(t, fmt.Sprintf("generation %d", g.Generation), got, df225Ref(t, sp, pieces, offs))
	}
	c := df225State(l, "s", "m")
	g, err := c.build(ctx, StreamStateBuild{Spec: &sp})
	mustOK(t, err)
	check(c, g, [][]byte{data}, []int64{0})

	// Appends while builds run: each generation is of a prefix that ends with a line.
	var more []byte
	for range 6 {
		more = append(more, df225Lines(rnd, 150, &at, &id)...)
	}
	all := append(slices.Clone(data), more...)
	done := make(chan error, 1)
	go func() {
		cfg := df225Config()
		for len(more) > 0 {
			n := bytes.IndexByte(more[min(2000, len(more)-1):], '\n') + min(2000, len(more)-1) + 1
			if _, err := l.client("s").append(ctx, bytes.NewReader(more[:n]), cfg); err != nil {
				done <- err
				return
			}
			more = more[n:]
		}
		done <- nil
	}()
	var built []StateGeneration
	for i := 0; i < 50 && (len(built) < 3 || len(done) == 0); i++ {
		a, b := df225State(l, "s", "m"), df225State(l, "s", "m")
		var wg sync.WaitGroup
		var ga, gb StateGeneration
		var ea, eb error
		wg.Go(func() { ga, ea = a.build(ctx, StreamStateBuild{}) })
		wg.Go(func() { gb, eb = b.build(ctx, StreamStateBuild{}) })
		wg.Wait()
		for _, r := range []struct {
			g   StateGeneration
			err error
		}{{ga, ea}, {gb, eb}} {
			if r.err != nil && !errors.Is(r.err, errStateConflict) {
				t.Fatal(r.err)
			}
			if r.err == nil {
				built = append(built, r.g)
			}
		}
	}
	mustOK(t, <-done)
	data = all
	for _, g := range built {
		if g.End > int64(len(data)) || g.End > 0 && data[g.End-1] != '\n' {
			t.Fatalf("generation %d ends at %d", g.Generation, g.End)
		}
		check(c, g, [][]byte{data[:g.End]}, []int64{0})
	}

	// The server and its store are opened again; the state goes on where it was.
	l.ts.Close()
	l.srv.store.Close()
	l = df225Lab(t, dir)
	c = df225State(l, "s", "m")
	g, err = c.build(ctx, StreamStateBuild{})
	mustOK(t, err)
	if g.End != int64(len(data)) {
		t.Fatalf("after the restart: %+v", g)
	}
	check(c, g, [][]byte{data}, []int64{0})
	stateEnd := g.End

	// Retention of the stream within what the state read changes nothing; beyond it, the next build refuses, or counts
	// the gap.
	res, err := l.client("s").retain(ctx, nil, 48<<10, false)
	if err != nil || res.Start == 0 || res.Start > stateEnd {
		t.Fatalf("%+v %v", res, err)
	}
	part = df225Lines(rnd, 3000, &at, &id)
	data = append(data, part...)
	l.add("s", part, df225Config())
	res, err = l.client("s").retain(ctx, nil, 48<<10, false)
	if err != nil || res.Start <= stateEnd {
		t.Fatalf("%+v %v", res, err)
	}
	if _, err := c.build(ctx, StreamStateBuild{}); !errors.Is(err, errStateGap) {
		t.Fatalf("over a gap: %v", err)
	}
	g, err = c.build(ctx, StreamStateBuild{SkipGap: true})
	mustOK(t, err)
	if g.Gap != res.Start-stateEnd || g.End != int64(len(data)) {
		t.Fatalf("with the gap: %+v (start %d)", g, res.Start)
	}
	check(c, g, [][]byte{data[:stateEnd], data[res.Start:]}, []int64{0, res.Start})
	if v, err := c.verify(ctx, 0); err != nil || v.Rebuilt || len(v.Problems) != 1 {
		t.Fatalf("verify over a gap: %+v %v", v, err)
	}
	born := df225State(l, "s", "born-later") // begins where the stream does now
	g2, err := born.build(ctx, StreamStateBuild{Spec: &sp})
	mustOK(t, err)
	if g2.Start != res.Start {
		t.Fatalf("a new state: %+v", g2)
	}
	check(born, g2, [][]byte{data[res.Start:]}, []int64{res.Start})
	if v, err := born.verify(ctx, 0); err != nil || !v.Rebuilt {
		t.Fatalf("verify: %+v %v", v, err)
	}

	// Retention of generations: the newest two stay as they were, the others are refused, and only runs no kept one
	// names are deleted.
	cat, err := c.catalog(ctx)
	mustOK(t, err)
	keepRuns := map[stateRun]bool{}
	for _, g := range cat.gens[len(cat.gens)-2:] {
		for _, r := range g.Runs {
			keepRuns[r] = true
		}
	}
	var gone []stateRun
	for _, g := range cat.gens[:len(cat.gens)-2] {
		for _, r := range g.Runs {
			if !keepRuns[r] {
				gone = append(gone, r)
			}
		}
	}
	listed, err := listSourceObjects(c.s.cfg, c.prefix+"run/")
	mustOK(t, err)
	r, err := c.retain(ctx, 2)
	if err != nil || len(r.Kept) != 2 || len(r.Dropped) != len(cat.gens)-2 || r.RunsDeleted != len(listed)-len(keepRuns) {
		t.Fatalf("%+v %v (%d runs listed, %d kept)", r, err, len(listed), len(keepRuns))
	}
	if _, _, _, err := c.query(ctx, StateQuery{Generation: cat.gens[0].Gen}); err == nil {
		t.Fatal("a dropped generation was read")
	}
	for k := range keepRuns {
		if _, _, ok, err := c.get(ctx, c.runKey(k), 0, 4); err != nil || !ok {
			t.Fatalf("a kept run is gone: %v", err)
		}
	}
	for _, k := range gone {
		if _, _, ok, _ := c.get(ctx, c.runKey(k), 0, 4); ok {
			t.Fatal("a run of dropped generations is left")
		}
	}
	if left, err := listSourceObjects(c.s.cfg, c.prefix+"run/"); err != nil || len(left) != len(keepRuns) {
		t.Fatalf("%d runs left, %d kept: %v", len(left), len(keepRuns), err)
	}
	check(c, g, [][]byte{data[:stateEnd], data[res.Start:]}, []int64{0, res.Start})
	t.Logf("%d builds beside appends, %d generations, %d runs deleted", len(built), cat.last, r.RunsDeleted)
}

// Edges the random lines rarely meet: a record exactly at the lateness bound, a late record of a key in a newer run than
// the key's winner (merged), negative times, a value with an exponent, a delete that a late record must not undo.
func TestDF225StateEdges(t *testing.T) {
	ctx := context.Background()
	l := newDF177Lab(t)
	cfg := df225Config()
	lines := func(s ...string) []byte { return []byte(strings.Join(s, "\n") + "\n") }
	first := lines(
		`{"t":1000000,"k":"a","id":"1","op":"put","v":"5"}`,
		`{"t":-1,"k":"neg","id":"2","op":"put","v":"1.5e2"}`,
		`{"t":-60000001,"k":"neg","id":"3","op":"put","v":"-0.25"}`, // late, in the window before -60 s
		`{"t":2000000,"k":"d","id":"4","op":"delete","v":"0"}`,
	)
	second := lines(
		`{"t":400000,"k":"a","id":"5","op":"put","v":"7"}`,    // late for a: older than its winner, in a newer run
		`{"t":800000,"k":"edge","id":"6","op":"put","v":"1"}`, // watermark 2000000, lateness 1200000: exactly on time
		`{"t":799999,"k":"edge","id":"7","op":"put","v":"1"}`, // one microsecond late
		`{"t":1500000,"k":"d","id":"8","op":"put","v":"9"}`,   // older than the delete
		`{"t":1500000,"k":"d","id":"4","op":"put","v":"9"}`,   // a duplicate id
	)
	l.add("e", first, cfg)
	specs := map[string]StreamStateSpec{
		"time":   {Kind: "latest", Key: "k", Value: "v", ID: "id", Op: "op", Order: "time"},
		"stream": {Kind: "latest", Key: "k", Value: "v", Op: "op"},
		"win":    {Kind: "window", Key: "k", Value: "v", ID: "id", Width: 60_000_000, Lateness: new(int64(1_200_000))},
	}
	for name, sp := range specs {
		_, err := df225State(l, "e", name).build(ctx, StreamStateBuild{Spec: &sp})
		mustOK(t, err)
	}
	l.add("e", second, cfg)
	data := append(slices.Clone(first), second...)
	for name, sp := range specs {
		c := df225State(l, "e", name)
		g, err := c.build(ctx, StreamStateBuild{})
		mustOK(t, err)
		want := df225Ref(t, sp, [][]byte{data}, []int64{0})
		for _, compact := range []bool{false, true} {
			if compact {
				_, err := c.build(ctx, StreamStateBuild{Compact: true})
				mustOK(t, err)
			}
			got, _, _, err := c.query(ctx, StateQuery{Deleted: true})
			mustOK(t, err)
			df225Same(t, fmt.Sprintf("%s (compacted %v)", name, compact), got, want)
		}
		_ = g
	}
	// What the definition gives, written out.
	got, _, _, err := df225State(l, "e", "time").query(ctx, StateQuery{Keys: []string{"a", "d"}, Deleted: true})
	mustOK(t, err)
	if len(got) != 2 || *got[0].Value != "5" || !got[1].Deleted {
		t.Fatalf("time order: %s", streamLine(got))
	}
	got, _, _, err = df225State(l, "e", "stream").query(ctx, StateQuery{Keys: []string{"a", "d"}})
	mustOK(t, err)
	if len(got) != 2 || *got[0].Value != "7" || *got[1].Value != "9" {
		t.Fatalf("stream order: %s", streamLine(got))
	}
	from, to := int64(0), int64(60_000_000)
	got, _, _, err = df225State(l, "e", "win").query(ctx, StateQuery{Keys: []string{"edge"}, From: &from, To: &to})
	mustOK(t, err)
	if len(got) != 1 || *got[0].Count != 1 || got[0].Late != 1 {
		t.Fatalf("the lateness bound: %s", streamLine(got))
	}
	from = -120_000_000
	got, _, _, err = df225State(l, "e", "win").query(ctx, StateQuery{Keys: []string{"neg"}, From: &from, To: &to})
	mustOK(t, err)
	if len(got) != 2 || *got[0].Window != -120_000_000 || got[0].Late != 1 || *got[0].Count != 0 || *got[1].Window != -60_000_000 || got[1].Sum != "150" {
		t.Fatalf("negative times: %s", streamLine(got))
	}
}

func TestDF225Decimals(t *testing.T) {
	for _, c := range []struct{ a, b, sum string }{
		{"1.50", "2.5", "4"}, {"-0.001", "1e-3", "0"}, {"9e3", "1", "9001"}, {"0.1", "0.2", "0.3"}, {"+12", "-12.000", "0"},
		{"123456789012345678901234567890", "0.000000000000000000001", "123456789012345678901234567890.000000000000000000001"},
	} {
		x, ok1 := parseStateDec([]byte(c.a))
		y, ok2 := parseStateDec([]byte(c.b))
		if !ok1 || !ok2 {
			t.Fatalf("%s, %s", c.a, c.b)
		}
		x.add(&y)
		if x.String() != c.sum {
			t.Fatalf("%s + %s = %s, want %s", c.a, c.b, x.String(), c.sum)
		}
	}
	re := regexp.MustCompile(`^[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?$`) // the grammar as first written
	rnd := rand.New(rand.NewPCG(225, 3))
	for range 50000 {
		b := make([]byte, rnd.IntN(7))
		for i := range b {
			b[i] = "0123456789+-.eE x"[rnd.IntN(17)]
		}
		if stateDecSyntax(b) != re.Match(b) {
			t.Fatalf("%q", b)
		}
	}
	for _, s := range []string{"", "x", "1/2", "1e1001", "0x10", "1.2.3", "NaN", "Inf", "1e", " 1"} {
		if _, ok := parseStateDec([]byte(s)); ok {
			t.Fatalf("%q is a number", s)
		}
	}
}

// The decoders of runs, entries and catalogs refuse what they do not read, without a panic.
func FuzzDF225Run(f *testing.F) {
	w := newStateRunWriter()
	for i := range 3000 {
		k := fmt.Sprintf("k%06d", i)
		if i < 1000 {
			k = fmt.Sprintf("i%06d", i)
		}
		if err := w.add([]byte(k), (&stateLatest{off: int64(i), time: int64(-i), val: []byte("v")}).encode()); err != nil {
			f.Fatal(err)
		}
	}
	b, row := w.finish()
	f.Add(b[row.IndexAt:], b[:min(len(b), 300)], []byte(`{"zeros3_state":1,"stream":"x","spec":{"kind":"latest","key":"k"}}`+"\n"))
	win := stateWindow{count: 3, values: 2}
	win.addValue(&stateDec{e: -2})
	f.Add([]byte{0}, win.encode(), []byte("{}\n"))
	f.Fuzz(func(t *testing.T, index, block, catalog []byte) {
		r := stateRun{Size: int64(len(index)) + 4, IndexAt: 4}
		s := sha256.Sum256(index)
		r.Index = hex.EncodeToString(s[:])
		if ix, err := parseStateRunIndex(r, index); err == nil {
			for _, b := range ix.blocks {
				ix.blockOf(b.first)
			}
			ix.mayHaveID(block)
		}
		ys := sha256.Sum256(block)
		for _, n := range []int64{1, int64(len(block)), 1 << 40} {
			sx := &stateRunIndex{run: stateRun{IDs: n, Set: hex.EncodeToString(ys[:]), SetAt: 4, IndexAt: 4 + int64(len(block))}}
			if sx.parseSet(block) == nil {
				sx.mayHaveID(index)
			}
		}
		stateBlockEntries(block, func(k, v []byte) error {
			stateMerge(&StreamStateSpec{Kind: "window"}, k, v, v)
			stateEntryOf(&StreamStateSpec{}, k, v)
			return nil
		})
		decodeStateLatest(block)
		decodeStateWindow(block)
		parseStateDec(block)
		parseStateCatalog(catalog)
	})
}

// streamJSON's scan answers as decoding every object did (DF177's definition, kept as streamJSONSlow).
func FuzzDF225JSON(f *testing.F) {
	for _, s := range []string{`{"t":1,"k":"a"}`, `{"t":1,"t":"2"}`, ` { "a" : { "b" : [1,{"c":"}"}] , "c":"x\"y" } } `, `{"\u0074":3,"t":4}`,
		`{"t":null}`, `[{"t":1}]`, `{"t":"é","k":"\ud800"}`, `{"t":1}x`, `{"t":{"t":{"t":"deep"}}}`, `{"a":"b\\"}`, `null`, `"str"`} {
		f.Add([]byte(s), "t")
		f.Add([]byte(s), "a.b")
		f.Add([]byte(s), "t.t.t")
	}
	f.Fuzz(func(t *testing.T, b []byte, path string) {
		p := strings.Split(path, ".")
		if path == "" {
			p = nil
		}
		if got, want := streamJSON(b, p), streamJSONSlow(b, p); !bytes.Equal(got, want) || (got == nil) != (want == nil) {
			t.Fatalf("%q at %q: %q, decoded %q", b, path, got, want)
		}
	})
}
