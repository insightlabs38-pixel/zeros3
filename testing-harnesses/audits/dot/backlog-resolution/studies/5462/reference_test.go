package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

type event5462 struct {
	Project, Filename, Key, SHA256 string
	T, V                           int64
}

func TestNativePositivePredicateTransfer5462(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5462"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	var ev []event5462
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event5462
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		ev = append(ev, x)
	}
	if sc.Err() != nil || len(ev) != 21559 {
		t.Fatal("source", len(ev), sc.Err())
	}
	pRows, hRows, cRows := ev[:4096], ev[2048:8192], ev[1024:7168]
	var hv, ct []int64
	for _, x := range hRows {
		hv = append(hv, x.V)
	}
	for _, x := range cRows {
		ct = append(ct, x.T)
	}
	slices.Sort(hv)
	slices.Sort(ct)
	type qspec struct {
		name               string
		low, high          int64
		hp, cp, count, sum int64
	}
	var qs []qspec
	for _, v := range []struct {
		name string
		h, c int
	}{{"project-many", 500, 5}, {"pair-many", 750, 10}, {"pair-narrow", 950, 10}, {"pair-rare", 990, 10}, {"broad-c", 750, 250}} {
		q := qspec{name: v.name, low: hv[min(len(hv)-1, len(hv)*v.h/1000)], high: ct[min(len(ct)-1, len(ct)*v.c/1000)]}
		ph := map[string]int64{}
		cv := map[int64]int64{}
		for _, x := range hRows {
			if x.V >= q.low {
				ph[x.Project]++
			}
		}
		for _, x := range cRows {
			if x.T <= q.high {
				cv[x.V]++
			}
		}
		for _, x := range pRows {
			a, b := ph[x.Project], cv[x.V]
			q.hp += a
			q.cp += b
			q.count += a * b
			q.sum += x.V * a * b
		}
		t.Logf("oracle%s hThreshold%d cThreshold%d ph%d pc%d rows%d sum%d", q.name, q.low, q.high, q.hp, q.cp, q.count, q.sum)
		qs = append(qs, q)
	}
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"filename","type":"text"},{"name":"keytext","type":"text"},{"name":"sha256","type":"text"},{"name":"t","type":"int64"},{"name":"v","type":"int64"}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	db := t.TempDir()
	s, e := OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	makeRoot := func(name string, rows []event5462) *RecordsRoot {
		t.Helper()
		r, e := s.TypedCreate(&schema, name)
		if e != nil {
			t.Fatal(e)
		}
		for i := 0; i < len(rows); i += 256 {
			q := &TypedBatch{}
			for j := i; j < min(i+256, len(rows)); j++ {
				x := rows[j]
				z, e := json.Marshal(map[string]any{"op": "insert", "row": map[string]any{"id": j, "project": x.Project, "filename": x.Filename, "keytext": x.Key, "sha256": x.SHA256, "t": x.T, "v": x.V}})
				if e != nil {
					t.Fatal(e)
				}
				q.Raw = append(q.Raw, z)
			}
			if _, e = s.TypedCommit(r.ID, q); e != nil {
				t.Fatal(e)
			}
		}
		head, e := s.RecordsRootAt(r.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		return head
	}
	p := makeRoot("transfer-natural-p", pRows)
	sortedP := slices.Clone(pRows)
	slices.SortStableFunc(sortedP, func(a, b event5462) int {
		if a.V < b.V {
			return -1
		}
		if a.V > b.V {
			return 1
		}
		return 0
	})
	orderedP := makeRoot("transfer-ordered-p", sortedP)
	type layout struct {
		name string
		h, c *RecordsRoot
	}
	var layouts []layout
	for _, name := range []string{"natural", "clustered"} {
		h, c := slices.Clone(hRows), slices.Clone(cRows)
		if name == "clustered" {
			slices.SortStableFunc(h, func(a, b event5462) int {
				if a.V < b.V {
					return -1
				}
				if a.V > b.V {
					return 1
				}
				return 0
			})
			slices.SortStableFunc(c, func(a, b event5462) int {
				if a.T < b.T {
					return -1
				}
				if a.T > b.T {
					return 1
				}
				return 0
			})
		}
		layouts = append(layouts, layout{name, makeRoot(name+"-h", h), makeRoot(name+"-c", c)})
	}

	ctx := context.Background()
	type charge struct {
		rows, bytes, timeNs int64
		queries             int
	}
	add := func(a, b charge) charge {
		return charge{a.rows + b.rows, a.bytes + b.bytes, a.timeNs + b.timeNs, a.queries + b.queries}
	}
	type response struct {
		rows [][]byte
		c    charge
	}
	run := func(q SQLRequest) (response, error) {
		var r response
		start := time.Now()
		end, e := s.SQL(ctx, &q, func(*SQLHead) error { return nil }, func(b []byte) error { r.rows = append(r.rows, bytes.Clone(b)); return nil })
		r.c.timeNs = time.Since(start).Nanoseconds()
		r.c.queries = 1
		if e != nil {
			return r, e
		}
		var st sqlStats
		if e = json.Unmarshal(end.Stats, &st); e != nil {
			return r, e
		}
		for _, sc := range st.Scans {
			if sc.RelStats != nil {
				r.c.rows += sc.Rows
				r.c.bytes += sc.BytesRead
			}
		}
		return r, nil
	}
	source := func(r *RecordsRoot) SQLFrom {
		return SQLFrom{Records: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}
	}
	param := func(x int64) json.RawMessage { return json.RawMessage(fmt.Sprint(x)) }
	// Distinct keys from actual native filtered source, not fixture oracle. Exact
	// captured source IDs/generations/commitments are carried into every next query.
	unique := func(rs [][]byte) ([]json.RawMessage, error) {
		var keys []json.RawMessage
		for _, b := range rs {
			var x []json.RawMessage
			if e := json.Unmarshal(b, &x); e != nil || len(x) != 1 {
				return nil, fmt.Errorf("key result")
			}
			if string(x[0]) != "null" {
				keys = append(keys, bytes.Clone(x[0]))
			}
		}
		return keys, nil
	}
	predicate := func(lhs string, keys []json.RawMessage, args *[]json.RawMessage) string {
		if len(keys) == 0 {
			return "false"
		}
		var ps []string
		for _, k := range keys {
			*args = append(*args, k)
			ps = append(ps, fmt.Sprintf("$%d", len(*args)))
		}
		return lhs + " in (" + strings.Join(ps, ",") + ")"
	}
	for _, pLayout := range []struct {
		name string
		p    *RecordsRoot
	}{{"natural", p}, {"ordered", orderedP}} {
		if _, e = s.RecordsAnalyze(ctx, RecordsAt{ID: pLayout.p.ID, Generation: pLayout.p.Gen, Commitment: fmt.Sprintf("%x", pLayout.p.Commitment())}, nil); e != nil {
			t.Fatal(e)
		}
		for _, l := range layouts {
			for _, q := range qs {
				for _, budget := range []int64{1 << 20, 4 << 20} {
					req := SQLRequest{Version: sqlVersion, Memory: budget, Spill: 16 << 20, From: map[string]SQLFrom{"p": source(pLayout.p), "h": source(l.h), "c": source(l.c)}, Params: []json.RawMessage{param(q.low), param(q.high)}}
					base := "select count(*),sum(p.v) from p join h on p.project=h.project join c on p.v=c.v where h.v >= $1 and c.t <= $2"
					req.SQL = base
					stock, e := run(req)
					if e != nil {
						t.Fatal("stock", pLayout.name, l.name, q.name, e)
					}
					if len(stock.rows) != 1 {
						t.Fatal("stock row")
					}
					var actual []json.RawMessage
					if e = json.Unmarshal(stock.rows[0], &actual); e != nil || len(actual) != 2 || string(actual[0]) != fmt.Sprint(q.count) {
						t.Fatal("stock count", q.name, string(stock.rows[0]), q.count, e)
					}
					// SQL exact integral SUM is either integer JSON or a quoted decimal, or null.
					if q.count > 0 && strings.Trim(string(actual[1]), "\"") != fmt.Sprint(q.sum) {
						t.Fatal("stock sum", q.name, string(actual[1]), q.sum)
					}
					hReq := SQLRequest{Version: sqlVersion, Memory: budget, Spill: 16 << 20, From: map[string]SQLFrom{"h": source(l.h)}, SQL: "select distinct h.project from h where h.v >= $1 order by h.project", Params: []json.RawMessage{param(q.low)}}
					cReq := SQLRequest{Version: sqlVersion, Memory: budget, Spill: 16 << 20, From: map[string]SQLFrom{"c": source(l.c)}, SQL: "select distinct c.v from c where c.t <= $1 order by c.v", Params: []json.RawMessage{param(q.high)}}
					hr, e := run(hReq)
					if e != nil {
						t.Fatal(e)
					}
					cr, e := run(cReq)
					if e != nil {
						t.Fatal(e)
					}
					hKeys, e := unique(hr.rows)
					if e != nil {
						t.Fatal(e)
					}
					cKeys, e := unique(cr.rows)
					if e != nil {
						t.Fatal(e)
					}
					prep := add(hr.c, cr.c)
					if len(hKeys) > 64 || len(cKeys) > 64 {
						t.Logf("p%s dimensions%s cohort%s memory%d held%d/%d fallbacktrue prep%+v stock%+v", pLayout.name, l.name, q.name, budget, len(hKeys), len(cKeys), prep, stock.c)
						continue
					}
					// Bottom-up exact membership restriction; duplicates remain in final
					// original join. Different keys are independent predicates on central p.
					narrowed := req
					narrowed.Params = slices.Clone(req.Params)
					hp := predicate("p.project", hKeys, &narrowed.Params)
					cp := predicate("p.v", cKeys, &narrowed.Params)
					narrowed.SQL = base + " and " + hp + " and " + cp
					bottom, e := run(narrowed)
					if e != nil || len(bottom.rows) != 1 || !bytes.Equal(stock.rows[0], bottom.rows[0]) {
						t.Fatal("bottom", pLayout.name, l.name, q.name, e)
					}
					// Optional exact top-down transfer, charge a real second central scan.
					pReq := SQLRequest{Version: sqlVersion, Memory: budget, Spill: 16 << 20, From: map[string]SQLFrom{"p": source(pLayout.p)}}
					pReq.SQL = "select distinct p.project,p.v from p where " + predicate("p.project", hKeys, &pReq.Params) + " and " + predicate("p.v", cKeys, &pReq.Params)
					pr, e := run(pReq)
					if e != nil {
						t.Fatal(e)
					}
					hm, cm := map[string]json.RawMessage{}, map[string]json.RawMessage{}
					for _, b := range pr.rows {
						var x []json.RawMessage
						if e = json.Unmarshal(b, &x); e != nil || len(x) != 2 {
							t.Fatal("p pairs", e)
						}
						hm[string(x[0])] = bytes.Clone(x[0])
						cm[string(x[1])] = bytes.Clone(x[1])
					}
					final := narrowed
					final.Params = slices.Clone(narrowed.Params)
					var hk, ck []json.RawMessage
					for _, k := range slices.Sorted(maps.Keys(hm)) {
						hk = append(hk, hm[k])
					}
					for _, k := range slices.Sorted(maps.Keys(cm)) {
						ck = append(ck, cm[k])
					}
					final.SQL = narrowed.SQL + " and " + predicate("h.project", hk, &final.Params) + " and " + predicate("c.v", ck, &final.Params)
					top, e := run(final)
					if e != nil || len(top.rows) != 1 || !bytes.Equal(stock.rows[0], top.rows[0]) {
						t.Fatal("top", pLayout.name, l.name, q.name, e)
					}
					warm, e := run(req)
					if e != nil || len(warm.rows) != 1 || !bytes.Equal(warm.rows[0], stock.rows[0]) {
						t.Fatal("warm stock exact", e)
					}
					if q.count <= 0 || len(pr.rows) == 0 {
						t.Fatal("positive holdout", q.name, q.count, len(pr.rows))
					}
					t.Logf("p%s dimensions%s cohort%s memory%d held%d/%d surviving%d/%d pairs%d matches%d stock%+v warmstock%+v bottom%+v top%+v prep%+v central%+v", pLayout.name, l.name, q.name, budget, len(hKeys), len(cKeys), len(hk), len(ck), len(pr.rows), q.count, stock.c, warm.c, add(prep, bottom.c), add(add(prep, pr.c), top.c), prep, pr.c)
				}
			}
		}
	}
}
