package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/big"
	"math/rand/v2"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

const df251Dim = 5

func df251Schema(dim int) string {
	return fmt.Sprintf(`{"key":["tag","id"],"fields":[{"name":"tag","type":"text"},{"name":"id","type":"int64"},{"name":"n","type":"int64","nullable":true},
{"name":"body","type":"text","optional":true},{"name":"emb","type":"vector(float32,%d)","optional":true}]}`, dim)
}

// df251Row is a row as plain values.
type df251Row struct {
	Tag  string
	ID   int64
	N    int64     // -1: null
	Body string    // "": missing
	Emb  []float32 // nil: missing
}

func (r df251Row) key() string { return fmt.Sprintf("%s\x00\x01%06d", r.Tag, r.ID) }

func (r df251Row) keyJSON() string {
	b, _ := json.Marshal([]any{r.Tag, r.ID})
	return string(b)
}

func (r df251Row) json() string {
	n := any(r.N)
	if r.N < 0 {
		n = nil
	}
	m := map[string]any{"tag": r.Tag, "id": r.ID, "n": n}
	if r.Body != "" {
		m["body"] = r.Body
	}
	b, _ := json.Marshal(m)
	return string(b)
}

type df251Rows map[string]df251Row

func df251Vec(r *rand.Rand, dim int) []float32 {
	v := make([]float32, dim)
	for i := range v {
		if r.IntN(3) > 0 {
			v[i] = float32(r.IntN(9)-4) / 4 // ties are common
		}
	}
	return v
}

func df251Random(r *rand.Rand, ids int) df251Row {
	x := df251Row{Tag: []string{"a", "b", "b\x00c"}[r.IntN(3)], ID: int64(r.IntN(ids)), N: int64(r.IntN(20)) - 1}
	if r.IntN(3) == 0 {
		x.Body = strings.Repeat(string(rune('a'+r.IntN(26))), 1+r.IntN(1500))
	}
	if r.IntN(6) > 0 {
		x.Emb = df251Vec(r, df251Dim)
	}
	return x
}

func df251Bytes(v []float32) (b []byte) {
	for _, x := range v {
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(x))
	}
	return b
}

func df251Floats(b []byte) (v []float32) {
	for ; len(b) > 0; b = b[4:] {
		v = append(v, math.Float32frombits(binary.LittleEndian.Uint32(b)))
	}
	return v
}

func df251JSON(v []float32) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func df251Asks(l ...[]float32) (out []json.RawMessage) {
	for _, v := range l {
		out = append(out, df251JSON(v))
	}
	return out
}

// df251Part is some rows of a load; alone: without vectors.
func df251Part(at int64, rows []df251Row, alone bool) *VectorPart {
	p := &VectorPart{At: at}
	for _, r := range rows {
		if p.Rows = append(p.Rows, json.RawMessage(r.json())); !alone {
			p.Vectors = append(p.Vectors, df251Bytes(r.Emb))
		}
	}
	return p
}

// df251Read reads a generation through the typed reader, not through this section.
func df251Read(t *testing.T, s *Store, id string, gen uint64) df251Rows {
	t.Helper()
	rd := must2(s.TypedOpen(id, gen))
	defer rd.Close()
	out := df251Rows{}
	must2(rd.Scan(TypedScan{Fields: []string{"tag", "id", "n", "body", "emb"}}, func(r *TypedRow) error {
		x := df251Row{Tag: string(r.Values[0].B), ID: r.Values[1].Int(), N: -1, Body: string(r.Values[3].B)}
		if r.Values[2].State == TypedPresent {
			x.N = r.Values[2].Int()
		}
		if r.Values[4].State == TypedPresent {
			x.Emb = df251Floats(r.Values[4].B)
		}
		out[x.key()] = x
		return nil
	}))
	if int64(len(out)) != rd.Root().Rows {
		t.Fatalf("%d rows, the root says %d", len(out), rd.Root().Rows)
	}
	return out
}

func df251Equal(a, b df251Rows) bool {
	return maps.EqualFunc(a, b, func(x, y df251Row) bool {
		return x.Tag == y.Tag && x.ID == y.ID && x.N == y.N && x.Body == y.Body && (x.Emb == nil) == (y.Emb == nil) && slices.Equal(x.Emb, y.Emb)
	})
}

// Random loads of every kind, in parts of random sizes, some parts sent twice, some loads stopped by a closed store and gone on with, some
// beside other writers: each generation is what a map says, and stays so; nothing of a load is seen before its end.
func TestDF251LoadModel(t *testing.T) {
	for seed := range uint64(4) {
		r := rand.New(rand.NewPCG(seed, 251))
		dir := t.TempDir()
		s := must2(OpenStore(dir))
		id := must2(s.TypedCreate(df244Schema(t, df251Schema(df251Dim)), "")).ID
		gens := map[uint64]df251Rows{1: {}}
		m := df251Rows{}
		merged, resumed, conflicts := 0, 0, 0
		for step := range 24 {
			l := VectorLoad{To: id, Op: []string{"put", "put", "insert", "update"}[r.IntN(4)], Field: "emb", Source: fmt.Sprint(seed, step)}
			if r.IntN(5) == 0 {
				l.Field = ""
			}
			l.Replace = l.Op != "update" && r.IntN(4) == 0
			// The rows of the load, each key once, such that the operation succeeds.
			var rows []df251Row
			have := df251Rows{}
			for range 1 + r.IntN(60) {
				x := df251Random(r, 40)
				_, is := m[x.key()]
				if _, twice := have[x.key()]; twice || l.Op == "insert" && is && !l.Replace || l.Op == "update" && !is {
					continue
				}
				if l.Field == "" {
					x.Emb = nil
				}
				have[x.key()] = x
				rows = append(rows, x)
			}
			if len(rows) == 0 {
				continue
			}
			want := maps.Clone(m)
			if l.Replace {
				want = df251Rows{}
			}
			for k, x := range have {
				if l.Op == "update" { // what a row does not give stays
					old := m[k]
					if x.Emb == nil {
						x.Emb = old.Emb
					}
					if x.Body == "" {
						x.Body = old.Body
					}
				}
				want[k] = x
			}
			at := must2(s.VectorLoadBegin(l))
			for at.Rows < int64(len(rows)) {
				n := min(1+r.IntN(25), len(rows)-int(at.Rows))
				p := df251Part(at.Rows, rows[at.Rows:int(at.Rows)+n], l.Field == "")
				p = must2(parseVectorPart(must2(p.encode())))
				at = must2(s.VectorLoadPart(at.Stage, p))
				if r.IntN(4) == 0 {
					if again := must2(s.VectorLoadPart(at.Stage, p)); again.Rows != at.Rows || again.Generation != at.Generation {
						t.Fatalf("a part that was there: %+v, %+v", again, at)
					}
				}
				if !df251Equal(df251Read(t, s, id, 0), m) {
					t.Fatal("a load is seen before its end")
				}
				if r.IntN(6) == 0 {
					mustOK(t, s.Close())
					s = must2(OpenStore(dir))
					resumed++
					if again := must2(s.VectorLoadBegin(l)); again.Stage != at.Stage || again.Rows != at.Rows {
						t.Fatalf("the load does not go on: %+v, %+v", again, at)
					}
				}
			}
			moved := r.IntN(4) == 0
			clash := false
			if moved { // another client, beside it
				x := df251Random(r, 50)
				must2(s.TypedCommit(id, &TypedBatch{Ops: df251Ops(t, s, id, x)}))
				old, was := m[x.key()]
				m = maps.Clone(m)
				if m[x.key()] = x; was && df251Equal(df251Rows{"": old}, df251Rows{"": x}) {
					moved = false
				} else {
					gens[must2(s.RecordsRootAt(id, 0)).Gen] = m
				}
				if y, both := have[x.key()]; both && !l.Replace {
					now := want[x.key()]
					clash = moved && !df251Equal(df251Rows{"": now}, df251Rows{"": x}) && !(was && df251Equal(df251Rows{"": now}, df251Rows{"": old}))
					_ = y
				}
				if !clash && !l.Replace {
					if y, both := have[x.key()]; !both || was && df251Equal(df251Rows{"": want[y.key()]}, df251Rows{"": old}) {
						want[x.key()] = x
					}
				}
			}
			head := must2(s.RecordsRootAt(id, 0))
			res, err := s.VectorLoadCommit(t.Context(), at.Stage, int64(len(rows)), "n", nil)
			if moved && l.Replace && !df251Equal(want, m) {
				if !errors.Is(err, errRecordsConflict) {
					t.Fatalf("a replacement of another head: %v", err)
				}
				mustOK(t, s.VectorLoadDrop(at.Stage))
				continue
			}
			if clash {
				conflicts++
				var un *RecordsUnmerged
				if !errors.As(err, &un) || un.ConflictCount != 1 {
					t.Fatalf("a row that both changed: %v", err)
				}
				mustOK(t, s.VectorLoadDrop(at.Stage))
				continue
			}
			if err != nil {
				t.Fatalf("seed %d step %d %+v: %v", seed, step, l, err)
			}
			if res.Committed == df251Equal(want, m) || res.Committed && (res.Root.Gen != head.Gen+1 || res.Root.Note != "n" || res.Root.OriginID != "") || moved && res.Committed && res.Merged == nil {
				t.Fatalf("%+v of %d, head %d, moved %v", res, len(rows), head.Gen, moved)
			}
			merged += b2i(res.Merged != nil)
			if m = want; res.Committed {
				gens[res.Root.Gen] = m
			}
			if !df251Equal(df251Read(t, s, id, 0), m) {
				t.Fatalf("seed %d step %d: %+v: the rows are not the model's", seed, step, l)
			}
		}
		t.Logf("%d generations, %d merges, %d conflicts, %d loads gone on with", len(gens), merged, conflicts, resumed)
		for gen, want := range gens {
			if !df251Equal(df251Read(t, s, id, gen), want) {
				t.Fatalf("generation %d changed", gen)
			}
		}
		if l := must2(s.VectorLoads("")); len(l) > 0 {
			t.Fatalf("loads that ended are there: %+v", l)
		}
		must2(s.TypedCheck(id, 0))
		if v := must2(s.Verify(true)); !v.OK() {
			t.Fatalf("verify: %+v", v.Issues)
		}
		// Equal rows are an equal map, whatever way they came; and a fork of a loaded generation merges back, no stage in between.
		all := slices.Collect(maps.Values(m))
		other := must2(s.TypedCreate(df244Schema(t, df251Schema(df251Dim)), "")).ID
		at := must2(s.VectorLoadBegin(VectorLoad{To: other, Op: "insert", Field: "emb", Source: "all"}))
		must2(s.VectorLoadPart(at.Stage, df251Part(0, all, false)))
		if got := must2(s.VectorLoadCommit(t.Context(), at.Stage, int64(len(all)), "", nil)); got.Root.Contents() != must2(s.RecordsRootAt(id, 0)).Contents() {
			t.Fatal("the same rows have another map")
		}
		fork := must2(s.RecordsFork(id, 0, ""))
		x := df251Row{Tag: "z", ID: 1, N: 1}
		must2(s.TypedCommit(fork.ID, &TypedBatch{Ops: df251Ops(t, s, id, x)}))
		x.ID = 2
		must2(s.TypedCommit(id, &TypedBatch{Ops: df251Ops(t, s, id, x)}))
		if got := must2(s.RecordsMerge(id, &RecordsMergeRequest{From: RecordsAt{ID: fork.ID}})); got.Status != "merged" {
			t.Fatalf("%+v", got)
		}
		mustOK(t, s.Close())
	}
}

