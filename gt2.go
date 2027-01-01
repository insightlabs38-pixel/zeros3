package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"hash/maphash"
	"iter"
	"math"
	"slices"
	"strings"
)

// ---- plans with patterns ---------------------------------------------------------------------------------

// gtForce makes tests go the ways that are not chosen: 1 forward, 2 backward; 4 edges looked up as they are needed, 8 all read at once; 16 no
// lookups by joins.
var gtForce int

// pushGraph brings conditions down to what a walk or steps begin with, and says from which side a walk goes.
func (p *sqlPlanner) pushGraph(r *sqlRel, conj []*sqlExpr) *sqlRel {
	part := func(l []*sqlExpr, set map[int]bool) (down, stay []*sqlExpr) {
		for _, e := range l {
			if _, all := sqlUses(e, set); all && !e.risky {
				down = append(down, e)
			} else {
				stay = append(stay, e)
			}
		}
		return down, stay
	}
	r0, conj := part(conj, sqlSetOf(r.in[0].out))
	if r.op == "steps" {
		r.in[0] = p.push(r.in[0], r0)
		return p.b.filter(r, conj)
	}
	r1, conj := part(conj, sqlSetOf(r.in[1].out))
	side := []*sqlRel{p.push(r.in[0], r0), p.push(r.in[1], r1)}
	h := *r.hop
	a, _ := sqlRows(side[0])
	z, _ := sqlRows(side[1])
	h.back = z < a/4
	if gtForce&3 != 0 {
		h.back = gtForce&2 != 0
	}
	near, far := b2i(h.back), 1-b2i(h.back)
	x := &sqlRel{op: "hop", hop: &h, in: []*sqlRel{side[near], p.push(r.in[2], nil)}}
	x.out = slices.Clone(side[near].out)
	to := &h.ends[far]
	j := &sqlRel{op: "join", kind: "inner"}
	h.far = nil
	for _, k := range h.from.exprs() {
		h.far = append(h.far, p.b.column("end", k.typ, false))
	}
	edge := []*gtEnd{&h.to, &h.from}[near]
	lit := func(e *sqlExpr) bool { return e.op == "lit" && to.tag.op == "lit" && e.val.Num == to.tag.val.Num }
	for i, k := range to.exprs() {
		if i == 0 && to.pack == nil && lit(edge.tag) && (h.min > 0 || lit(h.ends[near].tag)) {
			continue
		}
		j.eq = append(j.eq, [2]*sqlExpr{p.b.ref(h.far[i]), k})
	}
	x.out = append(append(x.out, h.far...), h.len, h.path)
	j.in, j.out = []*sqlRel{x, side[far]}, slices.Concat(x.out, side[far].out)
	return p.b.filter(j, conj)
}

// pruneGraph is prune of a hop or steps.
func (p *sqlPlanner) pruneGraph(r *sqlRel, need map[int]bool) *sqlRel {
	use := func(l ...*sqlExpr) map[int]bool {
		m := map[int]bool{}
		for _, e := range l {
			sqlWalk(e, func(x *sqlExpr) {
				if x.op == "col" {
					m[x.col] = true
				}
			})
		}
		return m
	}
	r.in = slices.Clone(r.in)
	var below map[int]bool
	var own []int
	if r.op == "steps" {
		below = use(r.exprs...)
		own = append(own, r.steps.n)
		for _, l := range r.steps.cols {
			own = append(own, l...)
		}
	} else {
		h := r.hop
		below = use(h.ends[b2i(h.back)].exprs()...)
		edge := use(slices.Concat(h.from.exprs(), h.to.exprs())...)
		if need[h.path] || h.mode == "trail" && h.twin {
			for id := range use(h.edge.exprs()...) {
				edge[id] = true
			}
		}
		r.in[1] = p.prune(r.in[1], edge)
		own = append(slices.Clone(h.far), h.len, h.path)
	}
	for id := range need {
		below[id] = true
	}
	r.in[0] = p.prune(r.in[0], below)
	r.out = append(slices.Clone(r.in[0].out), own...)
	return r
}

// gtGuess is about how many rows a hop or steps give for one.
func gtGuess(r *sqlRel) float64 {
	if r.op == "steps" {
		return 4
	}
	h := r.hop
	edges, _ := sqlRows(r.in[len(r.in)-1])
	verts := max(edges/4, 1) // nobody counted them
	deg := 4.0
	n, at := 0.0, 1.0
	for i := int64(1); i <= h.max && i < 64; i++ {
		if at = min(at*deg, verts); i >= h.min {
			n += at
		}
		if h.pick != "" || i > 8 {
			n = min(n, verts)
		}
	}
	return max(1, n)
}

func (b *sqlBinder) explainGraph(out *strings.Builder, r *sqlRel) {
	if r.op == "steps" {
		fmt.Fprintf(out, " of a path, a row for each %s", map[bool]string{true: "vertex", false: "edge"}[r.steps.verts])
		return
	}
	h := r.hop
	long := fmt.Sprintf("%d to %d", h.min, h.max)
	if h.max == gtNoEnd {
		long = fmt.Sprintf("%d or more", h.min)
	}
	what := h.mode + "s"
	if h.pick != "" {
		what = map[string]string{"any": "a shortest path", "all": "all shortest paths"}[h.pick]
	}
	fmt.Fprintf(out, " %s of %s edges", what, long)
	if r.op == "hop" {
		var l []string
		for _, e := range h.ends[b2i(h.back)].exprs() {
			l = append(l, b.show(e))
		}
		fmt.Fprintf(out, " %s from (%s)", map[bool]string{true: "against the edges", false: "along the edges"}[h.back], strings.Join(l, ", "))
		if slices.Contains(r.want, h.path) {
			out.WriteString(", with paths")
		}
	}
}

// ---- sets of names ---------------------------------------------------------------------------------------------

// gtBytes is a list of byte strings that grows.
type gtBytes struct {
	b   []byte
	end []int64
}

func (x *gtBytes) at(i int32) []byte {
	from := int64(0)
	if i > 0 {
		from = x.end[i-1]
	}
	return x.b[from:x.end[i]:x.end[i]]
}

func (x *gtBytes) add(b []byte) int32 {
	x.b = append(x.b, b...)
	x.end = append(x.end, int64(len(x.b)))
	return int32(len(x.end) - 1)
}

