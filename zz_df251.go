package main

// =============================================================================
// 16zz13. Vector collections: bulk load, export, lifecycle of indexes, and queries over rows and vectors (`zeros3 vectors`, DF251)
//
// A vector collection is a typed collection (section 16zz6) with a field of vectors (section 16zz10): metadata and vector of a row are one row
// under one root. This section is what an application does with it as a whole.
//
// Load. A file of rows (CSV or JSON lines) and a file of vectors (.npy, one line of the matrix per row) become one generation, whatever
// their size: nobody sees half of a load. What comes in goes, part by part, to a stage: a fork of the collection at the generation that the load is
// for, or, for a load that replaces everything, one with its schema and no rows. Every part is one generation of the stage, whose note says what
// the load is and how many rows it has, so a load that stopped goes on after the last part that is durable, and a part that is sent
// twice counts once. The last step is a transaction (section 16zx): the stage's content becomes the collection's next generation,
// if the head is still the one that the load began on. If it moved on, a load that adds to it is merged by key (section 16zz8), where a row
// that both changed is a conflict and nothing happens; one that replaces everything, or that named its head, is refused.
//
// A replaced collection shares with the one before it whatever is equal: the map's form depends on its rows alone.
//
// Export gives the same two files back: rows as JSON lines in key order, without the vectors, and a .npy matrix with the bits of the
// vectors. A row without a vector has a line of NaN there, and such a line is read as no vector; any other NaN or infinity is refused. So
// a collection's rows, schema and the two files say the same, for numpy, Faiss and the like, and back.
// =============================================================================

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const (
	vlNote         = "zeros3.load/1 "
	vlPartMagic    = "ZVP1"
	vlPartHead     = 128 << 20 // bytes of a part's rows
	vlMaxDim       = 1 << 16
	hookVectorPart = "vectors-part" // a part of a load is durable
)

var (
	errVectors       = errors.New("vectors: invalid argument")
	errVectorsNoLoad = errors.New("vectors: there is no such load")
)

func vlErr(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{errVectors}, a...)...)
}

// VectorLoad says what a load is, and how far it is. It is the note of its stage, after vlNote.
type VectorLoad struct {
	To         string `json:"to"`                // the collection
	Base       uint64 `json:"base"`              // the generation that the load is for
	Commitment string `json:"commitment"`        // of it
	Replace    bool   `json:"replace,omitempty"` // the rows of the load are all there will be
	Fixed      bool   `json:"fixed,omitempty"`   // only on that generation: no merge
	Op         string `json:"op"`                // put, insert or update
	Field      string `json:"field,omitempty"`   // the field of the vectors; none: rows alone
	Dim        int    `json:"dim,omitempty"`
	Source     string `json:"source"` // what the client calls its input, a digest of it: the same load goes on
	Rows       int64  `json:"rows"`
	Inserted   int64  `json:"inserted"`
	Updated    int64  `json:"updated"`
	Unchanged  int64  `json:"unchanged"`
}

// VectorLoading is a load that is under way: its stage and where that is.
type VectorLoading struct {
	Stage      string `json:"stage"`
	Generation uint64 `json:"generation"`
	VectorLoad
}

func (l *VectorLoad) check() error {
	switch {
	case l.Op != "put" && l.Op != "insert" && l.Op != "update":
		return vlErr("op is put, insert or update")
	case l.Replace && l.Op == "update":
		return vlErr("a load that replaces everything has whole rows")
	case l.Dim < 0 || l.Dim > vlMaxDim || (l.Field == "") != (l.Dim == 0):
		return vlErr("a field of vectors and a dimension from 1 to %d, or neither", vlMaxDim)
	case l.Source == "" || len(l.Source) > 128:
		return vlErr("source is a name of 1 to 128 bytes")
	}
	return nil
}

func (l *VectorLoad) note() (string, error) {
	b, err := json.Marshal(l)
	if err == nil && len(vlNote)+len(b) > recMaxNote {
		err = vlErr("the name of the field is too long for a load")
	}
	return vlNote + string(b), err
}

func vlOf(r *RecordsRoot) (l VectorLoad, ok bool) {
	raw, ok := strings.CutPrefix(r.Note, vlNote)
	return l, ok && json.Unmarshal([]byte(raw), &l) == nil
}

// VectorLoads lists the loads under way, of one collection or ("") of all.
func (s *Store) VectorLoads(to string) ([]VectorLoading, error) {
	ids, err := s.Records()
	if err != nil {
		return nil, err
	}
	out := []VectorLoading{}
	for _, id := range ids {
		r, err := s.RecordsRootAt(id, 0)
		if errors.Is(err, errNoSuchRecords) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if l, ok := vlOf(r); ok && (to == "" || l.To == to) {
			out = append(out, VectorLoading{id, r.Gen, l})
		}
	}
	return out, nil
}

