package main

import (
	"bufio"
	"bytes"
	"cmp"
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"iter"
	"math"
	"math/bits"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"
)

// =============================================================================
// 16zz23. Adjacency: the edges of a graph by their ends, outgoing and incoming, in compressed pages bound to one generation (`zeros3 records adjacency`, DF261)
//
// The records of a collection are the edges of a directed graph: each has two ends, if wanted a label, and an identity, its key. Which edges leave or enter
// a vertex is then a question over all records. An adjacency index answers it from a page or two. It is derived: the records are the authority for
// every edge, the index can always be made again, and it answers for exactly one state of them.
//
// Definition. AdjacencyDef: the source, the format and schema that say how a record is read (as in section 16zz7), the fields of both ends, which are int, uint, text or
// binary and in every record, a field for the label, which may be missing or null, and fields whose values the index carries (include). Its SHA-256 over canonical JSON is its identity. Edges
// with the same ends and label are different edges (a multigraph), and an edge may end where it begins.
//
// Numbers. Pages name vertices and labels by numbers. Ends that are small integers are their own numbers (form "number"). Others get numbers in the order of their
// values when the index is built, and the next ones after that (form "name"): a name is then stored once and not with each edge. A number means a vertex in one generation of the index only.
//
// Order. For either direction all edges are in the order of (vertex, label, other end, key), by numbers. The edges of a vertex follow each other; those with one label
// do, too, so a label is found without reading the others.
//
// Form. An index is a record collection, as those of section 16zz7 are, and everything that keeps, moves, checks and deletes collections does so with it.
// Its keys (u32, u64 big-endian; an ordered number is one byte n and n bytes, big-endian):
//
//	00 'd' definition    00 's' state (JSON)
//	01 first name            a page of names: uvarint the first one's number | uvarint how many | texts. Numbers and names ascend together
//	02 u64 first number      the first name of the page that begins with this number
//	03 name                  uvarint number of a vertex that came after the build       04 u64 number   its name
//	05 label                 uvarint number
//	06 u32 run | direction (0 out, 1 in) | place     a page of edges from this place on, up to that of the next page. Run 0 is the base
//
// A place is ordered numbers of vertex, label and other end, and the bytes of a key, as many of them as tell the page's first edge from the one before.
//
//	page   flags (1: edits, 2: keys) | uvarint edges | uvarint lists | lists | neighbours | 2 bits an edge: what the edit does | keys | each included field
//	list   uvarint 2*(vertex - the one before) + 1 if a label follows | uvarint label, less the one before of the same vertex | uvarint edges-1 | uvarint bytes of neighbours
//	neighbours   zigzag uvarint (the first - vertex), then uvarint differences; 0 is a parallel edge
//	texts  uvarint bytes of all | uvarint bytes coded | per text a byte (shared with the one before, others; 4 bits each, 15: and a uvarint) | the others
//
// A page is a value of the map, so it is a chunk with a name by its digest, read and checked as any other. It needs no other page: lists that are coded as differences
// from lists elsewhere (WebGraph) would make one page's reading, keeping and rewriting depend on others, and save nothing where numbers have no locality (DF261 raw/model.txt).
// Where a record's key begins with its ends and label (a typed collection with such a primary key), key_parts says so and pages leave that part out.
//
// Changes. The difference of two source generations gives edits: an edge is there, is gone, or has other included values. They are sorted for both directions and written as a run, in pages of the same form.
// A reader merges the base and the runs, the newest first. A new run takes in the newest ones while they are at most adjTier times as large, so there are few. Edits go into the base
// where that costs little, and all of them when they are a part of adjFoldShare of it. A fold goes page by page and may take several generations; the state says how far it
// came, and runs that are folded count from there on. So every generation that says "ready" answers, also in the middle of a fold.
//
// Building is the same thing from nothing, in steps of adjStepEdges. A generation that has not seen all records says "partial" and answers nothing; an interrupted build goes on after
// the last record that it saw. What is kept in memory is one step, and while names get their numbers all distinct ones.
//
// Binding. As in section 16zz7: note and state name the source generation, its commitment and its contents, and an index answers only where the contents are equal. Another generation
// can be answered for by a bridge: what the source changed since is read from both generations and laid over the index in memory, up to a limit. Beyond it an answer
// is an error, or if the question allows it, a scan of the source with the same edges. A transaction can take the index along with its source (section 16zx).
//
// What an index says of a vertex without edges is that it has none, be there such a vertex or not: it knows edges alone.
// =============================================================================

const (
	adjVersion   = 1
	adjNote      = "zeros3.adjacency/1 "
	adjKeyDef    = "\x00d"
	adjKeyState  = "\x00s"
	adjNameKey   = "\x01"
	adjFirstKey  = "\x02"
	adjNewKey    = "\x03"
	adjNewNumKey = "\x04"
	adjLabelKey  = "\x05"
	adjRunKey    = "\x06"
	adjNumberMax = 1 << 62 // numbers are less
	adjNameMax   = 1 << 10 // bytes of an end or a label, coded
	adjLabelMax  = 1 << 16 // labels
	adjPlaceMax  = 1 << 10 // bytes of an edge's key in a place

	adjNumbers, adjNames      = "number", "name"
	adjGone, adjAdded, adjSet = 0, 1, 2 // what an edit does: the edge goes, it was not there, it has other included values
)

// Variables for tests and the lab; none is a part of the format.
var (
	adjPageBytes  = 8 << 10  // of a page, about
	adjNamesBytes = 4 << 10  // of a page of names
	adjStepEdges  = 1 << 19  // edits of one generation
	adjStepBytes  = 64 << 20 // and the bytes of their keys and values
	adjTier       = int64(3)
	adjFoldShare  = int64(5)
	adjFoldBytes  = int64(512) // of base pages rewritten for an edit that goes into the base at once
	adjRunsMax    = 10
	adjBridge     = 1 << 16 // edits that an answer lays over an index
	adjCacheBytes = int64(64 << 20)
	adjAhead      = 256 // pages asked for together
)

var (
	errAdj        = errors.New("adjacency: invalid argument")
	errNoAdj      = errors.New("adjacency: the collection is not an adjacency index")
	errAdjStale   = errors.New("adjacency: no generation of the index answers for this generation of its source")
	errAdjCorrupt = errors.New("adjacency: corrupt")
	errAdjValue   = errors.New("adjacency: a record is not an edge of the definition")
	errAdjToken   = errors.New("adjacency: the token is of another question or state")
	errAdjPaused  = errors.New("adjacency: stopped after the given steps; another refresh goes on")

	errAdjNames = errors.New("adjacency: an end is no small number") // the index is built again with names
	errAdjDense = errors.New("adjacency: the difference is a large part of the source")
)

func adjBad(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{errAdjCorrupt}, a...)...)
}

// ---- definition ----------------------------------------------------------------

// AdjacencyDef defines an adjacency index.
type AdjacencyDef struct {
	Version  int          `json:"version"`
	Source   string       `json:"source"`
	Format   string       `json:"format"` // as in IndexDef
	Schema   string       `json:"schema,omitempty"`
	From     IndexField   `json:"from"`
	To       IndexField   `json:"to"`
	Label    *IndexField  `json:"label,omitempty"`
	Include  []IndexField `json:"include,omitempty"`
	KeyParts []string     `json:"key_parts,omitempty"` // "from", "to", "label": the values that every key begins with, coded as an index has them
}

// Hash is the definition's identity.
func (d *AdjacencyDef) Hash() [32]byte {
	b, _ := json.Marshal(d)
	return sha256.Sum256(b)
}

// index is the definition as one of section 16zz7, which says how records are read.
func (d *AdjacencyDef) index() IndexDef {
	x := IndexDef{Source: d.Source, Format: d.Format, Schema: d.Schema, Fields: []IndexField{d.From, d.To}, Include: d.Include}
	if d.Label != nil {
		x.Fields = append(x.Fields, *d.Label)
	}
	return x
}

// adjPlan is a definition made ready.
type adjPlan struct {
	def  AdjacencyDef
	hash [32]byte
	rows *idxPlan
}

func (d AdjacencyDef) plan() (*adjPlan, error) {
	bad := func(f string, a ...any) error { return fmt.Errorf("%w: %s", errAdj, fmt.Sprintf(f, a...)) }
	d.Version = cmp.Or(d.Version, adjVersion)
	if d.Version != adjVersion {
		return nil, bad("definition of version %d (this build speaks %d)", d.Version, adjVersion)
	}
	rows, err := d.index().plan()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errAdj, err)
	}
	d.Format = rows.def.Format
	for _, f := range rows.def.Fields {
		if f.Desc {
			return nil, bad("fields have no direction here")
		}
	}
	for _, f := range []IndexField{d.From, d.To} {
		if f.Type != d.From.Type || f.Type != "int" && f.Type != "uint" && f.Type != "text" && f.Type != "binary" {
			return nil, bad("both ends are int, uint, text or binary, and of one type")
		}
	}
	names := map[string]bool{"from": true, "to": true, "label": true, "edge": true}
	for _, f := range d.Include {
		if f.Type == "decimal" {
			return nil, bad("a decimal is not carried: the definition does not know its scale")
		}
		if names[f.Path] {
			return nil, bad("the included field %q is there twice, or has the name of an end, the label or the edge", f.Path)
		}
		names[f.Path] = true
	}
	for i, k := range d.KeyParts {
		if k != "from" && k != "to" && (k != "label" || d.Label == nil) || slices.Contains(d.KeyParts[:i], k) {
			return nil, bad("key_parts are from, to and label, each once")
		}
	}
	return &adjPlan{def: d, hash: d.Hash(), rows: rows}, nil
}

func (p *adjPlan) binding(r *RecordsRoot) IndexBinding { return p.rows.binding(r) }

// adjDefOf completes a definition by a generation of its source: fields of a typed collection may go by name, and its primary key says what keys begin with.
func (s *Store) adjDefOf(d AdjacencyDef, gen uint64) (AdjacencyDef, error) {
	x := d.index()
	if err := s.idxTypedDef(&x, gen); err != nil {
		return d, err
	}
	d.Format, d.Schema, d.From, d.To, d.Include = x.Format, x.Schema, x.Fields[0], x.Fields[1], x.Include
	if d.Label != nil {
		d.Label = &x.Fields[2]
	}
	if d.Format != "typed" || d.KeyParts != nil {
		return d, nil
	}
	t, err := s.TypedOpen(d.Source, gen)
	if err != nil {
		return d, err
	}
	defer t.Close()
	for _, id := range t.schema.Key {
		switch {
		case id == d.From.ID && !slices.Contains(d.KeyParts, "from"):
			d.KeyParts = append(d.KeyParts, "from")
		case id == d.To.ID && !slices.Contains(d.KeyParts, "to"):
			d.KeyParts = append(d.KeyParts, "to")
		case d.Label != nil && id == d.Label.ID && !slices.Contains(d.KeyParts, "label"):
			d.KeyParts = append(d.KeyParts, "label")
		default:
			return d, nil
		}
	}
	return d, nil
}

// adjRaw is an edge as a record says it.
type adjRaw struct {
	from, to, label IndexValue
	key             string // what KeyParts do not say
	inc             string // the included values, one after the other
	op              uint8
}

// raw reads an edge from a row of src.
func (p *adjPlan) raw(src *RecordsReader, key string, row []byte) (r adjRaw, err error) {
	bad := func(f string, a ...any) (adjRaw, error) {
		return r, fmt.Errorf("%w: record %q: %s", errAdjValue, key, fmt.Sprintf(f, a...))
	}
	var val []byte
	if p.rows.val {
		v, err := recDecode(row)
		if err == nil {
			val, err = src.s.recValue(&v)
		}
		if err != nil {
			return r, err
		}
	}
	var buf [idxFieldsMax]IndexValue
	vs := buf[:len(p.rows.types)]
	if err := p.rows.extract(src, key, val, vs); err != nil {
		return bad("%v", err)
	}
	size := 0
	for i, v := range vs {
		if !v.is(p.rows.types[i]) {
			return bad("field %d is not a canonical value of its type", i)
		}
		size += len(v)
	}
	if r.from, r.to, r.label = vs[0], vs[1], IndexMissing; r.from.Absent() || r.to.Absent() {
		return bad("an end is missing or null")
	}
	if p.def.Label != nil {
		r.label = vs[2]
	}
	if max(len(r.from), len(r.to), len(r.label)) > adjNameMax {
		return bad("an end or the label has more than %d bytes", adjNameMax)
	}
	b := make([]byte, 0, size)
	for _, v := range vs[len(p.rows.desc):] {
		b = append(b, v...)
	}
	r.key, r.inc = key, string(b)
	for _, part := range p.def.KeyParts {
		var ok bool
		if r.key, ok = strings.CutPrefix(r.key, string(r.part(part))); !ok {
			return bad("its key does not begin with %s", strings.Join(p.def.KeyParts, ", "))
		}
	}
	return r, nil
}

func (r *adjRaw) part(name string) IndexValue {
	switch name {
	case "from":
		return r.from
	case "to":
		return r.to
	}
	return r.label
}

// ---- edges in pages --------------------------------------------------------------

// adjEnt is an edge as the lists of one direction have it: a is the vertex whose list it is in, b the other end.
type adjEnt struct {
	a, b  uint64
	label uint32
	op    uint8
	key   string
	inc   string
}

func adjCmp(x, y *adjEnt) int {
	return cmp.Or(cmp.Compare(x.a, y.a), cmp.Compare(x.label, y.label), cmp.Compare(x.b, y.b), strings.Compare(x.key, y.key))
}

func adjPutNumber(b []byte, x uint64) []byte {
	n := (bits.Len64(x) + 7) / 8
	return append(append(b, byte(n)), binary.BigEndian.AppendUint64(nil, x)[8-n:]...)
}

// adjPlace is the place of the first edge that has e's first parts: vertex, label, other end.
func adjPlace(e *adjEnt, parts int) string {
	b := adjPutNumber(make([]byte, 0, 16), e.a)
	if parts > 1 {
		b = adjPutNumber(b, uint64(e.label))
	}
	if parts > 2 {
		b = adjPutNumber(b, e.b)
	}
	return string(b)
}

// adjPlaceOf reads a place: what it leaves out is the least.
func adjPlaceOf(s string) (e adjEnt, ok bool) {
	var x [3]uint64
	for i := range x {
		if s == "" {
			break
		}
		n := int(s[0])
		if n > 8 || len(s) <= n || n > 0 && s[1] == 0 {
			return e, false
		}
		for _, c := range []byte(s[1 : 1+n]) {
			x[i] = x[i]<<8 | uint64(c)
		}
		s = s[1+n:]
	}
	e.a, e.label, e.b, e.key = x[0], uint32(x[1]), x[2], s
	return e, x[1] <= math.MaxUint32
}

// adjBetween is the shortest place after p and not after e; ok is false if it would be too long.
func adjBetween(p, e *adjEnt) (string, bool) {
	switch {
	case p.a != e.a:
		return adjPlace(e, 1), true
	case p.label != e.label:
		return adjPlace(e, 2), true
	case p.b != e.b:
		return adjPlace(e, 3), true
	}
	n := 0
	for n < len(p.key) && n < len(e.key) && p.key[n] == e.key[n] {
		n++
	}
	n = min(n+1, len(e.key))
	return adjPlace(e, 3) + e.key[:n], n <= adjPlaceMax
}

// adjPutTexts writes n texts, each after what it shares with the one before.
func adjPutTexts(b []byte, n int, at func(i int) string) []byte {
	var code []byte
	total, last := 0, ""
	for i := range n {
		t := at(i)
		s := 0
		for s < len(t) && s < len(last) && t[s] == last[s] {
			s++
		}
		more := len(t) - s
		code = append(code, byte(min(s, 15)<<4|min(more, 15)))
		if s >= 15 {
			code = binary.AppendUvarint(code, uint64(s-15))
		}
		if more >= 15 {
			code = binary.AppendUvarint(code, uint64(more-15))
		}
		code = append(code, t[s:]...)
		total += len(t)
		last = t
	}
	if total == 0 {
		code = nil
	}
	b = binary.AppendUvarint(binary.AppendUvarint(b, uint64(total)), uint64(len(code)))
	return append(b, code...)
}

// adjTexts are the texts of a page, decoded when one is asked for.
type adjTexts struct {
	n, total int
	code     []byte
	once     sync.Once
	off      []uint32
	all      string
	err      error
}

func adjTakeTexts(r *ftReader, n int) (*adjTexts, bool) {
	t := &adjTexts{n: n, total: int(r.uint(recMaxValue))}
	t.code = r.take(int(r.uint(recMaxValue)))
	return t, !r.bad && (t.total > 0) == (len(t.code) > 0) && t.total <= n*(recMaxValue/max(n, 1))+recMaxValue
}