// gtSet numbers byte strings from 0.
type gtSet struct {
	gtBytes
	seed  maphash.Seed
	slots []int32 // number+1
}

func (x *gtSet) find(b []byte) int32 {
	if len(x.slots) == 0 {
		return -1
	}
	for h := maphash.Bytes(x.seed, b); ; h++ {
		n := x.slots[h&uint64(len(x.slots)-1)]
		if n == 0 {
			return -1
		}
		if bytes.Equal(x.at(n-1), b) {
			return n - 1
		}
	}
}

func (x *gtSet) put(b []byte) int32 {
	if 2*(len(x.end)+1) > len(x.slots) {
		if x.slots == nil {
			x.seed = maphash.MakeSeed()
		}
		x.slots = make([]int32, max(64, 2*len(x.slots)))
		for i := range x.end {
			h := maphash.Bytes(x.seed, x.at(int32(i)))
			for x.slots[h&uint64(len(x.slots)-1)] != 0 {
				h++
			}
			x.slots[h&uint64(len(x.slots)-1)] = int32(i + 1)
		}
	}
	h := maphash.Bytes(x.seed, b)
	for ; ; h++ {
		n := x.slots[h&uint64(len(x.slots)-1)]
		if n == 0 {
			break
		}
		if bytes.Equal(x.at(n-1), b) {
			return n - 1
		}
	}
	i := x.add(b)
	x.slots[h&uint64(len(x.slots)-1)] = i + 1
	return i
}

func (x *gtBytes) size() int64 { return int64(cap(x.b)) + 8*int64(cap(x.end)) }
func (x *gtSet) size() int64   { return x.gtBytes.size() + 4*int64(len(x.slots)) }

// gtKeyer makes the name of an element, as paths have it, of columns of a batch.
type gtKeyer struct {
	pack  bool // it is in one column, as it is
	tag   int  // -1: in a column
	at    []int
	types []TypedType
}

func gtValue(c *tqCol, class uint8, r int) (v TypedValue) {
	if v.State = c.state[r]; v.State != TypedPresent {
		return v
	}
	switch class {
	case tqClassInt:
		v.Num = c.n[r]
	case tqClassFloat:
		v.F = c.f[r]
	default:
		v.B = c.b[r]
		v.Size = int64(len(v.B))
	}
	return v
}

func gtClass(t TypedType) uint8 {
	f := tqField{Type: t}
	f.seal()
	return f.class
}

// append returns false if a part has no value.
func (k *gtKeyer) append(b []byte, cols []tqCol, r int) ([]byte, bool) {
	at := k.at
	tag := k.tag
	if k.pack {
		c := &cols[at[0]]
		if c.state[r] != TypedPresent {
			return b, false
		}
		return append(b, c.b[r]...), true
	}
	if tag < 0 {
		c := &cols[at[0]]
		if c.state[r] != TypedPresent {
			return b, false
		}
		tag, at = int(c.n[r].lo), at[1:]
	}
	b = binary.AppendUvarint(b, uint64(tag))
	for i, a := range at {
		v := gtValue(&cols[a], gtClass(k.types[i]), r)
		if v.State != TypedPresent {
			return b, false
		}
		b = TypedAppendOrder(b, k.types[i], &v)
	}
	return b, true
}

// keyer plans the names of l, whose columns are added to those that a flow must have.
func gtKeyerOf(e *gtEnd, l *[]*sqlExpr) *gtKeyer {
	k := &gtKeyer{tag: -1}
	if e.pack != nil {
		k.pack, k.at, *l = true, []int{len(*l)}, append(*l, e.pack)
		return k
	}
	if e.tag.op == "lit" {
		k.tag = int(e.tag.val.Int())
	} else {
		k.at, *l = append(k.at, len(*l)), append(*l, e.tag)
	}
	for _, x := range e.key {
		k.at, k.types, *l = append(k.at, len(*l)), append(k.types, sqlPhys(x.typ)), append(*l, x)
	}
	return k
}

func (k *gtKeyer) placed(at []int) {
	for i := range k.at {
		k.at[i] = at[k.at[i]]
	}
}

// ---- edges by vertex -------------------------------------------------------------------------------------------

type gtOut struct{ to, e int32 }

// gtEdges are the edges of a hop, by the vertex that they are left from. They are read all at once, or for the vertices that are asked for, if the source has an order
// or an index for that, and until that is no gain.
type gtEdges struct {
	x     *sqlExec
	rel   *sqlRel
	h     *gtHop
	keys  bool // edges are named
	order bool // those of a vertex are in the order of their names
	verts gtSet
	names gtBytes // of edges
	ids   *gtSet  // or so, if one may come twice
	lists [][]gtOut
	have  []bool
	all   bool
	near  bool // vertices can be asked for
	most  float64
	held  int64
	types []TypedType
	st    *BagStats
	asked int
	n     int32 // edges so far, by which parallel ones without names are told apart
}

const gtAsk = 1024 // vertices asked for at once

func (x *sqlExec) edges(r *sqlRel, h *gtHop, path bool, st *BagStats) *gtEdges {
	a := &gtEdges{x: x, rel: r, h: h, keys: path || h.mode == "trail" && h.twin, order: path, st: st}
	if h.twin && a.keys {
		a.ids = &gtSet{}
	}
	from := a.from()
	a.types = gtTypes(from.key)
	a.near = gtForce&8 == 0 && from.pack == nil && x.canAsk(r, from.key[0])
	rows, _ := sqlRows(r)
	a.most = rows / 16
	if gtForce&4 != 0 {
		a.most = math.Inf(1)
	}
	return a
}

func (a *gtEdges) from() *gtEnd {
	if a.h.back {
		return &a.h.to
	}
	return &a.h.from
}

func (a *gtEdges) charge() error {
	n := a.verts.size() + a.names.size() + 25*int64(cap(a.lists)) + 8*int64(len(a.names.end))
	if a.ids != nil {
		n += a.ids.size()
	}
	if more := n - a.held; more > 0 {
		if err := a.x.m.need(more); err != nil {
			return fmt.Errorf("edges of a path pattern: %w", err)
		}
		a.held = n
	}
	return nil
}

func (a *gtEdges) close() {
	a.x.m.charge(-a.held)
	a.held = 0
}