// df251Ops is a put of a row by the ordinary path.
func df251Ops(t *testing.T, s *Store, id string, r df251Row) []TypedOp {
	t.Helper()
	rd := must2(s.TypedOpen(id, 0))
	defer rd.Close()
	o := must2(rd.Schema().op(json.RawMessage(`{"op":"put","row":` + r.json() + `}`)))
	if r.Emb != nil {
		f, _ := rd.Schema().Field("emb")
		o.Set = append(o.Set, TypedCell{f.ID, TypedBytes(df251Bytes(r.Emb))})
	}
	return []TypedOp{o}
}

// What a load refuses leaves the collection as it is, and the load where it was.
func TestDF251LoadRefused(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.TypedCreate(df244Schema(t, df251Schema(df251Dim)), "")).ID
	load := VectorLoad{To: id, Op: "put", Field: "emb", Source: "x"}
	for what, f := range map[string]func(*VectorLoad){
		"op":                 func(l *VectorLoad) { l.Op = "delete" },
		"replace by updates": func(l *VectorLoad) { l.Replace, l.Op = true, "update" },
		"no field":           func(l *VectorLoad) { l.Field = "no" },
		"another field":      func(l *VectorLoad) { l.Field = "body" },
		"a key":              func(l *VectorLoad) { l.Field = "tag" },
		"no source":          func(l *VectorLoad) { l.Source = "" },
	} {
		l := load
		f(&l)
		if _, err := s.VectorLoadBegin(l); !errors.Is(err, errVectors) && !errors.Is(err, errRecords) {
			t.Errorf("%s: %v", what, err)
		}
	}
	gone := load
	gone.Base = 9
	if _, err := s.VectorLoadBegin(gone); !errors.Is(err, errNoSuchRecords) {
		t.Errorf("a base that is not there: %v", err)
	}
	at := must2(s.VectorLoadBegin(load))
	ok := df251Row{Tag: "a", ID: 1, N: 1, Emb: []float32{1, 2, 3, 4, 5}}
	inf, nan := ok, ok
	inf.Emb, nan.Emb = []float32{0, 0, float32(math.Inf(1)), 0, 0}, []float32{0, float32(math.NaN()), 0, 0, 0}
	before := must2(s.RecordsRootAt(at.Stage, 0)).Commitment()
	for what, c := range map[string]struct {
		p    *VectorPart
		want string
	}{
		"infinite":      {df251Part(0, []df251Row{inf}, false), "finite"},
		"a NaN":         {df251Part(0, []df251Row{nan}, false), "finite"},
		"a gap":         {df251Part(1, []df251Row{ok}, false), "has 0 rows"},
		"nothing":       {df251Part(0, nil, false), "has 0 rows"},
		"dimension":     {&VectorPart{Rows: []json.RawMessage{json.RawMessage(ok.json())}, Vectors: [][]byte{make([]byte, 16)}}, "16 bytes"},
		"rows alone":    {df251Part(0, []df251Row{ok}, true), "0 vectors"},
		"more vectors":  {&VectorPart{Rows: []json.RawMessage{json.RawMessage(ok.json())}, Vectors: make([][]byte, 2)}, "2 vectors"},
		"twice":         {df251Part(0, []df251Row{ok, ok}, false), "twice"},
		"no object":     {&VectorPart{Rows: []json.RawMessage{json.RawMessage(`[1]`)}, Vectors: [][]byte{make([]byte, 20)}}, "row 1"},
		"unknown field": {&VectorPart{Rows: []json.RawMessage{json.RawMessage(`{"tag":"a","id":1,"n":1,"q":2}`)}, Vectors: [][]byte{make([]byte, 20)}}, `"q"`},
		"no key":        {&VectorPart{Rows: []json.RawMessage{json.RawMessage(`{"tag":"a","n":1}`)}, Vectors: [][]byte{make([]byte, 20)}}, ""},
		"a type":        {&VectorPart{Rows: []json.RawMessage{json.RawMessage(`{"tag":"a","id":"x","n":1}`)}, Vectors: [][]byte{make([]byte, 20)}}, `"id"`},
		"vectors twice": {&VectorPart{Rows: []json.RawMessage{json.RawMessage(`{"tag":"a","id":1,"n":1,"emb":[1,2,3,4,5]}`)}, Vectors: [][]byte{make([]byte, 20)}}, "twice"},
	} {
		if _, err := s.VectorLoadPart(at.Stage, c.p); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", what, err)
		}
	}
	if must2(s.RecordsRootAt(at.Stage, 0)).Commitment() != before {
		t.Fatal("a refused part changed the load")
	}
	must2(s.VectorLoadPart(at.Stage, df251Part(0, []df251Row{ok}, false)))
	if _, err := s.VectorLoadCommit(t.Context(), at.Stage, 2, "", nil); !errors.Is(err, errVectors) {
		t.Errorf("another number of rows: %v", err)
	}
	stage := load
	stage.To = at.Stage
	if _, err := s.VectorLoadBegin(stage); !errors.Is(err, errVectors) {
		t.Errorf("a load into a load: %v", err)
	}
	// One that names its head is for that head; a replacement that has a key twice says so, in whichever parts.
	fixed := load
	fixed.Fixed, fixed.Source = true, "fixed"
	f := must2(s.VectorLoadBegin(fixed))
	must2(s.VectorLoadPart(f.Stage, df251Part(0, []df251Row{ok}, false)))
	must2(s.VectorLoadCommit(t.Context(), at.Stage, 1, "", nil))
	ok.ID = 2
	must2(s.TypedCommit(id, &TypedBatch{Ops: df251Ops(t, s, id, ok)}))
	if _, err := s.VectorLoadCommit(t.Context(), f.Stage, 1, "", nil); !errors.Is(err, errRecordsConflict) {
		t.Errorf("a fixed load on another head: %v", err)
	}
	all := load
	all.Replace, all.Source = true, "all"
	a := must2(s.VectorLoadBegin(all))
	if n := must2(s.RecordsRootAt(a.Stage, 0)).Rows; n != 0 {
		t.Errorf("a replacement begins with %d rows", n)
	}
	must2(s.VectorLoadPart(a.Stage, df251Part(0, []df251Row{ok}, false)))
	if _, err := s.VectorLoadPart(a.Stage, df251Part(1, []df251Row{ok}, false)); !errors.Is(err, errVectors) {
		t.Errorf("a key twice in a replacement: %v", err)
	}
	// An ordinary batch on a stage ends it as a load: what it has now is not what its note said.
	must2(s.TypedCommit(a.Stage, &TypedBatch{Ops: df251Ops(t, s, id, df251Row{Tag: "q"})}))
	if _, err := s.VectorLoadCommit(t.Context(), a.Stage, 1, "", nil); !errors.Is(err, errVectorsNoLoad) {
		t.Errorf("a stage that somebody else changed: %v", err)
	}
	if _, err := s.VectorLoadPart(newUUIDv7(), df251Part(0, []df251Row{ok}, false)); !errors.Is(err, errVectorsNoLoad) {
		t.Errorf("no load: %v", err)
	}
	if len(df251Read(t, s, id, 0)) != 2 {
		t.Error("the collection has other rows")
	}
}

