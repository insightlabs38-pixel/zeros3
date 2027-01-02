//go:build df260lab

package main

// Lab of DF260: one graph and the same changes in several forms. Data: testing-harnesses/deep-frontier/DF260/code/data.py.
//   GPH_LAB=DIR GPH_ARMS=graph,graph2,rows,byid,adj GPH_EDGES=N GPH_STEPS=N go test -tags df260lab -run TestDF260Lab -v

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type labEl struct {
	side     int
	id       uint64
	key, lab string // label or type
	from, to uint64
	props    json.RawMessage
}

type labStep struct {
	ops []GraphOp
	els []labEl
	del int64 // a vertex that goes with its edges; -1: none
}

// labArm is a form of a graph.
type labArm interface {
	load(t *testing.T, s *Store, schema *GraphSchema, els []labEl)
	step(t *testing.T, s *Store, x *labStep)
	byKey(s *Store, key string, id uint64) int
	edge(s *Store, e *labEl) int
	out(s *Store, v uint64) int
	in(s *Store, v uint64) int
	check(s *Store) (v, e int)
	ids() []string
}

// ---- section 16zz22
type labGraph struct{ id string }

func (a *labGraph) ids() []string { return []string{a.id} }
func (a *labGraph) load(t *testing.T, s *Store, schema *GraphSchema, els []labEl) {
	a.id = must2(s.GraphCreate(schema, "")).ID
	i := 0
	res, err := s.GraphLoad(t.Context(), a.id, func() (*GraphItem, error) {
		if i == len(els) {
			return nil, nil
		}
		e := &els[i]
		i++
		g := &GraphElement{ID: &e.id, Key: e.key, Properties: e.props}
		if e.side == 0 {
			g.Labels = &[]string{e.lab}
			if e.lab == "" {
				g.Labels = nil
			}
			return &GraphItem{Vertex: g}, nil
		}
		g.Type, g.From, g.To = e.lab, GraphID(e.from), GraphID(e.to)
		return &GraphItem{Edge: g}, nil
	}, GraphLoadOptions{})
	mustOK(t, err)
	t.Logf("    load: spilled %d, budget used %d", res.Spilled, res.Peak)
}
func (a *labGraph) step(t *testing.T, s *Store, x *labStep) {
	_, err := s.GraphCommit(a.id, &GraphBatch{Ops: x.ops})
	mustOK(t, err)
}
func (a *labGraph) with(s *Store, fn func(g *GraphReader) int) int {
	g, err := s.GraphOpen(a.id, 0)
	if err != nil {
		panic(err)
	}
	defer g.Close()
	return fn(g)
}
func (a *labGraph) byKey(s *Store, key string, _ uint64) int {
	return a.with(s, func(g *GraphReader) int {
		id, _, _ := g.VertexByKey(key)
		v, ok, _ := g.Vertex(id, nil)
		return b2i(ok && v.Key == key)
	})
}
func (a *labGraph) edge(s *Store, e *labEl) int {
	return a.with(s, func(g *GraphReader) int {
		x, ok, _ := g.Edge(e.id, nil)
		return b2i(ok && x.From == e.from && x.To == e.to)
	})
}

// labBare: only the other ends are wanted.
var labBare bool

func (a *labGraph) adj(s *Store, v uint64, d GraphDirection) int {
	return a.with(s, func(g *GraphReader) int {
		n := 0
		if err := g.Adjacent(v, GraphAdjacency{Dir: d, GraphScan: GraphScan{Bare: labBare}}, func(e *GraphEdge, _ string) error {
			n += b2i((d == GraphOut) == (e.From == v) || g.Undirected(e.Type))
			return nil
		}); err != nil {
			panic(err)
		}
		return n
	})
}
func (a *labGraph) out(s *Store, v uint64) int { return a.adj(s, v, GraphOut) }
func (a *labGraph) in(s *Store, v uint64) int  { return a.adj(s, v, GraphIn) }
func (a *labGraph) check(s *Store) (v, e int) {
	a.with(s, func(g *GraphReader) int {
		g.Vertices(GraphScan{}, func(*GraphVertex) error { v++; return nil })
		g.Edges(GraphScan{}, func(*GraphEdge) error { e++; return nil })
		return 0
	})
	return v, e
}

// ---- two typed collections and their indexes, changed in one transaction
type labRows struct {
	v, e, vk, ef, et string
}