func (a *gtEdges) vertex(key []byte) int32 {
	i := a.verts.put(key)
	for int(i) >= len(a.lists) {
		a.lists, a.have = append(a.lists, nil), append(a.have, false)
	}
	return i
}

// ready has the edges of some vertices read.
func (a *gtEdges) ready(l []int32) error {
	if a.all {
		return nil
	}
	var miss []int32
	for _, v := range l {
		if !a.have[v] {
			miss = append(miss, v)
			a.have[v] = true // once, if it is there twice
		}
	}
	if len(miss) == 0 {
		return nil
	}
	if !a.near || float64(a.asked+len(miss)) > a.most {
		a.all = true
		return a.load(a.rel, nil)
	}
	for part := range slices.Chunk(miss, gtAsk) {
		var vals []TypedValue
		for _, v := range part {
			_, rest := binary.Uvarint(a.verts.at(v))
			y, _, ok := typedReadOrder(a.verts.at(v)[rest:], a.types[0])
			if !ok {
				return errGraphPath
			}
			vals = append(vals, y)
		}
		from := a.from().key[0]
		r, ok := a.x.ask1(a.rel, from, vals)
		if !ok {
			a.near, a.all = false, true
			return a.load(a.rel, nil)
		}
		n := a.st.Read
		if err := a.load(r, part); err != nil {
			return err
		}
		a.asked += int(a.st.Read-n) + len(part)/4
	}
	return nil
}

// load reads edges and puts them to their vertices: all (only nil), or those of some, which had none.
func (a *gtEdges) load(r *sqlRel, only []int32) error {
	x := a.x
	leaves, scans := len(x.leaves), len(x.scans)
	f, err := x.flow(r)
	if err != nil {
		return err
	}
	var l []*sqlExpr
	from, to := gtKeyerOf(&a.h.from, &l), gtKeyerOf(&a.h.to, &l)
	if a.h.back {
		from, to = to, from
	}
	var key *gtKeyer
	if a.keys {
		key = gtKeyerOf(&a.h.edge, &l)
	}
	f, at, err := x.side(f, l, nil)
	if err != nil {
		return err
	}
	from.placed(at)
	to.placed(at)
	if key != nil {
		key.placed(at)
	}
	op := x.toBag(f)
	defer op.close()
	var near []int32
	var outs []gtOut
	var buf []byte
	held := int64(0)
	defer func() { x.m.charge(-held) }()
	seen := map[int32]bool{}
	for _, v := range only {
		seen[v] = true
	}
	for {
		b, err := op.next()
		if err != nil {
			return err
		}
		if b == nil {
			break
		}
		for i := range b.rows() {
			r := b.at(i)
			a.st.Read++
			var ok bool
			if buf, ok = from.append(buf[:0], b.cols, r); !ok {
				continue
			}
			n := int32(-1)
			if only == nil {
				n = a.vertex(buf)
			} else if n = a.verts.find(buf); n < 0 || !seen[n] { // the first field of its key is that of another one
				continue
			}
			if buf, ok = to.append(buf[:0], b.cols, r); !ok {
				continue
			}
			t := a.vertex(buf)
			e := a.n
			if key == nil {
				a.n++
			} else {
				buf, _ = key.append(buf[:0], b.cols, r)
				if a.ids != nil {
					e = a.ids.put(buf)
				} else {
					e = a.names.add(buf)
				}
			}
			near, outs = append(near, n), append(outs, gtOut{t, e})
		}
		if more := 4*int64(cap(near)) + 8*int64(cap(outs)) - held; more > 0 {
			if err := x.m.need(more); err != nil {
				return fmt.Errorf("edges of a path pattern: %w", err)
			}
			held += more
		}
		if err := a.charge(); err != nil {
			return err
		}
	}
	own := 8 * int64(len(outs))
	if err := x.m.need(own); err != nil {
		return fmt.Errorf("edges of a path pattern: %w", err)
	}
	a.held += own
	a.place(near, outs, only == nil)
	a.st.Built += int64(len(outs))
	if only != nil { // what is read in many steps is told once
		for _, f := range x.leaves[leaves:] {
			f()
		}
		x.leaves, x.scans = x.leaves[:leaves], x.scans[:scans]
	}
	return nil
}

func (a *gtEdges) place(near []int32, outs []gtOut, whole bool) {
	l := make([]gtOut, len(outs))
	if whole {
		clear(a.lists)
		end := make([]int32, len(a.lists)+1)
		for _, v := range near {
			end[v+1]++
		}
		for i := 1; i < len(end); i++ {
			end[i] += end[i-1]
		}
		at := slices.Clone(end)
		for i, v := range near {
			l[at[v]] = outs[i]
			at[v]++
		}
		for v := range a.lists {
			if end[v] < end[v+1] {
				a.lists[v] = l[end[v]:end[v+1]:end[v+1]]
			}
		}
	} else {
		by := make([]int32, len(near))
		for i := range by {
			by[i] = int32(i)
		}
		slices.SortStableFunc(by, func(i, k int32) int { return int(near[i]) - int(near[k]) })
		for i, k := range by {
			l[i] = outs[k]
		}
		for i := 0; i < len(by); {
			k := i + 1
			for k < len(by) && near[by[k]] == near[by[i]] {
				k++
			}
			a.lists[near[by[i]]] = l[i:k:k]
			i = k
		}
	}
	if !a.order {
		return
	}
	for v := range a.lists {
		if y := a.lists[v]; len(y) > 1 && (whole || !slices.IsSortedFunc(y, a.cmp)) {
			if !slices.IsSortedFunc(y, a.cmp) {
				slices.SortStableFunc(y, a.cmp)
			}
		}
	}
}

func (a *gtEdges) name(e int32) []byte {
	if a.ids != nil {
		return a.ids.at(e)
	}
	return a.names.at(e)
}

// cmp orders edges by their names.
func (a *gtEdges) cmp(p, q gtOut) int { return bytes.Compare(a.name(p.e), a.name(q.e)) }

// ---- the operator -----------------------------------------------------------------------------------------------------

// gtGive collects rows: some columns of a row that came in, and new ones.
type gtGive struct {
	out   bagOut
	near  []int // places in what came in
	from  []int32
	paths []byte // the last column, if it is one of paths
	ends  []int
	path  int // its place; -1: none
	yield func(*bagBatch) bool
	in    *bagBatch
	st    *BagStats
}

