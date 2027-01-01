package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/maphash"
	"iter"
	"math"
	"slices"
	"strconv"
	"strings"
)

// ---- graphs that a request declares --------------------------------------------------------------

// SQLGraph is a property graph over sources of the request: every row of a source of vertices is a vertex, every row of one of edges an edge. Nothing is
// stored for it. An edge whose end is no row matches nothing.
type SQLGraph struct {
	Vertices []SQLGraphVertices `json:"vertices"`
	Edges    []SQLGraphEdges    `json:"edges"`
}

// SQLGraphVertices is a source of vertices. Its columns are their properties.
type SQLGraphVertices struct {
	From  string   `json:"from"`            // a name of the request
	Label string   `json:"label,omitempty"` // of them all; none: the name. No two sources of vertices have the same one
	Key   []string `json:"key,omitempty"`   // what tells them apart; none: the primary key. Another one is believed
}

// SQLGraphEdges is a source of edges.
type SQLGraphEdges struct {
	From   string      `json:"from"`
	Label  string      `json:"label,omitempty"`
	Key    []string    `json:"key,omitempty"`
	Source SQLGraphEnd `json:"source"`
	Target SQLGraphEnd `json:"target"`
}

// SQLGraphEnd says which vertex is an end of an edge: that of a label whose key these columns have.
type SQLGraphEnd struct {
	Vertices string   `json:"vertices"`
	Fields   []string `json:"fields"`
}

const gtTabsMax = 64 // sources of a graph

// gtTab is a source of elements.
type gtTab struct {
	label string
	src   *sqlSource
	key   []int // fields
	ends  [2]gtTabEnd
}

type gtTabEnd struct {
	tab int // of vertices
	at  []int
}

// gtGraph is a graph that is open at one state.
type gtGraph struct {
	name  string
	verts []*gtTab
	edges []*gtTab
	whole bool // every end of an edge is a vertex: the store has checked it
}

// gtKeyType says whether values of a type can tell elements apart. Floats cannot: -0 equals 0, and has another name.
func gtKeyType(t TypedType) bool { return t.Kind != 0 && !sqlFloats(t) && !t.vector() }

// gtDeclared makes a graph of its declaration; srcs are the sources, vertices first.
func gtDeclared(name string, d *SQLGraph, srcs []*sqlSource) (*gtGraph, error) {
	g := &gtGraph{name: name}
	bad := func(format string, a ...any) error {
		return fmt.Errorf("%w: graph %q: %s", errSQL, name, fmt.Sprintf(format, a...))
	}
	field := func(src *sqlSource, l []string) (out []int, err error) {
		for _, n := range l {
			i := slices.IndexFunc(src.fields, func(f sqlField) bool { return f.name == n })
			if i < 0 {
				return nil, bad("source %q has no field %q", src.name, n)
			}
			if f := &src.fields[i]; f.why != "" || !gtKeyType(f.typ) {
				return nil, bad("field %q of source %q tells no elements apart (%s)", n, src.name, cmp.Or(f.why, sqlTypeName(f.typ)))
			}
			if slices.Contains(out, i) {
				return nil, bad("field %q is named twice", n)
			}
			out = append(out, i)
		}
		return out, nil
	}
	tab := func(src *sqlSource, from, label string, key []string) (*gtTab, error) {
		if len(key) == 0 {
			if t, ok := src.handle.(*Relation); ok {
				for k := 1; ; k++ {
					i := slices.IndexFunc(t.fields, func(f RelField) bool { return f.Key == k })
					if i < 0 {
						break
					}
					key = append(key, t.fields[i].Name)
				}
			}
			if len(key) == 0 {
				return nil, bad("source %q has no key of its own: say which fields tell its rows apart", from)
			}
		}
		t := &gtTab{label: cmp.Or(label, from), src: src}
		var err error
		t.key, err = field(src, key)
		return t, err
	}
	if len(d.Vertices) == 0 || len(d.Vertices)+len(d.Edges) > gtTabsMax || len(srcs) != len(d.Vertices)+len(d.Edges) {
		return nil, bad("it has 1 to %d sources, one of vertices at least", gtTabsMax)
	}
	for i, v := range d.Vertices {
		t, err := tab(srcs[i], v.From, v.Label, v.Key)
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(g.verts, func(o *gtTab) bool { return o.label == t.label }) {
			return nil, bad("two sources of vertices have the label %q", t.label)
		}
		g.verts = append(g.verts, t)
	}
	for i, e := range d.Edges {
		t, err := tab(srcs[len(d.Vertices)+i], e.From, e.Label, e.Key)
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(g.edges, func(o *gtTab) bool { return o.label == t.label }) {
			return nil, bad("two sources of edges have the label %q", t.label)
		}
		for k, end := range []SQLGraphEnd{e.Source, e.Target} {
			at := slices.IndexFunc(g.verts, func(o *gtTab) bool { return o.label == end.Vertices })
			if at < 0 {
				return nil, bad("edges %q end at vertices %q, which there are none of", t.label, end.Vertices)
			}
			l, err := field(t.src, end.Fields)
			if err != nil {
				return nil, err
			}
			v := g.verts[at]
			if len(l) != len(v.key) {
				return nil, bad("edges %q name a vertex %q by %d fields, its key has %d", t.label, end.Vertices, len(l), len(v.key))
			}
			for i := range l {
				x, y := t.src.fields[l[i]], v.src.fields[v.key[i]]
				if x.typ.Kind != y.typ.Kind && !(sqlExact(x.typ) && sqlExact(y.typ)) {
					return nil, bad("edges %q: field %q is a %s, the vertex has a %s", t.label, x.name, sqlTypeName(x.typ), sqlTypeName(y.typ))
				}
			}
			t.ends[k] = gtTabEnd{at, l}
		}
		g.edges = append(g.edges, t)
	}
	return g, nil
}

