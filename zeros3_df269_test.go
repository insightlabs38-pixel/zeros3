package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"math/rand/v2"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// ---- a model of its own: documents as trees, paths as tokens, numbers as fractions, contexts listed one by one ----

type df269Void struct{}    // no context
type df269Missing struct{} // missing in a context

// df269Names reads a path: "*" and "@N" are steps of arrays, "=name" a member.
func df269Names(p string) (out []string) {
	if p == "" {
		return nil
	}
	for _, t := range strings.Split(p[1:], "/") {
		switch {
		case t == "~*":
			out = append(out, "*")
		case strings.HasPrefix(t, "~@"):
			out = append(out, t[1:])
		default:
			out = append(out, "="+strings.NewReplacer("~1", "/", "~0", "~").Replace(t))
		}
	}
	return out
}

func df269Contexts(x any, p []string) []any {
	if len(p) == 0 {
		return []any{x}
	}
	none := func() []any {
		if slices.Contains(p, "*") {
			return nil
		}
		return []any{df269Missing{}}
	}
	l, isList := x.([]any)
	m, isMap := x.(map[string]any)
	switch {
	case p[0] == "*" && isList:
		var out []any
		for _, y := range l {
			out = append(out, df269Contexts(y, p[1:])...)
		}
		return out
	case p[0][0] == '@' && isList:
		if n, _ := strconv.Atoi(p[0][1:]); n < len(l) {
			return df269Contexts(l[n], p[1:])
		}
	case p[0][0] == '=' && isMap:
		if y, ok := m[p[0][1:]]; ok {
			return df269Contexts(y, p[1:])
		}
	}
	return none()
}

func df269Rank(x any) int {
	switch v := x.(type) {
	case df269Missing:
		return 0
	case nil:
		return 1
	case df269Void:
		return 2
	case string:
		return 3
	case map[string]any:
		return 4 + b2i(len(v) == 0)
	case []any:
		return 6 + b2i(len(v) == 0)
	case *big.Rat:
		return 8
	case bool:
		return 9 + b2i(v)
	}
	panic(fmt.Sprintf("%T", x))
}

func df269Cmp(a, b any) int {
	if c := df269Rank(a) - df269Rank(b); c != 0 {
		return c
	}
	switch v := a.(type) {
	case string:
		return strings.Compare(v, b.(string))
	case *big.Rat:
		return v.Cmp(b.(*big.Rat))
	}
	return 0
}

// df269Tree reads JSON with exact numbers; of members with one name the last counts.
func df269Tree(raw []byte) any {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var x any
	if err := d.Decode(&x); err != nil {
		panic(err)
	}
	var fix func(x any) any
	fix = func(x any) any {
		switch v := x.(type) {
		case json.Number:
			r, ok := new(big.Rat).SetString(string(v))
			if !ok {
				panic(v)
			}
			return r
		case []any:
			for i := range v {
				v[i] = fix(v[i])
			}
		case map[string]any:
			for k := range v {
				v[k] = fix(v[k])
			}
		}
		return x
	}
	return fix(x)
}

func df269Holds(w *PathWhere, x any) bool {
	switch {
	case w.And != nil:
		return !slices.ContainsFunc(w.And, func(k PathWhere) bool { return !df269Holds(&k, x) })
	case w.Or != nil:
		return slices.ContainsFunc(w.Or, func(k PathWhere) bool { return df269Holds(&k, x) })
	case w.Not != nil:
		return !df269Holds(w.Not, x)
	case w.Some != nil, w.Every != nil:
		n, all := 0, 0
		p := w.Some
		if p == nil {
			p = w.Every
		}
		for _, y := range df269Contexts(x, df269Names(*p)) {
			if _, gone := y.(df269Missing); !gone {
				all++
				n += b2i(df269Holds(w.Where, y))
			}
		}
		return w.Some != nil && n > 0 || w.Every != nil && n == all
	}
	return slices.ContainsFunc(df269Contexts(x, df269Names(*w.Path)), func(y any) bool {
		same := func(raw json.RawMessage) (int, bool) { // as values of one type compare
			z := df269Tree(raw)
			kind := func(r int) int { return map[int]int{5: 4, 7: 6, 10: 9}[r] + r*b2i(r != 5 && r != 7 && r != 10) }
			return df269Cmp(y, z), kind(df269Rank(y)) == kind(df269Rank(z))
		}
		ok := true
		if w.Eq != nil {
			c, k := same(w.Eq)
			ok = ok && k && c == 0
		}
		if w.In != nil {
			ok = ok && slices.ContainsFunc(w.In, func(r json.RawMessage) bool { c, k := same(r); return k && c == 0 })
		}
		for i, raw := range []json.RawMessage{w.GT, w.GE, w.LT, w.LE} {
			if raw != nil {
				c, k := same(raw)
				ok = ok && k && []bool{c > 0, c >= 0, c < 0, c <= 0}[i]
			}
		}
		if w.Prefix != nil {
			s, is := y.(string)
			ok = ok && is && strings.HasPrefix(s, *w.Prefix)
		}
		if w.Is != "" {
			ok = ok && slices.Contains(map[string][]int{"missing": {0}, "null": {1}, "text": {3}, "object": {4, 5}, "empty object": {5}, "array": {6, 7}, "empty array": {7}, "number": {8}, "boolean": {9, 10},
				"exists": {1, 3, 4, 5, 6, 7, 8, 9, 10}}[w.Is], df269Rank(y))
		}
		return ok
	})
}

// df269Model holds the documents of one generation as they were written.
type df269Model map[string]string

func (m df269Model) answer(q *PathQuery) []string {
	type row struct {
		key string
		by  any
	}
	var rows []row
	for k, raw := range m {
		x := df269Tree([]byte(raw))
		if q.Where != nil && !df269Holds(q.Where, x) {
			continue
		}
		r := row{k, df269Void{}}
		if q.Order != nil {
			for i, y := range df269Contexts(x, df269Names(q.Order.Path)) {
				if i == 0 || (df269Cmp(y, r.by) < 0) != q.Order.Reverse && df269Cmp(y, r.by) != 0 {
					r.by = y
				}
			}
		}
		rows = append(rows, r)
	}
	slices.SortFunc(rows, func(a, b row) int {
		c := df269Cmp(a.by, b.by)
		if c == 0 {
			c = strings.Compare(a.key, b.key)
		}
		if q.Order != nil && q.Order.Reverse {
			c = -c
		}
		return c
	})
	out := []string{}
	for _, r := range rows {
		out = append(out, r.key)
	}
	return out
}

// ---- documents and questions, made up ----

var df269Long = strings.Repeat("long ", 39) + "text " // 200 bytes

var df269Numbers = []string{"0", "-0", "0.0e9", "1", "1.0", "10e-1", "0.1e1", "-1", "2", "5", "5.5", "55e-1", "10", "100", "1e2", "-100", "99.99", "0.01", "1e-7", "1E+30", "1e300", "-1e300", "1e-300", "12345678901234567890", "12345678901234567891",
	"0." + strings.Repeat("3", 210), "0." + strings.Repeat("3", 209) + "4", "-0." + strings.Repeat("3", 210), "0." + strings.Repeat("3", 200), strings.Repeat("9", 250), "7", "7.000"}

var df269Texts = []string{"", "a", "ab", "a\x00", "a\x00b", "a\xc3\xa9", "b", "0", "1", "null", "\x00", "zz", df269Long, df269Long + "a", df269Long + "b", df269Long + "ba", df269Long[:199], df269Long + "\x00", strings.Repeat("\x00", 201), strings.Repeat("\x00", 200), strings.Repeat("\x00", 202)}

