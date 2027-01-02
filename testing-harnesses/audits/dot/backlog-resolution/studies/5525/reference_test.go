package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

type source5525 struct {
	Project string
	T, V    int64
}
type atom5525 struct {
	v  int64
	ok bool
}
type text5525 struct {
	s  string
	ok bool
}
type row5525 struct {
	project, group text5525
	v, val         atom5525
	t              int64
}
type stat5525 struct {
	rows, n int64
	sum     big.Int
	lo, hi  int64
}

func (s *stat5525) add(v atom5525, w int64) {
	s.rows += w
	if !v.ok || w == 0 {
		return
	}
	if s.n == 0 {
		s.lo, s.hi = v.v, v.v
	} else {
		s.lo = min(s.lo, v.v)
		s.hi = max(s.hi, v.v)
	}
	s.n += w
	var a, b big.Int
	a.SetInt64(v.v)
	b.SetInt64(w)
	s.sum.Add(&s.sum, a.Mul(&a, &b))
}
func (s *stat5525) merge(v *stat5525, w int64) {
	s.rows += v.rows * w
	if v.n == 0 || w == 0 {
		return
	}
	if s.n == 0 {
		s.lo, s.hi = v.lo, v.hi
	} else {
		s.lo = min(s.lo, v.lo)
		s.hi = max(s.hi, v.hi)
	}
	s.n += v.n * w
	var b, z big.Int
	b.SetInt64(w)
	s.sum.Add(&s.sum, z.Mul(&v.sum, &b))
}
func (s *stat5525) wire() []any {
	if s.n == 0 {
		return []any{int64(0), nil, nil, nil}
	}
	return []any{s.n, s.sum.String(), s.lo, s.hi}
}

type group5525 struct {
	n     int64
	stats [3]stat5525
}
type chain5525 struct {
	n    int64
	h, c stat5525
}

