//go:build df259lab

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The ways there were before, beside this one: the same rows by records query (section 16zz9), a join by records plan (16zz20), and by a client that reads
// both sides whole; medians of 9 rounds in turn, the first way twice to show what the host adds.
func TestDF259Ways(t *testing.T) {
	s, err := OpenStoreShared(os.Getenv("DF259_LAB") + "/store")
	mustOK(t, err)
	defer s.Close()
	from := df259LabFrom(t, s)
	ctx := t.Context()
	n := 0
	sql := func(q string) func() {
		return func() {
			_, err := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: q, From: from}, func(*SQLHead) error { return nil }, func([]byte) error { n++; return nil })
			mustOK(t, err)
		}
	}
	query := func(q string) func() {
		return func() {
			r := &RecordsQuery{}
			mustOK(t, json.Unmarshal([]byte(strings.Replace(q, "{", `{"version":1,"from":{"id":"`+from["customer"].Records+`"},`, 1)), r))
			var b []byte
			res, err := s.RecordsQuery(ctx, r, func(x *QueryResult, r *QueryRow) (bool, error) { n++; b = x.AppendRow(b[:0], r); return false, nil })
			mustOK(t, err)
			n += len(res.Aggregates)
		}
	}
	plan := func(q string) func() {
		return func() {
			r := &PlanRequest{}
			mustOK(t, json.Unmarshal([]byte(strings.NewReplacer("CUSTOMER", from["customer"].Records, "NATION", from["nation"].Records).Replace(q)), r))
			_, err := s.RecordsPlan(ctx, r, func(*PlanResult, *QueryRow) (bool, error) { n++; return false, nil })
			mustOK(t, err)
		}
	}
	client := func() {
		names := map[string]string{}
		read := func(id, where string, fn func(map[string]any)) {
			r := &RecordsQuery{}
			mustOK(t, json.Unmarshal([]byte(`{"version":1,"from":{"id":"`+id+`"}`+where+`}`), r))
			_, err := s.RecordsQuery(ctx, r, func(x *QueryResult, r *QueryRow) (bool, error) {
				m := map[string]any{}
				err := json.Unmarshal(x.AppendRow(nil, r), &m)
				fn(m)
				return false, err
			})
			mustOK(t, err)
		}
		read(from["nation"].Records, "", func(m map[string]any) { names[fmt.Sprint(m["n_nationkey"])] = m["n_name"].(string) })
		by := map[string]int{}
		read(from["customer"].Records, "", func(m map[string]any) { by[names[fmt.Sprint(m["c_nationkey"])]]++ })
		n += len(by)
	}
	for _, g := range []struct {
		name string
		ways []string
		run  []func()
	}{
		{"few of 150,000 rows", []string{"sql", "records query", "sql again"}, []func(){sql("select c_custkey, c_name from customer where c_acctbal > 9990"), query(`{"select":["c_custkey","c_name"],"where":{"field":"c_acctbal","op":"gt","value":"9990"}}`), nil}},
		{"half of them", []string{"sql", "records query", "sql again"}, []func(){sql("select c_custkey, c_name from customer where c_acctbal > 4500"), query(`{"select":["c_custkey","c_name"],"where":{"field":"c_acctbal","op":"gt","value":"4500"}}`), nil}},
		{"aggregates of all", []string{"sql", "records query", "sql again"}, []func(){sql("select count(*), sum(c_acctbal), min(c_acctbal) from customer"), query(`{"aggregate":[{"op":"count"},{"op":"sum","field":"c_acctbal"},{"op":"min","field":"c_acctbal"}]}`), nil}},
		{"a join, rows", []string{"sql", "records plan", "sql again"}, []func(){sql("select c_name, n_name from customer join nation on c_nationkey = n_nationkey where c_acctbal > 4500"),
			plan(`{"version":1,"tables":[{"as":"c","from":{"id":"CUSTOMER"},"where":{"field":"c_acctbal","op":"gt","value":"4500"}},{"as":"n","from":{"id":"NATION"}}],"join":[{"left":"c.c_nationkey","right":"n.n_nationkey"}],"select":["c.c_name","n.n_name"]}`), nil}},
		{"a join, groups", []string{"sql", "a client that reads both", "sql again"}, []func(){sql("select n_name, count(*) from customer join nation on c_nationkey = n_nationkey group by n_name"), client, nil}},
	} {
		g.run[len(g.run)-1] = g.run[0]
		times := make([][]time.Duration, len(g.run))
		rows := make([]int, len(g.run))
		for range 9 {
			for i, f := range g.run {
				n = 0
				at := time.Now()
				f()
				times[i], rows[i] = append(times[i], time.Since(at)), n
			}
		}
		for i := range g.run {
			slices.Sort(times[i])
			t.Logf("%-20s %-26s %8.2f ms (%.2f to %.2f) %d rows", g.name, g.ways[i], float64(times[i][4].Microseconds())/1000, float64(times[i][1].Microseconds())/1000, float64(times[i][7].Microseconds())/1000, rows[i])
		}
	}
	for _, q := range []string{"select l_orderkey, l_comment from lineitem", "select l_orderkey, o_orderdate from lineitem join orders on l_orderkey = o_orderkey"} {
		at, first, n := time.Now(), time.Duration(0), 0
		_, err := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: q, From: from}, func(*SQLHead) error { return nil }, func([]byte) error {
			if n++; n == 1 {
				first = time.Since(at)
			}
			return nil
		})
		mustOK(t, err)
		t.Logf("%s: first row after %v, %d rows, %.0f a second", q, first.Round(100*time.Microsecond), n, float64(n)/time.Since(at).Seconds())
	}
}

