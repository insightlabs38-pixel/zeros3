package main

// =============================================================================
// 16zz13. Vector collections: bulk load, lifecycle of indexes, and queries over rows and vectors (`zeros3 vectors`, DF251)
//
// A vector collection is a typed collection (section 16zz6) with a field of vectors (section 16zz10): metadata and vector of a row are one row
// under one root. This section is what an application does with it as a whole.
//
// Load. A file of rows (CSV or JSON lines) and a file of vectors, one per row, become one generation, whatever
// their size: nobody sees half of a load. What comes in goes, part by part, to a stage: a fork of the collection at the generation that the load is
// for, or, for a load that replaces everything, one with its schema and no rows. Every part is one generation of the stage, whose note says what
// the load is and how many rows it has, so a load that stopped goes on after the last part that is durable, and a part that is sent
// twice counts once. The last step is a transaction (section 16zx): the stage's content becomes the collection's next generation,
// if the head is still the one that the load began on. If it moved on, a load that adds to it is merged by key (section 16zz8), where a row
// that both changed is a conflict and nothing happens; one that replaces everything, or that named its head, is refused.
//
// A client that has files sends the rows in key order, sorted on its own disk if need be: then every part adds at the end of the map, where
// in another order each would write most of it again.
//
// A replaced collection shares with the one before it whatever is equal: the map's form depends on its rows alone.
//
// The files of vectors are those of section 16zz10, which also writes them (typed export-vectors). A line of NaN alone is a row without a vector.
// =============================================================================