func (a *labRows) ids() []string { return []string{a.v, a.e, a.vk, a.ef, a.et} }

func labRow(e *labEl, deleted bool) json.RawMessage {
	if deleted {
		return fmt.Appendf(nil, `{"op":"delete","key":[%d]}`, e.id)
	}
	b := fmt.Appendf(nil, `{"op":"insert","row":{"_id":%d,`, e.id)
	if e.side == 0 {
		k, _ := json.Marshal(e.key)
		b = fmt.Appendf(b, `"_key":%s,"_label":%q`, k, e.lab)
	} else {
		b = fmt.Appendf(b, `"_from":%d,"_type":%q,"_to":%d`, e.from, e.lab, e.to)
	}
	if len(e.props) > 2 {
		b = append(append(b, ','), e.props[1:len(e.props)-1]...)
	}
	return append(b, "}}"...)
}

func (a *labRows) load(t *testing.T, s *Store, schema *GraphSchema, els []labEl) {
	make1 := func(own string, props []typedFieldJSON) string {
		var l []string
		for _, p := range props {
			l = append(l, fmt.Sprintf(`{"name":%q,"type":%q,"optional":true}`, p.Name, p.Type))
		}
		x := &TypedSchema{}
		mustOK(t, x.UnmarshalJSON([]byte(`{"fields":[{"name":"_id","type":"uint64"},`+strings.Join(append([]string{own}, l...), ",")+`],"key":["_id"]}`)))
		return must2(s.TypedCreate(x, "")).ID
	}
	a.v = make1(`{"name":"_key","type":"text"},{"name":"_label","type":"text"}`, schema.VertexProperties)
	a.e = make1(`{"name":"_from","type":"uint64"},{"name":"_type","type":"text"},{"name":"_to","type":"uint64"}`, schema.EdgeProperties)
	for side, id := range []string{a.v, a.e} {
		b := &TypedBatch{}
		flush := func() {
			if len(b.Raw) > 0 {
				_, err := s.TypedCommit(id, b)
				mustOK(t, err)
				b = &TypedBatch{}
			}
		}
		for i := range els {
			if els[i].side == side {
				if b.Raw = append(b.Raw, labRow(&els[i], false)); len(b.Raw) == 100_000 {
					flush()
				}
			}
		}
		flush()
		must2(s.RecordsRetain(id, 1))
	}
	ix := func(src string, fields ...string) string {
		d := IndexDef{Source: src}
		for _, f := range fields {
			d.Fields = append(d.Fields, IndexField{Path: f})
		}
		id := must2(s.IndexCreate(d, IndexRefreshOptions{})).Root.ID
		must2(s.RecordsRetain(id, 1))
		return id
	}
	a.vk, a.ef, a.et = ix(a.v, "_key"), ix(a.e, "_from", "_type", "_to"), ix(a.e, "_to", "_type", "_from")
}
func (a *labRows) step(t *testing.T, s *Store, x *labStep) {
	v, e := &TypedBatch{}, &TypedBatch{}
	for i := range x.els {
		l := &x.els[i]
		if l.side == 0 {
			v.Raw = append(v.Raw, labRow(l, false))
		} else {
			e.Raw = append(e.Raw, labRow(l, false))
		}
	}
	if x.del >= 0 {
		v.Raw = append(v.Raw, labRow(&labEl{id: uint64(x.del)}, true))
		seen := map[uint64]bool{}
		for _, ix := range []string{a.ef, a.et} {
			a.sel(s, ix, a.e, IndexInt(false, uint64(x.del)), func(key string) {
				id, _, _ := gphTakeID(key)
				if !seen[id] {
					seen[id] = true
					e.Raw = append(e.Raw, labRow(&labEl{id: id, side: 1}, true))
				}
			})
		}
	}
	q := TransactionRequest{}
	if len(v.Raw) > 0 {
		q.Roots = append(q.Roots, TransactionRoot{Records: a.v, Typed: v, Indexes: []string{a.vk}})
	}
	if len(e.Raw) > 0 {
		q.Roots = append(q.Roots, TransactionRoot{Records: a.e, Typed: e, Indexes: []string{a.ef, a.et}})
	}
	_, err := s.Transact(t.Context(), q)
	mustOK(t, err)
}
func (a *labRows) sel(s *Store, ix, src string, v IndexValue, fn func(key string)) {
	if _, err := s.IndexSelect(testingContext, ix, 0, IndexQuery{Eq: []IndexValue{v}, Values: !labBare}, func(e IndexEntry) error { fn(e.Key); return nil }); err != nil {
		panic(err)
	}
}
func (a *labRows) byKey(s *Store, key string, _ uint64) (n int) {
	a.sel(s, a.vk, a.v, IndexText(key), func(string) { n++ })
	return n
}
func (a *labRows) edge(s *Store, e *labEl) int {
	r, err := s.TypedOpen(a.e, 0)
	if err != nil {
		panic(err)
	}
	defer r.Close()
	x, ok, _ := r.Get([]TypedValue{TypedUint(e.id)}, nil, false)
	return b2i(ok && x.Values[1].Uint() == e.from)
}
func (a *labRows) out(s *Store, v uint64) (n int) {
	a.sel(s, a.ef, a.e, IndexInt(false, v), func(string) { n++ })
	return n
}
func (a *labRows) in(s *Store, v uint64) (n int) {
	a.sel(s, a.et, a.e, IndexInt(false, v), func(string) { n++ })
	return n
}
func (a *labRows) check(s *Store) (v, e int) {
	return int(must2(s.RecordsRootAt(a.v, 0)).Rows), int(must2(s.RecordsRootAt(a.e, 0)).Rows)
}