func df269Scalar(r *rand.Rand) string {
	switch r.IntN(9) {
	case 0:
		return "null"
	case 1:
		return []string{"true", "false"}[r.IntN(2)]
	case 2, 3, 4:
		return df269Numbers[r.IntN(len(df269Numbers))]
	}
	b, _ := json.Marshal(df269Texts[r.IntN(len(df269Texts))])
	if r.IntN(4) == 0 { // the same text written otherwise
		return strings.Replace(string(b), "a", `\u0061`, 1)
	}
	return string(b)
}

func df269Small(r *rand.Rand) string { // few values, so that conditions meet
	return []string{"1", "2", "3", `"a"`, `"b"`, "1.0", "null"}[r.IntN(7)]
}

func df269Doc(r *rand.Rand) string {
	space := func() string { return []string{"", "", "", " ", "\n\t"}[r.IntN(5)] }
	object := func(l ...string) string { // name, value, ..; an empty value: not there
		var b []string
		for i := 0; i < len(l); i += 2 {
			if l[i+1] != "" {
				n, _ := json.Marshal(l[i])
				if r.IntN(20) == 0 { // a member that does not count
					b = append(b, string(n)+":"+df269Scalar(r))
				}
				b = append(b, space()+string(n)+space()+":"+space()+l[i+1]+space())
			}
		}
		return "{" + strings.Join(b, ",") + "}"
	}
	list := func(most int, f func() string) string {
		switch r.IntN(12) {
		case 0:
			return ""
		case 1:
			return "[]"
		case 2:
			return df269Scalar(r)
		}
		var b []string
		for range r.IntN(most + 1) {
			b = append(b, space()+f())
		}
		return "[" + strings.Join(b, ",") + "]"
	}
	maybe := func(s string) string {
		if r.IntN(5) == 0 {
			return ""
		}
		return s
	}
	small := func() string { return df269Small(r) }
	if r.IntN(60) == 0 {
		return []string{"{}", "[]", "5", `"a"`, "null", `[{"sku":1}]`}[r.IntN(6)]
	}
	return object("a", maybe(df269Scalar(r)), "b", maybe(small()), "items", list(4, func() string {
		if r.IntN(15) == 0 {
			return df269Scalar(r)
		}
		return object("sku", maybe(small()), "qty", maybe(small()), "tags", list(3, small), "lines", list(3, func() string { return object("n", maybe(small()), "v", maybe(df269Scalar(r))) }))
	}), "m", maybe(object("x.y", maybe(small()), "~*", maybe(small()), "p/q", maybe(small()), "0", maybe(small()), "", maybe(small()))), "tags", list(4, small))
}

var df269Paths = []string{"", "/a", "/b", "/items", "/items/~*", "/items/~*/sku", "/items/~*/qty", "/items/~*/tags", "/items/~*/tags/~*", "/items/~*/lines/~*/n", "/items/~*/lines/~*/v", "/items/~@1/sku", "/items/~*/tags/~@0",
	"/m", "/m/x.y", "/m/~0*", "/m/p~1q", "/m/0", "/m/", "/tags/~*", "/tags", "/nothing/x", "/a/~*", "/items/0/sku"}

func df269Leaf(r *rand.Rand, path string) PathWhere {
	w := PathWhere{Path: &path}
	val := func() json.RawMessage {
		for {
			if v := []string{df269Scalar(r), df269Small(r), df269Small(r)}[r.IntN(3)]; v != "null" {
				return json.RawMessage(v)
			}
		}
	}
	switch r.IntN(12) {
	case 0, 1, 2, 3:
		w.Eq = json.RawMessage(df269Small(r))
	case 4:
		w.Eq = json.RawMessage(df269Scalar(r))
	case 5:
		for range 1 + r.IntN(3) {
			w.In = append(w.In, json.RawMessage(df269Small(r)))
		}
	case 6:
		w.GE, w.LT = val(), val()
	case 7:
		w.GT = val()
	case 8:
		w.LE = val()
		if r.IntN(3) == 0 {
			w.Is = "number"
		}
	case 9:
		s := df269Texts[r.IntN(len(df269Texts))]
		w.Prefix = &s
	default:
		w.Is = []string{"null", "missing", "exists", "boolean", "number", "text", "object", "array", "empty object", "empty array"}[r.IntN(10)]
	}
	return w
}

func df269Where(r *rand.Rand, deep int) PathWhere {
	paths := df269Paths
	n := r.IntN(12)
	if deep > 2 {
		n = 11
	}
	sub := func() (l []PathWhere) {
		for range 1 + r.IntN(3) {
			l = append(l, df269Where(r, deep+1))
		}
		return l
	}
	switch n {
	case 0, 1, 2:
		return PathWhere{And: sub()}
	case 3:
		return PathWhere{Or: sub()}
	case 4:
		if r.IntN(2) == 0 {
			k := df269Where(r, deep+1)
			return PathWhere{Not: &k}
		}
	case 5, 6, 7, 8: // of one element
		at := []string{"/items/~*", "/items/~*", "/items/~*/lines/~*", "/items/~*/tags/~*", "/m", "", "/tags/~*", "/items/~@0", "/items/~*/lines"}[r.IntN(9)]
		rel := map[string][]string{"/items/~*": {"/sku", "/qty", "/sku", "/qty", "/tags/~*", "/lines/~*/n", ""}, "/items/~*/lines/~*": {"/n", "/v"}, "/items/~*/tags/~*": {""}, "/m": {"/0", "/x.y", "/p~1q"}, "": paths, "/tags/~*": {""},
			"/items/~@0": {"/sku", "/qty"}, "/items/~*/lines": {"/~*/n", "/~*/v", ""}}[at]
		var l []PathWhere
		for range 1 + r.IntN(2) {
			l = append(l, df269Leaf(r, rel[r.IntN(len(rel))]))
		}
		if at == "/items/~*" && r.IntN(4) == 0 {
			in := "/lines/~*"
			l = append(l, PathWhere{Some: &in, Where: &PathWhere{And: []PathWhere{df269Leaf(r, "/n"), df269Leaf(r, "/v")}}})
		}
		w := &PathWhere{And: l}
		if r.IntN(5) == 0 {
			w = &PathWhere{Or: l}
		}
		if r.IntN(6) == 0 {
			return PathWhere{Every: &at, Where: w}
		}
		return PathWhere{Some: &at, Where: w}
	}
	return df269Leaf(r, paths[r.IntN(len(paths))])
}

func df269Defs(src string) []IndexDef {
	f := func(l ...string) (out []IndexField) {
		for _, p := range l {
			out = append(out, IndexField{Path: p})
		}
		return out
	}
	return []IndexDef{
		{Source: src, Kind: PathTuples, Fields: f("/items/~*/sku", "/items/~*/qty")},
		{Source: src, Kind: PathTuples, Fields: f("/b", "/items/~*/sku", "/items/~*/lines/~*/n", "/items/~*/lines/~*/v")},
		{Source: src, Kind: PathTuples, Fields: f("/items/~*/tags/~*"), Places: "none"},
		{Source: src, Kind: PathTuples, Fields: f("/a")},
		{Source: src, Kind: PathTuples, Fields: f("/items/~*/lines/~*/v")},
		{Source: src, Kind: PathTuples, Fields: f("/items/~*/qty", "/items/~*/sku"), Places: "none"},
		{Source: src, Kind: PathTuples, Fields: f("/items/~@1/sku", "/b")},
		{Source: src, Kind: PathBelow, Fields: f("")},
		{Source: src, Kind: PathBelow, Fields: f("/items/~*"), Exclude: []string{"/items/~*/tags"}},
		{Source: src, Kind: PathBelow, Fields: f("/m"), Places: "none"},
		{Source: src, Kind: PathBelow, Fields: f("/items"), Places: "none"},
	}
}

// df269Set moves bounds for a test.
func df269Set(t testing.TB, steps int) {
	a, b := idxStepRows, pathJoin
	idxStepRows = steps
	t.Cleanup(func() { idxStepRows, pathJoin = a, b })
}

