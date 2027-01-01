package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The reference: relations as rows of plain Go values (nil: null) and operators by definition, which share no code with the engine.
type df257Rel struct {
	fs   []tqField
	rows [][]any // int64, float64, string
}

func df257Fields(text string) (out []tqField) {
	for _, w := range strings.Fields(text) {
		name, kind, _ := strings.Cut(w, ":")
		f := tqField{Name: name}
		if f.Type.UnmarshalText([]byte(kind)) != nil {
			panic(kind)
		}
		f.seal()
		out = append(out, f)
	}
	return out
}

func df257Col(f *tqField, c *tqCol, r int, v any) {
	c.state[r] = TypedPresent
	switch x := v.(type) {
	case nil:
		c.state[r] = TypedNull
	case int64:
		c.n[r] = typedOfInt(x)
	case *big.Int:
		c.n[r] = typedI128{new(big.Int).Rsh(x, 64).Int64(), new(big.Int).And(x, new(big.Int).SetUint64(math.MaxUint64)).Uint64()}
	case float64:
		c.f[r] = x
	case string:
		c.b[r] = []byte(x)
	}
}

func df257Val(f *tqField, c *tqCol, r int) any {
	if c.state[r] == TypedNull {
		return nil
	}
	if c.state[r] != TypedPresent {
		panic("a field is neither null nor a value")
	}
	switch f.class {
	case tqClassInt:
		if x := tqBig(c.n[r]); !x.IsInt64() {
			return x
		}
		return int64(c.n[r].lo)
	case tqClassFloat:
		return c.f[r]
	}
	return string(c.b[r])
}

// df257Src gives rows in batches of changing size, some rows of which are not meant, and spoils each batch when the next is asked for.
type df257Src struct {
	rel    *df257Rel
	rng    *rand.Rand
	at     int
	size   int
	order  []tqOrdered
	batch  bagBatch
	closed int
	fail   func(at int) error
	st     BagStats
}

func (x *df257Src) fields() []tqField    { return x.rel.fs }
func (x *df257Src) ordered() []tqOrdered { return x.order }
func (x *df257Src) stats() *BagStats     { return &x.st }
func (x *df257Src) close()               { x.closed++ }
func (x *df257Src) next() (*bagBatch, error) {
	for i := range x.batch.cols { // what was lent is gone
		c := &x.batch.cols[i]
		for r := range c.state {
			c.state[r] = TypedUnread
			if c.b != nil {
				for k := range c.b[r] {
					c.b[r][k] = '#'
				}
			}
		}
	}
	if x.closed > 0 {
		panic("next after close")
	}
	if x.fail != nil {
		if err := x.fail(x.at); err != nil {
			return nil, err
		}
	}
	if x.at >= len(x.rel.rows) {
		return nil, nil
	}
	n := min(1+x.rng.IntN(x.size), len(x.rel.rows)-x.at)
	holes := x.rng.IntN(3) == 0
	cols := make([]tqCol, len(x.rel.fs))
	total := n
	if holes {
		total = 2 * n
	}
	for i := range cols {
		cols[i].reset(x.rel.fs[i].class, total)
		for r := range cols[i].state {
			cols[i].state[r] = TypedUnread
		}
	}
	x.batch = bagBatch{n: total, cols: cols}
	for k := range n {
		r := k
		if holes {
			r = 2*k + x.rng.IntN(2)
			x.batch.sel = append(x.batch.sel, int32(r))
		}
		for i := range cols {
			df257Col(&x.rel.fs[i], &cols[i], r, x.rel.rows[x.at+k][i])
		}
	}
	x.at += n
	return &x.batch, nil
}

func df257Lines(rows [][]any) []string {
	out := make([]string, len(rows))
	var b []byte
	for i, r := range rows {
		b = b[:0]
		for _, v := range r {
			switch x := v.(type) {
			case nil:
				b = append(b, "null"...)
			case int64:
				b = strconv.AppendInt(b, x, 10)
			case *big.Int:
				b = x.Append(b, 10)
			case float64:
				if x != x {
					x = math.Inf(1)
					b = append(b, '!')
				}
				b = strconv.AppendUint(append(b, 'f'), math.Float64bits(x), 16)
			case string:
				b = append(strconv.AppendInt(append(b, 's'), int64(len(x)), 10), x...)
			}
			b = append(b, '|')
		}
		out[i] = string(b)
	}
	return out
}

// df257Read takes all rows out of an operator.
func df257Read(x bagOp) (out [][]any, err error) {
	fs := x.fields()
	for {
		b, err := x.next()
		if err != nil || b == nil {
			return out, err
		}
		if b.rows() == 0 {
			return out, errors.New("an empty batch")
		}
		last := -1
		for i := range b.rows() {
			r := b.at(i)
			if r <= last || r >= b.n {
				return out, errors.New("sel is not ascending")
			}
			last = r
			row := make([]any, len(fs))
			for k := range fs {
				row[k] = df257Val(&fs[k], &b.cols[k], r)
			}
			out = append(out, row)
		}
	}
}

func df257Bag(t *testing.T, what string, got, want [][]any) {
	t.Helper()
	a, b := df257Lines(got), df257Lines(want)
	slices.Sort(a)
	slices.Sort(b)
	if !slices.Equal(a, b) {
		i := 0
		for i < len(a) && i < len(b) && a[i] == b[i] {
			i++
		}
		t.Fatalf("%s: %d rows, want %d; first difference: %q, want %q", what, len(a), len(b), a[i:min(i+2, len(a))], b[i:min(i+2, len(b))])
	}
}

// Comparison: equal as keys, and order.
func df257Cmp(a, b any) int {
	switch x := a.(type) {
	case int64:
		if y, ok := b.(int64); ok {
			return cmp.Compare(x, y)
		}
		return big.NewInt(x).Cmp(b.(*big.Int))
	case *big.Int:
		if y, ok := b.(*big.Int); ok {
			return x.Cmp(y)
		}
		return x.Cmp(big.NewInt(b.(int64)))
	case float64:
		y := b.(float64)
		if x != x || y != y {
			return b2i(x != x) - b2i(y != y)
		}
		return cmp.Compare(x, y)
	}
	return strings.Compare(a.(string), b.(string))
}

func df257Small(t testing.TB, page int) {
	oldPage, oldPoison := bagPageBytes, bagPoison
	bagPageBytes, bagPoison = page, true
	t.Cleanup(func() { bagPageBytes, bagPoison, bagWeakHash = oldPage, oldPoison, ^uint64(0) })
}