// Rows come back from any number of runs in key order, each as it was.
func TestDF251Runs(t *testing.T) {
	r := rand.New(rand.NewPCG(251, 3))
	for _, most := range []int{1, 2000, 1 << 20} {
		x := loadRuns{most: most}
		var want []loadRow
		for i := range 300 {
			v := make([]byte, r.IntN(40))
			if r.IntN(4) == 0 {
				v = nil
			}
			row := loadRow{fmt.Sprint(r.IntN(200)), json.RawMessage(fmt.Sprint(i)), v}
			want = append(want, row)
			mustOK(t, x.add(row))
		}
		mustOK(t, x.spill())
		if n := len(x.files); (most == 1) != (n == 300) || (most == 1<<20) != (n == 1) {
			t.Fatalf("%d runs of %d bytes", n, most)
		}
		line := func(l loadRow) string { return fmt.Sprintf("%s %s %v %x", l.tuple, l.row, l.vector == nil, l.vector) }
		var got, all []string
		last := ""
		mustOK(t, x.merge(func(l loadRow) error {
			if l.tuple < last {
				t.Fatalf("%q after %q", l.tuple, last)
			}
			last = l.tuple
			got = append(got, line(l))
			return nil
		}))
		for _, l := range want {
			all = append(all, line(l))
		}
		slices.Sort(got)
		slices.Sort(all)
		if !slices.Equal(got, all) {
			t.Fatalf("%d rows, want %d", len(got), len(all))
		}
		stop := errors.New("stop")
		for _, f := range x.files {
			must2(f.Seek(0, 0))
		}
		if err := x.merge(func(loadRow) error { return stop }); err != stop {
			t.Fatal(err)
		}
		x.close()
	}
}

func FuzzDF251Decode(f *testing.F) {
	f.Add(must2(df251Part(3, []df251Row{{Tag: "a", ID: 1, Emb: []float32{1, 2, 3, 4, 5}}, {Tag: "b"}}, false).encode()))
	f.Add(must2(df251Part(0, []df251Row{{Tag: "a", ID: 1}}, true).encode()))
	f.Fuzz(func(t *testing.T, b []byte) {
		p, err := parseVectorPart(b)
		if err != nil {
			return
		}
		again, err := parseVectorPart(must2(p.encode()))
		if err != nil || len(again.Rows) != len(p.Rows) || again.At != p.At || !slices.EqualFunc(again.Vectors, p.Vectors, func(x, y []byte) bool { return (x == nil) == (y == nil) && bytes.Equal(x, y) }) {
			t.Fatalf("%+v %+v %v", p, again, err)
		}
	})
}

// ---- queries --------------------------------------------------------------------------------------

// df251Exact is a distance in rational numbers, from the definition alone.
func df251Exact(metric VectorMetric, a, b []float32) float64 {
	sum := func(f func(x, y *big.Rat) *big.Rat) *big.Rat {
		s := new(big.Rat)
		for i := range a {
			s.Add(s, f(new(big.Rat).SetFloat64(float64(a[i])), new(big.Rat).SetFloat64(float64(b[i]))))
		}
		return s
	}
	mul := func(x, y *big.Rat) *big.Rat { return new(big.Rat).Mul(x, y) }
	dot := sum(mul)
	switch metric {
	case "l2sq":
		f, _ := sum(func(x, y *big.Rat) *big.Rat { d := new(big.Rat).Sub(x, y); return mul(d, d) }).Float64()
		return f
	case "ip":
		f, _ := dot.Float64()
		return -f
	}
	aa, _ := sum(func(x, _ *big.Rat) *big.Rat { return mul(x, x) }).Float64()
	bb, _ := sum(func(_, y *big.Rat) *big.Rat { return mul(y, y) }).Float64()
	d, _ := dot.Float64()
	return 1 - max(-1, min(1, d/float64(math.Sqrt(aa)*math.Sqrt(bb)))) // NaN: no direction
}

func df251Zero(v []float32) bool {
	return !slices.ContainsFunc(v, func(x float32) bool { return x != 0 })
}

type df251Near struct {
	row  df251Row
	dist float64
}

func (m df251Rows) nearest(metric VectorMetric, q []float32, k int, keep func(df251Row) bool) []df251Near {
	var l []df251Near
	for _, r := range m {
		if r.Emb != nil && keep(r) {
			if d := df251Exact(metric, q, r.Emb); d == d {
				l = append(l, df251Near{r, d})
			}
		}
	}
	slices.SortFunc(l, func(a, b df251Near) int {
		return cmp.Or(cmp.Compare(a.dist, b.dist), strings.Compare(a.row.key(), b.row.key()))
	})
	return l[:min(k, len(l))]
}

func df251Load(t testing.TB, s *Store, id string, rows []df251Row, l VectorLoad) *VectorLoaded {
	t.Helper()
	l.To, l.Op, l.Field, l.Source = id, cmp.Or(l.Op, "put"), "emb", newUUIDv7()
	at := must2(s.VectorLoadBegin(l))
	must2(s.VectorLoadPart(at.Stage, df251Part(0, rows, false)))
	return must2(s.VectorLoadCommit(context.Background(), at.Stage, int64(len(rows)), "", nil))
}

func df251At(r *RecordsRoot) RecordsAt {
	return RecordsAt{r.ID, r.Gen, fmt.Sprintf("%x", r.Commitment())}
}

func df251Hits(l []VectorHit) (out []string) {
	for _, h := range l {
		out = append(out, fmt.Sprintf("%s %.17g", h.Key, h.Distance+0))
	}
	return out
}

func df251Want(l []df251Near) (out []string) {
	for _, h := range l {
		out = append(out, fmt.Sprintf("%s %.17g", h.row.keyJSON(), h.dist+0))
	}
	return out
}

