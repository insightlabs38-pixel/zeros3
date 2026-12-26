package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"math/big"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

type df213Expect struct {
	Chunks     map[string][]any `json:"chunks"`
	Conditions []struct {
		Where  string           `json:"where"`
		Rows   int              `json:"rows"`
		Groups map[string][]int `json:"groups"`
	} `json:"conditions"`
}

// df213Fixtures are the files of testdata/df213, by path, and what other programs read in them.
func df213Fixtures(t testing.TB) (map[string][]byte, *df213Expect) {
	t.Helper()
	files := map[string][]byte{}
	root := "testdata/df213/t"
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			var b []byte
			b, err = os.ReadFile(p)
			files[filepath.ToSlash(p[len(root)+1:])] = b
		}
		return err
	})
	var x df213Expect
	b, err2 := os.ReadFile("testdata/df213/expect.json")
	if err2 == nil {
		d := json.NewDecoder(bytes.NewReader(b))
		d.UseNumber()
		err2 = d.Decode(&x)
	}
	if err := errors.Join(err, err2); err != nil || len(files) != 9 {
		t.Fatal(err, len(files))
	}
	return files, &x
}

func df213Meta(t testing.TB, b []byte) *pqMeta {
	t.Helper()
	m, err := pqReadMeta(int64(len(b)), func(off, n int64) ([]byte, error) { return b[off:][:n], nil }, 0)
	if err == nil {
		err = m.check()
	}
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func df213Put(t *testing.T, s *Store, bucket, prefix string, files map[string][]byte) {
	t.Helper()
	if s.HeadBucket(bucket) != nil {
		mustOK(t, s.CreateBucket(bucket))
	}
	for p, b := range files {
		_, err := s.PutObject(bucket, prefix+p, b, "application/x-parquet", nil)
		mustOK(t, err)
	}
}

func df213Open(t *testing.T, s *Store, bucket, prefix string, sel TableSelect) *ViewResult {
	t.Helper()
	return df205Open(t, s, nil, ViewRequest{Members: []ViewMember{{Name: "t", Kind: "snapshot", Bucket: bucket, Prefix: prefix}}, Select: map[string]TableSelect{"t": sel}})
}

func df213Plan(t *testing.T, c syncClientConfig, view, member string) map[string]SelectionFile {
	t.Helper()
	out := map[string]SelectionFile{}
	for after := ""; ; {
		var p SelectionPlan
		mustOK(t, viewSend(c, http.MethodGet, zeros3ViewPlanPath+"?"+url.Values{"view": {view}, "member": {member}, "after": {after}}.Encode(), nil, &p))
		for _, f := range p.Files {
			out[strings.TrimPrefix(f.Path, member+"/")] = f
		}
		if after = p.Next; after == "" {
			return out
		}
	}
}

// What the values of every column chunk are found to be is what pyarrow finds, for each codec, encoding and page version.
func TestDF213Facts(t *testing.T) {
	files, x := df213Fixtures(t)
	seen := 0
	for p, b := range files {
		m := df213Meta(t, b)
		for i, l := range m.selLeaves() {
			for g := range m.groups {
				c := &m.groups[g].cols[i]
				f, err := pqChunkFacts(bufio.NewReader(bytes.NewReader(b[c.off:][:c.size])), c.size, c.codec, c.values, &l.t, true)
				if err != nil {
					t.Errorf("%s %d %s: %v", p, g, l.name, err)
					continue
				}
				want := x.Chunks[fmt.Sprintf("%s/%d/%s", p, g, l.name)]
				if len(want) < 3 {
					t.Fatalf("%s %d %s: pyarrow has no such column chunk", p, g, l.name)
				}
				seen++
				if got := fmt.Sprintf("%d %d %d", f.n, f.nulls, f.nans); got != fmt.Sprintf("%v %v %v", want[0], want[1], want[2]) {
					t.Errorf("%s %d %s: %d values, %d null, %d NaN; want %v", p, g, l.name, f.n, f.nulls, f.nans, want)
				}
				if e, ok := decodeFacts(f.encode()); !ok || fmt.Sprintf("%#v", e) != fmt.Sprintf("%#v", f) {
					t.Fatalf("%s: stored facts differ", l.name)
				}
				if len(want) == 3 {
					if len(f.iv) > 0 || f.lo != nil {
						t.Errorf("%s: values where there are none", l.name)
					}
					continue
				}
				// The least and the greatest value match an equality with them, and nothing beyond them does.
				for k, v := range want[3:] {
					lit := selLit{fmt.Sprint(v), true}
					switch y := v.(type) {
					case bool:
						lit.quoted = false
					case json.Number:
						lit = selLit{y.String(), false}
					case string:
						if l.t.exact {
							lit.quoted = false
						}
					}
					r, ok := l.t.bind([]selBound{{lit, false}}, []selBound{{lit, false}})
					if !ok || !f.may(&r) {
						t.Errorf("%s %d %s: %v is not found (%v)", p, g, l.name, v, ok)
					}
					var lo, hi []selBound
					if k == 0 {
						hi = []selBound{{lit, true}}
					} else {
						lo = []selBound{{lit, true}}
					}
					if r, ok = l.t.bind(lo, hi); !ok || l.t.zone >= 0 && f.nans == 0 && len(lit.text) < selBoundMax && l.t.phys != repPQTInt96 && !r.loose && f.may(&r) {
						t.Errorf("%s %d %s: something is beyond %v", p, g, l.name, v)
					}
				}
			}
		}
	}
	if seen != len(x.Chunks) {
		t.Fatalf("%d column chunks, want %d", seen, len(x.Chunks))
	}
}

// Every row group in which DuckDB finds a matching row is kept, few others are, and what the view shows are the source's column chunks.
func TestDF213Selections(t *testing.T) {
	files, x := df213Fixtures(t)
	s := df163Open(t, t.TempDir())
	df213Put(t, s, "lake", "a/trips/", files)
	w := df150New(t, s)
	for _, d := range []string{"part=old", "part=new"} {
		mustOK(t, w.MkdirAll(d, 0o755))
	}
	for p, b := range files {
		df150Put(t, w, p, b)
	}
	tree := df150Commit(t, w).Tree
	c := df145Serve(t, s)
	groups, kept, true_ := 0, 0, 0
	for i, q := range x.Conditions {
		sel := TableSelect{Where: q.Where}
		if i%2 == 1 {
			sel.Columns = []string{"PULocationID"}
		}
		if i%7 == 3 {
			sel.Statistics = true
		}
		ms := []ViewMember{{Name: "t", Kind: "snapshot", Bucket: "lake", Prefix: "a/trips"}}
		if i%5 == 0 {
			ms[0] = ViewMember{Name: "t", Kind: "tree", ID: tree}
		}
		v := df205Open(t, s, nil, ViewRequest{Members: ms, Select: map[string]TableSelect{"t": sel}})
		plan := df213Plan(t, c, v.View, "t")
		if len(plan) != len(files) {
			t.Fatalf("a plan of %d files", len(plan))
		}
		var shown map[string]string
		if i%3 == 0 {
			shown = df205All(t, c, v.View)
		}
		sum := v.Members[0].Selected
		groupsKept := 0
		for p, b := range files {
			f := plan[p]
			for _, g := range q.Groups[p] {
				if !slices.Contains(f.Groups, g) {
					t.Errorf("%s: row group %d of %s has a row, and is not kept: %+v", q.Where, g, p, f)
				}
			}
			groupsKept += len(f.Groups)
			if f.Size != int64(len(b)) || (f.State == "rows") != (len(f.Groups) > 0) || (f.ShownETag == "") != (f.State == "omitted") {
				t.Fatalf("%+v", f)
			}
			if !sel.Statistics {
				groups, kept, true_ = groups+f.Of, kept+len(f.Groups), true_+len(q.Groups[p])
			}
			got, ok := shown["t/"+p]
			if shown == nil || !ok {
				if ok == (f.State == "omitted") && shown != nil {
					t.Fatalf("%s is shown: %v, %+v", p, ok, f)
				}
				continue
			}
			etag, body, _ := strings.Cut(got, " ")
			if etag != f.ShownETag || len(body) != int(f.ShownSize) || (etag == f.ETag) != (body == string(b)) {
				t.Fatalf("%s: %s, %d bytes, %+v", p, etag, len(body), f)
			}
			src, out := df213Meta(t, b), df213Meta(t, []byte(body))
			if len(out.groups) != len(f.Groups) {
				t.Fatalf("%s: %d row groups, want %v", p, len(out.groups), f.Groups)
			}
			from := src.selLeaves()
			for j, l := range out.selLeaves() {
				k := slices.IndexFunc(from, func(o selLeaf) bool { return o.name == l.name })
				for n, g := range f.Groups {
					a, b2 := &out.groups[n].cols[j], &src.groups[g].cols[k]
					if a.values != b2.values || body[a.off:][:a.size] != string(b[b2.off:][:b2.size]) {
						t.Fatalf("%s: row group %d, %s: other bytes", p, n, l.name)
					}
				}
			}
			for _, col := range selMust(selParse(q.Where)).columns(slices.Clone(sel.Columns)) {
				if _, had := src.have[col]; had && !slices.Contains(out.names, col) {
					t.Fatalf("%s: %s is not in %v", q.Where, col, out.names)
				}
			}
		}
		if sum.GroupsKept != groupsKept || sum.Files != len(files) || sum.Wrong != 0 {
			t.Fatalf("%s: %+v, %d kept", q.Where, sum, groupsKept)
		}
		mustOK(t, s.ViewEnd(v.View, nil))
	}
	t.Logf("%d row groups, %d kept, %d with rows", groups, kept, true_)
	if kept > true_+(groups-true_)/5 {
		t.Errorf("of %d row groups without a matching row %d are kept", groups-true_, kept-true_)
	}
}

func selMust(n *selNode, err error) *selNode {
	if err != nil {
		panic(err)
	}
	return n
}

// df213Chunk writes a column chunk of one plain page: values (nil: null) in their stored form.
func df213Chunk(t *selType, vals [][]byte) []byte {
	var body, lv []byte
	for i, v := range vals {
		if i%8 == 0 {
			lv = append(lv, 0)
		}
		if v == nil {
			continue
		}
		lv[i/8] |= 1 << (i % 8)
		if t.phys == repPQTByteArr {
			body = binary.LittleEndian.AppendUint32(body, uint32(len(v)))
		}
		body = append(body, v...)
	}
	if t.maxDef > 0 {
		def := append(binary.AppendUvarint(nil, uint64(len(lv))<<1|1), lv...)
		body = append(append(binary.LittleEndian.AppendUint32(nil, uint32(len(def))), def...), body...)
	}
	return append(df213Header(len(vals), len(body), repPQEncPlain), body...)
}

func df213Header(values, size int, enc int64) []byte {
	d := &tcFields{}
	for id, v := range []int64{int64(values), enc, repPQEncRLE, repPQEncRLE} {
		d.set(int16(id+1), tcI32, v)
	}
	h := &tcFields{}
	h.set(1, tcI32, int64(0))
	h.set(2, tcI32, int64(size))
	h.set(3, tcI32, int64(size))
	h.set(5, tcStruct, d)
	return tcAppendFields(nil, h)
}

// Against arithmetic on exact numbers: whatever way a reader compares a value with a literal, no match is lost; and with values that a
// double holds, equality and order are exact.
func TestDF213Bounds(t *testing.T) {
	rng := rand.New(rand.NewPCG(213, 1))
	le := binary.LittleEndian
	odd := []float64{0, math.Copysign(0, -1), math.NaN(), math.Inf(1), math.Inf(-1), math.MaxFloat64, -math.MaxFloat64, 5e-324, 0.1, 1.0 / 3, 1 << 53, 1<<53 + 2, 1e300, 16777217, math.MaxFloat32}
	kinds := []struct {
		t    selType
		make func() ([]byte, *big.Rat, float64) // stored, exact, and as a double
	}{
		{selType{phys: repPQTInt64, class: 'i'}, func() ([]byte, *big.Rat, float64) {
			v := []int64{rng.Int64N(20) - 10, int64(rng.Uint64()), math.MaxInt64 - rng.Int64N(3), math.MinInt64 + rng.Int64N(3), 1<<53 + rng.Int64N(4)}[rng.IntN(5)]
			return le.AppendUint64(nil, uint64(v)), new(big.Rat).SetInt64(v), float64(v)
		}},
		{selType{phys: repPQTInt32, class: 'u'}, func() ([]byte, *big.Rat, float64) {
			v := []uint32{rng.Uint32N(20), rng.Uint32(), math.MaxUint32 - rng.Uint32N(3)}[rng.IntN(3)]
			return le.AppendUint32(nil, v), new(big.Rat).SetInt64(int64(v)), float64(v)
		}},
		{selType{phys: repPQTInt64, class: 'u'}, func() ([]byte, *big.Rat, float64) {
			v := []uint64{rng.Uint64N(20), rng.Uint64(), math.MaxUint64 - rng.Uint64N(3)}[rng.IntN(3)]
			return le.AppendUint64(nil, v), new(big.Rat).SetInt(new(big.Int).SetUint64(v)), float64(v)
		}},
		{selType{phys: repPQTDouble, class: 'f'}, func() ([]byte, *big.Rat, float64) {
			v := []float64{float64(rng.IntN(40)-20) / 4, odd[rng.IntN(len(odd))], rng.NormFloat64()}[rng.IntN(3)]
			r := new(big.Rat)
			if !math.IsNaN(v) && !math.IsInf(v, 0) {
				r.SetFloat64(v)
			}
			return le.AppendUint64(nil, math.Float64bits(v)), r, v
		}},
		{selType{phys: repPQTFloat, class: 'f'}, func() ([]byte, *big.Rat, float64) {
			v := []float32{float32(rng.IntN(40)-20) / 4, float32(odd[rng.IntN(len(odd))]), float32(rng.NormFloat64()), 0.1, 0.3}[rng.IntN(5)]
			r := new(big.Rat)
			if f := float64(v); !math.IsNaN(f) && !math.IsInf(f, 0) {
				r.SetFloat64(f)
			}
			return le.AppendUint32(nil, math.Float32bits(v)), r, float64(v)
		}},
		{selType{phys: repPQTFixedLen, tlen: 11, class: 'i', scale: pow10(3), exact: true}, func() ([]byte, *big.Rat, float64) {
			v := []int64{rng.Int64N(20000) - 10000, int64(rng.Uint64()), math.MinInt64}[rng.IntN(3)]
			b := bytes.Repeat([]byte{byte(v >> 63)}, 3)
			r := big.NewRat(v, 1000)
			f, _ := r.Float64()
			return binary.BigEndian.AppendUint64(b, uint64(v)), r, f
		}},
	}
	matched, excluded := 0, 0
	for i := range 6000 {
		k := kinds[i%len(kinds)]
		k.t.maxDef = i / 6 % 2
		n := 1 + rng.IntN(5)
		var vals [][]byte
		var exact []*big.Rat
		var dbl []float64
		for range n {
			b, r, f := k.make()
			vals, exact, dbl = append(vals, b), append(exact, r), append(dbl, f)
		}
		stored := slices.Clone(vals)
		if k.t.maxDef > 0 {
			stored = append(stored, nil, nil)
		}
		b := df213Chunk(&k.t, stored)
		f, err := pqChunkFacts(bufio.NewReader(bytes.NewReader(b)), int64(len(b)), 0, int64(len(stored)), &k.t, i%3 > 0)
		mustOK(t, err)
		if f.nulls != int64(len(stored)-n) {
			t.Fatalf("%d nulls", f.nulls)
		}
		for range 12 {
			_, r, lf := k.make()
			if rng.IntN(2) == 0 {
				j := rng.IntN(n)
				r, lf = exact[j], dbl[j]
			}
			if math.IsNaN(lf) || math.IsInf(lf, 0) {
				continue
			}
			text := r.FloatString(3)
			switch rng.IntN(4) {
			case 0:
				text = strconv.FormatFloat(lf, 'g', -1, 64)
			case 1:
				if k.t.phys == repPQTFloat { // as this type prints
					text = strconv.FormatFloat(lf, 'g', -1, 32)
				}
			case 2:
				if r.IsInt() {
					text = r.Num().String()
				}
			}
			lit := selLit{text, rng.IntN(3) == 0}
			lr, ok := new(big.Rat).SetString(text)
			if !ok {
				t.Fatal(text)
			}
			l64, _ := lr.Float64()
			l32, _ := lr.Float32()
			for _, op := range []string{"=", "!=", "<", "<=", ">", ">="} {
				node := selMust(selParse("x " + op + " " + map[bool]string{true: "'" + text + "'", false: text}[lit.quoted]))
				if op == "!=" {
					node.lo, node.hi = []selBound{{node.lit, false}}, []selBound{{node.lit, false}}
				}
				rg, ok := k.t.bind(node.lo, node.hi)
				if !ok {
					t.Fatalf("%s is not taken", text)
				}
				may := f.may(&rg)
				if op == "!=" {
					may = !f.only(&rg)
				}
				holds := func(c int, nan bool) bool {
					switch op {
					case "=":
						return c == 0 && !nan
					case "!=":
						return c != 0 || nan
					case "<":
						return c < 0 && !nan
					case "<=":
						return c <= 0 && !nan
					case ">":
						return c > 0 || nan
					}
					return c >= 0 || nan
				}
				any := false
				for j := range vals {
					nan, inf := math.IsNaN(dbl[j]), math.IsInf(dbl[j], 0)
					cs := []int{}
					if !nan && !inf {
						cs = append(cs, exact[j].Cmp(lr)) // exactly
					}
					if strings.ContainsAny(text, ".e") || k.t.class == 'f' {
						cs = append(cs, cmpFloat(dbl[j], l64)) // as doubles
					}
					if k.t.phys == repPQTFloat {
						cs = append(cs, cmpFloat(dbl[j], float64(l32)))
					}
					for _, c := range cs {
						any = any || holds(c, nan)
					}
				}
				if any {
					matched++
				} else if !may {
					excluded++
				}
				if any && !may {
					t.Fatalf("type %+v, values %v: a match of %s %s is lost (%+v)", k.t, dbl, op, text, f)
				}
			}
		}
	}
	if matched < 10000 || excluded < 10000 {
		t.Fatalf("%d matches, %d excluded", matched, excluded)
	}

	// Times between two microseconds, and differences that wrap.
	old := selType{phys: repPQTInt96, class: 'i', time: true, scale: pow10(6)}
	day := func(nanos uint64) []byte { return le.AppendUint32(le.AppendUint64(nil, nanos), 2440588+19723) }
	b := df213Chunk(&old, [][]byte{day(5_000_000_500)})
	f, err := pqChunkFacts(bufio.NewReader(bytes.NewReader(b)), int64(len(b)), 0, 1, &old, false)
	mustOK(t, err)
	for where, may := range map[string]bool{"x > '2024-01-01 00:00:05'": true, "x = '2024-01-01 00:00:05.0000005'": true, "x < '2024-01-01 00:00:05.000001'": true, "x > '2024-01-01 00:00:05.000001'": false, "x < '2024-01-01 00:00:05'": false} {
		n := selMust(selParse(where))
		if r, ok := old.bind(n.lo, n.hi); !ok || f.may(&r) != may {
			t.Errorf("%s: %v", where, !may)
		}
	}
	deltas := []byte{128, 1, 4, 3, 0xfe, 0xff, 0xff, 0xff, 0x0f, 2, 0, 0, 0, 0} // the greatest number, and one more, twice
	for narrow, want := range map[bool][]int64{true: {math.MaxInt32, math.MinInt32, math.MinInt32 + 1}, false: {math.MaxInt32, math.MaxInt32 + 1, math.MaxInt32 + 2}} {
		var got []int64
		used, err := pqDeltas(deltas, 3, narrow, func(x int64) error { got = append(got, x); return nil })
		if err != nil || used != len(deltas) || !slices.Equal(got, want) {
			t.Fatalf("%d %v %v", used, got, err)
		}
	}

	// A time with a zone against one without may be meant in any zone, one of the same kind may not.
	for _, x := range []struct {
		zone  int8
		where string
		may   bool
	}{{0, "x = '2024-01-01 13:00:00Z'", true}, {0, "x = '2024-01-02 13:00:00Z'", false}, {0, "x = '2024-01-01 13:00:00'", false}, {0, "x = '2024-01-01'", true}, {1, "x > '2024-01-01 11:00:00'", true},
		{1, "x < '2023-12-31 12:00:00'", true}, {1, "x > '2024-01-01 11:00:00+00:00'", false}, {1, "x = '2024-01-01 02:00:00+02'", true}, {-1, "x = '2024-01-01 13:00:00Z'", true}, {-1, "x = '2024-01-01 13:00:00'", true}} {
		ty := selType{phys: repPQTInt64, class: 'i', time: true, scale: pow10(6), zone: x.zone}
		n := selMust(selParse(x.where))
		k := keyInt(1704067200e6)
		if r, ok := ty.bind(n.lo, n.hi); !ok || (&colFacts{class: 'i', n: 1, iv: []selIv{{k, k}}}).may(&r) != x.may {
			t.Errorf("%+v: %v", x, !x.may)
		}
	}

	// A dictionary may have what no row has.
	long := selType{phys: repPQTInt64, class: 'i'}
	dict := &tcFields{}
	dict.set(1, tcI32, int64(3))
	dict.set(2, tcI32, int64(repPQEncPlain))
	h := &tcFields{}
	h.set(1, tcI32, int64(repPQPageDict))
	h.set(2, tcI32, int64(24))
	h.set(3, tcI32, int64(24))
	h.set(7, tcStruct, dict)
	b = tcAppendFields(nil, h)
	for _, v := range []uint64{5, 900, 7} {
		b = le.AppendUint64(b, v)
	}
	idx := []byte{2, 3, 0b1000} // two bits each, one group: 0, 2, 0 ...
	b = append(append(b, df213Header(8, len(idx)+1, repPQEncRLEDict)...), append(idx, 0)...)
	f, err = pqChunkFacts(bufio.NewReader(bytes.NewReader(b)), int64(len(b)), 0, 8, &long, true)
	mustOK(t, err)
	for where, may := range map[string]bool{"x > 7": false, "x = 900": false, "x = 5": true, "x = 7": true, "x = 6": false} {
		n := selMust(selParse(where))
		if r, _ := long.bind(n.lo, n.hi); f.may(&r) != may {
			t.Errorf("%s: %v (%v)", where, !may, f.iv)
		}
	}

	// Strings, with long ones that are cut.
	bt := selType{phys: repPQTByteArr, class: 'b'}
	excluded = 0
	for i := range 4000 {
		word := func() string {
			s := strings.Repeat([]string{"", "a", "\xff", "\xff\xff"}[rng.IntN(4)], []int{1, 2, 127, 128, 256, 300}[rng.IntN(6)])
			return s + string([]byte{byte(rng.IntN(256))})[:rng.IntN(2)] + []string{"", "b", "'"}[rng.IntN(3)]
		}
		var vals [][]byte
		for range 1 + rng.IntN(3) {
			vals = append(vals, []byte(word()))
		}
		b := df213Chunk(&bt, vals)
		f, err := pqChunkFacts(bufio.NewReader(bytes.NewReader(b)), int64(len(b)), 0, int64(len(vals)), &bt, i%2 > 0)
		mustOK(t, err)
		f, _ = decodeFacts(f.encode())
		for range 6 {
			l := word()
			if rng.IntN(3) == 0 {
				l = string(vals[0])
			}
			for _, op := range []string{"=", "!=", "<", "<=", ">", ">="} {
				node := selMust(selParse(`"x" ` + op + " '" + strings.ReplaceAll(l, "'", "''") + "'"))
				if op == "!=" {
					node.lo, node.hi = []selBound{{node.lit, false}}, []selBound{{node.lit, false}}
				}
				rg, _ := bt.bind(node.lo, node.hi)
				may := f.may(&rg)
				if op == "!=" {
					may = !f.only(&rg)
				}
				any := slices.ContainsFunc(vals, func(v []byte) bool {
					c := bytes.Compare(v, []byte(l))
					return map[string]bool{"=": c == 0, "!=": c != 0, "<": c < 0, "<=": c <= 0, ">": c > 0, ">=": c >= 0}[op]
				})
				if any && !may {
					t.Fatalf("%q %s %q is lost", vals, op, l)
				}
				if !may {
					excluded++
				}
			}
		}
	}
	if excluded < 10000 {
		t.Fatal(excluded)
	}
}

func cmpFloat(a, b float64) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

// Intervals cover all values, leave the widest gaps open, and are few, whatever the order and number of the values.
func TestDF213Intervals(t *testing.T) {
	rng := rand.New(rand.NewPCG(213, 2))
	for i := range 60 {
		x := ivSet{float: i%2 == 0}
		key := func(f float64) uint64 {
			if x.float {
				return keyFloat(f)
			}
			return keyInt(int64(f))
		}
		var all []uint64
		n := []int{3, 40, 9000, 60000}[i%4]
		for j := range n {
			v := float64(rng.IntN(5))*1e9 + float64(rng.IntN(1e6)) // five clusters
			if i%3 == 0 {
				v = float64(j/12000)*1e9 + float64(j)
			}
			if j == n/2 {
				v = -1e15
			}
			all = append(all, key(v))
			x.add(all[j])
		}
		x.join(selIntervals)
		if len(x.iv) > selIntervals || len(x.buf) > 0 {
			t.Fatal(len(x.iv))
		}
		for j := range x.iv {
			if x.iv[j].lo > x.iv[j].hi || j > 0 && x.iv[j-1].hi >= x.iv[j].lo || !slices.Contains(all, x.iv[j].lo) || !slices.Contains(all, x.iv[j].hi) {
				t.Fatalf("interval %d of %v", j, x.iv)
			}
		}
		for _, k := range all {
			if !slices.ContainsFunc(x.iv, func(v selIv) bool { return v.lo <= k && k <= v.hi }) {
				t.Fatalf("%d is not covered", k)
			}
		}
		for _, v := range []float64{-1e14, -5, 5e8, 1.5e9} {
			if k := key(v); slices.ContainsFunc(x.iv, func(v selIv) bool { return v.lo <= k && k <= v.hi }) {
				t.Fatalf("round %d: the gap at %g is closed: %d intervals", i, v, len(x.iv))
			}
		}
	}
	// A filter made small has no false negative, and few false positives.
	for _, n := range []int{1, 20, 3000, 600000} {
		w := make([]uint32, 8*(1<<13))
		for i := range n {
			bloomAdd(w, hashKey(uint64(i)))
		}
		f := bloomFit(w)
		wrong := 0
		for i := range n {
			if f != nil && !bloomHas(f, hashKey(uint64(i))) {
				t.Fatalf("%d of %d is lost", i, n)
			}
		}
		for i := range 20000 {
			if f != nil && bloomHas(f, hashKey(uint64(1e9+i))) {
				wrong++
			}
		}
		if wrong > 1200 || (f == nil) != (n == 600000) || n == 20 && len(f) > 16 {
			t.Fatalf("%d values: %d of 20000 wrong, %d words", n, wrong, len(f))
		}
	}
}

func TestDF213Conditions(t *testing.T) {
	str := func(n *selNode) string {
		var f func(n *selNode) string
		f = func(n *selNode) string {
			var out []string
			for _, k := range n.kids {
				out = append(out, f(k))
			}
			b := func(l []selBound) (s string) {
				for _, x := range l {
					s += fmt.Sprintf("%v%v,", x.lit.text, map[bool]string{true: "!"}[x.strict])
				}
				return s
			}
			return fmt.Sprintf("%c%s[%s;%s]%s(%s)", n.op, n.col, b(n.lo), b(n.hi), n.lit.text, strings.Join(out, " "))
		}
		return f(n)
	}
	for in, want := range map[string]string{
		"a=1":                                   "ra[1,;1,]()",
		`"a ""b"."c">=-1.5e3`:                   `ra "b.c[-1.5e3,;]()`,
		"a > 1 and b < 2 AND a <= 5":            "&[;](ra[1!,;5,]() rb[;2!,]())",
		"a > 1 AND (a < 3 AND c IS NOT NULL)":   "&[;](ra[1!,;3!,]() 1c[;]())",
		"a > 1 or b = 'x''y' and not_a <> 3":    "|[;](ra[1!,;]() &[;](rb[x'y,;x'y,]() nnot_a[;]3()))",
		"a in (1, 2)":                           "|[;](ra[1,;1,]() ra[2,;2,]())",
		"a not in (1,'2')":                      "&[;](na[;]1() na[;]2())",
		"a BETWEEN date '2024-01-01' AND 7":     "ra[2024-01-01,;7,]()",
		"a NOT BETWEEN 1 AND 2":                 "|[;](ra[;1!,]() ra[2!,;]())",
		"((a is null))":                         "0a[;]()",
		"été = TRUE":                            "rété[true,;true,]()",
		"a > 1 AND a > 1 OR a > 1 AND a in (1)": "|[;](ra[1!,1!,;]() &[;](ra[1!,;]() |[;](ra[1,;1,]())))",
	} {
		n, err := selParse(in)
		if err != nil || str(n) != want {
			t.Errorf("%s: %v %v, want %s", in, err, n != nil, want)
			if n != nil {
				t.Log(str(n))
			}
		}
	}
	for _, in := range []string{"", "a", "a =", "a = b", "= 1", "a = 1 b = 2", "a = 1 AND", "(a = 1", "a = 1)", "a = 'x", `"a = 1`, "a IS 1", "a NOT NULL", "a IN ()", "a IN (1", "a LIKE 'x'",
		"a = 1e999999999", "a = 1_0", "a = 0x10", "a = nan", "NOT a = 1", "a < 1 < 2", "a BETWEEN 1", "a = 1; DROP TABLE t", "and = 1", strings.Repeat("(", 100) + "a = 1" + strings.Repeat(")", 100),
		"a IN (" + strings.Repeat("1,", 20000) + "1)", strings.Repeat("a = 1 OR ", 20000) + "a = 1"} {
		if n, err := selParse(in); err == nil || !errors.Is(err, errVolumeArgument) {
			t.Errorf("%.60q is taken: %v %v", in, n, err)
		}
	}
	for in, want := range map[string]string{"2024-01-01": "1704067200 false", "2024-01-01T00:00:01.5": "3408134403/2 false", "2024-01-01 02:00:00+02:00": "1704067200 true", "2024-01-01 02:00:00+02": "1704067200 true",
		"1969-12-31 23:59:59.999999999Z": "-1/1000000000 true", "2024-13-01": "", "noon": "", "": ""} {
		r, z, ok := selTime(in)
		if got := map[bool]string{true: fmt.Sprintf("%s %v", ratText(r), z)}[ok]; got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
	for _, x := range []struct {
		v, where string
		may      bool
	}{{"2024", "p = 2024", true}, {"2024", "p = '2024'", true}, {"2024", "p > 2024", false}, {"01", "p = 1", true}, {"01", "p = '1'", true}, {"10", "p < 9", false}, {"10", "p < '9'", true},
		{"x", "p = 'y'", false}, {"x", "p > 5", true}, {"2024-01-02", "p >= '2024-01-02'", true}, {"2024-01-02", "p > '2024-01-05'", false}, {"2024-01-02", "p < '2023'", false}, {"2024-01-02", "p = '2024-01-02 00:00:00'", true},
		{"true", "p = true", true}, {"1.50", "p = 1.5", true}, {"b", "p BETWEEN 'a' AND 'c'", true}, {"d", "p BETWEEN 'a' AND 'c'", false}} {
		n := selMust(selParse(x.where))
		if got := pathMay(x.v, n.lo, n.hi); got != x.may {
			t.Errorf("%s with p=%s: %v", x.where, x.v, got)
		}
	}
}

func ratText(r *big.Rat) string {
	if r == nil {
		return ""
	}
	return r.RatString()
}

// What a file has, or lacks, decides; what is not known is kept.
func TestDF213Schemas(t *testing.T) {
	files, _ := df213Fixtures(t)
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	a, d, g := files["part=old/a-nostats.parquet"], files["part=new/d-duckdb.parquet"], files["part=old/g-types.parquet"]
	enc := slices.Clone(a) // an encrypted footer
	copy(enc[len(enc)-4:], "PARE")
	df213Put(t, s, "lake", "x/", map[string][]byte{"a": a, "b/a2": a, "b/d.parquet": d, "g": g, "notes.txt": []byte("no table"), "empty": {}, "enc": enc, "short": a[len(a)-300:],
		"_metadata": a, "_delta/x.json": []byte(strings.Repeat("{}", 50)), "p=1/q=u%2Fv/a3": a})
	states := func(sel TableSelect) string {
		t.Helper()
		v := df213Open(t, s, "lake", "x", sel)
		defer func() { mustOK(t, s.ViewEnd(v.View, nil)) }()
		plan := df213Plan(t, c, v.View, "t")
		var out []string
		all := df205All(t, c, v.View)
		for _, p := range slices.Sorted(maps.Keys(plan)) {
			f := plan[p]
			body, shown := all["t/"+p]
			if _, body, _ = strings.Cut(body, " "); shown != (f.ShownETag != "") {
				t.Fatalf("%s: shown %v, %+v", p, shown, f)
			}
			if f.State == "other" || f.State == "unread" { // as it is
				src := map[string]string{"notes.txt": "no table", "enc": string(enc), "short": string(a[len(a)-300:]), "_delta/x.json": strings.Repeat("{}", 50)}[p]
				if src != body || f.ShownETag != f.ETag {
					t.Fatalf("%s is not as it is", p)
				}
				continue
			}
			out = append(out, fmt.Sprintf("%s:%s:%d/%d", p, f.State, len(f.Groups), f.Of))
		}
		return strings.Join(out, " ")
	}
	for _, x := range []struct {
		sel  TableSelect
		want string
	}{
		// a column that only one file has: null elsewhere
		{TableSelect{Where: "zone = 'none'"}, "_metadata:omitted:0/0 a:empty:0/5 b/a2:omitted:0/5 b/d.parquet:empty:0/1 g:empty:0/4 p=1/q=u%2Fv/a3:omitted:0/5"},
		{TableSelect{Where: "zone IS NOT NULL"}, "_metadata:omitted:0/0 a:empty:0/5 b/a2:omitted:0/5 b/d.parquet:rows:1/1 g:empty:0/4 p=1/q=u%2Fv/a3:omitted:0/5"},
		{TableSelect{Where: "zone IS NULL", Columns: []string{"zone"}}, "_metadata:omitted:0/0 a:rows:5/5 b/a2:rows:5/5 b/d.parquet:empty:0/1 g:rows:4/4 p=1/q=u%2Fv/a3:rows:5/5"},
		// a name in another case is not judged
		{TableSelect{Where: "ZONE = 'none'"}, "_metadata:omitted:0/0 a:empty:0/5 b/a2:omitted:0/5 b/d.parquet:rows:1/1 g:empty:0/4 p=1/q=u%2Fv/a3:omitted:0/5"},
		// what a path says
		{TableSelect{Where: "p = 1 AND q = 'u/v'"}, "_metadata:omitted:0/0 a:empty:0/5 b/a2:omitted:0/5 b/d.parquet:empty:0/1 g:empty:0/4 p=1/q=u%2Fv/a3:rows:5/5"},
		{TableSelect{Where: "p = 2 OR p IS NULL"}, "_metadata:omitted:0/0 a:rows:5/5 b/a2:rows:5/5 b/d.parquet:rows:1/1 g:rows:4/4 p=1/q=u%2Fv/a3:omitted:0/5"},
		{TableSelect{Where: "P = 2"}, "_metadata:omitted:0/0 a:empty:0/5 b/a2:omitted:0/5 b/d.parquet:empty:0/1 g:empty:0/4 p=1/q=u%2Fv/a3:rows:5/5"},
		// a literal of another type is not judged
		{TableSelect{Where: "zone = 5"}, "_metadata:omitted:0/0 a:empty:0/5 b/a2:omitted:0/5 b/d.parquet:rows:1/1 g:empty:0/4 p=1/q=u%2Fv/a3:omitted:0/5"},
		{TableSelect{Columns: []string{"nan", "yes"}}, "_metadata:omitted:0/0 a:rows:5/5 b/a2:rows:5/5 b/d.parquet:rows:1/1 g:rows:4/4 p=1/q=u%2Fv/a3:rows:5/5"},
		// statistics are not there
		{TableSelect{Where: "PULocationID = 100000", Statistics: true}, "_metadata:omitted:0/0 a:rows:5/5 b/a2:rows:5/5 b/d.parquet:empty:0/1 g:empty:0/4 p=1/q=u%2Fv/a3:rows:5/5"},
	} {
		if got := states(x.sel); got != x.want {
			t.Errorf("%+v:\n%s, want\n%s", x.sel, got, x.want)
		}
	}
	// A column that the path names, too: readers differ in what they take.
	df213Put(t, s, "lake", "both/", map[string][]byte{"PULocationID=9999/x": a})
	for where, kept := range map[string]int{"PULocationID = 9999": 5, "PULocationID = 74": 5, "PULocationID = 9999 AND fare_amount > 1000000": 0, "PULocationID = 9998": 0, "PULocationID > 300": 5, "PULocationID > 9999": 0, "PULocationID IS NULL": 0} {
		v := df213Open(t, s, "lake", "both", TableSelect{Where: where})
		if r := v.Members[0].Selected; r.GroupsKept != kept || r.Unjudged != 0 {
			t.Errorf("%s: %+v", where, r)
		}
		mustOK(t, s.ViewEnd(v.View, nil))
	}
	for _, q := range []ViewRequest{
		{Select: map[string]TableSelect{"t": {Where: "nowhere = 1"}}},
		{Select: map[string]TableSelect{"t": {Columns: []string{"nowhere"}}}},
		{Select: map[string]TableSelect{"t": {}}},
		{Select: map[string]TableSelect{"t": {Statistics: true}}},
		{Select: map[string]TableSelect{"u": {Where: "zone = 'x'"}}},
		{Select: map[string]TableSelect{"t": {Where: "zone = "}}},
		{Select: map[string]TableSelect{"t": {Columns: []string{"zone", strings.Repeat("x", 300<<10)}}}},
	} {
		q.Members = []ViewMember{{Name: "t", Kind: "snapshot", Bucket: "lake", Prefix: "x"}}
		if _, err := s.ViewOpen(df205Req(q), nil); !errors.Is(err, errVolumeArgument) {
			t.Errorf("%.200v: %v", q.Select, err)
		}
	}
	for _, m := range []ViewMember{{Name: "t", Kind: "snapshot", Bucket: "lake", Select: &TableSelect{Where: "a=1"}}, {Name: "t", Kind: "volume", ID: df179Volume(t, s, 1<<20)}} {
		q := ViewRequest{Members: []ViewMember{m}}
		if m.Kind == "volume" {
			q.Select = map[string]TableSelect{"t": {Where: "zone = 'x'"}}
		}
		if _, err := s.ViewOpen(df205Req(q), nil); !errors.Is(err, errVolumeArgument) {
			t.Errorf("%+v: %v", m, err)
		}
	}
	if l := s.Views(nil); len(l) != 0 || len(df205Snaps(t, s)) != 0 {
		t.Fatalf("left behind: %v %v", l, df205Snaps(t, s))
	}
}

// df213Lie gives the file statistics of a column that its values contradict, or takes its order away.
func df213Lie(t *testing.T, b []byte, leaf int, fn func(st *tcFields)) []byte {
	t.Helper()
	m := df213Meta(t, b)
	for g := range m.groups {
		fn(m.groups[g].cols[leaf].stats)
	}
	foot := tcAppendFields(nil, m.meta)
	n := len(b) - 8 - int(binary.LittleEndian.Uint32(b[len(b)-8:]))
	return append(binary.LittleEndian.AppendUint32(append(slices.Clone(b[:n]), foot...), uint32(len(foot))), "PAR1"...)
}

// A footer that says something wrong loses no row, unless the request believes it, and is reported.
func TestDF213WrongStatistics(t *testing.T) {
	files, _ := df213Fixtures(t)
	s := df163Open(t, t.TempDir())
	b := files["part=new/i-plain.parquet"]
	m := df213Meta(t, b)
	leaf := slices.IndexFunc(m.selLeaves(), func(l selLeaf) bool { return l.name == "PULocationID" })
	key := func(v int64) []byte { return binary.LittleEndian.AppendUint32(nil, uint32(v)) }
	lie := df213Lie(t, b, leaf, func(st *tcFields) { st.set(6, tcBinary, key(1000)); st.set(5, tcBinary, key(2000)) })
	nulls := df213Lie(t, b, leaf, func(st *tcFields) { st.set(3, tcI64, int64(3)) })
	none := df213Lie(t, b, leaf, func(st *tcFields) { st.drop(6); st.drop(5); st.drop(2); st.drop(1) })
	df213Put(t, s, "lake", "", map[string][]byte{"lie/x": lie, "nulls/x": nulls, "none/x": none, "right/x": b})
	for _, x := range []struct {
		prefix, where string
		trust         bool
		kept, wrong   int
	}{
		{"lie", "PULocationID < 300", false, 2, 2}, {"lie", "PULocationID < 300", true, 0, 0}, {"lie", "PULocationID > 500", false, 0, 2}, {"lie", "PULocationID > 500", true, 2, 0},
		{"nulls", "PULocationID IS NULL", false, 0, 2}, {"nulls", "PULocationID IS NULL", true, 2, 0},
		{"none", "PULocationID > 500", true, 2, 0}, {"none", "PULocationID IS NULL", true, 0, 0}, {"none", "PULocationID > 500", false, 0, 0},
		{"right", "PULocationID > 500", true, 0, 0}, {"right", "PULocationID < 300", false, 2, 0},
	} {
		v := df213Open(t, s, "lake", x.prefix, TableSelect{Where: x.where, Statistics: x.trust})
		if r := v.Members[0].Selected; r.GroupsKept != x.kept || int(r.Wrong) != x.wrong || (r.WrongFile == "") != (x.wrong == 0) || x.trust && r.Facts != 0 {
			t.Errorf("%+v: %+v", x, r)
		}
		mustOK(t, s.ViewEnd(v.View, nil))
	}
	// Strings: older fields have no order that can be used, and a float's never excludes a NaN.
	text := files["part=new/i-plain.parquet"]
	flag := slices.IndexFunc(m.selLeaves(), func(l selLeaf) bool { return l.name == "store_and_fwd_flag" })
	old := df213Lie(t, text, flag, func(st *tcFields) {
		st.drop(6)
		st.drop(5)
		st.set(1, tcBinary, []byte("A"))
		st.set(2, tcBinary, []byte("A"))
	})
	df213Put(t, s, "lake", "", map[string][]byte{"old/x": old})
	fare := slices.IndexFunc(m.selLeaves(), func(l selLeaf) bool { return l.name == "fare_amount" })
	df213Put(t, s, "lake", "", map[string][]byte{"counted/x": df213Lie(t, b, fare, func(st *tcFields) { st.set(9, tcI64, int64(0)) })})
	if r := df213Open(t, s, "lake", "counted", TableSelect{Where: "fare_amount > 1000000", Statistics: true}).Members[0].Selected; r.GroupsKept != 0 {
		t.Errorf("a footer that counts no NaN: %+v", r)
	}
	for where, kept := range map[string]int{"store_and_fwd_flag = 'N'": 2, "fare_amount > 1000000": 2, "fare_amount < -1000000": 0} {
		v := df213Open(t, s, "lake", "old", TableSelect{Where: where, Statistics: true})
		if r := v.Members[0].Selected; r.GroupsKept != kept {
			t.Errorf("%s: %+v", where, r)
		}
	}
}

// Facts belong to bytes, not to files: a rewrite that keeps a column keeps its facts. They are bounded, and any damage to them costs time only.
func TestDF213FactsKept(t *testing.T) {
	limit := factsLogMax
	defer func() { factsLogMax = limit }()
	dir := t.TempDir()
	s := df163Open(t, dir)
	files, _ := df213Fixtures(t)
	b := files["part=old/a-nostats.parquet"]
	df213Put(t, s, "lake", "", map[string][]byte{"v1/x": b})
	look := func(prefix, where string, used, made int64) *TableSelected {
		t.Helper()
		v := df213Open(t, s, "lake", prefix, TableSelect{Where: where})
		mustOK(t, s.ViewEnd(v.View, nil))
		r := v.Members[0].Selected
		if r.Facts != used || r.Decoded != made || (r.DecodedBytes > 0) != (made > 0) {
			t.Fatalf("%s %s: %d facts, %d made, want %d, %d", prefix, where, r.Facts, r.Decoded, used, made)
		}
		return r
	}
	look("v1", "PULocationID > 0", 5, 5)
	look("v1", "PULocationID > 100000", 5, 0)
	look("v1", "PULocationID = 74", 5, 5) // now with a filter
	look("v1", "PULocationID = 75", 5, 0)
	look("v1", "PULocationID > 1", 5, 0)
	// A copy, and a rewrite by the server: a view of some row groups as a file of its own.
	df213Put(t, s, "lake", "", map[string][]byte{"v2/y": b})
	look("v2", "PULocationID = 74", 5, 0)

	mustOK(t, s.Close())
	s = df163Open(t, dir)
	look("v1", "PULocationID = 74", 5, 0)
	mustOK(t, s.Close())

	log := filepath.Join(dir, rgPlanCacheDir, factsFile)
	// Damage that still reads as facts is not taken for them.
	s = df163Open(t, dir)
	look("v1", "PULocationID > 100000", 5, 0)
	f, err := os.OpenFile(log, os.O_RDWR, 0)
	mustOK(t, err)
	for _, x := range s.facts.gen[0].at {
		var b [1]byte
		_, err := f.ReadAt(b[:], x[0]+x[1]-1) // of the last interval, or of the filter
		mustOK(t, err)
		b[0] ^= 0x40
		_, err = f.WriteAt(b[:], x[0]+x[1]-1)
		mustOK(t, err)
	}
	mustOK(t, f.Close())
	look("v1", "PULocationID > 100000", 5, 5)
	look("v1", "PULocationID = 74", 5, 5)
	mustOK(t, s.Close())
	whole, err := os.ReadFile(log)
	mustOK(t, err)
	rng := rand.New(rand.NewPCG(213, 3))
	want := ""
	for i := range 40 {
		x := slices.Clone(whole)
		switch i % 4 {
		case 0:
			x = x[:rng.IntN(len(x))]
		case 1:
			x[rng.IntN(len(x))] ^= byte(1 + rng.IntN(255))
		case 2:
			x = append(x, x[:rng.IntN(200)]...)
		case 3:
			clear(x[rng.IntN(len(x)):])
		}
		mustOK(t, os.WriteFile(log, x, 0o644))
		s = df163Open(t, dir)
		if i%5 == 1 { // damage under a process that runs
			mustOK(t, s.ViewEnd(df213Open(t, s, "lake", "v1", TableSelect{Where: "PULocationID = 74"}).View, nil))
			f, err := os.OpenFile(log, os.O_RDWR, 0)
			mustOK(t, err)
			_, err = f.WriteAt(bytes.Repeat([]byte{7}, 90), int64(rng.IntN(len(whole)/2)))
			mustOK(t, errors.Join(err, f.Close()))
		}
		v := df213Open(t, s, "lake", "v1", TableSelect{Where: "PULocationID = 74 OR fare_amount > 30"})
		r := v.Members[0].Selected
		if want == "" {
			want = r.Digest
		}
		if r.Digest != want || r.Facts < 5 {
			t.Fatalf("damage %d: %+v", i, r)
		}
		mustOK(t, s.ViewEnd(v.View, nil))
		look("v1", "PULocationID = 74", 5, 0) // whole again
		mustOK(t, s.Close())
	}

	// Without the directory, and with little room for it.
	mustOK(t, os.RemoveAll(filepath.Join(dir, rgPlanCacheDir)))
	factsLogMax = 4 << 10
	s = df163Open(t, dir)
	df213Put(t, s, "lake", "all/", files)
	for range 3 {
		for _, w := range []string{"PULocationID = 74", "fare_amount = 7", "trip_distance = 1.5", "lpep_pickup_datetime = '2023-01-30 10:00:00'"} {
			v := df213Open(t, s, "lake", "all", TableSelect{Where: w})
			mustOK(t, s.ViewEnd(v.View, nil))
		}
		used := int64(0)
		for _, n := range []string{factsFile, factsOldFile} {
			if fi, err := os.Stat(filepath.Join(dir, rgPlanCacheDir, n)); err == nil {
				used += fi.Size()
			}
		}
		if used == 0 || used > 2*factsLogMax {
			t.Fatalf("%d bytes of facts", used)
		}
	}
	// What is used stays when the files change places.
	factsLogMax = 12 << 10
	turns, last := 0, s.facts.gen[0].f
	for i, col := range []string{"VendorID", "fare_amount", "trip_distance", "payment_type", "store_and_fwd_flag"} {
		for j, more := range []string{"new IS NULL", "old IS NULL", "new = '1'", "old = '1'"} {
			dir, how, _ := strings.Cut(more, " ")
			v := df213Open(t, s, "lake", "v1", TableSelect{Where: "PULocationID > 74"})
			mustOK(t, s.ViewEnd(v.View, nil))
			if r := v.Members[0].Selected; i+j > 0 && r.Decoded > 0 {
				t.Fatalf("round %d: %+v", i, r)
			}
			mustOK(t, s.ViewEnd(df213Open(t, s, "lake", "all/part="+dir, TableSelect{Where: col + " " + how}).View, nil))
			if g := s.facts.gen[0].f; g != last {
				turns, last = turns+1, g
			}
		}
	}
	if turns < 4 {
		t.Fatalf("the files changed places %d times", turns)
	}
}

// A selection is of one state, shared, renewed, and the same after a restart; it cannot be read when it would be another.
func TestDF213Life(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	files, _ := df213Fixtures(t)
	df213Put(t, s, "lake", "t/", files)
	c := df145Serve(t, s)
	sel := TableSelect{Where: "fare_amount > 50 AND part = 'old'", Columns: []string{"fare_amount", "PULocationID"}}
	plain := ViewRequest{Members: []ViewMember{{Name: "t", Kind: "snapshot", Bucket: "lake", Prefix: "t"}}, MaxAge: 3600}
	raw := df205Open(t, s, nil, plain)
	v := df205Open(t, s, nil, ViewRequest{From: raw.View, Select: map[string]TableSelect{"t": sel}})
	mustOK(t, s.ViewEnd(raw.View, nil))
	if raw = df205Open(t, s, nil, plain); raw.Shared {
		t.Fatal("a view with a selection was shared for one without")
	}
	mustOK(t, s.ViewEnd(raw.View, nil))
	mustOK(t, s.ViewEnd(v.View, nil))
	raw = df205Open(t, s, nil, plain)
	v = df205Open(t, s, nil, ViewRequest{From: raw.View, Select: map[string]TableSelect{"t": sel}})
	if raw.Cut == v.Cut || raw.Members[0].Commitment != v.Members[0].Commitment {
		t.Fatalf("cuts %s, %s", raw.Cut, v.Cut)
	}
	want := df205All(t, c, v.View)
	if len(want) == 0 || len(want) >= len(files) {
		t.Fatalf("%d files", len(want))
	}
	for p := range files {
		mustOK(t, s.DeleteObject("lake", "t/"+p))
	}
	df205Same(t, "after the files are gone", df205All(t, c, v.View), want)

	// The same members and conditions share a selection; others do not; a view of the state can be given one, a view with a selection not another.
	df213Put(t, s, "lake", "t/", files)
	one := df213Open(t, s, "lake", "t", sel)
	again := df205Req(ViewRequest{MaxAge: 3600, Members: []ViewMember{{Name: "t", Kind: "snapshot", Bucket: "lake", Prefix: "t"}}, Select: map[string]TableSelect{"t": sel}})
	r, err := s.ViewOpen(again, nil)
	if err != nil || !r.Shared || r.Cut != one.Cut {
		t.Fatalf("%+v %v", r, err)
	}
	if s.views.m[r.View].by["t/"].open(); s.views.m[r.View].by["t/"].sel != s.views.m[one.View].by["t/"].sel {
		t.Fatal("the selection was made twice")
	}
	df205Same(t, "shared", df205All(t, c, r.View), df205All(t, c, one.View))
	mustOK(t, s.ViewEnd(one.View, nil))
	mustOK(t, s.ViewEnd(r.View, nil))
	again.View, again.Select = newUUIDv7(), map[string]TableSelect{"t": {Where: "fare_amount > 51"}}
	if r, err = s.ViewOpen(again, nil); err != nil || r.Shared {
		t.Fatalf("another selection was shared: %+v %v", r, err)
	}
	mustOK(t, s.ViewEnd(r.View, nil))
	r, err = s.ViewOpen(df205Req(ViewRequest{From: raw.View, Select: map[string]TableSelect{"t": sel}}), nil)
	if err != nil || r.Cut != v.Cut || r.Members[0].Selected.Digest != v.Members[0].Selected.Digest {
		t.Fatalf("%+v %v", r, err)
	}
	df205Same(t, "from a view of all", df205All(t, c, r.View), want)
	if _, err := s.ViewOpen(df205Req(ViewRequest{From: v.View, Select: map[string]TableSelect{"t": sel}}), nil); !errors.Is(err, errVolumeArgument) {
		t.Fatal(err)
	}
	same, err := s.ViewOpen(df205Req(ViewRequest{From: v.View}), nil)
	if err != nil || same.Cut != v.Cut {
		t.Fatalf("%+v %v", same, err)
	}
	for _, id := range []string{raw.View, r.View} {
		mustOK(t, s.ViewEnd(id, nil))
	}

	// S3 names, conditions and ranges; copies.
	p := slices.Sorted(maps.Keys(want))[0]
	etag, body, _ := strings.Cut(want[p], " ")
	get := func(h map[string]string) (int, string) {
		resp, b, err := c.signAndDo(t.Context(), http.MethodGet, syncObjectPath(v.Bucket, p), nil, h)
		mustOK(t, err)
		if got := strings.Trim(resp.Header.Get("Etag"), `"`); resp.StatusCode < 300 && got != etag {
			t.Fatalf("ETag %s, want %s", got, etag)
		}
		return resp.StatusCode, string(b)
	}
	for range 50 {
		lo := rand.IntN(len(body))
		hi := lo + rand.IntN(len(body)-lo)
		if code, b := get(map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, hi)}); code != 206 || b != body[lo:hi+1] {
			t.Fatalf("%d-%d: %d, %d bytes", lo, hi, code, len(b))
		}
	}
	if code, _ := get(map[string]string{"If-Match": `"` + strings.Repeat("0", 32) + `-1"`}); code != http.StatusPreconditionFailed {
		t.Fatal(code)
	}
	out := filepath.Join(t.TempDir(), "copy")
	_, err = viewCopy(c, v.View, out, nil, false, 2)
	mustOK(t, err)
	got := map[string]string{}
	mustOK(t, filepath.WalkDir(out, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, rerr := os.ReadFile(p)
			err, got[filepath.ToSlash(p[len(out)+1:])] = rerr, string(b)
		}
		return err
	}))
	for p, x := range want {
		if _, x, _ = strings.Cut(x, " "); got[p] != x {
			t.Fatalf("%s was copied wrong", p)
		}
	}
	if len(got) != len(want) {
		t.Fatal(len(got))
	}

	w := df150New(t, s)
	df150Put(t, w, "x", files["part=old/a-nostats.parquet"])
	df150Put(t, w, "y", files["part=new/i-plain.parquet"])
	tv := df205Open(t, s, nil, ViewRequest{Members: []ViewMember{{Name: "t", Kind: "tree", ID: df150Commit(t, w).Tree}}, Select: map[string]TableSelect{"t": {Where: "fare_amount > 90", Columns: []string{"VendorID"}}}})
	out = filepath.Join(t.TempDir(), "tree")
	_, err = viewCopy(c, tv.View, out, nil, false, 2)
	mustOK(t, err)
	for p, x := range df205All(t, c, tv.View) {
		b, err := os.ReadFile(filepath.Join(out, p))
		if _, x, _ = strings.Cut(x, " "); err != nil || string(b) != x || len(x) > 20000 {
			t.Fatalf("%s of a tree was copied wrong: %d bytes, %v", p, len(b), err)
		}
	}
	mustOK(t, s.ViewEnd(tv.View, nil))

	// Restarts, with and without facts.
	for i := range 2 {
		mustOK(t, s.Close())
		if i == 1 {
			mustOK(t, os.RemoveAll(filepath.Join(dir, rgPlanCacheDir)))
		}
		s = df163Open(t, dir)
		c = df145Serve(t, s)
		df205Same(t, "after a restart", df205All(t, c, v.View), want)
		if r, err := s.ViewRenew(v.View, nil); err != nil || r.Cut != v.Cut {
			t.Fatalf("%+v %v", r, err)
		}
	}
	mustOK(t, s.Close())
	file := filepath.Join(dir, viewsDir, v.View+".json")
	b, err := os.ReadFile(file)
	mustOK(t, err)
	if !bytes.Contains(b, []byte(`"version": 2`)) {
		t.Fatal("a build without selections would show all")
	}
	mustOK(t, os.WriteFile(file, bytes.ReplaceAll(b, []byte("fare_amount \\u003e 50 "), []byte("fare_amount \\u003e 95 ")), 0o644))
	s = df163Open(t, dir)
	c = df145Serve(t, s)
	c.Bucket = v.Bucket
	if _, err := listSourceObjects(c, ""); err == nil {
		t.Fatal("another selection is shown under the same view")
	}
	mustOK(t, s.ViewEnd(v.View, nil))
	mustOK(t, s.ViewEnd(same.View, nil))
	for _, x := range s.Views(nil) {
		mustOK(t, s.ViewEnd(x.View, nil))
	}
	if n := df205Snaps(t, s); len(n) != 0 {
		t.Fatal(n)
	}
}