// df257Run gives an operator a budget and sees that all of it comes back.
func df257Run(t *testing.T, limit, spill int64, make func(m *bagMem) (bagOp, error)) (rows [][]any, m *bagMem, err error) {
	t.Helper()
	dir := t.TempDir()
	m, err = bagMemory(context.Background(), limit, dir, spill)
	if err != nil {
		t.Fatal(err)
	}
	x, err := make(m)
	if err == nil {
		rows, err = df257Read(x)
		x.close()
		x.close()
	}
	held := int64(len(m.free)*m.size + cap(m.scratch))
	if m.used != held {
		t.Fatalf("%d bytes are still charged after close (%v)", m.used-held, err)
	}
	if l, _ := os.ReadDir(dir); len(l) != 0 {
		t.Fatalf("the spill file has a name: %v", l)
	}
	if err == nil {
		free := int64(0)
		for size, l := range m.holes {
			free += int64(size) * bagBlock * int64(len(l))
		}
		if free != m.end {
			t.Fatalf("%d of %d bytes of the spill file are still taken", m.end-free, m.end)
		}
	}
	if slack := int64(2*m.size) + limit*bagPageMeta/int64(m.size); m.peak > limit+slack { // while pages are written, the new ones are counted too
		t.Fatalf("peak %d is over the budget %d", m.peak, limit)
	}
	m.close()
	if m.used != 0 {
		t.Fatalf("%d bytes are charged at the end", m.used)
	}
	return rows, m, err
}

func df257Random(rng *rand.Rand, n, keys int, fs string) *df257Rel {
	x := &df257Rel{fs: df257Fields(fs)}
	floats := []float64{0, math.Copysign(0, -1), 1.5, -2.25, math.NaN(), math.Inf(1), 1e300, 3}
	words := []string{"", "a", "a\x00", "a\x00b", "b", "\x00", "zz", strings.Repeat("long ", 30)}
	for range n {
		var row []any
		for i := range x.fs {
			k := rng.IntN(keys)
			if rng.IntN(3) == 0 {
				k = 0 // one key is a third of all
			}
			switch {
			case rng.IntN(9) == 0:
				row = append(row, nil)
			case x.fs[i].class == tqClassFloat:
				row = append(row, floats[k%len(floats)])
			case x.fs[i].class == tqClassBytes:
				row = append(row, words[k%len(words)])
			default:
				row = append(row, int64(k-keys/4)*[]int64{1, 1000003}[i&1])
			}
		}
		x.rows = append(x.rows, row)
	}
	return x
}

// df257Join is a join by definition.
func df257Join(kind BagJoinKind, l, r *df257Rel, lk, rk []int, on func(l, r []any) bool) (out [][]any) {
	nulls := false
	for _, b := range r.rows {
		nulls = nulls || kind == BagNotIn && b[rk[0]] == nil
	}
	ids := map[string]int{}
	idOf := func(row []any, by []int) int { // of a key; 0: it has a null
		k := df257KeyOf(row, by)
		if slices.Contains(k, nil) {
			return 0
		}
		s := df257Lines([][]any{k})[0]
		if ids[s] == 0 {
			ids[s] = len(ids) + 1
		}
		return ids[s]
	}
	var lid, rid []int
	for _, a := range l.rows {
		lid = append(lid, idOf(a, lk))
	}
	for _, b := range r.rows {
		rid = append(rid, idOf(b, rk))
	}
	seen := make([]bool, len(r.rows))
	for at, a := range l.rows {
		any1 := false
		for j, b := range r.rows {
			ok := lid[at] != 0 && lid[at] == rid[j]
			if ok && on != nil {
				ok = on(a, b)
			}
			if !ok {
				continue
			}
			any1, seen[j] = true, true
			if kind <= BagFull {
				out = append(out, append(slices.Clone(a), b...))
			}
		}
		switch {
		case kind == BagSemi && any1, kind == BagAnti && !any1, kind == BagNotIn && !any1 && !nulls && (a[lk[0]] != nil || len(r.rows) == 0):
			out = append(out, a)
		case (kind == BagLeft || kind == BagFull) && !any1:
			out = append(out, append(slices.Clone(a), make([]any, len(r.fs))...))
		}
	}
	for j, b := range r.rows {
		if (kind == BagRight || kind == BagFull) && !seen[j] {
			out = append(out, append(make([]any, len(l.fs)), b...))
		}
	}
	return out
}

func df257Sorted(x *df257Rel, by []int) *df257Rel {
	y := &df257Rel{fs: x.fs, rows: slices.Clone(x.rows)}
	slices.SortStableFunc(y.rows, func(a, b []any) int {
		for _, k := range by {
			if c := b2i(a[k] != nil) - b2i(b[k] != nil); c != 0 {
				return c
			}
			if a[k] != nil {
				if c := df257Cmp(a[k], b[k]); c != 0 {
					return c
				}
			}
		}
		return 0
	})
	return y
}

func df257Places(by []int) (o []tqOrdered) {
	for _, k := range by {
		o = append(o, tqOrdered{field: k})
	}
	return o
}