var errGraphStop = fmt.Errorf("") // nobody wants more rows

func (g *gtGive) row(r int32) (int, error) {
	if len(g.from) == g.out.size || len(g.paths) > 1<<20 {
		if err := g.flush(); err != nil {
			return 0, err
		}
	}
	g.from = append(g.from, r)
	return len(g.from) - 1, nil
}

func (g *gtGive) set(col, r int, v *TypedValue) {
	c := &g.out.batch.cols[col]
	if c.state[r] = v.State; v.State != TypedPresent {
		c.state[r] = TypedNull
		return
	}
	switch g.out.fs[col].class {
	case tqClassInt:
		c.n[r] = v.Num
	case tqClassFloat:
		c.f[r] = v.F
	default:
		c.b[r] = v.B
	}
}

func (g *gtGive) flush() error {
	n := len(g.from)
	if n == 0 {
		return nil
	}
	for i, k := range g.near {
		bagGather(g.out.fs[i].class, &g.out.batch.cols[i], &g.in.cols[k], g.from)
	}
	if g.path >= 0 {
		c, at := &g.out.batch.cols[g.path], 0
		for i, end := range g.ends {
			c.state[i], c.b[i] = TypedPresent, g.paths[at:end:end]
			at = end
		}
	}
	g.out.batch.n, g.out.batch.sel = n, nil
	g.st.Rows, g.st.Batches = g.st.Rows+int64(n), g.st.Batches+1
	if !g.yield(&g.out.batch) {
		return errGraphStop
	}
	g.from, g.paths, g.ends = g.from[:0], g.paths[:0], g.ends[:0]
	return nil
}

// gtPull is an operator whose rows a function makes.
type gtPull struct {
	fs   []tqField
	st   BagStats
	run  func(yield func(*bagBatch) bool) error
	shut func()
	pull func() (*bagBatch, bool)
	stop func()
	err  error
	done bool
}

func (x *gtPull) fields() []tqField    { return x.fs }
func (x *gtPull) ordered() []tqOrdered { return nil }
func (x *gtPull) stats() *BagStats     { return &x.st }

func (x *gtPull) next() (*bagBatch, error) {
	if x.done {
		return nil, x.err
	}
	if x.pull == nil {
		x.pull, x.stop = iter.Pull(func(yield func(*bagBatch) bool) {
			if err := x.run(yield); err != errGraphStop {
				x.err = err
			}
		})
	}
	b, ok := x.pull()
	if !ok {
		x.done = true
		return nil, x.err
	}
	return b, nil
}

func (x *gtPull) close() {
	x.done = true
	if x.stop != nil {
		x.stop()
		x.stop = nil
	}
	if x.shut != nil {
		x.shut()
		x.shut = nil
	}
}

func gtFields(types ...TypedType) (out []tqField) {
	for i, t := range types {
		f := tqField{Name: fmt.Sprintf("g%d", i), Type: sqlPhys(t)}
		f.seal()
		out = append(out, f)
	}
	return out
}

// hopFlow carries out a hop. ends: only to these.
func (x *sqlExec) hopFlow(r *sqlRel, ends *gtSet) (*sqlFlow, error) {
	h := r.hop
	f, err := x.flow(r.in[0])
	if err != nil {
		return nil, err
	}
	var want []int
	for _, id := range r.in[0].out {
		if slices.Contains(r.want, id) {
			want = append(want, id)
		}
	}
	var l []*sqlExpr
	from := gtKeyerOf(&h.ends[b2i(h.back)], &l)
	f, at, err := x.side(f, l, want)
	if err != nil {
		return nil, err
	}
	from.placed(at)
	in := x.toBag(f)
	w := &gtWalk{x: x, h: h, in: in, from: from, ends: ends}
	w.give.path = -1
	op := &gtPull{run: w.run}
	op.st = BagStats{Op: "hop", Inputs: []*BagStats{f.st}}
	to := map[int]int{}
	for _, id := range want {
		to[id] = len(op.fs)
		w.give.near = append(w.give.near, f.at[id])
		op.fs = append(op.fs, in.fields()[f.at[id]])
	}
	for i := range op.fs {
		op.fs[i].Key = 0
	}
	for _, id := range append(slices.Clone(h.far), h.len) {
		to[id] = len(op.fs)
		op.fs = append(op.fs, gtFields(x.b.cols[id].typ)...)
	}
	if slices.Contains(r.want, h.path) {
		w.give.path = len(op.fs)
		to[h.path] = len(op.fs)
		op.fs = append(op.fs, gtFields(TypedType{Kind: TypedBinary})...)
	}
	w.st = &op.st
	w.give.st = &op.st
	w.edges = x.edges(r.in[1], h, w.give.path >= 0, &op.st)
	if err := w.give.out.open(x.m, op.fs); err != nil {
		return nil, err
	}
	op.shut = func() {
		in.close()
		w.edges.close()
		w.give.out.close()
		x.m.charge(-w.held)
		w.held = 0
	}
	return &sqlFlow{bag: op, at: to, st: &op.st}, nil
}

// gtWalk goes from vertices along edges.
type gtWalk struct {
	x     *sqlExec
	h     *gtHop
	in    bagOp
	from  *gtKeyer
	ends  *gtSet
	edges *gtEdges
	give  gtGive
	st    *BagStats
	rows  []int32 // of the batch that came in, which begin at the vertex at hand
	held  int64
	steps int

	isEnd []int8 // of a vertex: 1 yes, -1 no
	vals  []TypedValue
	vs    []int32 // vertices and edges of a path, from where it was begun; there is one vertex more
	es    []int32

	nodes []gtNode
	preds []gtPred
	seen  []gtSeen // by the edges that were gone, as far as they count
	round uint32
	on    []bool
}

// gtNode is a vertex as it was met at a length.
type gtNode struct {
	v, up, e, pred int32
	long           int32
}

type gtPred struct{ node, e, next int32 }

type gtSeen struct {
	round []uint32
	node  []int32
}

