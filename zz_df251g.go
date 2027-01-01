package main

// ---- graphs and vectors for section 16zz12 ----------------------------------------------------------

import (
	"cmp"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

// nearTyped measures rows by a field of section 16zz10.
type nearTyped struct {
	t     *TypedReader
	field string
	m     VectorMetric
	q     []byte
}

func nearTypedOf(r *nearRun, t *TypedReader, field *tqField) (nearVectors, error) {
	v, err := field.Type.parse(r.q.Vector)
	if err == nil && v.State != TypedPresent {
		err = errors.New("null is no vector")
	}
	if err == nil {
		_, err = NewVectorProbe(field.Type, VectorMetric(r.q.Metric), v.B)
	}
	if err != nil {
		return nil, tqErr("the vector: %v", err)
	}
	return &nearTyped{t, field.Name, VectorMetric(r.q.Metric), v.B}, nil
}

func (x *nearTyped) best(ctx context.Context, keys []string, k int) (found []nearFound, measured, without int64, err error) {
	q := &VectorSearch{Field: x.field, Metric: x.m, Queries: [][]byte{x.q}, K: k}
	if keys != nil {
		q.Only = make([]string, len(keys))
		for i, s := range keys {
			q.Only[i] = s[len(typedPartRow):]
		}
	}
	l, st, err := x.t.Nearest(ctx, q)
	if err != nil {
		return nil, 0, 0, err
	}
	for _, c := range l[0] {
		found = append(found, nearFound{c.Distance, typedPartRow + c.Tuple})
	}
	without = st.NoVector + st.NoDirection
	if measured = st.Vectors - st.NoDirection; keys == nil {
		without = x.t.rd.root.Rows - measured
	}
	return found, measured, without, nil
}

// nearAnn walks a vector index for one question.
type nearAnn struct {
	r    *AnnReader
	dist func(vs []uint32, out []float64) error
	part string
	own  bool // Close closes r
}

// annQuestion is a question as the codes of an index take it.
func annQuestion(t TypedType, b []byte) []float32 {
	out := make([]float32, t.Dim)
	for i := range out {
		out[i] = float32(t.vecElem(b, i))
	}
	return out
}

// annUsable opens the vector indexes that answer for the generation of a typed collection, a field and a metric: id, or ("") any. why says
// what the others lack.
func (s *Store) annUsable(t *TypedReader, field *TypedField, metric VectorMetric, id string) (out []*AnnReader, why []string, err error) {
	l, err := s.AnnList(t.rd.root.ID)
	if err != nil {
		return nil, nil, err
	}
	if id != "" {
		l = slices.DeleteFunc(l, func(r *RecordsRoot) bool { return r.ID != id })
	}
	for _, root := range l {
		x, err := s.AnnFor(root.ID, t.rd.root)
		switch {
		case errors.Is(err, errAnnStale) || errors.Is(err, errNoSuchRecords) || errors.Is(err, errNoAnn):
			why = append(why, root.ID+": no generation of it answers for this generation of the source")
			continue
		case err != nil:
			return out, why, err
		}
		if d := x.Def(); d.Field.ID != field.ID || d.Field.Type != field.Type.String() || d.Metric != string(metric) {
			if why = append(why, fmt.Sprintf("%s: it is of field %q by %s", root.ID, d.Field.Path, d.Metric)); true {
				x.Close()
				continue
			}
		}
		out = append(out, x)
	}
	if len(l) == 0 {
		why = append(why, "there is no index of vectors")
	}
	return out, why, nil
}

func nearAnnOf(r *nearRun, field *tqField) (nearGraph, string, error) {
	x, ok := r.by.(*nearTyped)
	if !ok {
		return nil, "there is no index of vectors: one is of a field of that type", nil
	}
	f, _ := x.t.schema.Field(field.Name)
	l, why, err := r.rd.s.annUsable(x.t, f, x.m, r.q.Graph)
	for i := range l {
		if i > 0 {
			l[i].Close()
		}
	}
	if err != nil || len(l) == 0 {
		return nil, strings.Join(why, "; "), err
	}
	g, err := nearAnnFor(l[0], f, x.q)
	if err != nil {
		l[0].Close()
		return nil, "", err
	}
	g.own = true
	return g, "", nil
}

func nearAnnFor(r *AnnReader, f *TypedField, q []byte) (*nearAnn, error) {
	d, err := r.Measure(annQuestion(f.Type, q))
	return &nearAnn{r: r, dist: d, part: typedPartRow}, err
}

func (x *nearAnn) nodes() int                 { return x.r.Nodes() }
func (x *nearAnn) entries() ([]uint32, error) { return x.r.Entries(), nil }
func (x *nearAnn) links(of []uint32, each func(int, []uint32) error) error {
	var err error
	i := 0
	return cmp.Or(x.r.Links(of, func(_ uint32, l []uint32) {
		if err == nil {
			err = each(i, l)
		}
		i++
	}), err)
}

func (x *nearAnn) keys(of []uint32, out []string) error {
	l, live, err := x.r.Tuples(of)
	if err != nil {
		return err
	}
	for i := range l {
		if out[i] = ""; live[i] {
			out[i] = x.part + l[i]
		}
	}
	return nil
}

func (x *nearAnn) node(key string) (uint32, bool, error) {
	return x.r.Node(strings.TrimPrefix(key, x.part))
}
func (x *nearAnn) measure(of []uint32, out []float64) (bool, error) {
	return false, x.dist(of, out)
}

func (x *nearAnn) Close() error {
	if !x.own {
		return nil
	}
	return x.r.Close()
}

// ---- an index for queries of this section ---------------------------------------------------------------

// vqAnn answers by a vector index.
type vqAnn struct {
	a      *vqAt
	r      *AnnReader
	report vectorReport
}

func (x *vqAnn) name() string { return volKey(x.r.rd.root.ID, x.r.rd.root.Gen) }
func (x *vqAnn) close()       { x.r.Close() }
func (x *vqAnn) tuned() []VectorRecall {
	if x.report.Built != x.r.State().Built { // it was built again since
		return nil
	}
	return x.report.Table
}

func (x *vqAnn) search(ctx context.Context, ask []byte, k, effort int) ([]VectorCandidate, int64, bool, error) {
	a, err := x.r.Search(ctx, x.a.t.rd, AnnQuery{Vector: annQuestion(x.a.field.Type, ask), Value: ask, K: k, Effort: effort})
	if err != nil {
		return nil, 0, false, err
	}
	out := make([]VectorCandidate, len(a.Hits))
	for i, h := range a.Hits {
		out[i] = VectorCandidate{h.Key, h.Distance}
	}
	return out, int64(a.Compared + a.Read), a.Complete, nil
}

// within answers questions that share an expression (section 16zz12): its rows are found once.
func (x *vqAnn) within(ctx context.Context, asks [][]byte, k, effort int, where *QueryExpr) (out [][]VectorCandidate, compared int64, complete bool, err error) {
	a := x.a
	raw := func(b []byte) json.RawMessage { v, _ := json.Marshal(b); return v }
	q := &RecordsNearest{Version: nearVersion, From: a.at, Near: a.field.Name, Vector: raw(asks[0]), Metric: string(a.metric), K: k, Where: where, Approximate: true, Effort: effort}
	base, done, err := a.s.nearOpen(q)
	if err != nil {
		return nil, 0, false, err
	}
	defer done()
	defer a.s.beginRead()()
	out = make([][]VectorCandidate, len(asks))
	var n atomic.Int64
	var some atomic.Bool
	one := func(r *nearRun, i int) error {
		r.by = &nearTyped{a.t, a.field.Name, a.metric, asks[i]}
		g, err := nearAnnFor(x.r, a.field, asks[i])
		if err != nil {
			return err
		}
		found, err := r.walk(ctx, g)
		if err != nil {
			return err
		}
		if found != nil { // estimated until here
			keys := make([]string, len(found))
			for j := range found {
				keys[j] = found[j].key
			}
			slices.Sort(keys)
			some.Store(true)
			if found, _, _, err = r.by.best(ctx, keys, k); err == nil && len(found) < min(k, len(keys)) {
				err = fmt.Errorf("%w: a row that an index names has no vector", errIndexCorrupt)
			}
			n.Add(int64(len(keys)))
		} else {
			found, err = r.exact(ctx)
		}
		n.Add(r.res.Stats.Walked + r.res.Stats.Measured)
		out[i] = make([]VectorCandidate, len(found))
		for j, f := range found {
			out[i][j] = VectorCandidate{f.key[len(typedPartRow):], f.d}
		}
		slices.SortFunc(out[i], VectorCandidate.cmp)
		return err
	}
	if err := one(base, 0); err != nil {
		return nil, 0, false, err
	}
	err = vqEach(len(asks)-1, base.set != nil || base.keys != nil, func(i int) error {
		r := *base // the rows that were found stay, and nothing else of the plan is used any more
		r.b, r.res.Stats = tqBatch{}, NearestStats{}
		return one(&r, i+1)
	})
	return out, n.Load(), !some.Load(), err
}

// vqEach calls fn for 0 to n-1, several at a time if many says so, and returns the error of the least.
func vqEach(n int, many bool, fn func(int) error) error {
	workers := 1
	if many {
		workers = min(n, runtime.GOMAXPROCS(0))
	}
	errs := make([]error, n)
	var next atomic.Int64
	var wg sync.WaitGroup
	for range max(workers, 1) {
		wg.Go(func() {
			for {
				i := int(next.Add(1)) - 1
				if i >= n {
					return
				}
				if errs[i] = fn(i); errs[i] != nil {
					next.Store(int64(n))
				}
			}
		})
	}
	wg.Wait()
	return cmp.Or(errs...)
}

// scan is the exact answer (section 16zz10).
func (a *vqAt) scan(ctx context.Context, where *QueryExpr, asks [][]byte, k int, n *int64) ([][]VectorCandidate, error) {
	x := &VectorSearch{Field: a.field.Name, Metric: a.metric, Queries: asks, K: k}
	if where != nil {
		set, err := a.selected(ctx, where)
		if err != nil {
			return nil, err
		}
		x.Only = set
	}
	out, st, err := a.t.Nearest(ctx, x)
	*n += st.Vectors * int64(len(asks))
	return out, err
}

// selected gives the tuples of the rows that an expression selects, ascending.
func (a *vqAt) selected(ctx context.Context, where *QueryExpr) ([]string, error) {
	out := []string{}
	_, err := a.s.RecordsQuery(ctx, &RecordsQuery{Version: tqVersion, From: a.at, Where: where, each: func(l []string, sel []int32) error {
		for _, i := range sel {
			out = append(out, strings.TrimPrefix(l[i], typedPartRow))
		}
		return nil
	}}, nil)
	slices.Sort(out)
	return out, err
}

// vqIndexes opens the indexes that may answer a query; a variable for tests.
var vqIndexes = func(a *vqAt, q *VectorQuery) (out []vqIndex, why []string, err error) {
	l, why, err := a.s.annUsable(a.t, a.field, a.metric, q.Index)
	for _, r := range l {
		x := &vqAnn{a: a, r: r}
		if out = append(out, x); err == nil {
			x.report, err = vectorReportOf(r)
		}
	}
	return out, why, err
}

// ---- the life of an index -------------------------------------------------------------------------------
//
// An index of vectors is a derived collection (section 16zz11). Here it is made, measured, looked at, brought to another generation, made anew
// and taken away. What is measured of it stays with it (AnnSetReport), over refreshes until it is built again, and then it is measured anew.

// vectorReport is what an index keeps of its measurement.
type vectorReport struct {
	Version   int            `json:"version"`
	Source    IndexBinding   `json:"source"` // the generation it was measured on
	Built     int            `json:"built"`  // AnnState.Built then
	Questions string         `json:"questions"`
	Table     []VectorRecall `json:"table"`
	Wanted    VectorTune     `json:"tune"`
}

func vectorReportOf(r *AnnReader) (v vectorReport, err error) {
	b, err := r.Report()
	if err != nil || b == nil {
		return v, err
	}
	if json.Unmarshal(b, &v) != nil || v.Version != 1 { // of another program: it says nothing here
		return vectorReport{}, nil
	}
	return v, nil
}

// VectorTune says how an index is measured.
type VectorTune struct {
	K       int               `json:"k,omitempty"`       // none: 10
	Sample  int               `json:"sample,omitempty"`  // rows whose vectors are the questions (none: 200), each without itself
	Vectors []json.RawMessage `json:"vectors,omitempty"` // or these, as an application asks them
	Efforts []int             `json:"efforts,omitempty"` // none: from 16 on, each twice the one before, until hardly a row is missing
}

// VectorIndexBuild is a request for an index.
type VectorIndexBuild struct {
	Field   string       `json:"field"`
	Metric  VectorMetric `json:"metric,omitempty"`
	Gen     uint64       `json:"generation,omitempty"`
	Degree  int          `json:"degree,omitempty"`
	Effort  int          `json:"build_effort,omitempty"`
	Bits    int          `json:"bits,omitempty"`
	Tune    VectorTune   `json:"tune,omitzero"`
	Without bool         `json:"without_measure,omitempty"`
}

// VectorIndexStatus says what an index is, and what it answers for.
type VectorIndexStatus struct {
	ID         string         `json:"id"`
	Of         string         `json:"of"` // its source
	Generation uint64         `json:"generation"`
	Ready      bool           `json:"ready"` // false: a build that was interrupted; refresh makes it
	Field      string         `json:"field"`
	Metric     string         `json:"metric"`
	Source     uint64         `json:"source_generation"` // that it was made from
	Head       bool           `json:"answers_head"`
	Answers    []uint64       `json:"answers,omitempty"` // the generations of its source, now there, that one of its own answers for
	Rows       int64          `json:"rows"`
	Dead       int            `json:"dead"`
	Tail       int            `json:"tail"` // rows that are not in the graph yet
	Bytes      int64          `json:"bytes"`
	Measured   bool           `json:"measured"`
	Recall     []VectorRecall `json:"recall,omitempty"`
	Def        VectorIndexDef `json:"definition"`
}

// VectorIndexes gives the state of the vector indexes of a collection.
func (s *Store) VectorIndexes(source string) ([]VectorIndexStatus, error) {
	gens, err := s.RecordsGenerations(source)
	if err != nil {
		return nil, err
	}
	l, err := s.AnnList(source)
	if err != nil {
		return nil, err
	}
	out := []VectorIndexStatus{}
	for _, root := range l {
		x, err := s.vectorIndex(root, source, gens)
		if errors.Is(err, errNoSuchRecords) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, *x)
	}
	return out, nil
}