// Content that cannot be read fails the opening, and leaves nothing.
func TestDF213Unreadable(t *testing.T) {
	g1CDCSpecific(t, "damage") // it removes a chunk that nothing else can make
	dir := t.TempDir()
	s := df163Open(t, dir)
	files, _ := df213Fixtures(t)
	b := files["part=old/a-nostats.parquet"]
	df213Put(t, s, "lake", "t/", map[string][]byte{"x": b, "y": files["part=new/e-polars.parquet"]})
	mustOK(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && (strings.Contains(p, "/chunks/") || strings.Contains(p, "/segments/")) {
			b, _ := os.ReadFile(p)
			for i := range b {
				b[i] ^= 0x55
			}
			err = os.WriteFile(p, b, 0o644)
		}
		return err
	}))
	_, err := s.ViewOpen(df205Req(ViewRequest{Members: []ViewMember{{Name: "t", Kind: "snapshot", Bucket: "lake", Prefix: "t"}}, Select: map[string]TableSelect{"t": {Where: "fare_amount > 50"}}}), nil)
	if err == nil {
		t.Fatal("unreadable content was judged")
	}
	if len(s.Views(nil)) != 0 || len(df205Snaps(t, s)) != 0 {
		t.Fatal("left behind")
	}
}

// Many at once, over shared facts, with maintenance.
func TestDF213Concurrent(t *testing.T) {
	limit := factsLogMax
	factsLogMax = 6 << 10 // so that the files change places
	defer func() { factsLogMax = limit }()
	s := df163Open(t, t.TempDir())
	files, x := df213Fixtures(t)
	df213Put(t, s, "lake", "t/", files)
	c := df145Serve(t, s)
	want := map[string]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for w := range 6 {
		wg.Go(func() {
			for i := range 24 {
				q := x.Conditions[(i*7+w%3)%40]
				v, err := s.ViewOpen(df205Req(ViewRequest{Members: []ViewMember{{Name: "t", Kind: "snapshot", Bucket: "lake", Prefix: "t"}}, Select: map[string]TableSelect{"t": {Where: q.Where}}}), nil)
				if err != nil {
					t.Error(err)
					return
				}
				d := v.Members[0].Selected.Digest
				mu.Lock()
				if old := want[q.Where]; old != "" && old != d {
					t.Errorf("%s: two answers", q.Where)
				}
				want[q.Where] = d
				mu.Unlock()
				if i%5 == 0 {
					df205All(t, c, v.View)
				}
				if i%8 == 0 && w == 0 {
					if err := df205Maintain(s); err != nil {
						t.Error(err)
					}
				}
				if err := s.ViewEnd(v.View, nil); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
}

func FuzzDF213Chunk(f *testing.F) {
	files, _ := df213Fixtures(f)
	for _, b := range files {
		m := df213Meta(f, b)
		for i, l := range m.selLeaves() {
			c := &m.groups[0].cols[i]
			f.Add(b[c.off:][:c.size], c.codec, c.values, byte(l.t.phys), byte(l.t.tlen), byte(l.t.maxDef), l.t.class)
		}
	}
	f.Fuzz(func(t *testing.T, b []byte, codec, values int64, phys, tlen, def, class byte) {
		ty := &selType{phys: int(phys % 8), tlen: int(tlen), maxDef: int(def % 8), class: class}
		if !slices.Contains([]byte("iufb"), class) || (class == 'b') != (ty.phys == repPQTByteArr) && class != 'i' || (class == 'f') != (ty.phys == repPQTFloat || ty.phys == repPQTDouble) ||
			ty.phys == repPQTFixedLen && tlen == 0 || values < 0 || values > 1<<22 || len(b) > 1<<18 {
			return
		}
		x, err := pqChunkFacts(bufio.NewReader(bytes.NewReader(b)), int64(len(b)), codec, values, ty, true)
		if err != nil {
			if !errors.Is(err, errFacts) {
				t.Fatal(err)
			}
			return
		}
		if x.n != values || x.nulls < 0 || x.nulls+x.nans > x.n {
			t.Fatalf("%+v", x)
		}
		if y, ok := decodeFacts(x.encode()); !ok || !bytes.Equal(y.encode(), x.encode()) {
			t.Fatal("stored facts differ")
		}
	})
}

func FuzzDF213Condition(f *testing.F) {
	_, x := df213Fixtures(f)
	for _, q := range x.Conditions {
		f.Add(q.Where, []byte("2024-01-01"))
	}
	types := []selType{{phys: repPQTInt64, class: 'i'}, {phys: repPQTInt64, class: 'u'}, {phys: repPQTFloat, class: 'f'}, {phys: repPQTByteArr, class: 'b'}, {phys: repPQTInt32, class: 'i', time: true, scale: big.NewRat(1, 86400)},
		{phys: repPQTFixedLen, tlen: 16, class: 'i', exact: true, scale: pow10(38)}, {phys: repPQTBoolean, class: 'i', bool: true}}
	f.Fuzz(func(t *testing.T, where string, v []byte) {
		n, err := selParse(where)
		if err != nil {
			return
		}
		n.columns(nil)
		var walk func(n *selNode)
		walk = func(n *selNode) {
			for i := range types {
				if r, ok := types[i].bind(n.lo, n.hi); ok && r.point() && types[i].class != 'b' && !(&colFacts{class: types[i].class, n: 1, iv: []selIv{{r.a, r.a}}}).may(&r) {
					t.Fatal("a point does not match itself")
				}
			}
			pathMay(string(v), n.lo, n.hi)
			for _, k := range n.kids {
				walk(k)
			}
		}
		walk(n)
	})
}

func FuzzDF213Facts(f *testing.F) {
	f.Add((&colFacts{class: 'i', n: 3, nulls: 1, iv: []selIv{{1, 2}}, bloom: make([]uint32, 8)}).encode())
	f.Add((&colFacts{class: 'b', n: 3, lo: []byte("a"), hi: []byte("b"), one: true}).encode())
	f.Fuzz(func(t *testing.T, b []byte) {
		if x, ok := decodeFacts(b); ok {
			for _, r := range []selRange{{a: 5, b: 5}, {a: 1, b: 0}, {lo: []byte("x"), hiOpen: true}} {
				x.may(&r)
				x.only(&r)
			}
		}
	})
}
