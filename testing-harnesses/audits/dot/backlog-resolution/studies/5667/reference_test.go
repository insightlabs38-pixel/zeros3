package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type group5667 struct {
	rows, nonnull   int64
	sum             big.Int
	t, v            [64]map[int64]int
	dirtyT, dirtyV  uint64
	copied, buckets int
}
type change5667 struct {
	p          string
	t, v       int64
	hasT, hasV bool
	sign       int
}
type view5667 struct {
	root   *RecordsRoot
	groups map[string]*group5667
}

var fields5667 = []string{"project", "t", "v"}

func row5667(r *TypedRow, sign int) (change5667, error) {
	if len(r.Values) != 3 || r.Values[0].State != TypedPresent {
		return change5667{}, errors.New("group source row")
	}
	return change5667{p: string(r.Values[0].B), t: r.Values[1].Int(), v: r.Values[2].Int(), hasT: r.Values[1].State == TypedPresent, hasV: r.Values[2].State == TypedPresent, sign: sign}, nil
}
func clone5667(g *group5667) *group5667 {
	n := &group5667{}
	if g != nil {
		n.rows, n.nonnull = g.rows, g.nonnull
		n.sum.Set(&g.sum)
		n.t, n.v = g.t, g.v
	}
	return n
}
func count5667(m *[64]map[int64]int) int {
	n := 0
	for _, b := range m {
		n += len(b)
	}
	return n
}
func (g *group5667) owned(m *[64]map[int64]int, dirty *uint64, k int64) map[int64]int {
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
func (g *group5667) add(c change5667) error {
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
	if g.rows == 0 && (g.nonnull != 0 || g.sum.Sign() != 0 || count5667(&g.t) != 0 || count5667(&g.v) != 0) {
		return errors.New("nonempty zero group")
	}
	return nil
}
func new5667(s *Store, root *RecordsRoot) (*view5667, int, error) {
	v := &view5667{root: root, groups: map[string]*group5667{}}
	r, e := s.TypedOpen(root.ID, root.Gen)
	if e != nil {
		return nil, 0, e
	}
	defer r.Close()
	q := TypedScan{Fields: fields5667}
	n := 0
	for {
		st, e := r.Scan(q, func(row *TypedRow) error {
			c, e := row5667(row, 1)
			if e != nil {
				return e
			}
			g := v.groups[c.p]
			if g == nil {
				g = clone5667(nil)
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
func (v *view5667) advance(ctx context.Context, s *Store, next *RecordsRoot) (*view5667, int, int, error) {
	if next.ID != v.root.ID || next.SchemaHash != v.root.SchemaHash {
		return nil, 0, 0, errors.New("schema or source mismatch; rebuild")
	}
	if e := ctx.Err(); e != nil {
		return nil, 0, 0, e
	}
	var delta []change5667
	changed := 0
	a, b, e := s.TypedDiff(v.root.ID, v.root.Gen, next.ID, next.Gen, fields5667, false, func(ch *TypedRowChange) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		changed++
		for i, r := range []*TypedRow{ch.From, ch.To} {
			if r != nil {
				c, e := row5667(r, 2*i-1)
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
	n := &view5667{root: next, groups: make(map[string]*group5667, len(v.groups))}
	for k, g := range v.groups {
		n.groups[k] = g
	}
	touched := map[string]bool{}
	for _, c := range delta {
		if e := ctx.Err(); e != nil {
			return nil, changed, len(touched), e
		}
		if !touched[c.p] {
			n.groups[c.p] = clone5667(n.groups[c.p])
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
func (v *view5667) rows() [][]string {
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
		out = append(out, []string{k, fmt.Sprint(g.rows), fmt.Sprint(g.nonnull), sum, lo, hi, fmt.Sprint(count5667(&g.v))})
	}
	return out
}
func sql5667(ctx context.Context, s *Store, r *RecordsRoot) ([][]string, error) {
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
func TestNativeIncrementalGroup5667(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5667"))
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
	v, n, e := new5667(s, root)
	if e != nil || n != 8192 {
		t.Fatal("base", n, e)
	}
	same := func(v *view5667) (time.Duration, [][]string) {
		t.Helper()
		st := time.Now()
		want, e := sql5667(ctx, s, v.root)
		elapsed := time.Since(st)
		if e != nil || !slices.EqualFunc(want, v.rows(), func(a, b []string) bool { return slices.Equal(a, b) }) {
			t.Fatal("native SQL group equality", e, v.root.Gen, len(want), len(v.rows()))
		}
		return elapsed, want
	}
	_, base := same(v)
	first := v
	carriers := make([]*carrier5667, 0, 2)
	for _, mode := range []string{"flat", "quantauto"} {
		c, e := newCarrier5667(s, v, mode)
		if e != nil {
			t.Fatal(e)
		}
		carriers = append(carriers, c)
		c.verify(t, s, v)
	}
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
		for _, c := range carriers {
			prev := c.root
			p, ops, readB, writeB, e := c.advance(ctx, s, v.root, next)
			if e != nil {
				t.Fatal("persistent delta", c.mode, e)
			}
			c.verify(t, s, nv)
			c.verifyAt(t, s, prev, v)
			t.Logf("persistent epoch%d mode%s ops%d priorReadB%d changedWriteB%d nativeNodeB%d nativeChunkB%d exact", epoch, c.mode, ops, readB, writeB, p.NodeBytes, p.ChunkBytes)
		}
		if !slices.EqualFunc(oldRows, v.rows(), func(a, b []string) bool { return slices.Equal(a, b) }) {
			t.Fatal("old state mutated")
		}
		entries, copied := 0, 0
		for k, g := range nv.groups {
			entries += count5667(&g.t) + count5667(&g.v)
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
	for _, c := range carriers {
		c.verify(t, s, v)
		c.verifyAt(t, s, c.first, first)
	}
}

type carrier5667 struct {
	mode        string
	root, first *RecordsRoot
	cuts        map[string][]int64
}

func binding5667(r *RecordsRoot) []byte {
	return []byte(fmt.Sprintf("%s/%d/%x/%x", r.ID, r.Gen, r.SchemaHash, r.Commitment()))
}
func groupKey5667(p string) string           { return hex.EncodeToString([]byte(p)) }
func cutsKey5667(p string, role byte) string { return groupKey5667(p) + ":" + string(role) }
func bucketKey5667(p string, role byte, cut []int64, x int64) string {
	i, _ := slices.BinarySearch(cut, x)
	if i < len(cut) && cut[i] == x {
		i++
	}
	return cutsKey5667(p, role) + ":" + fmt.Sprintf("%04x", i)
}
func encodeCount5667(m map[int64]int) []byte {
	keys := make([]int64, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	b := binary.AppendUvarint(nil, uint64(len(keys)))
	for _, k := range keys {
		b = binary.BigEndian.AppendUint64(b, uint64(k)^1<<63)
		b = binary.AppendUvarint(b, uint64(m[k]))
	}
	var z bytes.Buffer
	w, _ := zlib.NewWriterLevel(&z, 6)
	w.Write(b)
	w.Close()
	if z.Len() < len(b) {
		return append([]byte{'Z'}, z.Bytes()...)
	}
	return append([]byte{'R'}, b...)
}
func decodeCount5667(b []byte) (map[int64]int, error) {
	m := map[int64]int{}
	if len(b) == 0 {
		return m, nil
	}
	tag := b[0]
	b = b[1:]
	if tag == 'Z' {
		r, e := zlib.NewReader(bytes.NewReader(b))
		if e != nil {
			return nil, e
		}
		b, e = io.ReadAll(io.LimitReader(r, 4<<20))
		r.Close()
		if e != nil {
			return nil, e
		}
	} else if tag != 'R' {
		return nil, fmt.Errorf("count encoding")
	}
	n, k := binary.Uvarint(b)
	if k <= 0 || n > uint64(len(b)/9+1) {
		return nil, fmt.Errorf("count arity")
	}
	b = b[k:]
	var prev int64
	for i := uint64(0); i < n; i++ {
		if len(b) < 9 {
			return nil, fmt.Errorf("short count")
		}
		x := int64(binary.BigEndian.Uint64(b) ^ 1<<63)
		b = b[8:]
		v, k := binary.Uvarint(b)
		if k <= 0 || v == 0 || v > 1<<30 || (i > 0 && x <= prev) {
			return nil, fmt.Errorf("count value")
		}
		b = b[k:]
		prev = x
		m[x] = int(v)
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("trailing count")
	}
	return m, nil
}
func flatten5667(m *[64]map[int64]int) map[int64]int {
	r := map[int64]int{}
	for _, b := range m {
		for x, c := range b {
			r[x] = c
		}
	}
	return r
}
func (c *carrier5667) all(v *view5667) map[string][]byte {
	a := map[string][]byte{"binding": binding5667(v.root)}
	for k, cut := range c.cuts {
		b := make([]byte, 0, len(cut)*8)
		for _, x := range cut {
			b = binary.BigEndian.AppendUint64(b, uint64(x)^1<<63)
		}
		a["cut:"+k] = b
	}
	for p, g := range v.groups {
		a["group:"+groupKey5667(p)] = binary.AppendUvarint(nil, uint64(g.rows))
		for _, f := range []struct {
			role  byte
			table *[64]map[int64]int
		}{{'T', &g.t}, {'V', &g.v}} {
			parts := map[string]map[int64]int{}
			for x, v := range flatten5667(f.table) {
				k := bucketKey5667(p, f.role, c.cuts[cutsKey5667(p, f.role)], x)
				m := parts[k]
				if m == nil {
					m = map[int64]int{}
					parts[k] = m
				}
				m[x] = v
			}
			for k, m := range parts {
				a["count:"+k] = encodeCount5667(m)
			}
		}
	}
	return a
}
func orderedKeys5667[V any](a map[string]V) []string {
	ks := make([]string, 0, len(a))
	for k := range a {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	return ks
}
func newCarrier5667(s *Store, v *view5667, mode string) (*carrier5667, error) {
	c := &carrier5667{mode: mode, cuts: map[string][]int64{}}
	if mode == "quantauto" {
		for p, g := range v.groups {
			for _, f := range []struct {
				role  byte
				table *[64]map[int64]int
			}{{'T', &g.t}, {'V', &g.v}} {
				m := flatten5667(f.table)
				xs := make([]int64, 0, len(m))
				for x := range m {
					xs = append(xs, x)
				}
				slices.Sort(xs)
				n := max(1, min(256, (len(xs)+127)/128))
				var cut []int64
				for i := 1; i < n; i++ {
					cut = append(cut, xs[len(xs)*i/n])
				}
				c.cuts[cutsKey5667(p, f.role)] = slices.Compact(cut)
			}
		}
	}
	r, e := s.RecordsCreate("test-only native persistent aggregate " + mode)
	if e != nil {
		return nil, e
	}
	b := &RecordBatch{Expect: r.Gen}
	a := c.all(v)
	for _, k := range orderedKeys5667(a) {
		b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: a[k]})
	}
	rr, e := s.RecordsCommit(r.ID, b)
	if e != nil {
		return nil, e
	}
	c.root, c.first = rr.Root, rr.Root
	return c, nil
}
func (c *carrier5667) advance(ctx context.Context, s *Store, prev, next *RecordsRoot) (*RecordBatchResult, int, int, int, error) {
	if prev.ID != next.ID || prev.SchemaHash != next.SchemaHash {
		return nil, 0, 0, 0, fmt.Errorf("source schema change")
	}
	if e := ctx.Err(); e != nil {
		return nil, 0, 0, 0, e
	}
	r, e := s.RecordsOpen(c.root.ID, c.root.Gen)
	if e != nil {
		return nil, 0, 0, 0, e
	}
	defer r.Close()
	b, ok, e := r.Get("binding")
	if e != nil || !ok || !bytes.Equal(b, binding5667(prev)) {
		return nil, 0, 0, 0, fmt.Errorf("source binding")
	}
	type groupEdit struct{ n int64 }
	gm := map[string]*groupEdit{}
	cm := map[string]map[int64]int{}
	original := map[string][]byte{}
	readB := len(b)
	writeB := 0
	get := func(k string) ([]byte, error) {
		b, ok, e := r.Get(k)
		if e != nil {
			return nil, e
		}
		if ok {
			readB += len(b)
			original[k] = bytes.Clone(b)
			return b, nil
		}
		return nil, nil
	}
	// Read only the touched persistent multiset partitions; no prior full group state.
	apply := func(x change5667) error {
		key := "group:" + groupKey5667(x.p)
		g := gm[key]
		if g == nil {
			b, e := get(key)
			if e != nil {
				return e
			}
			n := uint64(0)
			if len(b) > 0 {
				var k int
				n, k = binary.Uvarint(b)
				if k != len(b) || n > 1<<50 {
					return fmt.Errorf("group count")
				}
			}
			g = &groupEdit{int64(n)}
			gm[key] = g
		}
		g.n += int64(x.sign)
		if g.n < 0 {
			return fmt.Errorf("negative group count")
		}
		for _, f := range []struct {
			role byte
			x    int64
			has  bool
		}{{'T', x.t, x.hasT}, {'V', x.v, x.hasV}} {
			if !f.has {
				continue
			}
			key := "count:" + bucketKey5667(x.p, f.role, c.cuts[cutsKey5667(x.p, f.role)], f.x)
			m := cm[key]
			if m == nil {
				b, e := get(key)
				if e != nil {
					return e
				}
				m, e = decodeCount5667(b)
				if e != nil {
					return e
				}
				cm[key] = m
			}
			m[f.x] += x.sign
			if m[f.x] < 0 {
				return fmt.Errorf("negative multiplicity")
			}
			if m[f.x] == 0 {
				delete(m, f.x)
			}
		}
		return nil
	}
	a, z, e := s.TypedDiff(prev.ID, prev.Gen, next.ID, next.Gen, fields5667, false, func(ch *TypedRowChange) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		for i, row := range []*TypedRow{ch.From, ch.To} {
			if row != nil {
				x, e := row5667(row, 2*i-1)
				if e != nil {
					return e
				}
				if e = apply(x); e != nil {
					return e
				}
			}
		}
		return nil
	})
	if e != nil || a.Commitment() != prev.Commitment() || z.Commitment() != next.Commitment() {
		return nil, 0, 0, 0, fmt.Errorf("exact source delta: %v", e)
	}
	if e := ctx.Err(); e != nil {
		return nil, 0, 0, 0, e
	}
	newValues := map[string][]byte{}
	for k, g := range gm {
		if g.n > 0 {
			newValues[k] = binary.AppendUvarint(nil, uint64(g.n))
		} else {
			newValues[k] = nil
		}
	}
	for k, m := range cm {
		if len(m) > 0 {
			newValues[k] = encodeCount5667(m)
		} else {
			newValues[k] = nil
		}
	}
	batch := &RecordBatch{Expect: c.root.Gen, Ops: []RecordOp{{Op: "put", Key: "binding", Value: binding5667(next)}}}
	for _, k := range orderedKeys5667(newValues) {
		v := newValues[k]
		if bytes.Equal(v, original[k]) {
			continue
		}
		if v == nil {
			batch.Ops = append(batch.Ops, RecordOp{Op: "delete", Key: k})
		} else {
			batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: k, Value: v})
			writeB += len(v)
		}
	}
	res, e := s.RecordsCommit(c.root.ID, batch)
	if e != nil || !res.Committed {
		return nil, 0, 0, 0, fmt.Errorf("persistent publication: %v", e)
	}
	c.root = res.Root
	return res, len(batch.Ops), readB, writeB, nil
}
func (c *carrier5667) verifyAt(t *testing.T, s *Store, r *RecordsRoot, v *view5667) {
	t.Helper()
	rd, e := s.RecordsOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	expected := c.all(v)
	if int64(len(expected)) != r.Records {
		t.Fatal("persistent record count", c.mode, r.Records, len(expected))
	}
	actual := &view5667{root: v.root, groups: map[string]*group5667{}}
	for k, b := range expected {
		a, ok, e := rd.Get(k)
		if e != nil || !ok || !bytes.Equal(a, b) {
			t.Fatal("persistent exact bytes", c.mode, k, e)
		}
		if p, ok := strings.CutPrefix(k, "group:"); ok {
			q, _ := hex.DecodeString(p)
			g := actual.groups[string(q)]
			if g == nil {
				g = clone5667(nil)
				actual.groups[string(q)] = g
			}
			n, k := binary.Uvarint(a)
			if k != len(a) {
				t.Fatal("group count")
			}
			g.rows = int64(n)
		}
		if p, ok := strings.CutPrefix(k, "count:"); ok {
			parts := strings.Split(p, ":")
			if len(parts) != 3 {
				t.Fatal("count key")
			}
			q, e := hex.DecodeString(parts[0])
			if e != nil {
				t.Fatal(e)
			}
			g := actual.groups[string(q)]
			if g == nil {
				g = clone5667(nil)
				actual.groups[string(q)] = g
			}
			m, e := decodeCount5667(a)
			if e != nil {
				t.Fatal(e)
			}
			n, e := strconv.ParseUint(parts[2], 16, 16)
			if e != nil {
				t.Fatal(e)
			}
			role := parts[1][0]
			for x, v := range m {
				if bucketKey5667(string(q), role, c.cuts[cutsKey5667(string(q), role)], x) != p {
					t.Fatal("bucket identity", n)
				}
				if role == 'T' {
					g.owned(&g.t, &g.dirtyT, x)[x] = v
				} else if role == 'V' {
					g.owned(&g.v, &g.dirtyV, x)[x] = v
					g.nonnull += int64(v)
					g.sum.Add(&g.sum, new(big.Int).Mul(big.NewInt(x), big.NewInt(int64(v))))
				} else {
					t.Fatal("role")
				}
			}
		}
	}
	if !slices.EqualFunc(actual.rows(), v.rows(), func(a, b []string) bool { return slices.Equal(a, b) }) {
		t.Fatal("persistent reconstructed aggregate", c.mode)
	}
}
func (c *carrier5667) verify(t *testing.T, s *Store, v *view5667) {
	t.Helper()
	c.verifyAt(t, s, c.root, v)
}