func (s *Store) vectorIndex(root *RecordsRoot, source string, gens []uint64) (*VectorIndexStatus, error) {
	rd, err := s.RecordsOpen(root.ID, root.Gen)
	if err != nil {
		return nil, err
	}
	defer rd.Close()
	p, st, err := annHead(rd)
	if err != nil {
		return nil, err
	}
	x := &VectorIndexStatus{ID: root.ID, Of: p.def.Source, Generation: root.Gen, Ready: st.Complete, Field: p.def.Field.Path, Metric: p.def.Metric, Source: st.Gen, Rows: st.Rows, Dead: st.Dead,
		Tail: st.Vertices - st.Linked, Bytes: root.KeyBytes + root.ValueBytes, Def: p.def}
	report, err := vectorReportOf(&AnnReader{rd: rd})
	if err != nil {
		return nil, err
	}
	x.Measured, x.Recall = report.Table != nil && report.Built == st.Built, report.Table
	have := map[string]bool{}
	own, err := s.RecordsGenerations(root.ID)
	if err != nil {
		return nil, err
	}
	for _, g := range own {
		if r, err := s.RecordsRootAt(root.ID, g); err == nil {
			if b, ready, ok := annNoteParse(r.Note); ok && ready {
				have[b.Contents] = true
			}
		}
	}
	for _, g := range gens {
		if r, err := s.RecordsRootAt(source, g); err == nil && have[hex.EncodeToString(r.tree.sum[:])] {
			x.Answers = append(x.Answers, g)
			x.Head = g == gens[len(gens)-1]
		}
	}
	return x, nil
}