func df269Find(t testing.TB, s *Store, id string, gen uint64, q PathQuery) (keys []string, docs map[string]string, ans *PathAnswer) {
	t.Helper()
	keys, docs = []string{}, map[string]string{}
	ans, err := s.PathFind(t.Context(), id, gen, q, func(r Record) error {
		keys, docs[r.Key] = append(keys, r.Key), string(r.Value)
		return nil
	})
	if err != nil {
		b, _ := json.Marshal(q)
		t.Fatalf("%s: %v", b, err)
	}
	return keys, docs, ans
}

var df269Plans = map[string]int{} // of pages

// df269Ask compares an answer with the model's: all at once, counted, and by pages.
func df269Ask(t testing.TB, s *Store, id string, gen uint64, m df269Model, q PathQuery, r *rand.Rand) *PathAnswer {
	t.Helper()
	want := m.answer(&q)
	got, docs, ans := df269Find(t, s, id, gen, q)
	if !slices.Equal(got, want) {
		b, _ := json.Marshal(q)
		a, _ := json.Marshal(ans)
		for _, k := range slices.Concat(got, want) {
			if slices.Contains(got, k) != slices.Contains(want, k) {
				t.Errorf("%q: %.600s", k, m[k])
				break
			}
		}
		t.Fatalf("generation %d: %s\n got %.300q\nwant %.300q\n%s", gen, b, got, want, a)
	}
	if q.Values {
		for k, v := range docs {
			if v != m[k] {
				t.Fatalf("%q: %q, not %q", k, v, m[k])
			}
		}
	}
	if q.Order == nil {
		c := q
		c.Count, c.Values = true, false
		if _, _, a := df269Find(t, s, id, gen, c); *a.Count != int64(len(want)) || a.Rows != 0 {
			t.Fatalf("counted %d of %d: %+v", *a.Count, len(want), a)
		}
	}
	p := q
	p.Limit = 1 + r.IntN(7)
	for at := 0; ; {
		l, _, a := df269Find(t, s, id, gen, p)
		if n := min(p.Limit, len(want)-at); len(l) != n || !slices.Equal(l, want[at:at+n]) {
			b, _ := json.Marshal(p)
			t.Fatalf("a page from %d on: %s\n got %q\nwant %q", at, b, l, want[at:min(at+p.Limit, len(want))])
		}
		at += len(l)
		df269Plans[a.Plan]++
		if (a.Next == "") != (at == len(want)) {
			t.Fatalf("after %d of %d the token is %q", at, len(want), a.Next)
		}
		if p.After = a.Next; a.Next == "" {
			return ans
		}
		if at > 12 { // enough pages
			return ans
		}
	}
}

// Every question has the answer of the model, by scan, by each index, by all of them, and as the plan chooses; over generations that change elements, with indexes that follow in steps smaller than a document.
func TestDF269Model(t *testing.T) {
	seeds := uint64(4)
	if n, err := strconv.Atoi(os.Getenv("ZEROS3_DF269_SEEDS")); err == nil {
		seeds = uint64(n)
	}
	plans, proved, refuted := df269Plans, 0, int64(0)
	for seed := range seeds {
		r := rand.New(rand.NewPCG(269, seed))
		df269Set(t, []int{5, 40, 1 << 12, 1 << 16}[seed%4])
		dir := t.TempDir()
		s := df245Must(OpenStore(dir))(t)
		src := df245Must(s.RecordsCreate(""))(t).ID
		m := df269Model{}
		models := map[uint64]df269Model{}
		commit := func(n int) {
			b := &RecordBatch{}
			for _, i := range r.Perm(120)[:n] {
				k := fmt.Sprintf("d%03d", i)
				if i%10 == 0 { // keys that need care
					k = "d\x00\xff" + string(rune(i)) + "\x00"
				}
				if _, had := m[k]; had && r.IntN(4) == 0 {
					delete(m, k)
					b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: k})
					continue
				}
				m[k] = df269Doc(r)
				b.Ops = append(b.Ops, df246Put(k, m[k]))
			}
			models[df245Must(s.RecordsCommit(src, b))(t).Root.Gen] = maps.Clone(m)
		}
		commit(100)
		var ids []string
		for _, d := range df269Defs(src) {
			ids = append(ids, df245Must(s.IndexCreate(d, IndexRefreshOptions{}))(t).ID)
		}
		check := func(gen uint64, n int) {
			for range n {
				w := df269Where(r, 0)
				q := PathQuery{Where: &w, Values: r.IntN(3) == 0}
				if r.IntN(12) == 0 {
					q.Where = nil
				}
				if r.IntN(3) == 0 {
					q.Order = &PathOrder{df269Paths[r.IntN(len(df269Paths))], r.IntN(2) == 0}
				}
				q.Plan = "scan"
				df269Ask(t, s, src, gen, models[gen], q, r)
				q.Plan = ""
				for _, all := range []bool{false, true} {
					q.All = all
					pathJoin = []int64{0, 16, 1 << 30}[r.IntN(3)]
					pathScanShare = []float64{0.5, 2}[r.IntN(2)]
					a := df269Ask(t, s, src, gen, models[gen], q, r)
					proved += b2i(a.Proved)
					refuted += a.Refuted
				}
				q.Indexes = []string{ids[r.IntN(len(ids))]}
				df269Ask(t, s, src, gen, models[gen], q, r)
			}
		}
		t.Cleanup(func() { pathScanShare = 0.5 })
		check(slices.Max(slices.Collect(maps.Keys(models))), 40)
		for range 4 {
			commit(1 + r.IntN(25))
			for _, id := range ids {
				df245Must(s.IndexRefresh(id, IndexRefreshOptions{}))(t)
				df245Must(s.IndexVerify(t.Context(), id, 0))(t)
			}
			check(slices.Max(slices.Collect(maps.Keys(models))), 12)
		}
		mustOK(t, s.Close())
		s = df245Must(OpenStore(dir))(t)
		for gen := range models { // older ones, by the generations of the indexes that are of them
			check(gen, 5)
		}
		for i, d := range df269Defs(src) { // an index is the same whether it followed or was made now, but for its runs
			a, b := df245Must(s.IndexOpen(ids[i], 0))(t), df245Must(s.IndexCreate(d, IndexRefreshOptions{}))(t)
			c := df245Must(s.IndexOpen(b.ID, 0))(t)
			x, y := a.merge(nil, "", "", false), c.merge(nil, "", "", false)
			for n := 0; ; n++ {
				e, ok := x.live()
				f, also := y.live()
				if ok != also || e.key != f.key {
					t.Fatalf("index %d, posting %d: %x and %x", i, n, e.key, f.key)
				}
				if !ok {
					break
				}
			}
			a.Close()
			c.Close()
		}
		mustOK(t, s.Close())
	}
	if plans["index"] < 100 || plans["order"] < 10 || plans["scan"] < 10 || proved < 50 || refuted < 50 {
		t.Fatalf("plans %v, proved %d, refuted %d: too few of something", plans, proved, refuted)
	}
}