// VectorLoadBegin starts a load, or finds the one with the same description and source that is under way. Base 0 is the head.
func (s *Store) VectorLoadBegin(l VectorLoad) (*VectorLoading, error) {
	if s.sharedOpen {
		return nil, errors.New("records: the store is open read-only")
	}
	if err := l.check(); err != nil {
		return nil, err
	}
	t, err := s.TypedOpen(l.To, l.Base)
	if err != nil {
		return nil, err
	}
	defer t.Close()
	head := t.rd.root
	if _, is := vlOf(head); is {
		return nil, vlErr("%s is the stage of a load", l.To)
	}
	if l.Field != "" {
		if _, err := vlField(t.schema, l.Field, l.Dim); err != nil {
			return nil, err
		}
	}
	under, err := s.VectorLoads(l.To)
	if err != nil {
		return nil, err
	}
	l.Rows, l.Inserted, l.Updated, l.Unchanged = 0, 0, 0, 0
	for i := range under {
		u := under[i].VectorLoad
		u.Rows, u.Inserted, u.Updated, u.Unchanged = 0, 0, 0, 0
		base, commit := u.Base, u.Commitment
		if u.Base, u.Commitment = l.Base, l.Commitment; u != l || l.Base != 0 && l.Base != base {
			continue
		}
		if base == head.Gen && commit == hex.EncodeToString(head.commit[:]) || !l.Replace && !l.Fixed {
			return &under[i], nil
		}
	}
	l.Base, l.Commitment = head.Gen, hex.EncodeToString(head.commit[:])
	note, err := l.note()
	if err != nil {
		return nil, err
	}
	id := newUUIDv7()
	if err := s.ownDerived("records", l.To, "records", id); err != nil {
		return nil, err
	}
	r, err := s.recordsForkAs(id, l.To, head.Gen, note)
	if err != nil {
		return nil, err
	}
	if l.Replace && head.Rows > 0 {
		// The schemas alone, as they are there. A crash before this leaves a stage of no rows loaded whose content is the base's: see VectorLoadPart.
		if r, err = s.vlEmpty(t, id, note); err != nil {
			return nil, err
		}
	}
	return &VectorLoading{id, r.Gen, l}, nil
}

// vlEmpty makes the next generation of a stage one with the schemas of t and no rows.
func (s *Store) vlEmpty(t *TypedReader, stage, note string) (*RecordsRoot, error) {
	b := &RecordBatch{Note: note, over: &RecordsRoot{}}
	for n := uint32(1); n <= t.schema.Number; n++ {
		raw, ok, err := t.record(typedSchemaKey(n))
		if err != nil || !ok {
			return nil, cmp.Or(err, fmt.Errorf("%w: schema %d", errRecordsNode, n))
		}
		b.Ops = append(b.Ops, RecordOp{Op: "put", Key: typedSchemaKey(n), Value: raw})
	}
	defer s.recLock(stage)()
	defer s.beginOp()()
	rd, err := s.RecordsOpen(stage, 0)
	if err != nil {
		return nil, err
	}
	defer rd.Close()
	res, err := s.recApply(rd, b, &recTyped{t.schema.Number, t.schema.hash, 0})
	if err != nil {
		return nil, err
	}
	return res.Root, nil
}

// VectorPart is some rows of a load with their vectors.
type VectorPart struct {
	At      int64             `json:"at"`             // rows of the load before these
	Rows    []json.RawMessage `json:"rows,omitempty"` // objects: fields by name, without the vectors'
	Count   int               `json:"count,omitempty"`
	Dim     int               `json:"dim,omitempty"`
	Vectors []byte            `json:"-"` // Count times Dim float32, little-endian; a vector of NaN alone: the row has none

	// of an export
	Generation uint64 `json:"generation,omitempty"`
	Commitment string `json:"commitment,omitempty"`
	Next       string `json:"next,omitempty"`
}

// encode writes magic | u32 bytes of the JSON | the JSON | the vectors.
func (p *VectorPart) encode() ([]byte, error) {
	p.Count = len(p.Rows)
	h, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	b := make([]byte, 0, 8+len(h)+len(p.Vectors))
	b = binary.LittleEndian.AppendUint32(append(b, vlPartMagic...), uint32(len(h)))
	return append(append(b, h...), p.Vectors...), nil
}

func parseVectorPart(b []byte) (*VectorPart, error) {
	if len(b) < 8 || string(b[:4]) != vlPartMagic {
		return nil, vlErr("not a part of a load")
	}
	n := binary.LittleEndian.Uint32(b[4:])
	if n > vlPartHead || int64(n) > int64(len(b)-8) {
		return nil, vlErr("a part of a load ends too early")
	}
	p := &VectorPart{}
	if err := exactJSON(b[8:8+n], p); err != nil {
		return nil, err
	}
	p.Vectors = b[8+n:]
	if p.Count != len(p.Rows) || p.Dim < 0 || p.Dim > vlMaxDim || int64(len(p.Vectors)) != int64(p.Count)*int64(p.Dim)*4 {
		return nil, vlErr("a part of %d rows and dimension %d with %d rows and %d bytes of vectors", p.Count, p.Dim, len(p.Rows), len(p.Vectors))
	}
	return p, nil
}