// ---- one map with edges in the order of their IDs and two lists of keys: the other layout of partitions. Rows are JSON's length of the graph's: the same bytes of values.
type labByID struct {
	id string
	d  *gphDef
}

func (a *labByID) ids() []string { return []string{a.id} }
func (a *labByID) records(e *labEl) []RecordOp {
	put := func(k string, v []byte) RecordOp { return RecordOp{Op: "put", Key: k, Value: v} }
	cells, err := a.d.cells(e.side, &GraphElement{Properties: e.props})
	if err != nil {
		panic(err)
	}
	vals := make([]TypedValue, len(a.d.side[e.side].vals))
	if err := a.d.set(e.side, vals, cells); err != nil {
		panic(err)
	}
	var labels []uint32
	if e.side == 0 && e.lab != "" {
		labels = []uint32{a.d.label[e.lab]}
	}
	val, large, err := a.d.encode(e.side, labels, e.key, vals, nil)
	if err != nil {
		panic(err)
	}
	var out []RecordOp
	key := gphVertexKey(e.id)
	if e.side == 1 {
		l := gphLink{from: e.from, to: e.to, id: e.id, typ: a.d.typ[e.lab]}
		key = gphPlaceKey(e.id)
		val = append(l.ends(), val...)
		out = append(out, put(l.key(), nil), put(l.in(), nil))
	} else if e.key != "" {
		out = append(out, put(gphNameKey(0, e.key), gphAppendID(nil, e.id)))
	}
	for _, l := range large {
		out = append(out, put(typedLargeKey(l.id, key), l.v.B))
	}
	return append(out, put(key, val))
}
func (a *labByID) load(t *testing.T, s *Store, schema *GraphSchema, els []labEl) {
	a.d = must2(schema.def())
	a.id = must2(s.RecordsCreate("")).ID
	var ops []RecordOp // all at once: a load in order, as the graph's
	for i := range els {
		ops = append(ops, a.records(&els[i])...)
	}
	slices.SortFunc(ops, func(x, y RecordOp) int { return strings.Compare(x.Key, y.Key) })
	for c := range slices.Chunk(ops, recBatchOps) {
		_, err := s.RecordsCommit(a.id, &RecordBatch{Ops: c})
		mustOK(t, err)
	}
	must2(s.RecordsRetain(a.id, 1))
}
func (a *labByID) step(t *testing.T, s *Store, x *labStep) {
	b := &RecordBatch{}
	for i := range x.els {
		b.Ops = append(b.Ops, a.records(&x.els[i])...)
	}
	if x.del >= 0 {
		rd := must2(s.RecordsOpen(a.id, 0))
		drop := func(k string) { b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: k}) }
		v, _, err := rd.Get(gphVertexKey(uint64(x.del)))
		mustOK(t, err)
		_, key, _, _ := gphTakeHead(0, v, nil)
		drop(gphVertexKey(uint64(x.del)))
		drop(gphNameKey(0, key))
		for _, p := range []string{gphPartEdge, gphPartIn} {
			must2(rd.Scan(RecordsScan{Prefix: string(gphAppendID([]byte(p), uint64(x.del)))}, func(r Record) error {
				l, _ := gphLinkOf(r.Key)
				if p == gphPartEdge || l.from != l.to {
					drop(l.key())
					drop(l.in())
					drop(gphPlaceKey(l.id))
				}
				return nil
			}))
		}
		rd.Close()
	}
	_, err := s.RecordsCommit(a.id, b)
	mustOK(t, err)
}
func (a *labByID) with(s *Store, fn func(rd *RecordsReader) int) int {
	rd, err := s.RecordsOpen(a.id, 0)
	if err != nil {
		panic(err)
	}
	defer rd.Close()
	return fn(rd)
}
func (a *labByID) byKey(s *Store, key string, id uint64) int {
	return a.with(s, func(rd *RecordsReader) int {
		b, _, _ := rd.Get(gphNameKey(0, key))
		at, _, _ := gphTakeID(string(b))
		_, ok, _ := rd.Get(gphVertexKey(at))
		return b2i(ok && at == id)
	})
}
func (a *labByID) edge(s *Store, e *labEl) int {
	return a.with(s, func(rd *RecordsReader) int { _, ok, _ := rd.Get(gphPlaceKey(e.id)); return b2i(ok) })
}
func (a *labByID) adj(s *Store, v uint64, part string) int {
	return a.with(s, func(rd *RecordsReader) int {
		n := 0
		rd.Scan(RecordsScan{Prefix: string(gphAppendID([]byte(part), v))}, func(r Record) error {
			l, _ := gphLinkOf(r.Key)
			ok := labBare
			if !ok {
				_, ok, _ = rd.Get(gphPlaceKey(l.id)) // where its properties are
			}
			n += b2i(ok)
			return nil
		})
		return n
	})
}
func (a *labByID) out(s *Store, v uint64) int { return a.adj(s, v, gphPartEdge) }
func (a *labByID) in(s *Store, v uint64) int  { return a.adj(s, v, gphPartIn) }
func (a *labByID) check(s *Store) (v, e int) {
	a.with(s, func(rd *RecordsReader) int {
		for after := ""; ; {
			next, _ := rd.Scan(RecordsScan{After: after}, func(r Record) error {
				v, e = v+b2i(r.Key[:1] == gphPartVertex), e+b2i(r.Key[:1] == gphPartPlace)
				return nil
			})
			if after = next; next == "" {
				return 0
			}
		}
	})
	return v, e
}