// What belongs to one element stays together, written out by hand.
func TestDF269Elements(t *testing.T) {
	s := newTestStore(t)
	src := df245Must(s.RecordsCreate(""))(t).ID
	docs := []string{
		`{"items":[{"sku":"a","qty":1},{"sku":"b","qty":9}],"s":"open"}`, // 0: a and 9, but of different elements
		`{"items":[{"sku":"a","qty":9}],"s":"open"}`,                     // 1: of one
		`{"items":[],"s":"open"}`,                                        // 2
		`{"s":"open"}`,                                                   // 3
		`{"items":null}`,                                                 // 4
		`{"items":[{"sku":"a"}],"s":null}`,                               // 5: qty is missing
		`{"items":[{"sku":"a","qty":null}]}`,                             // 6: and here null
		`{"items":{"sku":"a","qty":9}}`,                                  // 7: no array
		`{"items":[{"sku":"a","qty":"9"}]}`,                              // 8: a text
		`{"items":[{"sku":"a","qty":1,"qty":9}]}`,                        // 9: the last counts
		`{"items.sku":"a","items":[{"sku/x":"a","~*":9}]}`,               // 10: names with what paths are written with
		`{"items":[[{"sku":"a","qty":9}]]}`,                              // 11: an array in an array
		`{"items":[{"sku":"a","qty":9},{"sku":"a","qty":9}]}`,            // 12: twice, and once in the answer
		`{"items":[{"o":[{"x":1},{"y":2}]},{"o":[{"x":1,"y":2}]}]}`,      // 13
		`{"items":[{"o":[{"x":1}]},{"o":[{"y":2}]}]}`,                    // 14
	}
	b := &RecordBatch{}
	for i, d := range docs {
		b.Ops = append(b.Ops, df246Put(fmt.Sprintf("%02d", i), d))
	}
	df245Must(s.RecordsCommit(src, b))(t)
	f := func(l ...string) (out []IndexField) {
		for _, p := range l {
			out = append(out, IndexField{Path: p})
		}
		return out
	}
	tuple := df245Must(s.IndexCreate(IndexDef{Source: src, Kind: PathTuples, Fields: f("/items/~*/sku", "/items/~*/qty")}, IndexRefreshOptions{}))(t).ID
	skus := df245Must(s.IndexCreate(IndexDef{Source: src, Kind: PathTuples, Fields: f("/items/~*/sku")}, IndexRefreshOptions{}))(t).ID
	qtys := df245Must(s.IndexCreate(IndexDef{Source: src, Kind: PathTuples, Fields: f("/items/~*/qty")}, IndexRefreshOptions{}))(t).ID
	below := df245Must(s.IndexCreate(IndexDef{Source: src, Kind: PathBelow, Fields: f("")}, IndexRefreshOptions{}))(t).ID
	flat := df245Must(s.IndexCreate(IndexDef{Source: src, Kind: PathBelow, Places: "none", Fields: f("")}, IndexRefreshOptions{}))(t).ID
	ways := map[string][]string{"tuple": {tuple}, "two": {skus, qtys}, "below": {below}, "without places": {flat}, "all": nil, "scan": {}}
	for _, x := range []struct {
		where  string
		want   string
		proved string // the ways that need no document
	}{
		{`{"some":"/items/~*","where":{"and":[{"path":"/sku","eq":"a"},{"path":"/qty","eq":9}]}}`, "1 9 12", "tuple two below all"},
		{`{"and":[{"path":"/items/~*/sku","eq":"a"},{"path":"/items/~*/qty","eq":9}]}`, "0 1 9 12", "two below without places all"},
		{`{"some":"/items/~*","where":{"and":[{"path":"/sku","eq":"a"},{"path":"/qty","gt":5}]}}`, "1 9 12", "tuple two below all"},
		{`{"some":"/items/~*","where":{"and":[{"path":"/sku","eq":"a"},{"path":"/qty","is":"missing"}]}}`, "5", "tuple two all"},
		{`{"some":"/items/~*","where":{"and":[{"path":"/sku","eq":"a"},{"path":"/qty","eq":null}]}}`, "6", "tuple two below all"},
		{`{"some":"/items/~*","where":{"and":[{"path":"/sku","eq":"a"},{"not":{"path":"/qty","is":"exists"}}]}}`, "5", ""},
		{`{"path":"/items/~*/sku","is":"missing"}`, "10 11 13 14", "tuple two all"},
		{`{"path":"/items","is":"missing"}`, "3", ""},
		{`{"path":"/items","is":"empty array"}`, "2", "below without places all"},
		{`{"path":"/items","eq":null}`, "4", "below without places all"},
		{`{"every":"/items/~*","where":{"path":"/sku","eq":"a"}}`, "1 2 3 4 5 6 7 8 9 12", ""},
		{`{"path":"/items/sku","eq":"a"}`, "7", "below without places all"},
		{`{"path":"/items.sku","eq":"a"}`, "10", "below without places all"},
		{`{"path":"/items/~*/sku~1x","eq":"a"}`, "10", "below without places all"},
		{`{"path":"/items/~*/~0*","eq":9}`, "10", "below without places all"},
		{`{"path":"/items/~*/~*/sku","eq":"a"}`, "11", "below without places all"},
		{`{"path":"/items/~*/qty","eq":"9"}`, "8", "two below without places all"},
		{`{"some":"/items/~*/o/~*","where":{"and":[{"path":"/x","eq":1},{"path":"/y","eq":2}]}}`, "13", "below all"},
		{`{"some":"/items/~*","where":{"and":[{"path":"/o/~*/x","eq":1},{"path":"/o/~*/y","eq":2}]}}`, "13", "below all"},
		{`{"and":[{"path":"/items/~*/o/~*/x","eq":1},{"path":"/items/~*/o/~*/y","eq":2}]}`, "13 14", "below without places all"},
		{`{"path":"/items/~@1/sku","eq":"b"}`, "0", ""},
		{`{"path":"/items/1/sku","eq":"b"}`, "", "below without places all"},
	} {
		var w PathWhere
		mustOK(t, volJSON([]byte(x.where), &w))
		for way, ids := range ways {
			q := PathQuery{Where: &w, Indexes: ids, All: true, Plan: map[bool]string{true: "scan"}[way == "scan"]}
			keys, _, ans := df269Find(t, s, src, 0, q)
			for i := range keys {
				keys[i] = strconv.Itoa(df245Must(strconv.Atoi(keys[i]))(t))
			}
			if got := strings.Join(keys, " "); got != x.want {
				t.Errorf("%s, %s: %q, not %q", way, x.where, got, x.want)
			}
			if got := strings.Contains(" "+x.proved+" ", " "+way+" "); got != ans.Proved || ans.Proved && ans.Read != 0 {
				t.Errorf("%s, %s: proved %v: %+v", way, x.where, ans.Proved, ans)
			}
		}
	}
}

// Codes order as the values do and give back none of their differences; cut ones keep the order but among those with one beginning.
func TestDF269Codes(t *testing.T) {
	r := rand.New(rand.NewPCG(269, 2))
	var all []string
	for _, s := range df269Texts {
		b, _ := json.Marshal(s)
		all = append(all, string(b))
	}
	all = append(append(all, df269Numbers...), "null", "true", "false", "{}", "[]", `{"a":1}`, "[0]")
	for range 300 {
		all = append(all, fmt.Sprintf("%d.%de%d", r.IntN(1000)-500, r.IntN(1000), r.IntN(500)-250), strconv.FormatInt(r.Int64()-r.Int64(), 10))
	}
	code := func(s string) IndexValue { return df245Must(pathCode(df245Must(pathOpenJSON([]byte(s)))(t)))(t) }
	for _, a := range all {
		va := code(a)
		ca := pathCut(va)
		if n, _ := pathElem(string(va) + "\x01"); n != len(va) {
			t.Fatalf("%.80s: %x has the length %d", a, va, n)
		}
		if n, cut := pathElem(string(ca) + "\x01"); n != len(ca) || cut != (ca != va) || len(ca) > 2*pathKeep+20 {
			t.Fatalf("%.80s: %x has the length %d", a, ca, n)
		}
		for _, b := range all {
			vb := code(b)
			cb := pathCut(vb)
			want := df269Cmp(df269Tree([]byte(a)), df269Tree([]byte(b)))
			if c := strings.Compare(string(va), string(vb)); (c < 0) != (want < 0) || (c == 0) != (want == 0) {
				t.Fatalf("%.80s, %.80s: %x, %x", a, b, va, vb)
			}
			if (ca == cb) != (want == 0) {
				t.Fatalf("%.80s, %.80s are %x, %x in an index", a, b, ca, cb)
			}
			_, x := pathElem(string(ca))
			_, y := pathElem(string(cb))
			if x && y && ca[:len(ca)-pathHash] == cb[:len(cb)-pathHash] {
				continue
			}
			if c := strings.Compare(string(ca), string(cb)); (c < 0) != (want < 0) {
				t.Fatalf("%.80s, %.80s: %x, %x in an index", a, b, ca, cb)
			}
		}
	}
	for _, p := range append(slices.Clone(df269Paths), "/~01", "/~0~1", "/é") {
		if got := PathString(df245Must(ParsePath(p))(t)); got != p {
			t.Errorf("%q is written %q", p, got)
		}
	}
	for _, p := range []string{"a", "/~", "/~2", "/~**", "/a~*", "/~@", "/~@01", "/~@-1", "/~@x", "/\xff", "/" + strings.Repeat("a/", 70), "/" + strings.Repeat("a", 1100)} {
		if x, err := ParsePath(p); !errors.Is(err, errIndex) {
			t.Errorf("%.40q is the path %v: %v", p, x, err)
		}
	}
	if _, err := PathNumberOf("1e123456789012345678"); err == nil {
		t.Error("an exponent of 18 digits")
	}
	if df245Must(PathNumberOf("0e123456789012345678"))(t) != df245Must(PathNumberOf("0"))(t) {
		t.Error("nought is not nought")
	}
}