// Exact answers are those of rational arithmetic over a map, for every metric, with and without an expression, of every generation; a
// comparison of two generations is the difference of two such answers.
func TestDF251QueryModel(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(251, 1))
	id := must2(s.TypedCreate(df244Schema(t, df251Schema(df251Dim)), "")).ID
	gens := []df251Rows{{}}
	roots := []*RecordsRoot{must2(s.RecordsRootAt(id, 0))}
	for range 4 {
		m := maps.Clone(gens[len(gens)-1])
		put := df251Rows{}
		for range 70 {
			x := df251Random(r, 50)
			put[x.key()] = x
		}
		maps.Copy(m, put)
		roots = append(roots, df251Load(t, s, id, slices.Collect(maps.Values(put)), VectorLoad{}).Root)
		gens = append(gens, m)
	}
	for i := range 160 {
		g, other := r.IntN(len(gens)), r.IntN(len(gens))
		q := VectorQuery{Version: 1, From: df251At(roots[g]), Field: "emb", Metric: []VectorMetric{"l2sq", "cosine", "ip", ""}[i%4], K: 1 + r.IntN(12)}
		keep := func(df251Row) bool { return true }
		if r.IntN(2) == 0 {
			n := int64(r.IntN(20))
			q.Where = &QueryExpr{Field: "n", Op: "lt", Value: json.RawMessage(fmt.Sprint(n))}
			keep = func(x df251Row) bool { return x.N >= 0 && x.N < n }
		}
		var asks [][]float32
		var self []string
		if with := slices.Collect(maps.Values(gens[g])); i%3 == 0 && len(with) > 0 {
			for range 1 + r.IntN(4) {
				if x := with[r.IntN(len(with))]; x.Emb != nil && !df251Zero(x.Emb) {
					q.Like, asks, self = append(q.Like, json.RawMessage(x.keyJSON())), append(asks, x.Emb), append(self, x.key())
				}
			}
		}
		if len(asks) == 0 {
			for range 1 + r.IntN(4) {
				v := df251Vec(r, df251Dim)
				v[0] = 0.75 // cosine has no answer to a vector of zeros
				asks = append(asks, v)
			}
			q.Vectors = df251Asks(asks...)
		}
		if g != other {
			q.Against = roots[other].Gen
		}
		a, err := s.VectorsQuery(t.Context(), &q)
		if err != nil {
			t.Fatal(err)
		}
		if !a.Stats.Complete || a.Stats.Mode != "exact" || len(a.Hits) != len(asks) {
			t.Fatalf("%+v", a.Stats)
		}
		seen := map[string]bool{}
		for j, v := range asks {
			but := func(x df251Row) bool { return keep(x) && (self == nil || x.key() != self[j]) }
			m := cmp.Or(q.Metric, "l2sq")
			want := gens[g].nearest(m, v, q.K, but)
			if got := df251Hits(a.Hits[j]); !slices.Equal(got, df251Want(want)) {
				t.Fatalf("query %d.%d of %+v:\n%v\n%v", i, j, q, got, df251Want(want))
			}
			for x, h := range a.Hits[j] {
				var row, is any
				mustOK(t, json.Unmarshal(h.Row, &row))
				mustOK(t, json.Unmarshal([]byte(want[x].row.json()), &is))
				if seen[string(h.Key)] = true; fmt.Sprint(row) != fmt.Sprint(is) {
					t.Fatalf("row %v, want %v", row, is)
				}
			}
			if q.Against == 0 {
				continue
			}
			was, now := df251Want(want), df251Want(gens[other].nearest(m, v, q.K, but))
			key := func(s string) string { return s[:strings.LastIndexByte(s, ' ')] }
			keys := func(l []string) (out []string) {
				for _, s := range l {
					out = append(out, key(s))
				}
				return out
			}
			var came, went, far []string
			same := 0
			for _, h := range now {
				if slices.Contains(was, h) {
					same++
				} else if slices.Contains(keys(was), key(h)) {
					far = append(far, h)
				} else {
					came = append(came, h)
				}
			}
			for _, h := range was {
				if !slices.Contains(keys(now), key(h)) {
					went = append(went, h)
				}
			}
			x := a.Moved[j]
			if x.Same != same || !slices.Equal(df251Hits(x.Came), came) || !slices.Equal(df251Hits(x.Went), went) || !slices.Equal(df251Hits(x.Far), far) {
				t.Fatalf("against %d: %+v; want %d %v %v %v", q.Against, x, same, came, went, far)
			}
		}
		if a.Stats.Rows != len(seen) {
			t.Fatalf("%d rows fetched for %d", a.Stats.Rows, len(seen))
		}
	}
	// Refusals.
	ok := VectorQuery{Version: 1, From: df251At(roots[2]), Field: "emb", K: 3, Vectors: df251Asks([]float32{1, 0, 0, 0, 0})}
	for what, f := range map[string]func(*VectorQuery){
		"version":    func(q *VectorQuery) { q.Version = 2 },
		"k":          func(q *VectorQuery) { q.K = 0 },
		"both":       func(q *VectorQuery) { q.Like = []json.RawMessage{json.RawMessage(`["a",1]`)} },
		"none":       func(q *VectorQuery) { q.Vectors = nil },
		"metric":     func(q *VectorQuery) { q.Metric = "l1" },
		"mode":       func(q *VectorQuery) { q.Mode = "fast" },
		"recall":     func(q *VectorQuery) { q.Recall = 1.5 },
		"NaN recall": func(q *VectorQuery) { q.Recall = math.NaN() },
		"exact":      func(q *VectorQuery) { q.Mode, q.Effort = "exact", 3 },
		"field":      func(q *VectorQuery) { q.Field = "n" },
		"dimension":  func(q *VectorQuery) { q.Vectors = df251Asks([]float32{1, 2}) },
		"two":        func(q *VectorQuery) { q.Vectors = df251Asks([]float32{1, 2, 3, 4, 5}, []float32{1}) },
		"infinite":   func(q *VectorQuery) { q.Vectors = []json.RawMessage{json.RawMessage("[1,2,3,4,1e99]")} },
		"null":       func(q *VectorQuery) { q.Vectors = []json.RawMessage{json.RawMessage("null")} },
		"direction":  func(q *VectorQuery) { q.Metric, q.Vectors = "cosine", df251Asks(make([]float32, 5)) },
		"no index":   func(q *VectorQuery) { q.Mode = "approx" },
		"commitment": func(q *VectorQuery) { q.From.Commitment = strings.Repeat("0", 64) },
		"like":       func(q *VectorQuery) { q.Vectors, q.Like = nil, []json.RawMessage{json.RawMessage(`["a",1000]`)} },
		"select":     func(q *VectorQuery) { q.Select = []string{"nope"} },
		"against":    func(q *VectorQuery) { q.Against = 99 },
	} {
		q := ok
		f(&q)
		if a, err := s.VectorsQuery(t.Context(), &q); err == nil {
			t.Errorf("%s: answered %+v", what, a)
		}
	}
	must2(s.VectorsQuery(t.Context(), &ok))
}

// df251IVF is an approximate index for these tests: rows in the cells of some pivots, the nearest cells are looked at.
type df251IVF struct {
	metric VectorMetric
	pivots [][]float32
	cells  [][]df251Near
	table  []VectorRecall
	wrong  string // a tuple it makes up
	t      *TypedReader
}

func (x *df251IVF) name() string          { return "ivf@1" }
func (x *df251IVF) tuned() []VectorRecall { return x.table }
func (x *df251IVF) close()                {}

func (x *df251IVF) search(_ context.Context, raw []byte, k, effort int) ([]VectorCandidate, int64, bool, error) {
	return x.among(raw, k, effort, nil)
}

func (x *df251IVF) within(ctx context.Context, asks [][]byte, k, effort int, where *QueryExpr) (out [][]VectorCandidate, n int64, complete bool, err error) {
	root := x.t.Root()
	l, err := (&vqAt{s: x.t.rd.s, t: x.t, at: df251At(root)}).selected(ctx, where)
	allow := map[string]bool{}
	for _, t := range l {
		allow[t] = true
	}
	for _, q := range asks {
		h, m, c, _ := x.among(q, k, effort, allow)
		out, n, complete = append(out, h), n+m, c
	}
	return out, n, complete, err
}

func (x *df251IVF) among(raw []byte, k, effort int, allow map[string]bool) ([]VectorCandidate, int64, bool, error) {
	q := df251Floats(raw)
	order := make([]int, len(x.pivots))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(df251Exact(x.metric, q, x.pivots[a]), df251Exact(x.metric, q, x.pivots[b]))
	})
	top, n := vecTop{k: k}, int64(0)
	for _, c := range order[:min(effort, len(order))] {
		for _, e := range x.cells[c] {
			tuple := string(must2(x.t.schema.Tuple([]TypedValue{TypedBytes(e.row.Tag), TypedInt(e.row.ID)})))
			if allow != nil && !allow[tuple] {
				continue
			}
			n++
			top.add(VectorCandidate{tuple, df251Exact(x.metric, q, e.row.Emb)})
		}
	}
	if x.wrong != "" {
		top.add(VectorCandidate{x.wrong, -1e9})
	}
	slices.SortFunc(top.c, VectorCandidate.cmp)
	return top.c, n, effort >= len(order), nil
}