// ---- a record for each vertex with its properties and its edges, as JSON: naive adjacency
type labAdj struct{ id string }
type labAdjEdge struct {
	ID    uint64          `json:"id"`
	Type  string          `json:"type"`
	Other uint64          `json:"v"`
	Props json.RawMessage `json:"p,omitempty"`
}
type labAdjRow struct {
	Key   string          `json:"key"`
	Label string          `json:"label"`
	Props json.RawMessage `json:"p,omitempty"`
	Out   []labAdjEdge    `json:"out,omitempty"`
	In    []labAdjEdge    `json:"in,omitempty"`
}

func labKey(id uint64) string { return string(binary.BigEndian.AppendUint64([]byte("v"), id)) }

func (a *labAdj) ids() []string { return []string{a.id} }
func (a *labAdj) merge(rows map[uint64]*labAdjRow, get func(uint64) *labAdjRow, els []labEl) (names []RecordOp) {
	for i := range els {
		e := &els[i]
		if e.side == 0 {
			rows[e.id] = &labAdjRow{Key: e.key, Label: e.lab, Props: e.props}
			names = append(names, RecordOp{Op: "put", Key: "k" + e.key, Value: binary.AppendUvarint(nil, e.id)})
			continue
		}
		x, y := get(e.from), get(e.to)
		x.Out = append(x.Out, labAdjEdge{e.id, e.lab, e.to, e.props})
		y.In = append(y.In, labAdjEdge{e.id, e.lab, e.from, nil})
	}
	return names
}
func (a *labAdj) ops(rows map[uint64]*labAdjRow, ops []RecordOp) []RecordOp {
	for id, r := range rows {
		b, _ := json.Marshal(r)
		ops = append(ops, RecordOp{Op: "put", Key: labKey(id), Value: b})
	}
	slices.SortFunc(ops, func(x, y RecordOp) int { return strings.Compare(x.Key, y.Key) })
	return ops
}
func (a *labAdj) load(t *testing.T, s *Store, _ *GraphSchema, els []labEl) {
	a.id = must2(s.RecordsCreate("")).ID
	rows := map[uint64]*labAdjRow{}
	ops := a.ops(rows, a.merge(rows, func(id uint64) *labAdjRow { return rows[id] }, els))
	ops = a.ops(rows, ops[:0:0])
	names := []RecordOp{}
	for id, r := range rows {
		names = append(names, RecordOp{Op: "put", Key: "k" + r.Key, Value: binary.AppendUvarint(nil, id)})
	}
	slices.SortFunc(names, func(x, y RecordOp) int { return strings.Compare(x.Key, y.Key) })
	for _, l := range [][]RecordOp{names, ops} {
		b := &RecordBatch{}
		size := 0
		for i, o := range l {
			b.Ops = append(b.Ops, o)
			if size += len(o.Value); size > 64<<20 || len(b.Ops) == recBatchOps || i == len(l)-1 {
				_, err := s.RecordsCommit(a.id, b)
				mustOK(t, err)
				b, size = &RecordBatch{}, 0
			}
		}
	}
	must2(s.RecordsRetain(a.id, 1))
}
func (a *labAdj) get(rd *RecordsReader, id uint64) *labAdjRow {
	b, ok, err := rd.Get(labKey(id))
	if err != nil || !ok {
		return nil
	}
	x := &labAdjRow{}
	if err := json.Unmarshal(b, x); err != nil {
		panic(err)
	}
	return x
}
func (a *labAdj) step(t *testing.T, s *Store, x *labStep) {
	rd := must2(s.RecordsOpen(a.id, 0))
	defer rd.Close()
	rows := map[uint64]*labAdjRow{}
	get := func(id uint64) *labAdjRow {
		if rows[id] == nil {
			rows[id] = a.get(rd, id)
		}
		return rows[id]
	}
	names := a.merge(rows, get, x.els)
	if x.del >= 0 {
		v := uint64(x.del)
		old := get(v)
		for _, e := range old.Out {
			o := get(e.Other)
			o.In = slices.DeleteFunc(o.In, func(y labAdjEdge) bool { return y.ID == e.ID })
		}
		for _, e := range old.In {
			o := get(e.Other)
			o.Out = slices.DeleteFunc(o.Out, func(y labAdjEdge) bool { return y.ID == e.ID })
		}
		delete(rows, v)
		names = append(names, RecordOp{Op: "delete", Key: labKey(v)}, RecordOp{Op: "delete", Key: "k" + old.Key})
	}
	_, err := s.RecordsCommit(a.id, &RecordBatch{Ops: a.ops(rows, names)})
	mustOK(t, err)
}
func (a *labAdj) with(s *Store, fn func(rd *RecordsReader) int) int {
	return (&labByID{id: a.id}).with(s, fn)
}
func (a *labAdj) byKey(s *Store, key string, _ uint64) int {
	return a.with(s, func(rd *RecordsReader) int {
		b, _, _ := rd.Get("k" + key)
		id, _ := binary.Uvarint(b)
		return b2i(a.get(rd, id).Key == key)
	})
}
func (a *labAdj) edge(s *Store, e *labEl) int { // it has to be told an end
	return a.with(s, func(rd *RecordsReader) int {
		return b2i(slices.ContainsFunc(a.get(rd, e.from).Out, func(x labAdjEdge) bool { return x.ID == e.id }))
	})
}
func (a *labAdj) out(s *Store, v uint64) int {
	return a.with(s, func(rd *RecordsReader) int { return len(a.get(rd, v).Out) })
}
func (a *labAdj) in(s *Store, v uint64) int {
	return a.with(s, func(rd *RecordsReader) int { return len(a.get(rd, v).In) })
}
func (a *labAdj) check(s *Store) (v, e int) {
	a.with(s, func(rd *RecordsReader) int {
		for after := ""; ; {
			next, err := rd.Scan(RecordsScan{After: after, Prefix: "v", Values: true, Limit: 2000}, func(r Record) error {
				x := &labAdjRow{}
				v++
				err := json.Unmarshal(r.Value, x)
				e += len(x.Out)
				return err
			})
			if err != nil {
				panic(err)
			}
			if after = next; next == "" {
				return 0
			}
		}
	})
	return v, e
}