// An index that is behind, gone or of other records is never asked in silence.
func TestDF269Stale(t *testing.T) {
	s := newTestStore(t)
	src := df245Must(s.RecordsCreate(""))(t).ID
	put := func(k, v string) uint64 { return df245Must(s.RecordsCommit(src, &RecordBatch{Ops: []RecordOp{df246Put(k, v)}}))(t).Root.Gen }
	put("1", `{"t":["x"]}`)
	first := put("2", `{"t":["y"]}`)
	id := df245Must(s.IndexCreate(IndexDef{Source: src, Kind: PathTuples, Fields: []IndexField{{Path: "/t/~*"}}}, IndexRefreshOptions{}))(t).ID
	p := "/t/~*"
	q := PathQuery{Where: &PathWhere{Path: &p, Eq: json.RawMessage(`"x"`)}}
	ask := func(what string, gen uint64, q PathQuery, want string, plan string, stale int) {
		t.Helper()
		keys, _, ans := df269Find(t, s, src, gen, q)
		if strings.Join(keys, " ") != want || ans.Plan != plan || len(ans.Stale) != stale {
			t.Errorf("%s: %q %+v", what, keys, ans)
		}
	}
	ask("now", 0, q, "1", "index", 0)
	second := put("3", `{"t":["x"]}`)
	ask("behind", 0, q, "1 3", "scan", 1)
	ask("the generation that it is of", first, q, "1", "index", 0)
	named := q
	named.Indexes = []string{id}
	refused := func(what string, q PathQuery, want error) {
		t.Helper()
		if _, err := s.PathFind(t.Context(), src, 0, q, func(Record) error { return nil }); !errors.Is(err, want) {
			t.Errorf("%s: %v", what, err)
		}
	}
	refused("named and behind", named, errIndexStale)
	only := q
	only.Plan = "index"
	refused("asked for by plan and behind", only, errIndexStale)
	named.Fallback = true
	ask("named, behind, a scan allowed", 0, named, "1 3", "scan", 1)
	df245Must(s.IndexRefresh(id, IndexRefreshOptions{}))(t)
	ask("refreshed", 0, q, "1 3", "index", 0)
	ask("and the old one", first, q, "1", "index", 0)
	// The same records elsewhere are answered for; changed ones are not.
	fork := df245Must(s.RecordsFork(src, 0, ""))(t).ID
	named.Fallback = false
	keys, _, ans := df269Find(t, s, fork, 0, named)
	if len(keys) != 2 || ans.Plan != "index" {
		t.Errorf("a fork: %q %+v", keys, ans)
	}
	// A page goes on with its own generation only.
	q.Limit = 1
	_, _, ans = df269Find(t, s, src, second, q)
	put("0", `{"t":["x"]}`)
	q.After = ans.Next
	ask("the page after, of its generation", second, q, "3", "index", 0)
	refused("the page after, of another", q, errIndexToken)
	q.Order = &PathOrder{Path: "/t/~*"}
	refused("the page after, in another order", q, errIndexToken)
	// An index whose note is not its own is none; other readers of indexes do not take it for theirs.
	if _, err := s.IndexSelect(t.Context(), id, 0, IndexQuery{}, func(IndexEntry) error { return nil }); !errors.Is(err, errIndex) {
		t.Error(err)
	}
	if l := df245Must(s.indexesOf(src))(t); len(l) != 0 {
		t.Errorf("queries of section 16zz9 know %q", l)
	}
	if l := df245Must(s.Indexes(src))(t); len(l) != 1 || l[0].Def.Kind != PathTuples {
		t.Errorf("listed: %+v", l)
	}
	if _, err := s.RecordsCommit(id, &RecordBatch{Ops: []RecordOp{df246Put("x", "y")}}); !errors.Is(err, errIndexRecords) {
		t.Error(err)
	}
	mustOK(t, s.RecordsDelete(id))
	q = PathQuery{Where: q.Where}
	ask("no index", 0, q, "0 1 3", "scan", 0)
	named.Fallback = true
	refused("one that is gone", named, errNoSuchRecords)
}

// A build goes on where it was stopped, also within a document, in another process; what is not complete answers nothing; a restore brings source and index back.
func TestDF269Resume(t *testing.T) {
	df269Set(t, 7)
	dir := t.TempDir()
	s := df245Must(OpenStore(dir))(t)
	src := df245Must(s.RecordsCreate(""))(t).ID
	wide := func(n, from int) string { // more postings than some steps
		var b []string
		for i := range n {
			b = append(b, fmt.Sprintf(`{"v":%d}`, from+i))
		}
		return `{"l":[` + strings.Join(b, ",") + `]}`
	}
	m := df269Model{"a": wide(40, 0), "b": wide(1, 5), "c": wide(23, 3), "d": `{}`, "e": wide(7, 0), "f": wide(14, 0)}
	commit := func(m df269Model) {
		b := &RecordBatch{}
		for _, k := range slices.Sorted(maps.Keys(m)) {
			b.Ops = append(b.Ops, df246Put(k, m[k]))
		}
		df245Must(s.RecordsCommit(src, b))(t)
	}
	commit(m)
	defs := []IndexDef{{Source: src, Kind: PathTuples, Fields: []IndexField{{Path: "/l/~*/v"}}}, {Source: src, Kind: PathBelow, Fields: []IndexField{{}}}}
	p := "/l/~*/v"
	ask := func(id string, want df269Model) {
		t.Helper()
		for v := range 45 {
			q := PathQuery{Where: &PathWhere{Path: &p, Eq: json.RawMessage(strconv.Itoa(v))}, Indexes: []string{id}, Plan: "index"}
			df269Ask(t, s, src, 0, want, q, rand.New(rand.NewPCG(1, 1)))
		}
	}
	var ids []string
	within := 0
	finish := func(id string, res *IndexResult, err error) {
		t.Helper()
		for errors.Is(err, errIndexPaused) {
			within += b2i(res.State.Within > 0)
			if res.State.Complete { // what is left is to fold its runs
				ask(id, m)
			} else if _, err := s.PathFind(t.Context(), src, 0, PathQuery{Where: &PathWhere{Path: &p, Is: "number"}, Indexes: []string{id}}, func(Record) error { return nil }); !errors.Is(err, errIndexStale) {
				t.Fatalf("a part answers: %v", err)
			}
			mustOK(t, s.Close())
			s = df245Must(OpenStore(dir))(t)
			res, err = s.IndexRefresh(id, IndexRefreshOptions{Steps: 1})
		}
		mustOK(t, err)
		df245Must(s.IndexVerify(t.Context(), id, 0))(t)
	}
	for _, d := range defs {
		res, err := s.IndexCreate(d, IndexRefreshOptions{Steps: 1})
		ids = append(ids, res.ID)
		finish(res.ID, res, err)
		ask(res.ID, m)
	}
	m["a"], m["c"] = wide(40, 1), wide(23, 4) // an element less before, one more after
	delete(m, "f")
	df245Must(s.RecordsCommit(src, &RecordBatch{Ops: []RecordOp{{Op: "delete", Key: "f"}}}))(t)
	commit(m)
	for _, id := range ids {
		res, err := s.IndexRefresh(id, IndexRefreshOptions{Steps: 1})
		finish(id, res, err)
		ask(id, m)
	}
	if within < 10 {
		t.Fatalf("only %d steps ended within a document", within)
	}
	// Restored elsewhere, they answer at once.
	other := newTestStore(t)
	for _, id := range append([]string{src}, ids...) {
		var file bytes.Buffer
		df245Must(s.RecordsExport(&file, id, 0, 0))(t)
		df245Must(other.RecordsImport(&file, false))(t)
	}
	mustOK(t, s.Close())
	s = other
	for _, id := range ids {
		ask(id, m)
		df245Must(s.IndexVerify(t.Context(), id, 0))(t)
	}
}