func (w *gtWalk) run(yield func(*bagBatch) bool) error {
	w.give.yield = yield
	var buf []byte
	for {
		b, err := w.in.next()
		if err != nil || b == nil {
			return err
		}
		w.give.in = b
		at := map[int32]int{}
		var starts []int32
		var rows [][]int32
		for i := range b.rows() {
			r := b.at(i)
			var ok bool
			if buf, ok = w.from.append(buf[:0], b.cols, r); !ok {
				continue
			}
			v := w.edges.vertex(buf)
			k, ok := at[v]
			if !ok {
				k = len(starts)
				at[v] = k
				starts, rows = append(starts, v), append(rows, nil)
			}
			rows[k] = append(rows[k], int32(r))
		}
		if err := w.edges.charge(); err != nil {
			return err
		}
		if w.h.max > 0 {
			if err := w.edges.ready(starts); err != nil {
				return err
			}
		}
		for k, v := range starts {
			w.rows = rows[k]
			if w.h.pick != "" {
				err = w.shortest(v)
			} else {
				err = w.every(v)
			}
			if err != nil {
				return err
			}
		}
		if err := w.give.flush(); err != nil { // the batch goes back
			return err
		}
	}
}

func (w *gtWalk) tick() error {
	if w.steps++; w.steps&4095 == 0 {
		return w.x.ctx.Err()
	}
	return nil
}

// wanted says whether paths may end at v.
func (w *gtWalk) wanted(v int32) bool {
	if w.ends == nil {
		return true
	}
	for int(v) >= len(w.isEnd) {
		w.isEnd = append(w.isEnd, 0)
	}
	if w.isEnd[v] == 0 {
		if w.isEnd[v] = -1; w.ends.find(w.edges.verts.at(v)) >= 0 {
			w.isEnd[v] = 1
		}
	}
	return w.isEnd[v] > 0
}

// path writes the path in vs and es, without the vertex that the pattern begins with.
func (w *gtWalk) path(b []byte) []byte {
	add := func(x []byte) { b = append(binary.AppendUvarint(b, uint64(len(x))), x...) }
	n := len(w.es)
	for i := range w.es {
		e, v := i, i+1
		if w.h.back {
			e, v = n-1-i, n-1-i
		}
		add(w.edges.name(w.es[e]))
		add(w.edges.verts.at(w.vs[v]))
	}
	return b
}

// emit gives the rows for an end.
func (w *gtWalk) emit(v int32, long int) error {
	key := w.edges.verts.at(v)
	if w.vals = w.vals[:0]; w.from.pack {
		w.vals = append(w.vals, TypedValue{State: TypedPresent, B: key, Size: int64(len(key))})
	} else {
		tag, n := binary.Uvarint(key)
		w.vals = append(w.vals, TypedInt(int64(tag)))
		for _, t := range w.edges.types {
			y, rest, ok := typedReadOrder(key[n:], t)
			if !ok {
				return errGraphPath
			}
			w.vals = append(w.vals, y)
			n = len(key) - len(rest)
		}
	}
	w.vals = append(w.vals, TypedInt(int64(long)))
	for _, r := range w.rows {
		i, err := w.give.row(r)
		if err != nil {
			return err
		}
		for k := range w.vals {
			w.give.set(len(w.give.near)+k, i, &w.vals[k])
		}
		if w.give.path >= 0 {
			w.give.paths = w.path(w.give.paths)
			w.give.ends = append(w.give.ends, len(w.give.paths))
		}
	}
	return nil
}

func (w *gtWalk) need(n int64) error {
	if n > w.held {
		if err := w.x.m.need(n - w.held); err != nil {
			return fmt.Errorf("paths: %w", err)
		}
		w.held = n
	}
	return nil
}

// every gives all paths from s that the mode allows, depth first.
func (w *gtWalk) every(s int32) error {
	h, a := w.h, w.edges
	if !a.all { // what can be reached is read by lengths
		seen := map[int32]bool{s: true}
		front := []int32{s}
		for n := int64(0); n < h.max && len(front) > 0 && !a.all; n++ {
			if err := a.ready(front); err != nil {
				return err
			}
			var next []int32
			for _, v := range front {
				for _, o := range a.lists[v] {
					if !seen[o.to] {
						seen[o.to] = true
						next = append(next, o.to)
					}
				}
			}
			front = next
		}
	}
	type level struct {
		l []gtOut
		i int
	}
	w.vs, w.es = append(w.vs[:0], s), w.es[:0]
	if h.min == 0 && w.wanted(s) {
		if err := w.emit(s, 0); err != nil {
			return err
		}
	}
	mark := h.mode != "walk"
	size := len(a.lists)
	if h.mode == "trail" {
		if size = int(a.n) + len(a.names.end); a.ids != nil {
			size = len(a.ids.end)
		}
	}
	if mark && len(w.on) < size {
		w.on = make([]bool, size)
		if err := w.need(int64(size)); err != nil {
			return err
		}
	}
	if h.mode == "acyclic" || h.mode == "simple" {
		w.on[s] = true
		defer func() { w.on[s] = false }()
	}
	stack := []level{{l: a.lists[s]}}
	defer func() { // an error may leave marks
		for i, e := range w.es {
			if h.mode == "trail" {
				w.on[e] = false
			} else if mark {
				w.on[w.vs[i+1]] = false
			}
		}
	}()
	for len(stack) > 0 {
		if err := w.tick(); err != nil {
			return err
		}
		t := &stack[len(stack)-1]
		if t.i == len(t.l) {
			if stack = stack[:len(stack)-1]; len(w.es) > 0 {
				e, v := w.es[len(w.es)-1], w.vs[len(w.vs)-1]
				w.es, w.vs = w.es[:len(w.es)-1], w.vs[:len(w.vs)-1]
				if h.mode == "trail" {
					w.on[e] = false
				} else if mark {
					w.on[v] = false
				}
			}
			continue
		}
		o := t.l[t.i]
		t.i++
		last := false
		switch h.mode {
		case "trail":
			if w.on[o.e] {
				continue
			}
		case "acyclic":
			if w.on[o.to] {
				continue
			}
		case "simple":
			if last = o.to == s; w.on[o.to] && !last {
				continue
			}
		}
		w.vs, w.es = append(w.vs, o.to), append(w.es, o.e)
		n := int64(len(w.es))
		if n >= h.min && w.wanted(o.to) {
			if err := w.emit(o.to, int(n)); err != nil {
				return err
			}
		}
		if last || n == h.max {
			w.vs, w.es = w.vs[:len(w.vs)-1], w.es[:len(w.es)-1]
			continue
		}
		if h.mode == "trail" {
			w.on[o.e] = true
		} else if mark {
			w.on[o.to] = true
		}
		stack = append(stack, level{l: a.lists[o.to]})
	}
	return nil
}

