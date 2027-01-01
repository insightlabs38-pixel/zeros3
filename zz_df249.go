package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

// =============================================================================
// 16zz11. Vector indexes of record collections: a navigable graph bound to one generation (DF249)
//
// A vector index finds the rows of a collection whose vectors are nearest to a question's without reading all of them. It is derived and
// approximate: the rows are the authority for every vector and every distance, the graph only says which rows are worth reading. An
// answer by the graph says that it is approximate; its distances are computed from the rows, so what it shows is true, and what it may
// do is miss a row. An exact answer is the scan of the rows.
//
// Definition. VectorIndexDef: the source collection, the format and schema that say how a row is read (as in section 16zz7), one field
// of dim float32, little-endian, the metric (l2sq, cosine, ip) and how the graph is made (degree, build_effort, spread_percent, bits).
// Its SHA-256 over canonical JSON is its identity. A row whose vector is missing or null, or all zeros under cosine, has no distance and
// is not in the index. One of another length or with a value that is not finite makes the index refuse the generation, naming the row.
//
// Codes. The graph is made and walked on codes, never on the rows: a vector (under cosine: scaled to length 1) is its least and greatest
// value lo and hi, float32, and per dimension c = floor((x-lo)/(hi-lo)*65535 + 1/2), kept with 16 bits or, as (c+128)/257, with 8. A code is a
// function of its vector alone, so nothing is trained and nothing goes stale. bits 0 lets the first build choose: 16 where the error
// of 8 bits is more than annCoarse of the distance to near rows. Products of codes are integers and the floating-point steps are written so
// that no compiler fuses them: equal sources and definitions give equal graphs, byte for byte, on every machine and number of cores.
//
// Vertices. A row with a distance is a vertex, numbered from 0. A build numbers them by place: isqrt(n) rows are entries, half taken by a hash and
// half each the row farthest from those before; rows are sorted by their nearest entry, so near rows have near numbers and lie in the
// same pages. Later rows get the next numbers. A number means a row in one generation of the index only; the row's ID is its key.
//
// Graph. One layer. A vertex links to at most 1.5*degree others. A walk starts at the nearest of the entries and goes on from the
// nearest vertices seen, as HNSW's does at its bottom layer (Malkov and Yashunin); the entries do what its upper layers are for
// (raw/proto.txt: the same recall for the same work, better where rows lie in islands). Vertices go in by batches of at most 2% of those
// that are in: each looks for its neighbours in the graph as it was, in parallel, and then links are made both ways in the order of
// the numbers (ParlayANN). Of the vertices a walk met, one stays a neighbour unless a nearer neighbour is nearer to it by the spread
// (Vamana's rule, FreshDiskANN). Rows with equal codes are twins: one is in the graph, the others hang on it, because links between equal
// points use up every list. Last, each vertex that no way from the entries leads to is linked from the nearest one that has room, or becomes an entry.
//
// Form. An index is a record collection, as those of section 16zz7 are, and everything that keeps, moves, checks and deletes collections does
// so with it. Its keys (numbers of pages are u32, big-endian; varints are unsigned):
//
//	00 'd' definition    00 's' state (JSON)    00 'r' a report of the caller's, opaque (AnnSetReport)
//	01 key of a row      its vertex, varint
//	02 page              vertices page*V.. : varint count | lengths of the keys | keys | per vertex lo, hi | per vertex the code
//	03 page              links of vertices page*L.. : per vertex a varint 4*n+kind and, by kind,
//	                       0 not in the graph (n = 0)
//	                       1 n links       ascending: the first as the zigzag of its distance from the vertex, then gaps-1
//	                       2 a twin of     varint vertex (n = 0)
//	                       3 as 1, then twins: varint count, ascending, the first as it is, then gaps-1
//	04 page              dead vertices among page*65536.. : ascending, the first less page*65536, then gaps-1
//	05                   the entries, ascending, coded so too
//
// so a generation that changes few rows shares the pages of the others, and codes, which never change, are never written twice.
//
// Binding. As in section 16zz7: state and note name the source generation, its commitment and its contents, and an index answers only where
// the contents are equal. Ordinary batches on it are refused; a generation that an older build writes has no such note and is no index.
//
// Changes. The difference of two source generations gives the rows whose codes changed (a row whose vector is as it was costs nothing).
// A row that went is dead: walks pass through it and never give it. A new row is at first in the tail: it has a code and no links, and
// every question reads the tail's codes one by one. So a small refresh writes a few pages and is exact for what it adds. When the tail is longer
// than annTail says it goes into the graph, in one batch, for links that are changed together are written once. When a quarter of
// the vertices is dead, or more are new than were built, or half of the rows changed, the index is built again. When the generation that the index was
// made from is gone, all rows are read and compared with the codes instead.
//
// Reads. AnnFor opens the newest generation of an index that answers for a source generation. Pages are read when a walk needs them,
// checked by digest and form, and kept decoded (annCache); generations share those that are equal. Search gives candidates by codes, reads
// the nearest of them from the source and sorts by distance, then key. A filter says which rows may be given: walks pass through the others. When a
// walk would compare more than half of all vertices, all codes are compared instead. An answer that read every row it could give says complete.
// =============================================================================

const (
	annVersion   = 1
	annNote      = "zeros3.ann/1 "
	annKeyDef    = "\x00d"
	annKeyState  = "\x00s"
	annKeyReport = "\x00r"
	annRowKey    = "\x01"
	annVertKey   = "\x02"
	annLinkKey   = "\x03"
	annDeadKey   = "\x04"
	annEntryKey  = "\x05"
	annDimMax    = 1 << 14
	annReportMax = 64 << 10
	annNone      = math.MaxUint32

	annFree, annLinked, annTwin, annTwinned = 0, 1, 2, 3
)

// Variables for tests and the lab.
var (
	annPageBytes  = 16 << 10        // of codes in a page of vertices: one chunk
	annPageLinks  = 64              // vertices of a page of links
	annFlat       = 1024            // vertices up to which there is no graph
	annBatch      = 0.02            // of the graph: a batch of insertions
	annCoarse     = 0.01            // error of 8 bits against near rows, in squared distances
	annStepBytes  = int64(64 << 20) // of one generation of a build
	annStepOps    = 1 << 16
	annBuildBytes = int64(4 << 30) // memory that a build may take, by its own estimate
	annCacheBytes = int64(512 << 20)
	annDeadShare  = 4 // a build when 1 of so many is dead
	annTail       = func(n int) int { return max(256, 4*int(math.Sqrt(float64(n)))) }
)

var (
	errAnn        = errors.New("vector index: invalid argument")
	errNoAnn      = errors.New("vector index: the collection is not a vector index")
	errAnnStale   = errors.New("vector index: no generation of the index answers for this generation of its source")
	errAnnCorrupt = errors.New("vector index: corrupt")
	errAnnVector  = errors.New("vector index: a row's vector is not one of the definition's")
)

// idxDerived reports a note of a collection that is derived from another and changes by refresh only: an index of section 16zz7 or a vector index.
func idxDerived(note string) bool {
	return strings.HasPrefix(note, idxNote) || strings.HasPrefix(note, annNote)
}

// ---- definition ----------------------------------------------------------------

// VectorIndexDef defines a vector index. Zero values of how the graph is made stand for the defaults and are filled in.
type VectorIndexDef struct {
	Version int        `json:"version"`
	Source  string     `json:"source"`
	Format  string     `json:"format"`
	Schema  string     `json:"schema,omitempty"`
	Field   IndexField `json:"field"`
	Element string     `json:"element"`
	Dim     int        `json:"dim"`
	Metric  string     `json:"metric"`
	Degree  int        `json:"degree"`         // links that a choice of neighbours keeps
	Effort  int        `json:"build_effort"`   // vertices that the walk of an insertion keeps
	Spread  int        `json:"spread_percent"` // of squared distances
	Bits    int        `json:"bits,omitempty"` // 8, 16, or 0: the first build chooses
}

// Hash is the definition's identity.
func (d *VectorIndexDef) Hash() [32]byte {
	b, _ := json.Marshal(d)
	return sha256.Sum256(b)
}

func (d *VectorIndexDef) check() error {
	bad := func(f string, a ...any) error { return fmt.Errorf("%w: %s", errAnn, fmt.Sprintf(f, a...)) }
	d.Version, d.Element = cmp.Or(d.Version, annVersion), cmp.Or(d.Element, "float32")
	d.Metric, d.Degree, d.Effort, d.Spread = cmp.Or(d.Metric, "l2sq"), cmp.Or(d.Degree, 32), cmp.Or(d.Effort, 100), cmp.Or(d.Spread, 120)
	d.Field.Type = cmp.Or(d.Field.Type, "binary")
	if t, ok := vecTypeOf(d.Field.Type); ok && t.Kind == TypedVector { // a field of section 16zz10 says it all
		d.Dim, d.Element = cmp.Or(d.Dim, int(t.Dim)), t.String()[len("vector("):len("vector(")+7]
	}
	switch {
	case d.Version != annVersion:
		return bad("definition of version %d (this build speaks %d)", d.Version, annVersion)
	case d.Field.Type != "binary" && d.Field.Type != fmt.Sprintf("vector(%s,%d)", d.Element, d.Dim):
		return bad("field %q of type %q with %d %s: an index is of a dense vector field", d.Field.Path, d.Field.Type, d.Dim, d.Element)
	case d.Field.Type == "binary" && d.Element != "float32":
		return bad("vectors in a binary field are float32, little-endian")
	case d.Dim < 1 || d.Dim > annDimMax:
		return bad("dim is 1 to %d", annDimMax)
	case d.Metric != "l2sq" && d.Metric != "cosine" && d.Metric != "ip":
		return bad("metric %q is not l2sq, cosine or ip", d.Metric)
	case d.Degree < 4 || d.Degree > 128 || d.Effort < d.Degree || d.Effort > 1000 || d.Spread < 100 || d.Spread > 400:
		return bad("degree is 4 to 128, build_effort degree to 1000, spread_percent 100 to 400")
	case d.Bits != 0 && d.Bits != 8 && d.Bits != 16:
		return bad("bits is 0, 8 or 16")
	}
	return nil
}

// annPlan is a definition made ready.
type annPlan struct {
	def  VectorIndexDef
	hash [32]byte
	rows *idxPlan // how rows are read: an index of section 16zz7 over the field alone

	mu    sync.Mutex
	views []*annView // of a vector field, by source generation; a refresh reads two
}

// annView reads the vectors of a field of section 16zz10 row by row.
type annView struct {
	src *RecordsReader
	sel *typedSel
}

func (d VectorIndexDef) plan() (*annPlan, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	if d.Field.Type != "binary" {
		if d.Format != "typed" || !isHexDigest(d.Schema) || d.Field.ID == 0 {
			return nil, fmt.Errorf("%w: an index of a typed collection names its schema and its field by ID", errAnn)
		}
		rows := &idxPlan{def: IndexDef{Source: d.Source, Format: d.Format, Schema: d.Schema, Fields: []IndexField{d.Field}},
			idxFormat: &idxFormat{part: typedPartRow, count: func(r *RecordsRoot) int64 { return r.Rows }, val: true}}
		return &annPlan{def: d, hash: d.Hash(), rows: rows}, nil
	}
	rows, err := IndexDef{Source: d.Source, Format: d.Format, Schema: d.Schema, Fields: []IndexField{d.Field}}.plan()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errAnn, err)
	}
	d.Format = rows.def.Format
	return &annPlan{def: d, hash: d.Hash(), rows: rows}, nil
}

func (p *annPlan) binding(r *RecordsRoot) IndexBinding { return p.rows.binding(r) }

// vector reads the vector of a row of src, whose value is raw as the map has it; nil: it has no distance.
func (p *annPlan) vector(src *RecordsReader, key string, raw []byte) ([]float32, error) {
	var val []byte
	if p.rows.val {
		v, err := recDecode(raw)
		if err == nil {
			val, err = src.s.recValue(&v)
		}
		if err != nil {
			return nil, err
		}
	}
	bad := func(err error) error { return fmt.Errorf("%w: row %q: %w", errAnnVector, key, err) }
	if p.def.Field.Type != "binary" {
		v, err := p.typed(src, key, val)
		if err != nil {
			return nil, bad(err)
		}
		return v, nil
	}
	var out [1]IndexValue
	if err := p.rows.extract(src, key, val, out[:]); err != nil {
		return nil, bad(err)
	}
	if out[0].Absent() {
		return nil, nil
	}
	b := out[0].bytes()
	if len(b) != 4*p.def.Dim {
		return nil, bad(fmt.Errorf("%d bytes, not %d", len(b), 4*p.def.Dim))
	}
	v := make([]float32, p.def.Dim)
	zero := true
	for i := range v {
		v[i] = math.Float32frombits(uint32(b[4*i]) | uint32(b[4*i+1])<<8 | uint32(b[4*i+2])<<16 | uint32(b[4*i+3])<<24)
		if x := float64(v[i]); x-x != 0 {
			return nil, bad(fmt.Errorf("value %d is not finite", i))
		}
		zero = zero && v[i] == 0
	}
	if zero && p.def.Metric == "cosine" {
		return nil, nil
	}
	return v, nil
}