// VectorLoadPart adds rows to a load. A part that is there already changes nothing; one that leaves a gap is refused.
func (s *Store) VectorLoadPart(stage string, p *VectorPart) (*VectorLoading, error) {
	if s.sharedOpen {
		return nil, errors.New("records: the store is open read-only")
	}
	t, l, err := s.vlOpen(stage)
	if err != nil {
		return nil, err
	}
	defer t.Close()
	head := t.rd.root
	n := int64(len(p.Rows))
	if p.At+n == l.Rows && p.At >= 0 && n > 0 {
		return &VectorLoading{stage, head.Gen, l}, nil
	}
	if p.At != l.Rows || n == 0 || p.Dim != l.Dim {
		return nil, vlErr("the load has %d rows of dimension %d; the part has %d at %d of dimension %d", l.Rows, l.Dim, n, p.At, p.Dim)
	}
	if l.Replace && l.Rows == 0 && head.Rows > 0 {
		note, _ := l.note()
		if _, err = s.vlEmpty(t, stage, note); err != nil {
			return nil, err
		}
		t.Close()
		if t, l, err = s.vlOpen(stage); err != nil {
			return nil, err
		}
		head = t.rd.root
	}
	at := 0
	if l.Dim > 0 {
		if at, err = vlField(t.schema, l.Field, l.Dim); err != nil {
			return nil, err
		}
	}
	b := &TypedBatch{Expect: head.Gen, Ops: make([]TypedOp, n)}
	workers := min(4, runtime.GOMAXPROCS(0), 1+len(p.Rows)/512)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for i := w * len(b.Ops) / workers; i < (w+1)*len(b.Ops)/workers; i++ {
				if errs[w] = vlOp(t.schema, l, p, i, at, &b.Ops[i]); errs[w] != nil {
					errs[w] = fmt.Errorf("row %d: %w", l.Rows+int64(i)+1, errs[w])
					return
				}
			}
		})
	}
	wg.Wait()
	if err := cmp.Or(errs...); err != nil {
		return nil, err
	}
	defer s.recLock(stage)()
	defer s.beginOp()()
	if now, err := s.RecordsRootAt(stage, 0); err != nil || now.commit != head.commit {
		return nil, cmp.Or(err, fmt.Errorf("%w: another client goes on with this load", errRecordsConflict))
	}
	rb, mark, did, err := t.stage(b)
	if err != nil {
		var failed *RecordsFailed
		if errors.As(err, &failed) {
			return nil, fmt.Errorf("row %d: %w", l.Rows+int64(failed.Index)+1, err)
		}
		return nil, fmt.Errorf("rows from %d: %w", l.Rows+1, err)
	}
	if l.Replace && did.Inserted != len(b.Ops) {
		return nil, vlErr("rows %d to %d: a key is there twice, in a load that replaces everything", l.Rows+1, l.Rows+n)
	}
	l.Rows += n
	l.Inserted, l.Updated, l.Unchanged = l.Inserted+int64(did.Inserted), l.Updated+int64(did.Updated), l.Unchanged+int64(did.Unchanged)
	if rb.Note, err = l.note(); err != nil {
		return nil, err
	}
	var next *RecordsRoot
	if len(rb.Ops) == 0 { // all as it is: only the count goes on
		next = head.succeed(rb.Note)
		err = s.recPublish(next)
	} else {
		var res *RecordBatchResult
		if res, err = s.recApply(t.rd, rb, mark); err == nil {
			next = res.Root
		}
	}
	if err != nil {
		return nil, err
	}
	// The generation before is of no use to anybody.
	if gens, err := s.RecordsGenerations(stage); err == nil {
		s.retainRoots(recordKind, stage, gens[:len(gens)-1])
	}
	fireTestHook(hookVectorPart)
	return &VectorLoading{stage, next.Gen, l}, nil
}

// vlOpen opens the head of a stage.
func (s *Store) vlOpen(stage string) (*TypedReader, VectorLoad, error) {
	t, err := s.TypedOpen(stage, 0)
	if errors.Is(err, errNoSuchRecords) {
		err = fmt.Errorf("%w: %s", errVectorsNoLoad, stage)
	}
	if err != nil {
		return nil, VectorLoad{}, err
	}
	l, ok := vlOf(t.rd.root)
	if !ok {
		t.Close()
		return nil, l, fmt.Errorf("%w: %s", errVectorsNoLoad, stage)
	}
	return t, l, nil
}

// vlOp is row i of a part as an operation; at is the place of the vectors' field in the schema.
func vlOp(x *TypedSchema, l VectorLoad, p *VectorPart, i, at int, o *TypedOp) error {
	if err := typedJSONText(p.Rows[i]); err != nil {
		return err
	}
	o.Op, o.Key = l.Op, make([]TypedValue, len(x.key))
	if l.Replace {
		o.Op = "put"
	}
	if err := x.cells(p.Rows[i], func(f int, v TypedValue) error {
		if k := slices.Index(x.key, f); k >= 0 {
			o.Key[k] = v
		} else {
			o.Set = append(o.Set, TypedCell{x.Fields[f].ID, v})
		}
		return nil
	}); err != nil {
		return err
	}
	if l.Dim == 0 {
		return nil
	}
	v, ok, err := vlValue(&x.Fields[at], p.Vectors[i*l.Dim*4:(i+1)*l.Dim*4])
	if ok {
		o.Set = append(o.Set, TypedCell{x.Fields[at].ID, v})
	}
	return err
}

// VectorLoaded is what a load did.
type VectorLoaded struct {
	Committed bool           `json:"committed"` // false: everything was there already
	Root      *RecordsRoot   `json:"root"`
	Merged    *RecordsMerged `json:"merged,omitempty"` // the head had moved on
	Load      VectorLoad     `json:"load"`
}