// digest names a declaration: with the sources it says what the graph is.
func (d *SQLGraph) digest() string {
	b, _ := json.Marshal(d)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// ---- patterns as they are written ------------------------------------------------------------------

// gtElem is an element of a path pattern.
type gtElem struct {
	at       int
	edge     bool
	name     sqlTok // kind 0: none
	labels   []sqlTok
	where    *sqlNode
	dir      int  // 1 from left to right, -1 from right to left, 0 either way
	quant    bool // it stands for min to max edges
	min, max int64
}

type gtPath struct {
	at    int
	name  sqlTok
	mode  string // walk, trail, acyclic, simple
	pick  string // "", any, all: of the shortest ones between two vertices
	elems []*gtElem
}

// gtTable is what GRAPH_TABLE says after the name of the graph.
type gtTable struct {
	paths []*gtPath
	where *sqlNode
	items []sqlItem
	rows  []sqlTok // ONE ROW PER VERTEX (v), or STEP (v, e, w)
	rowAt int
}

const gtNoEnd = math.MaxInt32 // of a quantifier

// graphTable reads what is between the parentheses of GRAPH_TABLE.
func (p *sqlParser) graphTable(f *sqlFrom) (err error) {
	f.op = "graph"
	if f.name, err = p.ident("the name of a graph"); err != nil {
		return err
	}
	if p.took("for") {
		if !p.took("system_version", "as", "of") && !p.took("version", "as", "of") {
			return p.fail(p.tok().at, "expected SYSTEM_VERSION AS OF, found %s", p.found())
		}
		t := p.tok()
		if t.kind != 'n' || strings.Trim(t.text, "0123456789") != "" {
			return p.fail(t.at, "a version is a whole number, found %s", p.found())
		}
		f.version = t.text
		p.i++
	}
	if err := p.want("match"); err != nil {
		return err
	}
	g := &gtTable{}
	f.graph = g
	n := 0
	for {
		x, err := p.graphPath()
		if err != nil {
			return err
		}
		if n += len(x.elems); n > sqlMaxDepth {
			return p.fail(x.at, "a pattern of more than %d elements", sqlMaxDepth)
		}
		if g.paths = append(g.paths, x); !p.took(",") {
			break
		}
	}
	if p.is("keep") {
		return p.refuse(p.tok().at, "KEEP")
	}
	if p.took("where") {
		if g.where, err = p.expr(); err != nil {
			return err
		}
	}
	if at := p.tok().at; p.took("one", "row", "per") {
		g.rowAt = at
		want := 0
		switch {
		case p.took("match"):
		case p.took("vertex"), p.took("node"):
			want = 1
		case p.took("step"):
			want = 3
		default:
			return p.fail(p.tok().at, "expected MATCH, VERTEX or STEP, found %s", p.found())
		}
		if want > 0 {
			if g.rows, err = p.idents("a variable"); err != nil {
				return err
			}
			if len(g.rows) != want {
				return p.fail(at, "ONE ROW PER VERTEX (v) has one variable, ONE ROW PER STEP (v, e, w) three")
			}
		}
		if p.is("in") {
			return p.refuse(p.tok().at, "IN (paths)")
		}
	}
	if err := p.want("columns", "("); err != nil {
		return err
	}
	for {
		var it sqlItem
		t := *p.tok()
		if (t.kind == 'w' || t.kind == 'q') && p.toks[p.i+1].text == "." && p.toks[p.i+1].kind == 'o' && p.toks[p.i+2].text == "*" && p.toks[p.i+2].kind == 'o' {
			p.i += 3
			it.x = &sqlNode{op: "star", at: t.at, name: []sqlTok{t}}
		} else {
			if it.x, err = p.expr(); err != nil {
				return err
			}
			if p.took("as") {
				t := *p.tok()
				if t.kind != 'w' && t.kind != 'q' {
					return p.fail(t.at, "expected a name, found %s", p.found())
				}
				p.i++
				it.name = t.text
			}
		}
		if g.items = append(g.items, it); len(g.items) > sqlMaxCols {
			return p.fail(t.at, "more than %d columns", sqlMaxCols)
		}
		if !p.took(",") {
			break
		}
	}
	return p.want(")", ")")
}

func (p *sqlParser) graphPath() (*gtPath, error) {
	x := &gtPath{at: p.tok().at, mode: "walk"}
	if t := p.tok(); (t.kind == 'w' && !sqlReserved[strings.ToLower(t.text)] || t.kind == 'q') && p.toks[p.i+1].kind == 'o' && p.toks[p.i+1].text == "=" {
		x.name = *t
		p.i += 2
	}
	at := p.tok().at
	switch {
	case p.took("any", "shortest"), p.is("any") && p.toks[p.i+1].kind != 'n' && p.took("any"):
		x.pick = "any"
	case p.took("all", "shortest"):
		x.pick = "all"
	case p.took("all"):
	case p.is("any"), p.is("shortest"):
		return nil, p.refuse(at, "more than one of the shortest paths other than ALL SHORTEST")
	}
	for _, m := range []string{"walk", "trail", "acyclic", "simple"} {
		if p.took(m) {
			if x.mode = m; x.pick != "" && m != "walk" {
				return nil, p.refuse(at, "SHORTEST of "+strings.ToUpper(m)+" paths")
			}
			break
		}
	}
	if !p.took("path") {
		p.took("paths")
	}
	for {
		v, err := p.graphVertex()
		if err != nil {
			return nil, err
		}
		x.elems = append(x.elems, v)
		if !p.is("-") && !p.is("<") {
			break
		}
		e, err := p.graphEdge()
		if err != nil {
			return nil, err
		}
		if x.elems = append(x.elems, e); len(x.elems) > sqlMaxDepth {
			return nil, p.fail(x.at, "a pattern of more than %d elements", sqlMaxDepth)
		}
	}
	return x, nil
}

// graphFill reads [name] [IS label [| label ..]] [WHERE condition], up to end.
func (p *sqlParser) graphFill(x *gtElem, end string) (err error) {
	if t := p.tok(); t.kind == 'q' || t.kind == 'w' && !sqlReserved[strings.ToLower(t.text)] {
		x.name = *t
		p.i++
	}
	if p.took("is") || p.took(":") {
		for {
			t, err := p.ident("a label")
			if err != nil {
				return err
			}
			if x.labels = append(x.labels, t); !p.took("|") {
				break
			}
		}
		if t := p.tok(); t.kind == 'o' && (t.text == "%" || t.text == "(") {
			return p.refuse(t.at, "labels combined by other than |")
		}
	}
	if p.took("where") {
		if x.where, err = p.expr(); err != nil {
			return err
		}
	}
	return p.want(end)
}

func (p *sqlParser) graphVertex() (*gtElem, error) {
	x := &gtElem{at: p.tok().at}
	if err := p.want("("); err != nil {
		return nil, err
	}
	if p.is("(") {
		return nil, p.refuse(x.at, "path patterns in parentheses")
	}
	if err := p.graphFill(x, ")"); err != nil {
		return nil, err
	}
	if t := p.tok(); t.kind == 'o' && (t.text == "{" || t.text == "*" || t.text == "+" || t.text == "?") {
		return nil, p.refuse(t.at, "a quantifier after other than an edge")
	}
	return x, nil
}

func (p *sqlParser) graphEdge() (*gtElem, error) {
	x := &gtElem{at: p.tok().at, edge: true, min: 1, max: 1}
	left := p.took("<")
	if err := p.want("-"); err != nil {
		return nil, err
	}
	right := false
	if p.took("[") {
		if err := p.graphFill(x, "]"); err != nil {
			return nil, err
		}
		if err := p.want("-"); err != nil {
			return nil, err
		}
		right = p.took(">")
	} else {
		right = p.took(">")
	}
	switch {
	case left && !right:
		x.dir = -1
	case right && !left:
		x.dir = 1
	}
	t := p.tok()
	num := func() (int64, error) {
		t := p.tok()
		n, err := strconv.ParseInt(t.text, 10, 31)
		if t.kind != 'n' || err != nil || n >= gtNoEnd {
			return 0, p.fail(t.at, "expected a number of edges, found %s", p.found())
		}
		p.i++
		return n, nil
	}
	var err error
	switch {
	case p.took("*"):
		x.quant, x.min, x.max = true, 0, gtNoEnd
	case p.took("+"):
		x.quant, x.min, x.max = true, 1, gtNoEnd
	case p.is("?"):
		return nil, p.refuse(t.at, "? ({0,1} says it)")
	case p.took("{"):
		x.quant, x.min, x.max = true, 0, gtNoEnd
		if !p.is(",") {
			if x.min, err = num(); err != nil {
				return nil, err
			}
			x.max = x.min
		}
		if p.took(",") {
			if x.max = gtNoEnd; !p.is("}") {
				if x.max, err = num(); err != nil {
					return nil, err
				}
			}
		}
		if err := p.want("}"); err != nil {
			return nil, err
		}
		if x.max < x.min || x.max == 0 {
			return nil, p.fail(t.at, "from %d to %d edges", x.min, x.max)
		}
	}
	return x, nil
}

// ---- what patterns mean ------------------------------------------------------------------------------

// gtEnd names a vertex or an edge by expressions: which source it is of, and its key there; or both in one, as paths have them (gtAppend), where sources have
// keys of different forms.
type gtEnd struct {
	tag  *sqlExpr
	key  []*sqlExpr
	pack *sqlExpr
}

// gtVar is a variable, or an element without a name.
type gtVar struct {
	name   string
	at     int
	edge   bool
	elem   *gtElem
	group  bool  // an edge that stands for many
	iter   int   // 1, 2, 3: of ONE ROW PER
	tabs   []int // the sources that it can be of
	rel    *sqlRel
	id     gtEnd
	ends   [2]gtEnd
	seen   []sqlSeen
	wheres []*sqlNode
}

// gtLink is an edge pattern between two vertices.
type gtLink struct {
	l, r      *gtVar
	e         *gtVar
	x         *gtPath
	len, path int // columns of a hop
}

type gtPathVar struct {
	name  string
	start *gtVar
	links []*gtLink
}

// gtBound is a GRAPH_TABLE while it is bound: functions of elements and paths are found through it.
type gtBound struct {
	b      *sqlBinder
	g      *gtGraph
	vars   []*gtVar
	paths  []*gtPathVar
	number int // the column with the place of a step; -1: none
	used   map[*gtVar]bool
}

// gtHop is an edge pattern with a quantifier as an operator. As it is bound, its inputs are the rows with the first vertex, those with the last, and the edges. A
// planned one has the rows of one side, the edges, and maybe those of the other side again, to know which ends are asked for.
type gtHop struct {
	min, max  int64
	mode      string
	pick      string
	ends      [2]gtEnd // in the first two inputs
	edge      gtEnd    // in the third
	from, to  gtEnd    // in the third
	len, path int      // columns

	back bool  // planned: it goes from the last vertex to the first
	far  []int // planned: columns of the vertex that it arrives at
	twin bool  // an edge may be among the edges twice, once for each direction
	show string
}

// gtSteps makes of a path a row for each of its steps or vertices.
type gtSteps struct {
	verts bool
	n     int      // column: the place of the element, 1 for the first vertex, 2 for the first edge
	cols  [3][]int // the source and the key of the vertex, the edge, and the next vertex
	names *gtNames

	packed [3]bool
}

func (e *gtEnd) exprs() []*sqlExpr {
	if e.pack != nil {
		return []*sqlExpr{e.pack}
	}
	return append([]*sqlExpr{e.tag}, e.key...)
}

// gtOf puts expressions in the places of those of e.
func (e *gtEnd) with(l []*sqlExpr) gtEnd {
	if e.pack != nil {
		return gtEnd{pack: l[0]}
	}
	return gtEnd{tag: l[0], key: l[1:]}
}

var gtPackType = TypedType{Kind: TypedBinary}

// packed is the name in one value.
func (e *gtEnd) packed() *sqlExpr {
	if e.pack != nil {
		return e.pack
	}
	types := gtTypes(e.key)
	return gtRow("pack", gtPackType, func(a []TypedValue) (TypedValue, error) {
		return TypedBytes(gtName(nil, int(a[0].Int()), types, a[1:])), nil
	}, e.exprs()...)
}

func gtTag(i int) *sqlExpr { return sqlLit(sqlInt, TypedInt(int64(i))) }

// same says that two ends are one element.
func (b *sqlBinder) gtSame(x, y *gtEnd) []*sqlExpr {
	no := []*sqlExpr{sqlTruth(false)}
	if x.pack != nil || y.pack != nil {
		return []*sqlExpr{sqlNew("=", sqlBool, x.packed(), y.packed())}
	}
	var out []*sqlExpr
	if x.tag.op == "lit" && y.tag.op == "lit" {
		if x.tag.val.Num != y.tag.val.Num {
			return no
		}
	} else {
		out = append(out, sqlNew("=", sqlBool, x.tag, y.tag))
	}
	if len(x.key) != len(y.key) {
		return no
	}
	for i := range x.key {
		l, r, err := b.pair(0, x.key[i], y.key[i])
		if err != nil { // keys of different types: then they are of different sources
			return no
		}
		out = append(out, sqlNew("=", sqlBool, l, r))
	}
	return out
}

func (b *sqlBinder) scanOf(src *sqlSource) *sqlRel {
	r := &sqlRel{op: "scan", src: src}
	for i, x := range src.fields {
		r.out, r.fields = append(r.out, b.column(x.name, x.typ, x.null)), append(r.fields, i)
		b.cols[len(b.cols)-1].why = x.why
	}
	return r
}

func (b *sqlBinder) refs(r *sqlRel, at []int) (out []*sqlExpr) {
	for _, i := range at {
		out = append(out, b.ref(r.out[i]))
	}
	return out
}

// gtWay is a source of edges read along them, or against them.
type gtWay struct {
	tab int
	rev bool
}

func gtWays(v *gtVar) (out []gtWay) {
	for _, t := range v.tabs {
		if v.elem.dir >= 0 {
			out = append(out, gtWay{t, false})
		}
		if v.elem.dir <= 0 {
			out = append(out, gtWay{t, true})
		}
	}
	return out
}

// make gives a variable its rows. exist: only edges that begin at a vertex which there is.
func (x *gtBound) make(v *gtVar, exist bool) error {
	b := x.b
	type branch struct {
		r     *sqlRel
		ident [3]gtEnd // itself, and of an edge its ends
		props map[string]*sqlExpr
	}
	var l []branch
	var names []string
	parts := 1
	one := func(t *gtTab, tag int, way *gtWay) {
		r := b.scanOf(t.src)
		y := branch{r: r, props: map[string]*sqlExpr{}}
		y.ident[0] = gtEnd{tag: gtTag(tag), key: b.refs(r, t.key)}
		for _, k := range y.ident[0].key {
			if k.null {
				r.conj = append(r.conj, sqlNot(sqlNew("isnull", sqlBool, k)))
			}
		}
		for i, f := range t.src.fields {
			y.props[f.name] = b.ref(r.out[i])
			if !slices.Contains(names, f.name) {
				names = append(names, f.name)
			}
		}
		if way != nil {
			from, to := t.ends[0], t.ends[1]
			if way.rev {
				from, to = to, from
			}
			if exist && !x.g.whole { // the vertex may be missing
				u := x.g.verts[from.tab]
				z := b.scanOf(u.src)
				j := &sqlRel{op: "join", kind: "semi", in: []*sqlRel{r, z}, out: r.out}
				for i, k := range u.key {
					p, q, _ := b.pair(0, b.ref(r.out[from.at[i]]), b.ref(z.out[k]))
					j.eq = append(j.eq, [2]*sqlExpr{p, q})
				}
				y.r = j
			}
			y.ident[1], y.ident[2] = gtEnd{tag: gtTag(from.tab), key: b.refs(r, from.at)}, gtEnd{tag: gtTag(to.tab), key: b.refs(r, to.at)}
			if v.elem.dir == 0 && way.rev && from.tab == to.tab { // an edge from a vertex to itself is there once
				r.conj = append(r.conj, sqlNot(sqlJoined("and", b.gtSame(&y.ident[1], &y.ident[2]))))
			}
		}
		l = append(l, y)
	}
	if v.edge {
		parts = 3
		for _, w := range gtWays(v) {
			one(x.g.edges[w.tab], w.tab, &w)
		}
	} else {
		for _, t := range v.tabs {
			one(x.g.verts[t], t, nil)
		}
	}
	v.seen = nil
	if len(l) == 1 {
		y := l[0]
		v.rel, v.id, v.ends = y.r, y.ident[0], [2]gtEnd(y.ident[1:])
		for _, n := range names {
			v.seen = append(v.seen, sqlSeen{v.name, n, y.props[n].col, true})
		}
		return nil
	}
	u := &sqlRel{op: "union"}
	outs := make([][]*sqlExpr, len(l))
	add := func(name string, parts []*sqlExpr) *sqlExpr { // parts: nil where a branch has none
		why := ""
		var own []*sqlExpr
		null := false
		for _, e := range parts {
			if e == nil {
				null = true
				continue
			}
			if own, null = append(own, e), null || e.null; e.op == "col" {
				why = cmp.Or(why, b.cols[e.col].why)
			}
		}
		typ := sqlText
		if why == "" {
			var err error
			if typ, err = b.unite(v.at, own); err != nil {
				why, typ = "it has different types, or vectors, in the sources that the pattern is of: give the element a label", sqlText
			}
		}
		for i, k := 0, 0; i < len(parts); i++ {
			e := sqlLit(typ, TypedValue{State: TypedNull})
			e.null = true
			if parts[i] != nil {
				if why == "" {
					e = own[k]
				}
				k++
			}
			outs[i] = append(outs[i], e)
		}
		id := b.column(name, typ, null)
		b.cols[id].why = why
		u.out = append(u.out, id)
		return b.ref(id)
	}
	var ident [3]gtEnd
	for p := range parts {
		// Keys of one form go side by side, others into one value.
		first := &l[0].ident[p]
		alike := true
		for i := range l {
			y := &l[i].ident[p]
			alike = alike && len(y.key) == len(first.key)
			for k := 0; alike && k < len(first.key); k++ {
				alike = gtAlike(y.key[k].typ, first.key[k].typ)
			}
		}
		of := make([][]*sqlExpr, len(l))
		for i := range l {
			y := &l[i].ident[p]
			if of[i] = y.exprs(); !alike {
				of[i] = []*sqlExpr{y.packed()}
				y.pack = of[i][0]
			}
		}
		var made []*sqlExpr
		for k := range of[0] {
			var same []*sqlExpr
			for i := range of {
				same = append(same, of[i][k])
			}
			made = append(made, add("id", same))
		}
		ident[p] = l[0].ident[p].with(made)
	}
	for _, n := range names {
		var parts []*sqlExpr
		for _, y := range l {
			parts = append(parts, y.props[n])
		}
		v.seen = append(v.seen, sqlSeen{v.name, n, add(n, parts).col, true})
	}
	for i, y := range l {
		p := &sqlRel{op: "project", in: []*sqlRel{y.r}, exprs: outs[i]}
		for _, e := range outs[i] {
			p.out = append(p.out, b.column("part", e.typ, e.null))
		}
		u.in = append(u.in, p)
	}
	v.rel, v.id, v.ends = u, ident[0], [2]gtEnd(ident[1:])
	return nil
}

func (x *gtBound) find(t *sqlTok) *gtVar {
	for _, v := range x.vars {
		if v.name != "" && sqlNamed(t, v.name) {
			return v
		}
	}
	return nil
}

func (x *gtBound) pathOf(t *sqlTok) *gtPathVar {
	for _, p := range x.paths {
		if p.name != "" && sqlNamed(t, p.name) {
			return p
		}
	}
	return nil
}

// labels are the sources of an element with these labels.
func (x *gtBound) labels(e *gtElem) (out []int, err error) {
	l := x.g.verts
	if e.edge {
		l = x.g.edges
	}
	for i := range l {
		if len(e.labels) == 0 {
			out = append(out, i)
		}
	}
	for _, t := range e.labels {
		n := len(out)
		for i, y := range l {
			if sqlNamed(&t, y.label) {
				out = append(out, i)
			}
		}
		if len(out) == n {
			return nil, x.b.fail(t.at, "graph %q has no %s with the label %q", x.g.name, map[bool]string{false: "vertices", true: "edges"}[e.edge], t.text)
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// bindGraph makes of a GRAPH_TABLE a relation with its columns.
func (b *sqlBinder) bindGraph(f *sqlFrom) (*sqlRel, []string, error) {
	g := b.graphs[f]
	if g == nil {
		return nil, nil, b.fail(f.at, "there is no graph %q", f.name.text)
	}
	t := f.graph
	x := &gtBound{b: b, g: g, number: -1}
	var links []*gtLink
	variable := func(e *gtElem) (*gtVar, error) {
		tabs, err := x.labels(e)
		if err != nil {
			return nil, err
		}
		if e.name.kind != 0 {
			if v := x.find(&e.name); v != nil {
				if v.edge || e.edge {
					return nil, b.fail(e.at, "%q is an edge, or a vertex, already", e.name.text)
				}
				v.tabs = slices.DeleteFunc(v.tabs, func(t int) bool { return !slices.Contains(tabs, t) })
				if len(v.tabs) == 0 {
					return nil, b.fail(e.at, "%q has labels here that exclude those before", e.name.text)
				}
				if e.where != nil {
					v.wheres = append(v.wheres, e.where)
				}
				return v, nil
			}
		}
		v := &gtVar{name: e.name.text, at: e.at, edge: e.edge, elem: e, tabs: tabs, group: e.quant}
		if len(tabs) == 0 {
			return nil, b.fail(e.at, "graph %q has no edges", g.name)
		}
		if e.where != nil {
			v.wheres = append(v.wheres, e.where)
		}
		x.vars = append(x.vars, v)
		return v, nil
	}
	for _, p := range t.paths {
		edges := len(p.elems) / 2
		if (p.pick != "" || p.mode != "walk") && edges != 1 {
			return nil, nil, b.refuse(p.at, "SHORTEST, TRAIL, ACYCLIC and SIMPLE of a path of other than one edge pattern")
		}
		y := &gtPathVar{name: p.name.text}
		for i, e := range p.elems {
			if e.edge {
				if e.max == gtNoEnd && p.pick == "" && p.mode == "walk" {
					return nil, nil, b.fail(e.at, "paths of any length can be without number: say ANY SHORTEST, ALL SHORTEST, TRAIL, ACYCLIC or SIMPLE, or {m,n}")
				}
				continue
			}
			v, err := variable(e)
			if err != nil {
				return nil, nil, err
			}
			if i == 0 {
				y.start = v
				continue
			}
			w := p.elems[i-1]
			if p.pick != "" || p.mode != "walk" {
				w.quant = true
			}
			ev, err := variable(w)
			if err != nil {
				return nil, nil, err
			}
			k := &gtLink{l: y.start, r: v, e: ev, x: p, len: -1, path: -1}
			if n := len(y.links); n > 0 {
				k.l = y.links[n-1].r
			}
			y.links, links = append(y.links, k), append(links, k)
		}
		if y.name != "" {
			if x.find(&p.name) != nil || x.pathOf(&p.name) != nil {
				return nil, nil, b.fail(p.at, "%q is named twice", y.name)
			}
		}
		x.paths = append(x.paths, y)
	}
	for _, p := range x.paths {
		if p.name != "" && slices.ContainsFunc(x.vars, func(v *gtVar) bool { return strings.EqualFold(v.name, p.name) }) {
			return nil, nil, b.fail(f.at, "%q is a path and an element", p.name)
		}
	}
	x.narrow(links)
	for _, v := range x.vars {
		exist := false
		for _, k := range links {
			exist = exist || k.e == v && v.group && v.elem.max > 1
		}
		if err := x.make(v, exist); err != nil {
			return nil, nil, err
		}
	}
	if len(t.rows) > 0 {
		if len(x.paths) != 1 {
			return nil, nil, b.refuse(t.rowAt, "ONE ROW PER %s of more than one path", map[bool]string{true: "VERTEX", false: "STEP"}[len(t.rows) == 1])
		}
		if len(x.paths[0].links) == 0 && len(t.rows) == 3 {
			return nil, nil, b.fail(t.rowAt, "a path of one vertex has no steps")
		}
		for i := range t.rows {
			n := &t.rows[i]
			if x.find(n) != nil || x.pathOf(n) != nil {
				return nil, nil, b.fail(n.at, "%q is named twice", n.text)
			}
			v := &gtVar{name: n.text, at: n.at, edge: i == 1, iter: i + 1, elem: &gtElem{dir: 1}}
			if v.edge {
				for _, k := range links {
					v.tabs = append(v.tabs, k.e.tabs...)
				}
				slices.Sort(v.tabs)
				v.tabs = slices.Compact(v.tabs)
			} else {
				for i := range g.verts {
					v.tabs = append(v.tabs, i)
				}
			}
			if err := x.make(v, false); err != nil {
				return nil, nil, err
			}
			x.vars = append(x.vars, v)
		}
	}
	for _, k := range links {
		if k.e.group {
			k.len, k.path = b.column("length", sqlInt, false), b.column("path", TypedType{Kind: TypedBinary}, false)
		}
	}
	// Conditions and columns.
	bind := func(n *sqlNode, late bool, only *gtVar) (*sqlExpr, error) {
		if err := x.groups(n, only); err != nil {
			return nil, err
		}
		sc := &sqlScope{}
		for _, v := range x.vars {
			if only == nil && !v.group && (late || v.iter == 0) || v == only {
				sc.seen = append(sc.seen, v.seen...)
			}
		}
		return b.expr(&sqlCtx{sc: sc, within: " in GRAPH_TABLE (ONE ROW PER STEP gives a row for every edge, to be grouped outside)", graph: x, late: late}, n)
	}
	conds := func(n *sqlNode, only *gtVar) ([]*sqlExpr, error) {
		e, err := bind(n, false, only)
		if err == nil {
			e, err = b.truth(n.at, e)
		}
		if err != nil {
			return nil, err
		}
		if e.op == "and" {
			return e.kids, nil
		}
		return []*sqlExpr{e}, nil
	}
	var conj []*sqlExpr
	for _, v := range x.vars {
		for _, w := range v.wheres {
			only := v
			if !v.group {
				only = nil
			}
			l, err := conds(w, only)
			if err != nil {
				return nil, nil, err
			}
			if v.group {
				v.rel = b.filter(v.rel, l)
			} else {
				conj = append(conj, l...)
			}
		}
	}
	if t.where != nil {
		l, err := conds(t.where, nil)
		if err != nil {
			return nil, nil, err
		}
		conj = append(conj, l...)
	}
	var vals []*sqlExpr
	var names []string
	for _, it := range t.items {
		if it.x.op == "star" {
			v := x.find(&it.x.name[0])
			if v == nil || v.group {
				return nil, nil, b.fail(it.x.at, "%q is no single vertex or edge", it.x.name[0].text)
			}
			for _, c := range v.seen {
				if why := b.cols[c.id].why; why != "" {
					return nil, nil, b.refuse(it.x.at, "* over property %q (%s): name the others", c.name, why)
				}
				vals, names = append(vals, b.ref(c.id)), append(names, c.name)
			}
			continue
		}
		e, err := bind(it.x, true, nil)
		if err != nil {
			return nil, nil, err
		}
		if e.typ.Kind == 0 || e.soft {
			if e, err = b.cast(it.x.at, e, sqlText); err != nil {
				return nil, nil, err
			}
		}
		name := it.name
		if name == "" {
			switch it.x.op {
			case "name":
				name = it.x.name[len(it.x.name)-1].text
			case "call":
				name = it.x.text
			default:
				return nil, nil, b.fail(it.x.at, "a column that is computed needs a name (AS)")
			}
		}
		vals, names = append(vals, e), append(names, name)
	}
	for i, n := range names {
		if slices.Contains(names[:i], n) {
			return nil, nil, b.fail(f.at, "two columns are called %q: give one another name (AS)", n)
		}
	}
	r, sub, err := x.join(links, t, &conj, &vals)
	if err != nil {
		return nil, nil, err
	}
	p := &sqlRel{op: "project", in: []*sqlRel{r}}
	for i, e := range vals {
		e = sub(e)
		p.exprs, p.out = append(p.exprs, e), append(p.out, b.column(names[i], e.typ, e.null))
	}
	return p, names, nil
}

// groups refuses names of edges that stand for many where one is needed.
func (x *gtBound) groups(n *sqlNode, only *gtVar) error {
	if n == nil {
		return nil
	}
	if n.op == "name" && len(n.name) == 2 {
		if v := x.find(&n.name[0]); v != nil && v.group && v != only {
			return x.b.refuse(n.at, "%q stands for all edges of a path: ONE ROW PER STEP (v, e, w) gives each of them", n.name[0].text)
		} else if only != nil && v != nil && v != only {
			return x.b.refuse(n.at, "a condition of an edge with a quantifier that names another element")
		}
	}
	for _, k := range n.kids {
		if err := x.groups(k, only); err != nil {
			return err
		}
	}
	return nil
}

// narrow leaves out sources that no edge pattern allows. It changes no answer, and where nothing would be left it does nothing.
func (x *gtBound) narrow(links []*gtLink) {
	var was [][]int
	for _, v := range x.vars {
		was = append(was, slices.Clone(v.tabs))
	}
	for again := true; again; {
		again = false
		for _, k := range links {
			if k.e.elem.min == 0 {
				continue
			}
			one := k.e.elem.max == 1
			var l, r, e []int
			for _, w := range gtWays(k.e) {
				t := x.g.edges[w.tab]
				a, z := t.ends[0].tab, t.ends[1].tab
				if w.rev {
					a, z = z, a
				}
				from, to := slices.Contains(k.l.tabs, a), slices.Contains(k.r.tabs, z)
				if from && (to || !one) {
					l = append(l, a)
				}
				if to && (from || !one) {
					r = append(r, z)
				}
				if from && to || !one {
					e = append(e, w.tab)
				}
			}
			for _, y := range []struct {
				v    *gtVar
				tabs []int
			}{{k.l, l}, {k.r, r}, {k.e, e}} {
				slices.Sort(y.tabs)
				y.tabs = slices.Compact(y.tabs)
				if y.tabs = slices.DeleteFunc(y.tabs, func(t int) bool { return !slices.Contains(y.v.tabs, t) }); len(y.tabs) == 0 {
					for i, v := range x.vars {
						v.tabs = was[i]
					}
					return
				}
				if len(y.tabs) < len(y.v.tabs) {
					y.v.tabs, again = y.tabs, true
				}
			}
		}
	}
}

// join puts the relations of all elements together. sub replaces columns of elements that are not read at all, since an edge says what is asked of them.
func (x *gtBound) join(links []*gtLink, t *gtTable, conj, vals *[]*sqlExpr) (_ *sqlRel, sub func(*sqlExpr) *sqlExpr, err error) {
	b := x.b
	// What is known of a vertex by an edge at it need not be read from the vertex.
	swap := map[int]*sqlExpr{}
	sub = func(e *sqlExpr) *sqlExpr {
		if len(swap) == 0 {
			return e
		}
		y, _ := sqlMap(e, func(e *sqlExpr) (*sqlExpr, error) {
			if z := swap[e.col]; e.op == "col" && z != nil {
				return z, nil
			}
			return nil, nil
		})
		return y
	}
	need := map[int]bool{}
	for _, l := range [][]*sqlExpr{*conj, *vals} {
		for _, e := range l {
			sqlWalk(e, func(y *sqlExpr) {
				if y.op == "col" {
					need[y.col] = true
				}
			})
		}
	}
	gone := map[*gtVar]bool{}
	elide := func(v *gtVar, by *gtEnd) bool {
		if gone[v] || v.rel.op != "scan" || by.pack != nil || v.id.pack != nil || by.tag.op != "lit" || by.tag.val.Num != v.id.tag.val.Num || len(by.key) != len(v.id.key) {
			return false
		}
		own := map[int]*sqlExpr{}
		for i, k := range v.id.key {
			if by.key[i].typ != k.typ {
				return false
			}
			own[k.col] = by.key[i]
		}
		for _, id := range v.rel.out {
			if need[id] && own[id] == nil {
				return false
			}
		}
		for id, e := range own {
			swap[id] = e
		}
		v.id = *by
		gone[v] = true
		return true
	}
	if x.g.whole {
		for _, k := range links {
			if !k.e.group {
				elide(k.l, &k.e.ends[0])
				elide(k.r, &k.e.ends[1])
			}
		}
	}
	type comp struct {
		rels []*sqlRel
		conj []*sqlExpr
	}
	of := map[*gtVar]*comp{}
	var comps []*comp
	rel := func(c *comp) *sqlRel {
		r := c.rels[0]
		for _, y := range c.rels[1:] {
			r = &sqlRel{op: "join", kind: "inner", in: []*sqlRel{r, y}, out: slices.Concat(r.out, y.out)}
		}
		return b.filter(r, c.conj)
	}
	merge := func(a, z *comp) *comp {
		if a == z {
			return a
		}
		a.rels, a.conj = append(a.rels, z.rels...), append(a.conj, z.conj...)
		for v, c := range of {
			if c == z {
				of[v] = a
			}
		}
		comps = slices.DeleteFunc(comps, func(c *comp) bool { return c == z })
		return a
	}
	for _, v := range x.vars {
		if v.edge || v.iter > 0 {
			continue
		}
		c := &comp{}
		if !gone[v] {
			c.rels = []*sqlRel{v.rel}
		}
		of[v] = c
		comps = append(comps, c)
	}
	for _, k := range links {
		if k.e.group {
			continue
		}
		c := merge(of[k.l], of[k.r])
		c.rels = append(c.rels, k.e.rel)
		for i, v := range []*gtVar{k.l, k.r} {
			if gone[v] && v.id.pack == nil && v.id.tag == k.e.ends[i].tag && slices.Equal(v.id.key, k.e.ends[i].key) {
				continue
			}
			c.conj = append(c.conj, b.gtSame(&k.e.ends[i], &v.id)...)
		}
	}
	for _, k := range links {
		if !k.e.group {
			continue
		}
		h := &gtHop{min: k.e.elem.min, max: k.e.elem.max, mode: k.x.mode, pick: k.x.pick, edge: k.e.id, from: k.e.ends[0], to: k.e.ends[1],
			len: k.len, path: k.path, twin: k.e.elem.dir == 0}
		l, r, last := of[k.l], of[k.r], k.r
		var also []*sqlExpr
		if l == r { // both ends are in one relation: the far end is read again, and compared
			v := *k.r
			v.elem, v.wheres = &gtElem{}, nil
			if err := x.make(&v, false); err != nil {
				return nil, nil, err
			}
			r = &comp{rels: []*sqlRel{v.rel}}
			also = b.gtSame(&v.id, &k.r.id)
			last = &v
		}
		h.ends = [2]gtEnd{k.l.id, last.id}
		// All names of vertices here are made alike, so that equal ones have equal bytes.
		all := []*gtEnd{&h.from, &h.to, &h.ends[0], &h.ends[1]}
		side := !slices.ContainsFunc(all, func(e *gtEnd) bool { return e.pack != nil || len(e.key) != len(h.from.key) })
		for i := 0; side && i < len(h.from.key); i++ {
			for _, e := range all {
				side = side && gtAlike(e.key[i].typ, h.from.key[i].typ)
			}
		}
		for _, e := range all {
			if e.key = slices.Clone(e.key); !side {
				*e = gtEnd{pack: e.packed()}
			}
		}
		for i := range h.from.key {
			var same []*sqlExpr
			for _, e := range all {
				same = append(same, e.key[i])
			}
			if _, err := b.unite(k.e.at, same); err != nil {
				return nil, nil, err
			}
			for j, e := range all {
				e.key[i] = same[j]
			}
		}
		y := &sqlRel{op: "walk", in: []*sqlRel{rel(l), rel(r), k.e.rel}, hop: h}
		y.out = slices.Concat(y.in[0].out, y.in[1].out, []int{h.len, h.path})
		c := &comp{rels: []*sqlRel{y}, conj: also}
		for v, o := range of {
			if o == l || o == r {
				of[v] = c
			}
		}
		comps = append(slices.DeleteFunc(comps, func(o *comp) bool { return o == l || o == r }), c)
	}
	all := comps[0]
	for _, c := range slices.Clone(comps[1:]) {
		all = merge(all, c)
	}
	for _, e := range *conj {
		all.conj = append(all.conj, sub(e))
	}
	r := rel(all)
	if len(t.rows) == 0 {
		return r, sub, nil
	}
	p := x.paths[0]
	for _, v := range x.along(p) {
		if err := x.alike(t.rowAt, v); err != nil {
			return nil, nil, err
		}
	}
	st := &gtSteps{verts: len(t.rows) == 1, names: x.g.names(), n: x.number}
	if st.n < 0 {
		st.n = b.column("element_number", sqlInt, false)
	}
	least := int64(0)
	for _, k := range p.links {
		least += k.e.elem.min
	}
	y := &sqlRel{op: "steps", in: []*sqlRel{r}, steps: st, exprs: []*sqlExpr{sub(x.pathExpr(p))}, out: append(slices.Clone(r.out), st.n)}
	var at [3]gtEnd
	for _, v := range x.vars[len(x.vars)-len(t.rows):] {
		k := v.iter - 1
		if err := x.alike(v.at, v); err != nil {
			return nil, nil, err
		}
		var made []*sqlExpr
		for _, e := range v.id.exprs() {
			id := b.column("step", e.typ, k > 0 && least == 0)
			st.cols[k] = append(st.cols[k], id)
			made = append(made, b.ref(id))
		}
		at[k], st.packed[k] = v.id.with(made), v.id.pack != nil
		y.out = append(y.out, st.cols[k]...)
	}
	r = y
	for _, v := range x.vars[len(x.vars)-len(t.rows):] {
		k := v.iter - 1
		if by := at[k]; v.rel.op == "scan" && v.id.pack == nil { // one source: its key says all
			by.tag = v.id.tag
			if elide(v, &by) {
				continue
			}
		}
		j := &sqlRel{op: "join", kind: "inner", in: []*sqlRel{r, v.rel}, out: slices.Concat(r.out, v.rel.out)}
		if k > 0 && least == 0 { // a path without an edge has a first vertex alone
			j.kind = "left"
			for _, id := range v.rel.out {
				b.cols[id].null = true
			}
		}
		one := at[k]
		if v.id.pack == nil && v.id.tag.op == "lit" {
			one.tag = v.id.tag
		}
		for _, e := range b.gtSame(&one, &v.id) {
			if e.op != "=" {
				j.conj = append(j.conj, e)
			} else {
				j.eq = append(j.eq, [2]*sqlExpr{e.kids[0], e.kids[1]})
			}
		}
		r = j
	}
	if least == 0 { // what was bound before may be null now
		was := sub
		var again func(e *sqlExpr) *sqlExpr
		again = func(e *sqlExpr) *sqlExpr {
			c := *e
			if c.op == "col" {
				c.null = b.cols[c.col].null
			}
			c.kids = slices.Clone(e.kids)
			for i, k := range c.kids {
				if c.kids[i] = again(k); c.op != "isnull" && c.op != "istrue" && c.op != "isfalse" {
					c.null = c.null || c.kids[i].null
				}
			}
			return &c
		}
		sub = func(e *sqlExpr) *sqlExpr { return again(was(e)) }
	}
	return r, sub, nil
}

// ---- functions of elements and paths --------------------------------------------------------------------------

// gtNames turns tags and keys into names of elements. A name is a JSON array: the label of the source, and the values of the key.
type gtNames struct {
	g     *gtGraph
	types [2][][]TypedType // of the keys of each source of vertices, and of edges
}

func (g *gtGraph) names() *gtNames {
	x := &gtNames{g: g}
	for i, l := range [][]*gtTab{g.verts, g.edges} {
		for _, t := range l {
			var y []TypedType
			for _, k := range t.key {
				y = append(y, t.src.fields[k].typ)
			}
			x.types[i] = append(x.types[i], y)
		}
	}
	return x
}

func (x *gtNames) append(b []byte, kind, tag int, vals []TypedValue) []byte {
	l := x.g.verts
	if kind == 1 {
		l = x.g.edges
	}
	s, _ := json.Marshal(l[tag].label)
	b = append(append(b, '['), s...)
	for i := range vals {
		v, t := vals[i], x.types[kind][tag][i]
		if t.Kind == sqlKindDate {
			v = TypedInt(floorDiv(v.Int(), sqlDayMicros))
		}
		b = sqlAppend(append(b, ','), t, &v)
	}
	return append(b, ']')
}

// alike says that values of two types have the same bytes in a key where they are equal.
func gtAlike(a, b TypedType) bool {
	if a, b = sqlPhys(a), sqlPhys(b); sqlExact(a) && sqlExact(b) {
		return a.Scale == b.Scale
	}
	return a.Kind == b.Kind
}

func gtRow(text string, t TypedType, fn func([]TypedValue) (TypedValue, error), kids ...*sqlExpr) *sqlExpr {
	e := sqlNew("row", t, kids...)
	e.text, e.row = text, fn
	return e
}

// call is a function of an element or a path; ok is false if it is none.
func (x *gtBound) call(c *sqlCtx, n *sqlNode) (e *sqlExpr, ok bool, err error) {
	b := x.b
	arg := func(i int) *sqlTok {
		if i < len(n.kids) && n.kids[i].op == "name" && len(n.kids[i].name) == 1 {
			return &n.kids[i].name[0]
		}
		return nil
	}
	elem := func(i int) (*gtVar, error) {
		if t := arg(i); t != nil {
			if v := x.find(t); v != nil && (v.iter == 0 || c.late) {
				if v.group {
					return nil, b.refuse(n.at, "%q stands for all edges of a path: ONE ROW PER STEP (v, e, w) gives each of them", t.text)
				}
				return v, nil
			}
		}
		return nil, b.fail(n.at, "%s is of a vertex or an edge of the pattern", n.text)
	}
	want := 1
	if n.text == "vertex_equal" || n.text == "edge_equal" {
		want = 2
	}
	switch n.text {
	case "element_id", "vertex_id", "edge_id", "label", "element_number", "vertex_equal", "edge_equal", "path_length", "vertices", "edges":
		if len(n.kids) != want {
			return nil, true, b.fail(n.at, "%s has %d arguments", n.text, want)
		}
	case "matchnum":
		return nil, true, b.refuse(n.at, "MATCHNUM: matches have no order; EDGES(path) names one")
	default:
		return nil, false, nil
	}
	switch n.text {
	case "element_id", "vertex_id", "edge_id", "label":
		v, err := elem(0)
		if err != nil {
			return nil, true, err
		}
		if n.text == "vertex_id" && v.edge || n.text == "edge_id" && !v.edge {
			return nil, true, b.fail(n.at, "%s of the other kind of element", n.text)
		}
		tabs := x.g.verts
		if v.edge {
			tabs = x.g.edges
		}
		names, kind, packed := x.g.names(), b2i(v.edge), v.id.pack != nil
		if n.text == "label" {
			if !packed && v.id.tag.op == "lit" && v.iter < 2 {
				return sqlLit(sqlText, TypedBytes(tabs[v.id.tag.val.Int()].label)), true, nil
			}
			return gtRow("label", sqlText, func(a []TypedValue) (TypedValue, error) {
				tag := 0
				if packed {
					var err error
					if tag, _, err = names.read(a[0].B, kind, nil); err != nil {
						return a[0], err
					}
				} else {
					tag = int(a[0].Int())
				}
				return TypedBytes(tabs[tag].label), nil
			}, v.id.exprs()...), true, nil // all of them: of a step that is missing none has a value
		}
		if err := x.alike(n.at, v); err != nil {
			return nil, true, err
		}
		return gtRow("element_id", sqlText, func(a []TypedValue) (TypedValue, error) {
			if packed {
				tag, vals, err := names.read(a[0].B, kind, nil)
				if err != nil {
					return a[0], err
				}
				return TypedBytes(names.append(nil, kind, tag, vals)), nil
			}
			return TypedBytes(names.append(nil, kind, int(a[0].Int()), a[1:])), nil
		}, v.id.exprs()...), true, nil
	case "vertex_equal", "edge_equal":
		v, err := elem(0)
		if err != nil {
			return nil, true, err
		}
		w, err := elem(1)
		if err != nil {
			return nil, true, err
		}
		if edge := n.text == "edge_equal"; v.edge != edge || w.edge != edge {
			return nil, true, b.fail(n.at, "%s of the other kind of element", n.text)
		}
		return sqlJoined("and", b.gtSame(&v.id, &w.id)), true, nil
	case "element_number":
		v, err := elem(0)
		if err != nil {
			return nil, true, err
		}
		if v.iter == 0 {
			return nil, true, b.fail(n.at, "element_number is of a variable of ONE ROW PER VERTEX or STEP")
		}
		if x.number < 0 {
			x.number = b.column("element_number", sqlInt, false)
		}
		more := int64(v.iter - 1)
		kids := []*sqlExpr{b.ref(x.number)}
		if more > 0 { // null if the step has no edge
			kids = append(kids, v.id.exprs()...)
		}
		return gtRow("element_number "+strconv.Itoa(v.iter), sqlInt, func(a []TypedValue) (TypedValue, error) { return TypedInt(a[0].Int() + more), nil }, kids...), true, nil
	}
	t := arg(0)
	var p *gtPathVar
	if t != nil {
		p = x.pathOf(t)
	}
	if p == nil {
		return nil, true, b.fail(n.at, "%s is of a path: NAME = before its pattern", n.text)
	}
	if n.text == "path_length" {
		fixed := int64(0)
		var sum *sqlExpr
		for _, k := range p.links {
			if !k.e.group {
				fixed++
			} else if y := b.ref(k.len); sum == nil {
				sum = y
			} else {
				sum = sqlNew("+", sqlInt, sum, y)
			}
		}
		lit := sqlLit(sqlInt, TypedInt(fixed))
		if sum == nil {
			return lit, true, nil
		}
		return sqlNew("+", sqlInt, sum, lit), true, nil
	}
	for _, v := range x.along(p) {
		if err := x.alike(n.at, v); err != nil {
			return nil, true, err
		}
	}
	names, kind := x.g.names(), b2i(n.text == "edges")
	return gtRow(n.text, sqlText, func(a []TypedValue) (TypedValue, error) {
		out := []byte{'['}
		err := names.each(a[0].B, func(i, tag int, vals []TypedValue) {
			if i%2 == kind {
				if len(out) > 1 {
					out = append(out, ',')
				}
				out = names.append(out, kind, tag, vals)
			}
		})
		return TypedBytes(append(out, ']')), err
	}, x.pathExpr(p)), true, nil
}

// A path as a value is its elements one after the other, vertices and edges in turns: uvarint length of what follows, uvarint source, the key as an ordered tuple
// (section 16zz6).

func gtName(b []byte, tag int, types []TypedType, vals []TypedValue) []byte {
	b = binary.AppendUvarint(b, uint64(tag))
	for i := range vals {
		b = TypedAppendOrder(b, types[i], &vals[i])
	}
	return b
}

func gtAppend(b, name []byte) []byte {
	return append(binary.AppendUvarint(b, uint64(len(name))), name...)
}

var errGraphPath = fmt.Errorf("sql: a path is damaged")

// read takes an element apart. kind is 0 for a vertex, 1 for an edge.
func (x *gtNames) read(b []byte, kind int, vals []TypedValue) (tag int, _ []TypedValue, err error) {
	t, n := binary.Uvarint(b)
	if n <= 0 || t >= uint64(len(x.types[kind])) {
		return 0, nil, errGraphPath
	}
	b, vals = b[n:], vals[:0]
	for _, y := range x.types[kind][t] {
		v, rest, ok := typedReadOrder(b, sqlPhys(y))
		if !ok {
			return 0, nil, errGraphPath
		}
		vals, b = append(vals, v), rest
	}
	return int(t), vals, nil
}

func gtCut(b []byte) (one, rest []byte, err error) {
	n, k := binary.Uvarint(b)
	if k <= 0 || n > uint64(len(b)-k) {
		return nil, nil, errGraphPath
	}
	return b[k : k+int(n)], b[k+int(n):], nil
}

func (x *gtNames) each(b []byte, fn func(i, tag int, vals []TypedValue)) error {
	var vals []TypedValue
	for i := 0; len(b) > 0; i++ {
		one, rest, err := gtCut(b)
		if err != nil {
			return err
		}
		tag, v, err := x.read(one, i%2, vals)
		if err != nil {
			return err
		}
		fn(i, tag, v)
		vals, b = v, rest
	}
	return nil
}

func gtTypes(l []*sqlExpr) (out []TypedType) {
	for _, e := range l {
		out = append(out, sqlPhys(e.typ))
	}
	return out
}

// along are the elements of a path pattern.
func (x *gtBound) along(p *gtPathVar) []*gtVar {
	out := []*gtVar{p.start}
	for _, k := range p.links {
		out = append(out, k.e, k.r)
	}
	return out
}

// alike refuses names of elements whose keys would be written in another way than those of their sources.
func (x *gtBound) alike(at int, v *gtVar) error {
	if v.id.pack != nil {
		return nil
	}
	l, tabs := x.g.verts, v.tabs
	if v.edge {
		l = x.g.edges
	}
	for _, t := range tabs {
		for i, k := range l[t].key {
			if !gtAlike(v.id.key[i].typ, l[t].src.fields[k].typ) {
				return x.b.refuse(at, "a name for elements whose keys have different types: give the element a label")
			}
		}
	}
	return nil
}

// pathExpr makes the value of a path from its elements and hops.
func (x *gtBound) pathExpr(p *gtPathVar) *sqlExpr {
	type part struct {
		n     int // arguments
		pack  bool
		types []TypedType
	}
	var parts []part
	var kids []*sqlExpr
	add := func(v *gtVar) {
		kids = append(kids, v.id.exprs()...)
		parts = append(parts, part{len(v.id.exprs()), v.id.pack != nil, gtTypes(v.id.key)})
	}
	add(p.start)
	for _, k := range p.links {
		if k.e.group {
			kids = append(kids, x.b.ref(k.path))
			parts = append(parts, part{})
		} else {
			add(k.e)
			add(k.r)
		}
	}
	return gtRow(fmt.Sprintf("path %d", slices.Index(x.paths, p)), TypedType{Kind: TypedBinary}, func(a []TypedValue) (TypedValue, error) {
		var out []byte
		var room [64]byte
		for _, y := range parts {
			switch {
			case y.n == 0:
				out = append(out, a[0].B...)
				y.n = 1
			case y.pack:
				out = gtAppend(out, a[0].B)
			default:
				out = gtAppend(out, gtName(room[:0], int(a[0].Int()), y.types, a[1:y.n]))
			}
			a = a[y.n:]
		}
		return TypedValue{State: TypedPresent, B: out, Size: int64(len(out))}, nil
	}, kids...)
}

var _ = bytes.Equal
var _ context.Context
var _ = hex.EncodeToString
var _ maphash.Hash
var _ iter.Seq[int]