// shortest gives for every vertex that can be reached from s by at least min and at most max edges one of the shortest such paths, or all. A vertex is met once for
// every length below min and once for all others, so where circles are needed to be long enough they are gone.
//
// Of several shortest paths the one is taken whose edges, in the order of the pattern, come first by their names, whichever way the search goes: forward the
// first to arrive, since vertices are left in the order of their own paths; backward the least edge of each vertex, since what follows it is settled.
func (w *gtWalk) shortest(s int32) error {
	h, a := w.h, w.edges
	w.round++
	if len(w.seen) == 0 {
		if h.min >= 1<<20 {
			return fmt.Errorf("%w: a shortest path of at least %d edges", errSQL, h.min)
		}
		w.seen = make([]gtSeen, h.min+1)
	}
	if w.round == 0 {
		for i := range w.seen {
			clear(w.seen[i].round)
		}
		w.round = 1
	}
	path := w.give.path >= 0
	w.nodes, w.preds = append(w.nodes[:0], gtNode{v: s, up: -1, pred: -1}), w.preds[:0]
	visit := func(k int, v int32) (*uint32, *int32) {
		y := &w.seen[k]
		if int(v) >= len(y.round) {
			n := max(len(a.lists), int(v)+1)
			y.round = append(y.round, make([]uint32, n-len(y.round))...)
			y.node = append(y.node, make([]int32, n-len(y.node))...)
		}
		return &y.round[v], &y.node[v]
	}
	r, n := visit(0, s)
	*r, *n = w.round, 0
	left := -1
	if w.ends != nil {
		left = len(w.ends.end)
	}
	lo := 0
	var front []int32
	for long := int64(0); ; long++ {
		hi := len(w.nodes)
		if long >= h.min {
			for i := lo; i < hi; i++ {
				if v := w.nodes[i].v; w.wanted(v) {
					left--
					if err := w.arrive(int32(i), int(long)); err != nil {
						return err
					}
				}
			}
			if left == 0 {
				return nil
			}
		}
		if lo == hi || long == h.max {
			return nil
		}
		front = front[:0]
		for i := lo; i < hi; i++ {
			front = append(front, w.nodes[i].v)
		}
		if err := a.ready(front); err != nil {
			return err
		}
		k := int(min(long+1, h.min))
		for i := lo; i < hi; i++ {
			if err := w.tick(); err != nil {
				return err
			}
			for _, o := range a.lists[w.nodes[i].v] {
				r, n := visit(k, o.to)
				if *r != w.round {
					*r, *n = w.round, int32(len(w.nodes))
					w.nodes = append(w.nodes, gtNode{o.to, int32(i), o.e, -1, int32(long + 1)})
					if h.pick == "all" {
						w.nodes[len(w.nodes)-1].pred = int32(len(w.preds))
						w.preds = append(w.preds, gtPred{int32(i), o.e, -1})
					}
					continue
				}
				y := &w.nodes[*n]
				if y.long != int32(long+1) {
					continue
				}
				if h.pick == "all" {
					w.preds = append(w.preds, gtPred{int32(i), o.e, y.pred})
					y.pred = int32(len(w.preds) - 1)
				} else if path && h.back && a.cmp(gtOut{e: o.e}, gtOut{e: y.e}) < 0 {
					y.up, y.e = int32(i), o.e
				}
			}
		}
		lo = hi
		size := int64(len(w.on)) + 20*int64(cap(w.nodes)) + 12*int64(cap(w.preds))
		for i := range w.seen {
			size += 8 * int64(len(w.seen[i].round))
		}
		if err := w.need(size); err != nil {
			return err
		}
	}
}

// arrive gives the path, or all, by which a vertex was met.
func (w *gtWalk) arrive(i int32, long int) error {
	v := w.nodes[i].v
	if w.h.pick == "any" {
		if w.give.path >= 0 {
			w.vs, w.es = w.vs[:0], w.es[:0]
			for k := i; ; k = w.nodes[k].up {
				w.vs = append(w.vs, w.nodes[k].v)
				if w.nodes[k].up < 0 {
					break
				}
				w.es = append(w.es, w.nodes[k].e)
			}
			slices.Reverse(w.vs)
			slices.Reverse(w.es)
		}
		return w.emit(v, long)
	}
	vs, es := make([]int32, long+1), make([]int32, long)
	var back func(k int32, n int) error
	back = func(k int32, n int) error {
		if vs[n] = w.nodes[k].v; n == 0 {
			w.vs, w.es = vs, es
			return w.emit(v, long)
		}
		for p := w.nodes[k].pred; p >= 0; p = w.preds[p].next {
			if err := w.tick(); err != nil {
				return err
			}
			es[n-1] = w.preds[p].e
			if err := back(w.preds[p].node, n-1); err != nil {
				return err
			}
		}
		return nil
	}
	return back(i, long)
}