// VectorIndexCreate makes an index, and measures it.
func (s *Store) VectorIndexCreate(ctx context.Context, source string, q *VectorIndexBuild) (*VectorIndexStatus, error) {
	t, err := s.TypedOpen(source, q.Gen)
	if err != nil {
		return nil, err
	}
	defer t.Close()
	f, err := t.vectorField(q.Field)
	if err == nil && f.Type.Kind != TypedVector {
		err = vlErr("field %q is %s: an index is of a dense field", q.Field, f.Type)
	}
	if err == nil {
		err = q.Tune.check(f)
	}
	if err != nil {
		return nil, err
	}
	if _, is := vlOf(t.rd.root); is {
		return nil, vlErr("%s is the stage of a load", source)
	}
	res, err := s.AnnCreate(VectorIndexDef{Source: source, Field: IndexField{Path: q.Field}, Metric: string(q.Metric), Degree: q.Degree, Effort: q.Effort, Bits: q.Bits}, AnnRefreshOptions{Gen: t.rd.root.Gen})
	if err != nil {
		return nil, err
	}
	if !q.Without {
		if err := s.vectorMeasure(ctx, res.ID, t, q.Tune); err != nil {
			return nil, fmt.Errorf("index %s is made, but not measured: %w", res.ID, err)
		}
	}
	return s.vectorIndexAt(res.ID, source)
}