func df259LabFrom(t *testing.T, s *Store) map[string]SQLFrom {
	b, err := os.ReadFile(os.Getenv("DF259_LAB") + "/from.txt")
	mustOK(t, err)
	from := map[string]SQLFrom{}
	for _, l := range strings.Fields(string(b)) {
		name, f, err := sqlParseFrom(l, func(id string) (string, error) {
			if _, err := s.RecordsRootAt(id, 0); err != nil {
				return "table", nil
			}
			return "records", nil
		})
		mustOK(t, err)
		from[name] = f
	}
	return from
}

// DF259_LAB is a directory as code/prep.py makes it, DF259_FILES queries separated by commas; each runs DF259_N times in this process.
func TestDF259Lab(t *testing.T) {
	dir := os.Getenv("DF259_LAB")
	s, err := OpenStoreShared(dir + "/store")
	mustOK(t, err)
	defer s.Close()
	from := df259LabFrom(t, s)
	if p := os.Getenv("DF259_PROFILE"); p != "" {
		f, err := os.Create(p)
		mustOK(t, err)
		mustOK(t, pprof.StartCPUProfile(f))
		defer pprof.StopCPUProfile()
	}
	for _, file := range strings.Split(os.Getenv("DF259_FILES"), ",") {
		q, err := os.ReadFile(file)
		mustOK(t, err)
		var l []string
		for range 5 {
			at, first, n := time.Now(), time.Duration(0), 0
			_, err := s.SQL(t.Context(), &SQLRequest{Version: sqlVersion, SQL: string(q), From: from}, func(*SQLHead) error { return nil }, func([]byte) error {
				if n++; n == 1 {
					first = time.Since(at)
				}
				return nil
			})
			mustOK(t, err)
			l = append(l, time.Since(at).Round(time.Millisecond).String()+" (first row "+first.Round(time.Millisecond).String()+")")
		}
		t.Logf("%s: %s", file, strings.Join(l, ", "))
	}
}