// Auto takes an index only if what was measured of it is enough; what it does not take, and why, is in the answer, and the rows are then
// the exact ones. What a measurement says is what counting says.
func TestDF251Choice(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(251, 7))
	id := must2(s.TypedCreate(df244Schema(t, df251Schema(df251Dim)), "")).ID
	m := df251Rows{}
	for range 900 {
		x := df251Random(r, 300)
		m[x.key()] = x
	}
	root := df251Load(t, s, id, slices.Collect(maps.Values(m)), VectorLoad{}).Root
	rd := must2(s.TypedOpen(id, 0))
	defer rd.Close()
	x := &df251IVF{metric: "l2sq", t: rd, cells: make([][]df251Near, 16)}
	for range x.cells {
		x.pivots = append(x.pivots, df251Vec(r, df251Dim))
	}
	for _, k := range slices.Sorted(maps.Keys(m)) {
		if row := m[k]; row.Emb != nil {
			best := 0
			for i := range x.pivots {
				if df251Exact("l2sq", row.Emb, x.pivots[i]) < df251Exact("l2sq", row.Emb, x.pivots[best]) {
					best = i
				}
			}
			x.cells[best] = append(x.cells[best], df251Near{row: row})
		}
	}
	was := vqIndexes
	vqIndexes = func(a *vqAt, q *VectorQuery) ([]vqIndex, []string, error) { return []vqIndex{x}, nil, nil }
	defer func() { vqIndexes = was }()
	all := func(df251Row) bool { return true }
	q := VectorQuery{Version: 1, From: df251At(root), Field: "emb", K: 10}
	to := [][]float32{df251Vec(r, df251Dim), df251Vec(r, df251Dim)}
	q.Vectors = df251Asks(to...)
	ask := func(f func(*VectorQuery)) *VectorAnswers {
		t.Helper()
		q := q
		f(&q)
		a, err := s.VectorsQuery(t.Context(), &q)
		mustOK(t, err)
		if a.Stats.Mode == "exact" {
			for i, v := range to {
				if got, want := df251Hits(a.Hits[i]), df251Want(m.nearest("l2sq", v, q.K, all)); !q.Explain && !slices.Equal(got, want) {
					t.Fatalf("%v, want %v", got, want)
				}
			}
		}
		return a
	}
	if a := ask(func(*VectorQuery) {}); a.Stats.Mode != "exact" || len(a.Stats.Why) != 1 || !strings.Contains(a.Stats.Why[0], "not measured") {
		t.Fatalf("an index without a measurement: %+v", a.Stats)
	}
	var asks [][]byte
	var truth [][]VectorCandidate
	for range 60 {
		v := df251Vec(r, df251Dim)
		asks = append(asks, df251Bytes(v))
		var l []VectorCandidate
		for _, n := range m.nearest("l2sq", v, 12, all) {
			l = append(l, VectorCandidate{string(must2(rd.schema.Tuple([]TypedValue{TypedBytes(n.row.Tag), TypedInt(n.row.ID)}))), n.dist})
		}
		truth = append(truth, l)
	}
	x.table = must2(vqMeasure(t.Context(), x, asks, nil, truth, 10, []int{1, 2, 4, 8, 12, 16}, 1<<20))
	for i, e := range x.table {
		sum := 0.0
		for j, v := range asks {
			hits, _, _, _ := x.search(t.Context(), v, 10, e.Effort)
			n := 0
			for _, h := range hits {
				n += b2i(h.Distance <= truth[j][9].Distance)
			}
			sum += float64(n) / 10
		}
		if math.Abs(sum/60-e.Recall) > 1e-9 || e.Least >= e.Recall || e.Least < 0 || e.K != 10 || i > 0 && e.Recall < x.table[i-1].Recall {
			t.Fatalf("line %d: %+v, counted %g", i, e, sum/60)
		}
	}
	if x.table[0].Recall > 0.9 || x.table[len(x.table)-1].Recall != 1 {
		t.Fatalf("the table says nothing: %+v", x.table)
	}
	for _, want := range []float64{0, 0.3, 0.6, 0.9, 0.95} {
		a := ask(func(q *VectorQuery) { q.Recall, q.Explain = want, true })
		i := slices.IndexFunc(x.table, func(e VectorRecall) bool { return e.Least >= cmp.Or(want, vqRecall) })
		if i < 0 {
			if a.Stats.Mode != "exact" {
				t.Fatalf("recall %g, which no line reaches: %+v", want, a.Stats)
			}
		} else if a.Stats.Mode != "approx" || a.Stats.Effort != x.table[i].Effort || a.Stats.Recall != x.table[i].Recall {
			t.Fatalf("recall %g: %+v, want %+v", want, a.Stats, x.table[i])
		}
	}
	// Auto asks wider until the answer stays: with cells that are looked at one by one it gets to the end, or to the rows; approx does not.
	vqSettle = 1
	defer func() { vqSettle = 64 }()
	loose := ask(func(q *VectorQuery) { q.Recall, q.Mode = 0.1, "approx" })
	a := ask(func(q *VectorQuery) { q.Recall = 0.1 })
	if loose.Stats.Widened+loose.Stats.Instead > 0 || loose.Stats.Effort != 1 || loose.Stats.Complete || a.Stats.Widened == 0 || a.Stats.Compared <= loose.Stats.Compared {
		t.Fatalf("%+v, then %+v", loose.Stats, a.Stats)
	}
	for i, v := range to {
		if got, want := df251Hits(a.Hits[i]), df251Want(m.nearest("l2sq", v, 10, all)); a.Stats.Complete && !slices.Equal(got, want) {
			t.Fatalf("%v, want %v", got, want)
		}
	}
	if a := ask(func(q *VectorQuery) { q.Recall = 1 }); a.Stats.Mode != "exact" || !a.Stats.Complete {
		t.Fatalf("a recall of 1: %+v", a.Stats)
	}
	if a := ask(func(q *VectorQuery) { q.K = 11 }); a.Stats.Mode != "exact" {
		t.Fatalf("a k that was not measured: %+v", a.Stats)
	}
	if a := ask(func(q *VectorQuery) { q.Effort, q.Mode = 3, "approx" }); a.Stats.Mode != "approx" || a.Stats.Effort != 3 || a.Stats.Recall != 0 {
		t.Fatalf("an effort: %+v", a.Stats)
	}
	if a := ask(func(q *VectorQuery) { q.Explain = true; q.Recall = 0.5 }); a.Stats.Mode != "approx" || a.Stats.Compared != 0 || len(a.Hits[0]) != 0 {
		t.Fatalf("explain: %+v", a)
	}
	if a := ask(func(q *VectorQuery) { q.Mode = "exact" }); len(a.Stats.Why) != 0 {
		t.Fatalf("exact: %+v", a.Stats)
	}
	// With an expression an index gives rows of it alone, each at its exact distance.
	a = ask(func(q *VectorQuery) {
		q.Effort, q.Where = 4, &QueryExpr{Field: "n", Op: "lt", Value: json.RawMessage("7")}
	})
	for _, h := range a.Hits[0] {
		var k []any
		mustOK(t, json.Unmarshal(h.Key, &k))
		row := m[df251Row{Tag: k[0].(string), ID: int64(k[1].(float64))}.key()]
		if row.N < 0 || row.N >= 7 || math.Abs(h.Distance-df251Exact("l2sq", to[0], row.Emb)) > 1e-12 {
			t.Fatalf("%+v of %+v", h, row)
		}
	}
	x.wrong = string(must2(rd.schema.Tuple([]TypedValue{TypedBytes("nobody"), TypedInt(1)})))
	bad := q
	bad.Effort = 4
	if _, err := s.VectorsQuery(t.Context(), &bad); !errors.Is(err, errIndexCorrupt) {
		t.Fatalf("an index that names a row that is not there: %v", err)
	}
}