func (s *Store) vectorIndexAt(id, source string) (*VectorIndexStatus, error) {
	gens, err := s.RecordsGenerations(source)
	if err != nil {
		return nil, err
	}
	root, err := s.RecordsRootAt(id, 0)
	if err != nil {
		return nil, err
	}
	return s.vectorIndex(root, source, gens)
}

// vectorIndexSource is the source of a vector index, and how it was measured.
func (s *Store) vectorIndexSource(id string) (source string, report vectorReport, built int, err error) {
	rd, err := s.RecordsOpen(id, 0)
	if err != nil {
		return "", report, 0, err
	}
	defer rd.Close()
	p, st, err := annHead(rd)
	if err == nil {
		report, err = vectorReportOf(&AnnReader{rd: rd})
	}
	if err != nil {
		return "", report, 0, err
	}
	return p.def.Source, report, st.Built, nil
}

// VectorIndexRefresh brings an index to a generation of its source (0: the head), or builds it anew. It is measured again if it was built again
// and had been measured.
func (s *Store) VectorIndexRefresh(ctx context.Context, id string, gen uint64, rebuild bool) (*VectorIndexStatus, error) {
	source, report, _, err := s.vectorIndexSource(id)
	if err != nil {
		return nil, err
	}
	t, err := s.TypedOpen(source, gen)
	if err != nil {
		return nil, err
	}
	defer t.Close()
	if err := s.vectorRefresh(ctx, id, t, rebuild, report); err != nil {
		return nil, err
	}
	return s.vectorIndexAt(id, source)
}

