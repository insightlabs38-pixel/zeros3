package main

// ---- queries ------------------------------------------------------------------------------------
//
// A question is one or many vectors, a metric, how many nearest rows (k), and optionally an expression over the other fields (section
// 16zz9). It goes to one generation, named with its commitment in the answer, and the answer says how it was found:
//
//	exact    every row that the expression selects was compared. The k rows are the nearest ones, ties by key. complete is true.
//	approx   an index of this generation's contents (section 16zz11) gave candidates. Distances shown are exact, but nearer rows may be missing.
//
// mode asks for one of them, or for auto: the index if one answers for exactly these contents and is expected to be good enough, and the exact
// way otherwise, which is always there. why says what was not used. So a missing, unfinished or lagging index costs time, never rows.
//
// Rows of an answer are read once each, in key order, whatever number of questions they answer, and only the selected fields are decoded.
//
// against asks the same of a second generation and says per question which rows came, went, or changed their distance.

import (
	"bytes"
	"cmp"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

const (
	vqVersion = 1
	vqMaxK    = 1 << 14
)

// VectorQuery is a request.
type VectorQuery struct {
	Version int               `json:"version"`
	From    RecordsAt         `json:"from"`
	Field   string            `json:"field"`
	Metric  VectorMetric      `json:"metric,omitempty"`  // l2sq (none: this), cosine, ip
	Vectors []json.RawMessage `json:"vectors,omitempty"` // the questions, as the field's values are in JSON,
	Like    []json.RawMessage `json:"like,omitempty"`    // or keys of rows whose vectors are the questions; such a row is not in its own answer
	K       int               `json:"k"`
	Where   *QueryExpr        `json:"where,omitempty"`
	Select  []string          `json:"select,omitempty"` // none: all but the vectors
	Mode    string            `json:"mode,omitempty"`   // auto (none: this), exact, approx
	Recall  float64           `json:"recall,omitempty"` // auto, approx: the share of the true k that is wanted, as measured on this index
	Effort  int               `json:"effort,omitempty"` // approx: how wide the index is searched, instead of recall
	Index   string            `json:"index,omitempty"`  // approx: this one
	Against uint64            `json:"against,omitempty"`
	Explain bool              `json:"explain,omitempty"`
}

// VectorFound says how an answer was found.
type VectorFound struct {
	Mode     string   `json:"mode"`     // exact or approx
	Complete bool     `json:"complete"` // no nearer row that the expression selects is missing
	Index    string   `json:"index,omitempty"`
	Effort   int      `json:"effort,omitempty"`
	Recall   float64  `json:"recall_measured,omitempty"` // of the index at this effort, on the questions it was tuned with
	Why      []string `json:"why,omitempty"`
	Widened  int      `json:"widened,omitempty"`       // auto: questions whose answer still changed when it was looked for four times as wide, and were asked on
	Instead  int      `json:"exact_instead,omitempty"` // and those among them that were answered exactly in the end
	Compared int64    `json:"compared"`                // distances computed, over all questions
	Rows     int      `json:"rows_fetched"`
	FindMS   float64  `json:"find_ms"`
	FetchMS  float64  `json:"fetch_ms"`
}

// VectorMoved says what a second generation answers otherwise: Came are in its answer alone, Went in that of from alone.
type VectorMoved struct {
	Same int         `json:"same"` // in both, at the same distance
	Came []VectorHit `json:"came,omitempty"`
	Went []VectorHit `json:"went,omitempty"`
	Far  []VectorHit `json:"moved,omitempty"` // in both, at another distance: the one in the second
}

// VectorAnswers has the hits of each question, nearest first.
type VectorAnswers struct {
	Root    RecordsAt     `json:"from"`
	Field   string        `json:"field"`
	Metric  VectorMetric  `json:"metric"`
	Hits    [][]VectorHit `json:"hits,omitempty"`
	Stats   VectorFound   `json:"stats"`
	Against *RecordsAt    `json:"against,omitempty"`
	Moved   []VectorMoved `json:"moved,omitempty"`
	AgStats *VectorFound  `json:"against_stats,omitempty"`
}

// vqIndex is an index that answers for the generation in question.
type vqIndex interface {
	name() string
	// search gives up to k rows, nearest first, with exact distances.
	search(ctx context.Context, ask []byte, k, effort int) (hits []VectorCandidate, compared int64, complete bool, err error)
	// within is search for many questions among the rows that an expression selects.
	within(ctx context.Context, asks [][]byte, k, effort int, where *QueryExpr) (hits [][]VectorCandidate, compared int64, complete bool, err error)
	// tuned is what was measured of it.
	tuned() []VectorRecall
	close()
}

func (q *VectorQuery) check() error {
	switch {
	case q.Version != vqVersion:
		return vlErr("version %d (this build speaks %d)", q.Version, vqVersion)
	case !validSnapshotUUID(q.From.ID) || !rootCommitment(q.From.Commitment):
		return vlErr("from names a collection")
	case q.K < 1 || q.K > vqMaxK:
		return vlErr("k is 1 to %d", vqMaxK)
	case (len(q.Vectors) == 0) == (len(q.Like) == 0):
		return vlErr("either vectors or like")
	case len(q.Vectors)+len(q.Like) > vecQueriesMax || (len(q.Vectors)+len(q.Like))*q.K > vecHitsMax:
		return vlErr("at most %d questions, and %d rows in all answers", vecQueriesMax, vecHitsMax)
	case q.Mode != "" && q.Mode != "auto" && q.Mode != "exact" && q.Mode != "approx":
		return vlErr("mode is auto, exact or approx")
	case !(q.Recall >= 0 && q.Recall <= 1) || q.Effort < 0 || q.Recall > 0 && q.Effort > 0:
		return vlErr("recall is from 0 to 1, or an effort is given instead")
	case q.Mode == "exact" && (q.Recall > 0 || q.Effort > 0 || q.Index != ""):
		return vlErr("an exact answer has no recall, effort or index")
	}
	return nil
}

// VectorsQuery answers q.
func (s *Store) VectorsQuery(ctx context.Context, q *VectorQuery) (*VectorAnswers, error) {
	if err := q.check(); err != nil {
		return nil, err
	}
	a, err := s.vqOpen(q, q.From)
	if err != nil {
		return nil, err
	}
	defer a.t.Close()
	out := &VectorAnswers{Root: a.at, Field: q.Field, Metric: a.metric, Hits: make([][]VectorHit, max(len(q.Vectors), len(q.Like)))}
	// The questions are those of from, for both generations.
	asks, self, err := a.questions(q)
	if err != nil {
		return nil, err
	}
	hits, err := a.find(ctx, q, asks, self, &out.Stats)
	if err != nil || q.Explain {
		return out, err
	}
	if out.Hits, err = a.fetch(q, hits, &out.Stats); err != nil || q.Against == 0 {
		return out, err
	}
	b, err := s.vqOpen(q, RecordsAt{ID: q.From.ID, Generation: q.Against})
	if err != nil {
		return nil, err
	}
	defer b.t.Close()
	out.Against, out.AgStats = &b.at, &VectorFound{}
	other, err := b.find(ctx, q, asks, self, out.AgStats)
	if err != nil {
		return nil, err
	}
	out.Moved = make([]VectorMoved, len(asks))
	came := make([][]VectorCandidate, len(asks)) // rows of the second answer that the first has not, or at another distance
	for i := range asks {
		m := &out.Moved[i]
		was, is := map[string]float64{}, map[string]bool{}
		for _, h := range hits[i] {
			was[h.Tuple] = h.Distance
		}
		for _, h := range other[i] {
			is[h.Tuple] = true
			if d, ok := was[h.Tuple]; ok && d == h.Distance {
				m.Same++
			} else {
				came[i] = append(came[i], h)
			}
		}
		for j, h := range hits[i] {
			if !is[h.Tuple] {
				m.Went = append(m.Went, out.Hits[i][j])
			}
		}
	}
	rows, err := b.fetch(q, came, out.AgStats)
	if err != nil {
		return nil, err
	}
	for i := range came {
		for j, h := range came[i] {
			if slices.ContainsFunc(hits[i], func(x VectorCandidate) bool { return x.Tuple == h.Tuple }) {
				out.Moved[i].Far = append(out.Moved[i].Far, rows[i][j])
			} else {
				out.Moved[i].Came = append(out.Moved[i].Came, rows[i][j])
			}
		}
	}
	return out, nil
}

// vqAt is one generation with what a request asks of it.
type vqAt struct {
	s      *Store
	t      *TypedReader
	at     RecordsAt
	field  *TypedField
	metric VectorMetric
}

func (s *Store) vqOpen(q *VectorQuery, at RecordsAt) (*vqAt, error) {
	t, err := s.TypedOpen(at.ID, at.Generation)
	if err != nil {
		return nil, err
	}
	a := &vqAt{s: s, t: t, at: RecordsAt{at.ID, t.rd.root.Gen, hex.EncodeToString(t.rd.root.commit[:])}}
	if err = composeCommitment(at.Commitment, t.rd.root.commit); err != nil {
		err = fmt.Errorf("%w: from %s: %v", errRecordsConflict, at, err)
	}
	if err == nil {
		a.metric = cmp.Or(q.Metric, "l2sq")
		err = a.metric.check()
	}
	if err == nil {
		a.field, err = t.vectorField(q.Field)
	}
	if err != nil {
		t.Close()
		return nil, err
	}
	return a, nil
}

// questions gives the vectors of a request, and for those of rows the tuples of these.
func (a *vqAt) questions(q *VectorQuery) (asks [][]byte, self []string, err error) {
	for i, raw := range q.Vectors {
		v, err := a.field.Type.parse(raw)
		if err == nil && v.State != TypedPresent {
			err = vlErr("null is no vector")
		}
		if err != nil {
			return nil, nil, fmt.Errorf("question %d: %w", i, err)
		}
		asks = append(asks, v.B)
	}
	for _, raw := range q.Like {
		key, err := a.t.schema.keyJSON(raw)
		if err != nil {
			return nil, nil, err
		}
		r, ok, err := a.t.Get(key, []string{q.Field}, false)
		if err != nil {
			return nil, nil, err
		}
		if !ok || r.Values[0].State != TypedPresent {
			return nil, nil, fmt.Errorf("%w: %s, with a vector", errNoSuchRecord, raw)
		}
		asks, self = append(asks, bytes.Clone(r.Values[0].B)), append(self, r.tuple)
	}
	return asks, self, nil
}

// find gives the rows nearest to each question, nearest first.
func (a *vqAt) find(ctx context.Context, q *VectorQuery, asks [][]byte, self []string, st *VectorFound) ([][]VectorCandidate, error) {
	began := time.Now()
	defer func() { st.FindMS = float64(time.Since(began).Microseconds()) / 1000 }()
	k := q.K + b2i(self != nil) // a row finds itself first
	hits, err := a.byIndex(ctx, q, asks, k, st)
	if err != nil {
		return nil, err
	}
	if st.Mode == "" {
		if q.Mode == "approx" {
			return nil, fmt.Errorf("%w: no vector index of %s answers for it: %s", errIndexStale, a.at, strings.Join(st.Why, "; "))
		}
		if st.Mode, st.Complete = "exact", true; !q.Explain {
			if hits, err = a.scan(ctx, q.Where, asks, k, &st.Compared); err != nil {
				return nil, err
			}
		}
	}
	for i := range hits {
		if self != nil {
			hits[i] = slices.DeleteFunc(hits[i], func(h VectorCandidate) bool { return h.Tuple == self[i] })
		}
		hits[i] = hits[i][:min(len(hits[i]), q.K)]
	}
	return hits, nil
}

// byIndex answers by an index if the request allows it and one is good for it; else st.Mode stays empty and st.Why says why.
func (a *vqAt) byIndex(ctx context.Context, q *VectorQuery, asks [][]byte, k int, st *VectorFound) ([][]VectorCandidate, error) {
	if q.Mode == "exact" {
		return nil, nil
	}
	l, why, err := vqIndexes(a, q)
	defer func() {
		for _, x := range l {
			x.close()
		}
	}()
	if st.Why = why; err != nil {
		return nil, err
	}
	for _, x := range l {
		effort, measured, no := vqEffort(x.tuned(), q, q.K)
		if k > nearMaxK {
			no = fmt.Sprintf("k is more than %d", nearMaxK-1)
		}
		if no != "" {
			st.Why = append(st.Why, x.name()+": "+no)
			continue
		}
		st.Mode, st.Index, st.Effort, st.Recall = "approx", x.name(), effort, measured
		if q.Explain {
			return nil, nil
		}
		if q.Where != nil {
			hits, n, complete, err := x.within(ctx, asks, k, effort, q.Where)
			st.Compared, st.Complete, st.Recall = st.Compared+n, complete, 0 // it was measured without an expression
			return hits, err
		}
		hits := make([][]VectorCandidate, len(asks))
		settle := q.Mode != "approx" && q.Effort == 0
		if settle {
			effort = max(effort, vqSettle)
		}
		var compared, whole, widened, instead atomic.Int64
		err := vqEach(len(asks), true, func(i int) error {
			l, n, complete, err := x.search(ctx, asks[i], k, effort)
			compared.Add(n)
			for e, steps := 4*effort, 0; err == nil && settle && !complete; e, steps = 4*e, steps+1 {
				was := l
				l, n, complete, err = x.search(ctx, asks[i], k, min(e, recScanMax))
				if compared.Add(n); err != nil || complete || slices.Equal(was, l) {
					break
				}
				if steps == 0 {
					widened.Add(1)
				}
				if 4*n > a.t.rd.root.Rows { // the next step costs what all rows do
					instead.Add(1)
					var all [][]VectorCandidate
					if all, err = a.scan(ctx, nil, asks[i:i+1], k, &n); err == nil {
						l, complete = all[0], true
						compared.Add(a.t.rd.root.Rows)
					}
					break
				}
			}
			hits[i] = l
			whole.Add(int64(b2i(complete)))
			return err
		})
		if err != nil {
			return nil, err
		}
		st.Compared, st.Complete = st.Compared+compared.Load(), whole.Load() == int64(len(asks))
		st.Widened, st.Instead = int(widened.Load()), int(instead.Load())
		return hits, nil
	}
	return nil, nil
}

// fetch reads the rows of all hits once, in key order.
func (a *vqAt) fetch(q *VectorQuery, hits [][]VectorCandidate, st *VectorFound) ([][]VectorHit, error) {
	began := time.Now()
	defer func() { st.FetchMS = float64(time.Since(began).Microseconds()) / 1000 }()
	defer a.s.beginRead()()
	t := a.t
	want := q.Select
	if want == nil {
		for i := range t.schema.Fields {
			if &t.schema.Fields[i] != a.field {
				want = append(want, t.schema.Fields[i].Name)
			}
		}
	}
	c, err := t.pick(want, false)
	if err != nil {
		return nil, err
	}
	c.seek = map[int]*recSeek{}
	rows := map[string]json.RawMessage{}
	var tuples []string
	for _, l := range hits {
		for _, h := range l {
			if _, ok := rows[h.Tuple]; !ok {
				rows[h.Tuple] = nil
				tuples = append(tuples, h.Tuple)
			}
		}
	}
	slices.Sort(tuples)
	at := a.s.recSeeker(t.rd.root.tree)
	var r TypedRow
	for _, tuple := range tuples {
		raw, err := at.row(typedPartRow + tuple)
		if err != nil {
			return nil, err
		}
		if raw == nil {
			return nil, fmt.Errorf("%w: an index names row %s, which is not there", errIndexCorrupt, t.schema.keyText(tuple))
		}
		if err := c.row(typedPartRow+tuple, raw, &r); err != nil {
			return nil, err
		}
		rows[tuple] = c.rowJSON(nil, &r)
	}
	st.Rows += len(tuples)
	out := make([][]VectorHit, len(hits))
	for i, l := range hits {
		out[i] = make([]VectorHit, len(l))
		for j, h := range l {
			out[i][j] = VectorHit{json.RawMessage(t.schema.keyText(h.Tuple)), h.Distance, rows[h.Tuple]}
		}
	}
	return out, nil
}

// ---- what an index is worth, measured ------------------------------------------------------------
//
// How many of the true nearest rows an approximate search finds depends on the vectors, so it is measured on them: questions are
// answered exactly and by the index at growing efforts. A query that wants a recall gets the least effort whose measured mean, less two
// standard errors, reaches it; if none does, it is answered exactly. The promise is a mean over questions like those of the measurement, not
// of each question: the worst tenth is in the table too, and mode exact is there for who needs all.
//
// A question unlike those finds less. With the means of two rows as questions an index that had measured 0.99 found 0.74, and nothing in such a
// question or the distances of its answer gives it away (DF251 raw/lab.txt). What does is its answer: it changes when it is looked for
// wider. So mode auto asks again, four times as wide, until the answer stays the same, and asks the rows when going on would cost as much. Those
// means then find 0.92 to 0.99, noise 0.98: near the promise, still not a guarantee. Mode approx and a named effort are taken as they are.

// VectorRecall is one line of such a table.
type VectorRecall struct {
	K         int     `json:"k"`
	Effort    int     `json:"effort"`
	Questions int     `json:"questions"`
	Recall    float64 `json:"recall"`       // the mean share of the true k that was found
	Least     float64 `json:"recall_least"` // the mean less two standard errors
	Tenth     float64 `json:"recall_tenth"` // what nine of ten questions reach
	Compared  float64 `json:"compared"`     // distances per question
	Micros    float64 `json:"micros"`       // per question, on the machine that measured
}

const vqRecall = 0.95 // wanted when a request says nothing

var vqSettle = 64 // the least effort that mode auto begins with; a variable for tests

// vqEffort chooses an effort; no says why there is none.
func vqEffort(l []VectorRecall, q *VectorQuery, k int) (effort int, recall float64, no string) {
	want := cmp.Or(q.Recall, vqRecall)
	best := -1
	for i, x := range l {
		if q.Effort > 0 {
			if x.Effort <= q.Effort && x.K >= min(k, x.K) && (best < 0 || x.Effort > l[best].Effort) {
				best = i
			}
		} else if x.K >= k && x.Least >= want && (best < 0 || x.Effort < l[best].Effort) {
			best = i
		}
	}
	switch {
	case q.Effort > 0 && best >= 0 && l[best].Effort == q.Effort:
		return q.Effort, l[best].Recall, ""
	case q.Effort > 0:
		return q.Effort, 0, ""
	case best >= 0:
		return l[best].Effort, l[best].Recall, ""
	case len(l) == 0:
		return 0, 0, "its recall was not measured (vectors tune), and the request names no effort"
	}
	return 0, 0, fmt.Sprintf("no effort that was measured gives a recall of %g at k %d", want, k)
}

// vqMeasure fills such a table for an index from true answers (of at least k hits where there are so many rows), until no row is missing or a
// question compares more than most vectors.
func vqMeasure(ctx context.Context, x vqIndex, asks [][]byte, self []string, truth [][]VectorCandidate, k int, efforts []int, most int64) (out []VectorRecall, err error) {
	for _, e := range efforts {
		shares := make([]float64, 0, len(asks))
		r := VectorRecall{K: k, Effort: e, Questions: len(asks)}
		began := time.Now()
		for i, v := range asks {
			hits, n, _, err := x.search(ctx, v, k+b2i(self != nil), e)
			if err != nil {
				return nil, err
			}
			r.Compared += float64(n)
			want := truth[i]
			if self != nil { // a row finds itself: that says nothing
				other := func(h VectorCandidate) bool { return h.Tuple == self[i] }
				hits, want = slices.DeleteFunc(hits, other), slices.DeleteFunc(slices.Clone(want), other)
			}
			want = want[:min(k, len(want))]
			if len(want) == 0 {
				shares = append(shares, 1)
				continue
			}
			far := want[len(want)-1].Distance // rows at the distance of the last are as good as it
			got := 0
			for _, h := range hits {
				got += b2i(h.Distance <= far)
			}
			shares = append(shares, float64(min(got, len(want)))/float64(len(want)))
		}
		n := float64(len(asks))
		r.Micros, r.Compared = float64(time.Since(began).Microseconds())/n, r.Compared/n
		sum, sq := 0.0, 0.0
		for _, v := range shares {
			sum += v
		}
		r.Recall = sum / n
		for _, v := range shares {
			sq += (v - r.Recall) * (v - r.Recall)
		}
		// Few questions that all succeed prove little: one more that failed is added (the rule of succession).
		sq += r.Recall * r.Recall
		r.Least = max(0, r.Recall*n/(n+1)-2*math.Sqrt(sq/n/(n+1)))
		slices.Sort(shares)
		r.Tenth = shares[len(shares)/10]
		if out = append(out, r); r.Recall == 1 || r.Compared > float64(most) {
			break
		}
	}
	return out, nil
}