// VectorLoadCommit publishes a load of rows rows as the next generation of its collection and ends it. With an error the stage stays.
func (s *Store) VectorLoadCommit(ctx context.Context, stage string, rows int64, note string, indexes []string) (*VectorLoaded, error) {
	t, l, err := s.vlOpen(stage)
	if err != nil {
		return nil, err
	}
	defer t.Close()
	if l.Rows != rows || l.Replace && rows == 0 && t.rd.root.Rows > 0 {
		return nil, vlErr("the load has %d rows, not %d", l.Rows, rows)
	}
	from := t.rd.root
	out := &VectorLoaded{Load: l}
	for range 8 { // other writers may go on beside a load that merges
		head, err := s.RecordsRootAt(l.To, 0)
		if err != nil {
			return nil, err
		}
		if head.tree == from.tree {
			out.Root = head
			break
		}
		at := hex.EncodeToString(from.commit[:])
		r := TransactionRoot{Records: l.To, Expect: head.Gen, Commitment: hex.EncodeToString(head.commit[:]), Indexes: indexes, line: true}
		if note != "" {
			r.Note, _ = json.Marshal(note)
		}
		if moved := head.Gen != l.Base || r.Commitment != l.Commitment; !moved {
			r.From = &TransactionFrom{ID: stage, Generation: from.Gen, Commitment: at}
		} else if l.Replace || l.Fixed {
			return nil, fmt.Errorf("%w: the head is %d, the load is for %d", errRecordsConflict, head.Gen, l.Base)
		} else {
			r.Bring = &RecordsMergeRequest{From: RecordsAt{stage, from.Gen, at}}
		}
		res, err := s.Transact(ctx, TransactionRequest{Version: transactionVersionAPI, Roots: []TransactionRoot{r}})
		if rootsInUse(err) && !l.Replace && !l.Fixed {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, made := range res.Roots {
			if made.Records == l.To {
				out.Merged = made.Merged
				if out.Root, err = s.RecordsRootAt(l.To, made.Generation); err != nil {
					return nil, err
				}
			}
		}
		out.Committed = true
		break
	}
	if out.Root == nil {
		return nil, fmt.Errorf("%w: other writers of %s are faster than the load", errRecordsConflict, l.To)
	}
	t.Close()
	return out, s.RecordsDelete(stage)
}

// VectorLoadDrop gives a load up.
func (s *Store) VectorLoadDrop(stage string) error {
	t, _, err := s.vlOpen(stage)
	if err != nil {
		return err
	}
	t.Close()
	return s.RecordsDelete(stage)
}

// VectorExport gives rows of a generation in key order from a token on, with the vectors of a field: a part of an export.
func (s *Store) VectorExport(id string, gen uint64, field string, dim int, fields []string, limit int, after string) (*VectorPart, error) {
	if after != "" && gen == 0 {
		c, err := parseTypedCursor(after)
		if err != nil {
			return nil, err
		}
		gen = c.gen
	}
	t, err := s.TypedOpen(id, gen)
	if err != nil {
		return nil, err
	}
	defer t.Close()
	x := t.schema
	at, err := vlField(x, field, dim)
	if err != nil {
		return nil, err
	}
	if fields == nil {
		for i := range x.Fields {
			if i != at {
				fields = append(fields, x.Fields[i].Name)
			}
		}
	}
	if slices.Contains(fields, field) {
		return nil, vlErr("field %q is the vectors'", field)
	}
	sel, err := t.pick(fields, false)
	if err != nil {
		return nil, err
	}
	p := &VectorPart{Dim: dim, Generation: t.rd.root.Gen, Commitment: hex.EncodeToString(t.rd.root.commit[:]), Rows: []json.RawMessage{}}
	if limit > 0 {
		p.Vectors = make([]byte, 0, min(int64(limit), t.rd.root.Rows)*int64(dim)*4)
	}
	st, err := t.Scan(TypedScan{Fields: append(slices.Clone(fields), field), Limit: limit, After: after}, func(r *TypedRow) error {
		v := &r.Values[len(fields)]
		meta := *r
		meta.Values = r.Values[:len(fields)]
		p.Rows = append(p.Rows, sel.rowJSON(nil, &meta))
		if v.State != TypedPresent {
			for range dim {
				p.Vectors = binary.LittleEndian.AppendUint32(p.Vectors, 0x7fc00000)
			}
			return nil
		}
		b, err := vlBytes(v, dim)
		p.Vectors = append(p.Vectors, b...)
		return err
	})
	p.Next = st.Next
	return p, err
}

// ---- vectors as the pin has them: a binary field of little-endian float32 (DF248 gives them a type) ----------------

func vlField(x *TypedSchema, name string, dim int) (int, error) {
	i, ok := x.names[name]
	if !ok || x.Fields[i].Type.Kind != TypedBinary || slices.Contains(x.key, i) {
		return 0, vlErr("field %q holds no vectors", name)
	}
	return i, nil
}

// vlValue is a vector as a value of its field; ok is false if it is all NaN: there is none.
func vlValue(f *TypedField, b []byte) (v TypedValue, ok bool, err error) {
	nans := 0
	for i := 0; i < len(b); i += 4 {
		if u := binary.LittleEndian.Uint32(b[i:]); u&0x7f800000 == 0x7f800000 {
			if nans++; u&0x7fffff == 0 {
				return v, false, vlErr("element %d of the vector is infinite", i/4)
			}
		}
	}
	if nans == len(b)/4 {
		return v, false, nil
	}
	if nans > 0 {
		return v, false, vlErr("the vector has %d elements that are no numbers", nans)
	}
	return TypedBytes(b), true, nil
}

func vlBytes(v *TypedValue, dim int) ([]byte, error) {
	if len(v.B) != 4*dim {
		return nil, vlErr("a vector of %d bytes, not of dimension %d", len(v.B), dim)
	}
	return v.B, nil
}

// ---- files -----------------------------------------------------------------------------------

// npyVectors is a .npy file of float32 (or float64, which are rounded) vectors, read from the front.
type npyVectors struct {
	f      *os.File
	r      *bufio.Reader
	n      int64
	dim    int
	wide   bool // float64
	digest [32]byte
}

// openNpyVectors reads a header and the digest of the whole file.
func openNpyVectors(name string) (v *npyVectors, err error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	v = &npyVectors{f: f}
	defer func() {
		if err != nil {
			f.Close()
		}
	}()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil, err
	}
	h.Sum(v.digest[:0])
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	v.r = bufio.NewReaderSize(f, 1<<20)
	d, shape, err := npyHead(v.r)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if v.wide = d == "<f8"; d != "<f4" && !v.wide {
		return nil, vlErr("%s: elements are %q, not little-endian float32 or float64", name, d)
	}
	if len(shape) != 2 || shape[1] < 1 || shape[1] > vlMaxDim {
		return nil, vlErr("%s: the shape is %v, not rows and a dimension of at most %d", name, shape, vlMaxDim)
	}
	v.n, v.dim = shape[0], int(shape[1])
	return v, nil
}