// Indexes go with their source in one decision, are checked before a batch, and refuse what they cannot read.
func TestDF269Transaction(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(269, 5))
	src := df245Must(s.RecordsCreate(""))(t).ID
	m := df269Model{}
	batch := func(n int) (l []RecordOp) {
		for _, i := range r.Perm(40)[:n] {
			k := fmt.Sprint(i)
			m[k] = df269Doc(r)
			l = append(l, df246Put(k, m[k]))
		}
		return l
	}
	df245Must(s.RecordsCommit(src, &RecordBatch{Ops: batch(30)}))(t)
	var ids []string
	for _, d := range df269Defs(src) {
		ids = append(ids, df245Must(s.IndexCreate(d, IndexRefreshOptions{}))(t).ID)
	}
	for i := range 6 {
		if i%2 == 0 {
			df245Must(s.Transact(t.Context(), TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: src, Batch: batch(5), Indexes: ids}}}))(t)
		} else if res := df245Must(s.IndexCommit(src, &RecordBatch{Ops: batch(5)}, ids))(t); len(res.Behind) > 0 {
			t.Fatal(res.Behind)
		}
		for range 10 {
			w := df269Where(r, 0)
			if a := df269Ask(t, s, src, 0, m, PathQuery{Where: &w, All: true}, r); len(a.Stale) > 0 {
				t.Fatalf("%+v", a)
			}
		}
	}
	for _, id := range ids {
		df245Must(s.IndexVerify(t.Context(), id, 0))(t)
	}
	head := df245Must(s.RecordsRootAt(src, 0))(t).Gen
	for _, bad := range []string{"", "{", `{"a":1e9999999999999999999}`, "{\"a\":\"\xff\"}", `{"a":1} 2`} {
		ops := []RecordOp{df246Put("bad", bad)}
		if _, err := s.IndexCommit(src, &RecordBatch{Ops: ops}, ids); !errors.Is(err, errIndexValue) {
			t.Errorf("%q: %v", bad, err)
		}
		if _, err := s.Transact(t.Context(), TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: src, Batch: ops, Indexes: ids}}}); !errors.Is(err, errIndexValue) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if df245Must(s.RecordsRootAt(src, 0))(t).Gen != head {
		t.Fatal("the source went on alone")
	}
	df245Must(s.RecordsCommit(src, &RecordBatch{Ops: []RecordOp{df246Put("bad", "{")}}))(t) // an ordinary batch may
	a := "/a"
	if _, err := s.PathFind(t.Context(), src, 0, PathQuery{Where: &PathWhere{Path: &a, Is: "exists"}}, func(Record) error { return nil }); !errors.Is(err, errIndexValue) {
		t.Errorf("a scan passes over what is no document: %v", err)
	}
	if _, err := s.IndexRefresh(ids[0], IndexRefreshOptions{}); !errors.Is(err, errIndexValue) {
		t.Error(err)
	}
}

// Documents in a field of a typed collection; the collection's other queries do not see the index.
func TestDF269Typed(t *testing.T) {
	s := newTestStore(t)
	schema := df244Schema(t, `{"fields":[{"name":"id","type":"int64"},{"name":"doc","type":"text","nullable":true,"optional":true},{"name":"n","type":"int64","optional":true}],"key":["id"]}`)
	id := df245Must(s.TypedCreate(schema, ""))(t).ID
	df244Put(t, s, id, `{"op":"put","row":{"id":1,"doc":"{\"t\":[{\"a\":1,\"b\":2}]}","n":5}}`, `{"op":"put","row":{"id":2,"doc":"{\"t\":[{\"a\":1},{\"b\":2}]}"}}`, `{"op":"put","row":{"id":3,"doc":null}}`, `{"op":"put","row":{"id":4}}`, `{"op":"put","row":{"id":5,"doc":"{\"t\":[]}"}}`)
	def := IndexDef{Source: id, Kind: PathTuples, Document: &IndexField{Path: "doc"}, Fields: []IndexField{{Path: "/t/~*/a"}, {Path: "/t/~*/b"}}}
	ix := df245Must(s.IndexCreate(def, IndexRefreshOptions{}))(t)
	df245Must(s.IndexVerify(t.Context(), ix.ID, 0))(t)
	ask := func(where, plan string) int64 {
		t.Helper()
		var w PathWhere
		mustOK(t, volJSON([]byte(where), &w))
		_, _, a := df269Find(t, s, id, 0, PathQuery{Document: "doc", Where: &w, Count: true, Plan: plan})
		if plan != "scan" && !a.Proved {
			t.Errorf("%s: %+v", where, a)
		}
		return *a.Count
	}
	both := `{"some":"/t/~*","where":{"and":[{"path":"/a","eq":1},{"path":"/b","eq":2}]}}`
	for _, plan := range []string{"index", "scan"} {
		if n := ask(both, plan); n != 1 {
			t.Errorf("%s: %d", plan, n)
		}
		if n := ask(`{"path":"/t/~*/a","eq":1}`, plan); n != 2 {
			t.Errorf("%s: %d", plan, n)
		}
	}
	if n := ask(`{"path":"/t","is":"missing"}`, "scan"); n != 2 {
		t.Errorf("no document: %d", n)
	}
	keys, docs, _ := df269Find(t, s, id, 0, PathQuery{Document: "doc", Where: nil, Values: true})
	if len(keys) != 5 || docs[keys[0]] != `{"t":[{"a":1,"b":2}]}` || docs[keys[2]] != "" {
		t.Errorf("%q", docs)
	}
	q := RecordsQuery{Version: 1, From: RecordsAt{ID: id}, Where: &QueryExpr{Field: "n", Op: "eq", Value: json.RawMessage("5")}}
	if rows, _ := df247Rows(t, s, q); len(rows) != 1 {
		t.Errorf("%q", rows)
	}
	q.Index = ix.ID
	if _, err := s.RecordsQuery(t.Context(), &q, func(*QueryResult, *QueryRow) (bool, error) { return false, nil }); err == nil || !strings.Contains(err.Error(), "by path") {
		t.Errorf("a query of section 16zz9 by an index by path: %v", err)
	}
	def.Document = nil
	if _, err := s.IndexCreate(def, IndexRefreshOptions{}); !errors.Is(err, errIndex) {
		t.Error(err)
	}
	def.Document = &IndexField{Path: "n"}
	if _, err := s.IndexCreate(def, IndexRefreshOptions{}); !errors.Is(err, errIndex) {
		t.Error(err)
	}
}

