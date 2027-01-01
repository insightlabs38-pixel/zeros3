//go:build df259lab

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime/pprof"
	"slices"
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