// Every kind of join, by hash with either side held and by merge, in budgets from all in memory to a few pages, with and without a
// condition, is the join by definition.
func TestDF257Joins(t *testing.T) {
	df257Small(t, 1<<10)
	rng := rand.New(rand.NewPCG(257, 1))
	type way struct {
		merge bool
		build int
	}
	spilled, chunks := 0, int64(0)
	for round := range 30 {
		ln, rn := rng.IntN(800), rng.IntN(800)
		if round%10 == 0 {
			ln = 0
		}
		if round%10 == 5 {
			rn = 0
		}
		keys := []int{9, 1000, 1000}[rng.IntN(3)]
		if keys == 9 {
			ln /= 4
		}
		l, r := df257Random(rng, ln, keys, "a:int32 b:text c:float64 d:int64 e:decimal(38,2)"), df257Random(rng, rn, keys, "f:float32 g:int64 h:text i:decimal(38,2)")
		pairs := [][2][]int{{{0}, {1}}, {{1}, {2}}, {{2}, {0}}, {{3, 1}, {1, 2}}, {{1, 2, 4}, {2, 0, 3}}, {{}, {}}}[rng.IntN(6)]
		if len(pairs[0]) == 0 && ln*rn > 20000 {
			l.rows = l.rows[:50]
		}
		bagWeakHash = []uint64{^uint64(0), 0xf00000000000000f, 0}[rng.IntN(3)]
		for kind := BagInner; kind <= BagNotIn; kind++ {
			if kind == BagNotIn && len(pairs[0]) != 1 {
				continue
			}
			var model func(a, b []any) bool
			var cond *bagCond
			if rng.IntN(2) == 0 && kind != BagNotIn { // d < g, and unknown if one is null
				model = func(a, b []any) bool { return a[3] != nil && b[1] != nil && a[3].(int64) < b[1].(int64) }
				var err error
				cond, err = bagCondOf(append(slices.Clone(l.fs), r.fs...), &QueryExpr{Field: "d", Op: "lt", Other: "g"})
				mustOK(t, err)
			}
			if kind == BagNotIn && round%2 == 0 { // the last kind: no null on the right
				r.rows = slices.DeleteFunc(r.rows, func(x []any) bool { return x[pairs[1][0]] == nil })
			}
			want := df257Join(kind, l, r, pairs[0], pairs[1], model)
			for _, w := range []way{{false, 0}, {false, 1}, {true, 0}, {true, 1}} {
				if w.merge && (len(pairs[0]) == 0 || kind == BagNotIn) {
					continue
				}
				limit := []int64{1 << 20, 64 << 10, 52 << 10}[rng.IntN(3)]
				var st *BagStats
				var srcs [2]*df257Src
				got, m, err := df257Run(t, limit, 1<<30, func(m *bagMem) (bagOp, error) {
					a, b := &df257Src{rel: l, rng: rng, size: 40}, &df257Src{rel: r, rng: rng, size: 40}
					spec := bagJoinSpec{kind: kind, left: pairs[0], right: pairs[1], on: cond, build: w.build}
					srcs = [2]*df257Src{a, b}
					if !w.merge {
						x, err := bagHashJoin(m, a, b, spec)
						if err != nil {
							return nil, err
						}
						st = x.stats()
						return x, nil
					}
					a.rel, a.order, b.rel, b.order = df257Sorted(l, pairs[0]), df257Places(pairs[0]), df257Sorted(r, pairs[1]), df257Places(pairs[1])
					x, err := bagMergeJoin(m, a, b, spec)
					if err != nil {
						return nil, err
					}
					st = x.stats()
					return x, nil
				})
				what := fmt.Sprintf("round %d: %s %+v, keys %v, %d x %d rows of %d, condition %t, budget %d, weak %x", round, bagJoinKinds[kind], w, pairs, len(l.rows), len(r.rows), keys, cond != nil, limit, bagWeakHash)
				if err != nil {
					t.Fatalf("%s: %v", what, err)
				}
				df257Bag(t, what, got, want)
				if srcs[0].closed != 1 || srcs[1].closed != 1 {
					t.Fatalf("%s: inputs were closed %d and %d times", what, srcs[0].closed, srcs[1].closed)
				}
				if st.Rows != int64(len(got)) {
					t.Fatalf("%s: counted %d rows of %d", what, st.Rows, len(got))
				}
				spilled += b2i(m.written > 0)
				chunks += st.Chunks
			}
		}
	}
	if spilled < 25 || chunks < 25 {
		t.Fatalf("%d joins spilled, %d chunks: the budgets do not test them", spilled, chunks)
	}
}

// Much more than the budget, in keys that are nearly all different and in a few that are most of one side: parts are divided again and again,
// or met in chunks, and no row is lost or given twice.
func TestDF257Deep(t *testing.T) {
	df257Small(t, 2<<10)
	rng := rand.New(rand.NewPCG(257, 6))
	make1 := func(n int, heavy float64, width int, names string) *df257Rel {
		x := &df257Rel{fs: df257Fields(names)}
		for i := range n {
			k := any(int64(rng.IntN(20000)))
			if rng.Float64() < heavy {
				k = int64(7)
			} else if rng.IntN(50) == 0 {
				k = nil
			}
			x.rows = append(x.rows, []any{k, fmt.Sprintf("row %0*d", width, i)})
		}
		return x
	}
	for _, c := range []struct {
		name           string
		l, r           int
		hl, hr         float64
		width          int
		levels, chunks int
	}{{"all different", 9000, 10000, 0, 0, 130, 2, 0}, {"one key is most of the left side", 6000, 1500, 0.9, 0.001, 60, 1, 1}, {"and of both", 420, 400, 0.7, 0.7, 500, 1, 3}} {
		l, r := make1(c.l, c.hl, c.width, "a:int64 b:text"), make1(c.r, c.hr, c.width, "c:int32 d:text")
		deep, runs := 0, 0 // the hash has other seeds in each run: one that divides its parts once less goes on in chunks, which is as right (DF259)
		for kind := BagInner; kind <= BagAnti; kind++ {
			want := df257Join(kind, l, r, []int{0}, []int{0}, nil)
			for build := range 2 {
				var x *bagJoin
				got, m, err := df257Run(t, 140<<10, 1<<30, func(m *bagMem) (_ bagOp, err error) {
					x, err = bagHashJoin(m, &df257Src{rel: l, rng: rng, size: 90}, &df257Src{rel: r, rng: rng, size: 90}, bagJoinSpec{kind: kind, left: []int{0}, right: []int{0}, build: build})
					return x, err
				})
				what := fmt.Sprintf("%s: %s, side %d held", c.name, bagJoinKinds[kind], build)
				mustOK(t, err)
				df257Bag(t, what, got, want)
				if kind <= BagFull && (x.st.Levels < 1 || x.st.Levels < c.levels && x.st.Chunks == 0 || x.st.Chunks < int64(c.chunks) || m.written == 0) {
					t.Fatalf("%s: %+v, %d bytes written", what, x.st, m.written)
				}
				if kind <= BagFull {
					runs++
					deep += b2i(x.st.Levels >= c.levels)
				}
				if kind == BagInner {
					t.Logf("%s: %d rows, %d levels, %d chunks, %d parts, %d screened, %d bytes written", what, len(got), x.st.Levels, x.st.Chunks, x.st.Parts, x.st.Screened, m.written)
				}
			}
		}
		if deep < runs*3/4 {
			t.Fatalf("%s: %d of %d joins divided their parts %d times", c.name, deep, runs, c.levels)
		}
	}
}

// df257Agg is an aggregate by definition.
func df257Agg(a bagAggSpec, rows [][]any, f *tqField) any {
	var vals []any
	for _, r := range rows {
		if a.field < 0 {
			vals = append(vals, int64(1))
		} else if v := r[a.field]; v != nil && !(a.distinct && a.op != "min" && a.op != "max" && slices.ContainsFunc(vals, func(x any) bool { return df257Cmp(x, v) == 0 })) {
			vals = append(vals, v)
		}
	}
	if a.op == "count" {
		return int64(len(vals))
	}
	if len(vals) == 0 {
		return nil
	}
	switch a.op {
	case "min", "max":
		best := vals[0]
		less := func(x, y any) bool {
			if c := df257Cmp(x, y); c != 0 {
				return c < 0
			}
			fx, ok := x.(float64) // -0 is less than 0 here
			return ok && math.Signbit(fx) && !math.Signbit(y.(float64))
		}
		for _, v := range vals {
			if a.op == "min" && less(v, best) || a.op == "max" && less(best, v) {
				best = v
			}
		}
		return best
	}
	if f.class == tqClassFloat {
		sum, pos, neg := new(big.Rat), false, false
		for _, v := range vals {
			x := v.(float64)
			if x != x {
				return math.NaN()
			}
			if pos, neg = pos || math.IsInf(x, 1), neg || math.IsInf(x, -1); !math.IsInf(x, 0) {
				sum.Add(sum, new(big.Rat).SetFloat64(x))
			}
		}
		x, _ := sum.Float64()
		if pos && neg {
			return math.NaN()
		} else if pos {
			x = math.Inf(1)
		} else if neg {
			x = math.Inf(-1)
		}
		if a.op == "avg" {
			x /= float64(len(vals))
		}
		return x
	}
	sum := new(big.Int)
	for _, v := range vals {
		switch x := v.(type) {
		case int64:
			sum.Add(sum, big.NewInt(x))
		case *big.Int:
			sum.Add(sum, x)
		}
	}
	if a.op == "avg" {
		d := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(f.Type.Scale)), nil)
		x, _ := new(big.Rat).SetFrac(sum, d.Mul(d, big.NewInt(int64(len(vals))))).Float64()
		return x
	}
	if sum.IsInt64() {
		return sum.Int64()
	}
	return sum
}

