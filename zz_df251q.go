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
	"cmp"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

const (
	vqVersion = 1
	vqMaxK    = 1 << 14
	vqMaxAsk  = 1 << 12 // questions of one request
	vqMaxHits = 1 << 18 // rows of one answer, over all questions
)

// VectorQuery is a request.
type VectorQuery struct {
	Version int               `json:"version"`
	From    RecordsAt         `json:"from"`
	Field   string            `json:"field"`
	Metric  string            `json:"metric,omitempty"`  // l2 (none: this), cosine, ip
	Vectors [][]float32       `json:"vectors,omitempty"` // the questions,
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

// VectorStats says how an answer was found.
type VectorStats struct {
	Mode     string   `json:"mode"`     // exact or approx
	Complete bool     `json:"complete"` // no nearer row that the expression selects is missing
	Index    string   `json:"index,omitempty"`
	Effort   int      `json:"effort,omitempty"`
	Recall   float64  `json:"recall_measured,omitempty"` // of the index at this effort, on the questions it was tuned with
	Why      []string `json:"why,omitempty"`
	Compared int64    `json:"compared"` // distances computed, over all questions
	Rows     int      `json:"rows_fetched"`
	FindMS   float64  `json:"find_ms"`
	FetchMS  float64  `json:"fetch_ms"`
}

// VectorHit is a row of an answer.
type VectorHit struct {
	Key      json.RawMessage `json:"key"`
	Distance float64         `json:"distance"`
	Row      json.RawMessage `json:"row,omitempty"`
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
	Metric  string        `json:"metric"`
	Hits    [][]VectorHit `json:"hits,omitempty"`
	Stats   VectorStats   `json:"stats"`
	Against *RecordsAt    `json:"against,omitempty"`
	Moved   []VectorMoved `json:"moved,omitempty"`
	AgStats *VectorStats  `json:"against_stats,omitempty"`
}

// vqHit is a row by its tuple, at an exact distance.
type vqHit struct {
	tuple string
	dist  float64
}

func vqCmp(a, b vqHit) int {
	return cmp.Or(cmp.Compare(a.dist, b.dist), strings.Compare(a.tuple, b.tuple))
}

// vqTop keeps the k nearest, the last of them on top.
type vqTop struct {
	k    int
	hits []vqHit
}

func (h *vqTop) add(x vqHit) {
	l := h.hits
	if len(l) < h.k {
		l = append(l, x)
		for i := len(l) - 1; i > 0; {
			p := (i - 1) / 2
			if vqCmp(l[i], l[p]) <= 0 {
				break
			}
			l[i], l[p] = l[p], l[i]
			i = p
		}
		h.hits = l
		return
	}
	if h.k == 0 || vqCmp(x, l[0]) >= 0 {
		return
	}
	l[0] = x
	for i := 0; ; {
		c := 2*i + 1
		if c >= len(l) {
			return
		}
		if c+1 < len(l) && vqCmp(l[c+1], l[c]) > 0 {
			c++
		}
		if vqCmp(l[c], l[i]) <= 0 {
			return
		}
		l[i], l[c] = l[c], l[i]
		i = c
	}
}

func (h *vqTop) sorted() []vqHit {
	slices.SortFunc(h.hits, vqCmp)
	return h.hits
}

// vqIndex is an index that answers for the generation in question.
type vqIndex interface {
	name() string
	// search gives up to k rows that allow lets through (nil: all), nearest first, with exact distances.
	search(ctx context.Context, q []float32, k, effort int, allow map[string]bool) (hits []vqHit, compared int64, complete bool, err error)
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
	case len(q.Vectors)+len(q.Like) > vqMaxAsk || (len(q.Vectors)+len(q.Like))*q.K > vqMaxHits:
		return vlErr("at most %d questions, and %d rows in all answers", vqMaxAsk, vqMaxHits)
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
	out.Against, out.AgStats = &b.at, &VectorStats{}
	other, err := b.find(ctx, q, asks, self, out.AgStats)
	if err != nil {
		return nil, err
	}
	out.Moved = make([]VectorMoved, len(asks))
	came := make([][]vqHit, len(asks)) // rows of the second answer that the first has not, or at another distance
	for i := range asks {
		m := &out.Moved[i]
		was, is := map[string]float64{}, map[string]bool{}
		for _, h := range hits[i] {
			was[h.tuple] = h.dist
		}
		for _, h := range other[i] {
			is[h.tuple] = true
			if d, ok := was[h.tuple]; ok && d == h.dist {
				m.Same++
			} else {
				came[i] = append(came[i], h)
			}
		}
		for j, h := range hits[i] {
			if !is[h.tuple] {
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
			if slices.ContainsFunc(hits[i], func(x vqHit) bool { return x.tuple == h.tuple }) {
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
	field  int
	dim    int
	metric string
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
		a.metric, err = vqMetric(q.Metric)
	}
	if err == nil {
		a.field, err = vlField(t.schema, q.Field, 0)
	}
	if err != nil {
		t.Close()
		return nil, err
	}
	return a, nil
}

// questions gives the vectors of a request, and for those of rows the tuples of these.
func (a *vqAt) questions(q *VectorQuery) (asks [][]float32, self []string, err error) {
	if asks = q.Vectors; len(q.Like) > 0 {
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
			v, err := vqFloats(&r.Values[0])
			if err != nil {
				return nil, nil, err
			}
			asks, self = append(asks, v), append(self, r.tuple)
		}
	}
	for i, v := range asks {
		if len(v) != len(asks[0]) || len(v) == 0 {
			return nil, nil, vlErr("question %d has dimension %d, the first %d", i, len(v), len(asks[0]))
		}
		if slices.ContainsFunc(v, func(x float32) bool { return math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) }) {
			return nil, nil, vlErr("question %d has an element that is not finite", i)
		}
	}
	a.dim = len(asks[0])
	return asks, self, nil
}

// find gives the rows nearest to each question, nearest first.
func (a *vqAt) find(ctx context.Context, q *VectorQuery, asks [][]float32, self []string, st *VectorStats) ([][]vqHit, error) {
	a.dim = len(asks[0])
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
			if hits, err = a.scan(ctx, q.Field, q.Where, asks, k, &st.Compared); err != nil {
				return nil, err
			}
		}
	}
	for i := range hits {
		if self != nil {
			hits[i] = slices.DeleteFunc(hits[i], func(h vqHit) bool { return h.tuple == self[i] })
		}
		hits[i] = hits[i][:min(len(hits[i]), q.K)]
	}
	return hits, nil
}