// The command: files in, questions, a correction, both generations, files out, the same files elsewhere.
func TestDF251CLI(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "zeros3")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	dir := t.TempDir()
	at := func(name string) string { return filepath.Join(dir, name) }
	run := func(ok bool, args ...string) (string, string) {
		t.Helper()
		c := exec.Command(bin, append([]string{args[0], args[1], "-store", at("S")}, args[2:]...)...)
		var out, errs bytes.Buffer
		c.Stdout, c.Stderr = &out, &errs
		if err := c.Run(); (err == nil) != ok {
			t.Fatalf("%q: %v %s", args, err, errs.String())
		}
		return out.String(), errs.String()
	}
	npy := func(name string, rows ...[]float32) string {
		b := arrayNpyHeader(arrayDType{kind: 'f', size: 4}, []int64{int64(len(rows)), 3})
		for _, v := range rows {
			if v == nil {
				v = []float32{float32(math.NaN()), float32(math.NaN()), float32(math.NaN())}
			}
			b = append(b, df251Bytes(v)...)
		}
		mustOK(t, os.WriteFile(at(name), b, 0o600))
		return at(name)
	}
	file := func(name, data string) string {
		mustOK(t, os.WriteFile(at(name), []byte(data), 0o600))
		return at(name)
	}
	create := func() string {
		var root RecordsRoot
		out, _ := run(true, "typed", "create", file("s.json", `{"key":["id"],"fields":[{"name":"id","type":"int64"},{"name":"t","type":"text"},{"name":"emb","type":"vector(float32,3)","optional":true}]}`))
		mustOK(t, json.Unmarshal([]byte(out), &root))
		return root.ID
	}
	id := create()
	csv, m := file("r.csv", "id,t\n3,c\n1,a\n2,\"b\"\n4,d\n"), npy("v.npy", []float32{0, 0, 3}, []float32{1, 0, 0}, []float32{0, 2, 0}, nil)
	out, _ := run(true, "vectors", "load", id, csv, "-vectors", m, "-field", "emb")
	if !strings.Contains(out, `"committed": true`) || !strings.Contains(out, `"generation": 2`) || strings.Contains(out, strings.Repeat("0", 64)+`",`+"\n"+`    "contents"`) {
		t.Fatal(out)
	}
	if out, _ = run(true, "vectors", "load", id, csv, "-vectors", m, "-field", "emb"); !strings.Contains(out, `"committed": false`) {
		t.Fatal(out)
	}
	_, msg := run(false, "vectors", "load", id, file("twice.jsonl", `{"id":5,"t":"x"}`+"\n"+`{"id":5,"t":"y"}`+"\n"))
	if !strings.Contains(msg, "twice") {
		t.Fatal(msg)
	}
	short := npy("short.npy", []float32{0, 0, 3})
	if _, msg = run(false, "vectors", "load", id, csv, "-vectors", short, "-field", "emb"); !strings.Contains(msg, "has 1 vectors") {
		t.Fatal(msg)
	}
	if out, _ = run(true, "vectors", "loads"); strings.TrimSpace(out) != "[]" {
		t.Fatalf("what is refused before it is sent: %s", out)
	}
	if _, msg = run(false, "vectors", "load", id, file("o.csv", "id,t\n1,x\n2,y\n"), "-vectors", short, "-field", "emb"); !strings.Contains(msg, "has 1 vectors") {
		t.Fatal(msg)
	}
	if _, msg = run(false, "vectors", "load", id, csv, "-vectors", npy("long.npy", nil, nil, nil, nil, nil), "-field", "emb"); !strings.Contains(msg, "more vectors") {
		t.Fatal(msg)
	}
	var loads []VectorLoading
	out, _ = run(true, "vectors", "loads", id)
	mustOK(t, json.Unmarshal([]byte(out), &loads))
	for _, l := range loads {
		run(true, "vectors", "drop", l.Stage)
	}
	if out, _ = run(true, "vectors", "loads"); len(loads) == 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("%v, then %s", loads, out)
	}
	run(true, "vectors", "load", id, file("fix.jsonl", `{"id":1}`+"\n"), "-vectors", npy("fix.npy", []float32{0, 0, 2}), "-field", "emb", "-op", "update", "-expect", "2")
	out, msg = run(true, "vectors", "query", id, "-field", "emb", "-vector", "[0,0,2.5]", "-k", "2", "-gen", "2", "-against", "3")
	if want := `{"query":0,"key":[3],"distance":0.25,"row":{"id":3,"t":"c"}}
{"query":0,"key":[1],"distance":7.25,"row":{"id":1,"t":"a"}}
{"query":0,"same":1,"moved":[{"key":[1],"distance":0.25,"row":{"id":1,"t":"a"}}]}
`; out != want || !strings.Contains(msg, `"complete":true`) {
		t.Fatalf("%s%s", out, msg)
	}
	out, _ = run(true, "vectors", "query", id, "-field", "emb", "-like", "[2]", "-where", `{"field":"t","op":"ne","value":"c"}`, "-select", "t", "-metric", "cosine")
	if out != `{"query":0,"key":[1],"distance":1,"row":{"t":"a"}}`+"\n" {
		t.Fatal(out)
	}
	run(false, "vectors", "query", id, "-field", "emb")
	// Out by section 16zz10, and in again: the same map.
	run(true, "typed", "export-vectors", id, "emb", at("o.npy"), "-rows", at("o.jsonl"), "-gen", "2")
	again := create()
	run(true, "vectors", "load", again, at("o.jsonl"), "-vectors", at("o.npy"), "-field", "emb", "-part", "1")
	run(true, "vectors", "load", again, file("rest.csv", "id,t\n4,d\n"), "-op", "insert")
	s := must2(OpenStore(at("S")))
	defer s.Close()
	if must2(s.RecordsRootAt(again, 0)).Contents() != must2(s.RecordsRootAt(id, 2)).Contents() {
		t.Fatal("what was exported came back otherwise")
	}
}

// Below an owner's prefix a load, its stage and a question are the owner's alone.
func TestDF251Owners(t *testing.T) {
	s := newTestStore(t)
	cfg := df145Serve(t, s)
	df231Owner(t, s, "one")
	df231Owner(t, s, "two")
	a, b := df231At(cfg, "one"), df231At(cfg, "two")
	call := func(c syncClientConfig, op string, q url.Values, body []byte, want int) []byte {
		t.Helper()
		method, name, _ := strings.Cut(op, " ")
		resp, data, err := c.signAndDo(t.Context(), method, zeros3RecordsPrefix+name+"?"+q.Encode(), body, nil)
		mustOK(t, err)
		if resp.StatusCode != want {
			t.Fatalf("%s: %d %s", op, resp.StatusCode, data)
		}
		return data
	}
	var root struct{ ID string }
	mustOK(t, json.Unmarshal(call(a, "POST typed/create", nil, []byte(df251Schema(df251Dim)), 200), &root))
	on := url.Values{"id": {root.ID}}
	load := []byte(`{"to":"","base":0,"commitment":"","op":"put","field":"emb","source":"x","rows":0,"inserted":0,"updated":0,"unchanged":0}`)
	call(b, "POST vectors/load", on, load, 404)
	var at VectorLoading
	mustOK(t, json.Unmarshal(call(a, "POST vectors/load", on, load, 200), &at))
	stage := url.Values{"id": {at.Stage}}
	part := must2(df251Part(0, []df251Row{{Tag: "a", ID: 1, Emb: []float32{1, 2, 3, 4, 5}}, {Tag: "a", ID: 2, N: 3}}, false).encode())
	call(b, "POST vectors/part", stage, part, 404)
	call(a, "POST vectors/part", stage, part[:len(part)-1], 400)
	call(a, "POST vectors/part", stage, part, 200)
	if got := call(b, "GET vectors/loads", nil, nil, 200); string(bytes.TrimSpace(got)) != "[]" {
		t.Fatalf("another's loads: %s", got)
	}
	if got := call(a, "GET vectors/loads", on, nil, 200); !bytes.Contains(got, []byte(at.Stage)) {
		t.Fatalf("the owner's loads: %s", got)
	}
	stage.Set("rows", "2")
	call(b, "POST vectors/commit", stage, nil, 404)
	call(b, "POST vectors/drop", url.Values{"id": {at.Stage}}, nil, 404)
	call(a, "POST vectors/commit", stage, nil, 200)
	call(a, "POST vectors/commit", stage, nil, 404)
	ask := []byte(`{"version":1,"from":{"id":"` + root.ID + `"},"field":"emb","k":2,"vectors":[[1,2,3,4,4]]}`)
	call(b, "POST vectors/query", nil, ask, 404)
	if got := call(a, "POST vectors/query", nil, ask, 200); !bytes.Contains(got, []byte(`"hits":[[{"key":["a",1],"distance":1,`)) {
		t.Fatalf("%s", got)
	}
	call(a, "POST vectors/query", nil, []byte(`{"version":1,"k":1,"x":1}`), 400)
}