// typed is vector for a field of section 16zz10. A float64 element becomes the nearest float32, for the code only: answers are measured by the field.
func (p *annPlan) typed(src *RecordsReader, key string, val []byte) ([]float32, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	i := slices.IndexFunc(p.views, func(v *annView) bool { return v.src == src })
	if i < 0 {
		t, err := typedReaderOf(src)
		if err != nil {
			return nil, err
		}
		at, ok := t.schema.byID(p.def.Field.ID)
		if !ok || t.schema.Fields[at].Type.String() != p.def.Field.Type {
			return nil, fmt.Errorf("%w: the source has no field %d of type %s any more", errAnn, p.def.Field.ID, p.def.Field.Type)
		}
		if p.views = append(p.views, &annView{src, &typedSel{t: t, want: []int{at}, plans: map[uint32]*typedPlan{}}}); len(p.views) > 2 {
			p.views = p.views[1:]
		}
		i = len(p.views) - 1
	}
	var row TypedRow
	if err := p.views[i].sel.decode(key, val, &row); err != nil || row.Values[0].State != TypedPresent {
		return nil, err
	}
	at, _ := p.views[i].sel.t.schema.byID(p.def.Field.ID)
	t := p.views[i].sel.t.schema.Fields[at].Type
	out, zero := make([]float32, t.Dim), true
	for j := range out {
		out[j] = float32(t.vecElem(row.Values[0].B, j))
		if x := float64(out[j]); x-x != 0 {
			return nil, fmt.Errorf("value %d is no float32", j)
		}
		zero = zero && out[j] == 0
	}
	if zero && p.def.Metric == "cosine" {
		return nil, nil
	}
	return out, nil
}

// annDistance is the distance of an answer, computed from the vectors themselves, in 8 lanes of float64 without fused steps: l2sq the sum of squared
// differences, ip the negative inner product, cosine 1 less the cosine. (Names and bits are those that section 16zz10 defines, DF248.)
func annDistance(metric string, a, b []float32) float64 {
	sum := func(s *[8]float64) float64 { return ((s[0] + s[4]) + (s[2] + s[6])) + ((s[1] + s[5]) + (s[3] + s[7])) }
	var s, aa, bb [8]float64
	b = b[:len(a)]
	if metric == "l2sq" {
		for i, x := range a {
			d := float64(x) - float64(b[i])
			s[i&7] += float64(d * d)
		}
		return sum(&s)
	}
	for i, x := range a {
		s[i&7] += float64(float64(x) * float64(b[i]))
	}
	if metric == "ip" {
		return 0 - sum(&s)
	}
	for i, x := range a {
		aa[i&7] += float64(float64(x) * float64(x))
		bb[i&7] += float64(float64(b[i]) * float64(b[i]))
	}
	return 1 - max(-1, min(1, sum(&s)/float64(math.Sqrt(sum(&aa))*math.Sqrt(sum(&bb)))))
}

// ---- codes ---------------------------------------------------------------------

// annPoint is a vector as the graph sees it.
type annPoint struct {
	lo, hi        float32
	c8            []byte
	c16           []uint16
	sc, sum, norm float64 // the step, the sum of the codes, and the squared length, of the coded vector
}

// code codes a vector with 16 bits; narrow makes 8 of them.
func (p *annPlan) code(v []float32) annPoint {
	if p.def.Metric == "cosine" {
		top := 0.0
		for _, x := range v {
			top = max(top, math.Abs(float64(x)))
		}
		n := 0.0
		for _, x := range v {
			y := float64(x) / top
			n += float64(y * y)
		}
		n = math.Sqrt(n)
		u := make([]float32, len(v))
		for i, x := range v {
			u[i] = float32(float64(x) / top / n)
		}
		v = u
	}
	q := annPoint{lo: v[0], hi: v[0], c16: make([]uint16, len(v))}
	for _, x := range v {
		q.lo, q.hi = min(q.lo, x), max(q.hi, x)
	}
	q.lo, q.hi = q.lo+0, q.hi+0 // no -0
	if lo, wide := float64(q.lo), float64(q.hi)-float64(q.lo); wide > 0 {
		for i, x := range v {
			q.c16[i] = uint16(math.Floor(float64((float64(x)-lo)/wide*65535) + .5))
		}
	}
	q.seal()
	return q
}

func (q *annPoint) seal() {
	var sum, sq uint64
	steps := 65535.0
	if q.c8 != nil {
		steps = 255
		for _, c := range q.c8 {
			sum += uint64(c)
		}
		sq = uint64(annDot8(q.c8, q.c8))
	} else {
		for _, c := range q.c16 {
			sum += uint64(c)
		}
		sq = annDot16(q.c16, q.c16)
	}
	lo, dim := float64(q.lo), float64(len(q.c8)+len(q.c16))
	q.sc, q.sum = (float64(q.hi)-lo)/steps, float64(sum)
	q.norm = float64(dim*float64(lo*lo)) + float64(2*lo*float64(q.sc*q.sum)) + float64(float64(q.sc*q.sc)*float64(sq))
}

func (q annPoint) narrow() annPoint {
	c := make([]byte, len(q.c16))
	for i, x := range q.c16 {
		c[i] = byte((uint32(x) + 128) / 257)
	}
	q.c8, q.c16 = c, nil
	q.seal()
	return q
}

func (q *annPoint) same(o *annPoint) bool {
	return q.lo == o.lo && q.hi == o.hi && bytes.Equal(q.c8, o.c8) && slices.Equal(q.c16, o.c16)
}

func (q *annPoint) hash() uint64 {
	h := fnv.New64a()
	var b [8]byte
	binary.LittleEndian.PutUint32(b[:], math.Float32bits(q.lo))
	binary.LittleEndian.PutUint32(b[4:], math.Float32bits(q.hi))
	h.Write(b[:])
	h.Write(q.c8)
	for _, x := range q.c16 {
		h.Write([]byte{byte(x), byte(x >> 8)})
	}
	return h.Sum64()
}

func annDot8(a, b []byte) uint32 {
	var s0, s1, s2, s3 uint32
	b = b[:len(a)]
	for len(a) >= 8 && len(b) >= 8 {
		s0 += uint32(a[0])*uint32(b[0]) + uint32(a[4])*uint32(b[4])
		s1 += uint32(a[1])*uint32(b[1]) + uint32(a[5])*uint32(b[5])
		s2 += uint32(a[2])*uint32(b[2]) + uint32(a[6])*uint32(b[6])
		s3 += uint32(a[3])*uint32(b[3]) + uint32(a[7])*uint32(b[7])
		a, b = a[8:], b[8:]
	}
	for i := range a {
		s0 += uint32(a[i]) * uint32(b[i])
	}
	return s0 + s1 + s2 + s3
}

func annDot16(a, b []uint16) uint64 {
	var s0, s1, s2, s3 uint64
	b = b[:len(a)]
	for len(a) >= 4 && len(b) >= 4 {
		s0 += uint64(uint32(a[0]) * uint32(b[0]))
		s1 += uint64(uint32(a[1]) * uint32(b[1]))
		s2 += uint64(uint32(a[2]) * uint32(b[2]))
		s3 += uint64(uint32(a[3]) * uint32(b[3]))
		a, b = a[4:], b[4:]
	}
	for i := range a {
		s0 += uint64(uint32(a[i]) * uint32(b[i]))
	}
	return s0 + s1 + s2 + s3
}

// product is the inner product of two coded vectors.
func (q *annPoint) product(o *annPoint) float64 {
	var n float64
	dim := len(q.c8) + len(q.c16)
	if q.c8 != nil {
		n = float64(annDot8(q.c8, o.c8))
	} else {
		n = float64(annDot16(q.c16, o.c16))
	}
	qlo, olo := float64(q.lo), float64(o.lo)
	a := float64(qlo * (float64(float64(dim)*olo) + float64(o.sc*o.sum)))
	return a + float64(q.sc*(float64(olo*q.sum)+float64(o.sc*n)))
}

// ---- pages ---------------------------------------------------------------------

// annVerts is a page of vertices.
type annVerts struct {
	row  []byte // as the map has it: equal rows are equal pages
	keys []string
	pts  []annPoint
	size int64
}

func (v *annVerts) encode() []byte {
	b := binary.AppendUvarint(nil, uint64(len(v.keys)))
	for _, k := range v.keys {
		b = binary.AppendUvarint(b, uint64(len(k)))
	}
	for _, k := range v.keys {
		b = append(b, k...)
	}
	for i := range v.pts {
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(v.pts[i].lo))
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(v.pts[i].hi))
	}
	for i := range v.pts {
		b = append(b, v.pts[i].c8...)
		for _, x := range v.pts[i].c16 {
			b = append(b, byte(x), byte(x>>8))
		}
	}
	return b
}

// annVertsOf reads a page of n vertices.
func annVertsOf(b []byte, n, dim, bits int) (*annVerts, error) {
	bad := func(why string) (*annVerts, error) {
		return nil, fmt.Errorf("%w: a page of vertices: %s", errAnnCorrupt, why)
	}
	v := &annVerts{size: int64(len(b)) + int64(n)*120}
	r := ftReader{b: b}
	if int(r.uint(1<<20)) != n || r.bad {
		return bad("how many")
	}
	lens := make([]int, n)
	total := 0
	for i := range lens {
		lens[i] = int(r.uint(recMaxKey))
		total += lens[i]
	}
	keys := string(r.take(total))
	box := r.take(8 * n)
	code := r.take(n * dim * bits / 8)
	if r.bad || len(r.b) != 0 {
		return bad("length")
	}
	v.keys, v.pts = make([]string, n), make([]annPoint, n)
	for i := range n {
		if v.keys[i], keys = keys[:lens[i]], keys[lens[i]:]; lens[i] == 0 {
			return bad("a row without a key")
		}
		q := &v.pts[i]
		q.lo, q.hi = math.Float32frombits(binary.LittleEndian.Uint32(box[8*i:])), math.Float32frombits(binary.LittleEndian.Uint32(box[8*i+4:]))
		if x := float64(q.hi) - float64(q.lo); !(x >= 0) || x-x != 0 {
			return bad("a range")
		}
		if bits == 8 {
			q.c8 = code[i*dim : (i+1)*dim : (i+1)*dim]
		} else {
			q.c16 = make([]uint16, dim)
			for j := range q.c16 {
				q.c16[j] = binary.LittleEndian.Uint16(code[2*(i*dim+j):])
			}
		}
		q.seal()
	}
	return v, nil
}

// annLinks is a page of links; of a twin, links holds the vertex it hangs on.
type annLinks struct {
	row   []byte
	kind  []byte
	links [][]uint32
	twins map[int][]uint32
	size  int64
	own   bool // a build's own: it may change
}

func annPutList(b []byte, l []uint32) []byte {
	prev := uint32(0)
	for i, x := range l {
		if i > 0 {
			prev++
		}
		b = binary.AppendUvarint(b, uint64(x-prev))
		prev = x
	}
	return b
}

func (l *annLinks) encode(first uint32) []byte {
	var b []byte
	for i, k := range l.kind {
		n := len(l.links[i])
		if k == annTwin {
			n = 0
		}
		b = binary.AppendUvarint(b, uint64(4*n)+uint64(k))
		switch k {
		case annTwin:
			b = binary.AppendUvarint(b, uint64(l.links[i][0]))
		case annLinked, annTwinned:
			if n > 0 {
				b = binary.AppendVarint(b, int64(l.links[i][0])-int64(first)-int64(i))
			}
			for j := 1; j < n; j++ {
				b = binary.AppendUvarint(b, uint64(l.links[i][j]-l.links[i][j-1]-1))
			}
			if k == annTwinned {
				b = annPutList(binary.AppendUvarint(b, uint64(len(l.twins[i]))), l.twins[i])
			}
		}
	}
	return b
}

// annList reads n ascending numbers below limit.
func annList(r *ftReader, n int, limit uint64) []uint32 {
	out := make([]uint32, 0, min(n, 1<<16))
	at := uint64(0)
	for i := range n {
		x := at + r.uint(limit)
		if i > 0 {
			x++
		}
		if r.bad || x >= limit {
			r.bad = true
			return nil
		}
		out, at = append(out, uint32(x)), x
	}
	return out
}

// annLinksOf reads the links of count vertices from first on, of an index with n.
func annLinksOf(b []byte, first uint32, count, n, most int) (*annLinks, error) {
	l := &annLinks{kind: make([]byte, count), links: make([][]uint32, count)}
	bad := func(i int, why string) (*annLinks, error) {
		return nil, fmt.Errorf("%w: links of vertex %d: %s", errAnnCorrupt, int(first)+i, why)
	}
	r := ftReader{b: b}
	edges := 0
	for i := range count {
		head := r.uint(uint64(4*most + 3))
		k, deg := byte(head&3), int(head>>2)
		if l.kind[i] = k; r.bad || deg > most || (k == annFree || k == annTwin) && deg > 0 {
			return bad(i, "form")
		}
		self := uint64(first) + uint64(i)
		switch k {
		case annTwin:
			c := r.uint(uint64(n - 1))
			if r.bad || c == self {
				return bad(i, "twin")
			}
			l.links[i] = []uint32{uint32(c)}
		case annLinked, annTwinned:
			out := make([]uint32, deg)
			var at int64
			for j := range out {
				if j == 0 {
					z := r.uint(uint64(2*n + 1))
					at = int64(self) + (int64(z>>1) ^ -int64(z&1))
				} else {
					at += 1 + int64(r.uint(uint64(n)))
				}
				if r.bad || at < 0 || at >= int64(n) || at == int64(self) {
					return bad(i, "a link")
				}
				out[j] = uint32(at)
			}
			l.links[i] = out
			if k == annTwinned {
				m := int(r.uint(uint64(n)))
				t := annList(&r, m, uint64(n))
				if r.bad || m == 0 || slices.Contains(t, uint32(self)) {
					return bad(i, "twins")
				}
				if l.twins == nil {
					l.twins = map[int][]uint32{}
				}
				l.twins[i] = t
				edges += m
			}
		}
		edges += deg
	}
	if r.bad || len(r.b) != 0 {
		return bad(count, "length")
	}
	l.size = int64(len(b)) + int64(4*edges+26*count) + 100
	return l, nil
}