// What cannot be meant is refused by name.
func TestDF269Refusals(t *testing.T) {
	s := newTestStore(t)
	src := df245Must(s.RecordsCreate(""))(t).ID
	df245Must(s.RecordsCommit(src, &RecordBatch{Ops: []RecordOp{df246Put("1", `{"a":1}`)}}))(t)
	f := func(l ...string) (out []IndexField) {
		for _, p := range l {
			out = append(out, IndexField{Path: p})
		}
		return out
	}
	for i, d := range []IndexDef{
		{Kind: "x", Fields: f("/a")}, {Kind: PathTuples}, {Kind: PathTuples, Fields: f("a")}, {Kind: PathTuples, Fields: f("/a", "/a")}, {Kind: PathTuples, Fields: f("/a/~*", "/b/~*")}, // two arrays beside each other
		{Kind: PathTuples, Fields: f("/a/~*/b/~*", "/a/~@0/c/~*")}, {Kind: PathTuples, Fields: f("/a"), Unique: true}, {Kind: PathTuples, Fields: f("/a"), Include: f("/b")}, {Kind: PathTuples, Fields: f("/a"), Places: "some"},
		{Kind: PathTuples, Fields: f("/a"), Exclude: []string{"/b"}}, {Kind: PathTuples, Fields: []IndexField{{Path: "/a", Type: "int"}}}, {Kind: PathTuples, Fields: []IndexField{{Path: "/a", Desc: true}}},
		{Kind: PathBelow, Fields: f("/a", "/b")}, {Kind: PathBelow, Fields: f("/~@1")}, {Kind: PathBelow, Fields: f(""), Exclude: []string{"b"}}, {Kind: PathBelow, Fields: f(""), Exclude: []string{"/~@1"}},
		{Kind: PathTuples, Fields: f("/a"), Document: &IndexField{Path: "a"}}, {Kind: PathTuples, Version: 1, Fields: f("/a")}, {Kind: PathTuples, Format: "xml", Fields: f("/a")}, {Places: "none", Fields: []IndexField{{Path: "a", Type: "int"}}},
	} {
		d.Source = src
		if _, err := s.IndexCreate(d, IndexRefreshOptions{}); !errors.Is(err, errIndex) {
			t.Errorf("definition %d: %v", i, err)
		}
	}
	if n := len(df245Must(s.Records())(t)); n != 1 {
		t.Errorf("%d collections are left", n)
	}
	for _, q := range []string{`{"where":{}}`, `{"where":{"path":"/a"}}`, `{"where":{"eq":1}}`, `{"where":{"path":"/a","eq":[1]}}`, `{"where":{"path":"/a","gt":null}}`, `{"where":{"path":"/a","is":"int"}}`, `{"where":{"path":"/a","eq":1,"and":[]}}`,
		`{"where":{"and":[]}}`, `{"where":{"or":[]}}`, `{"where":{"some":"/a"}}`, `{"where":{"path":"/a","eq":1,"where":{"path":"/a","eq":1}}}`, `{"where":{"path":"~","eq":1}}`, `{"limit":-1}`, `{"limit":70000}`, `{"plan":"order"}`, `{"count":true,"limit":1}`,
		`{"order":{"path":"x"}}`, `{"plan":"index"}`, `{"document":"x"}`, `{"where":{"path":"/a","eq":1e999999999999999999}}`,
		`{"where":` + strings.Repeat(`{"not":`, 40) + `{"path":"/a","eq":1}` + strings.Repeat("}", 40) + `}`, `{"where":{"or":[` + strings.Repeat(`{"path":"/a","eq":1},`, 1100) + `{"path":"/a","eq":1}]}}`} {
		var x PathQuery
		mustOK(t, volJSON([]byte(q), &x))
		if _, err := s.PathFind(t.Context(), src, 0, x, func(Record) error { return nil }); !errors.Is(err, errIndex) {
			t.Errorf("%.100s: %v", q, err)
		}
	}
}

// Postings that are damaged are found by the proof, and by an answer that reads what they name.
func TestDF269Damage(t *testing.T) {
	s := newTestStore(t)
	src := df245Must(s.RecordsCreate(""))(t).ID
	df245Must(s.RecordsCommit(src, &RecordBatch{Ops: []RecordOp{df246Put("1", `{"a":[1,2]}`), df246Put("2", `{"a":[3]}`)}}))(t)
	id := df245Must(s.IndexCreate(IndexDef{Source: src, Kind: PathTuples, Fields: []IndexField{{Path: "/a/~*"}}}, IndexRefreshOptions{}))(t).ID
	ix := df245Must(s.IndexOpen(id, 0))(t)
	var keys []string
	m := ix.merge(nil, "", "", false)
	for e, ok := m.live(); ok; e, ok = m.live() {
		keys = append(keys, idxBase+e.key)
	}
	note := ix.rd.root.Note
	ix.Close()
	if len(keys) != 3 {
		t.Fatalf("%q", keys)
	}
	at := df245Must(s.RecordsRootAt(id, 0))(t).Gen
	for i, ops := range [][]RecordOp{
		{{Op: "delete", Key: keys[0]}},
		{df246Put(keys[0]+" \x01", "\x01")},
		{df246Put(strings.Replace(keys[2], "2\x00", "9\x00", 1), "\x01")}, // a record that is not there
		{{Op: "delete", Key: keys[0]}, df246Put(strings.Replace(keys[0], "1\x00", "2\x00", 1), "\x01")},
		{df246Put(keys[0], "\x01\x01")},
		{df246Put(idxBase+"\x05a", "\x01")},
	} {
		df245Must(s.RecordsCommit(id, &RecordBatch{Ops: ops, Note: note, index: true}))(t)
		if _, err := s.IndexVerify(t.Context(), id, 0); !errors.Is(err, errIndexCorrupt) {
			t.Errorf("damage %d: %v", i, err)
		}
		if i == 2 {
			p := "/a/~*"
			if _, err := s.PathFind(t.Context(), src, 0, PathQuery{Where: &PathWhere{Path: &p, Eq: json.RawMessage("3")}, Values: true}, func(Record) error { return nil }); !errors.Is(err, errIndexCorrupt) {
				t.Errorf("a record that is not there: %v", err)
			}
		}
		b := &RecordBatch{Note: note, index: true}
		for _, k := range keys {
			b.Ops = append(b.Ops, df246Put(k, "\x01"))
		}
		for _, o := range ops {
			if !slices.Contains(keys, o.Key) {
				b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: o.Key})
			}
		}
		df245Must(s.RecordsCommit(id, b))(t)
	}
	df245Must(s.IndexVerify(t.Context(), id, at))(t)
	df245Must(s.IndexVerify(t.Context(), id, 0))(t)
}

