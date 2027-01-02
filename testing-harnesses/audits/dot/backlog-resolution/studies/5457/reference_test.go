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
	"strings"
	"testing"
	"time"
)

type sumKey5457 struct {
	node   [32]byte
	field  qpID
	lo, hi string
}
type sum5457 struct {
	rows, present uint64
	hi            int64
	lo            uint64
}

func (v *sum5457) add(x sum5457) {
	lo, c := bits.Add64(v.lo, x.lo, 0)
	hi, _ := bits.Add64(uint64(v.hi), uint64(x.hi), c)
	v.lo, v.hi = lo, int64(hi)
	v.rows += x.rows
	v.present += x.present
}
func (v *sum5457) integer(n int64) { v.add(sum5457{present: 1, hi: n >> 63, lo: uint64(n)}) }
func (v sum5457) big() *big.Int {
	return new(big.Int).Add(new(big.Int).Lsh(big.NewInt(v.hi), 64), new(big.Int).SetUint64(v.lo))
}

type sumCache5457 struct {
	m           map[sumKey5457]sum5457
	used, limit int64
}

func (c *sumCache5457) put(k sumKey5457, v sum5457) {
	n := int64(160 + len(k.lo) + len(k.hi))
	if _, ok := c.m[k]; !ok && c.used <= c.limit-n {
		c.m[k] = v
		c.used += n
	}
}

type sumMet5457 struct{ hits, misses, rows, bytes int64 }

