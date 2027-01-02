package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"os"
	"slices"
	"testing"
	"time"
)

type event5476 struct {
	Project, Filename, Key, SHA256 string
	T, V                           int64
}

func TestNativeFactorizedAcyclicAggregate5476(t *testing.T) {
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
	}{{"crossover", 999, 950}, {"near", 990, 950}, {"selective-c", 900, 100}, {"broad-c", 750, 250}} {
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
	type charge struct {
		rows, bytes, ns int64
		calls           int
	}
	add := func(a, b charge) charge {
		return charge{a.rows + b.rows, a.bytes + b.bytes, a.ns + b.ns, a.calls + b.calls}
	}
	run := func(r SQLRequest, emit func([]byte) error) (charge, error) {
		start := time.Now()
		end, e := s.SQL(ctx, &r, func(*SQLHead) error { return nil }, emit)
		c := charge{ns: time.Since(start).Nanoseconds(), calls: 1}
		if e != nil {
			return c, e
		}
		var st sqlStats
		if e = json.Unmarshal(end.Stats, &st); e != nil {
			return c, e
		}
		for _, x := range st.Scans {
			if x.RelStats != nil {
				c.rows += x.Rows
				c.bytes += x.BytesRead
			}
		}
		return c, nil
	}
	// An explicit empty-control based on the same real domain.
	qs = append(qs, qspec{name: "empty", low: math.MaxInt64, high: math.MinInt64})
	for _, l := range layouts {
		for _, q := range qs {
			for _, budget := range []int64{1 << 20, 4 << 20} {
				req := SQLRequest{Version: sqlVersion, Memory: budget, Spill: 16 << 20, SQL: "select count(*),sum(p.v) from p join h on p.project=h.project join c on p.v=c.v where h.v >= $1 and c.t <= $2", Params: []json.RawMessage{json.RawMessage(fmt.Sprint(q.low)), json.RawMessage(fmt.Sprint(q.high))}, From: map[string]SQLFrom{"p": source(p), "h": source(l.h), "c": source(l.c)}}
				var stock []byte
				ordinary, e := run(req, func(b []byte) error { stock = bytes.Clone(b); return nil })
				if e != nil {
					t.Fatal("stock", l.name, q.name, e)
				}
				expected := []byte(fmt.Sprintf("[%d,%q]", q.count, fmt.Sprint(q.sum)))
				if q.count == 0 {
					expected = []byte("[0,null]")
				}
				if !bytes.Equal(stock, expected) {
					t.Fatal("stock oracle", string(stock), string(expected))
				}
				h := map[string]uint64{}
				c := map[int64]uint64{}
				var memory int64
				hr := SQLRequest{Version: sqlVersion, Memory: budget, Spill: 16 << 20, SQL: "select project,count(*) from h where v >= $1 group by project", Params: req.Params[:1], From: map[string]SQLFrom{"h": source(l.h)}}
				hc, e := run(hr, func(b []byte) error {
					var v []json.RawMessage
					if e := json.Unmarshal(b, &v); e != nil || len(v) != 2 {
						return fmt.Errorf("held project")
					}
					var k string
					var n uint64
					if string(v[0]) == "null" {
						return nil
					}
					if e := json.Unmarshal(v[0], &k); e != nil {
						return e
					}
					if e := json.Unmarshal(v[1], &n); e != nil {
						return e
					}
					memory += int64(96 + len(k))
					h[k] = n
					return nil
				})
				if e != nil {
					t.Fatal(e)
				}
				cr := SQLRequest{Version: sqlVersion, Memory: budget, Spill: 16 << 20, SQL: "select v,count(*) from c where t <= $1 group by v", Params: []json.RawMessage{req.Params[1]}, From: map[string]SQLFrom{"c": source(l.c)}}
				cc, e := run(cr, func(b []byte) error {
					var v []json.RawMessage
					if e := json.Unmarshal(b, &v); e != nil || len(v) != 2 {
						return fmt.Errorf("held value")
					}
					var k int64
					var n uint64
					if string(v[0]) == "null" {
						return nil
					}
					if e := json.Unmarshal(v[0], &k); e != nil {
						return e
					}
					if e := json.Unmarshal(v[1], &n); e != nil {
						return e
					}
					memory += 96
					c[k] = n
					return nil
				})
				if e != nil {
					t.Fatal(e)
				}
				// Reference retains only bounded grouped states; report inputs even on
				// declined case. Native candidate must enforce budget during construction.
				if memory > budget/4 {
					t.Logf("layout%s cohort%s memory%d keys%d/%d charge%d declined", l.name, q.name, budget, len(h), len(c), memory)
					continue
				}
				pr := SQLRequest{Version: sqlVersion, Memory: budget, Spill: 16 << 20, SQL: "select project,v from p", From: map[string]SQLFrom{"p": source(p)}}
				var count uint64
				var sum, term, weight big.Int
				pc, e := run(pr, func(b []byte) error {
					var x []json.RawMessage
					if e := json.Unmarshal(b, &x); e != nil || len(x) != 2 {
						return fmt.Errorf("central row")
					}
					if string(x[0]) == "null" || string(x[1]) == "null" {
						return nil
					}
					var project string
					var v int64
					if e := json.Unmarshal(x[0], &project); e != nil {
						return e
					}
					if e := json.Unmarshal(x[1], &v); e != nil {
						return e
					}
					hi, w := bits.Mul64(h[project], c[v])
					if hi != 0 || w > math.MaxInt64-count {
						return fmt.Errorf("count overflow")
					}
					count += w
					term.SetInt64(v)
					weight.SetUint64(w)
					sum.Add(&sum, term.Mul(&term, &weight))
					return nil
				})
				if e != nil {
					t.Fatal(e)
				}
				got := []byte(fmt.Sprintf("[%d,%q]", count, sum.String()))
				if count == 0 {
					got = []byte("[0,null]")
				}
				if !bytes.Equal(got, stock) {
					t.Fatal("factorized exact", l.name, q.name, string(got), string(stock))
				}
				var warm []byte
				wc, e := run(req, func(b []byte) error { warm = bytes.Clone(b); return nil })
				if e != nil || !bytes.Equal(warm, stock) {
					t.Fatal("warm", e)
				}
				t.Logf("layout%s cohort%s memory%d keys%d/%d charge%d matches%d stock%+v warm%+v factorized%+v held%+v center%+v", l.name, q.name, budget, len(h), len(c), memory, count, ordinary, wc, add(add(hc, cc), pc), add(hc, cc), pc)
			}
		}
	}
}