import (
	"bufio"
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
	vlPartHead     = 128 << 20      // bytes of a part's rows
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
	Source     string `json:"source"`            // what the client calls its input, a digest of it: the same load goes on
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
		if _, err := t.vectorField(l.Field); err != nil {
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
	res, err := s.recApply(rd, b, &recTyped{t.schema.Number, t.schema.hash, 0, t.rd.root.Vectors})
	if err != nil {
		return nil, err
	}
	return res.Root, nil
}

// VectorPart is some rows of a load with their vectors.
type VectorPart struct {
	At   int64             `json:"at"`   // rows of the load before these
	Rows []json.RawMessage `json:"rows"` // objects: fields by name, without the vectors'
	// Vectors has one value of the field for each row, as its type has the bytes, nil where the row has none; nil: rows alone.
	Vectors [][]byte `json:"-"`
}

// encode writes magic | u32 bytes of the JSON | the JSON | for each row, unless there are rows alone, uvarint 1 + bytes of its vector, or 0, and these.
func (p *VectorPart) encode() ([]byte, error) {
	h, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	size := 8 + len(h)
	for _, v := range p.Vectors {
		size += len(v) + 5
	}
	b := binary.LittleEndian.AppendUint32(append(make([]byte, 0, size), vlPartMagic...), uint32(len(h)))
	b = append(b, h...)
	for _, v := range p.Vectors {
		if v == nil {
			b = append(b, 0)
			continue
		}
		b = append(binary.AppendUvarint(b, uint64(len(v))+1), v...)
	}
	return b, nil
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
	if b = b[8+n:]; len(b) == 0 {
		return p, nil
	}
	p.Vectors = make([][]byte, len(p.Rows))
	for i := range p.Vectors {
		n, w := binary.Uvarint(b)
		if w <= 0 || n > uint64(len(b)-w)+1 {
			return nil, vlErr("the vectors of a part end too early")
		}
		if b = b[w:]; n > 0 {
			p.Vectors[i], b = b[:n-1:n-1], b[n-1:]
		}
	}
	if len(b) > 0 {
		return nil, vlErr("more vectors than rows in a part")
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
	if p.At != l.Rows || n == 0 || (p.Vectors != nil) != (l.Field != "") || p.Vectors != nil && len(p.Vectors) != len(p.Rows) {
		return nil, vlErr("the load has %d rows (vectors: %q); the part has %d at %d, and %d vectors", l.Rows, l.Field, n, p.At, len(p.Vectors))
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
	var field *TypedField
	if l.Field != "" {
		if field, err = t.vectorField(l.Field); err != nil {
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
				if errs[w] = vlOp(t.schema, l, p, i, field, &b.Ops[i]); errs[w] != nil {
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

// vlOp is row i of a part as an operation; field is that of the vectors, if there are some.
func vlOp(x *TypedSchema, l VectorLoad, p *VectorPart, i int, field *TypedField, o *TypedOp) error {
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
	if field != nil && p.Vectors[i] != nil { // stage checks it against its type
		o.Set = append(o.Set, TypedCell{field.ID, TypedBytes(p.Vectors[i])})
	}
	return nil
}

// VectorLoaded is what a load did.
type VectorLoaded struct {
	Committed bool           `json:"committed"` // false: everything was there already
	Root      *RecordsRoot   `json:"root"`
	Merged    *RecordsMerged `json:"merged,omitempty"` // the head had moved on
	Load      VectorLoad     `json:"load"`
	Behind    []string       `json:"behind,omitempty"` // vector indexes that did not follow, and why: refresh them
}

// VectorLoadCommit publishes a load of rows rows as the next generation of its collection and ends it. With an error the stage stays. The
// indexes named go on with it ("all": every vector index of the collection). One of section 16zz7 does in the same decision; one of vectors is
// brought to the stage before, however long that takes, so that it answers for the new generation from its first moment; if the head had moved
// on, after it.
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
	var anns, others []string
	for _, x := range indexes {
		if x == "all" {
			all, err := s.annOf(l.To)
			if err != nil {
				return nil, err
			}
			anns = append(anns, all...)
		} else if source, _, _, err := s.vectorIndexSource(x); err == nil && source == l.To {
			anns = append(anns, x)
		} else if errors.Is(err, errNoAnn) {
			others = append(others, x)
		} else {
			return nil, cmp.Or(err, vlErr("%s is an index of %s", x, source))
		}
	}
	follow := func(t *TypedReader) error {
		for _, x := range anns {
			_, report, _, err := s.vectorIndexSource(x)
			if err == nil {
				err = s.vectorRefresh(ctx, x, t, false, report)
			}
			if err != nil {
				return fmt.Errorf("index %s: %w", x, err)
			}
		}
		return nil
	}
	if head, err := s.RecordsRootAt(l.To, 0); err != nil {
		return nil, err
	} else if head.Gen == l.Base && head.tree != from.tree {
		if err := follow(t); err != nil {
			return nil, err
		}
	}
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
		r := TransactionRoot{Records: l.To, Expect: head.Gen, Commitment: hex.EncodeToString(head.commit[:]), Indexes: others, line: true}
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
	if err := s.RecordsDelete(stage); err != nil || len(anns) == 0 {
		return out, err
	}
	now, err := s.TypedOpen(l.To, out.Root.Gen) // an index names where its rows are from: not a stage that is gone
	if err == nil {
		err = follow(now)
		now.Close()
	}
	if err != nil { // the rows are there, and answers are exact without an index
		out.Behind = append(out.Behind, err.Error())
	}
	return out, nil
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

// ---- operations and the command -----------------------------------------------------------------

// vectorsOp carries out the operations below "vectors/" for recordsOp. ownRecords checked id.
func (s *Store) vectorsOp(ctx context.Context, o *owner, op, rawQuery string, body []byte) (any, error) {
	q := parseVolQuery(rawQuery, "id", "gen", "rows", "note", "index", "rebuild")
	id, gen, rows, rebuild := q.q.Get("id"), uint64(q.num("gen", false)), q.num("rows", false), q.flag("rebuild")
	if q.err != nil {
		return nil, q.err
	}
	if strings.Contains(op, "/index-") && op != "POST vectors/index-build" && op != "GET vectors/index-status" && o != nil { // an index that came from elsewhere reads nothing of another's
		source, _, _, err := s.vectorIndexSource(id)
		if err == nil {
			err = s.ownHas(o, "records", source, errNoSuchRecords)
		}
		if err != nil {
			return nil, err
		}
	}
	switch op {
	case "GET vectors/index-status":
		if source, _, _, err := s.vectorIndexSource(id); err == nil { // of one index
			if err := s.ownHas(o, "records", source, errNoSuchRecords); err != nil {
				return nil, err
			}
			x, err := s.vectorIndexAt(id, source)
			return []*VectorIndexStatus{x}, err
		}
		return s.VectorIndexes(id)
	case "POST vectors/index-build":
		var x VectorIndexBuild
		if err := exactJSON(body, &x); err != nil {
			return nil, err
		}
		return s.VectorIndexCreate(ctx, id, &x)
	case "POST vectors/index-refresh":
		return s.VectorIndexRefresh(ctx, id, gen, rebuild)
	case "POST vectors/index-measure":
		var x VectorTune
		if err := exactJSON(body, &x); err != nil {
			return nil, err
		}
		return s.VectorIndexMeasure(ctx, id, x)
	case "POST vectors/index-drop":
		return map[string]string{"dropped": id}, s.VectorIndexDrop(id)
	case "GET vectors/index-check":
		return s.AnnVerify(id, gen)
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
			if x == "all" {
				continue
			}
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
	}
	return nil, fmt.Errorf("%w: no records operation %q", errVolumeArgument, op)
}

const vectorsUsage = `usage: zeros3 vectors COMMAND [-store DIR | -endpoint URL] ...
  load ID ROWS [-vectors FILE -field NAME [-round]] [-op put|insert|update] [-replace] [-expect N] [-note TEXT] [-index ID ...]
                                    the rows of a file, .csv (first line: names of fields) or JSON lines, each with its vector
                                    (.npy, .fvecs, .bvecs, sparse .npz), as one generation; -replace: the collection then has these rows alone. What was interrupted
                                    goes on when the same command is given again
  loads [ID]                        loads that did not end
  drop STAGE                        give one up
  index-build ID -field NAME [-metric M] [-gen N] [-k N] [-sample N | -vectors FILE] [-unmeasured]
                                    an index of the vectors of a generation; what share of the true nearest rows it finds, and at what
                                    effort, is measured with rows of the collection, or with questions of a file, and kept with it
  index-status ID                   the indexes of a collection, or one index: what each answers for, its size, what was measured
  index-refresh INDEX [-gen N] [-rebuild]   bring it to a generation of its source, or make it anew
  index-measure INDEX [-k N] [-sample N | -vectors FILE]
  index-check INDEX [-gen N]        prove it against its source
  index-drop INDEX
  query ID -field NAME (-vector V | -vectors FILE | -like KEY) [-k N] [-metric l2sq|cosine|ip] [-where EXPR] [-select A,B] [-gen N]
        [-mode auto|exact|approx] [-recall R | -effort N] [-use-index ID] [-against N] [-explain]
                                    the nearest rows, as JSON lines {"query","key","distance","row"}; how they were found is the last line of
                                    standard error. V is a JSON array, KEY one of a row's key values whose vector is the question, EXPR as
                                    in records query. -against: then what generation N answers otherwise, {"query","came"|"went"|"moved":...}`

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
func (c *vectorClient) load(id, rows, vectors string, l VectorLoad, note, null string, utc, round bool, indexes []string) (json.RawMessage, error) {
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
	var m *vecFile
	var field *TypedField
	width := 0 // of a vector, about
	if vectors != "" {
		var ok bool
		if field, ok = show.Schema.Field(l.Field); !ok || !field.Type.vector() {
			return nil, vlErr("%q is not a field of vectors", l.Field)
		}
		if f, err = os.Open(vectors); err != nil {
			return nil, err
		}
		_, err = io.Copy(h, f)
		if err = errors.Join(err, f.Close()); err != nil {
			return nil, err
		}
		var done func() error
		if m, done, err = vecOpen(vectors); err != nil {
			return nil, err
		}
		defer done()
		if width = 1 << 10; field.Type.Kind == TypedVector {
			width = int(field.Type.Dim) * field.Type.elemSize()
		}
	}
	fmt.Fprintf(h, "%q %v %v %q %q", null, utc, round, strings.ToLower(filepath.Ext(rows)), strings.ToLower(filepath.Ext(vectors)))
	l.Source = hex.EncodeToString(h.Sum(nil))
	// Every row is read and checked before anything is sent. In key order each part adds to the end of the map and of the blocks of vectors; in
	// another, each part would make almost all of them anew, so the rows are brought into that order.
	batch := max(1, min(typedBatchOps/2, c.part/(width+256)))
	each := func(fn func(n int64, tuple string, row json.RawMessage) error) (n int64, err error) {
		x := show.Schema
		err = typedLoad(rows, x, batch, null, utc, func(ops []json.RawMessage) error {
			for _, o := range ops {
				row := o[len(`{"op":"put","row":`) : len(o)-1]
				key := make([]TypedValue, len(x.key))
				err := typedJSONText(row)
				if err == nil {
					err = x.cells(row, func(f int, v TypedValue) error {
						if k := slices.Index(x.key, f); k >= 0 {
							key[k] = v
						}
						return nil
					})
				}
				var tuple string
				if err == nil {
					tuple, err = x.wholeKey(key)
				}
				if err != nil {
					return fmt.Errorf("row %d: %w", n+1, err)
				}
				if err := fn(n, tuple, row); err != nil {
					return err
				}
				n++
			}
			return nil
		})
		return n, err
	}
	last, sorted := "", true
	total, err := each(func(n int64, tuple string, _ json.RawMessage) error {
		if n > 0 && tuple == last {
			return vlErr("%s has the key %s twice", rows, show.Schema.keyText(tuple))
		}
		sorted = sorted && (n == 0 || tuple > last)
		last = tuple
		return nil
	})
	if err != nil {
		return nil, err
	}
	vector := func(n int64) ([]byte, error) { // of the next row; nil: none
		if m == nil {
			return nil, nil
		}
		idx, x, err := m.next()
		if err == io.EOF {
			return nil, vlErr("%s has %d vectors, %s %d rows", vectors, n, rows, total)
		}
		if err != nil || len(x) > 0 && !slices.ContainsFunc(x, func(e float64) bool { return e == e }) {
			return nil, err // all NaN: none
		}
		v, err := field.Type.vecOf(idx, x, round)
		if err != nil {
			return nil, fmt.Errorf("vector %d: %w", n+1, err)
		}
		if v == nil { // a sparse one of zeros
			v = []byte{}
		}
		return v, nil
	}
	end := func() error {
		if m != nil {
			if _, _, more := m.next(); more != io.EOF {
				return cmp.Or(more, vlErr("%s has more vectors than the %d rows of %s", vectors, total, rows))
			}
		}
		return nil
	}
	var runs *loadRuns
	if !sorted {
		runs = &loadRuns{most: 4 * c.part}
		defer runs.close()
		_, err := each(func(n int64, tuple string, row json.RawMessage) error {
			v, err := vector(n)
			if err == nil {
				err = runs.add(loadRow{tuple, row, v})
			}
			return err
		})
		if err = cmp.Or(err, end(), runs.spill()); err != nil {
			return nil, err
		}
	}
	body, err := json.Marshal(l)
	if err != nil {
		return nil, err
	}
	var at VectorLoading
	if err := c.ask("POST vectors/load", url.Values{"id": {id}}, body, &at); err != nil {
		return nil, err
	}
	stage := url.Values{"id": {at.Stage}}
	p, n, size := &VectorPart{}, int64(0), 0
	send := func() error {
		if len(p.Rows) == 0 {
			return nil
		}
		b, err := p.encode()
		if err == nil {
			err = c.ask("POST vectors/part", stage, b, &at)
		}
		p, size = &VectorPart{}, 0
		return err
	}
	add := func(row json.RawMessage, v []byte) error {
		if n++; n <= at.Rows && len(p.Rows) == 0 { // it is there, from before this command
			return nil
		}
		if len(p.Rows) == 0 {
			p.At = n - 1
		}
		if p.Rows = append(p.Rows, row); m != nil {
			p.Vectors = append(p.Vectors, v)
		}
		if size += len(row) + len(v) + 64; len(p.Rows) < typedBatchOps/2 && size < c.part {
			return nil
		}
		return send()
	}
	if sorted {
		_, err = each(func(n int64, _ string, row json.RawMessage) error {
			v, err := vector(n)
			if err == nil {
				err = add(row, v)
			}
			return err
		})
		err = cmp.Or(err, end())
	} else {
		first := true
		err = runs.merge(func(x loadRow) error {
			if !first && x.tuple == last {
				return vlErr("%s has the key %s twice", rows, show.Schema.keyText(x.tuple))
			}
			first, last = false, x.tuple
			return add(x.row, x.vector)
		})
	}
	if err == nil {
		err = send()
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

// loadRow is a row of a load with its key and its vector.
type loadRow struct {
	tuple  string
	row    json.RawMessage
	vector []byte
}

// loadRuns brings rows into key order: sorted runs of at most about most bytes in temporary files, which are merged.
type loadRuns struct {
	most, size int
	rows       []loadRow
	files      []*os.File
}

func (x *loadRuns) add(r loadRow) error {
	x.rows = append(x.rows, r)
	if x.size += len(r.tuple) + len(r.row) + len(r.vector) + 96; x.size < x.most {
		return nil
	}
	return x.spill()
}

func (x *loadRuns) spill() error {
	if len(x.rows) == 0 {
		return nil
	}
	slices.SortStableFunc(x.rows, func(a, b loadRow) int { return strings.Compare(a.tuple, b.tuple) })
	f, err := os.CreateTemp("", "zeros3-load-*")
	if err != nil {
		return err
	}
	os.Remove(f.Name()) // it goes with the process
	x.files = append(x.files, f)
	w := bufio.NewWriterSize(f, 1<<20)
	var n []byte
	for _, r := range x.rows {
		n = binary.AppendUvarint(n[:0], uint64(len(r.tuple)))
		n = binary.AppendUvarint(n, uint64(len(r.row)))
		n = binary.AppendUvarint(n, uint64(len(r.vector)+b2i(r.vector != nil)))
		w.Write(n)
		w.WriteString(r.tuple)
		w.Write(r.row)
		w.Write(r.vector)
	}
	x.rows, x.size = nil, 0
	if err := w.Flush(); err != nil {
		return err
	}
	_, err = f.Seek(0, io.SeekStart)
	return err
}

func (x *loadRuns) close() {
	for _, f := range x.files {
		f.Close()
		os.Remove(f.Name()) // where an open file keeps its name
	}
}

// merge gives all rows in key order.
func (x *loadRuns) merge(fn func(loadRow) error) error {
	type run struct {
		r   *bufio.Reader
		now loadRow
	}
	next := func(f *run) (bool, error) {
		var n [3]uint64
		for i := range n {
			var err error
			if n[i], err = binary.ReadUvarint(f.r); err == io.EOF && i == 0 {
				return false, nil
			} else if err != nil {
				return false, err
			}
		}
		b := make([]byte, n[0]+n[1]+max(n[2], 1)-1)
		if _, err := io.ReadFull(f.r, b); err != nil {
			return false, err
		}
		f.now = loadRow{string(b[:n[0]]), b[n[0] : n[0]+n[1] : n[0]+n[1]], nil}
		if n[2] > 0 {
			f.now.vector = b[n[0]+n[1]:]
		}
		return true, nil
	}
	var l []*run // by their rows, the least first
	place := func(f *run) {
		i, _ := slices.BinarySearchFunc(l, f, func(a, b *run) int { return strings.Compare(a.now.tuple, b.now.tuple) })
		l = slices.Insert(l, i, f)
	}
	for _, file := range x.files {
		f := &run{r: bufio.NewReaderSize(file, 1<<18)}
		if ok, err := next(f); err != nil {
			return err
		} else if ok {
			place(f)
		}
	}
	for len(l) > 0 {
		f := l[0]
		if err := fn(f.now); err != nil {
			return err
		}
		l = slices.Delete(l, 0, 1)
		if ok, err := next(f); err != nil {
			return err
		} else if ok {
			place(f)
		}
	}
	return nil
}

// indexField says of which field of which collection an index is.
func (c *vectorClient) indexField(id string) (source, field string, err error) {
	var l []VectorIndexStatus
	if err = c.ask("GET vectors/index-status", url.Values{"id": {id}}, nil, &l); err != nil {
		return "", "", err
	}
	if len(l) != 1 || l[0].ID != id {
		return "", "", vlErr("%s is no index of vectors", id)
	}
	return l[0].Of, l[0].Field, nil
}

// questions reads the vectors of a file into a request.
func (c *vectorClient) questions(q *VectorQuery, name string, round bool) error {
	_, field, err := vecSchema(c.call, q.From.ID, q.Field, q.From.Generation)
	if err != nil {
		return err
	}
	m, done, err := vecOpen(name)
	if err != nil {
		return err
	}
	defer done()
	for {
		idx, x, err := m.next()
		if err == io.EOF {
			return nil
		}
		if err == nil && len(q.Vectors) == vecQueriesMax {
			err = vlErr("%s has more than %d questions", name, vecQueriesMax)
		}
		var b, raw []byte
		if err == nil {
			b, err = field.Type.vecOf(idx, x, round)
		}
		if err == nil {
			raw, err = json.Marshal(b)
		}
		if err != nil {
			return fmt.Errorf("question %d: %w", len(q.Vectors), err)
		}
		q.Vectors = append(q.Vectors, raw)
	}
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
	n, known := map[string]int{"load": 2, "loads": 0, "drop": 1, "query": 1, "index-build": 1, "index-status": 1, "index-refresh": 1, "index-measure": 1, "index-check": 1, "index-drop": 1}[cmd]
	if !known {
		usage()
	}
	f := flag.NewFlagSet("vectors "+cmd, flag.ExitOnError)
	f.Usage = func() { fmt.Fprintln(f.Output(), vectorsUsage) }
	dir := f.String("store", "./zeros3-data", "path to an offline store")
	online := snapshotExportFlags(f)
	f.Lookup("endpoint").Usage = "work on this running server instead of -store"
	gen, expect := f.Uint64("gen", 0, "generation (0: the head)"), f.Uint64("expect", 0, "load: only if the head is this generation")
	vectors, field := f.String("vectors", "", "load: a file of vectors, one per row; query: of questions"), f.String("field", "", "the field of the vectors")
	op, replace := f.String("op", "put", "load: put, insert or update"), f.Bool("replace", false, "load: these rows are all there will be")
	note := f.String("note", "", "load: a note kept with the generation")
	null, utc := f.String("null", "", "load, CSV: a cell of this text outside quotes is null"), f.Bool("utc", false, "load, CSV: timestamps without a zone are UTC")
	vector, like, k := f.String("vector", "", "query: a question, a JSON array"), f.String("like", "", "query: the vector of the row with this key is the question"), f.Int("k", 10, "query: rows of an answer")
	metric, mode, recall, effort := f.String("metric", "", "query: l2sq, cosine or ip"), f.String("mode", "", "query: auto, exact or approx"), f.Float64("recall", 0, "query: the share of the true nearest rows wanted of an index"), f.Int("effort", 0, "query: how wide an index is searched")
	where, sel, index := f.String("where", "", "query: an expression over the other fields, JSON"), f.String("select", "", "query: only these fields, separated by commas"), f.String("use-index", "", "query: this index")
	against, explain := f.Uint64("against", 0, "query: compare with the answer of this generation"), f.Bool("explain", false, "query: say how, and read nothing")
	sample, unmeasured, rebuild := f.Int("sample", 0, "index-build, index-measure: so many rows are the questions"), f.Bool("unmeasured", false, "index-build: do not measure it"), f.Bool("rebuild", false, "index-refresh: from the rows alone")
	round := f.Bool("round", false, "elements that float32 does not have become the nearest it has")
	part := f.Int("part", 32, "MiB sent at once, about")
	var indexes idxList
	f.Var(&indexes, "index", "load: an index that goes on with the collection in the same decision")
	arg := recordsArgs(f, args[1:])
	if len(arg) != n && !(cmd == "loads" && len(arg) == 1) || cmd == "index-build" && *field == "" || cmd == "query" && (*field == "" || b2i(*vector != "")+b2i(*vectors != "")+b2i(*like != "") != 1) || *part < 1 || *part > 128 {
		usage()
	}
	call, closeStore := recordsTarget(cmd, *dir, online, cmd == "load" || cmd == "drop" || strings.HasPrefix(cmd, "index-") && cmd != "index-status" && cmd != "index-check", false, fail)
	c := &vectorClient{call, *part << 20}
	var out any
	var err error
	switch cmd {
	case "load":
		out, err = c.load(arg[0], arg[1], *vectors, VectorLoad{Base: *expect, Fixed: *expect != 0, Replace: *replace, Op: *op, Field: *field}, *note, *null, *utc, *round, indexes)
	case "loads":
		q := url.Values{}
		if len(arg) > 0 {
			q.Set("id", arg[0])
		}
		err = c.ask("GET vectors/loads", q, nil, &out)
	case "drop":
		err = c.ask("POST vectors/drop", url.Values{"id": {arg[0]}}, nil, &out)
	case "index-status", "index-check", "index-drop", "index-refresh":
		q := url.Values{"id": {arg[0]}}
		if *gen > 0 {
			q.Set("gen", strconv.FormatUint(*gen, 10))
		}
		if *rebuild {
			q.Set("rebuild", "1")
		}
		out, err = c.call(map[bool]string{true: "GET", false: "POST"}[cmd == "index-status" || cmd == "index-check"]+" vectors/"+cmd, q, nil)
	case "index-build", "index-measure":
		tune := VectorTune{K: *k, Sample: *sample}
		x := VectorQuery{From: RecordsAt{ID: arg[0]}, Field: *field}
		if *vectors != "" {
			if cmd == "index-measure" {
				x.From.ID, x.Field, err = c.indexField(arg[0])
				fail(err)
			}
			fail(c.questions(&x, *vectors, *round))
			tune.Vectors = x.Vectors
		}
		body := any(&tune)
		if cmd == "index-build" {
			body = &VectorIndexBuild{Field: *field, Metric: VectorMetric(*metric), Gen: *gen, Tune: tune, Without: *unmeasured}
		}
		b, err := json.Marshal(body)
		fail(err)
		out, err = c.call("POST vectors/"+cmd, url.Values{"id": {arg[0]}}, b)
		fail(err)
	case "query":
		x := VectorQuery{Version: vqVersion, From: RecordsAt{ID: arg[0], Generation: *gen}, Field: *field, Metric: VectorMetric(*metric), K: *k, Mode: *mode, Recall: *recall,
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
			x.Vectors = []json.RawMessage{json.RawMessage(*vector)}
		}
		if *vectors != "" {
			err = c.questions(&x, *vectors, *round)
			fail(err)
		}
		err = c.query(&x, os.Stdout)
		fail(errors.Join(err, closeStore()))
		return
	}
	fail(errors.Join(err, closeStore()))
	b, err := json.MarshalIndent(out, "", "  ")
	fail(err)
	os.Stdout.Write(append(b, '\n'))
}