// Over HTTP, below an owner's prefix, and by the command.
func TestDF269Serve(t *testing.T) {
	s := newTestStore(t)
	srv, _ := newTestServerAndSignerFor(t, s)
	h := httptest.NewServer(srv)
	t.Cleanup(h.Close)
	c := syncClientConfig{Endpoint: h.URL, Creds: srv.creds, Region: "us-east-1"}
	df231Owner(t, s, "a")
	df231Owner(t, s, "b")
	ca, cb := df231At(c, "a"), df231At(c, "b")
	call := func(c syncClientConfig, method, op string, q url.Values, body, out any) error {
		_, err := df239Call(c, method, zeros3RecordsPrefix+op, q, body, out)
		return err
	}
	var src RecordsRoot
	mustOK(t, call(ca, "POST", "create", nil, nil, &src))
	mustOK(t, call(ca, "POST", "batch", url.Values{"id": {src.ID}}, RecordBatch{Ops: []RecordOp{df246Put("1", `{"l":[{"a":1,"b":2}]}`), df246Put("2", `{"l":[{"a":1},{"b":2}]}`), df246Put("\xff", `{"l":[{"b":2}]}`)}}, nil))
	def := json.RawMessage(`{"version":2,"kind":"paths","source":"` + src.ID + `","format":"json","fields":[{"path":"/l/~*/a","type":"any"},{"path":"/l/~*/b","type":"any"}]}`)
	var ix struct {
		ID string `json:"id"`
	}
	mustOK(t, call(ca, "POST", "index-create", url.Values{"id": {src.ID}}, def, &ix))
	var page struct {
		PathAnswer
		Entries []PathRecord `json:"entries"`
	}
	find := func(c syncClientConfig, q string) error {
		page.Entries, page.PathAnswer = nil, PathAnswer{}
		return call(c, "POST", "index-find", url.Values{"id": {src.ID}}, json.RawMessage(q), &page)
	}
	mustOK(t, find(ca, `{"where":{"some":"/l/~*","where":{"and":[{"path":"/a","eq":1},{"path":"/b","eq":2}]}},"values":true}`))
	if len(page.Entries) != 1 || page.Entries[0].Key != "1" || *page.Entries[0].Value != `{"l":[{"a":1,"b":2}]}` || page.Plan != "index" || !page.Proved || page.Lookups[0].Index != ix.ID {
		t.Fatalf("%+v", page)
	}
	mustOK(t, find(ca, `{"where":{"path":"/l/~*/a","is":"missing"}}`))
	if len(page.Entries) != 2 || string(page.Entries[1].Key64) != "\xff" || page.Entries[0].Value != nil {
		t.Fatalf("%+v", page)
	}
	df231Refused(t, "another owner's collection", find(cb, `{}`))
	// An index that someone else made of these records is neither used nor named.
	theirs := df245Must(s.IndexCreate(IndexDef{Source: src.ID, Kind: PathTuples, Fields: []IndexField{{Path: "/l"}}}, IndexRefreshOptions{}))(t)
	if o := s.ownerOf("records", theirs.ID); o == nil || o.rec.Name != "a" {
		t.Fatal("an index of an owner's collection is the owner's")
	}
	var file bytes.Buffer
	df245Must(s.RecordsExport(&file, ix.ID, 0, 0))(t)
	var got RecordsImportResult
	resp, data, err := cb.signAndDo(t.Context(), "POST", zeros3RecordsPrefix+"import?as_new=1", file.Bytes(), nil)
	mustOK(t, err)
	if resp.StatusCode != 200 || json.Unmarshal(data, &got) != nil {
		t.Fatalf("import: %d %s", resp.StatusCode, data)
	}
	df231Refused(t, "an index of another owner", find(ca, `{"indexes":["`+got.ID+`"],"where":{"path":"/l/~*/a","eq":1}}`))
	mustOK(t, find(ca, `{"where":{"path":"/l/~*/a","eq":1},"all":true}`))
	if len(page.Lookups) != 1 || page.Lookups[0].Index != ix.ID {
		t.Fatalf("%+v", page)
	}
	for _, x := range [][2]string{{`{"where":{"path":"/a"}}`, "InvalidArgument"}, {`{"after":"x"}`, "InvalidToken"}, {`{"nothing":1}`, "InvalidArgument"}} {
		if err := find(ca, x[0]); err == nil || !strings.Contains(err.Error(), x[1]) {
			t.Errorf("%s: %v", x[0], err)
		}
	}
	most := pathReply
	pathReply = 1
	defer func() { pathReply = most }()
	mustOK(t, find(ca, `{}`))
	if len(page.Entries) != 1 || page.Next == "" {
		t.Fatalf("an answer of more than it may have: %+v", page)
	}
}

func TestDF269CLI(t *testing.T) {
	bin := buildZeros3Binary(t)
	dir := filepath.Join(t.TempDir(), "s")
	s := df245Must(OpenStore(dir))(t)
	src := df245Must(s.RecordsCreate(""))(t).ID
	df245Must(s.RecordsCommit(src, &RecordBatch{Ops: []RecordOp{df246Put("1", `{"l":[{"a":1,"b":2}]}`), df246Put("2", `{"l":[{"a":1},{"b":3}]}`)}}))(t)
	mustOK(t, s.Close())
	run := func(want int, args ...string) (string, string) {
		t.Helper()
		out, errOut, code := runZeros3CLI(t, bin, append(append([]string{"records", "index"}, args...), "-store", dir)...)
		if code != want {
			t.Fatalf("%q: exit %d, want %d: %s %s", args, code, want, out, errOut)
		}
		return out, errOut
	}
	var ix IndexResult
	out, _ := run(0, "create", src, "-kind", "paths", "-field", "/l/~*/b")
	mustOK(t, json.Unmarshal([]byte(out), &ix))
	run(0, "create", src, "-kind", "below", "-field", "", "-places", "none", "-exclude", "/x")
	if out, how := run(0, "find", src, "-where", `{"path":"/l/~*/b","ge":2}`, "-order", "/l/~*/b", "-reverse", "-values"); out != `{"key":"2","value":"{\"l\":[{\"a\":1},{\"b\":3}]}"}`+"\n"+`{"key":"1","value":"{\"l\":[{\"a\":1,\"b\":2}]}"}`+"\n" || !strings.Contains(how, `"rows":2`) {
		t.Fatal(out, how)
	}
	if out, how := run(0, "find", src, "-where", `{"path":"/l/~*/b","eq":2}`, "-count", "-index", ix.ID); out != "" || !strings.Contains(how, `"count":1`) || !strings.Contains(how, `"plan":"index"`) {
		t.Fatal(out, how)
	}
	if out, _ := run(0, "verify", ix.ID); !strings.Contains(out, `"postings": 3`) || !strings.Contains(out, `"records": 2`) {
		t.Fatal(out)
	}
	run(1, "find", src, "-where", "{")
	run(1, "find", src, "-where", `{"path":"/a"}`)
	run(1, "query", ix.ID)
	run(1, "create", src, "-kind", "paths", "-field", "/l/~*/b", "-include", "a:int")
}

// Any document and any question: index and scan agree with the model, or all refuse.
func FuzzDF269Find(f *testing.F) {
	r := rand.New(rand.NewPCG(269, 9))
	for range 30 {
		w, _ := json.Marshal(df269Where(r, 0))
		f.Add(df269Doc(r), string(w))
	}
	f.Fuzz(func(t *testing.T, doc, where string) {
		if len(doc) > 4096 || len(where) > 4096 {
			return
		}
		var w PathWhere
		left := 100
		if volJSON([]byte(where), &w) != nil || !utf8.ValidString(where) {
			return
		}
		pred, err := w.pred(&left, 0)
		if err != nil {
			return
		}
		x, err := pathOpenJSON([]byte(doc))
		if err != nil {
			return
		}
		got, err := pred.holds(x)
		if err != nil || strings.Contains(doc+where, `\u`) && strings.Contains(strings.ToLower(doc+where), `\ud`) { // halves of pairs
			return
		}
		for _, s := range []string{doc, where} { // exponents that make the model's fractions long
			for _, e := range strings.FieldsFunc(s, func(c rune) bool { return c != 'e' && c != 'E' && (c < '0' || c > '9') && c != '+' && c != '-' && c != '.' }) {
				if _, x, ok := strings.Cut(strings.ToLower(e), "e"); ok && len(strings.Trim(x, "+-")) > 3 {
					return
				}
			}
		}
		if want := df269Holds(&w, df269Tree([]byte(doc))); got != want {
			t.Fatalf("%v, not %v", got, want)
		}
		for i, d := range df269Defs("0199a000-0000-7000-8000-000000000000") {
			p, err := d.plan()
			mustOKTB(t, err)
			l, err := p.paths.postings(x, "k\x00")
			if err != nil {
				return
			}
			for _, k := range l {
				mustOKTB(t, p.paths.valid(idxEdit{k, pathPosting}))
			}
			if d.Kind == PathTuples && len(l) == 0 {
				t.Fatalf("index %d has no posting of a document", i)
			}
		}
	})
}
