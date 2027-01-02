//go:build df271lab

package main

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestDF271Judge asks random queries of files that code/random_pg.py made (DF271_JUDGE, several with spaces between).
func TestDF271Judge(t *testing.T) {
	s := newTestStore(t)
	for _, f := range strings.Fields(os.Getenv("DF271_JUDGE")) {
		g := df271Read(t, f)
		rows := 0
		for i := range g.Queries {
			rows += len(g.Queries[i].Rows)
		}
		t.Logf("%s: %d queries, %d rows, %d different", f, len(g.Queries), rows, df271Judge(t, s, &g, 12))
	}
}

// TestDF271Ways measures queries over a store of code/judge.py (DF271_STORE, DF271_IDS: name=ID ..), DF271_RUNS each, in turn.
func TestDF271Ways(t *testing.T) {
	s, err := OpenStoreShared(os.Getenv("DF271_STORE"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	from := map[string]SQLFrom{}
	for _, x := range strings.Fields(os.Getenv("DF271_IDS")) {
		name, id, _ := strings.Cut(x, "=")
		from[name] = SQLFrom{Records: id}
	}
	runs, _ := strconv.Atoi(os.Getenv("DF271_RUNS"))
	b, err := os.ReadFile(os.Getenv("DF271_SQL"))
	if err != nil {
		t.Fatal(err)
	}
	type one struct {
		name, sql string
		ms        []float64
		rows      int64
	}
	var l []*one
	for _, part := range strings.Split("\n"+string(b), "\n-- ")[1:] {
		name, sql, _ := strings.Cut(part, "\n")
		name, _, _ = strings.Cut(name, ":")
		l = append(l, &one{name: name, sql: strings.NewReplacer("d.id", "d._id", "d.doc", "d._doc").Replace(sql)})
	}
	for range max(runs, 1) + 1 { // the first is not counted
		for _, x := range l {
			at := time.Now()
			a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: x.sql, From: from})
			if err != nil {
				t.Fatal(x.name, err)
			}
			x.ms, x.rows = append(x.ms, float64(time.Since(at).Microseconds())/1000), a.end.Rows
		}
	}
	for _, x := range l {
		ms := x.ms[1:]
		slices.Sort(ms)
		t.Logf("%-18s %6d rows  p50 %7.1f ms  p95 %7.1f ms", x.name, x.rows, ms[len(ms)/2], ms[min(len(ms)-1, len(ms)*95/100)])
	}
}