// ---- state ---------------------------------------------------------------------

// AnnState is the state of a generation of a vector index.
type AnnState struct {
	IndexBinding
	Complete bool    `json:"complete"`
	Rows     int64   `json:"rows"`     // that can be given: with a distance
	Vertices int     `json:"vertices"` // the dead too
	Linked   int     `json:"linked"`   // vertices before it are in the graph, those from it on are the tail
	Built    int     `json:"built"`    // vertices of the last build
	Dead     int     `json:"dead"`
	Entries  int     `json:"entries"`
	Bits     int     `json:"bits,omitempty"`
	PageV    int     `json:"page_vertices"`
	PageL    int     `json:"page_links"`
	Longest  float64 `json:"longest,omitempty"` // ip: the greatest squared length in the graph
}

func annNoteOf(hash [32]byte, st *AnnState) string {
	return fmt.Sprintf("%s%s def=%x source=%s@%d contents=%s", annNote, map[bool]string{true: "ready", false: "partial"}[st.Complete],
		hash[:8], st.Source, st.Gen, st.Contents)
}

// annNoteParse reads such a note, as idxNoteParse those of section 16zz7.
func annNoteParse(note string) (b IndexBinding, ready, ok bool) {
	rest, ok := strings.CutPrefix(note, annNote)
	if !ok {
		return b, false, false
	}
	return idxNoteParse(idxNote + rest)
}

// ---- the graph -----------------------------------------------------------------

// annGraph is one generation of an index as walks read it: its pages when they were needed. A build has one of its own, which it changes.
type annGraph struct {
	p       *annPlan
	s       *Store
	id      string
	commit  [32]byte
	view    ftView
	st      AnnState
	verts   []atomic.Pointer[annVerts]
	links   []atomic.Pointer[annLinks]
	dead    []uint64 // a bit for each vertex; nil: none
	entries []uint32 // ascending
	kept    atomic.Int64
	pool    sync.Pool
	private bool
}

func annPages(n, per int) int { return (n + per - 1) / per }

func (g *annGraph) isDead(v uint32) bool {
	return int(v>>6) < len(g.dead) && g.dead[v>>6]>>(v&63)&1 != 0
}

func (g *annGraph) most() int { return g.p.def.Degree * 3 / 2 }

func annPageKey(region string, page int) string {
	return string(binary.BigEndian.AppendUint32([]byte(region), uint32(page)))
}

// load reads a row of the index.
func (g *annGraph) load(key string, io *annIO) (row, val []byte, err error) {
	defer g.s.beginRead()()
	row, ok, err := g.view.get(key)
	if err == nil && !ok {
		err = fmt.Errorf("%w: page %x is not there", errAnnCorrupt, key)
	}
	if err != nil {
		return nil, nil, err
	}
	v, err := recDecode(row)
	if err == nil {
		val, err = g.s.recValue(&v)
	}
	io.pages++
	io.bytes += int64(len(val))
	return row, val, err
}

// annIO counts pages that were not in memory.
type annIO struct {
	pages int
	bytes int64
}

func (g *annGraph) keep(n int64) bool { return g.private || g.kept.Add(n) <= annCacheBytes }

func (g *annGraph) vertPage(i int, io *annIO) (*annVerts, error) {
	if v := g.verts[i].Load(); v != nil {
		return v, nil
	}
	key := annPageKey(annVertKey, i)
	if o := g.s.vols.ann.other(g); o != nil && i < len(o.verts) {
		if v := o.verts[i].Load(); v != nil {
			if row, ok, err := g.view.get(key); err == nil && ok && bytes.Equal(row, v.row) {
				g.kept.Add(v.size)
				g.verts[i].Store(v)
				return v, nil
			}
		}
	}
	row, val, err := g.load(key, io)
	if err != nil {
		return nil, err
	}
	v, err := annVertsOf(val, min(g.st.PageV, g.st.Vertices-i*g.st.PageV), g.p.def.Dim, g.st.Bits)
	if err != nil {
		return nil, err
	}
	if v.row = row; g.keep(v.size) {
		g.verts[i].Store(v)
	}
	return v, nil
}

func (g *annGraph) linkPage(i int, io *annIO) (*annLinks, error) {
	if l := g.links[i].Load(); l != nil {
		return l, nil
	}
	key := annPageKey(annLinkKey, i)
	if o := g.s.vols.ann.other(g); o != nil && i < len(o.links) && o.st.Linked == g.st.Linked {
		if l := o.links[i].Load(); l != nil {
			if row, ok, err := g.view.get(key); err == nil && ok && bytes.Equal(row, l.row) {
				g.kept.Add(l.size)
				g.links[i].Store(l)
				return l, nil
			}
		}
	}
	row, val, err := g.load(key, io)
	if err != nil {
		return nil, err
	}
	first := i * g.st.PageL
	l, err := annLinksOf(val, uint32(first), min(g.st.PageL, g.st.Linked-first), g.st.Linked, g.most())
	if err != nil {
		return nil, err
	}
	if l.row = row; g.keep(l.size) {
		g.links[i].Store(l)
	}
	return l, nil
}

func (g *annGraph) point(v uint32, io *annIO) (*annPoint, error) {
	p, err := g.vertPage(int(v)/g.st.PageV, io)
	if err != nil {
		return nil, err
	}
	return &p.pts[int(v)%g.st.PageV], nil
}

func (g *annGraph) key(v uint32, io *annIO) (string, error) {
	p, err := g.vertPage(int(v)/g.st.PageV, io)
	if err != nil {
		return "", err
	}
	return p.keys[int(v)%g.st.PageV], nil
}

// linksOf gives the kind, the links and the twins of a vertex in the graph.
func (g *annGraph) linksOf(v uint32, io *annIO) (kind byte, l, twins []uint32, err error) {
	p, err := g.linkPage(int(v)/g.st.PageL, io)
	if err != nil {
		return 0, nil, nil, err
	}
	i := int(v) % g.st.PageL
	return p.kind[i], p.links[i], p.twins[i], nil
}

// between is the squared distance of two vertices as the graph has them. Under ip every vertex has one more dimension that makes all
// equally long (the root of longest less its squared length), so that the nearest are those with the greatest product to a question
// that has 0 there, and the rule of the spread, which is about distances, holds.
func (g *annGraph) between(a, b *annPoint) float64 {
	d := a.norm + b.norm - 2*a.product(b)
	if g.p.def.Metric == "ip" {
		x := math.Sqrt(max(0, g.st.Longest-a.norm)) - math.Sqrt(max(0, g.st.Longest-b.norm))
		d += float64(x * x)
	}
	return d
}

// asked is what orders vertices for a question.
func (g *annGraph) asked(q, v *annPoint) float64 {
	d := -2 * q.product(v)
	if g.p.def.Metric != "ip" {
		d += q.norm + v.norm
	}
	return d
}

// ---- walks ---------------------------------------------------------------------

type annCand struct {
	v    uint32
	d    float64
	n    int32 // rows that it gives
	done bool  // its links were followed, or it is of the tail
}

func annCmp(a, b annCand) int { return cmp.Or(cmp.Compare(a.d, b.d), cmp.Compare(a.v, b.v)) }

// annWalk is the work space of a walk and what it found.
type annWalk struct {
	io       annIO
	seen     []uint32
	epoch    uint32
	beam     []annCand
	met      []annCand // followed
	fresh    []annCand
	ids      []uint32
	keys     []string
	ok       []bool
	rows     int // of beam
	compared int
	short    bool // it stopped at most
	low      int  // the first of beam that may not be followed yet
}

func (g *annGraph) walker() *annWalk {
	w, _ := g.pool.Get().(*annWalk)
	if w == nil || len(w.seen) < g.st.Vertices {
		w = &annWalk{seen: make([]uint32, g.st.Vertices)}
	}
	if w.epoch++; w.epoch == 0 {
		clear(w.seen)
		w.epoch = 1
	}
	w.beam, w.met, w.fresh, w.rows, w.low, w.compared, w.short, w.io = w.beam[:0], w.met[:0], w.fresh[:0], 0, 0, 0, false, annIO{}
	return w
}

// annMatch says for rows, by key, whether they may be given.
type annMatch func(keys []string, ok []bool) error

// judge leaves in w.ok which of w.ids may be given.
func (g *annGraph) judge(w *annWalk, match annMatch) error {
	w.ok, w.keys = w.ok[:0], w.keys[:0]
	for _, v := range w.ids {
		w.ok = append(w.ok, !g.isDead(v))
		if match != nil {
			k, err := g.key(v, &w.io)
			if err != nil {
				return err
			}
			w.keys = append(w.keys, k)
		}
	}
	if match == nil || len(w.ids) == 0 {
		return nil
	}
	ok := make([]bool, len(w.ids))
	if err := match(w.keys, ok); err != nil {
		return err
	}
	for i := range ok {
		w.ok[i] = w.ok[i] && ok[i]
	}
	return nil
}

// take puts the fresh candidates into the beam, which ends with the nearest ones that give at least want rows.
func (g *annGraph) take(w *annWalk, want int, match annMatch, plain bool) error {
	if w.rows >= want { // those that cannot come in are not judged
		last := w.beam[len(w.beam)-1]
		w.fresh = slices.DeleteFunc(w.fresh, func(c annCand) bool { return annCmp(c, last) >= 0 })
	}
	if !plain {
		w.ids = w.ids[:0]
		for _, c := range w.fresh {
			w.ids = append(w.ids, c.v)
		}
		if err := g.judge(w, match); err != nil {
			return err
		}
	}
	for i, c := range w.fresh {
		c.n = 1
		if !plain && !w.ok[i] {
			c.n = 0
		}
		if w.rows >= want && annCmp(c, w.beam[len(w.beam)-1]) >= 0 {
			continue
		}
		at, _ := slices.BinarySearchFunc(w.beam, c, annCmp)
		w.beam = slices.Insert(w.beam, at, c)
		w.low = min(w.low, at)
		w.rows += int(c.n)
		w.trim(want)
	}
	w.fresh = w.fresh[:0]
	return nil
}

func (w *annWalk) trim(want int) {
	for l := len(w.beam); l > 1 && w.rows-int(w.beam[l-1].n) >= want; l-- {
		w.rows -= int(w.beam[l-1].n)
		w.beam = w.beam[:l-1]
	}
}

// walk leaves in w.beam the nearest vertices it finds that give want rows. plain: every vertex counts, as for an insertion.
func (g *annGraph) walk(w *annWalk, q *annPoint, entries []uint32, want int, match annMatch, plain bool, dist func(a, b *annPoint) float64, most int) error {
	look := func(vs []uint32) error {
		for _, v := range vs {
			if w.seen[v] == w.epoch {
				continue
			}
			w.seen[v] = w.epoch
			x, err := g.point(v, &w.io)
			if err != nil {
				return err
			}
			w.fresh = append(w.fresh, annCand{v: v, d: dist(q, x)})
		}
		w.compared += len(w.fresh)
		return g.take(w, want, match, plain)
	}
	if err := look(entries); err != nil {
		return err
	}
	for i := 0; i < len(w.beam); {
		if w.beam[i].done {
			i++
			continue
		}
		if w.compared > most {
			w.short = true
			return nil
		}
		w.beam[i].done, w.low = true, i+1
		c := w.beam[i]
		w.met = append(w.met, c)
		_, links, twins, err := g.linksOf(c.v, &w.io)
		if err != nil {
			return err
		}
		if len(twins) > 0 && !plain {
			w.ids = append(w.ids[:0], twins...)
			if err := g.judge(w, match); err != nil {
				return err
			}
			n := int32(0)
			for _, ok := range w.ok {
				n += int32(b2i(ok))
			}
			w.beam[i].n += n
			w.rows += int(n)
			w.trim(want)
		}
		if err := look(links); err != nil {
			return err
		}
		i = w.low
	}
	return nil
}

// ---- construction --------------------------------------------------------------