// A directory of queries, as code/random_queries.py writes them, against the interpreter: DF259_QUERIES names it. Each runs with memory to spare and with little.
func TestDF259Queries(t *testing.T) {
	dir := os.Getenv("DF259_QUERIES")
	if dir == "" {
		t.Skip("DF259_QUERIES names no directory")
	}
	sqlEager = os.Getenv("DF259_EAGER") != ""
	defer func() { sqlEager = false }()
	s := newTestStore(t)
	g := df259Read(t)
	from := df259Load(t, s, &g)
	l, err := os.ReadDir(dir)
	mustOK(t, err)
	some, failed := 0, 0
	for _, f := range l {
		q, err := os.ReadFile(dir + "/" + f.Name())
		mustOK(t, err)
		x, err := s.sqlAsk(t.Context(), &SQLRequest{Version: sqlVersion, SQL: string(q), From: from})
		if err != nil {
			continue
		}
		want, err := df259Model(t.Context(), x, false)
		x.held.release()
		for _, memory := range []int64{0, 5 << 20} {
			a, err2 := df259Ask(t.Context(), s, &SQLRequest{SQL: string(q), From: from, Memory: memory})
			if err != nil || err2 != nil {
				if !errors.Is(err, errModel) && !errors.Is(err, errSQLValue) || !errors.Is(err2, errSQLValue) {
					t.Errorf("%s: %s\n%v, interpreted %v", f.Name(), q, err2, err)
				}
				failed++
				continue
			}
			some += b2i(len(want) > 0)
			if !df259SameModel(x, a, want) {
				t.Errorf("%s: %s\n got %.300v\nwant %.300v", f.Name(), q, a.rows, df259Shown(x, want))
			}
		}
	}
	t.Logf("%d queries, %d answers with rows, %d that fail", len(l), some, failed)
}

func df259Shown(x *sqlQuestion, rows [][]TypedValue) (out [][]any) {
	for _, r := range rows {
		var j []any
		for i := range r {
			if t := x.b.cols[x.plan.out[i]].typ; sqlFloats(t) && r[i].State == TypedPresent && r[i].F == 0 {
				r[i].F = 0 // which of two equal ones a group or a union shows is open
			}
			v, _ := df259Row(append(sqlAppend([]byte{'['}, x.b.cols[x.plan.out[i]].typ, &r[i]), ']'))
			j = append(j, v...)
		}
		out = append(out, j)
	}
	return out
}

func df259SameModel(x *sqlQuestion, a *df259Answer, want [][]TypedValue) bool {
	if len(a.rows) != len(want) {
		return false
	}
	text := func(rows [][]any) []string {
		l := make([]string, len(rows))
		for i, r := range rows {
			for k, v := range r {
				if c := a.head.Columns[k].Type; v != nil && strings.HasPrefix(c, "float") {
					f, _ := strconv.ParseFloat(fmt.Sprint(v), 64)
					v = fmt.Sprintf("%.12g", f+0)
				}
				l[i] += fmt.Sprintf("%T %v|", v, v)
			}
		}
		slices.Sort(l)
		return l
	}
	return slices.Equal(text(a.rows), text(df259Shown(x, want)))
}

// Queries that code/golden.py asked DuckDB, in the directory that DF259_GOLDEN names: as many as one likes, which this repository does not keep.
func TestDF259Judged(t *testing.T) {
	dir := os.Getenv("DF259_GOLDEN")
	if dir == "" {
		t.Skip("DF259_GOLDEN names no directory")
	}
	defer func() { sqlEager = false }()
	b, err := os.ReadFile(dir + "/golden.json")
	mustOK(t, err)
	var g df259Golden
	mustOK(t, json.Unmarshal(b, &g))
	s := newTestStore(t)
	from := df259Load(t, s, &g)
	some := 0
	for i, q := range g.Queries {
		some += b2i(len(q.Rows) > 0)
		for _, sqlEager = range []bool{false, true} {
			if a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: q.SQL, From: from}); err != nil || !df259Same(a, q.Rows, q.Ordered) {
				t.Errorf("%d: %s\n%v, eager %v, got %.300v\nwant %.300v", i, q.SQL, err, sqlEager, a.rows, q.Rows)
			}
		}
	}
	t.Logf("%d queries, %d with rows", len(g.Queries), some)
}