// ---- measuring

var testingContext = context.Background()

func labDisk(dir string) (n int64) {
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, _ error) error {
		if i, err := d.Info(); err == nil && !d.IsDir() {
			n += i.Size()
		}
		return nil
	})
	return n
}

func labIO() (bytes, calls int64) {
	b, _ := os.ReadFile("/proc/self/io")
	for _, l := range strings.Split(string(b), "\n") {
		k, v, _ := strings.Cut(l, ": ")
		n, _ := strconv.ParseInt(v, 10, 64)
		switch k {
		case "rchar":
			bytes = n
		case "syscr":
			calls = n
		}
	}
	return bytes, calls
}

func labCPU() time.Duration {
	b, _ := os.ReadFile("/proc/self/stat")
	f := strings.Fields(string(b[bytes.LastIndexByte(b, ')')+1:]))
	u, _ := strconv.ParseInt(f[11], 10, 64)
	k, _ := strconv.ParseInt(f[12], 10, 64)
	return time.Duration(u+k) * 10 * time.Millisecond
}

// labPeak runs fn and gives its time, CPU and the greatest heap meanwhile.
func labPeak(fn func()) (wall, cpu time.Duration, peak uint64) {
	runtime.GC()
	var stop atomic.Bool
	done := make(chan uint64)
	go func() {
		var m runtime.MemStats
		p := uint64(0)
		for !stop.Load() {
			runtime.ReadMemStats(&m)
			p = max(p, m.HeapAlloc)
			time.Sleep(20 * time.Millisecond)
		}
		done <- p
	}()
	c, at := labCPU(), time.Now()
	fn()
	wall, cpu = time.Since(at), labCPU()-c
	stop.Store(true)
	return wall, cpu, <-done
}