// next reads n vectors as float32.
func (v *npyVectors) next(n int) ([]byte, error) {
	size := 4
	if v.wide {
		size = 8
	}
	b := make([]byte, n*v.dim*size)
	if _, err := io.ReadFull(v.r, b); err != nil {
		return nil, fmt.Errorf("%s: %w", v.f.Name(), err)
	}
	if !v.wide {
		return b, nil
	}
	for i := 0; i < len(b); i += 8 {
		x := math.Float64frombits(binary.LittleEndian.Uint64(b[i:]))
		y := float32(x)
		if math.IsInf(float64(y), 0) && !math.IsInf(x, 0) {
			return nil, vlErr("%s: %g is no float32", v.f.Name(), x)
		}
		binary.LittleEndian.PutUint32(b[i/2:], math.Float32bits(y))
	}
	return b[:len(b)/2], nil
}

// npyHead reads the header of a .npy file in C order: type and shape.
func npyHead(r io.Reader) (descr string, shape []int64, err error) {
	bad := func(why string) (string, []int64, error) { return "", nil, vlErr(".npy: %s", why) }
	b := make([]byte, 10)
	if _, err := io.ReadFull(r, b); err != nil || string(b[:6]) != "\x93NUMPY" {
		return bad("no header")
	}
	n := int(binary.LittleEndian.Uint16(b[8:]))
	if b[6] == 2 || b[6] == 3 {
		more := make([]byte, 2)
		if _, err := io.ReadFull(r, more); err != nil {
			return bad("no header")
		}
		n |= int(binary.LittleEndian.Uint16(more)) << 16
	} else if b[6] != 1 {
		return bad(fmt.Sprintf("version %d", b[6]))
	}
	if n > 1<<16 {
		return bad("a header of more than 64 KiB")
	}
	h := make([]byte, n)
	if _, err := io.ReadFull(r, h); err != nil {
		return bad("the header ends too early")
	}
	text := strings.ReplaceAll(string(h), " ", "")
	part := func(from, to string) string {
		_, x, ok := strings.Cut(text, from)
		if !ok {
			return ""
		}
		x, _, _ = strings.Cut(x, to)
		return x
	}
	if part("'fortran_order':", ",") != "False" {
		return bad("the elements are in Fortran order")
	}
	descr = part("'descr':'", "'")
	_, rest, ok := strings.Cut(text, "'shape':(")
	dims, _, end := strings.Cut(rest, ")")
	if descr == "" || !ok || !end {
		return bad("no type or shape")
	}
	size := int64(1)
	for _, x := range strings.Split(strings.TrimSuffix(dims, ","), ",") {
		d, err := strconv.ParseInt(x, 10, 64)
		if err != nil || d < 0 || d > 0 && size > math.MaxInt64/16/d {
			return bad("shape (" + dims + ")")
		}
		size *= max(d, 1)
		shape = append(shape, d)
	}
	return descr, shape, nil
}

// ---- operations and the command -----------------------------------------------------------------

// recRaw is an answer that is bytes, not JSON.
type recRaw []byte

// vectorExportQuery is what an export asks for, as the parameter q.
type vectorExportQuery struct {
	Field  string   `json:"field"`
	Dim    int      `json:"dim"`
	Fields []string `json:"fields,omitempty"`
	Limit  int      `json:"limit,omitempty"`
	After  string   `json:"after,omitempty"`
}