func (t *adjTexts) at(i int) (string, error) {
	t.once.Do(t.decode)
	if t.err != nil {
		return "", t.err
	}
	if t.total == 0 {
		return "", nil
	}
	return t.all[t.off[i]:t.off[i+1]], nil
}

func (t *adjTexts) decode() {
	if t.total == 0 {
		return
	}
	r := ftReader{b: t.code}
	out := make([]byte, 0, t.total)
	t.off = make([]uint32, t.n+1)
	from := 0
	for i := range t.n {
		c := r.take(1)
		if r.bad {
			break
		}
		s, more := int(c[0]>>4), int(c[0]&15)
		if s == 15 {
			s += int(r.uint(recMaxValue))
		}
		if more == 15 {
			more += int(r.uint(recMaxValue))
		}
		rest := r.take(more)
		if r.bad || s > len(out)-from || len(out)+s+more > t.total {
			r.bad = true
			break
		}
		at := len(out)
		out = append(append(out, out[from:from+s]...), rest...)
		from = at
		t.off[i+1] = uint32(len(out))
	}
	if r.bad || len(r.b) != 0 || len(out) != t.total {
		t.err, t.off = adjBad("the texts of a page"), nil
	}
	t.all = string(out)
}

// adjList is the edges of one vertex with one label in a page.
type adjList struct {
	a     uint64
	label uint32
	n     uint32 // edges
	row   uint32 // the first
	at    uint32 // where its neighbours begin
}

// adjPage is a page of edges. It does not change.
type adjPage struct {
	rows  int
	lists []adjList
	near  []byte
	ops   []byte      // nil: a page of the base
	texts []*adjTexts // keys, then each included field
	cost  int64
}

func adjZig(a, b uint64) uint64 { d := int64(b - a); return uint64(d<<1) ^ uint64(d>>63) }

// adjEncode makes a page of edges in order, for a definition with incs included fields.
func adjEncode(l []adjEnt, edits bool, incs int) []byte {
	type span struct{ from, to, size int }
	var spans []span
	near := make([]byte, 0, 2*len(l))
	keys := false
	for i := 0; i < len(l); {
		j, at := i, len(near)
		for ; j < len(l) && l[j].a == l[i].a && l[j].label == l[i].label; j++ {
			if j == i {
				near = binary.AppendUvarint(near, adjZig(l[j].a, l[j].b))
			} else {
				near = binary.AppendUvarint(near, l[j].b-l[j-1].b)
			}
			keys = keys || l[j].key != ""
		}
		spans = append(spans, span{i, j, len(near) - at})
		i = j
	}
	b := make([]byte, 0, 5*len(spans)+len(near)+len(l)/4+32)
	b = append(b, byte(b2i(edits)|2*b2i(keys)))
	b = binary.AppendUvarint(binary.AppendUvarint(b, uint64(len(l))), uint64(len(spans)))
	last := adjEnt{}
	for i, x := range spans {
		e := &l[x.from]
		label := e.label
		if i > 0 && e.a == last.a {
			label -= last.label
		}
		if b = binary.AppendUvarint(b, (e.a-last.a)<<1|uint64(b2i(label != 0))); label != 0 {
			b = binary.AppendUvarint(b, uint64(label))
		}
		b = binary.AppendUvarint(binary.AppendUvarint(b, uint64(x.to-x.from-1)), uint64(x.size))
		last = *e
	}
	b = append(b, near...)
	if edits {
		ops := make([]byte, (len(l)+3)/4)
		for i := range l {
			ops[i/4] |= l[i].op << (2 * (i % 4))
		}
		b = append(b, ops...)
	}
	if keys {
		b = adjPutTexts(b, len(l), func(i int) string { return l[i].key })
	}
	if incs > 0 {
		at := make([]int, len(l))
		for range incs {
			b = adjPutTexts(b, len(l), func(i int) string {
				from := at[i]
				at[i] += idxLen(l[i].inc[from:], 0) // an edge that goes has none
				return l[i].inc[from:at[i]]
			})
		}
	}
	return b
}

// adjPageOf reads a page and checks its form, but for the texts, which are checked when they are read.
func adjPageOf(b []byte, edits bool, incs int) (*adjPage, error) {
	bad := func(why string) (*adjPage, error) { return nil, adjBad("a page of edges: %s", why) }
	if len(b) < 2 || b[0] > 3 || (b[0]&1 != 0) != edits {
		return bad("flags")
	}
	r := ftReader{b: b[1:]}
	p := &adjPage{rows: int(r.uint(uint64(len(b))))}
	n := int(r.uint(uint64(p.rows)))
	if r.bad || n == 0 || n > len(r.b)/3 {
		return bad("counts")
	}
	p.lists = make([]adjList, n)
	var row, at uint64
	for i := range p.lists {
		l := &p.lists[i]
		x := r.uint(2*adjNumberMax - 1)
		var label uint64
		if x&1 != 0 {
			if label = r.uint(math.MaxUint32); label == 0 {
				return bad("a label")
			}
		}
		if l.a = x >> 1; i > 0 {
			before := &p.lists[i-1]
			if l.a == 0 {
				if label == 0 {
					return bad("the order of lists")
				}
				label += uint64(before.label)
			}
			l.a += before.a
		}
		more, size := r.uint(uint64(p.rows)), r.uint(uint64(len(b)))
		if r.bad || label > math.MaxUint32 || l.a >= adjNumberMax || more >= size {
			return bad("a list")
		}
		l.label, l.n, l.row, l.at = uint32(label), uint32(more+1), uint32(row), uint32(at)
		if row, at = row+more+1, at+size; row > uint64(p.rows) || at > uint64(len(b)) {
			return bad("a list")
		}
	}
	p.near = r.take(int(at))
	if r.bad || row != uint64(p.rows) {
		return bad("the edges of its lists")
	}
	for i := range p.lists {
		l := &p.lists[i]
		end := uint64(len(p.near))
		if i+1 < n {
			end = uint64(p.lists[i+1].at)
		}
		x := ftReader{b: p.near[l.at:end]}
		z := x.uint(math.MaxUint64)
		to := l.a + uint64(int64(z>>1)^-int64(z&1))
		for range l.n - 1 {
			if to >= adjNumberMax {
				break
			}
			to += x.uint(adjNumberMax)
		}
		if x.bad || len(x.b) != 0 || to >= adjNumberMax {
			return bad("neighbours")
		}
	}
	if edits {
		if p.ops = r.take((p.rows + 3) / 4); r.bad {
			return bad("edits")
		}
		for i := range 4 * len(p.ops) {
			if op := p.ops[i/4] >> (2 * (i % 4)) & 3; op == 3 || i >= p.rows && op != 0 {
				return bad("edits")
			}
		}
	}
	p.texts = make([]*adjTexts, 1+incs)
	p.cost = int64(256 + len(b) + 32*n)
	for i := range p.texts {
		if i == 0 && b[0]&2 == 0 {
			p.texts[i] = &adjTexts{}
			continue
		}
		t, ok := adjTakeTexts(&r, p.rows)
		if !ok {
			return bad("texts")
		}
		p.texts[i] = t
		p.cost += int64(64 + t.total + 4*b2i(t.total > 0)*(p.rows+1))
	}
	if r.bad || len(r.b) != 0 {
		return bad("trailing bytes")
	}
	return p, nil
}

// adjNamePage is a page of names.
type adjNamePage struct {
	first uint64
	names *adjTexts
}

func adjNamesOf(b []byte) (*adjNamePage, error) {
	r := ftReader{b: b}
	p := &adjNamePage{first: r.uint(adjNumberMax)}
	n := int(r.uint(uint64(len(b))))
	var ok bool
	if p.names, ok = adjTakeTexts(&r, n); !ok || n == 0 || len(r.b) != 0 {
		return nil, adjBad("a page of names")
	}
	last := ""
	for i := range n {
		x, err := p.names.at(i)
		if err != nil || x <= last {
			return nil, adjBad("the order of a page of names")
		}
		last = x
	}
	return p, nil
}

// ---- cache ---------------------------------------------------------------------

// adjCache keeps the pages used last, by digest, for all indexes of a store: generations share those that are equal.
type adjCache struct {
	mu    sync.Mutex
	m     map[adjCacheKey]*list.Element
	lru   list.List // of *adjKept, the latest used first
	bytes int64
}

type adjCacheKey struct {
	sum  [32]byte
	kind byte // how it was read: 255 names, else the included fields, and 128 for edits
}

type adjKept struct {
	key  adjCacheKey
	v    any
	cost int64
}

func (c *adjCache) get(k adjCacheKey) any {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.m[k]; e != nil {
		c.lru.MoveToFront(e)
		return e.Value.(*adjKept).v
	}
	return nil
}

func (c *adjCache) put(k adjCacheKey, v any, cost int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[adjCacheKey]*list.Element{}
	}
	if c.m[k] != nil || cost > adjCacheBytes/4 {
		return
	}
	c.m[k] = c.lru.PushFront(&adjKept{k, v, cost})
	for c.bytes += cost; c.bytes > adjCacheBytes; {
		e := c.lru.Remove(c.lru.Back()).(*adjKept)
		delete(c.m, e.key)
		c.bytes -= e.cost
	}
}

// ---- state ---------------------------------------------------------------------

// AdjRun is a run of edits over the base.
type AdjRun struct {
	N     uint32 `json:"n"`
	Rows  int64  `json:"rows"`
	Added int64  `json:"added"`
	Gone  int64  `json:"gone"`
}

// AdjFold is how far runs went into the base: the base has their edits before the place.
type AdjFold struct {
	Runs  []uint32 `json:"runs"`
	Dir   int      `json:"direction"`
	Place []byte   `json:"place,omitempty"`
}

// AdjState is the state of a generation of an index.
type AdjState struct {
	IndexBinding
	Complete bool          `json:"complete"`
	From     *IndexBinding `json:"from,omitempty"`    // partial: the state the edits since then start from (none: empty)
	Covered  []byte        `json:"covered,omitempty"` // partial: edits of source keys up to this one are in
	Form     string        `json:"form,omitempty"`
	Named    int64         `json:"named,omitempty"` // vertices that the build named
	New      int64         `json:"new,omitempty"`   // and those named since
	Labels   int           `json:"labels"`
	Base     int64         `json:"base"` // edges of the base, as if a fold that goes on were done
	Next     uint32        `json:"next_run"`
	Runs     []AdjRun      `json:"runs,omitempty"` // oldest first
	Fold     *AdjFold      `json:"fold,omitempty"`
}

func (st *AdjState) clone() AdjState {
	x := *st
	x.Runs = slices.Clone(st.Runs)
	return x
}

// edges is how many edges base and runs make.
func (st *AdjState) edges() int64 {
	n := st.Base
	for _, r := range st.Runs {
		if st.Fold == nil || !slices.Contains(st.Fold.Runs, r.N) {
			n += r.Added - r.Gone
		}
	}
	return n
}

func (st *AdjState) runRows() (n int64) {
	for _, r := range st.Runs {
		n += r.Rows
	}
	return n
}

func (st *AdjState) ok() bool {
	if st.Complete && st.edges() != st.Records || st.Named < 0 || st.New < 0 || st.Labels < 0 || st.Labels > adjLabelMax || st.Form != adjNames && st.Named+st.New > 0 ||
		st.Form != adjNames && st.Form != adjNumbers && (st.Form != "" || st.Complete && st.Records > 0) {
		return false
	}
	for i, r := range st.Runs {
		if r.N == 0 || r.N >= max(st.Next, 1) || i > 0 && r.N <= st.Runs[i-1].N || r.Rows < 0 || r.Added < 0 || r.Gone < 0 || r.Added+r.Gone > r.Rows {
			return false
		}
	}
	if f := st.Fold; f != nil {
		if _, ok := adjPlaceOf(string(f.Place)); !ok || f.Dir != 0 && f.Dir != 1 || len(f.Runs) == 0 || len(f.Runs) > len(st.Runs) {
			return false
		}
		for i, n := range f.Runs { // the oldest
			if st.Runs[i].N != n {
				return false
			}
		}
	}
	return true
}

func adjNoteOf(hash [32]byte, st *AdjState) string {
	return fmt.Sprintf("%s%s def=%x source=%s@%d contents=%s", adjNote, map[bool]string{true: "ready", false: "partial"}[st.Complete],
		hash[:8], st.Source, st.Gen, st.Contents)
}

// adjNoteParse reads such a note, as idxNoteParse those of section 16zz7.
func adjNoteParse(note string) (b IndexBinding, ready, ok bool) {
	rest, ok := strings.CutPrefix(note, adjNote)
	if !ok {
		return b, false, false
	}
	return idxNoteParse(idxNote + rest)
}

// ---- opening -------------------------------------------------------------------

// AdjReader reads one generation of an index, and if it was bridged the edits up to another generation of the source, until Close.
// Several goroutines may use one; an iterator is for one.
type AdjReader struct {
	*adjPlan
	s       *Store
	rd      *RecordsReader
	st      AdjState
	labels  []IndexValue
	labelAt map[IndexValue]uint32
	runs    []*adjRunOf           // the newest first, the base last
	names   map[IndexValue]uint64 // of a bridge
	added   []IndexValue
	bridged *IndexBinding
	edits   int // of the bridge

	Pages, Bytes atomic.Int64 // pages that were not in memory
}

// adjRunOf is a run as a reader has it.
type adjRunOf struct {
	n    uint32
	mem  [2][]adjMemPage // of a bridge
	from [2]adjEnt       // edges before this one are in the base already
	over [2]bool         // ... all of them
	part [2]bool         // from counts
}

type adjMemPage struct {
	place string
	p     *adjPage
}

func adjPrefix(run uint32, dir int) string {
	return string(append(binary.BigEndian.AppendUint32([]byte(adjRunKey), run), byte(dir)))
}

// AdjOpen opens generation gen (0: the head) of an index, complete or not.
func (s *Store) AdjOpen(id string, gen uint64) (*AdjReader, error) {
	rd, err := s.RecordsOpen(id, gen)
	if err != nil {
		return nil, err
	}
	x, err := adjRead(rd)
	if err != nil {
		rd.Close()
		return nil, fmt.Errorf("%w (%s)", err, volKey(id, rd.root.Gen))
	}
	return x, nil
}

func adjRead(rd *RecordsReader) (*AdjReader, error) {
	b, ready, ok := adjNoteParse(rd.root.Note)
	if !ok {
		return nil, errNoAdj
	}
	x := &AdjReader{s: rd.s, rd: rd}
	var def AdjacencyDef
	for _, y := range []struct {
		key string
		to  any
	}{{adjKeyDef, &def}, {adjKeyState, &x.st}} {
		raw, ok, err := rd.Get(y.key)
		if err != nil {
			return nil, err
		}
		if !ok || volJSON(raw, y.to) != nil {
			return nil, adjBad("its definition or state")
		}
	}
	var err error
	if x.adjPlan, err = def.plan(); err != nil {
		return nil, err
	}
	st := &x.st
	if adjNoteOf(x.hash, st) != rd.root.Note || ready != st.Complete || b.Source != def.Source || st.Source != def.Source || !st.ok() {
		return nil, adjBad("its note and state differ, or the state is none")
	}
	if err := x.readLabels(); err != nil {
		return nil, err
	}
	x.open()
	return x, nil
}

// readLabels reads the labels and their numbers.
func (x *AdjReader) readLabels() error {
	defer x.s.beginRead()()
	x.labels, x.labelAt = make([]IndexValue, x.st.Labels), make(map[IndexValue]uint32, x.st.Labels)
	it := x.rd.view.iter(adjLabelKey)
	for it.next() && strings.HasPrefix(it.key, adjLabelKey) {
		n, err := x.number(it.val)
		if err != nil {
			return err
		}
		name := IndexValue(it.key[1:])
		if n >= uint64(len(x.labels)) || x.labels[n] != "" || idxLen(string(name), 0) != len(name) {
			return adjBad("a label")
		}
		x.labels[n], x.labelAt[name] = name, uint32(n)
	}
	if it.err() == nil && len(x.labelAt) != len(x.labels) {
		return adjBad("%d labels of %d", len(x.labelAt), len(x.labels))
	}
	return it.err()
}

// number reads a row that is one.
func (x *AdjReader) number(raw []byte) (uint64, error) {
	v, err := recDecode(raw)
	if err != nil {
		return 0, err
	}
	r := ftReader{b: v.inline}
	n := r.uint(adjNumberMax)
	if r.bad || len(r.b) != 0 || v.chunked() {
		return 0, adjBad("a number")
	}
	return n, nil
}