func factor5525(p, h, c []row5525, lo, hi int64, chain bool) (map[string][]byte, int64, int, int, error) {
	C := map[int64]*stat5525{}
	for _, r := range c {
		if !r.v.ok || r.t > hi {
			continue
		}
		a := C[r.v.v]
		if a == nil {
			a = &stat5525{}
			C[r.v.v] = a
		}
		a.add(r.val, 1)
	}
	H := map[string]*stat5525{}
	CH := map[string]*chain5525{}
	if chain {
		for _, r := range h {
			if !r.project.ok || !r.v.ok || r.v.v < lo {
				continue
			}
			z := C[r.v.v]
			if z == nil {
				continue
			}
			a := CH[r.project.s]
			if a == nil {
				a = &chain5525{}
				CH[r.project.s] = a
			}
			a.n += z.rows
			a.h.add(r.val, z.rows)
			a.c.merge(z, 1)
		}
	} else {
		for _, r := range h {
			if !r.project.ok || !r.v.ok || r.v.v < lo {
				continue
			}
			a := H[r.project.s]
			if a == nil {
				a = &stat5525{}
				H[r.project.s] = a
			}
			a.add(r.val, 1)
		}
	}
	groups := map[text5525]*group5525{}
	total := int64(0)
	get := func(k text5525) *group5525 {
		g := groups[k]
		if g == nil {
			g = &group5525{}
			groups[k] = g
		}
		return g
	}
	for _, r := range p {
		if !r.project.ok {
			continue
		}
		if chain {
			a := CH[r.project.s]
			if a == nil {
				continue
			}
			g := get(r.group)
			g.n += a.n
			total += a.n
			g.stats[0].add(r.val, a.n)
			g.stats[1].merge(&a.h, 1)
			g.stats[2].merge(&a.c, 1)
		} else {
			if !r.v.ok {
				continue
			}
			a, b := H[r.project.s], C[r.v.v]
			if a == nil || b == nil {
				continue
			}
			w := a.rows * b.rows
			g := get(r.group)
			g.n += w
			total += w
			g.stats[0].add(r.val, w)
			g.stats[1].merge(a, b.rows)
			g.stats[2].merge(b, a.rows)
		}
	}
	out := map[string][]byte{}
	for key, g := range groups {
		var k any
		if key.ok {
			k = key.s
		}
		v := []any{k, g.n}
		for i := range g.stats {
			if g.stats[i].rows != g.n {
				return nil, 0, 0, 0, fmt.Errorf("bag cardinality")
			}
			v = append(v, g.stats[i].wire()...)
		}
		b, e := json.Marshal(v)
		if e != nil {
			return nil, 0, 0, 0, e
		}
		kb, e := json.Marshal(k)
		if e != nil {
			return nil, 0, 0, 0, e
		}
		out[string(kb)] = b
	}
	return out, total, len(H) + len(CH), len(C), nil
}
func TestNativeGuardedAggregate5525(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5525"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	var source []source5525
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var r source5525
		if e = json.Unmarshal(sc.Bytes(), &r); e != nil {
			t.Fatal(e)
		}
		source = append(source, r)
	}
	if e = sc.Err(); e != nil || len(source) != 21559 {
		t.Fatal(len(source), e)
	}
	h0, c0 := source[2048:8192], source[1024:7168]
	var hv, ct []int64
	for _, r := range h0 {
		hv = append(hv, r.V)
	}
	for _, r := range c0 {
		ct = append(ct, r.T)
	}
	slices.Sort(hv)
	slices.Sort(ct)
	ctx := context.Background()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	schema := &TypedSchema{}
	if e = schema.UnmarshalJSON([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text","nullable":true},{"name":"v","type":"int64","nullable":true},{"name":"t","type":"int64"},{"name":"val","type":"int64","nullable":true,"optional":true},{"name":"g","type":"text","nullable":true}],"key":["id"]}`)); e != nil {
		t.Fatal(e)
	}
	makeRoot := func(name, side string, src []source5525, control bool) *RecordsRoot {
		t.Helper()
		r, e := s.TypedCreate(schema, name)
		if e != nil {
			t.Fatal(e)
		}
		for at := 0; at < len(src); at += 256 {
			b := &TypedBatch{}
			for i := at; i < min(at+256, len(src)); i++ {
				x := src[i]
				val := x.V
				if side == "c" {
					val = x.T%1000000000 - 500000000
				}
				m := map[string]any{"id": i, "project": x.Project, "v": x.V, "t": x.T, "val": val, "g": x.Project}
				if control {
					if i%29 == 0 {
						m["project"] = nil
					}
					if i%31 == 0 {
						m["v"] = nil
					}
					if i%17 == 0 {
						m["val"] = nil
					}
					if i%23 == 0 {
						delete(m, "val")
					}
					if i%43 == 0 {
						m["g"] = nil
					}
				}
				q, e := json.Marshal(map[string]any{"op": "put", "row": m})
				if e != nil {
					t.Fatal(e)
				}
				b.Raw = append(b.Raw, q)
			}
			res, e := s.TypedCommit(r.ID, b)
			if e != nil {
				t.Fatal(e)
			}
			r = res.Root
		}
		return r
	}
	type fixture struct {
		p, h, c        *RecordsRoot
		chain, control bool
	}
	var fixtures []fixture
	for _, chain := range []bool{false, true} {
		for _, ctrl := range []bool{false, true} {
			p := source[:4096]
			if chain {
				p = source[:1024]
			}
			name := fmt.Sprintf("%v%v", chain, ctrl)
			fixtures = append(fixtures, fixture{makeRoot(name+"p", "p", p, ctrl), makeRoot(name+"h", "h", h0, ctrl), makeRoot(name+"c", "c", c0, ctrl), chain, ctrl})
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	load := func(r *RecordsRoot) []row5525 {
		t.Helper()
		g, e := s.TypedOpen(r.ID, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		defer g.Close()
		actual, e := s.RecordsRootAt(r.ID, r.Gen)
		if e != nil || actual.Commitment() != r.Commitment() {
			t.Fatal("root", e)
		}
		var rows []row5525
		q := TypedScan{Fields: []string{"project", "v", "t", "val", "g"}, Limit: 4096}
		for {
			st, e := g.Scan(q, func(x *TypedRow) error {
				if len(x.Values) != 5 {
					return fmt.Errorf("source shape")
				}
				v := x.Values
				rows = append(rows, row5525{text5525{string(v[0].B), v[0].State == TypedPresent}, text5525{string(v[4].B), v[4].State == TypedPresent}, atom5525{v[1].Int(), v[1].State == TypedPresent}, atom5525{v[3].Int(), v[3].State == TypedPresent}, v[2].Int()})
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			if st.Next == "" {
				break
			}
			if st.Next == q.After {
				t.Fatal("stalled")
			}
			q.After = st.Next
		}
		return rows
	}
	src := func(r *RecordsRoot) SQLFrom {
		return SQLFrom{Records: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}
	}
	for _, v := range fixtures {
		p, h, c := load(v.p), load(v.h), load(v.c)
		if len(h) != 6144 || len(c) != 6144 || len(p) != 4096 && !v.chain || len(p) != 1024 && v.chain {
			t.Fatal("source rows", len(p), len(h), len(c))
		}
		cases := []struct {
			name string
			h, c int
		}{{"near", 990, 950}, {"broad", 750, 250}, {"held04", 650, 350}, {"held06", 250, 500}}
		if v.control {
			cases = cases[1:2]
		}
		for _, q := range cases {
			lo, hi := hv[min(len(hv)-1, len(hv)*q.h/1000)], ct[min(len(ct)-1, len(ct)*q.c/1000)]
			want, total, nh, nc, e := factor5525(p, h, c, lo, hi, v.chain)
			if e != nil {
				t.Fatal(e)
			}
			var fields []string
			for _, alias := range []string{"p", "h", "c"} {
				for _, op := range []string{"count", "sum", "min", "max"} {
					fields = append(fields, fmt.Sprintf("%s(%s.val)", op, alias))
				}
			}
			join := "p.project=h.project join c on p.v=c.v"
			if v.chain {
				join = "p.project=h.project join c on h.v=c.v"
			}
			query := "select p.g,count(*)," + strings.Join(fields, ",") + " from p join h on " + join + " where h.v >= $1 and c.t <= $2 group by p.g"
			req := SQLRequest{Version: sqlVersion, SQL: query, From: map[string]SQLFrom{"p": src(v.p), "h": src(v.h), "c": src(v.c)}, Params: []json.RawMessage{json.RawMessage(fmt.Sprint(lo)), json.RawMessage(fmt.Sprint(hi))}}
			got := map[string][]byte{}
			at := time.Now()
			end, e := s.SQL(ctx, &req, func(*SQLHead) error { return nil }, func(b []byte) error {
				var row []json.RawMessage
				if e := json.Unmarshal(b, &row); e != nil {
					return e
				}
				if len(row) != 14 {
					return fmt.Errorf("group output shape %d", len(row))
				}
				k := string(row[0])
				if _, ok := got[k]; ok {
					return fmt.Errorf("duplicate group")
				}
				got[k] = bytes.Clone(b)
				return nil
			})
			if e != nil || len(got) != len(want) || end.Rows != int64(len(want)) {
				t.Fatal(v.chain, v.control, q, e, len(got), len(want))
			}
			for k, w := range want {
				if !bytes.Equal(got[k], w) {
					t.Fatal(v.chain, v.control, q.name, k, string(got[k]), string(w))
				}
			}
			t.Logf("chain%v nullable%v cohort%s source%d joined%d groups%d hkeys%d ckeys%d ordinaryNs%d", v.chain, v.control, q.name, len(p)+len(h)+len(c), total, len(want), nh, nc, time.Since(at).Nanoseconds())
		}
	}
}