// df257KeyOf is a key as groups see it: 0 for -0.
func df257KeyOf(r []any, by []int) (out []any) {
	for _, k := range by {
		v := r[k]
		if x, ok := v.(float64); ok && x == 0 {
			v = 0.0
		}
		out = append(out, v)
	}
	return out
}

// Groups, hashed and in a stream, in every budget, are those by definition: keys of every type with nulls, all aggregates, distinct ones,
// exact sums of integers, decimals and floats.
func TestDF257Groups(t *testing.T) {
	df257Small(t, 2<<10)
	rng := rand.New(rand.NewPCG(257, 2))
	spilled := 0
	for round := range 60 {
		n := rng.IntN(4000)
		if round%12 == 0 {
			n = 0
		}
		rel := df257Random(rng, n, []int{3, 5000, 5000}[rng.IntN(3)], "a:int32 b:text c:float64 d:int64 e:decimal(38,2) f:float64")
		for _, r := range rel.rows {
			if r[5] != nil && rng.IntN(3) > 0 { // floats whose sum needs more than a few parts
				r[5] = math.Ldexp(rng.Float64()-0.5, rng.IntN(600)-300)
			}
			if r[4] != nil && round%3 == 0 {
				r[4] = new(big.Int).Mul(big.NewInt(int64(rng.IntN(1000)-500)), new(big.Int).Exp(big.NewInt(10), big.NewInt(30), nil))
			}
		}
		by := [][]int{{}, {0}, {1}, {2}, {1, 0}, {2, 3, 1}, {3}, {0, 3}, {3, 0}}[rng.IntN(9)]
		if round%24 == 0 {
			by = nil
		}
		var specs []bagAggSpec
		once := 0
		for range rng.IntN(7) {
			a := bagAggSpec{op: []string{"count", "sum", "min", "max", "avg"}[rng.IntN(5)], field: []int{0, 2, 3, 4, 5, 1}[rng.IntN(6)], distinct: rng.IntN(4) == 0}
			if a.field == 1 && (a.op == "sum" || a.op == "avg") {
				a.op = "max"
			}
			if a.op == "count" && !a.distinct && rng.IntN(2) == 0 {
				a.field = -1
			}
			specs = append(specs, a)
			if a.distinct { // a table more
				once = 1
			}
		}
		if len(by)+len(specs) == 0 {
			continue
		}
		bagWeakHash = []uint64{^uint64(0), 0xf00000000000000f}[rng.IntN(2)]
		var want [][]any
		groups := map[string][][]any{}
		for _, r := range rel.rows {
			k := df257Lines([][]any{df257KeyOf(r, by)})[0]
			groups[k] = append(groups[k], r)
		}
		if len(by) == 0 && n == 0 {
			groups[""] = nil
		}
		for _, rows := range groups {
			var row []any
			if len(by) > 0 {
				row = df257KeyOf(rows[0], by)
			}
			for _, a := range specs {
				var f *tqField
				if a.field >= 0 {
					f = &rel.fs[a.field]
				}
				row = append(row, df257Agg(a, rows, f))
			}
			want = append(want, row)
		}
		for _, limit := range []int64{4 << 20, 128 << 10 * int64(1+once)} {
			for _, stream := range []bool{false, true} {
				src := &df257Src{rel: rel, rng: rng, size: 60}
				if stream {
					src.rel, src.order = df257Sorted(rel, by), df257Places(by)
				}
				got, m, err := df257Run(t, limit, 1<<30, func(m *bagMem) (bagOp, error) {
					x, err := bagGroupBy(m, src, by, specs, false)
					if err != nil {
						return nil, err
					}
					return x, nil
				})
				what := fmt.Sprintf("round %d: %d rows by %v, %+v, budget %d, stream %t", round, n, by, specs, limit, stream)
				if err != nil {
					t.Fatalf("%s: %v", what, err)
				}
				df257Bag(t, what, got, want)
				spilled += b2i(m.written > 0)
			}
		}
	}
	if spilled < 15 {
		t.Fatalf("only %d of the groupings spilled", spilled)
	}
}

// An answer in order is the same row by row, whatever the budget and the order of the input; limits are its first rows.
func TestDF257Order(t *testing.T) {
	df257Small(t, 1<<10)
	rng := rand.New(rand.NewPCG(257, 3))
	runs, merges := int64(0), 0
	for round := range 60 {
		n := rng.IntN(1500)
		rel := df257Random(rng, n, []int{3, 50, 5000}[rng.IntN(3)], "a:int32 b:text c:float64 d:int64")
		var by []bagOrder
		for _, k := range rng.Perm(4)[:rng.IntN(4)] {
			by = append(by, bagOrder{field: k, desc: rng.IntN(2) == 0, last: rng.IntN(2) == 0})
		}
		whole := slices.Clone(by)
		for k := range 4 {
			if !slices.ContainsFunc(by, func(o bagOrder) bool { return o.field == k }) {
				whole = append(whole, bagOrder{field: k})
			}
		}
		want := slices.Clone(rel.rows)
		slices.SortFunc(want, func(a, b []any) int {
			for _, o := range whole {
				x, y := a[o.field], b[o.field]
				if x == nil || y == nil {
					if c := b2i(x == nil) - b2i(y == nil); c != 0 {
						if !o.last {
							c = -c
						}
						return c
					}
					continue
				}
				c := df257Cmp(x, y)
				if f, ok := x.(float64); ok && c == 0 { // -0 before 0
					c = b2i(math.Signbit(y.(float64))) - b2i(math.Signbit(f))
					if f != f {
						c = 0
					}
				}
				if o.desc {
					c = -c
				}
				if c != 0 {
					return c
				}
			}
			return 0
		})
		limit, skip := int64(-1), int64(0)
		if rng.IntN(2) == 0 {
			limit, skip = []int64{0, 1, 10, 300, 2000}[rng.IntN(5)], int64(rng.IntN(3)*rng.IntN(200))
			want = want[min(int(skip), len(want)):]
			want = want[:min(int(limit), len(want))]
		}
		for _, budget := range []int64{2 << 20, 40 << 10, 16 << 10} {
			rel := &df257Rel{fs: rel.fs, rows: slices.Clone(rel.rows)}
			rng.Shuffle(n, func(i, j int) { rel.rows[i], rel.rows[j] = rel.rows[j], rel.rows[i] })
			var st *BagStats
			got, _, err := df257Run(t, budget, 1<<30, func(m *bagMem) (bagOp, error) {
				x, err := bagSortBy(m, &df257Src{rel: rel, rng: rng, size: 60}, by, limit, skip)
				if err == nil {
					st = x.stats()
				}
				return x, err
			})
			what := fmt.Sprintf("round %d: %d rows by %+v, limit %d, skip %d, budget %d", round, n, by, limit, skip, budget)
			if err != nil {
				t.Fatalf("%s: %v", what, err)
			}
			if a, b := df257Lines(got), df257Lines(want); !slices.Equal(a, b) {
				i := 0
				for i < len(a) && i < len(b) && a[i] == b[i] {
					i++
				}
				t.Fatalf("%s: %d rows, want %d, the first %d are equal: %q %q", what, len(a), len(b), i, a[i:min(i+2, len(a))], b[i:min(i+2, len(b))])
			}
			runs, merges = runs+st.Parts, max(merges, st.Levels)
		}
	}
	if runs < 100 || merges < 2 {
		t.Fatalf("%d runs, %d merges: the budgets do not test them", runs, merges)
	}
}

