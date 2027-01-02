package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

type event5476 struct {
	Project, Filename, Key, SHA256 string
	T, V                           int64
}

func TestNativeFactorizedAcyclic5523(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5476"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	var ev []event5476
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event5476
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
	}{{"crossover", 999, 950}, {"near", 990, 950}, {"selective-c", 900, 100}, {"broad-c", 750, 250}, {"held01", 975, 5}, {"held02", 950, 50}, {"held03", 850, 150}, {"held04", 650, 350}, {"held05", 500, 500}, {"held06", 250, 500}, {"held07", 750, 750}, {"held08", 900, 900}} {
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
	makeRoot := func(name string, rows []event5476) *RecordsRoot {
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
	p := makeRoot("regret-crossover-p", pRows)
	type layout struct {
		name string
		h, c *RecordsRoot
	}
	var layouts []layout
	for _, name := range []string{"natural", "clustered"} {
		h, c := slices.Clone(hRows), slices.Clone(cRows)
		if name == "clustered" {
			slices.SortStableFunc(h, func(a, b event5476) int {
				if a.V < b.V {
					return -1
				}
				if a.V > b.V {
					return 1
				}
				return 0
			})
			slices.SortStableFunc(c, func(a, b event5476) int {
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
	source := func(r *RecordsRoot) SQLFrom {
		return SQLFrom{Records: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}
	}
	admitted, high, low, ordinary := 0, 0, 0, 0
	compactLow := 0
	for _, l := range layouts {
		for _, q := range qs {
			for _, budget := range []int64{1 << 20, 4 << 20} {
				req := SQLRequest{Version: sqlVersion, Memory: budget, Spill: 16 << 20, SQL: "select count(*),sum(p.v) from p join h on p.project=h.project join c on p.v=c.v where h.v >= $1 and c.t <= $2", Params: []json.RawMessage{json.RawMessage(fmt.Sprint(q.low)), json.RawMessage(fmt.Sprint(q.high))}, From: map[string]SQLFrom{"p": source(p), "h": source(l.h), "c": source(l.c)}}
				var got, prior []byte
				at := time.Now()
				end, e := s.SQL(ctx, &req, func(*SQLHead) error { return nil }, func(b []byte) error { got = bytes.Clone(b); return nil })
				if e != nil {
					t.Fatal(l.name, q.name, budget, e)
				}
				actualNS := time.Since(at).Nanoseconds()
				forced := req
				forced.SQL = strings.Replace(forced.SQL, "count(*),sum(p.v)", "sum(p.v),count(*)", 1)
				other, e := s.SQL(ctx, &forced, func(*SQLHead) error { return nil }, func(b []byte) error { prior = swapOracle5523(t, b); return nil })
				if e != nil {
					t.Fatal("forced ordinary", l.name, q.name, budget, e)
				}
				want := []byte(fmt.Sprintf("[%d,%q]", q.count, fmt.Sprint(q.sum)))
				if q.count == 0 {
					want = []byte("[0,null]")
				}
				if !bytes.Equal(got, want) || !bytes.Equal(prior, want) || end.Rows != 1 || other.Rows != 1 {
					t.Fatal("exact", l.name, q.name, budget, string(got), string(prior), string(want))
				}
				var stats, stock sqlStats
				if e = json.Unmarshal(end.Stats, &stats); e != nil {
					t.Fatal(e)
				}
				if e = json.Unmarshal(other.Stats, &stock); e != nil {
					t.Fatal(e)
				}
				if stock.Plan != nil && stock.Plan.How == "factorized-acyclic" {
					t.Fatal("forced computed admitted")
				}
				hit := stats.Plan != nil && stats.Plan.How == "factorized-acyclic"
				if hit {
					admitted++
					if budget == 1<<20 && q.name != "broad-c" && q.name != "held03" && q.count >= 100000 {
						compactLow++
					}
					if q.count < 50000 {
						low++
					}
					if q.name == "broad-c" {
						high++
					}
				} else {
					ordinary++
				}
				t.Logf("layout%s cohort%s budget%d true%d admitted%v scans%d peak%d candidateNs%d", l.name, q.name, budget, q.count, hit, len(stats.Scans), stats.Peak, actualNS)
				if hit && stats.Peak > budget {
					t.Fatal("native grant", stats.Peak, budget)
				}
			}
		}
	}
	t.Logf("extra low-grant high admissions%d", compactLow)
	if admitted < 4 || high != 4 || low != 0 || ordinary == 0 {
		t.Fatal("admission/fallback", admitted, high, low, ordinary)
	}
}
func TestNativeFactorizedNullable5523(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	ctx := context.Background()
	schema := &TypedSchema{}
	if e = schema.UnmarshalJSON([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"k","type":"text","nullable":true},{"name":"j","type":"int64","nullable":true},{"name":"v","type":"int64","nullable":true,"optional":true}],"key":["id"]}`)); e != nil {
		t.Fatal(e)
	}
	makeRoot := func(name string, n int, mode string) *RecordsRoot {
		r, e := s.TypedCreate(schema, name)
		if e != nil {
			t.Fatal(e)
		}
		b := &TypedBatch{}
		for i := range n {
			row := map[string]any{"id": i, "k": "hot", "j": 1, "v": 0}
			if i%19 == 0 {
				row["k"] = nil
			}
			if i%23 == 0 {
				row["j"] = nil
			}
			if mode == "center" {
				switch i % 5 {
				case 0:
					row["v"] = int64(math.MaxInt64)
				case 1:
					row["v"] = int64(math.MinInt64)
				case 2:
					row["v"] = int64(1)
				case 3:
					row["v"] = nil
				case 4:
					delete(row, "v")
				}
			} else if mode == "all-null" {
				row["v"] = nil
			}
			raw, e := json.Marshal(map[string]any{"op": "put", "row": row})
			if e != nil {
				t.Fatal(e)
			}
			b.Raw = append(b.Raw, raw)
		}
		res, e := s.TypedCommit(r.ID, b)
		if e != nil {
			t.Fatal(e)
		}
		return res.Root
	}
	a, h, c := makeRoot("center", 512, "center"), makeRoot("h", 64, "dimension"), makeRoot("c", 64, "dimension")
	none := makeRoot("all-null", 512, "all-null")
	source := func(r *RecordsRoot) SQLFrom {
		return SQLFrom{Records: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}
	}
	for i, r := range []*RecordsRoot{a, none} {
		var nh, nc, count int64
		var total, term, weight big.Int
		present := false
		for j := 0; j < 64; j++ {
			if j%19 != 0 {
				nh++
			}
			if j%23 != 0 {
				nc++
			}
		}
		w := nh * nc
		for j := 0; j < 512; j++ {
			if j%19 == 0 || j%23 == 0 {
				continue
			}
			count += w
			if i == 1 {
				continue
			}
			var v int64
			switch j % 5 {
			case 0:
				v = math.MaxInt64
			case 1:
				v = math.MinInt64
			case 2:
				v = 1
			default:
				continue
			}
			present = true
			term.SetInt64(v)
			weight.SetInt64(w)
			total.Add(&total, term.Mul(&term, &weight))
		}
		req := SQLRequest{Version: sqlVersion, SQL: "select count(*),sum(p.v) from p join h on p.k=h.k join c on p.j=c.j", From: map[string]SQLFrom{"p": source(r), "h": source(h), "c": source(c)}}
		var got, prior []byte
		end, e := s.SQL(ctx, &req, func(*SQLHead) error { return nil }, func(b []byte) error { got = bytes.Clone(b); return nil })
		if e != nil {
			t.Fatal(e)
		}
		forced := req
		forced.SQL = strings.Replace(req.SQL, "count(*),sum(p.v)", "sum(p.v),count(*)", 1)
		other, e := s.SQL(ctx, &forced, func(*SQLHead) error { return nil }, func(b []byte) error { prior = swapOracle5523(t, b); return nil })
		if e != nil {
			t.Fatal(e)
		}
		want := []byte(fmt.Sprintf("[%d,null]", count))
		if present {
			want = []byte(fmt.Sprintf("[%d,%q]", count, total.String()))
		}
		if !bytes.Equal(got, want) || !bytes.Equal(prior, want) {
			t.Fatal("signed/null exact", string(got), string(prior), string(want))
		}
		var st, old sqlStats
		if e = json.Unmarshal(end.Stats, &st); e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(other.Stats, &old); e != nil {
			t.Fatal(e)
		}
		if st.Plan == nil || st.Plan.How != "factorized-acyclic" || old.Plan != nil && old.Plan.How == "factorized-acyclic" {
			t.Fatal("signed/null admission", st.Plan, old.Plan)
		}
		t.Logf("nullable profile%d exact%s", i, got)
	}
	// Multiple admitted legal shapes share one central column; including SUM
	// of that same column catches accidental projection alias assumptions.
	accepted := 0
	for _, cfg := range []struct {
		q, key, sum string
		same        bool
	}{
		{"from p join h on p.j=h.j join c on p.j=c.j", "j", "v", false},
		{"from p join h on p.j=h.j join c on p.j=c.j", "j", "j", false},
		{"from c join p on p.j=c.j join h on p.j=h.j", "j", "v", false},
		{"from p join h on p.j=h.j join c on p.j=c.j", "j", "v", true},
		{"from p join h on p.k=h.k join c on p.k=c.k", "k", "v", false},
	} {
		mod := 19
		if cfg.key == "j" {
			mod = 23
		}
		var nd, count int64
		for j := 0; j < 64; j++ {
			if j%mod != 0 {
				nd++
			}
		}
		var total, term, weight big.Int
		present := false
		weight.SetInt64(nd * nd)
		for j := 0; j < 512; j++ {
			if j%mod == 0 {
				continue
			}
			count += nd * nd
			if cfg.sum == "j" {
				term.SetInt64(1)
				present = true
			} else {
				switch j % 5 {
				case 0:
					term.SetInt64(math.MaxInt64)
				case 1:
					term.SetInt64(math.MinInt64)
				case 2:
					term.SetInt64(1)
				default:
					continue
				}
				present = true
			}
			total.Add(&total, term.Mul(&term, &weight))
		}
		want := []byte(fmt.Sprintf("[%d,null]", count))
		if present {
			want = []byte(fmt.Sprintf("[%d,%q]", count, total.String()))
		}
		second := c
		if cfg.same {
			second = h
		}
		req := SQLRequest{Version: sqlVersion, SQL: "select count(*),sum(p." + cfg.sum + ") " + cfg.q, From: map[string]SQLFrom{"p": source(a), "h": source(h), "c": source(second)}}
		var got, prior []byte
		end, e := s.SQL(ctx, &req, func(*SQLHead) error { return nil }, func(b []byte) error { got = bytes.Clone(b); return nil })
		if e != nil {
			t.Fatal(cfg, e)
		}
		forced := req
		forced.SQL = "select sum(p." + cfg.sum + "),count(*) " + cfg.q
		other, e := s.SQL(ctx, &forced, func(*SQLHead) error { return nil }, func(b []byte) error { prior = swapOracle5523(t, b); return nil })
		if e != nil || !bytes.Equal(got, want) || !bytes.Equal(prior, want) || end.Rows != 1 || other.Rows != 1 {
			t.Fatal(cfg, e, string(got), string(prior), string(want))
		}
		var st, old sqlStats
		if e = json.Unmarshal(end.Stats, &st); e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(other.Stats, &old); e != nil {
			t.Fatal(e)
		}
		hit := st.Plan != nil && st.Plan.How == "factorized-acyclic"
		if old.Plan != nil && old.Plan.How == "factorized-acyclic" {
			t.Fatal("ordinary unexpectedly admitted")
		}
		if hit {
			accepted++
			marker := errors.New("one callback failure")
			calls := 0
			_, e = s.SQL(ctx, &req, func(*SQLHead) error { return nil }, func(b []byte) error { calls++; return marker })
			if !errors.Is(e, marker) || calls != 1 {
				t.Fatal("callback", cfg, e, calls)
			}
		}
		t.Logf("shared-key %s sum%s same%v admitted%v exact%s", cfg.key, cfg.sum, cfg.same, hit, got)
	}
	if accepted == 0 {
		t.Fatal("no shared-central-key shape admitted")
	}

}

func swapOracle5523(t *testing.T, b []byte) []byte {
	t.Helper()
	var v []json.RawMessage
	if e := json.Unmarshal(b, &v); e != nil || len(v) != 2 {
		t.Fatal("ordinary swapped shape", string(b), e)
	}
	out, e := json.Marshal([]json.RawMessage{v[1], v[0]})
	if e != nil {
		t.Fatal(e)
	}
	return out
}

func TestNativeCompactFactorTable5523(t *testing.T) {
	ctx := context.Background()
	for _, budget := range []int64{64 << 10, 1 << 20, 4 << 20} {
		m, e := bagMemory(ctx, budget, t.TempDir(), 16<<20)
		if e != nil {
			t.Fatal(e)
		}
		x := &sqlExec{m: m}
		var held int64
		tab := sqlFactorIntTable{hint: 8}
		expected := map[int64]uint64{}
		pressure := false
		values := []int64{0, math.MinInt64, math.MaxInt64, -1, 1, 0, math.MinInt64}
		for i := 0; i < 6000; i++ {
			values = append(values, int64(i)*-7919)
		}
		for _, v := range values {
			prior := tab.get(v)
			var before uint64
			if prior != nil {
				before = *prior
			}
			e = tab.add(v, x, &held)
			if e != nil {
				if !errors.Is(e, errSQLFactorDeclined) {
					t.Fatal(e)
				}
				pressure = true
				after := tab.get(v)
				if after != nil && *after != before {
					t.Fatal("failed add changed value")
				}
				break
			}
			expected[v]++
			if held > budget/4 || m.peak > budget {
				t.Fatal("grant", held, m.peak, budget)
			}
		}
		if budget == 64<<10 && !pressure {
			t.Fatal("no bounded pressure")
		}
		for v, n := range expected {
			got := tab.get(v)
			if got == nil || *got != n {
				t.Fatal("exact count", budget, v, n, got)
			}
		}
		if tab.size != len(expected) {
			t.Fatal("cardinality", tab.size, len(expected))
		}
		if p := tab.get(0); p == nil {
			t.Fatal("zero key")
		} else {
			*p = math.MaxUint64
			if e = tab.add(0, x, &held); !errors.Is(e, errSQLFactorDeclined) || *p != math.MaxUint64 {
				t.Fatal("overflow")
			}
		}
		t.Logf("compact budget%d distinct%d slots%d charge%d peak%d declined%v", budget, tab.size, len(tab.slots), held, m.peak, pressure)
		m.charge(-held)
		m.close()
	}
}