// open lists the runs that the state has.
func (x *AdjReader) open() {
	x.runs = nil
	for _, r := range slices.Backward(x.st.Runs) {
		o := &adjRunOf{n: r.N}
		if f := x.st.Fold; f != nil && slices.Contains(f.Runs, r.N) {
			o.from[f.Dir], _ = adjPlaceOf(string(f.Place))
			o.part[f.Dir] = true
			o.over[0] = f.Dir == 1
		}
		x.runs = append(x.runs, o)
	}
	x.runs = append(x.runs, &adjRunOf{})
}

func (x *AdjReader) Close() error       { return x.rd.Close() }
func (x *AdjReader) Root() *RecordsRoot { return x.rd.root }
func (x *AdjReader) Def() AdjacencyDef  { return x.def }
func (x *AdjReader) State() AdjState    { return x.st.clone() }

// Source is the generation of the source that the reader answers for.
func (x *AdjReader) Source() IndexBinding {
	if x.bridged != nil {
		return *x.bridged
	}
	return x.st.IndexBinding
}

// Answers says whether the index answers for a source generation: "generation" when it is the one it was made from, "contents" when it holds the same records,
// "bridge" when edits in memory lead to it, "" when it does not answer for it.
func (x *AdjReader) Answers(src *RecordsRoot) string {
	b, have := x.binding(src), x.Source()
	switch {
	case !x.st.Complete || b.Contents != have.Contents || b.Records != have.Records:
		return ""
	case x.bridged != nil:
		return "bridge"
	case b == have:
		return "generation"
	}
	return "contents"
}

// AdjFor opens the newest generation of an index that answers for a source generation. If there is none and bridge is not 0, its newest complete generation whose source generation is
// still there is opened with what differs, at most bridge edits (less than 0: adjBridge), laid over it.
func (s *Store) AdjFor(ctx context.Context, id string, src *RecordsRoot, bridge int) (*AdjReader, error) {
	gens, err := s.RecordsGenerations(id)
	if err != nil {
		return nil, err
	}
	want := hex.EncodeToString(src.tree.sum[:])
	any := false
	for _, same := range []bool{true, false} {
		if !same && bridge == 0 {
			break
		}
		for _, gen := range slices.Backward(gens) {
			r, err := s.RecordsRootAt(id, gen)
			if errors.Is(err, errNoSuchRecords) {
				continue // deleted since
			}
			if err != nil {
				return nil, err
			}
			b, ready, ok := adjNoteParse(r.Note)
			if any = any || ok; !ok || !ready || same && b.Contents != want {
				continue
			}
			x, err := s.AdjOpen(id, gen)
			if errors.Is(err, errNoSuchRecords) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if x.Answers(src) != "" {
				return x, nil
			}
			if !same {
				if bridge < 0 {
					bridge = adjBridge
				}
				ok, err := x.bridge(ctx, src, bridge)
				if ok && err == nil {
					return x, nil
				}
				if err != nil && !errors.Is(err, errAdjDense) && !errors.Is(err, errAdjNames) {
					x.Close()
					return nil, err
				}
			}
			x.Close()
			if !same {
				break // older ones are farther away
			}
		}
	}
	if !any {
		return nil, errNoAdj
	}
	return nil, fmt.Errorf("%w: %s, index %s", errAdjStale, volKey(src.ID, src.Gen), id)
}

// ---- names and numbers -----------------------------------------------------------

// adjOwn is the number that an end is by itself.
func adjOwn(v IndexValue) (uint64, bool) {
	if v[0] < 0x20 || v[0] > 0x28 {
		return 0, false
	}
	n := uint64(0)
	for i := 1; i < len(v); i++ {
		n = n<<8 | uint64(v[i])
	}
	return n, n < adjNumberMax
}

// floor is the last row of the index at or before key.
func (x *AdjReader) floor(key string) (ftCursor, error) {
	c := ftCursor{s: x.s, kind: recMap, root: x.rd.root.tree}
	for ref := c.root; ref.n > 0; {
		n, err := x.s.mapNode(recMap, ref)
		if err != nil {
			return c, err
		}
		i := n.at(key)
		c.stack = append(c.stack, ftFrame{n, i})
		if n.kids == nil {
			break
		}
		ref = n.kids[i]
	}
	return c, nil
}

// value reads a row's value as of makes it, or gives it from the cache.
func (x *AdjReader) value(raw []byte, kind byte, of func([]byte) (any, int64, error)) (any, error) {
	v, err := recDecode(raw)
	if err != nil {
		return nil, err
	}
	k := adjCacheKey{v.sum(), kind}
	if p := x.s.vols.adj.get(k); p != nil {
		return p, nil
	}
	b, err := x.s.recValue(&v)
	if err != nil {
		return nil, err
	}
	p, cost, err := of(b)
	if err != nil {
		return nil, err
	}
	x.Pages.Add(1)
	x.Bytes.Add(int64(len(b)))
	x.s.vols.adj.put(k, p, cost)
	return p, nil
}

func adjNamesValue(b []byte) (any, int64, error) {
	p, err := adjNamesOf(b)
	if err != nil {
		return nil, 0, err
	}
	return p, int64(160 + len(b) + p.names.total + 4*p.names.n), nil
}

func (x *AdjReader) namePage(raw []byte) (*adjNamePage, error) {
	p, err := x.value(raw, 255, adjNamesValue)
	if err != nil {
		return nil, err
	}
	return p.(*adjNamePage), nil
}

// pageKind is how pages of a run are kept.
func (x *AdjReader) pageKind(run uint32) byte { return byte(len(x.def.Include) | 128*b2i(run > 0)) }

func (x *AdjReader) pageValue(run uint32) func([]byte) (any, int64, error) {
	return func(b []byte) (any, int64, error) {
		p, err := adjPageOf(b, run > 0, len(x.def.Include))
		if err != nil {
			return nil, 0, err
		}
		return p, p.cost, nil
	}
}

func (x *AdjReader) page(run uint32, raw []byte) (*adjPage, error) {
	p, err := x.value(raw, x.pageKind(run), x.pageValue(run))
	if err != nil {
		return nil, err
	}
	return p.(*adjPage), nil
}

// Vertex is the number of a vertex; ok is false if the index has never seen it, so that it has no edges.
func (x *AdjReader) Vertex(id IndexValue) (n uint64, ok bool, err error) {
	if id.Absent() || !id.is(x.def.From.Type) {
		return 0, false, fmt.Errorf("%w: a vertex is a value of type %s", errAdj, x.def.From.Type)
	}
	if x.st.Form != adjNames {
		n, ok = adjOwn(id)
		return n, ok, nil
	}
	if n, ok = x.names[id]; ok || len(id) > adjNameMax {
		return n, ok, nil
	}
	defer x.s.beginRead()()
	if x.st.Named > 0 {
		c, err := x.floor(adjNameKey + string(id))
		if err != nil {
			return 0, false, err
		}
		if c.valid() && c.key()[0] == adjNameKey[0] {
			p, err := x.namePage(c.val())
			if err != nil {
				return 0, false, err
			}
			i, ok := 0, false
			for j := p.names.n; i < j; {
				m := (i + j) / 2
				t, _ := p.names.at(m)
				if t == string(id) {
					i, ok = m, true
					break
				}
				if t < string(id) {
					i = m + 1
				} else {
					j = m
				}
			}
			if ok {
				return p.first + uint64(i), true, nil
			}
		}
	}
	if x.st.New == 0 {
		return 0, false, nil
	}
	raw, ok, err := x.rd.view.get(adjNewKey + string(id))
	if err != nil || !ok {
		return 0, false, err
	}
	n, err = x.number(raw)
	return n, err == nil, err
}

// Name is the vertex of a number.
func (x *AdjReader) Name(n uint64) (IndexValue, error) {
	bad := func() (IndexValue, error) { return "", adjBad("no vertex %d", n) }
	if x.st.Form != adjNames {
		if n >= adjNumberMax {
			return bad()
		}
		return IndexInt(false, n), nil
	}
	if at := n - uint64(x.st.Named+x.st.New); n >= uint64(x.st.Named+x.st.New) {
		if at >= uint64(len(x.added)) {
			return bad()
		}
		return x.added[at], nil
	}
	defer x.s.beginRead()()
	key := string(binary.BigEndian.AppendUint64(nil, n))
	if n >= uint64(x.st.Named) {
		raw, ok, err := x.rd.view.get(adjNewNumKey + key)
		if err != nil {
			return "", err
		}
		v, derr := recDecode(raw)
		if !ok || derr != nil || v.chunked() || !IndexValue(v.inline).is(x.def.From.Type) {
			return bad()
		}
		return IndexValue(v.inline), nil
	}
	c, err := x.floor(adjFirstKey + key)
	if err != nil {
		return "", err
	}
	if !c.valid() || c.key()[0] != adjFirstKey[0] {
		return bad()
	}
	v, err := recDecode(c.val())
	if err != nil || v.chunked() {
		return bad()
	}
	raw, ok, err := x.rd.view.get(adjNameKey + string(v.inline))
	if err != nil {
		return "", err
	}
	if !ok {
		return bad()
	}
	p, err := x.namePage(raw)
	if err != nil {
		return "", err
	}
	if n < p.first || n-p.first >= uint64(p.names.n) {
		return bad()
	}
	t, _ := p.names.at(int(n - p.first))
	if !IndexValue(t).is(x.def.From.Type) {
		return bad()
	}
	return IndexValue(t), nil
}

// Label is the label of a number.
func (x *AdjReader) Label(n uint32) (IndexValue, error) {
	if int(n) >= len(x.labels) {
		return "", adjBad("no label %d", n)
	}
	return x.labels[n], nil
}