func aggregate5457(ctx context.Context, s *Store, root *RecordsRoot, c *sumCache5457) (out [2]sum5457, m sumMet5457, err error) {
	rd, e := s.RecordsOpen(root.ID, root.Gen)
	if e != nil {
		return out, m, e
	}
	defer rd.Close()
	if rd.root.Commitment() != root.Commitment() {
		return out, m, fmt.Errorf("root")
	}
	src, e := s.tqSourceOf(rd, &RecordsQuery{})
	if e != nil {
		return out, m, e
	}
	ids, all, e := qpIDs(src)
	if e != nil {
		return out, m, e
	}
	fs := src.fields()
	var wanted []int
	for _, name := range []string{"t", "v"} {
		i := slices.IndexFunc(fs, func(f tqField) bool { return f.Name == name && f.Type.Kind == TypedInt64 })
		if i < 0 {
			return out, m, fmt.Errorf("field")
		}
		wanted = append(wanted, i)
	}
	part := src.whole()
	l := &qpLeaves{s: s, tree: rd.root.tree, ids: ids, part: part.lo}
	defer s.beginRead()()
	err = l.walk(part, func(g *qpGroupAt, from, to int) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		for j := from; j < to; j++ {
			ref := g.node.kids[j]
			var vals [2]sum5457
			var keys [2]sumKey5457
			var need []int
			for i, f := range wanted {
				keys[i] = sumKey5457{ref.sum, ids[f], part.lo, part.hi}
				if v, ok := c.m[keys[i]]; ok {
					vals[i] = v
					m.hits++
				} else {
					need = append(need, f)
					m.misses++
				}
			}
			if len(need) > 0 {
				n, e := s.mapNode(recMap, ref)
				if e != nil {
					return e
				}
				a, _ := slices.BinarySearch(n.keys, part.lo)
				z := len(n.keys)
				if part.hi != "" {
					z, _ = slices.BinarySearch(n.keys, part.hi)
				}
				if a > z || !(a == 0 || n.keys[a-1] < l.part) || !(z == len(n.keys) || !bytes.HasPrefix([]byte(n.keys[z]), []byte(l.part))) {
					return fmt.Errorf("wrong partition")
				}
				m.rows += int64(z - a)
				m.bytes += int64(ref.n)
				sample := &qpSample{ids: all, large: map[int][2]int64{}, b: tqBatch{keys: n.keys[a:z], rows: n.vals[a:z], cols: make([]tqCol, len(fs)), have: make([]bool, len(fs))}}
				if e = sample.decode(src, need); e != nil {
					return e
				}
				for _, f := range need {
					i := slices.Index(wanted, f)
					v := sum5457{rows: uint64(z - a)}
					for r, st := range sample.b.cols[f].state[:z-a] {
						if st == TypedUnread {
							return fmt.Errorf("unread data")
						}
						if st == TypedPresent {
							value := sample.b.cols[f].get(fs[f].class, r)
							v.integer(value.Int())
						}
					}
					vals[i] = v
					c.put(keys[i], v)
				}
			}
			for i := range vals {
				out[i].add(vals[i])
			}
		}
		return nil
	})
	return
}
func TestNativeSumLeaf5457(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5457"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	type event struct {
		Project, Filename, Key, SHA256 string
		T, V                           int64
	}
	var rows []event
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, x)
	}
	if e = sc.Err(); e != nil || len(rows) != 21559 {
		t.Fatal("source", len(rows), e)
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
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"filename","type":"text"},{"name":"keytext","type":"text"},{"name":"sha256","type":"text"},{"name":"t","type":"int64","nullable":true},{"name":"v","type":"int64","nullable":true}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(&schema, "historical facts ref")
	if e != nil {
		t.Fatal(e)
	}
	type actual struct {
		t, v    int64
		present bool
	}
	model := make([]actual, len(rows))
	op := func(i, at int, kind string, makeNull bool) json.RawMessage {
		x := rows[at]
		var tv, vv any = x.T, x.V
		if i%257 == 0 {
			vv = int64(math.MaxInt64)
		}
		if i%263 == 0 {
			vv = int64(math.MinInt64)
		}
		model[i] = actual{tv.(int64), vv.(int64), !makeNull}
		if makeNull {
			tv = nil
			vv = nil
		}
		b, e := json.Marshal(map[string]any{"op": kind, "row": map[string]any{"id": i, "project": x.Project, "filename": x.Filename, "keytext": x.Key, "sha256": x.SHA256, "t": tv, "v": vv}})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for i := 0; i < len(rows); i += 256 {
		q := &TypedBatch{}
		for j := i; j < min(len(rows), i+256); j++ {
			q.Raw = append(q.Raw, op(j, j, "insert", j%97 == 0))
		}
		if _, e = s.TypedCommit(r.ID, q); e != nil {
			t.Fatal(e)
		}
	}
	head, e := s.RecordsRootAt(r.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()

	cache := &sumCache5457{m: map[sumKey5457]sum5457{}, limit: 1 << 20}
	check := func(name string, root *RecordsRoot, expected []actual) {
		t.Helper()
		start := time.Now()
		got, m, e := aggregate5457(ctx, s, root, cache)
		elapsed := time.Since(start)
		if e != nil {
			t.Fatal(name, e)
		}
		var sums [2]big.Int
		var n uint64
		for _, x := range expected {
			if x.present {
				n++
				sums[0].Add(&sums[0], big.NewInt(x.t))
				sums[1].Add(&sums[1], big.NewInt(x.v))
			}
		}
		for i, x := range got {
			if x.rows != uint64(len(expected)) || x.present != n || x.big().Cmp(&sums[i]) != 0 {
				t.Fatal("independent wide sum", name, i, x.big(), &sums[i], x.present, n)
			}
		}
		var wire []byte
		start = time.Now()
		end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: "select count(*),count(t),sum(t),avg(t),count(v),sum(v),avg(v) from a", From: map[string]SQLFrom{"a": {Records: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error { wire = bytes.Clone(b); return nil })
		if e != nil || end.Rows != 1 {
			t.Fatal("stock SQL", name, e)
		}
		var x []json.RawMessage
		if e = json.Unmarshal(wire, &x); e != nil || len(x) != 7 || string(x[0]) != fmt.Sprint(len(expected)) {
			t.Fatal("SQL wire", name, string(wire), e)
		}
		for i, v := range got {
			if string(x[1+i*3]) != fmt.Sprint(n) {
				t.Fatal("native count")
			}
			if n == 0 {
				if string(x[2+i*3]) != "null" || string(x[3+i*3]) != "null" {
					t.Fatal("empty semantics")
				}
				continue
			}
			if strings.Trim(string(x[2+i*3]), "\"") != v.big().String() {
				t.Fatal("native decimal sum", name, i, string(x[2+i*3]), v.big())
			}
			var a float64
			if e = json.Unmarshal(x[3+i*3], &a); e != nil {
				t.Fatal(e)
			}
			rat := new(big.Rat).SetFrac(&sums[i], new(big.Int).SetUint64(n))
			ref, _ := rat.Float64()
			if math.Float64bits(ref) != math.Float64bits(a) {
				t.Fatal("native exact mean", name, i, ref, a)
			}
		}
		t.Logf("case%s gen%d rows%d hits%d misses%d decodedRows%d logicalBytes%d cacheEntries%d cacheCharge%d sumNs%d stockNs%d", name, root.Gen, root.Rows, m.hits, m.misses, m.rows, m.bytes, len(cache.m), cache.used, elapsed.Nanoseconds(), time.Since(start).Nanoseconds())
	}
	check("cold", head, model)
	check("warm", head, model)
	base := head
	baseModel := slices.Clone(model)
	for epoch := 0; epoch < 3; epoch++ {
		q := &TypedBatch{}
		for i := 0; i < 32; i++ {
			j := i + epoch*64
			if epoch == 2 {
				j = i * 659 % len(rows)
			}
			q.Raw = append(q.Raw, op(j, (j+1234)%len(rows), "put", i%7 == 0))
		}
		if _, e = s.TypedCommit(r.ID, q); e != nil {
			t.Fatal(e)
		}
		head, e = s.RecordsRootAt(r.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		check(fmt.Sprintf("changed-%d", epoch), head, model)
		check(fmt.Sprintf("repeat-%d", epoch), head, model)
	}
	check("historical", base, baseModel)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	check("reopened", head, model)
	check("historical-reopened", base, baseModel)
}