// vectorsOp carries out the operations below "vectors/" for recordsOp. ownRecords checked id.
func (s *Store) vectorsOp(ctx context.Context, o *owner, op, rawQuery string, body []byte) (any, error) {
	q := parseVolQuery(rawQuery, "id", "gen", "rows", "note", "index", "q")
	id, gen, rows := q.q.Get("id"), uint64(q.num("gen", false)), q.num("rows", false)
	if q.err != nil {
		return nil, q.err
	}
	switch op {
	case "GET vectors/loads":
		l, err := s.VectorLoads(id)
		return slices.DeleteFunc(l, func(x VectorLoading) bool { return s.ownHas(o, "records", x.Stage, errNoSuchRecords) != nil }), err
	case "POST vectors/load":
		var l VectorLoad
		if err := exactJSON(body, &l); err != nil {
			return nil, err
		}
		l.To = id
		return s.VectorLoadBegin(l)
	case "POST vectors/part":
		p, err := parseVectorPart(body)
		if err != nil {
			return nil, err
		}
		return s.VectorLoadPart(id, p)
	case "POST vectors/commit":
		var indexes []string
		if l := q.q.Get("index"); l != "" {
			indexes = strings.Split(l, ",")
		}
		for _, x := range indexes {
			if err := s.ownHas(o, "records", x, errNoSuchRecords); err != nil {
				return nil, err
			}
		}
		return s.VectorLoadCommit(ctx, id, rows, q.q.Get("note"), indexes)
	case "POST vectors/drop":
		return map[string]string{"dropped": id}, s.VectorLoadDrop(id)
	case "POST vectors/query":
		var x VectorQuery
		if err := exactJSON(body, &x); err != nil {
			return nil, err
		}
		for _, id := range []string{x.From.ID, x.Index} { // all it names is in the body
			if id == "" {
				continue
			}
			if err := s.ownHas(o, "records", id, errNoSuchRecords); err != nil {
				return nil, err
			}
		}
		return s.VectorsQuery(ctx, &x)
	case "GET vectors/export":
		var x vectorExportQuery
		if err := exactJSON([]byte(q.q.Get("q")), &x); err != nil {
			return nil, err
		}
		p, err := s.VectorExport(id, gen, x.Field, x.Dim, x.Fields, x.Limit, x.After)
		if err != nil {
			return nil, err
		}
		b, err := p.encode()
		return recRaw(b), err
	}
	return nil, fmt.Errorf("%w: no records operation %q", errVolumeArgument, op)
}

const vectorsUsage = `usage: zeros3 vectors COMMAND [-store DIR | -endpoint URL] ...
  load ID ROWS [-vectors FILE.npy -field NAME] [-op put|insert|update] [-replace] [-expect N] [-note TEXT] [-index ID ...]
                                    the rows of a file, .csv (first line: names of fields) or JSON lines, each with its line of the matrix,
                                    as one generation; -replace: the collection then has these rows alone. What was interrupted
                                    goes on when the same command is given again
  loads [ID]                        loads that did not end
  drop STAGE                        give one up
  query ID -field NAME (-vector V | -vectors FILE.npy | -like KEY) [-k N] [-metric l2|cosine|ip] [-where EXPR] [-select A,B] [-gen N]
        [-mode auto|exact|approx] [-recall R | -effort N] [-index ID] [-against N] [-explain]
                                    the nearest rows, as JSON lines {"query","key","distance","row"}; how they were found is the last line of
                                    standard error. V is a JSON array, KEY one of a row's key values whose vector is the question, EXPR as
                                    in records query. -against: then what generation N answers otherwise, {"query","came"|"went"|"moved":...}
  export ID ROWS FILE.npy -field NAME [-gen N]   a generation as rows (JSON lines) and a matrix, which load reads`

// vectorClient sends operations on vectors to a store or a server.
type vectorClient struct {
	call func(op string, q url.Values, body []byte) (json.RawMessage, error)
	part int // bytes of one part, about
}

func (c *vectorClient) ask(op string, q url.Values, body []byte, to any) error {
	data, err := c.call(op, q, body)
	if err == nil {
		err = json.Unmarshal(data, to)
	}
	return err
}