// Labels are the numbers of labels, ascending; those that no edge has are left out. nil stays nil: all labels.
func (x *AdjReader) Labels(l []IndexValue) (out []uint32) {
	if l == nil {
		return nil
	}
	out = []uint32{}
	for _, v := range l {
		if n, ok := x.labelAt[v]; ok {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// ---- reading lists -----------------------------------------------------------------

// adjCursor goes through the edges of one run in one direction.
type adjCursor struct {
	x      *AdjReader
	run    *adjRunOf
	dir    int
	prefix string
	c      ftCursor // at the page p, unless the run is in memory: then mi is
	mi     int
	p      *adjPage
	li     int    // list
	left   uint32 // edges of it after this one
	at     uint32 // in p.near
	row    uint32
	a, b   uint64
	label  uint32
	ok     bool
	err    error
}

func (x *AdjReader) cursor(run *adjRunOf, dir int) *adjCursor {
	c := &adjCursor{x: x, run: run, dir: dir}
	if run.mem[0] == nil {
		c.prefix = adjPrefix(run.n, dir)
	}
	return c
}

func (c *adjCursor) fail(err error) { c.ok, c.p, c.err = false, nil, err }

// place is that of the page.
func (c *adjCursor) place() string {
	if c.run.mem[0] != nil {
		return c.run.mem[c.dir][c.mi].place
	}
	return c.c.key()[len(c.prefix):]
}

// here reads the page that the cursor is at; false: there is none.
func (c *adjCursor) here() bool {
	c.p = nil
	if c.run.mem[0] != nil {
		if c.mi < len(c.run.mem[c.dir]) {
			c.p = c.run.mem[c.dir][c.mi].p
		}
		return c.p != nil
	}
	if c.c.err != nil {
		c.fail(c.c.err)
		return false
	}
	if !c.c.valid() || !strings.HasPrefix(c.c.key(), c.prefix) {
		return false
	}
	p, err := c.x.page(c.run.n, c.c.val())
	if err != nil {
		c.fail(err)
		return false
	}
	first, ok := adjPlaceOf(c.place())
	if l := &p.lists[0]; !ok || l.a < first.a || l.a == first.a && l.label < first.label {
		c.fail(adjBad("a page begins before its place"))
		return false
	}
	c.p = p
	return true
}

func (c *adjCursor) nextPage() bool {
	var was adjList
	if c.p != nil {
		was = c.p.lists[len(c.p.lists)-1]
	}
	if c.run.mem[0] != nil {
		c.mi++
	} else if c.c.valid() {
		c.c.next()
	}
	if !c.here() {
		return false
	}
	if l := &c.p.lists[0]; l.a < was.a || l.a == was.a && l.label < was.label {
		c.fail(adjBad("the order of pages"))
		return false
	}
	return true
}

// list goes to the first edge of list i of the page, or of a page after it.
func (c *adjCursor) list(i int) {
	for c.ok = false; i >= len(c.p.lists); i = 0 {
		if !c.nextPage() {
			return
		}
	}
	l := &c.p.lists[i]
	c.li, c.left, c.at, c.row, c.a, c.label = i, l.n-1, l.at, l.row, l.a, l.label
	z, n := binary.Uvarint(c.p.near[c.at:])
	c.at += uint32(n)
	c.b = c.a + uint64(int64(z>>1)^-int64(z&1))
	c.ok = true
}

func (c *adjCursor) next() {
	if c.left == 0 {
		c.list(c.li + 1)
		return
	}
	c.left--
	c.row++
	d := uint64(c.p.near[c.at])
	if c.at++; d >= 0x80 {
		v, n := binary.Uvarint(c.p.near[c.at-1:])
		c.at += uint32(n - 1)
		d = v
	}
	c.b += d
}

// seek goes to the first edge at a place or after it; past: after it.
func (c *adjCursor) seek(to adjEnt, past bool) {
	if c.err != nil {
		return
	}
	if c.ok = false; c.run.over[c.dir] {
		return
	}
	if from := &c.run.from[c.dir]; c.run.part[c.dir] && adjCmp(&to, from) < 0 {
		to, past = *from, false
	}
	find := func(l adjList, _ int) int { return cmp.Or(cmp.Compare(l.a, to.a), cmp.Compare(l.label, to.label)) }
	if p := c.p; p == nil || find(p.lists[0], 0) >= 0 || find(p.lists[len(p.lists)-1], 0) < 0 {
		key := adjPlace(&to, 3) + to.key
		if c.run.mem[0] != nil {
			i, ok := slices.BinarySearchFunc(c.run.mem[c.dir], key, func(m adjMemPage, k string) int { return strings.Compare(m.place, k) })
			if c.mi = i; !ok && i > 0 {
				c.mi--
			}
		} else {
			if c.c, c.err = c.x.floor(c.prefix + key); c.err != nil {
				c.fail(c.err)
				return
			}
			if c.c.valid() && c.c.key() < c.prefix {
				c.c.next()
			}
		}
		if !c.here() {
			return
		}
	}
	i, _ := slices.BinarySearchFunc(c.p.lists, 0, find)
	if c.list(i); to.b == 0 && to.key == "" && !past {
		return
	}
	for ; c.ok; c.next() {
		e := adjEnt{a: c.a, label: c.label, b: c.b}
		if to.a == e.a && to.label == e.label && to.b == e.b {
			if e.key, c.err = c.text(0); c.err != nil {
				c.fail(c.err)
				return
			}
		}
		if d := adjCmp(&e, &to); d > 0 || d == 0 && !past {
			return
		}
	}
}

func (c *adjCursor) op() uint8 {
	if c.p.ops == nil {
		return adjAdded
	}
	return c.p.ops[c.row/4] >> (2 * (c.row % 4)) & 3
}

// text is the key (0) or the included value i-1 of the edge.
func (c *adjCursor) text(i int) (string, error) { return c.p.texts[i].at(int(c.row)) }

// ent is the edge with all that the page says of it.
func (c *adjCursor) ent() (e adjEnt, err error) {
	e = adjEnt{a: c.a, b: c.b, label: c.label, op: c.op()}
	if e.key, err = c.text(0); err != nil || len(c.p.texts) == 1 || e.op == adjGone {
		return e, err
	}
	if len(c.p.texts) == 2 {
		e.inc, err = c.text(1)
		return e, err
	}
	var b []byte
	for i := 1; i < len(c.p.texts) && err == nil; i++ {
		var t string
		t, err = c.text(i)
		b = append(b, t...)
	}
	e.inc = string(b)
	return e, err
}

// cmpTo compares the edges of two cursors. Keys are read only where all else is equal.
func (c *adjCursor) cmpTo(o *adjCursor) int {
	if c.a != o.a || c.label != o.label || c.b != o.b {
		return cmp.Or(cmp.Compare(c.a, o.a), cmp.Compare(c.label, o.label), cmp.Compare(c.b, o.b))
	}
	x, err := c.text(0)
	y, err2 := o.text(0)
	if err = cmp.Or(err, err2); err != nil {
		c.err = err
	}
	return strings.Compare(x, y)
}

// AdjIter goes through edges of a vertex: for bool; it.Next(); {}, then Err.
type AdjIter struct {
	x      *AdjReader
	cs     []*adjCursor // the newest run first
	cur    *adjCursor
	a      uint64
	labels []uint32 // those wanted; nil: all
	li     int
	alone  bool
	began  bool
	past   *adjEnt // where it goes on behind, if it does
	err    error
}

// Iter makes an iterator for the lists of one direction; Seek begins one.
func (x *AdjReader) Iter(in bool) *AdjIter {
	it := &AdjIter{x: x}
	for _, r := range x.runs {
		it.cs = append(it.cs, x.cursor(r, b2i(in)))
	}
	return it
}

// Seek begins the edges of a vertex, by its number; labels are ascending numbers of those wanted, nil: all.
func (it *AdjIter) Seek(vertex uint64, labels []uint32) {
	it.a, it.labels, it.li, it.cur, it.began, it.past = vertex, labels, 0, nil, false, nil
}

// begin puts the cursors where the list, or that of the next wanted label, begins.
func (it *AdjIter) begin() {
	to, past := adjEnt{a: it.a}, false
	if it.labels != nil {
		to.label = it.labels[it.li]
	}
	if p := it.past; p != nil && (it.labels == nil || p.label == to.label) {
		to, past = *p, true
	}
	n := 0
	it.cur, it.past = nil, nil
	for _, c := range it.cs {
		if c.seek(to, past); c.err != nil {
			it.err = c.err
		}
		if it.in(c) {
			it.cur = c
			n++
		}
	}
	it.alone = n == 1
	it.began = true
}

func (it *AdjIter) in(c *adjCursor) bool {
	return c.ok && c.a == it.a && (it.labels == nil || c.label == it.labels[it.li])
}

// Next goes to the next edge; false at the end, or after an error, which Err gives.
func (it *AdjIter) Next() bool {
	for it.err == nil && (it.labels == nil || it.li < len(it.labels)) {
		fresh := !it.began
		if fresh {
			it.begin()
		}
		if it.alone {
			c := it.cur
			if !fresh {
				c.next()
			}
			if it.in(c) && c.p.ops == nil {
				return true
			}
			for it.in(c) {
				if c.op() != adjGone {
					return true
				}
				c.next()
			}
			if it.err = c.err; it.err != nil {
				return false
			}
		} else if it.cur != nil {
			if it.merge(fresh) {
				return true
			}
			if it.err != nil {
				return false
			}
		}
		if it.labels == nil {
			return false
		}
		it.li++
		it.began = false
	}
	return false
}

// merge is Next where several runs have edges of the list.
func (it *AdjIter) merge(fresh bool) bool {
	for {
		if !fresh { // past the edge given last, in all runs
			cur := it.cur
			for _, c := range it.cs {
				if c != cur && it.in(c) && c.cmpTo(cur) == 0 {
					c.next()
				}
				it.err = cmp.Or(it.err, c.err)
			}
			if cur.next(); it.err != nil || cur.err != nil {
				it.err = cmp.Or(it.err, cur.err)
				return false
			}
		}
		fresh = false
		var best *adjCursor
		for _, c := range it.cs {
			if it.in(c) && (best == nil || c.cmpTo(best) < 0) {
				best = c
			}
			if it.err = c.err; it.err != nil {
				return false
			}
		}
		if it.cur = best; best == nil {
			return false
		}
		if best.op() != adjGone {
			return true
		}
	}
}

func (it *AdjIter) Err() error       { return it.err }
func (it *AdjIter) Neighbor() uint64 { return it.cur.b }
func (it *AdjIter) Label() uint32    { return it.cur.label }

// Include is the value of included field i.
func (it *AdjIter) Include(i int) (IndexValue, error) {
	t, err := it.cur.text(1 + i)
	if err == nil && !IndexValue(t).is(it.x.def.Include[i].Type) {
		err = adjBad("an included value")
	}
	return IndexValue(t), err
}

// Edge is the edge's key in the source.
func (it *AdjIter) Edge() (string, error) {
	rest, err := it.cur.text(0)
	if err != nil || len(it.x.def.KeyParts) == 0 {
		return rest, err
	}
	from, to := it.cur.a, it.cur.b
	if it.cur.dir == 1 {
		from, to = to, from
	}
	var b []byte
	for _, part := range it.x.def.KeyParts {
		var v IndexValue
		switch part {
		case "from":
			v, err = it.x.Name(from)
		case "to":
			v, err = it.x.Name(to)
		default:
			v, err = it.x.Label(it.cur.label)
		}
		if err != nil {
			return "", err
		}
		b = append(b, v...)
	}
	return string(append(b, rest...)), nil
}

// place is that of the edge, in full.
func (it *AdjIter) place() (string, error) {
	c := it.cur
	k, err := c.text(0)
	return adjPlace(&adjEnt{a: c.a, label: c.label, b: c.b}, 3) + k, err
}

// Degree is how many edges of a direction a vertex has, with the labels wanted (nil: all). Neighbours are not decoded for it.
func (x *AdjReader) Degree(in bool, vertex uint64, labels []uint32) (n int64, err error) {
	defer x.s.beginRead()()
	for _, r := range x.runs {
		c := x.cursor(r, b2i(in))
		for i := 0; i == 0 || i < len(labels); i++ {
			label := uint32(0)
			if labels != nil {
				if len(labels) == 0 {
					return 0, nil
				}
				label = labels[i]
			}
			for c.seek(adjEnt{a: vertex, label: label}, false); c.ok && c.a == vertex && (labels == nil || c.label == label); {
				if c.p.ops == nil {
					n += int64(c.left) + 1
					c.list(c.li + 1)
					continue
				}
				switch c.op() {
				case adjAdded:
					n++
				case adjGone:
					n--
				}
				c.next()
			}
			if c.err != nil {
				return 0, c.err
			}
		}
	}
	return n, nil
}

// Expand calls fn for each of the vertices, in the order of their numbers, with the edges of one direction; i is the vertex's place in the list, and it is to be used within fn only. Pages
// are read side by side, and where packs are remote those of many vertices are asked for together.
func (x *AdjReader) Expand(ctx context.Context, in bool, vertices []uint64, labels []uint32, fn func(i int, it *AdjIter) error) error {
	defer x.s.beginRead()()
	order := make([]int, len(vertices))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(vertices[a], vertices[b]) })
	reads := x.s.cellReads()
	defer reads.close()
	it := x.Iter(in)
	for len(order) > 0 {
		n := min(len(order), adjAhead)
		if err := x.ahead(ctx, in, vertices, order[:n], labels, reads); err != nil {
			return err
		}
		for _, i := range order[:n] {
			if it.Seek(vertices[i], labels); ctx.Err() != nil {
				return ctx.Err()
			}
			if err := cmp.Or(fn(i, it), it.err); err != nil {
				return err
			}
		}
		order = order[n:]
	}
	return nil
}

// ahead reads the pages that the lists of some vertices begin in, and for long lists some after them.
func (x *AdjReader) ahead(ctx context.Context, in bool, vertices []uint64, order []int, labels []uint32, reads *vecReads) error {
	if len(order) == 1 && !reads.on() {
		return nil
	}
	label := uint32(0)
	if len(labels) > 0 {
		label = labels[0]
	}
	type want struct {
		v    recVal
		kind byte
		run  uint32
	}
	var l []want
	seen := map[[32]byte]bool{}
	for _, r := range x.runs {
		if r.mem[0] != nil || r.over[b2i(in)] {
			continue
		}
		prefix := adjPrefix(r.n, b2i(in))
		keys := make([]string, len(order))
		for i, at := range order {
			keys[i] = prefix + adjPlace(&adjEnt{a: vertices[at], label: label}, 2)
		}
		leaves, err := x.rd.view.leaves(ctx, keys, reads)
		if err != nil {
			return err
		}
		for i, n := range leaves {
			if n == nil {
				continue
			}
			end := prefix + adjPlace(&adjEnt{a: vertices[order[i]] + 1}, 1)
			for j, k := n.at(keys[i]), 0; j < len(n.keys) && n.keys[j] < end && k < 16 && len(l) < 2*adjAhead; j, k = j+1, k+1 {
				if !strings.HasPrefix(n.keys[j], prefix) {
					continue
				}
				v, err := recDecode(n.vals[j])
				if err != nil {
					return err
				}
				if !v.chunked() || seen[v.sha] || x.s.vols.adj.get(adjCacheKey{v.sha, x.pageKind(r.n)}) != nil {
					continue
				}
				seen[v.sha] = true
				l = append(l, want{v, x.pageKind(r.n), r.n})
			}
		}
	}
	if len(l) == 0 {
		return nil
	}
	return x.s.recLoadBy(ctx, reads, len(l), func(i int) *recVal { return &l[i].v }, func(i int, b []byte) error {
		p, cost, err := x.pageValue(l[i].run)(b)
		if err == nil {
			x.Pages.Add(1)
			x.Bytes.Add(int64(len(b)))
			x.s.vols.adj.put(adjCacheKey{l[i].v.sha, l[i].kind}, p, cost)
		}
		return err
	})
}

// ---- merging runs --------------------------------------------------------------------

// adjFeed gives edges in order.
type adjFeed func() (e adjEnt, ok bool, err error)

func adjOf(l []adjEnt) adjFeed {
	return func() (e adjEnt, ok bool, err error) {
		if len(l) == 0 {
			return e, false, nil
		}
		e, l = l[0], l[1:]
		return e, true, nil
	}
}

// feed gives the edits of a run from where they count.
func (x *AdjReader) feed(r *adjRunOf, dir int) adjFeed {
	c := x.cursor(r, dir)
	began := false
	return func() (e adjEnt, ok bool, err error) {
		if !began {
			began = true
			c.seek(adjEnt{}, false)
		} else if c.ok {
			c.next()
		}
		if !c.ok {
			return e, false, c.err
		}
		e, err = c.ent()
		return e, err == nil, err
	}
}

// adjMerge makes one of feeds, the newest first: what all edits of an edge do together.
func adjMerge(feeds []adjFeed) adjFeed {
	if len(feeds) == 1 {
		return feeds[0]
	}
	heads := make([]adjEnt, len(feeds))
	have := make([]bool, len(feeds))
	pull := func(i int) (err error) {
		heads[i], have[i], err = feeds[i]()
		return err
	}
	began := false
	return func() (e adjEnt, ok bool, err error) {
		if !began {
			began = true
			for i := range feeds {
				if err := pull(i); err != nil {
					return e, false, err
				}
			}
		}
		for {
			best := -1
			for i := range heads {
				if have[i] && (best < 0 || adjCmp(&heads[i], &heads[best]) < 0) {
					best = i
				}
			}
			if best < 0 {
				return e, false, nil
			}
			e = heads[best]
			before := e.op != adjAdded // was it there before the oldest of them?
			for i := best; i < len(heads); i++ {
				if have[i] && adjCmp(&heads[i], &e) == 0 {
					before = heads[i].op != adjAdded
					if err := pull(i); err != nil {
						return e, false, err
					}
				}
			}
			switch {
			case e.op == adjGone && !before:
				continue // it came and went
			case e.op != adjGone && before:
				e.op = adjSet
			case e.op != adjGone:
				e.op = adjAdded
			}
			return e, true, nil
		}
	}
}

// adjPacker cuts edges into pages.
type adjPacker struct {
	edits bool
	incs  int
	out   func(place string, page []byte) error
	l     []adjEnt
	size  int
	first string // the place of the page
	own   int    // where the edges of the last vertex begin in l
	under int    // and the size before them
}

func (w *adjPacker) cost(e *adjEnt) int {
	n := 1 + len(e.key) + len(e.inc)
	if k := len(w.l); k == 0 || w.l[k-1].a != e.a || w.l[k-1].label != e.label {
		return n + 4 + uvarintLen(adjZig(e.a, e.b))
	}
	return n + uvarintLen(e.b-w.l[len(w.l)-1].b)
}

func (w *adjPacker) add(e adjEnt) error {
	if k := len(w.l); k > 0 {
		next := w.l[k-1].a != e.a
		switch {
		case next && w.size >= adjPageBytes:
			if err := w.cut(k, &e); err != nil {
				return err
			}
		case w.size >= adjPageBytes*3/2 && w.own > 0 && w.under >= adjPageBytes/2: // a vertex that would be cut in two goes into the next page
			if err := w.cut(w.own, &w.l[w.own]); err != nil {
				return err
			}
		case w.size >= adjPageBytes*3/2:
			if err := w.cut(k, &e); err != nil {
				return err
			}
		}
		if next {
			w.own, w.under = len(w.l), w.size
		}
	}
	w.size += w.cost(&e)
	w.l = append(w.l, e)
	return nil
}

// cut writes the first n edges as a page; next is the edge after them.
func (w *adjPacker) cut(n int, next *adjEnt) error {
	place, ok := adjBetween(&w.l[n-1], next)
	if !ok { // the page grows
		return nil
	}
	if err := w.out(w.first, adjEncode(w.l[:n], w.edits, w.incs)); err != nil {
		return err
	}
	w.first = place
	rest := w.l[n:]
	w.l, w.size, w.own, w.under = append(w.l[:0], rest...), 0, 0, 0
	for i := range w.l {
		e := &w.l[i]
		w.size += 2 + len(e.key) + len(e.inc)
	}
	return nil
}

// end writes what is left.
func (w *adjPacker) end() error {
	if len(w.l) == 0 {
		return nil
	}
	err := w.out(w.first, adjEncode(w.l, w.edits, w.incs))
	w.l, w.size, w.own, w.under = w.l[:0], 0, 0, 0
	return err
}

// adjPack packs a feed that begins where nothing is before it.
func adjPack(f adjFeed, edits bool, incs int, out func(place string, page []byte) error) (run AdjRun, err error) {
	w := &adjPacker{edits: edits, incs: incs, out: out}
	for {
		e, ok, err := f()
		if err != nil {
			return run, err
		}
		if !ok {
			return run, w.end()
		}
		run.Rows++
		run.Added += int64(b2i(e.op == adjAdded))
		run.Gone += int64(b2i(e.op == adjGone))
		if err := w.add(e); err != nil {
			return run, err
		}
	}
}

// ---- making and maintaining ------------------------------------------------------------

// AdjRefreshOptions says what a refresh is to do.
type AdjRefreshOptions struct {
	Gen     uint64 // the source generation (0: the head)
	Rebuild bool   // from the records alone, whatever the index holds
	Steps   int    // stop after so many generations of the index (0: when done), with errAdjPaused when there is more to do
}

// AdjResult says what making or refreshing an index did.
type AdjResult struct {
	ID        string       `json:"id"`
	Root      *RecordsRoot `json:"root"`
	State     AdjState     `json:"state"`
	How       string       `json:"how"`     // current, resumed, built, refreshed or rebuilt
	Changes   int64        `json:"changes"` // source records that differed
	Edits     int64        `json:"edits"`
	Steps     int          `json:"steps"`  // generations written
	Folded    int64        `json:"folded"` // edges of base pages that were written again
	NodesRead int          `json:"source_nodes_read"`
	Shared    int          `json:"source_subtrees_shared"`
	Written   int64        `json:"bytes_written"` // new nodes and pages, before compression
}

// adjWork makes the next generation of an index.
type adjWork struct {
	x    *AdjReader
	st   AdjState
	over bool
	ops  map[string][]byte // nil: delete
	size int
	res  *AdjResult

	names  map[IndexValue]uint64 // that a build gave in this generation
	labels map[IndexValue]uint32 // and labels
}

func (w *adjWork) put(key string, v []byte) {
	w.size += len(key) + len(v) - len(w.ops[key])
	w.ops[key] = v
}

func (w *adjWork) del(key string) {
	if w.ops[key] == nil {
		w.ops[key] = nil
	}
}

func (w *adjWork) batch() *RecordBatch {
	b := &RecordBatch{Note: adjNoteOf(w.x.hash, &w.st), Expect: w.x.rd.root.Gen, index: true}
	if w.over {
		b.over = &RecordsRoot{}
		def, _ := json.Marshal(w.x.def)
		w.put(adjKeyDef, def)
	}
	st, _ := json.Marshal(&w.st)
	w.put(adjKeyState, st)
	for k, v := range w.ops {
		if v == nil {
			b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: k})
		} else {
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: v})
		}
	}
	return b
}

func (x *AdjReader) work(res *AdjResult) *adjWork {
	return &adjWork{x: x, st: x.st.clone(), ops: map[string][]byte{}, res: res}
}

// empty is the index before there was anything in it.
func (x *AdjReader) empty() *AdjReader {
	rd := &RecordsReader{s: x.s, root: &RecordsRoot{ID: x.rd.root.ID, Gen: x.rd.root.Gen}, view: ftView{s: x.s, kind: recMap}, closed: true}
	e := &AdjReader{adjPlan: x.adjPlan, s: x.s, rd: rd, labelAt: map[IndexValue]uint32{}, st: AdjState{Next: 1}}
	e.open()
	return e
}

