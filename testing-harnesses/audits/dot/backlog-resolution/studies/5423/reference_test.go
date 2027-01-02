package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"slices"
	"testing"
	"time"
)

type group5423 struct {
	rows, nonnull   int64
	sum             big.Int
	t, v            [64]map[int64]int
	dirtyT, dirtyV  uint64
	copied, buckets int
}
type change5423 struct {
	p          string
	t, v       int64
	hasT, hasV bool
	sign       int
}
type view5423 struct {
	root   *RecordsRoot
	groups map[string]*group5423
}

var fields5423 = []string{"project", "t", "v"}

func row5423(r *TypedRow, sign int) (change5423, error) {
	if len(r.Values) != 3 || r.Values[0].State != TypedPresent {
		return change5423{}, errors.New("group source row")
	}
	return change5423{p: string(r.Values[0].B), t: r.Values[1].Int(), v: r.Values[2].Int(), hasT: r.Values[1].State == TypedPresent, hasV: r.Values[2].State == TypedPresent, sign: sign}, nil
}
func clone5423(g *group5423) *group5423 {
	n := &group5423{}
	if g != nil {
		n.rows, n.nonnull = g.rows, g.nonnull
		n.sum.Set(&g.sum)
		n.t, n.v = g.t, g.v
	}
	return n
}
func count5423(m *[64]map[int64]int) int {
	n := 0
	for _, b := range m {
		n += len(b)
	}
	return n
}
func (g *group5423) owned(m *[64]map[int64]int, dirty *uint64, k int64) map[int64]int {
	x := uint64(k)
	x ^= x >> 33
	x *= 0xff51afd7ed558ccd
	x ^= x >> 33
	i := x & 63
	bit := uint64(1) << i
	if *dirty&bit == 0 {
		old := m[i]
		n := make(map[int64]int, len(old)+1)
		for key, v := range old {
			n[key] = v
		}
		m[i] = n
		*dirty |= bit
		g.copied += len(old)
		g.buckets++
	}
	return m[i]
}
func (g *group5423) add(c change5423) error {
	g.rows += int64(c.sign)
	if g.rows < 0 {
		return errors.New("negative rows")
	}
	add := func(m map[int64]int, k int64) error {
		n := m[k] + c.sign
		if n < 0 {
			return errors.New("negative multiplicity")
		}
		if n == 0 {
			delete(m, k)
		} else {
			m[k] = n
		}
		return nil
	}
	if c.hasT {
		if e := add(g.owned(&g.t, &g.dirtyT, c.t), c.t); e != nil {
			return e
		}
	}
	if c.hasV {
		if e := add(g.owned(&g.v, &g.dirtyV, c.v), c.v); e != nil {
			return e
		}
		g.nonnull += int64(c.sign)
		z := big.NewInt(c.v)
		if c.sign < 0 {
			z.Neg(z)
		}
		g.sum.Add(&g.sum, z)
	}
	if g.nonnull < 0 || g.nonnull > g.rows {
		return errors.New("invalid present count")
	}
	if g.rows == 0 && (g.nonnull != 0 || g.sum.Sign() != 0 || count5423(&g.t) != 0 || count5423(&g.v) != 0) {
		return errors.New("nonempty zero group")
	}
	return nil
}
func new5423(s *Store, root *RecordsRoot) (*view5423, int, error) {
	v := &view5423{root: root, groups: map[string]*group5423{}}
	r, e := s.TypedOpen(root.ID, root.Gen)
	if e != nil {
		return nil, 0, e
	}
	defer r.Close()
	q := TypedScan{Fields: fields5423}
	n := 0
	for {
		st, e := r.Scan(q, func(row *TypedRow) error {
			c, e := row5423(row, 1)
			if e != nil {
				return e
			}
			g := v.groups[c.p]
			if g == nil {
				g = clone5423(nil)
				v.groups[c.p] = g
			}
			n++
			return g.add(c)
		})
		if e != nil {
			return nil, n, e
		}
		if st.Next == "" {
			break
		}
		q.After = st.Next
	}
	return v, n, nil
}
func (v *view5423) advance(ctx context.Context, s *Store, next *RecordsRoot) (*view5423, int, int, error) {
	if next.ID != v.root.ID || next.SchemaHash != v.root.SchemaHash {
		return nil, 0, 0, errors.New("schema or source mismatch; rebuild")
	}
	if e := ctx.Err(); e != nil {
		return nil, 0, 0, e
	}
	var delta []change5423
	changed := 0
	a, b, e := s.TypedDiff(v.root.ID, v.root.Gen, next.ID, next.Gen, fields5423, false, func(ch *TypedRowChange) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		changed++
		for i, r := range []*TypedRow{ch.From, ch.To} {
			if r != nil {
				c, e := row5423(r, 2*i-1)
				if e != nil {
					return e
				}
				delta = append(delta, c)
			}
		}
		return nil
	})
	if e != nil {
		return nil, changed, 0, e
	}
	if a.Commitment() != v.root.Commitment() || b.Commitment() != next.Commitment() {
		return nil, changed, 0, errors.New("source generation mismatch")
	}
	n := &view5423{root: next, groups: make(map[string]*group5423, len(v.groups))}
	for k, g := range v.groups {
		n.groups[k] = g
	}
	touched := map[string]bool{}
	for _, c := range delta {
		if e := ctx.Err(); e != nil {
			return nil, changed, len(touched), e
		}
		if !touched[c.p] {
			n.groups[c.p] = clone5423(n.groups[c.p])
			touched[c.p] = true
		}
		if e := n.groups[c.p].add(c); e != nil {
			return nil, changed, len(touched), e
		}
	}
	for k := range touched {
		if n.groups[k].rows == 0 {
			delete(n.groups, k)
		}
	}
	return n, changed, len(touched), nil
}
func (v *view5423) rows() [][]string {
	keys := make([]string, 0, len(v.groups))
	for k := range v.groups {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var out [][]string
	for _, k := range keys {
		g := v.groups[k]
		sum, lo, hi := "null", "null", "null"
		if g.nonnull > 0 {
			sum = g.sum.String()
		}
		var minT, maxT int64
		first := true
		for _, bucket := range g.t {
			for j := range bucket {
				if first || j < minT {
					minT = j
				}
				if first || j > maxT {
					maxT = j
				}
				first = false
			}
		}
		if !first {
			lo, hi = fmt.Sprint(minT), fmt.Sprint(maxT)
		}
		out = append(out, []string{k, fmt.Sprint(g.rows), fmt.Sprint(g.nonnull), sum, lo, hi, fmt.Sprint(count5423(&g.v))})
	}
	return out
}
func sql5423(ctx context.Context, s *Store, r *RecordsRoot) ([][]string, error) {
	var result [][]string
	_, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: "select project,count(*),count(v),sum(v),min(t),max(t),count(distinct v) from a group by project order by project", From: map[string]SQLFrom{"a": {Records: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error {
		var a []any
		d := json.NewDecoder(bytes.NewReader(b))
		d.UseNumber()
		if e := d.Decode(&a); e != nil {
			return e
		}
		if len(a) != 7 {
			return errors.New("sql arity")
		}
		o := make([]string, 7)
		for i, v := range a {
			if v == nil {
				o[i] = "null"
			} else {
				o[i] = fmt.Sprint(v)
				if i > 0 {
					r, ok := new(big.Rat).SetString(o[i])
					if !ok || !r.IsInt() {
						return errors.New("unexpected numeric result")
					}
					o[i] = r.Num().String()
				}
			}
		}
		result = append(result, o)
		return nil
	})
	return result, e
}
func TestNativeIncrementalGroup5423(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5423"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	type raw struct {
		Project string `json:"project"`
		T, V    int64
	}
	var events []raw
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var z raw
		if e = json.Unmarshal(sc.Bytes(), &z); e != nil {
			t.Fatal(e)
		}
		events = append(events, z)
	}
	if e = sc.Err(); e != nil || len(events) != 21559 {
		t.Fatal("source", len(events), e)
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
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"t","type":"int64","nullable":true},{"name":"v","type":"int64","nullable":true}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(&schema, "incremental group reference")
	if e != nil {
		t.Fatal(e)
	}
	op := func(id, at int, kind string, null bool) json.RawMessage {
		ev := events[at]
		var tv, vv any = ev.T, ev.V
		if null {
			tv = nil
			vv = nil
		}
		b, e := json.Marshal(map[string]any{"op": kind, "row": map[string]any{"id": id, "project": ev.Project, "t": tv, "v": vv}})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for i := 0; i < 8192; i += 256 {
		q := &TypedBatch{}
		for j := i; j < i+256; j++ {
			q.Raw = append(q.Raw, op(j, j, "insert", j%97 == 0))
		}
		if _, e = s.TypedCommit(r.ID, q); e != nil {
			t.Fatal(e)
		}
	}
	root, e := s.RecordsRootAt(r.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	v, n, e := new5423(s, root)
	if e != nil || n != 8192 {
		t.Fatal("base", n, e)
	}
	same := func(v *view5423) (time.Duration, [][]string) {
		t.Helper()
		st := time.Now()
		want, e := sql5423(ctx, s, v.root)
		elapsed := time.Since(st)
		if e != nil || !slices.EqualFunc(want, v.rows(), func(a, b []string) bool { return slices.Equal(a, b) }) {
			t.Fatal("native SQL group equality", e, v.root.Gen, len(want), len(v.rows()))
		}
		return elapsed, want
	}
	_, base := same(v)
	first := v
	for epoch := 0; epoch < 5; epoch++ {
		q := &TypedBatch{}
		switch epoch {
		case 0:
			for j := 0; j < 32; j++ {
				q.Raw = append(q.Raw, op(j, 8192+j, "put", j%7 == 0))
			}
		case 1:
			for j := 32; j < 56; j++ {
				q.Raw = append(q.Raw, json.RawMessage(fmt.Sprintf(`{"op":"delete","key":[%d]}`, j)))
			}
		case 2:
			for j := 0; j < 32; j++ {
				q.Raw = append(q.Raw, op(8192+j, 9000+j, "insert", j%5 == 0))
			}
		case 3:
			for j := 56; j < 88; j++ {
				q.Raw = append(q.Raw, op(j, j, "put", true))
			}
		case 4:
			for j := 0; j < 32; j++ {
				q.Raw = append(q.Raw, op(j, j, "put", j%97 == 0))
			}
		}
		if _, e = s.TypedCommit(r.ID, q); e != nil {
			t.Fatal(e)
		}
		next, e := s.RecordsRootAt(r.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		oldRows := v.rows()
		st := time.Now()
		nv, changed, touched, e := v.advance(ctx, s, next)
		elapsed := time.Since(st)
		if e != nil {
			t.Fatal(e)
		}
		expected := len(q.Raw)
		if epoch == 0 || epoch == 4 {
			for j := 0; j < 32; j++ {
				a, b := events[j], events[8192+j]
				na, nb := j%97 == 0, j%7 == 0
				if a.Project == b.Project && na == nb && (na || a.T == b.T && a.V == b.V) {
					expected--
				}
			}
		}
		if changed != expected {
			t.Fatal("changed rows", changed, expected)
		}
		full, _ := same(nv)
		if !slices.EqualFunc(oldRows, v.rows(), func(a, b []string) bool { return slices.Equal(a, b) }) {
			t.Fatal("old state mutated")
		}
		entries, copied := 0, 0
		for k, g := range nv.groups {
			entries += count5423(&g.t) + count5423(&g.v)
			if v.groups[k] != g {
				copied += g.copied
			}
		}
		t.Logf("epoch%d generation%d rows%d changed%d touchedGroups%d allGroups%d stateEntries%d copiedEntries%d deltaNs%d nativeSqlNs%d", epoch, next.Gen, next.Rows, changed, touched, len(nv.groups), entries, copied, elapsed.Nanoseconds(), full.Nanoseconds())
		v = nv
	}
	if !slices.EqualFunc(base, first.rows(), func(a, b []string) bool { return slices.Equal(a, b) }) {
		t.Fatal("base state lost")
	}
	same(first)
	c, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, _, e := v.advance(c, s, v.root); e == nil {
		t.Fatal("cancel")
	}
	altered := &TypedBatch{Evolve: []TypedChange{{Op: "rename", Name: "v", To: "value"}}}
	if _, e = s.TypedCommit(r.ID, altered); e != nil {
		t.Fatal("schema evolve", e)
	}
	next, e := s.RecordsRootAt(r.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, _, e = v.advance(ctx, s, next); e == nil {
		t.Fatal("schema mismatch must rebuild")
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	same(v)
	same(first)
}