// load sends a file of rows and a matrix. The source of the load is what the files hold and how they are read.
func (c *vectorClient) load(id, rows, vectors string, l VectorLoad, note, null string, utc bool, indexes []string) (json.RawMessage, error) {
	var show TypedShow
	if err := c.ask("GET typed/schema", url.Values{"id": {id}}, nil, &show); err != nil {
		return nil, err
	}
	h := sha256.New()
	f, err := os.Open(rows)
	if err != nil {
		return nil, err
	}
	_, err = io.Copy(h, f)
	if err = errors.Join(err, f.Close()); err != nil {
		return nil, err
	}
	var m *npyVectors
	if vectors != "" {
		if m, err = openNpyVectors(vectors); err != nil {
			return nil, err
		}
		defer m.f.Close()
		l.Dim = m.dim
		h.Write(m.digest[:])
	}
	fmt.Fprintf(h, "%q %v %q", null, utc, strings.ToLower(filepath.Ext(rows)))
	l.Source = hex.EncodeToString(h.Sum(nil))
	body, err := json.Marshal(l)
	if err != nil {
		return nil, err
	}
	var at VectorLoading
	if err := c.ask("POST vectors/load", url.Values{"id": {id}}, body, &at); err != nil {
		return nil, err
	}
	stage := url.Values{"id": {at.Stage}}
	n := int64(0)
	// A key that is there twice would make the result depend on the parts.
	var keys [][16]byte
	err = typedLoad(rows, show.Schema, max(1, min(typedBatchOps/2, c.part/(4*l.Dim+256))), null, utc, func(ops []json.RawMessage) error {
		p := &VectorPart{At: n, Dim: l.Dim, Rows: make([]json.RawMessage, len(ops))}
		for i, o := range ops {
			p.Rows[i] = o[len(`{"op":"put","row":`) : len(o)-1]
			key := make([]TypedValue, len(show.Schema.key))
			err := typedObject(p.Rows[i], func(name []byte, val json.RawMessage) (err error) {
				if f, ok := show.Schema.names[string(name)]; ok {
					if k := slices.Index(show.Schema.key, f); k >= 0 {
						key[k], err = show.Schema.Fields[f].Type.parse(val)
					}
				}
				return err
			})
			var tuple string
			if err == nil {
				tuple, err = show.Schema.wholeKey(key)
			}
			if err != nil {
				return fmt.Errorf("row %d: %w", n+int64(i)+1, err)
			}
			sum := sha256.Sum256([]byte(tuple))
			keys = append(keys, [16]byte(sum[:16]))
		}
		if m != nil {
			if n+int64(len(ops)) > m.n {
				return vlErr("%s has %d lines, %s more rows", vectors, m.n, rows)
			}
			if p.Vectors, err = m.next(len(ops)); err != nil {
				return err
			}
		}
		n += int64(len(ops))
		if skip := at.Rows - p.At; skip >= int64(len(ops)) {
			return nil
		} else if skip > 0 { // the part was another one when the load began
			p.At, p.Rows, p.Vectors = at.Rows, p.Rows[skip:], p.Vectors[skip*4*int64(l.Dim):]
		}
		b, err := p.encode()
		if err != nil {
			return err
		}
		return c.ask("POST vectors/part", stage, b, &at)
	})
	if err == nil && m != nil && n != m.n {
		err = vlErr("%s has %d lines, %s %d rows", vectors, m.n, rows, n)
	}
	if err == nil {
		slices.SortFunc(keys, func(a, b [16]byte) int { return bytes.Compare(a[:], b[:]) })
		for i := 1; i < len(keys); i++ {
			if keys[i] == keys[i-1] {
				err = vlErr("%s has a key twice", rows)
				break
			}
		}
	}
	if err != nil {
		return nil, fmt.Errorf("%w (nothing of the load is visible; %d of its rows are in stage %s)", err, at.Rows, at.Stage)
	}
	stage.Set("rows", strconv.FormatInt(n, 10))
	if note != "" {
		stage.Set("note", note)
	}
	if len(indexes) > 0 {
		stage.Set("index", strings.Join(indexes, ","))
	}
	out, err := c.call("POST vectors/commit", stage, nil)
	if err != nil {
		return nil, fmt.Errorf("%w (the load is in stage %s)", err, at.Stage)
	}
	return out, nil
}

// export writes a generation as JSON lines and a .npy file.
func (c *vectorClient) export(id string, gen uint64, field string, dim int, rows, vectors string) (json.RawMessage, error) {
	var show TypedShow
	q := url.Values{"id": {id}}
	if gen != 0 {
		q.Set("gen", strconv.FormatUint(gen, 10))
	}
	shown, err := c.call("GET typed/schema", q, nil)
	if err == nil {
		err = json.Unmarshal(shown, &show)
	}
	if err != nil {
		return nil, err
	}
	q.Set("gen", strconv.FormatUint(show.Root.Gen, 10))
	var files [2]*os.File
	for i, name := range []string{rows, vectors} {
		f, err := os.Create(name)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		files[i] = f
	}
	r, m := bufio.NewWriterSize(files[0], 1<<20), bufio.NewWriterSize(files[1], 1<<20)
	m.Write(arrayNpyHeader(arrayDType{kind: 'f', size: 4}, []int64{show.Root.Rows, int64(dim)}))
	ask := vectorExportQuery{Field: field, Dim: dim, Limit: max(1, min(recScanMax, c.part/(4*dim+256)))}
	for n := int64(0); ; {
		b, err := json.Marshal(ask)
		if err != nil {
			return nil, err
		}
		q.Set("q", string(b))
		data, err := c.call("GET vectors/export", q, nil)
		if err != nil {
			return nil, err
		}
		p, err := parseVectorPart(data)
		if err != nil {
			return nil, err
		}
		for _, x := range p.Rows {
			r.Write(x)
			r.WriteByte('\n')
		}
		m.Write(p.Vectors)
		n += int64(len(p.Rows))
		if ask.After = p.Next; p.Next == "" {
			if n != show.Root.Rows {
				return nil, fmt.Errorf("%w: %d rows of %d", errRecordsNode, n, show.Root.Rows)
			}
			break
		}
	}
	return shown, errors.Join(r.Flush(), m.Flush(), files[0].Sync(), files[1].Sync())
}

// query prints an answer: hits, then what another generation says, and on standard error how it was found.
func (c *vectorClient) query(q *VectorQuery, w io.Writer) error {
	body, err := json.Marshal(q)
	if err != nil {
		return vlErr("%v", err)
	}
	var a VectorAnswers
	if err := c.ask("POST vectors/query", nil, body, &a); err != nil {
		return err
	}
	out := bufio.NewWriter(w)
	line := func(v any) error {
		b, err := json.Marshal(v)
		out.Write(append(b, '\n'))
		return err
	}
	type hit struct {
		Query int `json:"query"`
		VectorHit
	}
	for i, l := range a.Hits {
		for _, h := range l {
			err = errors.Join(err, line(hit{i, h}))
		}
	}
	for i := range a.Moved {
		err = errors.Join(err, line(struct {
			Query int `json:"query"`
			*VectorMoved
		}{i, &a.Moved[i]}))
	}
	if err = errors.Join(err, out.Flush()); err != nil {
		return err
	}
	a.Hits, a.Moved = nil, nil
	b, err := json.Marshal(&a)
	fmt.Fprintln(os.Stderr, string(b))
	return err
}

// vqLittle reads little-endian float32.
func vqLittle(b []byte) []float32 {
	out := make([]float32, len(b)/4)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return out
}