func labQ(l []time.Duration, q float64) time.Duration {
	slices.Sort(l)
	return l[int(q*float64(len(l)-1))]
}

func TestDF260Lab(t *testing.T) {
	dir := os.Getenv("GPH_LAB")
	if dir == "" {
		t.Skip("GPH_LAB is not set")
	}
	most, _ := strconv.Atoi(os.Getenv("GPH_EDGES"))
	steps, _ := strconv.Atoi(os.Getenv("GPH_STEPS"))
	name := cmpNote(os.Getenv("GPH_SET"), "ldbc")
	schema := &GraphSchema{}
	var els []labEl
	ids := map[string]uint64{}
	var next [2]uint64
	add := func(l *gphLine) (e labEl) {
		x := l.Vertex
		if x != nil {
			e = labEl{id: next[0], key: x.Key, props: slices.Clone(x.Properties)}
			if x.Labels != nil {
				e.lab = (*x.Labels)[0]
			}
			ids[x.Key] = e.id
			next[0]++
			return e
		}
		x = l.Edge
		e = labEl{side: 1, id: next[1], lab: x.Type, from: ids[x.From.key], to: ids[x.To.key], props: slices.Clone(x.Properties)}
		next[1]++
		return e
	}
	f := must2(os.Open(filepath.Join(dir, name+".jsonl")))
	in := bufio.NewScanner(f)
	in.Buffer(nil, 1<<26)
	for in.Scan() {
		var l gphLine
		mustOK(t, json.Unmarshal(in.Bytes(), &l))
		if l.Graph != 0 {
			for raw, to := range map[*json.RawMessage]any{&l.VertexProperties: &schema.VertexProperties, &l.Labels: &schema.Labels, &l.EdgeProperties: &schema.EdgeProperties, &l.Types: &schema.Types} {
				mustOK(t, json.Unmarshal(*raw, to))
			}
			continue
		}
		if l.Edge != nil && most > 0 && next[1] >= uint64(most) {
			break
		}
		els = append(els, add(&l))
	}
	f.Close()
	nv, ne := next[0], next[1]
	// Steps: the update streams, or for a graph without any its own last edges, one at a time.
	var todo []labStep
	if f, err := os.Open(filepath.Join(dir, name+".updates")); err == nil {
		in := bufio.NewScanner(f)
		in.Buffer(nil, 1<<26)
		for in.Scan() && len(todo) < steps {
			x := labStep{del: -1}
			mustOK(t, json.Unmarshal(in.Bytes(), &x.ops))
			for _, o := range x.ops {
				if o.Op == "delete" {
					x.del = int64(ids[o.Vertex.Key])
					continue
				}
				x.els = append(x.els, add(&gphLine{Vertex: o.Vertex, Edge: o.Edge}))
			}
			todo = append(todo, x)
		}
		f.Close()
	}
	t.Logf("%s: %d vertices, %d edges, %d steps", name, nv, ne, len(todo))
	arms := map[string]func() labArm{"graph": func() labArm { return &labGraph{} }, "graph2": func() labArm { return &labGraph{} }, "rows": func() labArm { return &labRows{} }, "byid": func() labArm { return &labByID{} }, "adj": func() labArm { return &labAdj{} }}
	type run struct {
		name string
		arm  labArm
		s    *Store
		dir  string
		step []time.Duration
		grew []float64
	}
	var runs []*run
	for _, n := range strings.Split(cmpNote(os.Getenv("GPH_ARMS"), "graph,graph2,rows,byid,adj"), ",") {
		r := &run{name: n, arm: arms[n](), dir: filepath.Join(t.TempDir(), "s")}
		r.s = must2(OpenStore(r.dir))
		wall, cpu, peak := labPeak(func() { r.arm.load(t, r.s, schema, els) })
		size := labDisk(r.dir)
		r.s.Close()
		must2(gcCollect(r.dir, true))
		r.s = must2(OpenStore(r.dir))
		var recs, kb, vb int64
		for _, id := range r.arm.ids() {
			x := must2(r.s.RecordsRootAt(id, 0))
			recs, kb, vb = recs+x.Records, kb+x.KeyBytes, vb+x.ValueBytes
		}
		t.Logf("%-7s load %6.2f s, CPU %6.2f s, peak heap %5d MB; disk %6.1f MB, %5.1f after gc; %d records, %.1f MB of keys, %.1f MB of values", n, wall.Seconds(), cpu.Seconds(), peak>>20, float64(size)/1e6, float64(labDisk(r.dir))/1e6, recs, float64(kb)/1e6, float64(vb)/1e6)
		runs = append(runs, r)
	}
	r := rand.New(rand.NewPCG(1, 260))
	es, vs := els[nv:], els[:nv]
	reads := func(when string, cold bool, n int) {
		for what, fn := range map[string]func(a *run, i int) int{
			"vertex by key": func(a *run, i int) int { e := &vs[i%len(vs)]; return a.arm.byKey(a.s, e.key, e.id) },
			"edge by ID":    func(a *run, i int) int { return a.arm.edge(a.s, &es[i%len(es)]) },
			"edges out":     func(a *run, i int) int { return a.arm.out(a.s, es[i%len(es)].from) },
			"edges in":      func(a *run, i int) int { return a.arm.in(a.s, es[i%len(es)].to) },
		} {
			pick := make([]int, n)
			for i := range pick {
				pick[i] = r.IntN(1 << 40)
			}
			sums := map[string]int{}
			for _, a := range runs {
				var l []time.Duration
				var bytes, calls int64
				for _, i := range pick {
					if cold {
						a.s.purgeReadCaches()
					}
					b0, c0 := labIO()
					at := time.Now()
					sums[a.name] += fn(a, i)
					l = append(l, time.Since(at))
					b1, c1 := labIO()
					bytes, calls = bytes+b1-b0, calls+c1-c0-1
				}
				t.Logf("%-5s %-14s %-7s p50 %8.1f us, p95 %8.1f us; read %7.1f KB, %5.1f calls each (found %d)", when, what, a.name, float64(labQ(l, .5))/1e3, float64(labQ(l, .95))/1e3, float64(bytes)/1e3/float64(n), float64(calls)/float64(n), sums[a.name])
			}
		}
	}
	if os.Getenv("GPH_BARE") == "" {
		reads("cold", true, 60)
		reads("kept", false, 400) // caches are not emptied; most of the graph is not in them
	}
	labBare = true
	reads("bare", true, 60)
	labBare = false
	for i := range todo { // interleaved, one generation each
		for k := range runs {
			a := runs[(k+i)%len(runs)]
			at := time.Now()
			a.arm.step(t, a.s, &todo[i])
			a.step = append(a.step, time.Since(at))
		}
	}
	for _, a := range runs {
		before := labDisk(a.dir)
		v, e := a.arm.check(a.s)
		total := time.Duration(0)
		for _, d := range a.step {
			total += d
		}
		a.s.Close()
		must2(gcCollect(a.dir, true))
		all := labDisk(a.dir)
		a.s = b4OpenMaint(t, a.dir)
		for _, id := range a.arm.ids() {
			must2(a.s.RecordsRetain(id, 1))
		}
		for range 3 { // DF236: what is replaced goes with the third
			must2(a.s.maintainOnline(t.Context(), b4Opts()))
		}
		a.s.Close()
		if len(todo) > 0 {
			t.Logf("%-7s %d generations: p50 %7.2f ms, p95 %7.2f ms, sum %6.2f s; disk %6.1f MB with all generations (%6.1f before gc), %6.1f with the last; %d vertices, %d edges", a.name, len(todo), float64(labQ(a.step, .5))/1e6, float64(labQ(a.step, .95))/1e6, total.Seconds(), float64(all)/1e6, float64(before)/1e6, float64(labDisk(a.dir))/1e6, v, e)
		}
	}
}