// annPar calls fn for 0 to n-1 on all cores; it gives the error of the least i.
func annPar(n int, fn func(i int) error) error {
	workers := min(runtime.GOMAXPROCS(0), n)
	if workers <= 1 {
		for i := range n {
			if err := fn(i); err != nil {
				return err
			}
		}
		return nil
	}
	step := max(1, min(64, n/workers/4))
	var at atomic.Int64
	var wg sync.WaitGroup
	var mu sync.Mutex
	first, err := n, error(nil)
	for range workers {
		wg.Go(func() {
			for {
				i := int(at.Add(int64(step))) - step
				if i >= n {
					return
				}
				for j := i; j < min(n, i+step); j++ {
					if e := fn(j); e != nil {
						mu.Lock()
						if j < first {
							first, err = j, e
						}
						mu.Unlock()
						at.Store(int64(n))
						return
					}
				}
			}
		})
	}
	wg.Wait()
	return err
}

// annMix is splitmix64's finalizer: the order that stands for chance.
func annMix(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ x>>30) * 0xbf58476d1ce4e5b9
	x = (x ^ x>>27) * 0x94d049bb133111eb
	return x ^ x>>31
}

func annShuffle(l []uint32) {
	slices.SortFunc(l, func(a, b uint32) int {
		return cmp.Or(cmp.Compare(annMix(uint64(a)), annMix(uint64(b))), cmp.Compare(a, b))
	})
}

// annNew is a row to become a vertex.
type annNew struct {
	key string
	pt  annPoint
}

// annPlace orders the rows of a build, chooses its bits, and says which are entries, as numbers in that order.
func (g *annGraph) annPlace(rows []annNew) (entries []uint32, err error) {
	n := len(rows)
	if g.p.def.Metric == "ip" {
		for i := range rows {
			g.st.Longest = max(g.st.Longest, rows[i].pt.norm)
		}
	}
	k := int(math.Sqrt(float64(n)))
	ids := make([]uint32, n)
	for i := range ids {
		ids[i] = uint32(i)
	}
	annShuffle(ids)
	picked := slices.Clone(ids[:(k+1)/2])
	type near struct {
		d    float64
		e, i uint32
	}
	at := make([]near, n)
	closer := func(e uint32) {
		annPar(annPages(n, 1024), func(b int) error {
			for i := b * 1024; i < min(n, (b+1)*1024); i++ {
				if d := g.between(&rows[e].pt, &rows[i].pt); d < at[i].d {
					at[i].d, at[i].e = d, e
				}
			}
			return nil
		})
	}
	for i := range at {
		at[i] = near{math.Inf(1), 0, uint32(i)}
	}
	for _, e := range picked {
		closer(e)
	}
	for len(picked) < k {
		far := 0
		for i := range at {
			if at[i].d > at[far].d {
				far = i
			}
		}
		if slices.Contains(picked, uint32(far)) {
			break // all are as near as can be
		}
		picked = append(picked, uint32(far))
		closer(uint32(far))
	}
	// Entries follow each other from near to near, so that rows between two of them are not far apart either.
	for i := 1; i < len(picked); i++ {
		best, by := i, math.Inf(1)
		for j := i; j < len(picked); j++ {
			if d := g.between(&rows[picked[i-1]].pt, &rows[picked[j]].pt); d < by {
				best, by = j, d
			}
		}
		picked[i], picked[best] = picked[best], picked[i]
	}
	rank := map[uint32]uint32{}
	for i, e := range picked {
		rank[e] = uint32(i)
	}
	for i := range at {
		at[i].e = rank[at[i].e]
	}
	slices.SortFunc(at, func(a, b near) int {
		return cmp.Or(cmp.Compare(a.e, b.e), cmp.Compare(a.d, b.d), cmp.Compare(a.i, b.i))
	})
	out := make([]annNew, n)
	for i, x := range at {
		out[i] = rows[x.i]
		if _, ok := rank[x.i]; ok {
			entries = append(entries, uint32(i))
		}
	}
	copy(rows, out)
	if g.st.Bits = g.p.def.Bits; g.st.Bits == 0 {
		g.st.Bits = 8
		var share []float64
		for i := 1; i+1 < n; i += max(1, n/1000) {
			p := &rows[i].pt
			if p.same(&rows[i-1].pt) || p.same(&rows[i+1].pt) {
				continue
			}
			d := min(g.between(p, &rows[i-1].pt), g.between(p, &rows[i+1].pt))
			if step := float64(p.hi) - float64(p.lo); d > 0 {
				step /= 255
				share = append(share, float64(float64(len(p.c16))*float64(step*step)/6)/d)
			}
		}
		if slices.Sort(share); len(share) > 0 && share[len(share)/2] > annCoarse {
			g.st.Bits = 16
		}
	}
	return entries, nil
}

// add numbers new rows after the others.
func (g *annGraph) add(rows []annNew) error {
	if g.st.PageV == 0 {
		g.st.PageV, g.st.PageL = 1, annPageLinks
		for g.st.PageV < 256 && 2*g.st.PageV*(g.p.def.Dim*g.st.Bits/8+24) <= annPageBytes {
			g.st.PageV *= 2
		}
	}
	first := g.st.Vertices
	if g.st.Bits == 8 {
		annPar(len(rows), func(i int) error { rows[i].pt = rows[i].pt.narrow(); return nil })
	}
	total := first + len(rows)
	verts := make([]atomic.Pointer[annVerts], annPages(total, g.st.PageV))
	for i := range g.verts {
		verts[i].Store(g.verts[i].Load())
	}
	if first%g.st.PageV != 0 {
		v, err := g.vertPage(first/g.st.PageV, &annIO{})
		if err != nil {
			return err
		}
		verts[first/g.st.PageV].Store(&annVerts{keys: slices.Clone(v.keys), pts: slices.Clone(v.pts)})
	}
	for i := range rows {
		at := &verts[(first+i)/g.st.PageV]
		if at.Load() == nil {
			at.Store(&annVerts{})
		}
		v := at.Load()
		v.keys, v.pts = append(v.keys, rows[i].key), append(v.pts, rows[i].pt)
	}
	g.verts, g.st.Vertices = verts, total
	return nil
}

// ownLinks makes the page of a vertex one that may be changed.
func (g *annGraph) ownLinks(v uint32) (*annLinks, int, error) {
	i := int(v) / g.st.PageL
	l, err := g.linkPage(i, &annIO{})
	if err != nil {
		return nil, 0, err
	}
	if !l.own {
		c := &annLinks{own: true, kind: slices.Clone(l.kind), links: slices.Clone(l.links), twins: map[int][]uint32{}}
		for k, t := range l.twins {
			c.twins[k] = t
		}
		l = c
		g.links[i].Store(l)
	}
	return l, int(v) % g.st.PageL, nil
}

// choose is the rule of the spread over candidates, whose distances are those to the vertex.
func (g *annGraph) choose(self uint32, c []annCand) ([]uint32, error) {
	slices.SortFunc(c, annCmp)
	kept := make([]*annPoint, 0, g.p.def.Degree)
	out := make([]uint32, 0, g.p.def.Degree)
	spread := float64(g.p.def.Spread) / 100
next:
	for i, x := range c {
		if x.v == self || i > 0 && x.v == c[i-1].v {
			continue
		}
		p, err := g.point(x.v, &annIO{})
		if err != nil {
			return nil, err
		}
		for _, k := range kept {
			if float64(spread*g.between(p, k)) <= x.d {
				continue next
			}
		}
		if kept, out = append(kept, p), append(out, x.v); len(out) == g.p.def.Degree {
			break
		}
	}
	slices.Sort(out)
	return out, nil
}

// link puts the vertices from st.Linked on into the graph; entries says which of them become entries.
func (g *annGraph) link(entries []uint32) error {
	from, n := g.st.Linked, g.st.Vertices
	// Pages for the new ones.
	old := g.links
	g.links = make([]atomic.Pointer[annLinks], annPages(n, g.st.PageL))
	for i := range old {
		g.links[i].Store(old[i].Load())
	}
	if from%g.st.PageL != 0 { // read as it is, before it grows
		if _, _, err := g.ownLinks(uint32(from - 1)); err != nil {
			return err
		}
	}
	for v := from; v < n; v++ {
		at := &g.links[v/g.st.PageL]
		if at.Load() == nil {
			at.Store(&annLinks{own: true, twins: map[int][]uint32{}})
		}
		l := at.Load()
		l.kind, l.links = append(l.kind, annFree), append(l.links, nil)
	}
	for i := range old { // the others are read while the state still says how many there were
		if _, err := g.linkPage(i, &annIO{}); err != nil {
			return err
		}
	}
	in := from
	g.st.Linked = n

	// One of those with equal codes goes in; the others are its twins.
	var todo []uint32
	twins := map[uint32]uint32{}
	by := map[uint64]uint32{}
	for v := uint32(from); int(v) < n; v++ {
		if g.isDead(v) {
			continue
		}
		p, err := g.point(v, &annIO{})
		if err != nil {
			return err
		}
		h := p.hash()
		if f, ok := by[h]; ok {
			if q, err := g.point(f, &annIO{}); err != nil {
				return err
			} else if q.same(p) {
				twins[v] = f
				continue
			}
		} else {
			by[h] = v
		}
		todo = append(todo, v)
		if g.p.def.Metric == "ip" {
			g.st.Longest = max(g.st.Longest, p.norm)
		}
	}
	entry := map[uint32]bool{}
	var order []uint32
	for _, e := range entries {
		if _, twin := twins[e]; !twin && !g.isDead(e) {
			entry[e] = true
			order = append(order, e)
		}
	}
	annShuffle(order)
	rest := slices.DeleteFunc(todo, func(v uint32) bool { return entry[v] })
	annShuffle(rest)
	order = append(order, rest...)

	type edge struct{ to, from uint32 }
	hang := map[uint32][]uint32{}
	for len(order) > 0 {
		b := order[:min(len(order), max(1, min(in, int(annBatch*float64(in))+1, 1<<14)))]
		order = order[len(b):]
		chosen := make([][]uint32, len(b))
		twin := make([]uint32, len(b))
		err := annPar(len(b), func(i int) error {
			p, err := g.point(b[i], &annIO{})
			if err != nil {
				return err
			}
			w := g.walker()
			defer g.pool.Put(w)
			if err := g.walk(w, p, g.entries, g.p.def.Effort, nil, true, g.between, math.MaxInt); err != nil {
				return err
			}
			twin[i] = annNone
			for _, c := range w.beam[:min(4, len(w.beam))] {
				if q, err := g.point(c.v, &annIO{}); err != nil {
					return err
				} else if q.same(p) {
					twin[i] = c.v
					return nil
				}
			}
			chosen[i], err = g.choose(b[i], w.met)
			return err
		})
		if err != nil {
			return err
		}
		var back []edge
		for i, v := range b {
			if twin[i] != annNone {
				twins[v] = twin[i]
				continue
			}
			l, at, err := g.ownLinks(v)
			if err != nil {
				return err
			}
			l.kind[at], l.links[at] = annLinked, chosen[i]
			for _, x := range chosen[i] {
				back = append(back, edge{x, v})
			}
			if in++; entry[v] {
				at, _ := slices.BinarySearch(g.entries, v)
				g.entries = slices.Insert(g.entries, at, v)
			}
		}
		if len(g.entries) == 0 && in > from { // a tail whose rows all equal dead ones cannot be: entries are never taken away
			g.entries = []uint32{b[0]}
		}
		slices.SortFunc(back, func(x, y edge) int { return cmp.Or(cmp.Compare(x.to, y.to), cmp.Compare(x.from, y.from)) })
		var starts []int
		for i, e := range back {
			if i == 0 || e.to != back[i-1].to {
				starts = append(starts, i)
				if _, _, err := g.ownLinks(e.to); err != nil {
					return err
				}
			}
		}
		starts = append(starts, len(back))
		err = annPar(len(starts)-1, func(i int) error {
			to := back[starts[i]].to
			page, at, err := g.ownLinks(to)
			if err != nil {
				return err
			}
			l := slices.Clone(page.links[at])
			for _, e := range back[starts[i]:starts[i+1]] {
				if j, ok := slices.BinarySearch(l, e.from); !ok {
					l = slices.Insert(l, j, e.from)
				}
			}
			if len(l) > g.p.def.Degree*5/4 {
				p, err := g.point(to, &annIO{})
				if err != nil {
					return err
				}
				c := make([]annCand, len(l))
				for j, v := range l {
					q, err := g.point(v, &annIO{})
					if err != nil {
						return err
					}
					c[j] = annCand{v: v, d: g.between(p, q)}
				}
				if l, err = g.choose(to, c); err != nil {
					return err
				}
			}
			page.links[at] = l
			return nil
		})
		if err != nil {
			return err
		}
	}
	for v, c := range twins {
		if up, ok := twins[c]; ok { // the first of them is itself a twin of one that was there
			c = up
		}
		hang[c] = append(hang[c], v)
	}
	for c, l := range hang {
		page, at, err := g.ownLinks(c)
		if err != nil {
			return err
		}
		l = append(l, page.twins[at]...)
		slices.Sort(l)
		page.kind[at], page.twins[at] = annTwinned, l
		for _, v := range l {
			page, at, err := g.ownLinks(v)
			if err != nil {
				return err
			}
			page.kind[at], page.links[at] = annTwin, []uint32{c}
		}
	}
	return g.join()
}