// vectorRefresh brings an index to the generation that t reads, of its source or of a stage of it.
func (s *Store) vectorRefresh(ctx context.Context, id string, t *TypedReader, rebuild bool, report vectorReport) error {
	res, err := s.AnnRefresh(id, AnnRefreshOptions{Source: t.rd.root.ID, Gen: t.rd.root.Gen, Rebuild: rebuild})
	if err != nil {
		return err
	}
	if res.How == "rebuilt" && report.Table != nil {
		return s.vectorMeasure(ctx, id, t, report.Wanted)
	}
	return nil
}

// VectorIndexMeasure measures an index on the head of its source, and keeps what it finds.
func (s *Store) VectorIndexMeasure(ctx context.Context, id string, q VectorTune) (*VectorIndexStatus, error) {
	source, _, _, err := s.vectorIndexSource(id)
	if err != nil {
		return nil, err
	}
	t, err := s.TypedOpen(source, 0)
	if err != nil {
		return nil, err
	}
	defer t.Close()
	if err := s.vectorMeasure(ctx, id, t, q); err != nil {
		return nil, err
	}
	return s.vectorIndexAt(id, source)
}

// VectorIndexDrop takes a vector index away; its source has nothing of it.
func (s *Store) VectorIndexDrop(id string) error {
	if _, _, _, err := s.vectorIndexSource(id); err != nil {
		return err
	}
	return s.RecordsDelete(id)
}

