//go:build df247lab

package main

// DF247 lab, in process (go test -tags df247lab -run TestDF247Lab -v; DF247_DATA: the CSV files of raw/data.txt): what queries cost by
// index, by scan, and as a client does them that reads the collection's rows itself; what one decision over rows and indexes costs
// against a batch and refreshes; what a typed expression costs for each row; what finding a collection's indexes costs.

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestDF247Lab(t *testing.T) {
	files, _ := filepath.Glob(os.Getenv("DF247_DATA") + "/q*.csv")
	if len(files) == 0 {
		t.Skip("DF247_DATA")
	}
	s := df163Open(t, t.TempDir())
	x := &TypedSchema{}
	mustOK(t, x.UnmarshalJSON([]byte(`{"key":["id"],"fields":[{"name":"id","type":"text"},{"name":"time","type":"timestamp"},{"name":"mag","type":"decimal(8,3)","nullable":true},
		{"name":"depth","type":"float64","nullable":true},{"name":"net","type":"text"},{"name":"place","type":"text","nullable":true},{"name":"status","type":"text"}]}`)))
	root, err := s.TypedCreate(x, "")
	mustOK(t, err)
	id := root.ID
	opaque, err := s.RecordsCreate("")
	mustOK(t, err)
	seen := map[string]bool{}
	var keys []string
	for _, name := range files {
		f, err := os.Open(name)
		mustOK(t, err)
		rows, err := csv.NewReader(f).ReadAll()
		mustOK(t, err)
		f.Close()
		at := map[string]int{}
		for i, n := range rows[0] {
			at[n] = i
		}
		b, jb := &TypedBatch{}, &RecordBatch{}
		for _, r := range rows[1:] {
			k := r[at["id"]]
			if seen[k] {
				continue
			}
			seen[k] = true
			keys = append(keys, k)
			m := map[string]any{"id": k, "time": r[at["time"]], "net": r[at["net"]], "place": r[at["place"]], "status": r[at["status"]], "mag": nil, "depth": nil}
			if v := r[at["mag"]]; v != "" && len(v) < 6 {
				m["mag"] = v
			}
			if v := r[at["depth"]]; v != "" {
				m["depth"] = json.Number(v)
			}
			row, _ := json.Marshal(m)
			b.Raw = append(b.Raw, json.RawMessage(`{"op":"put","row":`+string(row)+`}`))
			jb.Ops = append(jb.Ops, RecordOp{Op: "put", Key: k, Value: row})
		}
		_, err = s.TypedCommit(id, b)
		mustOK(t, err)
		_, err = s.RecordsCommit(opaque.ID, jb)
		mustOK(t, err)
	}
	say := func(k string, v ...any) {
		fmt.Printf("{\"lab\":%q%s}\n", k, func() (o string) {
			for i := 0; i < len(v); i += 2 {
				b, _ := json.Marshal(v[i+1])
				o += fmt.Sprintf(",%q:%s", v[i], b)
			}
			return
		}())
	}
	median := func(n int, f func()) float64 {
		l := make([]float64, n)
		for i := range l {
			at := time.Now()
			f()
			l[i] = float64(time.Since(at).Microseconds())
		}
		slices.Sort(l)
		return l[n/2]
	}
	index := map[string]string{}
	for _, c := range []struct {
		name string
		f    []IndexField
	}{{"mag", []IndexField{{Path: "mag", Desc: true}, {Path: "time"}}}, {"net", []IndexField{{Path: "net"}, {Path: "mag", Desc: true}}}, {"time", []IndexField{{Path: "time"}}}} {
		at := time.Now()
		r, err := s.IndexCreate(IndexDef{Source: id, Fields: c.f}, IndexRefreshOptions{})
		mustOK(t, err)
		index[c.name] = r.ID
		say("index built", "name", c.name, "rows", len(keys), "ms", time.Since(at).Milliseconds(), "bytes", r.Root.KeyBytes+r.Root.ValueBytes)
	}
	jf := []tqField{{Name: "id", Type: TypedType{Kind: TypedText}, Key: 1}, {Name: "time", Type: TypedType{Kind: TypedTimestamp}}, {Name: "mag", Type: TypedType{Kind: TypedDecimal, Precision: 8, Scale: 3}},
		{Name: "depth", Type: TypedType{Kind: TypedFloat64}}, {Name: "net", Type: TypedType{Kind: TypedText}}, {Name: "place", Type: TypedType{Kind: TypedText}}, {Name: "status", Type: TypedType{Kind: TypedText}}}
	raw := func(v string) json.RawMessage { return json.RawMessage(v) }
	for _, q := range []struct {
		name  string
		where QueryExpr
		order []QueryOrder
		limit int
		agg   []QueryAggregate
		mine  func(map[string]any) bool // a client's filter
	}{
		{name: "45 of all by magnitude", where: QueryExpr{Field: "mag", Op: "ge", Value: raw(`"6.5"`)}, mine: func(m map[string]any) bool {
			v, _ := m["mag"].(string)
			var f float64
			fmt.Sscan(v, &f)
			return f >= 6.5
		}},
		{name: "20 strongest", where: QueryExpr{Field: "mag", Op: "ge", Value: raw(`"2"`)}, order: []QueryOrder{{"mag", true}, {"time", false}}, limit: 20},
		{name: "a day of 365", where: QueryExpr{And: []QueryExpr{{Field: "time", Op: "ge", Value: raw(`"2025-02-03T00:00:00Z"`)}, {Field: "time", Op: "lt", Value: raw(`"2025-02-04T00:00:00Z"`)}}}},
		{name: "broad: a third", where: QueryExpr{Field: "depth", Op: "gt", Value: raw(`30`)}},
		{name: "four aggregates over all", agg: []QueryAggregate{{"count", ""}, {"sum", "mag"}, {"min", "depth"}, {"max", "time"}}, where: QueryExpr{Field: "id", Op: "ge", Value: raw(`""`)}},
	} {
		ask := func(from string, fields []tqField, how string) (float64, int, *QueryResult) {
			n := 0
			var res *QueryResult
			us := median(9, func() {
				n = 0
				res, err = s.RecordsQuery(t.Context(), &RecordsQuery{Version: 1, From: RecordsAt{ID: from}, Fields: fields, Where: &q.where, Order: q.order, Limit: q.limit, Aggregate: q.agg, Index: how},
					func(*QueryResult, *QueryRow) (bool, error) { n++; return false, nil })
				mustOK(t, err)
			})
			return us, n, res
		}
		auto, n, a := ask(id, nil, "")
		again, _, _ := ask(id, nil, "")
		scan, n2, b := ask(id, nil, "none")
		js, n3, _ := ask(opaque.ID, jf, "none")
		if n != n2 || n != n3 {
			t.Fatalf("%s: %d, %d, %d rows", q.name, n, n2, n3)
		}
		client := median(5, func() { // reads every row and decides itself
			rd, err := s.RecordsOpen(opaque.ID, 0)
			mustOK(t, err)
			defer rd.Close()
			for next := ""; ; {
				next, err = rd.Scan(RecordsScan{After: next, Values: true}, func(r Record) error {
					var m map[string]any
					err := json.Unmarshal(r.Value, &m)
					if q.mine != nil {
						q.mine(m)
					}
					return err
				})
				mustOK(t, err)
				if next == "" {
					return
				}
			}
		})
		say("query", "name", q.name, "rows", n, "path", a.Stats.Path, "read", a.Stats.RowsRead, "us", auto, "us_again", again, "scan_us", scan, "scan_read", b.Stats.RowsRead, "json_scan_us", js, "client_us", client)
	}
	for _, m := range []string{"6", "5", "4.7", "4.5", "4.2", "3", "2"} { // where an index stops being the better way
		var us [2]float64
		n := 0
		for i, how := range []string{index["mag"], "none"} {
			us[i] = median(7, func() {
				n = 0
				_, err := s.RecordsQuery(t.Context(), &RecordsQuery{Version: 1, From: RecordsAt{ID: id}, Where: &QueryExpr{Field: "mag", Op: "ge", Value: raw(`"` + m + `"`)}, Index: how, Aggregate: []QueryAggregate{{"sum", "depth"}, {"count", ""}}}, nil)
				mustOK(t, err)
			})
		}
		rows, _ := s.RecordsQuery(t.Context(), &RecordsQuery{Version: 1, From: RecordsAt{ID: id}, Where: &QueryExpr{Field: "mag", Op: "ge", Value: raw(`"` + m + `"`)}, Aggregate: []QueryAggregate{{"count", ""}}}, nil)
		say("crossover", "mag", m, "rows", rows.Aggregates[0], "index_us", us[0], "scan_us", us[1], "auto", rows.Stats.Path)
		_ = n
	}
	if os.Getenv("DF247_PART") == "queries" {
		return
	}
	// Changes: rows alone, rows with one index or three in one decision, and rows then refreshes.
	r := rand.New(rand.NewPCG(1, 247))
	all := []string{index["mag"], index["net"], index["time"]}
	change := func(n int) *TypedBatch {
		b := &TypedBatch{}
		for _, i := range r.Perm(len(keys))[:n] {
			b.Raw = append(b.Raw, json.RawMessage(fmt.Sprintf(`{"op":"update","row":{"id":%q,"mag":"%d.%03d"}}`, keys[i], 2+r.IntN(5), r.IntN(1000))))
		}
		return b
	}
	for _, n := range []int{1, 20, 1000} {
		for _, how := range []string{"rows alone", "rows alone again", "one decision, 3 indexes", "batch, then 3 refreshes"} {
			var ms []float64
			var grew int64
			for range 15 {
				before, _ := s.usageBytesDF247(t)
				at := time.Now()
				switch how {
				case "one decision, 3 indexes":
					_, err := s.Transact(t.Context(), TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: id, Typed: change(n), Indexes: all}}})
					mustOK(t, err)
				default:
					_, err := s.TypedCommit(id, change(n))
					mustOK(t, err)
					if how == "batch, then 3 refreshes" {
						for _, ix := range all {
							_, err := s.IndexRefresh(ix, IndexRefreshOptions{})
							mustOK(t, err)
						}
					}
				}
				ms = append(ms, float64(time.Since(at).Microseconds())/1000)
				after, _ := s.usageBytesDF247(t)
				grew += after - before
			}
			slices.Sort(ms)
			say("change", "rows", n, "how", how, "ms", ms[len(ms)/2], "ms_most", ms[len(ms)-1], "bytes_each", grew/15)
			if how == "rows alone again" {
				for _, ix := range all {
					_, err := s.IndexRefresh(ix, IndexRefreshOptions{})
					mustOK(t, err)
				}
			}
		}
	}
	for _, n := range []int{10, 1000} { // other collections in the store
		for range n {
			_, err := s.RecordsCreate("")
			mustOK(t, err)
		}
		us := median(9, func() { _, err := s.indexesOf(id); mustOK(t, err) })
		say("finding indexes", "collections", func() int { l, _ := s.Records(); return len(l) }(), "us", us)
	}
	// A merge, and a fork, of the whole with its indexes.
	series := df179Take(t, s, "", CaptureMember{Name: "rows", Kind: "records", ID: id}, CaptureMember{Name: "a", Kind: "records", ID: all[0]}, CaptureMember{Name: "b", Kind: "records", ID: all[1]}, CaptureMember{Name: "c", Kind: "records", ID: all[2]})
	for range 3 {
		before, _ := s.usageBytesDF247(t)
		at := time.Now()
		w := df211Fork(t, s, series.Series)
		after, _ := s.usageBytesDF247(t)
		say("fork", "ms", float64(time.Since(at).Microseconds())/1000, "bytes", after-before)
		m := df211Members(t, s, w.Series)
		_, err := s.Transact(t.Context(), TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: m["rows"].ID, Typed: change(300), Indexes: []string{m["a"].ID, m["b"].ID, m["c"].ID}}}})
		mustOK(t, err)
		at = time.Now()
		got, err := df211Apply(s, series.Series, w.Series)
		mustOK(t, err)
		say("apply 300 rows", "ms", float64(time.Since(at).Microseconds())/1000, "refused", got.Refused)
	}
}

// usageBytesDF247 is what the store's files take.
func (s *Store) usageBytesDF247(t *testing.T) (n int64, err error) {
	err = filepath.WalkDir(s.root, func(_ string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if i, err := d.Info(); err == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return n, err
}