func runVectors(args []string) {
	fail := func(err error) {
		if err != nil {
			fmt.Fprintf(os.Stderr, "zeros3: vectors: %s\n", strings.TrimPrefix(err.Error(), "vectors: "))
			os.Exit(1)
		}
	}
	usage := func() {
		fmt.Fprintln(os.Stderr, vectorsUsage)
		os.Exit(2)
	}
	if len(args) == 0 {
		usage()
	}
	cmd := args[0]
	n, known := map[string]int{"load": 2, "loads": 0, "drop": 1, "export": 3, "query": 1}[cmd]
	if !known {
		usage()
	}
	f := flag.NewFlagSet("vectors "+cmd, flag.ExitOnError)
	f.Usage = func() { fmt.Fprintln(f.Output(), vectorsUsage) }
	dir := f.String("store", "./zeros3-data", "path to an offline store")
	online := snapshotExportFlags(f)
	f.Lookup("endpoint").Usage = "work on this running server instead of -store"
	gen, expect := f.Uint64("gen", 0, "generation (0: the head)"), f.Uint64("expect", 0, "load: only if the head is this generation")
	vectors, field, dim := f.String("vectors", "", "load: a .npy file, a vector per row"), f.String("field", "", "the field of the vectors"), f.Int("dim", 0, "export: their dimension")
	op, replace := f.String("op", "put", "load: put, insert or update"), f.Bool("replace", false, "load: these rows are all there will be")
	note := f.String("note", "", "load: a note kept with the generation")
	null, utc := f.String("null", "", "load, CSV: a cell of this text outside quotes is null"), f.Bool("utc", false, "load, CSV: timestamps without a zone are UTC")
	vector, like, k := f.String("vector", "", "query: a question, a JSON array"), f.String("like", "", "query: the vector of the row with this key is the question"), f.Int("k", 10, "query: rows of an answer")
	metric, mode, recall, effort := f.String("metric", "", "query: l2, cosine or ip"), f.String("mode", "", "query: auto, exact or approx"), f.Float64("recall", 0, "query: the share of the true nearest rows wanted of an index"), f.Int("effort", 0, "query: how wide an index is searched")
	where, sel, index := f.String("where", "", "query: an expression over the other fields, JSON"), f.String("select", "", "query: only these fields, separated by commas"), f.String("use-index", "", "query: this index")
	against, explain := f.Uint64("against", 0, "query: compare with the answer of this generation"), f.Bool("explain", false, "query: say how, and read nothing")
	part := f.Int("part", 32, "MiB sent at once, about")
	var indexes idxList
	f.Var(&indexes, "index", "load: an index that goes on with the collection in the same decision")
	arg := recordsArgs(f, args[1:])
	if len(arg) != n && !(cmd == "loads" && len(arg) == 1) || cmd == "query" && (*field == "" || b2i(*vector != "")+b2i(*vectors != "")+b2i(*like != "") != 1) || *part < 1 || *part > 128 || cmd == "export" && (*field == "" || *dim < 1) {
		usage()
	}
	call, closeStore := recordsTarget(cmd, *dir, online, cmd == "load" || cmd == "drop", false, fail)
	c := &vectorClient{call, *part << 20}
	var out any
	var err error
	switch cmd {
	case "load":
		out, err = c.load(arg[0], arg[1], *vectors, VectorLoad{Base: *expect, Fixed: *expect != 0, Replace: *replace, Op: *op, Field: *field}, *note, *null, *utc, indexes)
	case "loads":
		q := url.Values{}
		if len(arg) > 0 {
			q.Set("id", arg[0])
		}
		err = c.ask("GET vectors/loads", q, nil, &out)
	case "drop":
		err = c.ask("POST vectors/drop", url.Values{"id": {arg[0]}}, nil, &out)
	case "query":
		x := VectorQuery{Version: vqVersion, From: RecordsAt{ID: arg[0], Generation: *gen}, Field: *field, Metric: *metric, K: *k, Mode: *mode, Recall: *recall,
			Effort: *effort, Index: *index, Against: *against, Explain: *explain}
		if *sel != "" {
			x.Select = strings.Split(*sel, ",")
		}
		if *where != "" {
			fail(exactJSON([]byte(*where), &x.Where))
		}
		if *like != "" {
			x.Like = []json.RawMessage{json.RawMessage(*like)}
		}
		if *vector != "" {
			x.Vectors = make([][]float32, 1)
			fail(exactJSON([]byte(*vector), &x.Vectors[0]))
		}
		if *vectors != "" {
			m, err := openNpyVectors(*vectors)
			fail(err)
			if m.n > vqMaxAsk {
				fail(vlErr("%s has %d questions, more than %d", *vectors, m.n, vqMaxAsk))
			}
			b, err := m.next(int(m.n))
			fail(errors.Join(err, m.f.Close()))
			for i := 0; i < len(b); i += 4 * m.dim {
				x.Vectors = append(x.Vectors, vqLittle(b[i:i+4*m.dim]))
			}
		}
		err = c.query(&x, os.Stdout)
		fail(errors.Join(err, closeStore()))
		return
	case "export":
		out, err = c.export(arg[0], *gen, *field, *dim, arg[1], arg[2])
	}
	fail(errors.Join(err, closeStore()))
	b, err := json.MarshalIndent(out, "", "  ")
	fail(err)
	os.Stdout.Write(append(b, '\n'))
}