// AdjCreate makes an index of generation gen (0: the head) of the definition's source, as a new collection.
func (s *Store) AdjCreate(def AdjacencyDef, o AdjRefreshOptions) (*AdjResult, error) {
	return s.adjCreateAs(newUUIDv7(), def, o)
}

func (s *Store) adjCreateAs(id string, def AdjacencyDef, o AdjRefreshOptions) (*AdjResult, error) {
	def, err := s.adjDefOf(def, o.Gen)
	if err != nil {
		return nil, err
	}
	p, err := def.plan()
	if err != nil {
		return nil, err
	}
	src, err := s.RecordsOpen(def.Source, o.Gen) // and it stays while the index is made
	if err != nil {
		return nil, err
	}
	defer src.Close()
	if idxDerived(src.root.Note) {
		return nil, fmt.Errorf("%w: the source is an index", errAdj)
	}
	if err := s.ownDerived("records", def.Source, "records", id); err != nil { // an owner's index is the owner's
		return nil, err
	}
	root, err := s.recordsCreateAs(id, "")
	if err != nil {
		return nil, err
	}
	none := (&AdjReader{adjPlan: p, s: s, rd: &RecordsReader{s: s, root: root}}).empty()
	w := none.work(nil)
	w.over, w.st = true, AdjState{IndexBinding: p.binding(src.root), Next: 1}
	if _, err := s.RecordsCommit(id, w.batch()); err != nil {
		return nil, err
	}
	o.Gen = src.root.Gen
	res, err := s.AdjRefresh(id, o)
	if err != nil && !errors.Is(err, errAdjPaused) {
		return nil, errors.Join(err, s.RecordsDelete(id))
	}
	if err == nil {
		err = s.idxTidyBy(id, 1, adjNoteParse) // the empty generation too
	}
	return res, err
}

// adjUpdate is a refresh that goes on.
type adjUpdate struct {
	s     *Store
	id    string
	steps int
	x     *AdjReader // the head
	res   *AdjResult
}

// commit publishes one generation and opens the index there.
func (u *adjUpdate) commit(w *adjWork) error {
	r, err := u.s.RecordsCommit(u.id, w.batch())
	if err != nil {
		return err
	}
	u.res.Steps++
	u.res.Written += r.NodeBytes + r.ChunkBytes
	next, err := u.s.AdjOpen(u.id, r.Root.Gen)
	if err != nil {
		return err
	}
	u.x.Close()
	u.x = next
	fireTestHook(hookIndexStep)
	if u.steps > 0 && u.res.Steps >= u.steps && (!next.st.Complete || next.st.Fold != nil) {
		return errAdjPaused
	}
	return nil
}

// pass makes generations until the index is at one of its source. over: from nothing.
func (u *adjUpdate) pass(to *RecordsReader, how string, over bool) error {
	u.res.How = how
	form := ""
	for over || !u.x.st.Complete || u.x.st.IndexBinding != u.x.binding(to.root) {
		w, err := u.step(to, over, form)
		if errors.Is(err, errAdjNames) && form == "" { // form "number" does not do any more
			form, over = adjNames, true
			if how != "built" {
				u.res.How = "rebuilt"
			}
			continue
		}
		if err != nil {
			return err
		}
		if over = false; w == nil {
			continue
		}
		if err := u.commit(w); err != nil {
			return err
		}
	}
	return nil
}

// fold writes the base with all runs, if that is due or was begun.
func (u *adjUpdate) fold() error {
	for u.x.st.Complete && (u.x.st.Fold != nil || u.x.due()) {
		w := u.x.work(u.res)
		if w.st.Fold == nil {
			w.st.Fold = &AdjFold{}
			for _, r := range w.st.Runs {
				w.st.Fold.Runs = append(w.st.Fold.Runs, r.N)
				w.st.Base += r.Added - r.Gone
			}
		}
		if err := w.fold([2][]adjEnt{}, true); err != nil {
			return err
		}
		if err := u.commit(w); err != nil {
			return err
		}
	}
	return nil
}

// AdjRefresh brings an index to a generation of its source.
func (s *Store) AdjRefresh(id string, o AdjRefreshOptions) (res *AdjResult, err error) {
	x, err := s.AdjOpen(id, 0)
	if err != nil {
		return nil, err
	}
	res = &AdjResult{ID: id, How: "current"}
	u := &adjUpdate{s: s, id: id, steps: o.Steps, x: x, res: res}
	defer func() { u.x.Close() }()
	src, err := s.RecordsOpen(x.def.Source, o.Gen)
	if err != nil {
		return nil, err
	}
	defer src.Close()
	first := x.rd.root.Gen
	defer func() {
		if err == nil || errors.Is(err, errAdjPaused) {
			res.Root, res.State = u.x.rd.root, u.x.State()
			if err == nil {
				err = s.idxTidyBy(id, first, adjNoteParse)
			}
		}
	}()
	if !x.st.Complete && !o.Rebuild { // go on with what was interrupted, if the generations are still there
		if to := x.bound(&x.st.IndexBinding); to != nil {
			var base *RecordsReader
			if x.st.From != nil {
				base = x.bound(x.st.From)
			}
			if x.st.From == nil || base != nil {
				err = u.pass(to, "resumed", false)
			}
			to.Close()
			if base != nil {
				base.Close()
			}
			if err != nil {
				return res, err
			}
		}
	}
	switch st, b := &u.x.st, u.x.binding(src.root); {
	case o.Rebuild || !st.Complete:
		err = u.pass(src, map[bool]string{true: "built", false: "rebuilt"}[!st.Complete && st.From == nil], true)
	case b == st.IndexBinding:
	case b.Contents == st.Contents && b.Records == st.Records: // the same records: only the binding moves
		w := u.x.work(res)
		w.st.IndexBinding = b
		res.How = "refreshed"
		err = u.commit(w)
	default:
		from := u.x.bound(&st.IndexBinding)
		if from == nil || st.New > st.Named+4096 { // what the edges were read from is gone, so what went cannot be known; or most names came one by one
			err = u.pass(src, "rebuilt", true)
		} else if st.Fold != nil { // one that was interrupted comes first
			err = u.fold()
		}
		if err == nil && res.How != "rebuilt" {
			if err = u.pass(src, "refreshed", false); errors.Is(err, errAdjDense) {
				err = u.pass(src, "rebuilt", true)
			}
		}
		if from != nil {
			from.Close()
		}
	}
	if err == nil {
		err = u.fold()
	}
	return res, err
}

// adjFollow is the batch that takes an index, head being its newest generation, to a generation of its source that may not have its name
// yet, as idxFollow in section 16zz7: for a transaction over both roots.
func (s *Store) adjFollow(head, to *RecordsReader, source string) (*RecordBatch, error) {
	x, err := adjRead(head)
	if err != nil {
		return nil, err
	}
	if x.def.Source != source {
		return nil, fmt.Errorf("%w: %s is an index of %s", errAdj, head.root.ID, x.def.Source)
	}
	was, err := s.RecordsOpen(source, 0) // what the transaction makes has no name yet, and the lock of the source is held
	if err != nil {
		return nil, err
	}
	defer was.Close()
	if x.Answers(was.root) == "contents" { // the same records under another number, as after going back: from there, not from a generation that may be gone
		x.st.IndexBinding = x.binding(was.root)
	}
	from := x.bound(&x.st.IndexBinding)
	if !x.st.Complete || from == nil {
		return nil, errAdjStale
	}
	defer from.Close()
	w, err := (&adjUpdate{s: s, x: x, res: &AdjResult{}}).step(to, false, "")
	if err == nil && !w.st.Complete {
		err = fmt.Errorf("%w: more than %d changes of edges at once", errAdj, adjStepEdges)
	}
	if err != nil {
		return nil, err
	}
	return w.batch(), nil
}

// due: the runs are so many, or so large, that the base is written again.
func (x *AdjReader) due() bool {
	return len(x.st.Runs) > adjRunsMax || len(x.st.Runs) > 0 && x.st.runRows()*adjFoldShare >= x.st.Base
}

// bound opens the generation that a binding names, nil when it is gone or another one.
func (x *AdjReader) bound(b *IndexBinding) *RecordsReader {
	rd, err := x.s.RecordsOpen(b.Source, b.Gen)
	if err != nil {
		return nil
	}
	if x.binding(rd.root) != *b {
		rd.Close()
		return nil
	}
	return rd
}

// collect reads what differs between two generations of the source, from a key on, as edits: at most so many, and then more is true.
func (p *adjPlan) collect(from, to *RecordsReader, covered []byte, limit int, res *AdjResult) (out []adjRaw, last string, more bool, err error) {
	at := p.rows.part
	if covered != nil {
		at += string(covered) + "\x00"
	}
	var old volRef
	if from != nil {
		old = from.root.tree
	}
	d := to.s.idxDiffFrom(old, to.root.tree, at)
	size := 0
	for {
		key, a, b, ok := d.next()
		if ok {
			key, ok = strings.CutPrefix(key, p.rows.part)
		}
		if !ok {
			break
		}
		if len(out) >= limit || size >= adjStepBytes {
			more = true
			break
		}
		res.Changes++
		var was, is adjRaw
		if a != nil {
			if was, err = p.raw(from, key, a); err != nil {
				return nil, "", false, err
			}
		}
		if b != nil {
			if is, err = p.raw(to, key, b); err != nil {
				return nil, "", false, err
			}
		}
		last = key
		size += 2*len(key) + len(is.inc)
		same := a != nil && b != nil && was.from == is.from && was.to == is.to && was.label == is.label
		if a != nil && !same {
			was.op, was.inc = adjGone, ""
			out = append(out, was)
		}
		if b != nil && !(same && was.inc == is.inc) {
			if is.op = adjAdded; same {
				is.op = adjSet
			}
			out = append(out, is)
		}
	}
	res.NodesRead += d.read
	res.Shared += d.skip
	return out, last, more, d.err
}

// step makes the next generation on the way to a source generation. over: from nothing. form: "", or the one that is to be.
func (u *adjUpdate) step(to *RecordsReader, over bool, form string) (*adjWork, error) {
	s, x, res := u.s, u.x, u.res
	defer s.beginRead()()
	if over {
		x = x.empty()
		res.Edits = 0
	}
	w := x.work(res)
	w.over = over
	st := &w.st
	if st.Complete {
		was := st.IndexBinding
		st.From, st.Covered = &was, nil
	}
	st.IndexBinding, st.Complete = x.binding(to.root), false
	var old *RecordsReader
	if st.From != nil {
		var err error
		if old, err = s.RecordsOpen(st.From.Source, st.From.Gen); err != nil {
			return nil, err
		}
		defer old.Close()
	}
	if st.Form == "" && st.Records > int64(adjStepEdges) { // names come first, in generations of their own
		return w, w.number(u, to, form)
	}
	raws, last, more, err := x.collect(old, to, st.Covered, adjStepEdges, res)
	if err != nil {
		return nil, err
	}
	if st.From != nil && res.How == "refreshed" && (res.Edits+int64(len(raws)))*2 > st.Records+128 {
		return nil, errAdjDense
	}
	if st.Form == "" {
		if more {
			return w, w.number(u, to, form)
		}
		if err := w.number(u, nil, form, raws...); err != nil {
			return nil, err
		}
	}
	ents, err := x.resolve(raws, st.Form, w.names, w.labels, w.vertex, w.label)
	if err != nil {
		return nil, err
	}
	res.Edits += int64(len(ents))
	if more {
		st.Covered = []byte(last)
		return w, w.run(adjBoth(ents), 0)
	}
	st.Complete, st.From, st.Covered = true, nil, nil
	if err := w.finish(adjBoth(ents)); err != nil {
		return nil, err
	}
	if !st.ok() {
		return nil, adjBad("%d edges for %d records: build it again", st.edges(), st.Records)
	}
	return w, nil
}

// number names the vertices and labels of a source (to), or of all its edges, and chooses the form.
func (w *adjWork) number(u *adjUpdate, to *RecordsReader, form string, raws ...adjRaw) error {
	ends, labels := map[IndexValue]struct{}{}, map[IndexValue]struct{}{}
	rows := 0
	take := func(r *adjRaw) {
		ends[r.from], ends[r.to], labels[r.label] = struct{}{}, struct{}{}, struct{}{}
		rows++
	}
	for i := range raws {
		take(&raws[i])
	}
	if to != nil {
		part := w.x.rows.part
		it := to.view.iter(part)
		for it.next() && strings.HasPrefix(it.key, part) {
			r, err := w.x.raw(to, it.key[len(part):], it.val)
			if err != nil {
				return err
			}
			take(&r)
		}
		if err := it.err(); err != nil {
			return err
		}
	}
	if len(labels) > adjLabelMax {
		return fmt.Errorf("%w: %d labels; an index has at most %d", errAdj, len(labels), adjLabelMax)
	}
	if w.x.def.Label == nil { // all edges have the label 0
		clear(labels)
		labels[IndexMissing] = struct{}{}
	}
	w.names = map[IndexValue]uint64{}
	sorted := func(m map[IndexValue]struct{}) []IndexValue {
		l := make([]IndexValue, 0, len(m))
		for v := range m {
			l = append(l, v)
		}
		slices.Sort(l)
		return l
	}
	for _, v := range sorted(labels) {
		w.label(v)
	}
	l := sorted(ends)
	if form != adjNames && w.x.def.From.Type != "text" && w.x.def.From.Type != "binary" {
		own, most := true, uint64(0)
		for _, v := range l {
			n, ok := adjOwn(v)
			own, most = own && ok, max(most, n)
		}
		// Numbers that are far apart make differences long, in both directions; names are stored once, and found again.
		if n := float64(max(len(l), 1)); own && (float64(most) <= 4*n || 2*float64(rows)*math.Log2(float64(most+1)/n)/8 <= 12*n) {
			w.st.Form = adjNumbers
			return nil
		}
	}
	var page []IndexValue
	first, size := uint64(0), 0
	flush := func() error {
		if len(page) == 0 {
			return nil
		}
		b := binary.AppendUvarint(binary.AppendUvarint(nil, first), uint64(len(page)))
		w.put(adjNameKey+string(page[0]), adjPutTexts(b, len(page), func(i int) string { return string(page[i]) }))
		w.put(adjFirstKey+string(binary.BigEndian.AppendUint64(nil, first)), []byte(page[0]))
		first += uint64(len(page))
		page, size = page[:0], 0
		if w.size < adjStepBytes || u.id == "" {
			return nil
		}
		st := w.st // more than a generation takes: what is there is written again if the build is interrupted before the last of them
		w.st.Labels, w.st.Named = 0, 0
		ops := w.ops
		for k := range ops {
			if k[:1] == adjLabelKey {
				delete(ops, k)
			}
		}
		if err := u.commit(w); err != nil && !errors.Is(err, errAdjPaused) {
			return err
		}
		w.x, w.st, w.ops, w.size, w.over = u.x, st, map[string][]byte{}, 0, false
		for v, n := range w.labels {
			w.put(adjLabelKey+string(v), binary.AppendUvarint(nil, uint64(n)))
		}
		return nil
	}
	for i, v := range l {
		w.names[v] = uint64(i)
		if page = append(page, v); i > 0 {
			size += 2 + len(v)
			for j := 0; j < len(v) && j < len(l[i-1]) && v[j] == l[i-1][j]; j++ {
				size--
			}
		}
		if size >= adjNamesBytes {
			if err := flush(); err != nil {
				return err
			}
		}
	}
	w.st.Form, w.st.Named = adjNames, int64(len(l))
	return flush()
}

// vertex gives a new vertex its number.
func (w *adjWork) vertex(v IndexValue) uint64 {
	n := uint64(w.st.Named + w.st.New)
	w.st.New++
	w.put(adjNewKey+string(v), binary.AppendUvarint(nil, n))
	w.put(adjNewNumKey+string(binary.BigEndian.AppendUint64(nil, n)), []byte(v))
	return n
}

func (w *adjWork) label(v IndexValue) uint32 {
	n := uint32(w.st.Labels)
	w.st.Labels++
	w.put(adjLabelKey+string(v), binary.AppendUvarint(nil, uint64(n)))
	if w.labels == nil {
		w.labels = map[IndexValue]uint32{}
	}
	w.labels[v] = n
	return n
}