// byIndex answers by an index if the request allows it and one is good for it; else st.Mode stays empty and st.Why says why.
func (a *vqAt) byIndex(ctx context.Context, q *VectorQuery, asks [][]float32, k int, st *VectorStats) ([][]vqHit, error) {
	if q.Mode == "exact" {
		return nil, nil
	}
	l, why, err := a.s.vqIndexes(a, q)
	defer func() {
		for _, x := range l {
			x.close()
		}
	}()
	if st.Why = why; err != nil {
		return nil, err
	}
	for _, x := range l {
		effort, measured, no := vqEffort(x.tuned(), q, k)
		if no != "" {
			st.Why = append(st.Why, x.name()+": "+no)
			continue
		}
		st.Mode, st.Index, st.Effort, st.Recall = "approx", x.name(), effort, measured
		if q.Explain {
			return nil, nil
		}
		var allow map[string]bool
		if q.Where != nil {
			if allow, err = a.allowed(ctx, q.Where); err != nil {
				return nil, err
			}
		}
		hits := make([][]vqHit, len(asks))
		st.Complete = true
		for i, v := range asks {
			h, n, complete, err := x.search(ctx, v, k, effort, allow)
			if err != nil {
				return nil, err
			}
			hits[i], st.Compared, st.Complete = h, st.Compared+n, st.Complete && complete
		}
		return hits, nil
	}
	return nil, nil
}

// fetch reads the rows of all hits once, in key order.
func (a *vqAt) fetch(q *VectorQuery, hits [][]vqHit, st *VectorStats) ([][]VectorHit, error) {
	began := time.Now()
	defer func() { st.FetchMS = float64(time.Since(began).Microseconds()) / 1000 }()
	defer a.s.beginRead()()
	t := a.t
	want := q.Select
	if want == nil {
		for i := range t.schema.Fields {
			if i != a.field {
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
			if _, ok := rows[h.tuple]; !ok {
				rows[h.tuple] = nil
				tuples = append(tuples, h.tuple)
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
			out[i][j] = VectorHit{json.RawMessage(t.schema.keyText(h.tuple)), h.dist, rows[h.tuple]}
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

// vqMeasure fills such a table for an index from true answers (of at least k hits where there are so many rows).
func vqMeasure(ctx context.Context, x vqIndex, asks [][]float32, truth [][]vqHit, k int, efforts []int) (out []VectorRecall, err error) {
	for _, e := range efforts {
		shares := make([]float64, 0, len(asks))
		r := VectorRecall{K: k, Effort: e, Questions: len(asks)}
		began := time.Now()
		for i, v := range asks {
			hits, n, _, err := x.search(ctx, v, k, e, nil)
			if err != nil {
				return nil, err
			}
			r.Compared += float64(n)
			want := truth[i][:min(k, len(truth[i]))]
			if len(want) == 0 {
				shares = append(shares, 1)
				continue
			}
			far := want[len(want)-1].dist // rows at the distance of the last are as good as it
			got := 0
			for _, h := range hits {
				got += b2i(h.dist <= far)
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
		if out = append(out, r); r.Recall == 1 && r.Least > 0.99 {
			break
		}
	}
	return out, nil
}

// ---- what the peers give: until then a scan, no index, and filters by section 16zz9 -----------------------------

var errVectorsMetric = errors.New("metric is l2, cosine or ip")

func vqMetric(m string) (string, error) {
	switch m = cmp.Or(m, "l2"); m {
	case "l2", "cosine", "ip":
		return m, nil
	}
	return "", vlErr("%v, not %q", errVectorsMetric, m)
}