// df257Tree is joins over joins with groups and an order on top, which hold memory at the same time.
func df257Tree(m *bagMem, rng *rand.Rand, rels []*df257Rel, merge bool, fail func(at int) error) (bagOp, error) {
	src := func(i int) bagOp { return &df257Src{rel: rels[i], rng: rng, size: 50, fail: fail} }
	var x, y bagOp = src(0), src(1)
	var err error
	join := func(l, r bagOp, lk, rk int) (bagOp, error) {
		spec := bagJoinSpec{kind: BagInner, left: []int{lk}, right: []int{rk}, build: rng.IntN(2)}
		if !merge {
			z, err := bagHashJoin(m, l, r, spec)
			if err != nil {
				return nil, err
			}
			return z, nil
		}
		if l, err = bagInto(m, l, spec.left); err != nil {
			r.close()
			return nil, err
		}
		if r, err = bagInto(m, r, spec.right); err != nil {
			l.close()
			return nil, err
		}
		z, err := bagMergeJoin(m, l, r, spec)
		if err != nil {
			return nil, err
		}
		return z, nil
	}
	if x, err = join(x, y, 0, 0); err != nil { // a b | a b
		return nil, err
	}
	if y, err = bagGroupBy(m, src(2), []int{0}, []bagAggSpec{{op: "count", field: -1}, {op: "max", field: 1}}, true); err != nil {
		x.close()
		return nil, err
	}
	if x, err = join(x, y, 0, 0); err != nil {
		return nil, err
	}
	if x, err = bagGroupBy(m, x, []int{1, 5}, []bagAggSpec{{op: "sum", field: 0}, {op: "count", field: 3, distinct: true}}, true); err != nil {
		return nil, err
	}
	return bagSortBy(m, x, []bagOrder{{field: 2, desc: true}}, 200, 0)
}

func df257TreeRels(rng *rand.Rand) (rels []*df257Rel) {
	for i := range 3 {
		x := &df257Rel{fs: df257Fields("a:int64 b:text")}
		for range 600 + 300*i {
			x.rows = append(x.rows, []any{int64(rng.IntN(400)), fmt.Sprintf("value %d of %d", rng.IntN(200), i)})
		}
		rels = append(rels, x)
	}
	return rels
}

// Operators that share a budget let go for each other, and the answer is that of all in memory.
func TestDF257Shared(t *testing.T) {
	df257Small(t, 1<<10)
	rng := rand.New(rand.NewPCG(257, 4))
	rels := df257TreeRels(rng)
	var want []string
	for _, merge := range []bool{false, true} {
		for _, limit := range []int64{16 << 20, 400 << 10, 250 << 10, 180 << 10} {
			got, m, err := df257Run(t, limit, 1<<30, func(m *bagMem) (bagOp, error) { return df257Tree(m, rng, rels, merge, nil) })
			if err != nil {
				t.Fatalf("budget %d, merge %t: %v", limit, merge, err)
			}
			if l := df257Lines(got); want == nil {
				if want = l; len(l) != 200 || m.written != 0 {
					t.Fatalf("%d rows, %d bytes written", len(l), m.written)
				}
			} else if !slices.Equal(l, want) {
				t.Fatalf("budget %d, merge %t: another answer", limit, merge)
			} else if limit < 200<<10 && m.written == 0 {
				t.Fatalf("budget %d: nothing was written", limit)
			}
		}
	}
}

// A query that ends early, by an error of an input, of the file or by its context, at any point, gives all memory back, closes what it
// reads once, and says why. Budgets that are too small and files that are full are errors of their own.
func TestDF257Ends(t *testing.T) {
	df257Small(t, 1<<10)
	rng := rand.New(rand.NewPCG(257, 5))
	rels := df257TreeRels(rng)
	stop := errors.New("stop here")
	for _, merge := range []bool{false, true} {
		_, whole, err := df257Run(t, 200<<10, 1<<30, func(m *bagMem) (bagOp, error) { return df257Tree(m, rng, rels, merge, nil) })
		mustOK(t, err)
		for range 40 {
			n, calls := rng.IntN(60), 0
			_, _, err := df257Run(t, 200<<10, 1<<30, func(m *bagMem) (bagOp, error) {
				return df257Tree(m, rng, rels, merge, func(int) error {
					if calls++; calls > n {
						return stop
					}
					return nil
				})
			})
			if !errors.Is(err, stop) {
				t.Fatalf("an input that fails at call %d: %v", n, err)
			}
			writes := rng.IntN(int(whole.written / (4 << 10)))
			_, _, err = df257Run(t, 200<<10, 1<<30, func(m *bagMem) (bagOp, error) {
				m.failWrite = func() error {
					if writes--; writes < 0 {
						return stop
					}
					return nil
				}
				return df257Tree(m, rng, rels, merge, nil)
			})
			if !errors.Is(err, stop) {
				t.Fatalf("a write that fails: %v", err)
			}
			writes = rng.IntN(int(whole.written / (4 << 10)))
			_, _, err = df257Run(t, 200<<10, 1<<30, func(m *bagMem) (bagOp, error) {
				ctx, cancel := context.WithCancel(context.Background())
				m.ctx = ctx
				m.failWrite = func() error {
					if writes--; writes < 0 {
						cancel()
					}
					return nil
				}
				return df257Tree(m, rng, rels, merge, nil)
			})
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("a query that is cancelled: %v", err)
			}
			at := int64(rng.IntN(int(whole.end/bagBlock))) * bagBlock
			_, _, err = df257Run(t, 200<<10, 1<<30, func(m *bagMem) (bagOp, error) {
				m.failWrite = func() error { // a bit of the file turns now and then
					if l, err := os.ReadDir(m.dir); m.f != nil && (err != nil || len(l) != 0) {
						t.Errorf("the file has a name while it is used: %v %v", l, err)
					}
					if b := make([]byte, 1); m.f != nil && rng.IntN(20) == 0 {
						if _, err := m.f.ReadAt(b, at+9); err == nil {
							b[0] ^= 4
							m.f.WriteAt(b, at+9)
						}
					}
					return nil
				}
				return df257Tree(m, rng, rels, merge, nil)
			})
			if err != nil && !errors.Is(err, errBagDamaged) {
				t.Fatalf("a file that is damaged: %v", err)
			}
		}
		if _, _, err := df257Run(t, 200<<10, 0, func(m *bagMem) (bagOp, error) { return df257Tree(m, rng, rels, merge, nil) }); !errors.Is(err, errBagMemory) {
			t.Fatalf("without a file: %v", err)
		}
		if _, _, err := df257Run(t, 200<<10, 40<<10, func(m *bagMem) (bagOp, error) { return df257Tree(m, rng, rels, merge, nil) }); !errors.Is(err, errBagSpill) {
			t.Fatalf("with a small file: %v", err)
		}
		if _, _, err := df257Run(t, 20<<10, 1<<30, func(m *bagMem) (bagOp, error) { return df257Tree(m, rng, rels, merge, nil) }); !errors.Is(err, errBagMemory) {
			t.Fatalf("with a few pages: %v", err)
		}
	}
}