func (q *VectorTune) check(f *TypedField) error {
	if q.K < 0 || q.K > 1000 || q.Sample < 0 || q.Sample > vecQueriesMax || len(q.Vectors) > vecQueriesMax || len(q.Vectors) > 0 && q.Sample > 0 || len(q.Efforts) > 32 ||
		slices.ContainsFunc(q.Efforts, func(e int) bool { return e < 1 || e > recScanMax }) || !slices.IsSorted(q.Efforts) {
		return vlErr("an index is measured at a k of at most 1000, with a sample or vectors, at most %d, at ascending efforts", vecQueriesMax)
	}
	for i, raw := range q.Vectors {
		if v, err := f.Type.parse(raw); err != nil || v.State != TypedPresent {
			return fmt.Errorf("question %d: %w", i, cmp.Or(err, vlErr("null is no vector")))
		}
	}
	return nil
}

// vectorMeasure asks an index and the rows of the generation that t reads the same, and keeps the table with the index.
func (s *Store) vectorMeasure(ctx context.Context, id string, t *TypedReader, q VectorTune) error {
	r, err := s.AnnFor(id, t.rd.root)
	if err != nil {
		return err
	}
	defer r.Close()
	at, ok := t.schema.byID(r.Def().Field.ID)
	if !ok {
		return vlErr("the source has no field %d any more", r.Def().Field.ID)
	}
	f := &t.schema.Fields[at]
	if err := q.check(f); err != nil {
		return err
	}
	a := &vqAt{s: s, t: t, at: RecordsAt{t.rd.root.ID, t.rd.root.Gen, hex.EncodeToString(t.rd.root.commit[:])}, field: f, metric: VectorMetric(r.Def().Metric)}
	k := cmp.Or(q.K, 10)
	var asks [][]byte
	var self []string
	for _, raw := range q.Vectors {
		v, _ := f.Type.parse(raw)
		asks = append(asks, v.B)
	}
	questions := "given"
	if len(asks) == 0 {
		questions = "rows"
		if asks, self, err = a.sample(ctx, cmp.Or(q.Sample, 200)); err != nil {
			return err
		}
	}
	if len(asks) == 0 {
		return nil // no row has a vector
	}
	find := k + b2i(self != nil)
	var n int64
	truth, err := a.scan(ctx, nil, asks, find, &n)
	if err != nil {
		return err
	}
	efforts := q.Efforts
	for e := 16; len(q.Efforts) == 0 && e <= 4096; e *= 2 {
		efforts = append(efforts, e)
	}
	table, err := vqMeasure(ctx, &vqAnn{a: a, r: r}, asks, self, truth, k, efforts, t.rd.root.Rows/4)
	if err != nil {
		return err
	}
	for i := range table {
		table[i].K = k
	}
	b, err := json.Marshal(&vectorReport{Version: 1, Source: r.State().IndexBinding, Built: r.State().Built, Questions: questions, Table: table, Wanted: q})
	if err != nil {
		return err
	}
	if len(b) > annReportMax { // the questions are many: a build that follows takes rows
		q.Vectors = nil
		if b, err = json.Marshal(&vectorReport{Version: 1, Source: r.State().IndexBinding, Built: r.State().Built, Questions: questions, Table: table, Wanted: q}); err != nil {
			return err
		}
	}
	_, err = s.AnnSetReport(id, b)
	return err
}

// sample takes the vectors of about n rows, chosen by a hash of their keys.
func (a *vqAt) sample(ctx context.Context, n int) (asks [][]byte, tuples []string, err error) {
	type pick struct {
		h uint64
		b []byte
		t string
	}
	var l []pick
	far := func(x, y pick) int { return cmp.Or(cmp.Compare(x.h, y.h), strings.Compare(x.t, y.t)) }
	err = a.t.Vectors(ctx, a.field.Name, "", func(r *VectorRows) error {
		for i := range r.Len() {
			if a.metric == "cosine" && r.Norm(i) == 0 {
				continue
			}
			h := fnv.New64a()
			h.Write([]byte(r.Tuple(i)))
			x := pick{h: annMix(h.Sum64()), t: r.Tuple(i)}
			if len(l) == n && far(x, l[n-1]) >= 0 {
				continue
			}
			x.b = slices.Clone(r.Bytes(i))
			at, _ := slices.BinarySearchFunc(l, x, far)
			if l = slices.Insert(l, at, x); len(l) > n {
				l = l[:n]
			}
		}
		return nil
	})
	for _, x := range l {
		asks, tuples = append(asks, x.b), append(tuples, x.t)
	}
	return asks, tuples, err
}