// resolve gives the edges of a step their numbers; known and given are names and labels that the index does not have yet, and vertex and label name those that are new.
func (x *AdjReader) resolve(raws []adjRaw, form string, known map[IndexValue]uint64, given map[IndexValue]uint32, vertex func(IndexValue) uint64, label func(IndexValue) uint32) ([]adjEnt, error) {
	names := map[IndexValue]uint64{}
	labels := map[IndexValue]uint32{}
	var l, ls []IndexValue
	for i := range raws {
		r := &raws[i]
		if form == adjNames {
			for _, v := range []IndexValue{r.from, r.to} {
				if _, ok := names[v]; !ok {
					names[v] = 0
					l = append(l, v)
				}
			}
		}
		if _, ok := labels[r.label]; !ok {
			labels[r.label] = 0
			ls = append(ls, r.label)
		}
	}
	slices.Sort(l)
	for _, v := range l {
		n, ok := known[v]
		if !ok {
			var err error
			if n, ok, err = x.Vertex(v); err != nil {
				return nil, err
			}
		}
		if !ok {
			n = vertex(v)
		}
		names[v] = n
	}
	slices.Sort(ls)
	for _, v := range ls {
		n, ok := x.labelAt[v]
		if !ok {
			n, ok = given[v]
		}
		if !ok {
			n = label(v)
		}
		if n >= adjLabelMax {
			return nil, fmt.Errorf("%w: more than %d labels", errAdj, adjLabelMax)
		}
		labels[v] = n
	}
	out := make([]adjEnt, len(raws))
	for i := range raws {
		r, e := &raws[i], &out[i]
		*e = adjEnt{label: labels[r.label], op: r.op, key: r.key, inc: r.inc}
		if form == adjNames {
			e.a, e.b = names[r.from], names[r.to]
			continue
		}
		var ok, ok2 bool
		e.a, ok = adjOwn(r.from)
		if e.b, ok2 = adjOwn(r.to); !ok || !ok2 {
			return nil, errAdjNames
		}
	}
	return out, nil
}

// adjBoth gives edges in the order of either direction.
func adjBoth(l []adjEnt) (both [2][]adjEnt) {
	in := make([]adjEnt, len(l))
	for i, e := range l {
		e.a, e.b = e.b, e.a
		in[i] = e
	}
	both = [2][]adjEnt{l, in}
	parallelForState(2, 2, 1, func() struct{} { return struct{}{} }, func(struct{}) {}, func(_ struct{}, i int) {
		slices.SortFunc(both[i], func(a, b adjEnt) int { return adjCmp(&a, &b) })
	})
	return both
}

// run writes edits as a run, with the take newest runs in it.
func (w *adjWork) run(edits [2][]adjEnt, take int) error {
	st := &w.st
	n := st.Next
	var run [2]AdjRun
	for dir := range run {
		feeds := []adjFeed{adjOf(edits[dir])}
		for _, r := range w.x.runs[:take] {
			feeds = append(feeds, w.x.feed(r, dir))
		}
		prefix := adjPrefix(n, dir)
		var err error
		if run[dir], err = adjPack(adjMerge(feeds), true, len(w.x.def.Include), func(place string, page []byte) error {
			w.put(prefix+place, page)
			return nil
		}); err != nil {
			return err
		}
	}
	if run[0] != run[1] {
		return adjBad("the directions have different edits: build it again")
	}
	for _, r := range w.x.runs[:take] {
		if err := w.drop(r.n); err != nil {
			return err
		}
	}
	st.Runs = st.Runs[:len(st.Runs)-take]
	if run[0].Rows > 0 {
		run[0].N = n
		st.Runs = append(st.Runs, run[0])
		st.Next++
	}
	return nil
}

// drop takes the pages of a run away.
func (w *adjWork) drop(run uint32) error {
	prefix := adjPrefix(run, 0)[:5]
	it := w.x.rd.view.iter(prefix)
	for it.next() && strings.HasPrefix(it.key, prefix) {
		w.del(it.key)
	}
	return it.err()
}

// finish takes the last edits of a refresh in: into the base if that costs little, else as a run.
func (w *adjWork) finish(edits [2][]adjEnt) error {
	st := &w.st
	rows := int64(len(edits[0]))
	if all := rows + st.runRows(); st.Fold == nil && all <= int64(adjStepEdges) {
		direct := st.Base <= 4096
		if !direct && all <= 4096 {
			n, err := w.x.touched(edits, all*adjFoldBytes)
			if err != nil {
				return err
			}
			direct = n <= all*adjFoldBytes
		}
		if direct {
			for _, r := range st.Runs {
				st.Base += r.Added - r.Gone
			}
			for i := range edits[0] {
				st.Base += int64(b2i(edits[0][i].op == adjAdded) - b2i(edits[0][i].op == adjGone))
			}
			return w.fold(edits, false)
		}
	}
	if rows == 0 {
		return nil
	}
	take := 0
	for i := len(st.Runs) - 1; i >= 0 && st.Runs[i].Rows <= adjTier*rows && rows+st.Runs[i].Rows <= int64(adjStepEdges); i-- {
		if st.Fold != nil && slices.Contains(st.Fold.Runs, st.Runs[i].N) {
			break
		}
		rows += st.Runs[i].Rows
		take++
	}
	return w.run(edits, take)
}

// touched is how many bytes the pages of the base have that edits and runs fall in; it stops past limit.
func (x *AdjReader) touched(edits [2][]adjEnt, limit int64) (total int64, err error) {
	for dir := range edits {
		feeds := []adjFeed{adjOf(edits[dir])}
		for _, r := range x.runs[:len(x.runs)-1] {
			feeds = append(feeds, x.feed(r, dir))
		}
		f := adjMerge(feeds)
		prefix, end := adjPrefix(0, dir), ""
		for total <= limit {
			e, ok, err := f()
			if err != nil {
				return 0, err
			}
			if !ok {
				break
			}
			key := prefix + adjPlace(&e, 3) + e.key
			if end != "" && key < end {
				continue
			}
			c, err := x.floor(key)
			if err != nil {
				return 0, err
			}
			if c.valid() && strings.HasPrefix(c.key(), prefix) {
				v, err := recDecode(c.val())
				if err != nil {
					return 0, err
				}
				total += v.length()
			}
			if c.valid() {
				c.next()
			}
			if c.err != nil {
				return 0, c.err
			}
			if end = prefix + "\xff"; c.valid() {
				end = c.key()
			}
		}
	}
	return total, nil
}