// reach calls fn for the vertices that the entries lead to, and gives the others, except twins and those not in the graph.
func (g *annGraph) reach() (seen []uint64, lost []uint32, err error) {
	seen = make([]uint64, annPages(g.st.Linked, 64))
	if err := g.follow(seen, g.entries); err != nil {
		return nil, nil, err
	}
	for v := uint32(0); int(v) < g.st.Linked; v++ {
		if seen[v>>6]>>(v&63)&1 != 0 {
			continue
		}
		k, _, _, err := g.linksOf(v, &annIO{})
		if err != nil {
			return nil, nil, err
		}
		if k == annLinked || k == annTwinned {
			lost = append(lost, v)
		}
	}
	return seen, lost, nil
}

// follow marks what from leads to.
func (g *annGraph) follow(seen []uint64, from []uint32) error {
	todo := slices.Clone(from)
	for _, v := range todo {
		seen[v>>6] |= 1 << (v & 63)
	}
	for len(todo) > 0 {
		v := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		_, l, _, err := g.linksOf(v, &annIO{})
		if err != nil {
			return err
		}
		for _, x := range l {
			if seen[x>>6]>>(x&63)&1 == 0 {
				seen[x>>6] |= 1 << (x & 63)
				todo = append(todo, x)
			}
		}
	}
	return nil
}

// join leads to every vertex from the entries.
func (g *annGraph) join() error {
	seen, lost, err := g.reach()
	if err != nil {
		return err
	}
	for _, v := range lost {
		if seen[v>>6]>>(v&63)&1 != 0 {
			continue // by one that was joined
		}
		p, err := g.point(v, &annIO{})
		if err != nil {
			return err
		}
		w := g.walker()
		if err := g.walk(w, p, g.entries, g.p.def.Effort, nil, true, g.between, math.MaxInt); err != nil {
			return err
		}
		slices.SortFunc(w.met, annCmp)
		done := false
		for _, c := range w.met { // all of them are led to: the walk came from the entries
			page, at, err := g.ownLinks(c.v)
			if err != nil {
				return err
			}
			if l := page.links[at]; len(l) < g.most() {
				i, _ := slices.BinarySearch(l, v)
				page.links[at] = slices.Insert(slices.Clone(l), i, v)
				done = true
				break
			}
		}
		if g.pool.Put(w); !done {
			i, _ := slices.BinarySearch(g.entries, v)
			g.entries = slices.Insert(g.entries, i, v)
		}
		if err := g.follow(seen, []uint32{v}); err != nil {
			return err
		}
	}
	return nil
}

// ---- making and maintaining ----------------------------------------------------

// AnnRefreshOptions says what a refresh is to do.
type AnnRefreshOptions struct {
	Source  string // the collection that has the generation, when it is not the definition's source (a stage or fork of it)
	Gen     uint64 // the source generation (0: the head)
	Rebuild bool
}

// AnnResult says what making or refreshing an index did.
type AnnResult struct {
	ID        string       `json:"id"`
	Root      *RecordsRoot `json:"root"`
	State     AnnState     `json:"state"`
	How       string       `json:"how"`     // current, built, refreshed, rebuilt
	Compared  string       `json:"by"`      // what told the changes: difference, rows
	Changes   int64        `json:"changes"` // rows that differed, or that were read
	Added     int64        `json:"added"`   // vertices
	Gone      int64        `json:"gone"`
	Linked    int64        `json:"linked"` // that went into the graph
	Steps     int          `json:"steps"`
	NodesNew  int64        `json:"nodes_new"`
	NodeBytes int64        `json:"node_bytes"`
	Chunks    int64        `json:"chunks_new"`
	Bytes     int64        `json:"chunk_bytes"`
}

// annWriter gathers the rows of the next generation and commits them, in steps when they are many. batch: it is one batch that somebody else
// commits.
type annWriter struct {
	g     *annGraph
	over  *RecordsRoot
	at    uint64
	ops   []RecordOp
	size  int64
	batch *RecordBatch
	one   bool
	res   *AnnResult
}

func (w *annWriter) put(key string, val []byte) error {
	w.ops = append(w.ops, RecordOp{Op: "put", Key: key, Value: val})
	if w.size += int64(len(key) + len(val)); w.size < annStepBytes && len(w.ops) < annStepOps {
		return nil
	}
	return w.flush(false)
}

func (w *annWriter) del(key string) error {
	w.ops = append(w.ops, RecordOp{Op: "delete", Key: key})
	if len(w.ops) < annStepOps {
		return nil
	}
	return w.flush(false)
}

func (w *annWriter) flush(last bool) error {
	st := w.g.st
	st.Complete = last
	b, _ := json.Marshal(&st)
	w.ops = append(w.ops, RecordOp{Op: "put", Key: annKeyState, Value: b})
	rb := &RecordBatch{Ops: w.ops, Note: annNoteOf(w.g.p.hash, &st), Expect: w.at, index: true, over: w.over}
	w.ops, w.size, w.over = nil, 0, nil
	if w.one {
		if !last {
			return fmt.Errorf("%w: the change is more than one generation of the index takes: refresh it", errAnn)
		}
		w.batch = rb
		return nil
	}
	r, err := w.g.s.RecordsCommit(w.g.id, rb)
	if err != nil {
		return err
	}
	w.at = r.Root.Gen
	w.res.Steps++
	w.res.Root, w.res.State = r.Root, st
	w.res.NodesNew, w.res.NodeBytes = w.res.NodesNew+r.NodesNew, w.res.NodeBytes+r.NodeBytes
	w.res.Chunks, w.res.Bytes = w.res.Chunks+r.ChunksNew, w.res.Bytes+r.ChunkBytes
	fireTestHook(hookIndexStep)
	return nil
}

// AnnCreate makes a vector index of a generation of the definition's source, as a new collection.
func (s *Store) AnnCreate(def VectorIndexDef, o AnnRefreshOptions) (*AnnResult, error) {
	return s.annCreateAs(newUUIDv7(), def, o)
}

func (s *Store) annCreateAs(id string, def VectorIndexDef, o AnnRefreshOptions) (*AnnResult, error) {
	d := IndexDef{Source: def.Source, Format: def.Format, Schema: def.Schema, Fields: []IndexField{def.Field}}
	if err := s.idxTypedDef(&d, 0); err != nil { // a field of a typed collection by name
		return nil, err
	}
	def.Format, def.Schema, def.Field = d.Format, d.Schema, d.Fields[0]
	if err := def.check(); err != nil {
		return nil, err
	}
	p, err := def.plan()
	if err != nil {
		return nil, err
	}
	src, err := s.RecordsOpen(cmp.Or(o.Source, def.Source), o.Gen) // and it stays while the index is made
	if err != nil {
		return nil, err
	}
	defer src.Close()
	if idxDerived(src.root.Note) {
		return nil, fmt.Errorf("%w: the source is an index", errAnn)
	}
	if err := s.ownDerived("records", def.Source, "records", id); err != nil { // an owner's index is the owner's
		return nil, err
	}
	if _, err := s.recordsCreateAs(id, ""); err != nil {
		return nil, err
	}
	res := &AnnResult{ID: id, How: "built"}
	w := &annWriter{res: res, at: 1, g: &annGraph{p: p, s: s, id: id, st: AnnState{IndexBinding: p.binding(src.root)}}}
	d2, _ := json.Marshal(p.def) // from now on a refresh can finish what is interrupted
	if err = w.put(annKeyDef, d2); err == nil {
		err = w.flush(false)
	}
	if err != nil {
	} else if err = s.annBuild(w, p, id, src, nil); err == nil {
		err = s.annTidy(id)
	}
	if err != nil {
		return nil, errors.Join(err, s.RecordsDelete(id))
	}
	return res, nil
}

// annBuild makes an index from the rows alone.
func (s *Store) annBuild(w *annWriter, p *annPlan, id string, src *RecordsReader, report []byte) error {
	g := &annGraph{p: p, s: s, id: id, private: true}
	g.st = AnnState{IndexBinding: p.binding(src.root)}
	w.g, w.over = g, &RecordsRoot{}
	var rows []annNew
	each := int64(2*p.def.Dim + 200 + 8*p.def.Degree)
	err := p.each(src, func(key string, raw []byte) error {
		v, err := p.vector(src, key, raw)
		if err != nil || v == nil {
			return err
		}
		if len(key) >= recMaxKey {
			return fmt.Errorf("%w: row %q: a key of more than %d bytes", errAnn, key, recMaxKey-1)
		}
		if rows = append(rows, annNew{key, p.code(v)}); int64(len(rows))*each > annBuildBytes || len(rows) >= math.MaxInt32 {
			return fmt.Errorf("%w: more than %d rows of %d dimensions: building would take over %d bytes of memory", errAnn, len(rows)-1, p.def.Dim, annBuildBytes)
		}
		return nil
	})
	if err != nil {
		return err
	}
	w.res.Changes += int64(len(rows))
	w.res.Added = int64(len(rows))
	entries, err := g.annPlace(rows)
	if err != nil {
		return err
	}
	if err := g.add(rows); err != nil {
		return err
	}
	g.st.Built, g.st.Rows = len(rows), int64(len(rows))
	rows = nil
	if g.st.Vertices > annFlat {
		if err := g.link(entries); err != nil {
			return err
		}
		w.res.Linked = int64(g.st.Linked)
	}
	g.st.Entries = len(g.entries)
	def, _ := json.Marshal(p.def)
	if err := w.put(annKeyDef, def); err != nil {
		return err
	}
	if report != nil {
		if err := w.put(annKeyReport, report); err != nil {
			return err
		}
	}
	for i := range g.verts {
		v := g.verts[i].Load()
		for j, k := range v.keys {
			if err := w.put(annRowKey+k, binary.AppendUvarint(nil, uint64(i*g.st.PageV+j))); err != nil {
				return err
			}
		}
	}
	for i := range g.verts {
		if err := w.put(annPageKey(annVertKey, i), g.verts[i].Load().encode()); err != nil {
			return err
		}
	}
	if err := w.links(nil); err != nil {
		return err
	}
	return w.flush(true)
}

// links puts the pages of links that changed, and the entries if they did.
func (w *annWriter) links(entries []uint32) error {
	g := w.g
	for i := range g.links {
		if l := g.links[i].Load(); l != nil && l.own {
			if err := w.put(annPageKey(annLinkKey, i), l.encode(uint32(i*g.st.PageL))); err != nil {
				return err
			}
		}
	}
	if slices.Equal(entries, g.entries) {
		return nil
	}
	return w.put(annEntryKey, annPutList(nil, g.entries))
}

func (p *annPlan) part() string { return p.rows.part }

// each calls fn for the rows of a source generation that are records, in key order, as the map has them.
func (p *annPlan) each(src *RecordsReader, fn func(key string, raw []byte) error) error {
	defer src.s.beginRead()()
	it := src.view.iter(p.part())
	for it.next() {
		key, ok := strings.CutPrefix(it.key, p.part())
		if !ok {
			break
		}
		if err := fn(key, it.val); err != nil {
			return err
		}
	}
	return it.err()
}

// AnnRefresh brings a vector index to a generation of its source.
func (s *Store) AnnRefresh(id string, o AnnRefreshOptions) (*AnnResult, error) {
	head, err := s.RecordsOpen(id, 0)
	if err != nil {
		return nil, err
	}
	defer head.Close()
	p, _, err := annHead(head)
	if err != nil {
		return nil, err
	}
	src, err := s.RecordsOpen(cmp.Or(o.Source, p.def.Source), o.Gen)
	if err != nil {
		return nil, err
	}
	defer src.Close()
	res := &AnnResult{ID: id, Root: head.root, How: "current"}
	w := &annWriter{res: res, at: head.root.Gen}
	if err := s.annStep(w, head, src, o.Rebuild); err != nil {
		return nil, err
	}
	head.Close() // it may be one to delete
	return res, s.annTidy(id)
}

// annFollow is the batch that takes an index, head being its newest generation, to a generation of its source that may not have its name
// yet, as idxFollow in section 16zz7: for a transaction over both roots.
func (s *Store) annFollow(head, to *RecordsReader, source string) (*RecordBatch, error) {
	if p, _, err := annHead(head); err != nil {
		return nil, err
	} else if p.def.Source != source {
		return nil, fmt.Errorf("%w: %s is an index of %s", errAnn, head.root.ID, p.def.Source)
	}
	w := &annWriter{res: &AnnResult{}, at: head.root.Gen, one: true}
	if err := s.annStep(w, head, to, false); err != nil {
		return nil, err
	}
	if w.batch == nil { // the index is there already; a batch that changes nothing but says so
		g := &annGraph{s: s, id: head.root.ID}
		var err error
		if g.p, g.st, err = annHead(head); err != nil {
			return nil, err
		}
		w.g = g
		err = w.flush(true)
		return w.batch, err
	}
	return w.batch, nil
}

var errAnnDense = errors.New("vector index: too much changed")

func (s *Store) annStep(w *annWriter, head, src *RecordsReader, rebuild bool) error {
	p, st, err := annHead(head)
	if err != nil {
		return err
	}
	report, _, err := head.Get(annKeyReport)
	if err != nil {
		return err
	}
	w.res.State = st
	b := p.binding(src.root)
	if !rebuild && st.Complete {
		if b == st.IndexBinding {
			return nil
		}
		w.res.How = "refreshed"
		if err = s.annChange(w, p, head, src); err != errAnnDense {
			return err
		}
		w.ops, w.size, w.over = nil, 0, nil
	}
	if w.one && b.Records > int64(annFlat) { // not while the store's writers wait
		return fmt.Errorf("%w: the index has to be built again: refresh it", errAnnStale)
	}
	w.res.How, w.res.Compared, w.res.Changes, w.res.Gone = "rebuilt", "rows", 0, 0
	return s.annBuild(w, p, head.root.ID, src, report)
}

