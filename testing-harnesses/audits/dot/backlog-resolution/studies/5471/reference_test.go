package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"
)

type degreeKey5471 struct {
	node        [32]byte
	key, filter qpID
	lo, hi      string
	filtered    bool
}
type degreeLeaf5471 struct {
	m      map[string]int64
	lo, hi int64
	valid  bool
}
type degreeCache5471 struct {
	items       map[degreeKey5471]degreeLeaf5471
	used, limit int64
}
type degreeMet5471 struct{ hit, skip, decodeRows, decodeBytes, ambiguous int64 }

func (d *degreeCache5471) keep(k degreeKey5471, v degreeLeaf5471) {
	if _, ok := d.items[k]; ok {
		return
	}
	if len(v.m) > 64 {
		return
	}
	n := int64(160 + len(k.lo) + len(k.hi))
	for x := range v.m {
		n += int64(64 + len(x))
	}
	if n > 16<<10 || d.used > d.limit-n {
		return
	}
	d.items[k] = v
	d.used += n
}
func mergeDegree5471(dst, src map[string]int64) {
	for k, v := range src {
		dst[k] += v
	}
}
func degree5471(ctx context.Context, s *Store, root *RecordsRoot, key, filter string, cut int64, ge bool, c *degreeCache5471) (map[string]int64, degreeMet5471, error) {
	out := map[string]int64{}
	var met degreeMet5471
	rd, e := s.RecordsOpen(root.ID, root.Gen)
	if e != nil {
		return nil, met, e
	}
	defer rd.Close()
	if rd.root.Commitment() != root.Commitment() {
		return nil, met, fmt.Errorf("root")
	}
	src, e := s.tqSourceOf(rd, &RecordsQuery{})
	if e != nil {
		return nil, met, e
	}
	ids, all, e := qpIDs(src)
	if e != nil {
		return nil, met, e
	}
	fs := src.fields()
	f := slices.IndexFunc(fs, func(x tqField) bool { return x.Name == key && (x.Type.Kind == TypedInt64 || x.Type.Kind == TypedText) })
	g := slices.IndexFunc(fs, func(x tqField) bool { return x.Name == filter && x.Type.Kind == TypedInt64 })
	if f < 0 || filter != "" && g < 0 {
		return nil, met, fmt.Errorf("field")
	}
	want := []int{f}
	var gid qpID
	if g >= 0 {
		want = append(want, g)
		gid = ids[g]
	}
	part := src.whole()
	l := &qpLeaves{s: s, tree: rd.root.tree, ids: ids, part: part.lo}
	defer s.beginRead()()
	e = l.walk(part, func(group *qpGroupAt, from, to int) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		for j := from; j < to; j++ {
			ref := group.node.kids[j]
			k := degreeKey5471{ref.sum, ids[f], gid, part.lo, part.hi, g >= 0}
			if v, ok := c.items[k]; ok {
				if g < 0 {
					mergeDegree5471(out, v.m)
					met.hit++
					continue
				}
				if !v.valid || ge && v.hi < cut || !ge && v.lo > cut {
					met.skip++
					continue
				}
				if ge && v.lo >= cut || !ge && v.hi <= cut {
					mergeDegree5471(out, v.m)
					met.hit++
					continue
				}
				met.ambiguous++
			}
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
				return fmt.Errorf("partition")
			}
			met.decodeRows += int64(z - a)
			met.decodeBytes += int64(ref.n)
			sample := &qpSample{ids: all, large: map[int][2]int64{}, b: tqBatch{keys: n.keys[a:z], rows: n.vals[a:z], cols: make([]tqCol, len(fs)), have: make([]bool, len(fs))}}
			if e = sample.decode(src, want); e != nil {
				return e
			}
			v := degreeLeaf5471{m: map[string]int64{}}
			for row := 0; row < z-a; row++ {
				include := true
				if g >= 0 {
					st := sample.b.cols[g].state[row]
					if st == TypedUnread {
						return fmt.Errorf("unread filter")
					}
					if st != TypedPresent {
						continue
					}
					x := sample.b.cols[g].get(fs[g].class, row)
					n := x.Int()
					if !v.valid || n < v.lo {
						v.lo = n
					}
					if !v.valid || n > v.hi {
						v.hi = n
					}
					v.valid = true
					include = ge && n >= cut || !ge && n <= cut
				}
				st := sample.b.cols[f].state[row]
				if st == TypedUnread {
					return fmt.Errorf("unread key")
				}
				if st != TypedPresent {
					continue
				}
				x := sample.b.cols[f].get(fs[f].class, row)
				k := string(x.B)
				if fs[f].Type.Kind == TypedInt64 {
					k = strconv.FormatInt(x.Int(), 10)
				}
				v.m[k]++
				if include {
					out[k]++
				}
			}
			c.keep(k, v)
		}
		return nil
	})
	return out, met, e
}