// Loads, readers of the head and of a held generation, questions, and online maintenance at once: a reader sees a whole load or none of it.
func TestDF251Beside(t *testing.T) {
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	id := must2(s.TypedCreate(df244Schema(t, df251Schema(df251Dim)), "")).ID
	const rows = 120
	wave := func(n int) (out []df251Row) { // every row of a wave has its number
		for i := range rows {
			out = append(out, df251Row{Tag: "a", ID: int64(i), N: int64(n), Emb: []float32{float32(n), float32(i), 0, 0, 1}, Body: strings.Repeat(fmt.Sprint(n%10), 200+i*10)})
		}
		return out
	}
	df251Load(t, s, id, wave(0), VectorLoad{})
	held := must2(s.TypedOpen(id, 0))
	defer held.Close()
	stop := make(chan struct{})
	fail := make(chan error, 8)
	var bg sync.WaitGroup
	loop := func(f func() error) {
		bg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				if err := f(); err != nil {
					fail <- err
					return
				}
			}
		})
	}
	last := int64(0)
	loop(func() error { // one answer is of one wave, and waves only go on
		a, err := s.VectorsQuery(t.Context(), &VectorQuery{Version: 1, From: RecordsAt{ID: id}, Field: "emb", K: rows + 1, Vectors: df251Asks(make([]float32, 5)), Select: []string{"n"}})
		if err != nil {
			return err
		}
		if len(a.Hits[0]) != rows {
			return fmt.Errorf("%d rows", len(a.Hits[0]))
		}
		var x struct{ N int64 }
		json.Unmarshal(a.Hits[0][0].Row, &x)
		for _, h := range a.Hits[0] {
			if string(h.Row) != string(a.Hits[0][0].Row) {
				return fmt.Errorf("waves %s and %s in one answer", h.Row, a.Hits[0][0].Row)
			}
		}
		if x.N < last {
			return fmt.Errorf("wave %d after %d", x.N, last)
		}
		last = x.N
		return nil
	})
	loop(func() error {
		n := 0
		_, err := held.Scan(TypedScan{Fields: []string{"n", "body", "emb"}}, func(r *TypedRow) error { n += b2i(r.Values[0].Int() == 0); return nil })
		if err == nil && n != rows {
			err = fmt.Errorf("the held generation has %d of its rows", n)
		}
		return err
	})
	loop(func() error {
		if rep, err := s.maintainOnline(t.Context(), b4Opts()); err != nil && !errors.Is(err, errMaintWait) {
			return fmt.Errorf("%w %+v", err, rep.Issues)
		}
		s.purgeReadCaches()
		return nil
	})
	for n := 1; n <= 25 && len(fail) == 0; n++ {
		w := wave(n)
		at := must2(s.VectorLoadBegin(VectorLoad{To: id, Op: "put", Field: "emb", Source: fmt.Sprint(n), Replace: n%2 == 0}))
		for i := 0; i < rows; i += 50 {
			must2(s.VectorLoadPart(at.Stage, df251Part(int64(i), w[i:min(i+50, rows)], false)))
		}
		must2(s.VectorLoadCommit(t.Context(), at.Stage, rows, "", nil))
		must2(s.RecordsRetain(id, 2))
	}
	close(stop)
	bg.Wait()
	close(fail)
	for err := range fail {
		t.Fatal(err)
	}
	must2(s.TypedCheck(id, 0))
	if v := must2(s.Verify(true)); !v.OK() {
		t.Fatalf("verify: %+v", v.Issues)
	}
}

func df251Islands(r *rand.Rand, n int) (out []df251Row) { // rows around some points
	var at [][]float32
	for range 12 {
		at = append(at, []float32{r.Float32() * 9, r.Float32() * 9, r.Float32() * 9, r.Float32() * 9, r.Float32() * 9})
	}
	for i := range n {
		x := df251Row{Tag: "a", ID: int64(i), N: int64(r.IntN(20))}
		if i%40 > 0 {
			x.Emb = slices.Clone(at[r.IntN(len(at))])
			for j := range x.Emb {
				x.Emb[j] += r.Float32()
			}
		}
		out = append(out, x)
	}
	return out
}

func df251Map(l []df251Row) df251Rows {
	m := df251Rows{}
	for _, x := range l {
		m[x.key()] = x
	}
	return m
}

