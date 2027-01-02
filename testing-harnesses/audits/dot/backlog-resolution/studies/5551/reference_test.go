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

type source5551 struct {
	Project string
	T, V    int64
}
type atom5551 struct {
	v  int64
	ok bool
}
type text5551 struct {
	s  string
	ok bool
}
type row5551 struct {
	project, group text5551
	v, val         atom5551
	t              int64
}
type stat5551 struct {
	rows, n int64
	sum     big.Int
	lo, hi  int64
}

func (s *stat5551) add(v atom5551, w int64) {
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
func (s *stat5551) merge(v *stat5551, w int64) {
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
func (s *stat5551) wire() []any {
	if s.n == 0 {
		return []any{int64(0), nil, nil, nil, nil}
	}
	mean, _ := new(big.Rat).SetFrac(&s.sum, big.NewInt(s.n)).Float64()
	return []any{s.n, s.sum.String(), s.lo, s.hi, mean}
}

type group5551 struct {
	n     int64
	stats [3]stat5551
}
type chain5551 struct {
	n    int64
	h, c stat5551
}

func factor5551(p, h, c []row5551, lo, hi int64, chain bool) (map[string][]byte, int64, int, int, error) {
	C := map[int64]*stat5551{}
	for _, r := range c {
		if !r.v.ok || r.t > hi {
			continue
		}
		a := C[r.v.v]
		if a == nil {
			a = &stat5551{}
			C[r.v.v] = a
		}
		a.add(r.val, 1)
	}
	H := map[string]*stat5551{}
	CH := map[string]*chain5551{}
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
				a = &chain5551{}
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
				a = &stat5551{}
				H[r.project.s] = a
			}
			a.add(r.val, 1)
		}
	}
	groups := map[text5551]*group5551{}
	total := int64(0)
	get := func(k text5551) *group5551 {
		g := groups[k]
		if g == nil {
			g = &group5551{}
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
func TestNativeGuardedAggregate5551(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5551"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	var source []source5551
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var r source5551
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
	makeRoot := func(name, side string, src []source5551, control bool) *RecordsRoot {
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
	load := func(r *RecordsRoot) []row5551 {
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
		var rows []row5551
		q := TypedScan{Fields: []string{"project", "v", "t", "val", "g"}, Limit: 4096}
		for {
			st, e := g.Scan(q, func(x *TypedRow) error {
				if len(x.Values) != 5 {
					return fmt.Errorf("source shape")
				}
				v := x.Values
				rows = append(rows, row5551{text5551{string(v[0].B), v[0].State == TypedPresent}, text5551{string(v[4].B), v[4].State == TypedPresent}, atom5551{v[1].Int(), v[1].State == TypedPresent}, atom5551{v[3].Int(), v[3].State == TypedPresent}, v[2].Int()})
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
	admitted, fallback := 0, 0
	starAdmit, chainAdmit := 0, 0
	checkedStop := false
	checkedInt := false
	for _, v := range fixtures {
		p, h, c := load(v.p), load(v.h), load(v.c)
		if len(h) != 6144 || len(c) != 6144 || len(p) != 4096 {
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
			want, total, nh, nc, e := factor5551(p, h, c, lo, hi, v.chain)
			if e != nil {
				t.Fatal(e)
			}
			var fields []string
			for _, alias := range []string{"p", "h", "c"} {
				for _, op := range []string{"count", "sum", "min", "max", "avg"} {
					fields = append(fields, fmt.Sprintf("%s(%s.val)", op, alias))
				}
			}
			join := "p.project=h.project join c on p.v=c.v"
			if v.chain {
				join = "p.project=h.project join c on h.v=c.v"
			}
			query := "select p.g,count(*)," + strings.Join(fields, ",") + " from p join h on " + join + " where h.v >= $1 and c.t <= $2 group by p.g"
			for _, budget := range []int64{4 << 20, 16 << 20} {
				req := SQLRequest{Version: sqlVersion, Memory: budget, Spill: 128 << 20, SQL: query, From: map[string]SQLFrom{"p": src(v.p), "h": src(v.h), "c": src(v.c)}, Params: []json.RawMessage{json.RawMessage(fmt.Sprint(lo)), json.RawMessage(fmt.Sprint(hi))}}
				got := map[string][]byte{}
				at := time.Now()
				end, e := s.SQL(ctx, &req, func(*SQLHead) error { return nil }, func(b []byte) error {
					var row []json.RawMessage
					if e := json.Unmarshal(b, &row); e != nil {
						return e
					}
					if len(row) != 17 {
						return fmt.Errorf("group output shape %d", len(row))
					}
					k := string(row[0])
					if _, ok := got[k]; ok {
						return fmt.Errorf("duplicate group")
					}
					got[k] = bytes.Clone(b)
					return nil
				})
				elapsed := time.Since(at).Nanoseconds()
				if e != nil || len(got) != len(want) || end.Rows != int64(len(want)) {
					t.Fatal(v.chain, v.control, q, budget, e, len(got), len(want))
				}
				for k, w := range want {
					if !same5551(got[k], w) {
						t.Fatal(v.chain, v.control, q.name, k, string(got[k]), string(w))
					}
				}
				var stats sqlStats
				if e = json.Unmarshal(end.Stats, &stats); e != nil {
					t.Fatal(e)
				}
				hit := guarded5551(stats.Plan)
				if hit {
					admitted++
					if v.chain {
						chainAdmit++
						if stats.Plan.How != "factorized-guarded-chain" {
							t.Fatal("chain shape")
						}
					} else {
						starAdmit++
						if stats.Plan.How != "factorized-guarded-star" {
							t.Fatal("star shape")
						}
					}
					if stats.Peak > budget {
						t.Fatal("invalid admission")
					}
				} else {
					fallback++
				}
				forced := req
				forced.SQL = strings.Replace(query, "p.g,count(*),", "count(*),p.g,", 1)
				stock := map[string][]byte{}
				at = time.Now()
				other, e := s.SQL(ctx, &forced, func(*SQLHead) error { return nil }, func(b []byte) error {
					var row []json.RawMessage
					if e := json.Unmarshal(b, &row); e != nil {
						return e
					}
					if len(row) != 17 {
						return fmt.Errorf("ordinary width")
					}
					row[0], row[1] = row[1], row[0]
					k := string(row[0])
					if _, ok := stock[k]; ok {
						return fmt.Errorf("duplicate ordinary group")
					}
					raw, e := json.Marshal(row)
					stock[k] = raw
					return e
				})
				ordinaryNS := time.Since(at).Nanoseconds()
				if e != nil || len(stock) != len(want) || other.Rows != int64(len(want)) {
					t.Fatal("ordinary", e)
				}
				var stockStats sqlStats
				if e = json.Unmarshal(other.Stats, &stockStats); e != nil || guarded5551(stockStats.Plan) {
					t.Fatal("forced ordinary plan", e)
				}
				for k, w := range want {
					if !same5551(stock[k], w) || !same5551(got[k], stock[k]) {
						t.Fatal("ordinary parity", q.name, k, string(got[k]), string(stock[k]), string(w))
					}
				}
				if hit && !checkedStop {
					checkedStop = true
					stop := errors.New("test callback stop")
					calls := 0
					_, e := s.SQL(ctx, &req, func(*SQLHead) error { return nil }, func([]byte) error { calls++; return stop })
					if !errors.Is(e, stop) || calls != 1 {
						t.Fatal("callback", e, calls)
					}
				}
				if hit && budget == 16<<20 && q.name == "held06" && !checkedInt {
					ir := req
					ir.Memory = 64 << 20
					ir.SQL = strings.ReplaceAll(query, "p.g", "p.v")
					as := map[string][]byte{}
					read := func(dst map[string][]byte, swap bool) func([]byte) error {
						return func(b []byte) error {
							var row []json.RawMessage
							if e := json.Unmarshal(b, &row); e != nil {
								return e
							}
							if len(row) != 17 {
								return fmt.Errorf("integer group width")
							}
							if swap {
								row[0], row[1] = row[1], row[0]
							}
							k := string(row[0])
							if _, ok := dst[k]; ok {
								return fmt.Errorf("duplicate int group")
							}
							data, e := json.Marshal(row)
							dst[k] = data
							return e
						}
					}
					ie, e := s.SQL(ctx, &ir, func(*SQLHead) error { return nil }, read(as, false))
					if e != nil {
						t.Fatal("int group", e)
					}
					var is sqlStats
					if e = json.Unmarshal(ie.Stats, &is); e != nil || is.Plan == nil || is.Plan.How != "factorized-guarded-star" {
						t.Fatal("int group not admitted", e)
					}
					fo := ir
					fo.SQL = strings.Replace(ir.SQL, "p.v,count(*),", "count(*),p.v,", 1)
					bs := map[string][]byte{}
					oe, e := s.SQL(ctx, &fo, func(*SQLHead) error { return nil }, read(bs, true))
					if e != nil || ie.Rows != oe.Rows || len(as) != len(bs) {
						t.Fatal("int ordinary", e)
					}
					for k, v := range as {
						if !same5551(v, bs[k]) {
							t.Fatal("int group parity", k, string(v), string(bs[k]))
						}
					}
					checkedInt = true
					t.Logf("integer group exact groups%d peak%d", len(as), is.Peak)
				}
				if hit && budget == 16<<20 && q.name == "held06" {
					ordered := req
					ordered.SQL = query + " order by p.g"
					n := 0
					oe, e := s.SQL(ctx, &ordered, func(*SQLHead) error { return nil }, func(b []byte) error {
						var row []json.RawMessage
						if e := json.Unmarshal(b, &row); e != nil {
							return e
						}
						if !same5551(b, want[string(row[0])]) {
							return fmt.Errorf("ordered parity")
						}
						n++
						return nil
					})
					if e != nil || n != len(want) {
						t.Fatal("ordered", e)
					}
					var ss sqlStats
					if e = json.Unmarshal(oe.Stats, &ss); e != nil || guarded5551(ss.Plan) {
						t.Fatal("ordered fallback")
					}
				}
				t.Logf("chain%v nullable%v cohort%s budget%d source%d joined%d groups%d hkeys%d ckeys%d admitted%v scans%d peak%d stockPeak%d candidateNs%d ordinaryNs%d", v.chain, v.control, q.name, budget, len(p)+len(h)+len(c), total, len(want), nh, nc, hit, len(stats.Scans), stats.Peak, stockStats.Peak, elapsed, ordinaryNS)
			}
		}
	}
	if admitted == 0 || fallback == 0 || !checkedStop || !checkedInt || starAdmit == 0 || chainAdmit == 0 {
		t.Fatal("admission controls", admitted, fallback, checkedStop, starAdmit, chainAdmit)
	}

}

func same5551(a, b []byte) bool {
	var x, y []json.RawMessage
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil || len(x) != len(y) {
		return false
	}
	for i := range x {
		if bytes.Equal(x[i], y[i]) {
			continue
		}
		if i != 6 && i != 11 && i != 16 {
			return false
		}
		var u, v float64
		if bytes.Equal(x[i], []byte("null")) || bytes.Equal(y[i], []byte("null")) || json.Unmarshal(x[i], &u) != nil || json.Unmarshal(y[i], &v) != nil || math.Float64bits(u) != math.Float64bits(v) {
			return false
		}
	}
	return true
}

func TestNativeFGWide5551(t *testing.T) {
	for _, v := range []int64{math.MinInt64, math.MaxInt64, -1, 0, 1} {
		var a sqlFGStat
		w := uint64(math.MaxInt64 / 3)
		if !a.add(TypedInt(v), w) {
			t.Fatal("add")
		}
		var b sqlFGStat
		if !b.merge(&a, 3) {
			t.Fatal("merge")
		}
		if !b.add(TypedInt(-v), 1) || b.n != math.MaxInt64 {
			t.Fatal("count")
		}
		want := new(big.Int).Mul(big.NewInt(v), new(big.Int).SetUint64(w*3))
		want.Add(want, big.NewInt(-v))
		if tqBig(b.value("sum").Num).Cmp(want) != 0 {
			t.Fatal("sum")
		}
		avg, _ := new(big.Rat).SetFrac(want, new(big.Int).SetUint64(b.n)).Float64()
		countVal, minVal, maxVal := b.value("count"), b.value("min"), b.value("max")
		if math.Float64bits(b.value("avg").F) != math.Float64bits(avg) || countVal.Int() != math.MaxInt64 || minVal.Int() != min(v, -v) || maxVal.Int() != max(v, -v) {
			t.Fatal("aggregate")
		}
		old := b
		if b.add(TypedInt(v), 1) || b != old || b.merge(&a, 1) || b != old {
			t.Fatal("overflow")
		}
		if !b.add(TypedValue{State: TypedNull}, math.MaxUint64) || b != old {
			t.Fatal("NULL")
		}
	}
	var a sqlFGStat
	countVal := a.value("count")
	if a.value("sum").State != TypedNull || a.value("avg").State != TypedNull || countVal.Int() != 0 {
		t.Fatal("empty")
	}
}

func guarded5551(p *BagStats) bool {
	return p != nil && (p.How == "factorized-guarded-star" || p.How == "factorized-guarded-chain")
}