// The whole trace on the whole graph, GPH_JOIN steps to a generation, the store opened again now and then; then its text and its records go to files for oracle.py and zgr.py.
func TestDF260Trace(t *testing.T) {
	dir, to := os.Getenv("GPH_LAB"), os.Getenv("GPH_OUT")
	if dir == "" || to == "" {
		t.Skip("GPH_LAB and GPH_OUT are not set")
	}
	join, _ := strconv.Atoi(cmpNote(os.Getenv("GPH_JOIN"), "500"))
	d := filepath.Join(t.TempDir(), "s")
	s := must2(OpenStore(d))
	name := cmpNote(os.Getenv("GPH_SET"), "ldbc")
	open := func() (fileR, error) { return os.Open(filepath.Join(dir, name+".jsonl")) }
	at := time.Now()
	res, err := s.graphImportAs(t.Context(), newUUIDv7(), open, graphFile{})
	mustOK(t, err)
	id := res.Root.ID
	t.Logf("import %.1f s: %d vertices, %d edges", time.Since(at).Seconds(), res.Vertices, res.Edges)
	f := must2(os.Open(filepath.Join(dir, name+".updates")))
	defer f.Close()
	in := bufio.NewScanner(f)
	in.Buffer(nil, 1<<26)
	at = time.Now()
	gens, ops := 0, 0
	b := &GraphBatch{}
	n := 0
	commit := func() {
		if len(b.Ops) == 0 {
			return
		}
		res, err = s.GraphCommit(id, b)
		mustOK(t, err)
		ops, n, b = ops+len(b.Ops), 0, &GraphBatch{}
		if gens++; gens%100 == 0 {
			s.Close()
			s = must2(OpenStore(d))
		}
	}
	for in.Scan() {
		var l []GraphOp
		mustOK(t, json.Unmarshal(in.Bytes(), &l))
		b.Ops = append(b.Ops, l...)
		if n++; n == join {
			commit()
		}
	}
	commit()
	t.Logf("%d generations, %d operations, %.1f s", gens, ops, time.Since(at).Seconds())
	at = time.Now()
	c := must2(s.GraphCheck(id, 0))
	t.Logf("check %.1f s: %d vertices, %d edges, %d keys, %d large values", time.Since(at).Seconds(), c.Vertices, c.Edges, c.Keys, c.Large)
	g := must2(s.GraphOpen(id, 0))
	w := must2(os.Create(filepath.Join(to, name+".text")))
	at = time.Now()
	end := must2(g.Export(w))
	t.Logf("export %.1f s: %+v", time.Since(at).Seconds(), *end)
	for _, l := range []string{"", "TagClass", "Person", "Comment"} {
		s.purgeReadCaches()
		n, _ := g.Label(l)
		b0, c0 := labIO()
		at, k := time.Now(), 0
		mustOK(t, g.Vertices(GraphScan{Label: n}, func(*GraphVertex) error { k++; return nil }))
		b1, c1 := labIO()
		t.Logf("cold scan of vertices %q: %d in %.1f ms, %.2f MB in %d reads", l, k, float64(time.Since(at))/1e6, float64(b1-b0)/1e6, c1-c0)
	}
	mustOK(t, w.Close())
	g.Close()
	// The head alone, as a file of records; and the same graph by a load of its text.
	must2(s.RecordsRetain(id, 1))
	w = must2(os.Create(filepath.Join(to, name+".zrx")))
	fork := must2(s.RecordsFork(id, 0, ""))
	must2(s.RecordsExport(w, fork.ID, 0, 0))
	mustOK(t, w.Close())
	again, err := s.graphImportAs(t.Context(), newUUIDv7(), func() (fileR, error) { return os.Open(filepath.Join(to, name+".text")) }, graphFile{})
	mustOK(t, err)
	if again.Root.Contents() != fork.Contents() {
		t.Fatal("the text made another graph")
	}
	s.Close()
}

type fileR = io.ReadCloser