// The course of an application: a load, an index that is measured, questions; a correction that the index goes on with; both generations asked;
// a change that leaves the index behind, which costs time and no rows; a refresh, an interrupted build, a rebuild; the whole in an archive elsewhere,
// where answers and exact distances are the same; the index taken away.
func TestDF251Course(t *testing.T) {
	df249Set(t, &vtOnly, "walk") // what follows is of the graph; of so few rows mode auto has nearer ways (DF255)
	flat := annFlat
	annFlat = 200
	defer func() { annFlat = flat }()
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(251, 9))
	id := must2(s.TypedCreate(df244Schema(t, df251Schema(df251Dim)), "")).ID
	rows := df251Islands(r, 1500)
	one := df251Load(t, s, id, rows, VectorLoad{}).Root
	ix := must2(s.VectorIndexCreate(t.Context(), id, &VectorIndexBuild{Field: "emb", Tune: VectorTune{Sample: 60}}))
	if !ix.Ready || !ix.Head || !ix.Measured || ix.Rows != 1500-38 || len(ix.Recall) == 0 || ix.Recall[len(ix.Recall)-1].Recall < 0.99 || ix.Recall[0].Questions != 60 || !slices.Equal(ix.Answers, []uint64{one.Gen}) {
		t.Fatalf("%+v", ix)
	}
	asks := [][]float32{rows[7].Emb, rows[90].Emb, {1, 2, 3, 4, 5}, {9, 0, 9, 0, 9}}
	models := map[uint64]df251Rows{one.Gen: df251Map(rows)}
	ask := func(s *Store, root *RecordsRoot, f func(*VectorQuery), keep func(df251Row) bool) *VectorAnswers {
		t.Helper()
		q := VectorQuery{Version: 1, From: df251At(root), Field: "emb", K: 8, Vectors: df251Asks(asks...), Recall: 0.8}
		f(&q)
		a := must2(s.VectorsQuery(t.Context(), &q))
		if keep == nil {
			keep = func(df251Row) bool { return true }
		}
		found, all := 0, 0
		for i, v := range asks {
			want := df251Want(models[root.Gen].nearest("l2sq", v, q.K, keep))
			got := df251Hits(a.Hits[i])
			if a.Stats.Complete && !slices.Equal(got, want) {
				t.Fatalf("%+v: a complete answer\n%v, want\n%v", a.Stats, got, want)
			}
			for _, h := range a.Hits[i] { // what is shown is true, whoever found it
				var k []any
				mustOK(t, json.Unmarshal(h.Key, &k))
				row, ok := models[root.Gen][df251Row{Tag: k[0].(string), ID: int64(k[1].(float64))}.key()]
				if !ok || !keep(row) || h.Distance != df251Exact("l2sq", v, row.Emb) {
					t.Fatalf("%+v is not in the answer to %+v", h, q)
				}
			}
			for _, w := range want {
				found += b2i(slices.Contains(got, w))
			}
			all += len(want)
		}
		if 10*found < 8*all {
			t.Fatalf("%+v: %d of %d of the nearest rows", a.Stats, found, all)
		}
		return a
	}
	none := func(*VectorQuery) {}
	if a := ask(s, one, none, nil); a.Stats.Mode != "approx" || a.Stats.Recall < 0.8 || !strings.HasPrefix(a.Stats.Index, ix.ID) {
		t.Fatalf("%+v", a.Stats)
	}
	// A correction with the index: it answers for the new generation from its first moment, and for the one before.
	fixed := slices.Clone(rows[100:160])
	for i := range fixed {
		fixed[i].Emb = []float32{9, 0, 9, 0, 9 + float32(i)/8}
	}
	load := df251Load(t, s, id, fixed, VectorLoad{Op: "update"})
	if got := must2(s.VectorIndexes(id)); got[0].Head {
		t.Fatalf("an index that nobody named went on: %+v", got[0])
	}
	two := load.Root
	m := maps.Clone(models[one.Gen])
	maps.Copy(m, df251Map(fixed))
	models[two.Gen] = m
	if a := ask(s, two, none, nil); a.Stats.Mode != "exact" || len(a.Stats.Why) != 1 || !strings.Contains(a.Stats.Why[0], "answers for this generation") {
		t.Fatalf("an index that is behind: %+v", a.Stats)
	}
	if _, err := s.VectorsQuery(t.Context(), &VectorQuery{Version: 1, From: df251At(two), Field: "emb", K: 1, Vectors: df251Asks(asks[0]), Mode: "approx"}); !errors.Is(err, errIndexStale) {
		t.Fatalf("an approximate answer without an index: %v", err)
	}
	if x := must2(s.VectorIndexRefresh(t.Context(), ix.ID, 0, false)); !x.Head || !slices.Equal(x.Answers, []uint64{one.Gen, two.Gen}) || !x.Measured {
		t.Fatalf("%+v", x)
	}
	moved := ask(s, one, func(q *VectorQuery) { q.Against = two.Gen }, nil)
	if moved.Stats.Mode != "approx" || moved.AgStats.Mode != "approx" || len(moved.Moved[3].Came) < 6 || len(moved.Moved[2].Came) > 2 {
		t.Fatalf("%+v %+v", moved.AgStats, moved.Moved)
	}
	again := slices.Clone(rows[200:230])
	for i := range again {
		again[i].N, again[i].Emb = 3, nil // the numbers alone: no vector moves
	}
	l := VectorLoad{To: id, Op: "update", Source: "numbers"}
	at := must2(s.VectorLoadBegin(l))
	must2(s.VectorLoadPart(at.Stage, df251Part(0, again, true)))
	first := -1 // whether the index answers when the generation has just got its name
	withTestHook(t, func(p string) {
		if p == hookRootTxnSynced {
			first = b2i(must2(s.VectorIndexes(id))[0].Head)
		}
	})
	res := must2(s.VectorLoadCommit(t.Context(), at.Stage, 30, "", []string{"all"}))
	testHook = nil
	if first != 1 {
		t.Fatalf("a generation came before its index: %d", first)
	}
	three := res.Root
	m = maps.Clone(m)
	for _, x := range again {
		x.Emb = m[x.key()].Emb
		m[x.key()] = x
	}
	models[three.Gen] = m
	if x := must2(s.VectorIndexes(id))[0]; !x.Head || len(res.Behind) > 0 || x.Source != three.Gen || x.Dead != 59 {
		t.Fatalf("the index did not go on with the load: %+v %v", x, res.Behind)
	}
	// With an expression: the index or the rows, and then only selected ones.
	for _, n := range []int64{1, 3, 15} {
		keep := func(x df251Row) bool { return x.N >= 0 && x.N < n }
		a := ask(s, three, func(q *VectorQuery) {
			q.Where = &QueryExpr{Field: "n", Op: "lt", Value: json.RawMessage(fmt.Sprint(n))}
		}, keep)
		if a.Stats.Mode != "exact" || !a.Stats.Complete || a.Stats.Index != "" { // so few rows are all measured
			t.Fatalf("%+v", a.Stats)
		}
	}
	dear, node, link := nearExact, nearNodePrice, nearLinkPrice
	nearExact, nearNodePrice, nearLinkPrice = 0, 0, 0
	walked := ask(s, three, func(q *VectorQuery) {
		q.Where = &QueryExpr{Field: "n", Op: "lt", Value: json.RawMessage("15")}
	}, func(x df251Row) bool { return x.N >= 0 && x.N < 15 })
	if nearExact, nearNodePrice, nearLinkPrice = dear, node, link; walked.Stats.Mode != "approx" || walked.Stats.Complete || walked.Stats.Recall != 0 {
		t.Fatalf("a walk with an expression: %+v", walked.Stats)
	}
	like := must2(s.VectorsQuery(t.Context(), &VectorQuery{Version: 1, From: df251At(three), Field: "emb", K: 3, Like: []json.RawMessage{json.RawMessage(`["a",7]`)}, Recall: 0.8}))
	if like.Stats.Mode != "approx" || len(like.Hits[0]) != 3 || slices.ContainsFunc(like.Hits[0], func(h VectorHit) bool { return string(h.Key) == `["a",7]` }) {
		t.Fatalf("%+v", like)
	}
	// Readers and writers of both kinds of index in one decision.
	byN := must2(s.IndexCreate(IndexDef{Source: id, Fields: []IndexField{{Path: "n"}}}, IndexRefreshOptions{})).ID
	x := df251Row{Tag: "a", ID: 9000, N: 4, Emb: []float32{1, 2, 3, 4, 5}}
	at = must2(s.VectorLoadBegin(VectorLoad{To: id, Op: "insert", Field: "emb", Source: "one"}))
	must2(s.VectorLoadPart(at.Stage, df251Part(0, []df251Row{x}, false)))
	four := must2(s.VectorLoadCommit(t.Context(), at.Stage, 1, "", []string{ix.ID, byN})).Root
	m = maps.Clone(m)
	m[x.key()] = x
	models[four.Gen] = m
	must2(s.IndexFor(byN, four)).Close()
	if a := ask(s, four, none, nil); a.Stats.Mode != "approx" || string(a.Hits[2][0].Key) != `["a",9000]` {
		t.Fatalf("%+v", a)
	}
	// Elsewhere: an archive of everything. The rows, the index and what was measured are there.
	name := filepath.Join(t.TempDir(), "a.zsa")
	f := must2(os.Create(name))
	must2(writeArchive(s, nil, must2(s.archiveSelect(true, nil, nil)), f, archiveOptions{codec: archLZMA}))
	mustOK(t, f.Close())
	d := t.TempDir()
	must2(importArchiveFiles(d, []string{name}, nil))
	y := must2(OpenStore(d))
	defer y.Close()
	for _, root := range []*RecordsRoot{one, two, three, four} {
		a, b := ask(s, root, none, nil), ask(y, root, none, nil)
		a.Stats, b.Stats = VectorFound{Mode: a.Stats.Mode}, VectorFound{Mode: b.Stats.Mode}
		if got, want := must2(json.Marshal(b)), must2(json.Marshal(a)); !bytes.Equal(got, want) {
			t.Fatalf("generation %d elsewhere:\n%s\n%s", root.Gen, got, want)
		}
	}
	if c := must2(y.AnnVerify(ix.ID, 0)); len(c.Problems) > 0 {
		t.Fatalf("%+v", c)
	}
	// A build that stops: what is there says so, answers nothing, and a refresh makes it.
	stop := errors.New("stop")
	func() {
		defer func() {
			testHook = nil
			if e := recover(); e != stop {
				t.Fatalf("%v", e)
			}
		}()
		withTestHook(t, func(p string) {
			if p == hookIndexStep {
				panic(stop)
			}
		})
		y.VectorIndexCreate(t.Context(), id, &VectorIndexBuild{Field: "emb", Metric: "cosine"})
	}()
	mustOK(t, y.Close())
	y = must2(OpenStore(d))
	var half string
	for _, x := range must2(y.VectorIndexes(id)) {
		if !x.Ready {
			half = x.ID
		}
	}
	if a := must2(y.VectorsQuery(t.Context(), &VectorQuery{Version: 1, From: df251At(four), Field: "emb", Metric: "cosine", K: 2, Vectors: df251Asks(asks[2])})); half == "" || a.Stats.Mode != "exact" || len(a.Stats.Why) != 2 {
		t.Fatalf("%q %+v", half, a.Stats)
	}
	if x := must2(y.VectorIndexRefresh(t.Context(), half, 0, false)); !x.Ready || !x.Head || x.Measured {
		t.Fatalf("%+v", x)
	}
	if x := must2(y.VectorIndexMeasure(t.Context(), half, VectorTune{K: 5, Vectors: df251Asks(asks...)})); !x.Measured || x.Recall[0].Questions != 4 || x.Recall[0].K != 5 {
		t.Fatalf("%+v", x)
	}
	// Made anew behind this section's back, what was measured of the build before says nothing.
	must2(y.AnnRefresh(ix.ID, AnnRefreshOptions{Rebuild: true}))
	if a := ask(y, four, none, nil); a.Stats.Mode != "exact" || !strings.Contains(strings.Join(a.Stats.Why, " "), "not measured") || must2(y.VectorIndexes(id))[0].Measured {
		t.Fatalf("%+v", a.Stats)
	}
	// Made anew it is measured anew; taken away, answers are those of the rows.
	if x := must2(y.VectorIndexRefresh(t.Context(), ix.ID, 0, true)); !x.Measured || x.Dead != 0 || x.Recall[0].Questions != 60 {
		t.Fatalf("%+v", x)
	}
	mustOK(t, y.VectorIndexDrop(ix.ID))
	if err := y.VectorIndexDrop(id); !errors.Is(err, errNoAnn) {
		t.Fatalf("dropping a collection as an index: %v", err)
	}
	if a := ask(y, four, none, nil); a.Stats.Mode != "exact" {
		t.Fatalf("%+v", a.Stats)
	}
	if v := must2(y.Verify(true)); !v.OK() {
		t.Fatalf("verify: %+v", v.Issues)
	}
}
