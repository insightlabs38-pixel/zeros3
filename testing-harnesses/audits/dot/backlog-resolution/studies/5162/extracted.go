package main
import ("cmp";"encoding/json";"fmt")
type RecordsAt struct{}
type VectorMetric string
type QueryExpr struct{}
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
func sameK5162(l []VectorRecall, q *VectorQuery, k int) (effort int, recall float64, no string) {
	want := cmp.Or(q.Recall, vqRecall)
	best := -1
	for i, x := range l {
		if q.Effort > 0 {
			if x.Effort <= q.Effort && x.K == k && (best < 0 || x.Effort > l[best].Effort) {
				best = i
			}
		} else if x.K == k && x.Least >= want && (best < 0 || x.Effort < l[best].Effort) {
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