// ents are the edges of a page.
func (x *AdjReader) ents(p *adjPage) ([]adjEnt, error) {
	r := &adjRunOf{}
	r.mem[0] = []adjMemPage{{p: p}}
	c := x.cursor(r, 0)
	c.p = p
	out := make([]adjEnt, 0, p.rows)
	for c.list(0); c.ok; c.next() {
		e, err := c.ent()
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, c.err
}

// fold writes the base again with edits and runs in it, page by page where they fall: all runs, or those of the state's fold from where it is. bounded: as
// much as one generation takes, and the state says how far it came.
func (w *adjWork) fold(edits [2][]adjEnt, bounded bool) error {
	x, st := w.x, &w.st
	runs := x.runs[:len(x.runs)-1]
	dir := 0
	if st.Fold != nil {
		runs = runs[len(runs)-len(st.Fold.Runs):]
		dir = st.Fold.Dir
	}
	for ; dir < 2; dir++ {
		feeds := []adjFeed{adjOf(edits[dir])}
		for _, r := range runs {
			feeds = append(feeds, x.feed(r, dir))
		}
		next := adjMerge(feeds)
		prefix := adjPrefix(0, dir)
		place := func(e *adjEnt) string { return adjPlace(e, 3) + e.key }
		pk := &adjPacker{incs: len(x.def.Include), out: func(at string, page []byte) error { w.put(prefix+at, page); return nil }}
		e, ok, err := next()
		for ok && err == nil {
			if bounded && w.size >= adjStepBytes { // the base has every edit before this one
				st.Fold.Dir, st.Fold.Place = dir, []byte(place(&e))
				return nil
			}
			c, err := x.floor(prefix + place(&e)) // the page that the edit falls in
			if err != nil {
				return err
			}
			in := c.valid() && strings.HasPrefix(c.key(), prefix)
			if pk.first = ""; in {
				pk.first = c.key()[len(prefix):]
			} else if c.valid() && c.key() < prefix { // none: it comes before the first one
				c.next()
			}
			for {
				var base []adjEnt
				if in {
					p, err := x.page(0, c.val())
					if err != nil {
						return err
					}
					if base, err = x.ents(p); err != nil {
						return err
					}
					w.res.Folded += int64(len(base))
					w.del(c.key())
					c.next()
				}
				var end adjEnt // where the next page begins
				in = c.valid() && strings.HasPrefix(c.key(), prefix)
				if in {
					var good bool
					if end, good = adjPlaceOf(c.key()[len(prefix):]); !good {
						return adjBad("a place")
					}
				}
				if c.err != nil {
					return c.err
				}
				for ok && (!in || adjCmp(&e, &end) < 0) && !(len(base) == 0 && bounded && w.size >= adjStepBytes) {
					for len(base) > 0 && adjCmp(&base[0], &e) < 0 {
						if err := pk.add(base[0]); err != nil {
							return err
						}
						base = base[1:]
					}
					there := len(base) > 0 && adjCmp(&base[0], &e) == 0
					if there {
						base = base[1:]
					}
					if there != (e.op != adjAdded) {
						return adjBad("an edit does not fit the edges that there are: build the index again")
					}
					if e.op != adjGone {
						e.op = adjAdded
						if err := pk.add(e); err != nil {
							return err
						}
					}
					if e, ok, err = next(); err != nil {
						return err
					}
				}
				for i := range base {
					if err := pk.add(base[i]); err != nil {
						return err
					}
				}
				if !in || len(pk.l) == 0 || bounded && w.size >= adjStepBytes {
					break
				}
				if pk.size >= adjPageBytes/4 { // else the next page is written together with this one, which would be small; and so it is if an edit falls in it, too
					if !ok {
						break
					}
					at, err := x.floor(prefix + place(&e))
					if err != nil {
						return err
					}
					if at.key() != c.key() {
						break
					}
				}
			}
			if err := pk.end(); err != nil {
				return err
			}
		}
		if err != nil {
			return err
		}
	}
	if st.Fold == nil {
		st.Runs = nil
	} else {
		st.Runs = st.Runs[len(st.Fold.Runs):]
	}
	st.Fold = nil
	for _, r := range runs {
		if err := w.drop(r.n); err != nil {
			return err
		}
	}
	return nil
}

// bridge lays what src has differently over the index, in memory; false: it is too much, or cannot be known.
func (x *AdjReader) bridge(ctx context.Context, src *RecordsRoot, limit int) (bool, error) {
	from := x.bound(&x.st.IndexBinding)
	if from == nil {
		return false, nil
	}
	defer from.Close()
	defer x.s.beginRead()()
	to := &RecordsReader{s: x.s, root: src, view: ftView{s: x.s, kind: recMap, tree: src.tree}, closed: true}
	raws, _, more, err := x.collect(from, to, nil, limit, &AdjResult{})
	if more || err != nil {
		return false, err
	}
	if x.st.Form == "" && len(raws) > 0 {
		return false, nil
	}
	x.names = map[IndexValue]uint64{}
	ents, err := x.resolve(raws, x.st.Form, nil, nil, func(v IndexValue) uint64 {
		n := uint64(x.st.Named+x.st.New) + uint64(len(x.added))
		x.names[v], x.added = n, append(x.added, v)
		return n
	}, func(v IndexValue) uint32 {
		n := uint32(len(x.labels))
		x.labels, x.labelAt[v] = append(x.labels, v), n
		return n
	})
	if err != nil {
		return false, err
	}
	run := &adjRunOf{n: math.MaxUint32}
	for dir, l := range adjBoth(ents) {
		run.mem[dir] = []adjMemPage{}
		if _, err := adjPack(adjOf(l), true, len(x.def.Include), func(place string, page []byte) error {
			p, err := adjPageOf(page, true, len(x.def.Include))
			run.mem[dir] = append(run.mem[dir], adjMemPage{place, p})
			return err
		}); err != nil {
			return false, err
		}
	}
	b := x.binding(src)
	x.bridged, x.edits, x.runs = &b, len(ents), slices.Insert(x.runs, 0, run)
	return true, ctx.Err()
}

// ---- edges as a relation -----------------------------------------------------------------

// AdjFields are the columns of edges: from, label (if the definition has one), to, edge (the key), then the included fields.
func (d *AdjacencyDef) fields() []RelField {
	typ := func(f *IndexField) (t TypedType) {
		switch f.Type {
		case "int":
			return TypedType{Kind: TypedInt64}
		case "uint":
			return TypedType{Kind: TypedUint64}
		}
		t.UnmarshalText([]byte(f.Type))
		return t
	}
	l := []RelField{{Name: "from", Type: typ(&d.From)}, {Name: "to", Type: typ(&d.To)}, {Name: "edge", Type: TypedType{Kind: TypedBinary}}}
	if d.Label != nil {
		l = append(l, RelField{Name: "label", Type: typ(d.Label)})
	}
	for i := range d.Include {
		l = append(l, RelField{Name: d.Include[i].Path, Type: typ(&d.Include[i])})
	}
	return l
}

// adjRow is an edge with values.
type adjRow struct {
	adjRaw
	edge  string
	place string // in the order of the answer
}

// adjEdges is a RelOp over edges that next gives: batches have them in rows, by place.
type adjEdges struct {
	def    *AdjacencyDef
	fields []RelField
	next   func(ctx context.Context) (*adjRow, error) // nil: the end
	size   int
	rows   []*adjRow
	b      RelBatch
	done   func() error
}

func (o *adjEdges) Fields() []RelField { return o.fields }

func (o *adjEdges) Close() error {
	done := o.done
	if o.done = nil; done == nil {
		return nil
	}
	return done()
}

func (o *adjEdges) Next(ctx context.Context) (*RelBatch, error) {
	o.rows = o.rows[:0]
	for len(o.rows) < o.size {
		r, err := o.next(ctx)
		if err != nil {
			return nil, err
		}
		if r == nil {
			break
		}
		o.rows = append(o.rows, r)
	}
	n := len(o.rows)
	if n == 0 {
		return nil, ctx.Err()
	}
	if o.b.Cols == nil {
		o.b.Cols = make([]RelCol, len(o.fields))
	}
	o.b.N, o.b.keys = n, o.b.keys[:0]
	for i, f := range o.fields {
		o.b.Cols[i].reset(relForm(f.Type), n)
	}
	for k, r := range o.rows {
		o.b.keys = append(o.b.keys, r.edge)
		rest := []byte(r.inc)
		for i, f := range o.fields {
			var v TypedValue
			ok := true
			switch {
			case i == 0:
				v, _, ok = typedReadOrder([]byte(r.from), f.Type)
			case i == 1:
				v, _, ok = typedReadOrder([]byte(r.to), f.Type)
			case i == 2:
				v = TypedValue{State: TypedPresent, B: []byte(r.edge), Size: int64(len(r.edge))}
			case i == 3 && o.def.Label != nil:
				v, _, ok = typedReadOrder([]byte(r.label), f.Type)
			default:
				v, rest, ok = typedReadOrder(rest, f.Type)
			}
			if !ok {
				return nil, adjBad("a value of edge %q", r.edge)
			}
			o.b.Cols[i].put(relForm(f.Type), int32(k), n, &v)
		}
	}
	return &o.b, nil
}

// Edges gives the edges of one direction of vertices, in the order of their numbers, as batches for the operators of section 16zz18; the columns are from, to, edge, label if there is one, and the
// included fields. labels: those wanted (nil: all). The reader is to stay open until the operator is closed.
func (x *AdjReader) Edges(ctx context.Context, in bool, vertices []uint64, labels []uint32) RelOp {
	o := &adjEdges{def: &x.def, fields: x.def.fields(), size: RelBatchRows}
	next, stop := iter.Pull2(func(yield func(*adjRow, error) bool) {
		err := x.Expand(ctx, in, vertices, labels, func(i int, it *AdjIter) error {
			me, err := x.Name(vertices[i])
			if err != nil {
				return err
			}
			return it.rows(ctx, me, func(r *adjRow) bool { return yield(r, nil) })
		})
		if err != nil && err != errAdjEnough {
			yield(nil, err)
		}
	})
	o.next = func(context.Context) (*adjRow, error) { r, err, _ := next(); return r, err }
	o.done = func() error { stop(); return nil }
	return o
}

var errAdjEnough = errors.New("enough")

// rows calls yield with what is left of the iterator, whose vertex is me; ends that come together are looked up together.
func (it *AdjIter) rows(ctx context.Context, me IndexValue, yield func(*adjRow) bool) error {
	x, in := it.x, it.cs[0].dir == 1
	const most = 256
	var l []*adjRow
	var far []uint64
	more := true
	for more {
		l, far = l[:0], far[:0]
		for len(l) < most {
			if more = it.Next(); !more {
				break
			}
			e, err := it.cur.ent()
			if err != nil {
				return err
			}
			r := &adjRow{adjRaw: adjRaw{from: me, to: me, label: IndexMissing, key: e.key, inc: e.inc}}
			if x.def.Label != nil {
				if r.label, err = x.Label(e.label); err != nil {
					return err
				}
			}
			r.place = adjPlace(&e, 3) + e.key
			l, far = append(l, r), append(far, e.b)
		}
		if it.err != nil {
			return it.err
		}
		names, err := x.Names(ctx, far)
		if err != nil {
			return err
		}
		for i, r := range l {
			if in {
				r.from = names[i]
			} else {
				r.to = names[i]
			}
			if r.edge = r.key; len(x.def.KeyParts) > 0 {
				var b strings.Builder
				for _, part := range x.def.KeyParts {
					b.WriteString(string(r.part(part)))
				}
				r.edge = b.String() + r.key
			}
			if !yield(r) {
				return errAdjEnough
			}
		}
	}
	return ctx.Err()
}

// Names are the vertices of numbers. Where packs are remote the pages are asked for together.
func (x *AdjReader) Names(ctx context.Context, l []uint64) ([]IndexValue, error) {
	out := make([]IndexValue, len(l))
	if x.st.Form != adjNames {
		for i, n := range l {
			var err error
			if out[i], err = x.Name(n); err != nil {
				return nil, err
			}
		}
		return out, nil
	}
	order := make([]int, len(l))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return cmp.Compare(l[a], l[b]) })
	if err := x.aheadNames(ctx, l, order); err != nil {
		return nil, err
	}
	for k, i := range order {
		if k > 0 && l[order[k-1]] == l[i] {
			out[i] = out[order[k-1]]
			continue
		}
		var err error
		if out[i], err = x.Name(l[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// aheadNames reads the pages of the names of numbers, in order, side by side.
func (x *AdjReader) aheadNames(ctx context.Context, l []uint64, order []int) error {
	reads := x.s.cellReads()
	defer reads.close()
	if len(order) < 2 || !reads.on() {
		return nil
	}
	defer x.s.beginRead()()
	var keys []string
	for _, i := range order {
		if l[i] < uint64(x.st.Named) {
			keys = append(keys, adjFirstKey+string(binary.BigEndian.AppendUint64(nil, l[i])))
		}
	}
	leaves, err := x.rd.view.leaves(ctx, keys, reads)
	if err != nil {
		return err
	}
	var pages []string
	for i, n := range leaves {
		at := n.at(keys[i])
		v, err := recDecode(n.vals[at])
		if err != nil {
			return err
		}
		if k := adjNameKey + string(v.inline); n.keys[at][:1] == adjFirstKey && (len(pages) == 0 || pages[len(pages)-1] != k) {
			pages = append(pages, k)
		}
	}
	if leaves, err = x.rd.view.leaves(ctx, pages, reads); err != nil {
		return err
	}
	var want []recVal
	for i, n := range leaves {
		at, ok := slices.BinarySearch(n.keys, pages[i])
		if !ok {
			continue // Name says so
		}
		v, err := recDecode(n.vals[at])
		if err != nil {
			return err
		}
		if v.chunked() && x.s.vols.adj.get(adjCacheKey{v.sha, 255}) == nil {
			want = append(want, v)
		}
	}
	return x.s.recLoadBy(ctx, reads, len(want), func(i int) *recVal { return &want[i] }, func(i int, b []byte) error {
		p, cost, err := adjNamesValue(b)
		if err == nil {
			x.Pages.Add(1)
			x.Bytes.Add(int64(len(b)))
			x.s.vols.adj.put(adjCacheKey{want[i].sha, 255}, p, cost)
		}
		return err
	})
}

// ---- questions ------------------------------------------------------------------------------

// AdjQuery asks for the edges of a vertex.
type AdjQuery struct {
	Vertex   IndexValue
	In       bool         // those that enter it
	Labels   []IndexValue // nil: all; IndexMissing and IndexNull are labels, too
	Where    *RelExpr     // over the columns of AdjReader.Edges
	Limit    int          // 0: recScanMax
	After    string       // the token of the page before
	Values   bool         // with the records, each compared with what the index says of it
	Plan     string       // "index", "scan", or "": the index if it can
	Bridge   int          // edits that may be laid over the index in memory (0: adjBridge; less: none)
	Fallback bool         // scan the source if no generation of the index can answer
}

// AdjAnswer says how a question was answered.
type AdjAnswer struct {
	Source   IndexBinding `json:"source"`
	Plan     string       `json:"plan"` // index or scan
	IndexGen uint64       `json:"index_generation,omitempty"`
	Match    string       `json:"match,omitempty"`          // as AdjReader.Answers
	Bridged  int          `json:"bridged,omitempty"`        // edits laid over the index
	Rows     int          `json:"rows"`                     // edges of the answer
	Seen     int64        `json:"seen"`                     // edges read for it
	Pages    int64        `json:"index_pages,omitempty"`    // of the index, that were not in memory
	Records  int64        `json:"source_records,omitempty"` // read
	Next     string       `json:"next,omitempty"`           // the token of the next page
}

// AdjEdge is an edge of an answer.
type AdjEdge struct {
	Key             string
	From, To, Label IndexValue
	Include         []IndexValue
	Record          *Record // with Values

	def *AdjacencyDef
}

func (e AdjEdge) MarshalJSON() ([]byte, error) {
	v := struct {
		Edge    string                     `json:"edge,omitempty"`
		Edge64  []byte                     `json:"edge_base64,omitempty"`
		From    json.RawMessage            `json:"from"`
		To      json.RawMessage            `json:"to"`
		Label   json.RawMessage            `json:"label,omitempty"`
		Include map[string]json.RawMessage `json:"include,omitempty"`
		Record  *Record                    `json:"record,omitempty"`
	}{From: idxToJSON(e.From, e.def.From.Type), To: idxToJSON(e.To, e.def.To.Type), Record: e.Record}
	if e.def.Label != nil {
		v.Label = idxToJSON(e.Label, e.def.Label.Type)
	}
	for i, x := range e.Include {
		if v.Include == nil {
			v.Include = map[string]json.RawMessage{}
		}
		v.Include[e.def.Include[i].Path] = idxToJSON(x, e.def.Include[i].Type)
	}
	if printable := utf8.ValidString(e.Key) && !strings.ContainsFunc(e.Key, func(r rune) bool { return r < ' ' }); printable {
		v.Edge = e.Key
	} else {
		v.Edge64 = []byte(e.Key)
	}
	return json.Marshal(v)
}

func (r *adjRow) out(d *AdjacencyDef) (AdjEdge, error) {
	e := AdjEdge{Key: r.edge, From: r.from, To: r.to, Label: r.label, def: d}
	rest := r.inc
	for range d.Include {
		n := idxLen(rest, 0)
		if n == 0 {
			return e, adjBad("included values of edge %q", r.edge)
		}
		e.Include, rest = append(e.Include, IndexValue(rest[:n])), rest[n:]
	}
	return e, nil
}

// AdjSelect answers a question on generation gen (0: the head) of an index's source. The edges of an answer are the same whatever the plan; their order is the index's, or that of label, other end and key for a scan.
// A token is of one index generation, or of the source's contents for a scan.
func (s *Store) AdjSelect(ctx context.Context, id string, gen uint64, q AdjQuery, fn func(AdjEdge) error) (*AdjAnswer, error) {
	bad := func(f string, a ...any) (*AdjAnswer, error) {
		return nil, fmt.Errorf("%w: %s", errAdj, fmt.Sprintf(f, a...))
	}
	x, err := s.AdjOpen(id, 0)
	if err != nil {
		return nil, err
	}
	defer func() { x.Close() }()
	src, err := s.RecordsOpen(x.def.Source, gen)
	if err != nil {
		return nil, err
	}
	defer src.Close()
	if q.Limit < 0 || q.Limit > recScanMax || q.Plan != "" && q.Plan != "index" && q.Plan != "scan" {
		return bad("an answer has at most %d edges, and the plan is index or scan", recScanMax)
	}
	if q.Vertex == "" || q.Vertex.Absent() || !q.Vertex.is(x.def.From.Type) {
		return bad("a vertex is a value of type %s", x.def.From.Type)
	}
	for _, l := range q.Labels {
		if x.def.Label == nil || !l.is(x.def.Label.Type) {
			return bad("a label is a value of the definition's field for it")
		}
	}
	limit := cmp.Or(q.Limit, recScanMax)
	ans := &AdjAnswer{Source: x.binding(src.root), Plan: "index"}
	if q.Plan == "scan" {
		ans.Plan = "scan"
	} else if x.Answers(src.root) == "" {
		bridge := cmp.Or(q.Bridge, -1)
		if q.Bridge < 0 {
			bridge = 0
		}
		y, err := s.AdjFor(ctx, id, src.root, bridge)
		switch {
		case err == nil:
			x.Close()
			x = y
		case errors.Is(err, errAdjStale) && q.Fallback && q.Plan == "":
			ans.Plan = "scan"
		default:
			return nil, err
		}
	}
	defer s.beginRead()()
	state := "scan " + ans.Source.Contents
	if ans.Plan == "index" {
		ans.IndexGen, ans.Match, ans.Bridged = x.rd.root.Gen, x.Answers(src.root), x.edits
		state = fmt.Sprintf("index %x %s", x.rd.root.commit, ans.Source.Contents)
	}
	b, _ := json.Marshal([]any{state, hex.EncodeToString(x.hash[:]), []byte(q.Vertex), q.In, q.Labels, q.Where})
	head := sha256.Sum256(b)
	after := ""
	if q.After != "" {
		t, err := base64.RawURLEncoding.DecodeString(q.After)
		if err != nil || len(t) <= 8 || !bytes.Equal(t[:8], head[:8]) {
			return nil, errAdjToken
		}
		after = string(t[8:])
	}
	o := &adjEdges{def: &x.def, fields: x.def.fields(), size: min(RelBatchRows, limit+1)}
	if ans.Plan == "index" {
		v, known, err := x.Vertex(q.Vertex)
		if err != nil {
			return nil, err
		}
		next, stop := iter.Pull2(func(yield func(*adjRow, error) bool) {
			if !known {
				return
			}
			it := x.Iter(q.In)
			it.Seek(v, x.Labels(q.Labels))
			if after != "" {
				e, ok := adjPlaceOf(after)
				if !ok || e.a != v {
					yield(nil, errAdjToken)
					return
				}
				it.after(&e)
			}
			if err := it.rows(ctx, q.Vertex, func(r *adjRow) bool { return yield(r, nil) }); err != nil && err != errAdjEnough {
				yield(nil, err)
			}
		})
		defer stop()
		o.next = func(context.Context) (*adjRow, error) { r, err, _ := next(); return r, err }
	} else {
		l, err := x.scan(ctx, src, &q, after, ans)
		if err != nil {
			return nil, err
		}
		o.next = func(context.Context) (*adjRow, error) {
			if len(l) == 0 {
				return nil, nil
			}
			r := l[0]
			l = l[1:]
			return r, nil
		}
	}
	var op RelOp = o
	if q.Where != nil {
		if op, err = RelWhere(o, *q.Where); err != nil {
			return nil, err
		}
	}
	last := ""
	for {
		b, err := op.Next(ctx)
		if err != nil {
			return nil, err
		}
		if b == nil {
			break
		}
		ans.Seen += int64(len(o.rows))
		for _, k := range b.Places() {
			r := o.rows[k]
			if ans.Rows == limit {
				ans.Next = base64.RawURLEncoding.EncodeToString(append(head[:8:8], last...))
				ans.Pages = x.Pages.Load()
				return ans, nil
			}
			e, err := r.out(&x.def)
			if err != nil {
				return nil, err
			}
			if q.Values {
				if e.Record, err = x.witness(src, r); err != nil {
					return nil, err
				}
				ans.Records++
			}
			if err := cmp.Or(ctx.Err(), fn(e)); err != nil {
				return nil, err
			}
			ans.Rows++
			last = r.place
		}
	}
	ans.Pages = x.Pages.Load()
	return ans, nil
}

// witness is the record of an edge, which says the same of it as the index.
func (x *AdjReader) witness(src *RecordsReader, r *adjRow) (*Record, error) {
	raw, ok, err := src.view.get(x.rows.part + r.edge)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, adjBad("the source has no record %q", r.edge)
	}
	is, err := x.raw(src, r.edge, raw)
	if err != nil {
		return nil, err
	}
	if is.from != r.from || is.to != r.to || is.label != r.label || is.key != r.key || is.inc != r.inc {
		return nil, adjBad("record %q is not the edge that the index has", r.edge)
	}
	v, err := recDecode(raw)
	if err != nil {
		return nil, err
	}
	b, err := src.s.recValue(&v)
	if err != nil {
		return nil, err
	}
	return &Record{Key: r.edge, Value: append([]byte{}, b...), Size: v.length(), SHA256: v.sum()}, nil
}

// after goes on behind a place in the vertex's edges.
func (it *AdjIter) after(e *adjEnt) {
	if it.labels != nil {
		for it.li < len(it.labels) && it.labels[it.li] < e.label {
			it.li++
		}
	}
	it.past = e
}

// scan finds the edges of a vertex in the source itself, in order. Of more than an answer needs it keeps the first, unless a condition may pass them over.
func (x *AdjReader) scan(ctx context.Context, src *RecordsReader, q *AdjQuery, after string, ans *AdjAnswer) (l []*adjRow, err error) {
	want := map[IndexValue]bool{}
	for _, v := range q.Labels {
		want[v] = true
	}
	keep := func(n int) {
		slices.SortFunc(l, func(a, b *adjRow) int { return strings.Compare(a.place, b.place) })
		if q.Where == nil && len(l) > n {
			clear(l[n:])
			l = l[:n]
		}
	}
	limit := cmp.Or(q.Limit, recScanMax) + 1
	full := 2*limit + 1024
	it := src.view.iter(x.rows.part)
	for it.next() && strings.HasPrefix(it.key, x.rows.part) {
		if ans.Records++; ans.Records%1024 == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		r := &adjRow{edge: it.key[len(x.rows.part):]}
		if r.adjRaw, err = x.raw(src, r.edge, it.val); err != nil {
			return nil, err
		}
		me, far := r.from, r.to
		if q.In {
			me, far = far, me
		}
		if me != q.Vertex || q.Labels != nil && !want[r.label] {
			continue
		}
		if r.place = string(r.label) + string(far) + r.key; r.place <= after {
			continue
		}
		if l = append(l, r); len(l) >= full {
			keep(limit)
		}
	}
	keep(limit)
	return l, it.err()
}

// ---- proof -----------------------------------------------------------------------------------

// AdjCheck is what AdjVerify found.
type AdjCheck struct {
	Root  *RecordsRoot `json:"root"`
	State AdjState     `json:"state"`
	Edges int64        `json:"edges"`      // of the source, each there once in both directions
	Bytes int64        `json:"page_bytes"` // of the pages that are not in memory
}

// adjSum adds digests up: equal sums for the same edges in any order.
type adjSum [4]uint64

func (t *adjSum) add(r *adjRaw) {
	b := make([]byte, 0, 256)
	for _, f := range []string{string(r.from), string(r.to), string(r.label), r.key, r.inc} {
		b = append(binary.AppendUvarint(b, uint64(len(f))), f...)
	}
	h := sha256.Sum256(b)
	c := uint64(0)
	for i := range t {
		t[i], c = bits.Add64(t[i], binary.LittleEndian.Uint64(h[8*i:]), c)
	}
}

// AdjVerify proves generation gen (0: the head) of an index against the source generation that it names: every record is an edge in both directions, with its label, key and included
// values, nothing else is, and the order is strict.
func (s *Store) AdjVerify(ctx context.Context, id string, gen uint64) (*AdjCheck, error) {
	x, err := s.AdjOpen(id, gen)
	if err != nil {
		return nil, err
	}
	defer x.Close()
	if !x.st.Complete {
		return nil, fmt.Errorf("%w: generation %d is partial", errAdjStale, x.rd.root.Gen)
	}
	src := x.bound(&x.st.IndexBinding)
	if src == nil {
		return nil, fmt.Errorf("%w: the source generation %d is gone", errAdjStale, x.st.Gen)
	}
	defer src.Close()
	n, err := x.proof(ctx, src)
	if err != nil {
		return nil, err
	}
	return &AdjCheck{x.rd.root, x.State(), n, x.Bytes.Load()}, nil
}

func (x *AdjReader) proof(ctx context.Context, src *RecordsReader) (int64, error) {
	defer x.s.beginRead()()
	var want adjSum
	records := int64(0)
	it := src.view.iter(x.rows.part)
	for it.next() && strings.HasPrefix(it.key, x.rows.part) {
		r, err := x.raw(src, it.key[len(x.rows.part):], it.val)
		if err != nil {
			return 0, err
		}
		if want.add(&r); records%1024 == 0 && ctx.Err() != nil {
			return 0, ctx.Err()
		}
		records++
	}
	if err := it.err(); err != nil {
		return 0, err
	}
	if err := x.proveNames(ctx); err != nil {
		return 0, err
	}
	name := map[uint64]IndexValue{}
	named := func(n uint64) (v IndexValue, err error) {
		v, ok := name[n]
		if !ok {
			if len(name) > 1<<20 {
				clear(name)
			}
			v, err = x.Name(n)
			name[n] = v
		}
		return v, err
	}
	for dir := range 2 {
		var feeds []adjFeed
		for _, r := range x.runs {
			feeds = append(feeds, x.feed(r, dir))
		}
		f := adjMerge(feeds)
		var have adjSum
		var last adjEnt
		n := int64(0)
		for {
			e, ok, err := f()
			if err != nil {
				return 0, err
			}
			if !ok {
				break
			}
			if n > 0 && adjCmp(&last, &e) >= 0 {
				return 0, adjBad("the order of edges")
			}
			if last = e; e.op != adjAdded {
				return 0, adjBad("an edit of an edge that is not there")
			}
			r := adjRaw{label: IndexMissing, key: e.key, inc: e.inc}
			if x.def.Label != nil {
				if r.label, err = x.Label(e.label); err != nil {
					return 0, err
				}
			}
			if dir == 1 {
				e.a, e.b = e.b, e.a
			}
			if r.from, err = named(e.a); err != nil {
				return 0, err
			}
			if r.to, err = named(e.b); err != nil {
				return 0, err
			}
			if have.add(&r); n%1024 == 0 && ctx.Err() != nil {
				return 0, ctx.Err()
			}
			n++
		}
		if n != records || have != want {
			return 0, adjBad("%s: %d edges, and the source has %d records, or others", [2]string{"out", "in"}[dir], n, records)
		}
	}
	return records, nil
}

// proveNames proves that numbers and names lead to each other, and that there are no others.
func (x *AdjReader) proveNames(ctx context.Context) error {
	for n := range uint64(x.st.Named + x.st.New) {
		v, err := x.Name(n)
		if err != nil {
			return err
		}
		if m, ok, err := x.Vertex(v); err != nil {
			return err
		} else if !ok || m != n {
			return adjBad("vertex %d has the name of another", n)
		}
		if n%1024 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
	}
	rows := [3]int64{}
	it := x.rd.view.iter(adjNameKey)
	for it.next() && it.key < adjLabelKey {
		switch it.key[:1] {
		case adjNameKey:
			p, err := x.namePage(it.val)
			if err != nil {
				return err
			}
			if t, _ := p.names.at(0); adjNameKey+t != it.key {
				return adjBad("a page of names that begins with another")
			}
			rows[0] += int64(p.names.n)
		case adjNewKey:
			rows[1]++
		case adjNewNumKey:
			rows[2]++
		}
	}
	if it.err() == nil && rows != [3]int64{x.st.Named, x.st.New, x.st.New} {
		return adjBad("%d names for %d and %d vertices", rows, x.st.Named, x.st.New)
	}
	return it.err()
}

// AdjInfo is one index in a list.
type AdjInfo struct {
	ID    string       `json:"id"`
	Root  *RecordsRoot `json:"root"`
	Def   AdjacencyDef `json:"definition"`
	State AdjState     `json:"state"`
}

// AdjList lists the indexes of a collection ("": of all) by their heads.
func (s *Store) AdjList(source string) ([]AdjInfo, error) {
	ids, err := s.Records()
	if err != nil {
		return nil, err
	}
	out := []AdjInfo{}
	for _, id := range ids {
		r, err := s.RecordsRootAt(id, 0)
		if errors.Is(err, errNoSuchRecords) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if b, _, ok := adjNoteParse(r.Note); !ok || source != "" && b.Source != source {
			continue
		}
		x, err := s.AdjOpen(id, r.Gen)
		if errors.Is(err, errNoSuchRecords) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, AdjInfo{id, r, x.def, x.State()})
		x.Close()
	}
	return out, nil
}

// AdjPrune deletes the generations of an index that answer for no generation its source still has, never the head; n is how many.
func (s *Store) AdjPrune(id string) (n int, err error) {
	x, err := s.AdjOpen(id, 0)
	if err != nil {
		return 0, err
	}
	src := x.def.Source
	x.Close()
	return s.idxPrune(id, src, adjNoteParse)
}

// ---- the API ---------------------------------------------------------------------------------

// adjQueryJSON is a question as clients write it: values as records have them, a missing label as {"missing":true}.
type adjQueryJSON struct {
	Vertex   json.RawMessage   `json:"vertex"`
	In       bool              `json:"in,omitempty"`
	Labels   []json.RawMessage `json:"labels,omitempty"`
	Where    *RelExpr          `json:"where,omitempty"`
	Limit    int               `json:"limit,omitempty"`
	After    string            `json:"after,omitempty"`
	Values   bool              `json:"values,omitempty"`
	Plan     string            `json:"plan,omitempty"`
	Bridge   int               `json:"bridge,omitempty"`
	Fallback bool              `json:"fallback,omitempty"`
}

func (j *adjQueryJSON) query(d *AdjacencyDef) (q AdjQuery, err error) {
	q = AdjQuery{In: j.In, Where: j.Where, Limit: j.Limit, After: j.After, Values: j.Values, Plan: j.Plan, Bridge: j.Bridge, Fallback: j.Fallback}
	value := func(raw json.RawMessage, typ string) (IndexValue, error) {
		raw = bytes.TrimSpace(raw)
		if len(raw) > 0 && raw[0] == '{' && string(idxMember(raw, "missing")) == "true" {
			return IndexMissing, nil
		}
		v, err := idxJSONValue(raw, typ)
		if err != nil {
			err = fmt.Errorf("%w: %v", errAdj, err)
		}
		return v, err
	}
	if j.Vertex == nil {
		return q, fmt.Errorf("%w: which vertex?", errAdj)
	}
	if q.Vertex, err = value(j.Vertex, d.From.Type); err != nil {
		return q, err
	}
	if j.Labels != nil {
		q.Labels = []IndexValue{}
	}
	for _, raw := range j.Labels {
		if d.Label == nil {
			return q, fmt.Errorf("%w: the definition has no label", errAdj)
		}
		v, err := value(raw, d.Label.Type)
		if err != nil {
			return q, err
		}
		q.Labels = append(q.Labels, v)
	}
	return q, nil
}

// AdjEdges is a page of an answer.
type AdjEdges struct {
	*AdjAnswer
	Edges []AdjEdge `json:"edges"`
}

// adjOp carries out the operations of records adjacency ("POST adjacency/create" and the like). o is the owner whose prefix the request is below, or nil, as for
// indexOp: what an index names besides is checked here.
func (s *Store) adjOp(ctx context.Context, o *owner, op, rawQuery string, body []byte) (any, error) {
	q := parseVolQuery(rawQuery, "id", "gen", "rebuild", "steps", "q")
	id, gen := q.q.Get("id"), uint64(q.num("gen", false))
	opt := AdjRefreshOptions{Gen: gen, Rebuild: q.flag("rebuild"), Steps: int(q.num("steps", false))}
	if q.err != nil {
		return nil, q.err
	}
	mine := func(index string) error {
		if err := s.ownHas(o, "records", index, errNoSuchRecords); err != nil || o == nil {
			return err
		}
		x, err := s.AdjOpen(index, 0)
		if err != nil {
			return err
		}
		defer x.Close()
		return s.ownHas(o, "records", x.def.Source, errNoSuchRecords)
	}
	paused := func(r *AdjResult, err error) (any, error) {
		if errors.Is(err, errAdjPaused) { // its state says so
			err = nil
		}
		return r, err
	}
	_, name, _ := strings.Cut(op, " adjacency/")
	if name != "list" && name != "create" {
		if err := mine(id); err != nil {
			return nil, err
		}
	}
	switch op {
	case "GET adjacency/list":
		all, err := s.AdjList(id)
		if err != nil {
			return nil, err
		}
		return slices.DeleteFunc(all, func(x AdjInfo) bool { return mine(x.ID) != nil }), nil
	case "POST adjacency/create":
		var d AdjacencyDef
		if err := volJSON(body, &d); err != nil {
			return nil, err
		}
		if d.Source = cmp.Or(d.Source, id); d.Source != id {
			return nil, fmt.Errorf("%w: the definition is of another source than the request", errAdj)
		}
		return paused(s.AdjCreate(d, opt))
	case "POST adjacency/refresh":
		return paused(s.AdjRefresh(id, opt))
	case "POST adjacency/prune":
		n, err := s.AdjPrune(id)
		return map[string]int{"deleted": n}, err
	case "GET adjacency/verify":
		return s.AdjVerify(ctx, id, gen)
	case "GET adjacency/show":
		x, err := s.AdjOpen(id, gen)
		if err != nil {
			return nil, err
		}
		defer x.Close()
		return AdjInfo{id, x.rd.root, x.def, x.State()}, nil
	case "GET adjacency/edges", "GET adjacency/degree":
		x, err := s.AdjOpen(id, 0)
		if err != nil {
			return nil, err
		}
		def := x.def
		x.Close()
		var j adjQueryJSON
		if err := volJSON([]byte(cmp.Or(q.q.Get("q"), "{}")), &j); err != nil {
			return nil, err
		}
		ask, err := j.query(&def)
		if err != nil {
			return nil, err
		}
		if name == "degree" {
			return s.adjDegree(ctx, id, def.Source, gen, &ask)
		}
		page := &AdjEdges{Edges: []AdjEdge{}}
		page.AdjAnswer, err = s.AdjSelect(ctx, id, gen, ask, func(e AdjEdge) error { page.Edges = append(page.Edges, e); return nil })
		return page, err
	}
	return nil, fmt.Errorf("%w: no records operation %q", errVolumeArgument, op)
}

// AdjDegree is how many edges a vertex has.
type AdjDegree struct {
	Source IndexBinding `json:"source"`
	Out    int64        `json:"out"`
	In     int64        `json:"in"`
}

func (s *Store) adjDegree(ctx context.Context, id, source string, gen uint64, q *AdjQuery) (*AdjDegree, error) {
	src, err := s.RecordsOpen(source, gen)
	if err != nil {
		return nil, err
	}
	defer src.Close()
	x, err := s.AdjFor(ctx, id, src.root, -1)
	if err != nil {
		return nil, err
	}
	defer x.Close()
	d := &AdjDegree{Source: x.Source()}
	v, ok, err := x.Vertex(q.Vertex)
	if err != nil || !ok {
		return d, err
	}
	labels := x.Labels(q.Labels)
	if d.Out, err = x.Degree(false, v, labels); err == nil {
		d.In, err = x.Degree(true, v, labels)
	}
	return d, err
}

// ---- the command -------------------------------------------------------------------------------

const adjUsage = `usage: zeros3 records adjacency COMMAND [-store DIR | -endpoint URL] ...
  create SOURCE -from SPEC -to SPEC [-label SPEC] [-include SPEC ...] [-gen N] [-steps N]   an index of the edges that the records of SOURCE are
  refresh INDEX [-gen N] [-rebuild] [-steps N]   bring it to a generation of its source, or go on with what was stopped
  list [SOURCE]                     indexes and what they answer for
  show INDEX [-gen N]               a generation of the index
  edges INDEX VERTEX [-in] [-label V ...] [-where JSON] [-gen N] [-limit N] [-after TOKEN] [-values] [-plan index|scan] [-bridge N] [-fallback]
                                    the edges that leave (-in: enter) a vertex at generation N of the source, as JSON lines; how they were found
                                    goes to standard error
  degree INDEX VERTEX [-label V ...] [-gen N]   how many there are, both ways
  verify INDEX [-gen N]             prove it against its source, edge by edge
  prune INDEX                       delete its generations whose source generations are gone
SPEC is PATH:TYPE, as for records index, or of a typed collection a field's name. VERTEX and V are JSON: 5, "x", null, {"missing":true}; a VERTEX that is
none is text. A condition (-where) is as those of zeros3 relation, over from, to, label, edge and the included fields.`

func runAdjacency(args []string) {
	usage := func() {
		fmt.Fprintln(os.Stderr, adjUsage)
		os.Exit(2)
	}
	if len(args) == 0 {
		usage()
	}
	cmd := args[0]
	need, known := map[string]int{"create": 1, "refresh": 1, "list": 0, "show": 1, "edges": 2, "degree": 2, "verify": 1, "prune": 1}[cmd]
	if !known {
		fmt.Fprintf(os.Stderr, "zeros3: records adjacency: unknown command %q\n", cmd)
		usage()
	}
	f := flag.NewFlagSet("records adjacency "+cmd, flag.ExitOnError)
	f.Usage = func() { fmt.Fprintln(f.Output(), adjUsage) }
	dir := f.String("store", "./zeros3-data", "path to an offline store")
	online := snapshotExportFlags(f)
	f.Lookup("endpoint").Usage = "work on this running server instead of -store"
	gen := f.Uint64("gen", 0, "generation (0: the head)")
	from, to := f.String("from", "", "create: the field with the vertex that an edge leaves"), f.String("to", "", "create: the field with the one that it enters")
	var labels, include idxList
	f.Var(&labels, "label", "create: the field with the label; edges, degree: a label")
	f.Var(&include, "include", "create: a field whose value the index carries")
	rebuild, steps := f.Bool("rebuild", false, "refresh: from the records alone"), f.Int("steps", 0, "create, refresh: stop after so many generations of the index")
	in, where := f.Bool("in", false, "edges: those that enter the vertex"), f.String("where", "", "edges: a condition")
	limit, after := f.Int("limit", 0, "edges: at most so many"), f.String("after", "", "edges: the token that the page before ended with")
	values, plan := f.Bool("values", false, "edges: with the records"), f.String("plan", "", "edges: index or scan (none: the index if it can)")
	bridge, fallback := f.Int("bridge", 0, "edges: at most so many edits are laid over an older generation of the index (-1: none)"), f.Bool("fallback", false, "edges: scan the source when the index cannot answer")
	arg := recordsArgs(f, args[1:])
	if len(arg) < need || cmd == "create" && (*from == "" || *to == "" || len(labels) > 1) {
		usage()
	}
	q := url.Values{}
	if len(arg) > 0 {
		q.Set("id", arg[0])
	}
	if *gen > 0 {
		q.Set("gen", strconv.FormatUint(*gen, 10))
	}
	if *steps > 0 {
		q.Set("steps", strconv.Itoa(*steps))
	}
	method := "GET"
	var body []byte
	switch cmd {
	case "create":
		d := AdjacencyDef{Version: adjVersion, Source: arg[0]}
		spec := func(s string) IndexField { x, err := idxSpec(s); recordsFail(err); return x }
		d.From, d.To = spec(*from), spec(*to)
		if len(labels) > 0 {
			l := spec(labels[0])
			d.Label = &l
		}
		for _, x := range include {
			d.Include = append(d.Include, spec(x))
		}
		method = "POST"
		body, _ = json.Marshal(d)
	case "refresh", "prune":
		if method = "POST"; *rebuild {
			q.Set("rebuild", "1")
		}
	case "edges", "degree":
		v := json.RawMessage(arg[1])
		if !json.Valid(v) {
			v, _ = json.Marshal(arg[1])
		}
		j := adjQueryJSON{Vertex: v, In: *in, Limit: *limit, After: *after, Values: *values, Plan: *plan, Bridge: *bridge, Fallback: *fallback}
		for _, x := range labels {
			j.Labels = append(j.Labels, json.RawMessage(x))
		}
		if *where != "" {
			j.Where = &RelExpr{}
			recordsFail(json.Unmarshal([]byte(*where), j.Where))
		}
		b, err := json.Marshal(j)
		recordsFail(err)
		q.Set("q", string(b))
	}
	call, _, closeStore, err := recordsCaller("adjacency "+cmd, method+" adjacency/"+cmd, q, &body, *dir, online, false)
	recordsFail(err)
	data, err := call()
	if cerr := closeStore(); err == nil {
		err = cerr
	}
	recordsFail(err)
	if cmd != "edges" {
		var out bytes.Buffer
		recordsFail(json.Indent(&out, data, "", "  "))
		fmt.Println(out.String())
		return
	}
	var page struct {
		Edges []json.RawMessage `json:"edges"`
	}
	var rest map[string]json.RawMessage
	recordsFail(cmp.Or(json.Unmarshal(data, &page), json.Unmarshal(data, &rest)))
	w := bufio.NewWriter(os.Stdout)
	for _, e := range page.Edges {
		w.Write(append(e, '\n'))
	}
	recordsFail(w.Flush())
	delete(rest, "edges")
	b, _ := json.Marshal(rest)
	fmt.Fprintln(os.Stderr, string(b))
}