// stepsFlow gives a row for each step of a path.
func (x *sqlExec) stepsFlow(r *sqlRel) (*sqlFlow, error) {
	f, err := x.flow(r.in[0])
	if err != nil {
		return nil, err
	}
	var want []int
	for _, id := range r.in[0].out {
		if slices.Contains(r.want, id) {
			want = append(want, id)
		}
	}
	f, at, err := x.side(f, r.exprs, want)
	if err != nil {
		return nil, err
	}
	in, s := x.toBag(f), r.steps
	op := &gtPull{}
	op.st = BagStats{Op: "steps", Inputs: []*BagStats{f.st}}
	g := &gtGive{path: -1, st: &op.st}
	to := map[int]int{}
	for _, id := range want {
		to[id] = len(op.fs)
		g.near = append(g.near, f.at[id])
		op.fs = append(op.fs, in.fields()[f.at[id]])
	}
	for i := range op.fs {
		op.fs[i].Key = 0
	}
	first := len(op.fs)
	own := slices.Concat([]int{s.n}, s.cols[0], s.cols[1], s.cols[2])
	for _, id := range own {
		to[id] = len(op.fs)
		op.fs = append(op.fs, gtFields(x.b.cols[id].typ)...)
	}
	if err := g.out.open(x.m, op.fs); err != nil {
		return nil, err
	}
	op.shut = func() {
		in.close()
		g.out.close()
	}
	op.run = func(yield func(*bagBatch) bool) error {
		g.yield = yield
		var path [][]byte
		null := TypedValue{State: TypedNull}
		for {
			b, err := in.next()
			if err != nil || b == nil {
				return err
			}
			g.in = b
			for i := range b.rows() {
				r := b.at(i)
				c := &b.cols[at[0]]
				if c.state[r] != TypedPresent {
					continue
				}
				path = path[:0]
				for p := c.b[r]; len(p) > 0; {
					one, rest, err := gtCut(p)
					if err != nil {
						return err
					}
					path, p = append(path, one), rest
				}
				for k := 0; k == 0 || k+2 < len(path) || s.verts && k < len(path); k += 2 {
					n, err := g.row(int32(r))
					if err != nil {
						return err
					}
					v := TypedInt(int64(k + 1))
					g.set(first, n, &v)
					col := first + 1
					for m := range s.cols {
						if len(s.cols[m]) == 0 {
							continue
						}
						var vals []TypedValue
						tag := 0
						if s.packed[m] {
							y := null
							if k+m < len(path) {
								y = TypedValue{State: TypedPresent, B: path[k+m], Size: int64(len(path[k+m]))}
							}
							g.set(col, n, &y)
							col++
							continue
						}
						if k+m < len(path) {
							if tag, vals, err = s.names.read(path[k+m], m%2, nil); err != nil {
								return err
							}
						}
						for j := range s.cols[m] {
							y := null
							if j == 0 && vals != nil {
								y = TypedInt(int64(tag))
							} else if j > 0 && j <= len(vals) {
								y = vals[j-1]
							}
							g.set(col, n, &y)
							col++
						}
					}
				}
			}
			if err := g.flush(); err != nil {
				return err
			}
		}
	}
	return &sqlFlow{bag: op, at: to, st: &op.st}, nil
}

// ---- rows that are looked up ----------------------------------------------------------------------------------------------------

// A join whose one side is small and whose other side is a collection in the order of what is compared, or with an index by it, reads the small side
// first and asks the other one for the keys that there are. Patterns from a few vertices and properties of a few elements are found so, and any
// other query of this form.

const (
	gtFew   = 4096 // rows of the small side
	gtWorth = 16   // times as many the other one has
)

// path to the scan that gives column id of r: what is between may leave out rows by itself, and no more.
func (x *sqlExec) askScan(r *sqlRel, e *sqlExpr, fn func(r *sqlRel, id int) (*sqlRel, bool)) (*sqlRel, bool) {
	if e.op != "col" {
		return nil, false
	}
	switch r.op {
	case "scan":
		return fn(r, e.col)
	case "union":
		k := slices.Index(r.out, e.col)
		if k < 0 {
			return nil, false
		}
		c := *r
		c.in = make([]*sqlRel, len(r.in))
		for i, in := range r.in {
			y, ok := x.askScan(in, x.b.ref(in.out[k]), fn)
			if !ok {
				return nil, false
			}
			c.in[i] = y
		}
		return &c, true
	case "project":
		if k := slices.Index(r.out, e.col); k >= 0 {
			if y, ok := x.askScan(r.in[0], r.exprs[k], fn); ok {
				c := *r
				c.in, c.est = []*sqlRel{y}, 0
				return &c, true
			}
		}
	case "filter", "join":
		for i, in := range r.in {
			if r.op == "join" && (i == 1 && r.kind != "inner" || !slices.Contains([]string{"inner", "left", "semi", "anti", "antinull"}, r.kind)) {
				break
			}
			if slices.Contains(in.out, e.col) {
				y, ok := x.askScan(in, e, fn)
				if !ok {
					return nil, false
				}
				c := *r
				c.in, c.est = slices.Clone(r.in), 0
				c.in[i] = y
				return &c, true
			}
		}
	}
	return nil, false
}

// canAsk says whether rows with given values of e can be found without reading all.
func (x *sqlExec) canAsk(r *sqlRel, e *sqlExpr) bool {
	_, ok := x.askScan(r, e, func(r *sqlRel, id int) (*sqlRel, bool) {
		t, ok := r.src.handle.(*Relation)
		k := slices.Index(r.out, id)
		return r, ok && t.rd != nil && x.b.cols[id].typ.Kind != sqlKindDate && k >= 0 && x.s.gtOrdered(t, r.fields[k])
	})
	return ok
}

// gtOrdered says whether a collection or an index of it is ordered by a field.
func (s *Store) gtOrdered(t *Relation, field int) bool {
	if t.fields[field].Key == 1 {
		return true
	}
	return s.gtIndexed(t, field)
}

// ask1 is r with only the rows whose e is one of vals, by lookups.
func (x *sqlExec) ask1(r *sqlRel, e *sqlExpr, vals []TypedValue) (*sqlRel, bool) {
	return x.askScan(r, e, func(r *sqlRel, id int) (*sqlRel, bool) {
		c := *r
		t := x.b.cols[id].typ
		in := &sqlExpr{op: "in", typ: sqlBool, kids: []*sqlExpr{x.b.ref(id)}}
		for i := range vals {
			if y, ok := sqlLitAs(sqlLit(e.typ, vals[i]), t); ok {
				in.kids = append(in.kids, y)
			}
		}
		c.est = float64(len(vals) * 4)
		if len(in.kids) == 1 {
			c.conj = append(slices.Clone(r.conj), sqlTruth(false))
			return &c, true
		}
		c.conj = append([]*sqlExpr{in}, r.conj...)
		c.ask = true
		return &c, true
	})
}

// gtStash is the rows of an operator, the first of which were read before.
type gtStash struct {
	in   bagOp
	out  []*bagBatch
	i    int
	held int64
	m    *bagMem
}

func (x *gtStash) fields() []tqField    { return x.in.fields() }
func (x *gtStash) ordered() []tqOrdered { return x.in.ordered() }
func (x *gtStash) stats() *BagStats     { return x.in.stats() }
func (x *gtStash) close() {
	x.in.close()
	x.m.charge(-x.held)
	x.held, x.out = 0, nil
}