// annChange makes the next generation from what changed in the source.
func (s *Store) annChange(w *annWriter, p *annPlan, head, src *RecordsReader) error {
	r, err := s.annOpen(head)
	if err != nil {
		return err
	}
	was := r.g
	g := &annGraph{p: p, s: s, id: was.id, view: was.view, st: was.st, entries: was.entries, dead: slices.Clone(was.dead), private: true}
	g.verts, g.links = make([]atomic.Pointer[annVerts], len(was.verts)), make([]atomic.Pointer[annLinks], len(was.links))
	for i := range g.verts {
		g.verts[i].Store(was.verts[i].Load())
	}
	for i := range g.links {
		g.links[i].Store(was.links[i].Load())
	}
	g.commit = was.commit
	w.g = g
	old := g.st.IndexBinding
	g.st.IndexBinding = p.binding(src.root)
	if g.st.Contents == old.Contents && g.st.Records == old.Records { // the same rows under another name
		return w.flush(true)
	}
	limit := max(annFlat, int(g.st.Rows)/2)
	var rows []annNew
	var gone []uint32
	change := func(key string, v []float32, at uint32, had bool) error {
		w.res.Changes++
		var q annPoint
		if v != nil {
			if q = p.code(v); had {
				x, err := g.point(at, &annIO{})
				if err != nil {
					return err
				}
				y := q
				if g.st.Bits == 8 {
					y = q.narrow()
				}
				if x.same(&y) {
					return nil
				}
			}
			if len(key) >= recMaxKey {
				return fmt.Errorf("%w: row %q: a key of more than %d bytes", errAnn, key, recMaxKey-1)
			}
			rows = append(rows, annNew{key, q})
		}
		if had {
			gone = append(gone, at)
		}
		if len(rows)+len(gone) > limit {
			return errAnnDense
		}
		return nil
	}
	vertex := func(val []byte) (uint32, error) {
		v, n := binary.Uvarint(val)
		if n != len(val) || n == 0 || v >= uint64(g.st.Vertices) || g.isDead(uint32(v)) {
			return 0, fmt.Errorf("%w: the vertex of a row", errAnnCorrupt)
		}
		return uint32(v), nil
	}
	from, err := s.RecordsOpen(old.Source, old.Gen)
	if err == nil && p.binding(from.root) != old {
		from.Close()
		err = errNoSuchRecords
	}
	if err == nil {
		w.res.Compared = "difference"
		err = func() error {
			defer from.Close()
			defer s.beginRead()()
			d := s.idxDiffFrom(from.root.tree, src.root.tree, p.part())
			for {
				key, _, raw, ok := d.next()
				if ok {
					key, ok = strings.CutPrefix(key, p.part())
				}
				if !ok {
					return d.err
				}
				var v []float32
				if raw != nil {
					var err error
					if v, err = p.vector(src, key, raw); err != nil {
						return err
					}
				}
				val, had, err := head.Get(annRowKey + key)
				if err != nil {
					return err
				}
				var at uint32
				if had {
					if at, err = vertex(val); err != nil {
						return err
					}
				}
				if err := change(key, v, at, had); err != nil {
					return err
				}
			}
		}()
	} else if errors.Is(err, errNoSuchRecords) { // the rows against the codes, both in key order
		w.res.Compared = "rows"
		it := head.view.iter(annRowKey)
		have := it.next() && it.key < annVertKey
		pass := func(until string, all bool) error { // rows that the source has no more
			for have && (all || it.key[1:] < until) {
				rv, err := recDecode(it.val)
				if err != nil {
					return err
				}
				at, err := vertex(rv.inline)
				if err == nil {
					err = change(it.key[1:], nil, at, true)
				}
				if err != nil {
					return err
				}
				have = it.next() && it.key < annVertKey
			}
			return it.err()
		}
		err = p.each(src, func(key string, raw []byte) error {
			if err := pass(key, false); err != nil {
				return err
			}
			v, err := p.vector(src, key, raw)
			if err != nil {
				return err
			}
			var at uint32
			had := have && it.key[1:] == key
			if had {
				rv, err := recDecode(it.val)
				if err == nil {
					at, err = vertex(rv.inline)
				}
				if err != nil {
					return err
				}
				have = it.next() && it.key < annVertKey
			} else if v == nil {
				return nil
			}
			return change(key, v, at, had)
		})
		if err == nil {
			err = pass("", true)
		}
	}
	if err != nil {
		return err
	}
	first := g.st.Vertices
	for _, v := range gone {
		g.dead = append(g.dead, make([]uint64, max(0, int(v>>6)+1-len(g.dead)))...)
		g.dead[v>>6] |= 1 << (v & 63)
	}
	g.st.Dead += len(gone)
	g.st.Rows += int64(len(rows) - len(gone))
	w.res.Added, w.res.Gone = int64(len(rows)), int64(len(gone))
	total := first + len(rows)
	if total > annFlat && (g.st.Linked == 0 || g.st.Dead*annDeadShare > total || total > 2*max(g.st.Built, annFlat)) || first == 0 && total > 0 {
		return errAnnDense
	}
	// Rows by key: the last thing said of a key holds, so what goes goes first.
	put := map[string]bool{}
	for i := range rows {
		put[rows[i].key] = true
	}
	for _, v := range gone {
		k, err := g.key(v, &annIO{})
		if err != nil {
			return err
		}
		if !put[k] {
			if err := w.del(annRowKey + k); err != nil {
				return err
			}
		}
	}
	for i := range rows {
		if err := w.put(annRowKey+rows[i].key, binary.AppendUvarint(nil, uint64(first+i))); err != nil {
			return err
		}
	}
	if len(rows) > 0 {
		if err := g.add(rows); err != nil {
			return err
		}
		for i := first / g.st.PageV; i < len(g.verts); i++ {
			if err := w.put(annPageKey(annVertKey, i), g.verts[i].Load().encode()); err != nil {
				return err
			}
		}
	}
	slices.Sort(gone)
	for i, last := 0, -1; i < len(gone); i++ {
		if page := int(gone[i] >> 16); page != last {
			last = page
			if err := w.put(annPageKey(annDeadKey, page), g.deadPage(page)); err != nil {
				return err
			}
		}
	}
	if tail := g.st.Vertices - g.st.Linked; g.st.Linked > 0 && tail > annTail(g.st.Vertices) {
		had, entries := g.entries, g.newEntries()
		if entries.err != nil {
			return entries.err
		}
		if err := g.link(entries.l); err != nil {
			return err
		}
		w.res.Linked = int64(tail)
		if err := w.links(had); err != nil {
			return err
		}
	}
	g.st.Entries = len(g.entries)
	return w.flush(true)
}

func (g *annGraph) deadPage(page int) []byte {
	var l []uint32
	for v := page << 16; v < (page+1)<<16 && v>>6 < len(g.dead); v++ {
		if g.isDead(uint32(v)) {
			l = append(l, uint32(v-page<<16))
		}
	}
	return annPutList(nil, l)
}

// newEntries takes entries from a tail that goes into the graph, until there are as many as a build would take and at least one: each the row
// farthest from all entries, so that rows of a kind that was not there before are found.
func (g *annGraph) newEntries() (out struct {
	l   []uint32
	err error
}) {
	from, n := g.st.Linked, g.st.Vertices
	best := make([]float64, n-from)
	for i := range best {
		best[i] = math.Inf(1)
		if g.isDead(uint32(from + i)) {
			best[i] = -1
		}
	}
	nearer := func(e uint32) error {
		q, err := g.point(e, &annIO{})
		if err != nil {
			return err
		}
		return annPar(len(best), func(i int) error {
			p, err := g.point(uint32(from+i), &annIO{})
			if err == nil && best[i] > 0 {
				best[i] = min(best[i], g.between(p, q))
			}
			return err
		})
	}
	for _, e := range g.entries {
		if out.err = nearer(e); out.err != nil {
			return out
		}
	}
	for want := max(1, int(math.Sqrt(float64(n)))-len(g.entries)); len(out.l) < want; {
		far := 0
		for i := range best {
			if best[i] > best[far] {
				far = i
			}
		}
		if !(best[far] > 0) {
			break
		}
		out.l = append(out.l, uint32(from+far))
		if out.err = nearer(uint32(from + far)); out.err != nil {
			return out
		}
		best[far] = 0
	}
	return out
}

// AnnSetReport keeps a few bytes of the caller's in the index, such as what was measured of it; refreshes carry them on. nil takes them away.
func (s *Store) AnnSetReport(id string, report []byte) (*RecordsRoot, error) {
	if len(report) > annReportMax {
		return nil, fmt.Errorf("%w: a report has at most %d bytes", errAnn, annReportMax)
	}
	r, err := s.RecordsRootAt(id, 0)
	if err != nil {
		return nil, err
	}
	if _, _, ok := annNoteParse(r.Note); !ok {
		return nil, errNoAnn
	}
	op := RecordOp{Op: "put", Key: annKeyReport, Value: report}
	if report == nil {
		op.Op = "delete"
	}
	x, err := s.RecordsCommit(id, &RecordBatch{Ops: []RecordOp{op}, Note: r.Note, Expect: r.Gen, index: true})
	if err != nil {
		return nil, err
	}
	return x.Root, s.annTidy(id)
}

// annTidy deletes the generations of an index that nothing wants, as idxTidy: partial ones, and those whose contents a later one answers for.
func (s *Store) annTidy(id string) error {
	defer s.recLock(id)()
	gens, err := s.RecordsGenerations(id)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	var drop []uint64
	for i := len(gens) - 1; i >= 0; i-- {
		r, err := s.RecordsRootAt(id, gens[i])
		if err != nil {
			return err
		}
		b, ready, ok := annNoteParse(r.Note)
		if i < len(gens)-1 && (!ok || !ready || seen[b.Contents]) {
			drop = append(drop, gens[i])
		}
		seen[b.Contents] = seen[b.Contents] || ok && ready
	}
	slices.Reverse(drop)
	_, err = s.retainRoots(recordKind, id, drop)
	return err
}

// ---- opening -------------------------------------------------------------------

// AnnReader reads one generation of a vector index and holds it until Close.
type AnnReader struct {
	rd *RecordsReader
	g  *annGraph
}

// annHead reads the definition and the state of an index.
func annHead(rd *RecordsReader) (*annPlan, AnnState, error) {
	var st AnnState
	b, ready, ok := annNoteParse(rd.root.Note)
	if !ok {
		return nil, st, errNoAnn
	}
	corrupt := func(why string) (*annPlan, AnnState, error) {
		return nil, st, fmt.Errorf("%w: %s (%s)", errAnnCorrupt, why, volKey(rd.root.ID, rd.root.Gen))
	}
	var def VectorIndexDef
	for _, x := range []struct {
		key string
		to  any
	}{{annKeyDef, &def}, {annKeyState, &st}} {
		raw, ok, err := rd.Get(x.key)
		if err != nil {
			return nil, st, err
		}
		if !ok || volJSON(raw, x.to) != nil {
			return corrupt("its definition or state")
		}
	}
	p, err := def.plan()
	if err != nil {
		return nil, st, err
	}
	if annNoteOf(p.hash, &st) != rd.root.Note || ready != st.Complete || b.Gen != st.Gen || ready && (st.Vertices < 0 || st.Vertices > math.MaxInt32 || st.Linked < 0 || st.Linked > st.Vertices || st.Dead < 0 || st.Rows != int64(st.Vertices-st.Dead) ||
		st.Entries < 0 || st.Entries > st.Linked || (st.Linked > 0) != (st.Entries > 0) ||
		st.Vertices > 0 && (st.PageV < 1 || st.PageV > 1<<16 || st.PageL < 1 || st.PageL > 1<<16 || st.Bits != 8 && st.Bits != 16) || !(st.Longest >= 0)) {
		return corrupt("its note and state differ, or the state is none")
	}
	return p, st, nil
}

// AnnOpen opens generation gen (0: the head) of a vector index that is complete.
func (s *Store) AnnOpen(id string, gen uint64) (*AnnReader, error) {
	rd, err := s.RecordsOpen(id, gen)
	if err != nil {
		return nil, err
	}
	r, err := s.annOpen(rd)
	if err != nil {
		rd.Close()
		return nil, err
	}
	return r, nil
}