// Plans over typed and plain collections, in the process and from a server: the same rows as from a model, whatever the budget; fields by
// name; only what an owner has; refusals before the first line, and an answer that was cut is known by its end.
func TestDF257Relate(t *testing.T) {
	s := newTestStore(t)
	make1 := func(schema string, rows ...string) string {
		x := &TypedSchema{}
		mustOK(t, x.UnmarshalJSON([]byte(schema)))
		root, err := s.TypedCreate(x, "")
		mustOK(t, err)
		b := &TypedBatch{}
		for _, r := range rows {
			b.Raw = append(b.Raw, json.RawMessage(`{"op":"put","row":`+r+`}`))
		}
		_, err = s.TypedCommit(root.ID, b)
		mustOK(t, err)
		return root.ID
	}
	var people, buys []string
	for i := range 3000 {
		town := fmt.Sprintf(`"town %d"`, i%7)
		if i%11 == 0 {
			town = "null"
		}
		people = append(people, fmt.Sprintf(`{"id":%d,"town":%s%s}`, i, town, []string{"", `,"nick":"n"`}[i%2]))
	}
	for i := range 9000 {
		buys = append(buys, fmt.Sprintf(`{"who":%d,"n":%d,"price":"%d.%02d"}`, i%4000, i, i%50, i%100))
	}
	p := make1(`{"key":["id"],"fields":[{"name":"id","type":"int64"},{"name":"town","type":"text","nullable":true},{"name":"nick","type":"text","optional":true}]}`, people...)
	b := make1(`{"key":["who","n"],"fields":[{"name":"who","type":"int32"},{"name":"n","type":"int64"},{"name":"price","type":"decimal(10,2)"}]}`, buys...)
	plain, err := s.RecordsCreate("")
	mustOK(t, err)
	_, err = s.RecordsCommit(plain.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "town 1", Value: []byte(`{"size":5}`)}, {Op: "put", Key: "town 3", Value: []byte(`{"size":null}`)}, {Op: "put", Key: "town 9", Value: []byte(`{}`)}}})
	mustOK(t, err)
	ask := func(mem int64, plan string) ([]string, string, error) {
		q := BagQuery{Version: 1, Memory: mem}
		if err := json.Unmarshal([]byte(plan), &q.Plan); err != nil {
			return nil, "", err
		}
		var out bytes.Buffer
		x := &bagPrinter{w: bufio.NewWriter(&out)}
		err := s.bagAnswer(context.Background(), &q, x, nil)
		x.w.Flush()
		return strings.Split(strings.TrimSpace(out.String()), "\n"), string(x.end), err
	}
	scan := func(id, as string) string { return fmt.Sprintf(`{"scan":{"from":{"id":%q},"as":%q}}`, id, as) }
	join := func(kind, more string) string {
		return fmt.Sprintf(`{"join":{"kind":%q,"left":%s,"right":%s,"on":[["p.id","b.who"]]%s}}`, kind, scan(p, "p"), scan(b, "b"), more)
	}
	spend := `{"order":{"of":{"group":{"of":` + join("left", `,"where":{"field":"b.price","op":"ge","value":"40.00"},"method":"%s"`) + `,"by":["p.town"],"aggregate":[{"op":"count","field":"b.n","as":"n"},{"op":"sum","field":"b.price","as":"total"},{"op":"count","field":"p.id","distinct":true,"as":"people"}]}},"by":[{"field":"p.town"}]}}`
	// The model.
	type town struct{ n, cents, people int }
	towns := map[string]*town{}
	for i := range 3000 {
		name := fmt.Sprintf(`"town %d"`, i%7)
		if i%11 == 0 {
			name = "null"
		}
		if towns[name] == nil {
			towns[name] = &town{}
		}
		towns[name].people++
		for k := i; k < 9000; k += 4000 {
			if k%50 >= 40 {
				towns[name].n++
				towns[name].cents += k%50*100 + k%100
			}
		}
	}
	var want []string
	for _, name := range append([]string{"null"}, slices.Sorted(func(yield func(string) bool) {
		for i := range 7 {
			if !yield(fmt.Sprintf(`"town %d"`, i)) {
				return
			}
		}
	})...) {
		x := towns[name]
		want = append(want, fmt.Sprintf(`{"p.town":%s,"n":%d,"total":"%d.%02d","people":%d}`, name, x.n, x.cents/100, x.cents%100, x.people))
	}
	for _, mem := range []int64{0, 600 << 10} {
		for _, method := range []string{"", "hash", "merge"} {
			got, end, err := ask(mem, fmt.Sprintf(spend, method))
			if err != nil || !slices.Equal(got, want) {
				t.Fatalf("budget %d, method %q: %v\n%s\nwant\n%s", mem, method, err, strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
			if how := `"how":"` + cmp.Or(method, "merge") + `"`; !strings.Contains(end, how) || !strings.Contains(end, b) {
				t.Fatalf("method %q: %s", method, end)
			}
			if spilled := !strings.Contains(end, `"spilled_bytes":0,`); spilled != (mem > 0 && method == "hash") && mem == 0 {
				t.Fatalf("budget %d, method %q: %s", mem, method, end)
			}
		}
	}
	// A collection without a schema, and a field that a row does not have: null.
	got, _, err := ask(0, fmt.Sprintf(`{"order":{"of":{"join":{"kind":"full","left":{"scan":{"from":{"id":%q},"fields":[{"name":"town","type":"text","key":1},{"name":"size","type":"int32"}]}},
		"right":{"group":{"of":%s,"by":["p.town"],"aggregate":[{"op":"count","field":"p.nick","as":"nicks"}]}},"on":[["town","p.town"]]}},"by":[{"field":"town","nulls":"last"}],"limit":4}}`, plain.ID, scan(p, "p")))
	mustOK(t, err)
	nicks := 0
	for i := range 3000 {
		nicks += b2i(i%2 == 1 && i%7 == 1 && i%11 != 0)
	}
	if want := []string{fmt.Sprintf(`{"town":"town 1","size":5,"p.town":"town 1","nicks":%d}`, nicks), fmt.Sprintf(`{"town":"town 3","size":null,"p.town":"town 3","nicks":%d}`, nicks), `{"town":"town 9","size":null,"p.town":null,"nicks":null}`, `{"town":null,"size":null,"p.town":null,"nicks":136}`}; !slices.Equal(got, want) {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	got, _, err = ask(0, `{"group":{"of":{"filter":{"of":`+scan(p, "")+`,"where":{"field":"nick","op":"is","state":"null"}}},"aggregate":[{"op":"count"}]}}`)
	if mustOK(t, err); got[0] != `{"count":1500}` {
		t.Fatalf("rows without the field: %s", got)
	}
	for plan, want := range map[string]error{
		`{}`: errBag,
		`{"scan":{"from":{"id":"` + p + `"}},"distinct":{"of":` + scan(p, "") + `}}`:                                    errBag,
		`{"join":{"left":` + scan(p, "") + `,"right":` + scan(p, "") + `,"on":[["id","id"]]}}`:                          errBag, // names
		`{"join":{"left":` + scan(p, "a") + `,"right":` + scan(b, "b") + `,"on":[["a.town","b.who"]]}}`:                 errBag, // text and integer
		`{"join":{"kind":"outer","left":` + scan(p, "a") + `,"right":` + scan(b, "b") + `}}`:                            errBag,
		`{"group":{"of":` + scan(p, "") + `,"aggregate":[{"op":"sum","field":"town"}]}}`:                                errBag,
		`{"group":{"of":` + scan(p, "") + `}}`:                                                                          errBag,
		`{"order":{"of":` + scan(p, "") + `,"by":[{"field":"age"}]}}`:                                                   errBag,
		`{"order":{"of":` + scan(p, "") + `,"limit":-1}}`:                                                               errBag,
		`{"filter":{"of":` + scan(p, "") + `,"where":{"field":"id","op":"like","value":"1"}}}`:                          errQuery,
		`{"scan":{"from":{"id":"` + p + `","commitment":"` + strings.Repeat("0", 64) + `"}}}`:                           errRecordsConflict,
		`{"scan":{"from":{"id":"00000000-0000-4000-8000-000000000000"}}}`:                                               errNoSuchRecords,
		`{"join":{"left":` + scan(p, "a") + `,"right":{"scan":{"from":{"id":"` + b + `"},"select":["price","none"]}}}}`: errQuery,
	} {
		if _, _, err := ask(0, plan); !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", plan, err, want)
		}
	}
	if bagGrants.held != 0 {
		t.Fatalf("%d bytes are still granted", bagGrants.held)
	}
	if l, err := os.ReadDir(filepath.Join(s.root, "tmp")); err != nil || len(l) != 0 {
		t.Fatalf("left in tmp: %v %v", l, err)
	}

	// The same from a server; an owner sees its own.
	c := df145Serve(t, s)
	shop := df231Owner(t, s, "shop")
	post := func(cfg syncClientConfig, plan string) (int, string) {
		resp, err := cfg.signAndDoStream(context.Background(), "POST", zeros3RecordsPrefix+"relate", []byte(`{"version":1,"plan":`+plan+`}`), nil)
		mustOK(t, err)
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		mustOK(t, err)
		return resp.StatusCode, string(b)
	}
	code, text := post(c, fmt.Sprintf(spend, "hash"))
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if code != 200 || len(lines) != 10 || !strings.HasPrefix(lines[0], `{"fields":[{"name":"p.town","type":"text"}`) || lines[1][:6] != "[null," || !strings.HasPrefix(lines[9], `{"end":{"from":[`) {
		t.Fatalf("%d %s", code, text)
	}
	if code, text := post(c, `{"filter":{}}`); code != 400 || !strings.Contains(text, "InvalidArgument") {
		t.Fatalf("%d %s", code, text)
	}
	out := &bagPrinter{w: bufio.NewWriter(io.Discard)}
	_, err = out.Write([]byte(strings.Join(lines[:5], "\n") + "\n"))
	mustOK(t, err)
	if err := out.close(nil); err == nil {
		t.Fatal("an answer without its end is taken for whole")
	}
	mine := join("inner", "")
	mustOK(t, s.ownClaims([]ownClaim{{shop, ownKey{"records", p}}}))
	if code, text := post(df231At(c, "shop"), mine); code != 404 {
		t.Fatalf("a join with another's collection: %d %s", code, text)
	}
	if code, _ := post(df231At(c, "shop"), scan(p, "")); code != 200 {
		t.Fatalf("the owner's collection: %d", code)
	}
}

// A merge join refuses inputs that are not in the order of the keys, when it is made and when an input is not what it said.
func TestDF257Disorder(t *testing.T) {
	rng := rand.New(rand.NewPCG(257, 7))
	a := &df257Rel{fs: df257Fields("a:int64"), rows: [][]any{{int64(1)}, {nil}, {int64(5)}, {int64(9)}}}
	b := &df257Rel{fs: df257Fields("b:int64"), rows: [][]any{{int64(1)}, {int64(7)}, {int64(5)}, {int64(9)}}}
	spec := bagJoinSpec{left: []int{0}, right: []int{0}, build: 1}
	join := func(l, r *df257Rel, lo, ro []tqOrdered, build int) error {
		_, _, err := df257Run(t, 8<<20, 1<<30, func(m *bagMem) (bagOp, error) {
			spec.build = build
			return bagMergeJoin(m, &df257Src{rel: l, rng: rng, size: 9, order: lo}, &df257Src{rel: r, rng: rng, size: 9, order: ro}, spec)
		})
		return err
	}
	up, down := []tqOrdered{{field: 0}}, []tqOrdered{{field: 0, desc: true}}
	mustOK(t, join(a, a, up, up, 1))
	for build := range 2 {
		if err := join(a, b, up, up, build); !errors.Is(err, errBagOrder) {
			t.Fatalf("an input that is not in its order, side %d held: %v", build, err)
		}
		if err := join(a, a, up, nil, build); !errors.Is(err, errBag) {
			t.Fatalf("an input without an order: %v", err)
		}
		if err := join(a, a, down, down, build); !errors.Is(err, errBag) {
			t.Fatalf("inputs in the other order: %v", err)
		}
	}
}

// A sum is exact on the way: it may pass what a decimal holds if the end does not, and is refused if it does.
func TestDF257Overflow(t *testing.T) {
	rng := rand.New(rand.NewPCG(257, 8))
	big38 := new(big.Int).Sub(new(big.Int).Exp(big.NewInt(10), big.NewInt(38), nil), big.NewInt(1))
	neg := new(big.Int).Neg(big38)
	sum := func(hashed bool, op string, vals ...any) ([][]any, error) {
		rel := &df257Rel{fs: df257Fields("k:int32 v:decimal(38,0)")}
		for _, v := range vals {
			rel.rows = append(rel.rows, []any{int64(1), v})
		}
		out, _, err := df257Run(t, 8<<20, 1<<30, func(m *bagMem) (bagOp, error) {
			return bagGroupBy(m, &df257Src{rel: rel, rng: rng, size: 9, order: []tqOrdered{{field: 0}}}, []int{0}, []bagAggSpec{{op: op, field: 1}}, hashed)
		})
		return out, err
	}
	for _, hashed := range []bool{false, true} {
		out, err := sum(hashed, "sum", big38, big38, big38, big38, neg, neg, neg, int64(-4))
		mustOK(t, err)
		df257Bag(t, "sum", out, [][]any{{int64(1), new(big.Int).Sub(big38, big.NewInt(4))}})
		if _, err := sum(hashed, "sum", big38, int64(1)); !errors.Is(err, errBagOverflow) {
			t.Fatalf("a sum of 39 digits: %v", err)
		}
		if _, err := sum(hashed, "sum", neg, neg, neg); !errors.Is(err, errBagOverflow) {
			t.Fatalf("a sum of 39 digits: %v", err)
		}
		out, err = sum(hashed, "avg", big38, big38, big38, big38)
		mustOK(t, err)
		df257Bag(t, "avg", out, [][]any{{int64(1), 1e38}})
	}
}

// A join that gives rows of the held side by their marks, and has to let go of parts that carry some: each row is given once.
func TestDF257Marks(t *testing.T) {
	df257Small(t, 1<<10)
	rng := rand.New(rand.NewPCG(257, 9))
	l, r := df257Random(rng, 700, 300, "a:int32 b:text c:int64"), df257Random(rng, 700, 300, "d:int64")
	for kind := BagInner; kind <= BagAnti; kind++ {
		want := df257Join(kind, l, r, []int{0}, []int{0}, nil)
		for range 12 {
			build, every := rng.IntN(2), 1+rng.IntN(20)
			_, m, err := df257Run(t, 1<<20, 1<<30, func(m *bagMem) (bagOp, error) {
				x, err := bagHashJoin(m, &df257Src{rel: l, rng: rng, size: 30}, &df257Src{rel: r, rng: rng, size: 30}, bagJoinSpec{kind: kind, left: []int{0}, right: []int{0}, build: build})
				if err != nil {
					return nil, err
				}
				var got [][]any
				for n := 1; ; n++ { // between batches another operator wants memory
					b, err := x.next()
					if err != nil {
						return x, err
					}
					if b == nil {
						break
					}
					one := &df257Rel{}
					for i := range b.rows() {
						var row []any
						for k := range x.fields() {
							row = append(row, df257Val(&x.fields()[k], &b.cols[k], b.at(i)))
						}
						one.rows = append(one.rows, row)
					}
					got = append(got, one.rows...)
					if n%every == 0 && x.spillable() > 0 {
						if err := x.spill(); err != nil {
							return x, err
						}
					}
				}
				df257Bag(t, fmt.Sprintf("%s, side %d held, let go every %d batches", bagJoinKinds[kind], build, every), got, want)
				return x, nil
			})
			mustOK(t, err)
			if m.written == 0 && kind == BagInner {
				t.Fatal("nothing was let go")
			}
		}
	}
}

// Integers and decimals of any scale are equal if they are the same number, up to the last of 38 digits, by hash and by merge.
func TestDF257Scales(t *testing.T) {
	rng := rand.New(rand.NewPCG(257, 10))
	kinds := []string{"int64", "uint32", "decimal(20,2)", "decimal(38,0)", "decimal(38,5)", "decimal(38,38)"}
	for _, a := range kinds {
		for _, b := range kinds {
			rels := [2]*df257Rel{}
			nums := [2][]*big.Rat{}
			for s, kind := range []string{a, b} {
				rel := &df257Rel{fs: df257Fields("k:" + kind)}
				f := &rel.fs[0]
				one := tqBig(typedPow10[f.Type.Scale])
				for _, text := range []string{"0", "1", "-1", "3", "70000", "4294967295", "0.25", "-0.25", "12.5", "0.00001", "99999999999999999999999999999999999999", "-99999999999999999999999999999999999999", "0.99999999999999999999999999999999999999", "0.5", "999999999999999999.99"} {
					x, _ := new(big.Rat).SetString(text)
					x.Mul(x, new(big.Rat).SetInt(one))
					if v := (typedI128{new(big.Int).Rsh(x.Num(), 64).Int64(), new(big.Int).And(x.Num(), new(big.Int).SetUint64(math.MaxUint64)).Uint64()}); x.IsInt() && x.Num().BitLen() < 128 && f.Type.holds(&TypedValue{State: TypedPresent, Num: v}) == nil {
						n := any(new(big.Int).Set(x.Num()))
						if x.Num().IsInt64() {
							n = x.Num().Int64()
						}
						rel.rows = append(rel.rows, []any{n})
						nums[s] = append(nums[s], x.Quo(x, new(big.Rat).SetInt(one)))
					}
				}
				rels[s] = rel
			}
			rels[1].fs[0].Name = "l"
			var want [][]any
			for i, x := range nums[0] {
				for j, y := range nums[1] {
					if x.Cmp(y) == 0 {
						want = append(want, []any{rels[0].rows[i][0], rels[1].rows[j][0]})
					}
				}
			}
			for _, merge := range []bool{false, true} {
				got, _, err := df257Run(t, 8<<20, 0, func(m *bagMem) (bagOp, error) {
					spec := bagJoinSpec{left: []int{0}, right: []int{0}, build: rng.IntN(2)}
					if merge {
						return bagMergeJoin(m, &df257Src{rel: df257Sorted(rels[0], []int{0}), rng: rng, size: 9, order: df257Places([]int{0})}, &df257Src{rel: df257Sorted(rels[1], []int{0}), rng: rng, size: 9, order: df257Places([]int{0})}, spec)
					}
					return bagHashJoin(m, &df257Src{rel: rels[0], rng: rng, size: 9}, &df257Src{rel: rels[1], rng: rng, size: 9}, spec)
				})
				mustOK(t, err)
				df257Bag(t, fmt.Sprintf("%s = %s, merge %t", a, b, merge), got, want)
			}
		}
	}
}