func (x *gtStash) next() (*bagBatch, error) {
	if x.i < len(x.out) {
		x.i++
		return x.out[x.i-1], nil
	}
	return x.in.next()
}

// keep reads rows, up to most. all is false if there are more.
func (x *gtStash) keep(most int) (all bool, err error) {
	fs := x.in.fields()
	for n := 0; ; {
		b, err := x.in.next()
		if err != nil || b == nil {
			return err == nil, err
		}
		rows := b.rows()
		if rows == 0 {
			continue
		}
		c := &bagBatch{n: rows, cols: make([]tqCol, len(fs))}
		from := make([]int32, rows)
		for i := range from {
			from[i] = int32(b.at(i))
		}
		cost := bagRowCost(fs) * int64(rows)
		for i := range fs {
			c.cols[i].reset(fs[i].class, rows)
			bagGather(fs[i].class, &c.cols[i], &b.cols[i], from)
			if fs[i].class != tqClassInt && fs[i].class != tqClassFloat {
				for r := range rows {
					if c.cols[i].state[r] == TypedPresent {
						c.cols[i].b[r] = bytes.Clone(c.cols[i].b[r])
						if c.cols[i].b[r] == nil {
							c.cols[i].b[r] = []byte{}
						}
						cost += int64(len(c.cols[i].b[r]))
					}
				}
			}
		}
		x.m.charge(cost)
		x.held += cost
		x.out = append(x.out, c)
		if n += rows; n > most || x.m.over() {
			return false, nil
		}
	}
}

// sides makes the two inputs of a join. Where one is small, the other is asked for what it can match.
func (x *sqlExec) sides(r *sqlRel) (l, z *sqlFlow, err error) {
	for _, small := range []int{1, 0} {
		big := 1 - small
		switch {
		case gtForce&16 != 0, len(r.eq) == 0:
			continue
		case r.kind == "inner", r.kind == "semi", small == 0 && (r.kind == "left" || r.kind == "anti"):
		default:
			continue
		}
		few, _ := sqlRows(r.in[small])
		hop := r.in[big].op == "hop" && r.kind == "inner"
		at := -1
		if hop {
			if few > gtFew || r.in[small].op == "scan" && len(r.in[small].conj) == 0 {
				continue
			}
		} else {
			if few > gtFew {
				continue
			}
			for i, e := range r.eq {
				a, b := e[big], e[small]
				if b.op == "col" && a.op == "col" && (sqlPhys(a.typ) == sqlPhys(b.typ) || sqlInteger(a.typ) && sqlInteger(b.typ)) && x.canAsk(r.in[big], a) && gtSize(r.in[big], a.col) > gtWorth*few {
					at = i
					break
				}
			}
			if at < 0 {
				continue
			}
		}
		f, err := x.flow(r.in[small])
		if err != nil {
			return nil, nil, err
		}
		st := &gtStash{in: x.toBag(f), m: x.m}
		f.bag = st
		all, err := st.keep(gtFew)
		if err != nil {
			st.close()
			return nil, nil, err
		}
		var o *sqlFlow
		y := r.in[big]
		switch {
		case !all:
			o, err = x.flow(y)
		case hop:
			var ends *gtSet
			if ends, err = gtEndsOf(r, small, f, st); err == nil {
				o, err = x.hopFlow(y, ends)
			}
		default:
			e := r.eq[at]
			var vals []TypedValue
			seen := map[typedI128]bool{}
			texts := map[string]bool{}
			class := gtClass(sqlPhys(e[small].typ))
			for _, b := range st.out {
				for i := range b.n {
					v := gtValue(&b.cols[f.at[e[small].col]], class, i)
					if v.State != TypedPresent || class == tqClassInt && seen[v.Num] || class != tqClassInt && texts[string(v.B)] {
						continue
					}
					if class == tqClassInt {
						seen[v.Num] = true
					} else {
						texts[string(v.B)] = true
					}
					vals = append(vals, v)
				}
			}
			ask := e[big]
			if e[small].typ != ask.typ { // integers of two types
				c := *ask
				c.typ = e[small].typ
				ask = &c
			}
			if u, ok := x.ask1(y, ask, vals); ok {
				y = u
			}
			o, err = x.flow(y)
		}
		if err != nil {
			st.close()
			return nil, nil, err
		}
		if small == 0 {
			return f, o, nil
		}
		return o, f, nil
	}
	if l, err = x.flow(r.in[0]); err != nil {
		return nil, nil, err
	}
	z, err = x.flow(r.in[1])
	return l, z, err
}

// gtSize is how many rows the scan below r has that gives a column.
func gtSize(r *sqlRel, id int) float64 {
	if r.op == "scan" {
		return float64(r.src.rows)
	}
	for _, in := range r.in {
		if slices.Contains(in.out, id) {
			return gtSize(in, id)
		}
	}
	a, _ := sqlRead(r)
	return a
}

// gtEndsOf has the names of the vertices that rows of the other side of a hop are for.
func gtEndsOf(r *sqlRel, small int, f *sqlFlow, st *gtStash) (*gtSet, error) {
	h := r.in[1-small].hop
	var l []*sqlExpr
	k := gtKeyerOf(&h.ends[1-b2i(h.back)], &l)
	at := make([]int, len(l))
	for i, e := range l {
		p, ok := f.at[e.col]
		if e.op != "col" || !ok {
			return nil, nil // a cast: ends are not known here, and compared by the join
		}
		at[i] = p
	}
	k.placed(at)
	s := &gtSet{}
	var buf []byte
	for _, b := range st.out {
		for i := range b.n {
			var ok bool
			if buf, ok = k.append(buf[:0], b.cols, i); ok {
				s.put(buf)
			}
		}
	}
	return s, nil
}

var _ context.Context

// gtIndexed says whether an index that answers for this generation begins with a field.
func (s *Store) gtIndexed(t *Relation, field int) bool {
	l, err := s.indexesOf(t.from.ID)
	if err != nil || len(l) == 0 {
		return false
	}
	src, err := s.tqSourceOf(t.rd, &t.query)
	if err != nil {
		return false
	}
	ix, _, _ := s.tqIndexes(t.rd, src, &RecordsQuery{Where: &QueryExpr{}})
	ok := false
	for _, x := range ix {
		ok = ok || x.fields[0].field == field
		x.ix.Close()
	}
	return ok
}