func (s *Store) annOpen(rd *RecordsReader) (*AnnReader, error) {
	if g := s.vols.ann.get(rd.root.commit); g != nil {
		return &AnnReader{rd, g}, nil
	}
	p, st, err := annHead(rd)
	if err != nil {
		return nil, err
	}
	if !st.Complete {
		return nil, fmt.Errorf("%w: %s is partial", errAnnStale, volKey(rd.root.ID, rd.root.Gen))
	}
	g := &annGraph{p: p, s: s, id: rd.root.ID, commit: rd.root.commit, view: rd.view, st: st}
	if st.Vertices > 0 {
		g.verts = make([]atomic.Pointer[annVerts], annPages(st.Vertices, st.PageV))
		g.links = make([]atomic.Pointer[annLinks], annPages(st.Linked, st.PageL))
	}
	corrupt := func(why string) error { return fmt.Errorf("%w: its %s", errAnnCorrupt, why) }
	if st.Linked > 0 {
		b, ok, err := rd.Get(annEntryKey)
		if err != nil {
			return nil, err
		}
		r := ftReader{b: b}
		if g.entries = annList(&r, st.Entries, uint64(st.Linked)); !ok || r.bad || len(r.b) > 0 {
			return nil, corrupt("entries")
		}
	}
	if st.Dead > 0 {
		g.dead = make([]uint64, annPages(st.Vertices, 64))
		n := 0
		it := rd.view.iter(annDeadKey)
		for it.next() && strings.HasPrefix(it.key, annDeadKey) {
			v, err := recDecode(it.val)
			if err != nil {
				return nil, err
			}
			b, err := s.recValue(&v)
			if err != nil {
				return nil, err
			}
			if len(it.key) != 5 {
				return nil, corrupt("dead")
			}
			page := uint64(binary.BigEndian.Uint32([]byte(it.key[1:])))
			at := uint64(0)
			for i := 0; len(b) > 0; i++ {
				x, k := binary.Uvarint(b)
				if k <= 0 || x > 1<<16 {
					return nil, corrupt("dead")
				}
				if at += x + uint64(b2i(i > 0)); at >= 1<<16 || page<<16+at >= uint64(st.Vertices) {
					return nil, corrupt("dead")
				}
				b = b[k:]
				w := page<<16 + at
				g.dead[w>>6] |= 1 << (w & 63)
				n++
			}
		}
		if err := it.err(); err != nil {
			return nil, err
		}
		if n != st.Dead {
			return nil, corrupt("dead")
		}
	}
	s.vols.ann.put(g)
	return &AnnReader{rd, g}, nil
}

func (r *AnnReader) Close() error        { return r.rd.Close() }
func (r *AnnReader) Root() *RecordsRoot  { return r.rd.root }
func (r *AnnReader) Def() VectorIndexDef { return r.g.p.def }
func (r *AnnReader) State() AnnState     { return r.g.st }

// Report is what AnnSetReport kept.
func (r *AnnReader) Report() ([]byte, error) {
	b, _, err := r.rd.Get(annKeyReport)
	return b, err
}

// Answers says whether the index answers for a source generation, as IndexReader.Answers.
func (r *AnnReader) Answers(src *RecordsRoot) string {
	b := r.g.p.binding(src)
	switch {
	case !r.g.st.Complete || b.Contents != r.g.st.Contents || b.Records != r.g.st.Records:
		return ""
	case b == r.g.st.IndexBinding:
		return "generation"
	}
	return "contents"
}

// AnnFor opens the newest generation of a vector index that answers for a source generation.
func (s *Store) AnnFor(id string, src *RecordsRoot) (*AnnReader, error) {
	gens, err := s.RecordsGenerations(id)
	if err != nil {
		return nil, err
	}
	want := hex.EncodeToString(src.tree.sum[:])
	any := false
	for _, gen := range slices.Backward(gens) {
		r, err := s.RecordsRootAt(id, gen)
		if errors.Is(err, errNoSuchRecords) {
			continue // deleted since
		}
		if err != nil {
			return nil, err
		}
		b, ready, ok := annNoteParse(r.Note)
		if any = any || ok; !ok || !ready || b.Contents != want {
			continue
		}
		x, err := s.AnnOpen(id, gen)
		if errors.Is(err, errNoSuchRecords) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if x.Answers(src) != "" {
			return x, nil
		}
		x.Close()
	}
	if !any {
		return nil, errNoAnn
	}
	return nil, fmt.Errorf("%w: %s, index %s", errAnnStale, volKey(src.ID, src.Gen), id)
}

// annSource is the collection that a vector index is defined on. One that is damaged is of none: who names it learns why.
func (s *Store) annSource(r *RecordsRoot) (string, error) {
	rd, err := s.RecordsOpen(r.ID, r.Gen)
	if errors.Is(err, errNoSuchRecords) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer rd.Close()
	p, _, err := annHead(rd)
	if errors.Is(err, errAnnCorrupt) || errors.Is(err, errAnn) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return p.def.Source, nil
}

// AnnList gives the collections that are vector indexes of a source ("": of any), by their heads.
func (s *Store) AnnList(source string) ([]*RecordsRoot, error) {
	var ids []string
	var err error
	if source == "" {
		ids, err = s.Records()
	} else {
		ids, err = s.annOf(source)
	}
	if err != nil {
		return nil, err
	}
	var out []*RecordsRoot
	for _, id := range ids {
		r, err := s.RecordsRootAt(id, 0)
		if errors.Is(err, errNoSuchRecords) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if _, _, ok := annNoteParse(r.Note); ok {
			out = append(out, r)
		}
	}
	return out, nil
}

// annCache keeps the graphs used last, with the pages that were read, up to annCacheBytes together; one graph never keeps more either.
type annCache struct {
	mu sync.Mutex
	l  []*annGraph // the one used last first
}

func (c *annCache) get(commit [32]byte) *annGraph {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, g := range c.l {
		if g.commit == commit {
			copy(c.l[1:i+1], c.l[:i])
			c.l[0] = g
			c.fit()
			return g
		}
	}
	return nil
}

func (c *annCache) put(g *annGraph) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.l = slices.Insert(c.l, 0, g)
	c.fit()
}

func (c *annCache) fit() {
	total := int64(0)
	for i, g := range c.l {
		if total += g.kept.Load(); i > 0 && (total > annCacheBytes || i >= 8) {
			clear(c.l[i:])
			c.l = c.l[:i]
			return
		}
	}
}

// other is another generation of the same index, whose pages may be the same.
func (c *annCache) other(g *annGraph) *annGraph {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, o := range c.l {
		if o != g && o.id == g.id && o.commit != g.commit && o.p.hash == g.p.hash && o.st.PageV == g.st.PageV && o.st.PageL == g.st.PageL && o.st.Bits == g.st.Bits {
			return o
		}
	}
	return nil
}

// ---- questions -----------------------------------------------------------------

// AnnQuery asks for the K rows nearest to Vector.
type AnnQuery struct {
	Vector []float32
	Value  []byte // of a field of section 16zz10: the question as such a value (nil: made of Vector)
	K      int
	Effort int      // rows that the walk keeps: more find more (0: annEffort)
	Read   int      // candidates read from the source (0: annRead)
	Match  annMatch // rows that may be given, by key (nil: all)
	Scan   bool     // compare every code instead of walking
}

// AnnHit is a row of an answer. Key is the row's key in the source: of a typed collection its tuple.
type AnnHit struct {
	Key      string
	Distance float64
}

// AnnAnswer is an answer. Complete: no row is missing; otherwise it is approximate, and only its distances are exact.
type AnnAnswer struct {
	Hits     []AnnHit
	Complete bool
	How      string // walk, codes, or scan (of the rows)
	Compared int    // codes, or rows of a scan
	Followed int    // vertices whose links were read
	Read     int    // rows
	Pages    int    // of the index that were not in memory
	Bytes    int64
}

func annEffort(k int) int       { return max(64, 2*k) }
func annRead(k, effort int) int { return min(effort, max(3*k, k+16)) }

// Candidates gives the rows that the index holds nearest, by the distances of their codes, at most n, and what it took.
func (r *AnnReader) Candidates(q *AnnQuery, n int) ([]annCand, *AnnAnswer, error) {
	g := r.g
	a := &AnnAnswer{How: "walk"}
	if err := annCheckQuery(g.p, q); err != nil {
		return nil, nil, err
	}
	if g.st.Vertices == 0 || annZero(g.p, q.Vector) {
		a.Complete = true
		return nil, a, nil
	}
	p := g.p.code(q.Vector)
	if g.st.Bits == 8 {
		p = p.narrow()
	}
	effort := max(cmp.Or(q.Effort, annEffort(q.K)), n)
	w := g.walker()
	defer g.pool.Put(w)
	all := func(from int) error { // codes from a vertex on, one by one
		for v := from; v < g.st.Vertices; {
			for ; v < g.st.Vertices && len(w.fresh) < 64; v++ {
				if x, err := g.point(uint32(v), &w.io); err != nil {
					return err
				} else if !g.isDead(uint32(v)) {
					w.fresh = append(w.fresh, annCand{v: uint32(v), d: g.asked(&p, x), done: true})
				}
			}
			w.compared += len(w.fresh)
			if err := g.take(w, effort, q.Match, false); err != nil {
				return err
			}
		}
		return nil
	}
	var err error
	scan := q.Scan || g.st.Linked == 0
	if !scan {
		if err = all(g.st.Linked); err == nil {
			err = g.walk(w, &p, g.entries, effort, q.Match, false, g.asked, g.st.Vertices/2)
		}
		a.Followed = len(w.met)
		if scan = w.short || w.rows < min(n, q.K); scan {
			g.rewind(w)
		}
	}
	if err == nil && scan {
		a.How = "codes"
		err = all(0)
	}
	if err != nil {
		return nil, nil, err
	}
	var out []annCand
	for _, c := range w.beam {
		if c.n == 0 {
			continue
		}
		w.ids = append(w.ids[:0], c.v)
		if a.How == "walk" && int(c.v) < g.st.Linked {
			_, _, twins, err := g.linksOf(c.v, &w.io)
			if err != nil {
				return nil, nil, err
			}
			w.ids = append(w.ids, twins...)
		}
		if len(w.ids) > 1 {
			if err := g.judge(w, q.Match); err != nil {
				return nil, nil, err
			}
		} else {
			w.ok = append(w.ok[:0], true)
		}
		for i, v := range w.ids {
			if w.ok[i] {
				out = append(out, annCand{v: v, d: c.d})
			}
		}
	}
	a.Complete = a.How == "codes" && len(out) < effort || g.st.Rows <= int64(len(out))
	if len(out) > n {
		out, a.Complete = out[:n], false
	}
	a.Compared, a.Pages, a.Bytes = w.compared, w.io.pages, w.io.bytes
	return out, a, nil
}

func (g *annGraph) rewind(w *annWalk) {
	if w.epoch++; w.epoch == 0 {
		clear(w.seen)
		w.epoch = 1
	}
	w.beam, w.fresh, w.rows, w.low, w.short = w.beam[:0], w.fresh[:0], 0, 0, false
}

func annZero(p *annPlan, v []float32) bool {
	return p.def.Metric == "cosine" && !slices.ContainsFunc(v, func(x float32) bool { return x != 0 })
}

func annCheckQuery(p *annPlan, q *AnnQuery) error {
	if len(q.Vector) != p.def.Dim {
		return fmt.Errorf("%w: the question has %d dimensions, the index %d", errAnn, len(q.Vector), p.def.Dim)
	}
	if q.K < 1 || q.K > recScanMax || q.Effort < 0 || q.Effort > recScanMax || q.Read < 0 {
		return fmt.Errorf("%w: k is 1 to %d, effort at most as much", errAnn, recScanMax)
	}
	for _, x := range q.Vector {
		if y := float64(x); y-y != 0 {
			return fmt.Errorf("%w: the question has a value that is not finite", errAnn)
		}
	}
	return nil
}

// Search answers a question for a source generation that the index answers for, which src reads. Candidates come from the graph, distances from the rows.
func (r *AnnReader) Search(ctx context.Context, src *RecordsReader, q AnnQuery) (*AnnAnswer, error) {
	if r.Answers(src.root) == "" {
		return nil, fmt.Errorf("%w: %s, index %s", errAnnStale, volKey(src.root.ID, src.root.Gen), volKey(r.rd.root.ID, r.rd.root.Gen))
	}
	n := max(q.K, cmp.Or(q.Read, annRead(q.K, cmp.Or(q.Effort, annEffort(q.K)))))
	c, a, err := r.Candidates(&q, n)
	if err != nil {
		return nil, err
	}
	g := r.g
	if g.p.def.Field.Type != "binary" {
		return a, r.measured(ctx, src, &q, c, a)
	}
	defer g.s.beginRead()()
	for i, x := range c {
		if i%64 == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var io annIO
		key, err := g.key(x.v, &io)
		if err != nil {
			return nil, err
		}
		raw, ok, err := src.view.get(g.p.part() + key)
		if err != nil {
			return nil, err
		}
		var v []float32
		if ok {
			if v, err = g.p.vector(src, key, raw); err != nil {
				return nil, err
			}
		}
		if v == nil {
			return nil, fmt.Errorf("%w: the source has no vector for row %q", errAnnCorrupt, key)
		}
		a.Hits = append(a.Hits, AnnHit{key, annDistance(g.p.def.Metric, q.Vector, v)})
	}
	a.Read = len(a.Hits)
	slices.SortFunc(a.Hits, annHitCmp)
	if len(a.Hits) > q.K {
		a.Hits = a.Hits[:q.K:q.K]
	}
	return a, nil
}