type event5471 struct {
	Project, Filename, Key, SHA256 string
	T, V                           int64
}

func TestNativeLeafDegree5471(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5471"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	var ev []event5471
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event5471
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
	makeRoot := func(name string, rows []event5471) *RecordsRoot {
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
			slices.SortStableFunc(h, func(a, b event5471) int {
				if a.V < b.V {
					return -1
				}
				if a.V > b.V {
					return 1
				}
				return 0
			})
			slices.SortStableFunc(c, func(a, b event5471) int {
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
	cache := &degreeCache5471{items: map[degreeKey5471]degreeLeaf5471{}, limit: 2 << 20}
	dot := func(a, b map[string]int64) (n int64) {
		for k, v := range a {
			n += v * b[k]
		}
		return
	}
	for _, l := range layouts {
		for epoch := 0; epoch < 2; epoch++ {
			if epoch == 1 {
				// Shift selected values while retaining most immutable leaves. The
				// independent native ordinary query validates this changed generation.
				for i, r := range []*RecordsRoot{l.h, l.c} {
					b := &TypedBatch{}
					for j := 0; j < 32; j++ {
						at := (j*193 + 32*i) % 6144
						x := ev[8192+(j*67+i*93)%4096]
						z, e := json.Marshal(map[string]any{"op": "put", "row": map[string]any{"id": at, "project": x.Project, "filename": x.Filename, "keytext": x.Key, "sha256": x.SHA256, "t": x.T, "v": x.V}})
						if e != nil {
							t.Fatal(e)
						}
						b.Raw = append(b.Raw, z)
					}
					if _, e = s.TypedCommit(r.ID, b); e != nil {
						t.Fatal(e)
					}
					next, e := s.RecordsRootAt(r.ID, 0)
					if e != nil {
						t.Fatal(e)
					}
					if i == 0 {
						l.h = next
					} else {
						l.c = next
					}
				}
			}
			for _, q := range qs {
				for _, pair := range []struct {
					name, key, filter string
					other             *RecordsRoot
					cut               int64
					ge                bool
					truth             int64
				}{{"ph", "project", "v", l.h, q.low, true, q.hp}, {"pc", "v", "t", l.c, q.high, false, q.cp}} {
					start := time.Now()
					a, am, e := degree5471(ctx, s, p, pair.key, "", 0, true, cache)
					if e != nil {
						t.Fatal(e)
					}
					b, bm, e := degree5471(ctx, s, pair.other, pair.key, pair.filter, pair.cut, pair.ge, cache)
					if e != nil {
						t.Fatal(e)
					}
					got := dot(a, b)
					elapsed := time.Since(start)
					if epoch == 0 && got != pair.truth {
						t.Fatal("independent original oracle", pair.name, got, pair.truth)
					}
					rel := " <= "
					if pair.ge {
						rel = " >= "
					}
					sql := "select count(*) from p join h on p." + pair.key + "=h." + pair.key + " where h." + pair.filter + rel + "$1"
					var raw []byte
					start = time.Now()
					end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: sql, Params: []json.RawMessage{json.RawMessage(fmt.Sprint(pair.cut))}, From: map[string]SQLFrom{"p": {Records: p.ID, Generation: p.Gen, Commitment: fmt.Sprintf("%x", p.Commitment())}, "h": {Records: pair.other.ID, Generation: pair.other.Gen, Commitment: fmt.Sprintf("%x", pair.other.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error { raw = bytes.Clone(b); return nil })
					ordinary := time.Since(start)
					if e != nil || end.Rows != 1 || string(raw) != fmt.Sprintf("[%d]", got) {
						t.Fatal("native exact join degree", l.name, epoch, q.name, pair.name, got, string(raw), e)
					}
					t.Logf("layout%s epoch%d cohort%s pair%s rows%d left%+v right%+v cached%d charge%d referenceNs%d stockNs%d", l.name, epoch, q.name, pair.name, got, am, bm, len(cache.items), cache.used, elapsed.Nanoseconds(), ordinary.Nanoseconds())
				}
			}
		}
	}
}