// measured fills an answer with the nearest candidates by their vectors, as section 16zz10 measures.
func (r *AnnReader) measured(ctx context.Context, src *RecordsReader, q *AnnQuery, c []annCand, a *AnnAnswer) error {
	t, f, val, err := r.g.p.question(src, q)
	if err != nil {
		return err
	}
	tuples := make([]string, len(c))
	for i, x := range c {
		var io annIO
		if tuples[i], err = r.g.key(x.v, &io); err != nil {
			return err
		}
	}
	slices.Sort(tuples)
	l, err := t.Exact(ctx, f.Name, VectorMetric(r.g.p.def.Metric), val, tuples)
	if err != nil {
		return err
	}
	if a.Read = len(tuples); len(l) != len(tuples) {
		return fmt.Errorf("%w: the source has no vector for %d of %d rows", errAnnCorrupt, len(tuples)-len(l), len(tuples))
	}
	for _, x := range l[:min(len(l), q.K)] {
		a.Hits = append(a.Hits, AnnHit{x.Tuple, x.Distance})
	}
	return nil
}

// question gives the typed reader of a source generation, the field there, and the question as a value of it.
func (p *annPlan) question(src *RecordsReader, q *AnnQuery) (t *TypedReader, f *TypedField, val []byte, err error) {
	if t, err = typedReaderOf(src); err != nil {
		return nil, nil, nil, err
	}
	at, ok := t.schema.byID(p.def.Field.ID)
	if !ok || t.schema.Fields[at].Type.String() != p.def.Field.Type {
		return nil, nil, nil, fmt.Errorf("%w: the source has no field %d of type %s any more", errAnn, p.def.Field.ID, p.def.Field.Type)
	}
	f = &t.schema.Fields[at]
	if val = q.Value; val == nil {
		v, err := VectorValue(f.Type, q.Vector)
		if err != nil {
			return nil, nil, nil, err
		}
		val = v.B
	}
	return t, f, val, nil
}

func annHitCmp(x, y AnnHit) int {
	return cmp.Or(cmp.Compare(x.Distance, y.Distance), strings.Compare(x.Key, y.Key))
}

// AnnScan is the exact answer: every row of the source generation is read. It needs the definition only, no index.
func (s *Store) AnnScan(ctx context.Context, def VectorIndexDef, src *RecordsReader, q AnnQuery) (*AnnAnswer, error) {
	p, err := def.plan()
	if err != nil {
		return nil, err
	}
	if err := annCheckQuery(p, &q); err != nil {
		return nil, err
	}
	a := &AnnAnswer{How: "scan", Complete: true}
	if annZero(p, q.Vector) {
		return a, nil
	}
	if def.Field.Type != "binary" && q.Match == nil {
		t, f, val, err := p.question(src, &q)
		if err != nil {
			return nil, err
		}
		l, st, err := t.Nearest(ctx, &VectorSearch{Field: f.Name, Metric: VectorMetric(def.Metric), Queries: [][]byte{val}, K: q.K})
		if err != nil {
			return nil, err
		}
		a.Compared, a.Read = int(src.root.Rows), int(st.Vectors)
		for _, x := range l[0] {
			a.Hits = append(a.Hits, AnnHit{x.Tuple, x.Distance})
		}
		return a, nil
	}
	err = p.each(src, func(key string, raw []byte) error {
		if a.Compared++; a.Compared%1024 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		if q.Match != nil {
			ok := [1]bool{}
			if err := q.Match([]string{key}, ok[:]); err != nil || !ok[0] {
				return err
			}
		}
		v, err := p.vector(src, key, raw)
		if err != nil || v == nil {
			return err
		}
		a.Read++
		h := AnnHit{key, annDistance(p.def.Metric, q.Vector, v)}
		if len(a.Hits) == q.K && annHitCmp(h, a.Hits[q.K-1]) >= 0 {
			return nil
		}
		at, _ := slices.BinarySearchFunc(a.Hits, h, annHitCmp)
		if a.Hits = slices.Insert(a.Hits, at, h); len(a.Hits) > q.K {
			a.Hits = a.Hits[:q.K]
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return a, nil
}

// AnnNearest answers by the index id if a generation of it answers for the source generation that src reads, or, when none does and scan is set,
// exactly by the rows; why says so. Without scan that is an error: a stale index never answers.
func (s *Store) AnnNearest(ctx context.Context, id string, src *RecordsReader, q AnnQuery, scan bool) (a *AnnAnswer, why string, err error) {
	r, err := s.AnnFor(id, src.root)
	if errors.Is(err, errAnnStale) && scan {
		why = err.Error()
		head, err := s.RecordsOpen(id, 0)
		if err != nil {
			return nil, "", err
		}
		defer head.Close()
		p, _, err := annHead(head)
		if err != nil {
			return nil, "", err
		}
		a, err = s.AnnScan(ctx, p.def, src, q)
		return a, why, err
	}
	if err != nil {
		return nil, "", err
	}
	defer r.Close()
	a, err = r.Search(ctx, src, q)
	return a, "", err
}

// ---- what other walks need -----------------------------------------------------

// Nodes is how many vertices there are, the dead and the tail too.
func (r *AnnReader) Nodes() int { return r.g.st.Vertices }

// Entries are where walks begin: the entries of the graph and the whole tail, which no link leads to.
func (r *AnnReader) Entries() []uint32 {
	l := slices.Clone(r.g.entries)
	for v := r.g.st.Linked; v < r.g.st.Vertices; v++ {
		l = append(l, uint32(v))
	}
	return l
}

// Links calls each with the vertices that lie next to a vertex: of one with twins those too, of a twin the one it hangs on.
func (r *AnnReader) Links(vs []uint32, each func(v uint32, links []uint32)) error {
	for _, v := range vs {
		if int(v) >= r.g.st.Vertices {
			return fmt.Errorf("%w: no vertex %d", errAnn, v)
		}
		if int(v) >= r.g.st.Linked {
			each(v, nil)
			continue
		}
		_, l, twins, err := r.g.linksOf(v, &annIO{})
		if err != nil {
			return err
		}
		if len(twins) > 0 {
			l = slices.Concat(l, twins)
		}
		each(v, l)
	}
	return nil
}

// Tuples gives the keys of vertices; live says which are rows of the source generation.
func (r *AnnReader) Tuples(vs []uint32) (keys []string, live []bool, err error) {
	for _, v := range vs {
		if int(v) >= r.g.st.Vertices {
			return nil, nil, fmt.Errorf("%w: no vertex %d", errAnn, v)
		}
		k, err := r.g.key(v, &annIO{})
		if err != nil {
			return nil, nil, err
		}
		keys, live = append(keys, k), append(live, !r.g.isDead(v))
	}
	return keys, live, nil
}

// Node is the vertex of a row, if it has one.
func (r *AnnReader) Node(key string) (uint32, bool, error) {
	if len(key) == 0 || len(key) >= recMaxKey {
		return 0, false, nil
	}
	b, ok, err := r.rd.Get(annRowKey + key)
	if err != nil || !ok {
		return 0, false, err
	}
	v, n := binary.Uvarint(b)
	if n != len(b) || n == 0 || v >= uint64(r.g.st.Vertices) || r.g.isDead(uint32(v)) {
		return 0, false, fmt.Errorf("%w: the vertex of row %q", errAnnCorrupt, key)
	}
	return uint32(v), true, nil
}

// Measure gives a function that estimates the distances of vertices to a question, by codes: in the units of annDistance, but not exact.
func (r *AnnReader) Measure(v []float32) (func(vs []uint32, out []float64) error, error) {
	g := r.g
	if err := annCheckQuery(g.p, &AnnQuery{Vector: v, K: 1}); err != nil {
		return nil, err
	}
	if annZero(g.p, v) {
		return nil, fmt.Errorf("%w: nothing has a cosine to zeros", errAnn)
	}
	q := g.p.code(v)
	if g.st.Bits == 8 {
		q = q.narrow()
	}
	return func(vs []uint32, out []float64) error {
		for i, v := range vs {
			if int(v) >= g.st.Vertices {
				return fmt.Errorf("%w: no vertex %d", errAnn, v)
			}
			p, err := g.point(v, &annIO{})
			if err != nil {
				return err
			}
			switch d := g.asked(&q, p); g.p.def.Metric {
			case "l2sq":
				out[i] = max(0, d)
			default: // cosine: half the squared distance of points of length 1; ip: -2 products
				out[i] = d / 2
			}
		}
		return nil
	}, nil
}

// ---- checking ------------------------------------------------------------------

// AnnCheck is what a check of an index found.
type AnnCheck struct {
	Generation uint64   `json:"generation"`
	Source     uint64   `json:"source_generation"`
	State      AnnState `json:"state"`
	Links      int64    `json:"links"`
	Most       int      `json:"most_links"`
	Twins      int64    `json:"twins"`
	Compared   int64    `json:"rows_compared"` // with the source
	Problems   []string `json:"problems,omitempty"`
}

// AnnVerify checks a generation of an index (0: the head) whole: every page; that rows and vertices name each other; that links are
// bounded, lead to vertices that are in the graph, and lead to all of them from the entries; and, if the source generation is still
// there, that it holds exactly the rows of the source with the codes of their vectors.
func (s *Store) AnnVerify(id string, gen uint64) (*AnnCheck, error) {
	r, err := s.AnnOpen(id, gen)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	g := &annGraph{p: r.g.p, s: s, id: id, view: r.g.view, st: r.g.st, entries: r.g.entries, dead: r.g.dead, private: true, commit: r.g.commit}
	g.verts, g.links = make([]atomic.Pointer[annVerts], len(r.g.verts)), make([]atomic.Pointer[annLinks], len(r.g.links)) // from the store, not from memory
	c := &AnnCheck{Generation: r.rd.root.Gen, Source: g.st.Gen, State: g.st}
	bad := func(f string, a ...any) {
		if len(c.Problems) < 100 {
			c.Problems = append(c.Problems, fmt.Sprintf(f, a...))
		}
	}
	io := &annIO{}
	for v := uint32(0); int(v) < g.st.Vertices; v++ {
		if k, err := g.key(v, io); err != nil {
			bad("%v", err)
			return c, nil
		} else if at, ok, err := r.Node(k); !g.isDead(v) && (err != nil || !ok || at != v) {
			bad("vertex %d: row %q does not name it", v, k)
		}
	}
	rows := int64(0)
	it := r.rd.view.iter(annRowKey)
	for it.next() && it.key < annVertKey {
		rows++
		if _, _, err := r.Node(it.key[1:]); err != nil {
			bad("%v", err)
		}
	}
	if err := it.err(); err != nil {
		return nil, err
	}
	if rows != g.st.Rows {
		bad("%d rows, the state says %d", rows, g.st.Rows)
	}
	for v := uint32(0); int(v) < g.st.Linked; v++ {
		k, l, twins, err := g.linksOf(v, io)
		if err != nil {
			bad("%v", err)
			return c, nil
		}
		in := func(x uint32, kinds ...byte) bool {
			k, _, _, err := g.linksOf(x, io)
			return err == nil && slices.Contains(kinds, k)
		}
		switch k {
		case annFree:
			if !g.isDead(v) {
				bad("vertex %d is not in the graph", v)
			}
			continue
		case annTwin:
			if _, _, t, err := g.linksOf(l[0], io); err != nil || !slices.Contains(t, v) {
				bad("vertex %d: %d does not have it as a twin", v, l[0])
			}
			continue
		}
		c.Links += int64(len(l))
		c.Most = max(c.Most, len(l))
		c.Twins += int64(len(twins))
		for _, x := range l {
			if !in(x, annLinked, annTwinned) {
				bad("vertex %d links to %d, which is not in the graph", v, x)
			}
		}
		for _, x := range twins {
			if !in(x, annTwin) {
				bad("vertex %d has the twin %d, which is none", v, x)
			}
		}
	}
	for _, e := range g.entries {
		if k, _, _, err := g.linksOf(e, io); err != nil || k != annLinked && k != annTwinned {
			bad("entry %d is not in the graph", e)
		}
	}
	if len(c.Problems) == 0 && g.st.Linked > 0 {
		_, lost, err := g.reach()
		if err != nil {
			return nil, err
		}
		if len(lost) > 0 {
			bad("no way leads to %d vertices, such as %d", len(lost), lost[0])
		}
	}
	src, err := s.RecordsOpen(g.st.Source, g.st.Gen)
	if errors.Is(err, errNoSuchRecords) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	defer src.Close()
	if r.Answers(src.root) != "generation" {
		return c, nil
	}
	n := int64(0)
	err = g.p.each(src, func(key string, raw []byte) error {
		c.Compared++
		v, err := g.p.vector(src, key, raw)
		if err != nil {
			bad("%v", err)
			return nil
		}
		at, ok, err := r.Node(key)
		if err != nil || ok != (v != nil) {
			bad("row %q: in the index %v, with a distance %v", key, ok, v != nil)
			return nil
		}
		if ok {
			n++
			q := g.p.code(v)
			if g.st.Bits == 8 {
				q = q.narrow()
			}
			if p, err := g.point(at, io); err != nil || !p.same(&q) {
				bad("row %q: its code is another vector's", key)
			}
		}
		return nil
	})
	if err == nil && n != g.st.Rows {
		bad("%d rows of the source are in the index, which has %d", n, g.st.Rows)
	}
	return c, err
}
