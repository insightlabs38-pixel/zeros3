package main

// DF270: documents changed in parts (section 16zz32). The oracle is a tree of Go maps and slices of this file, which knows RFC 6901 and 6902
// from their text and nothing of segments, groups or places in text; testdata comes from an oracle in Python (testing-harnesses DF270
// code/oracle.py), itself compared with jsonpatch, rfc8785 and the public suite of JSON Patch.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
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

// df270Obj is an object, *[]any an array, a string the canonical text of anything else.
type df270Obj map[string]any

func df270Text(v any) []byte {
	switch v := v.(type) {
	case df270Obj:
		ks := make([]string, 0, len(v))
		for k := range v {
			ks = append(ks, k)
		}
		slices.SortFunc(ks, func(a, b string) int { return slices.Compare(df270UTF16(a), df270UTF16(b)) })
		b := []byte{'{'}
		for i, k := range ks {
			if i > 0 {
				b = append(b, ',')
			}
			b = append(append(append(b, df270Quote(k)...), ':'), df270Text(v[k])...)
		}
		return append(b, '}')
	case *[]any:
		b := []byte{'['}
		for i, x := range *v {
			if i > 0 {
				b = append(b, ',')
			}
			b = append(b, df270Text(x)...)
		}
		return append(b, ']')
	}
	return []byte(v.(string))
}

func df270UTF16(s string) (out []uint16) {
	for _, r := range s {
		if r >= 0x10000 {
			out = append(out, uint16(0xd800+(r-0x10000)>>10), uint16(0xdc00+(r-0x10000)&0x3ff))
		} else {
			out = append(out, uint16(r))
		}
	}
	return out
}

func df270Quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteString("\\" + string(r))
		case r == '\n':
			b.WriteString("\\n")
		case r < ' ':
			fmt.Fprintf(&b, "\\u%04x", r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String() + `"`
}

func df270Clone(v any) any {
	switch v := v.(type) {
	case df270Obj:
		o := df270Obj{}
		for k, x := range v {
			o[k] = df270Clone(x)
		}
		return o
	case *[]any:
		a := make([]any, 0, len(*v))
		for _, x := range *v {
			a = append(a, df270Clone(x))
		}
		return &a
	}
	return v
}

var df270Names = []string{"", "a", "b", "ab", "a/b", "~", "~1", "é", "\U0001F600", "\uf000", "q\"x", "line\n", "zz", strings.Repeat("k", 70), strings.Repeat("k", 70) + "2",
	strings.Repeat("k", 64), strings.Repeat("ü\\", 300)}

func df270Gen(r *rand.Rand, depth, wide int) any {
	switch k := r.IntN(10); {
	case k < 3 && depth > 0:
		o := df270Obj{}
		for range r.IntN(wide) {
			n := df270Names[r.IntN(len(df270Names))]
			if r.IntN(2) == 0 {
				n = fmt.Sprintf("m%d", r.IntN(1000))
			}
			o[n] = df270Gen(r, depth-1, wide)
		}
		return o
	case k < 6 && depth > 0:
		a := []any{}
		for range r.IntN(wide + 2) {
			a = append(a, df270Gen(r, depth-1, wide))
		}
		return &a
	case k < 7:
		return []string{"null", "true", "false", "0", "-1.5"}[r.IntN(5)]
	case k < 8:
		return strconv.Itoa(r.IntN(100000))
	}
	n := r.IntN(12)
	if r.IntN(15) == 0 {
		n = r.IntN(900)
	}
	var b strings.Builder
	for range n {
		b.WriteString([]string{"x", "y", "\"", "\\", "\x01", "ü", "\U0001F600", "{", "]", ",", ":"}[r.IntN(11)])
	}
	return df270Quote(b.String())
}

func df270Step(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1")
}

// df270Place is a value in the oracle, with what it is in.
type df270Place struct {
	path string
	in   any
	name string
	at   int
	val  any
}

func df270Places(v any) (l []df270Place) {
	var walk func(p df270Place)
	walk = func(p df270Place) {
		l = append(l, p)
		switch v := p.val.(type) {
		case df270Obj:
			ks := make([]string, 0, len(v))
			for k := range v {
				ks = append(ks, k)
			}
			slices.Sort(ks)
			for _, k := range ks {
				walk(df270Place{p.path + "/" + df270Step(k), v, k, 0, v[k]})
			}
		case *[]any:
			for i, x := range *v {
				walk(df270Place{p.path + "/" + strconv.Itoa(i), v, "", i, x})
			}
		}
	}
	walk(df270Place{val: v})
	return l
}

func (p *df270Place) set(v any) {
	if o, ok := p.in.(df270Obj); ok {
		o[p.name] = v
	} else {
		(*p.in.(*[]any))[p.at] = v
	}
}

func (p *df270Place) remove() {
	if o, ok := p.in.(df270Obj); ok {
		delete(o, p.name)
	} else {
		a := p.in.(*[]any)
		*a = slices.Delete(*a, p.at, p.at+1)
	}
}

// df270Op makes an operation that works on the document *m and does it there.
func df270Op(r *rand.Rand, m *any) string {
	places := df270Places(*m)
	p := places[r.IntN(len(places))]
	js := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	val := df270Gen(r, r.IntN(3), 5)
	add := func(v any) (path string, ok bool) {
		switch x := p.val.(type) {
		case df270Obj:
			k := df270Names[r.IntN(len(df270Names))]
			if r.IntN(2) == 0 {
				k = fmt.Sprintf("m%d", r.IntN(1000))
			}
			x[k] = v
			return p.path + "/" + df270Step(k), true
		case *[]any:
			n := r.IntN(len(*x) + 1)
			*x = slices.Insert(*x, n, v)
			if n == len(*x)-1 && r.IntN(2) == 0 {
				return p.path + "/-", true
			}
			return p.path + "/" + strconv.Itoa(n), true
		}
		return "", false
	}
	switch op := r.IntN(9); {
	case op == 0 && p.path != "":
		p.remove()
		return fmt.Sprintf(`{"op":"remove","path":%s}`, js(p.path))
	case op == 1 && p.path != "":
		p.set(val)
		return fmt.Sprintf(`{"op":"replace","path":%s,"value":%s}`, js(p.path), df270Text(val))
	case op == 2:
		return fmt.Sprintf(`{"op":"test","path":%s,"value":%s}`, js(p.path), df270Text(p.val))
	case op == 3:
		from := places[r.IntN(len(places))]
		if len(df270Text(from.val)) < 5000 {
			if at, ok := add(df270Clone(from.val)); ok {
				return fmt.Sprintf(`{"op":"copy","from":%s,"path":%s}`, js(from.path), js(at))
			}
		}
	case op == 4 && p.path != "":
		from := p
		from.remove()
		places = df270Places(*m)
		p = places[r.IntN(len(places))]
		if at, ok := add(from.val); ok && strings.HasPrefix(at, from.path+"/") { // another place than the one that went, but a move may not say so
			return fmt.Sprintf(`{"op":"remove","path":%s},{"op":"add","path":%s,"value":%s}`, js(from.path), js(at), df270Text(from.val))
		} else if ok {
			return fmt.Sprintf(`{"op":"move","from":%s,"path":%s}`, js(from.path), js(at))
		}
		return fmt.Sprintf(`{"op":"remove","path":%s}`, js(from.path))
	case op == 5:
		if a, ok := p.val.(*[]any); ok {
			at := r.IntN(len(*a) + 1)
			n := r.IntN(len(*a) - at + 1)
			in := []any{}
			for range r.IntN(4) {
				in = append(in, df270Gen(r, 1, 3))
			}
			*a = slices.Replace(*a, at, at+n, in...)
			return fmt.Sprintf(`{"op":"splice","path":%s,"remove":%d,"insert":%s}`, js(p.path+"/"+strconv.Itoa(at)), n, df270Text(&in))
		}
	}
	if at, ok := add(val); ok {
		return fmt.Sprintf(`{"op":"add","path":%s,"value":%s}`, js(at), df270Text(val))
	}
	return fmt.Sprintf(`{"op":"absent","path":%s}`, js(p.path+"/no/such"))
}

// df270Small makes segments, groups and plain values small, so that little text has many.
func df270Small(t testing.TB) {
	a, b, c, d, e, f := sdSegment, sdGroup, sdDirect, sdStrRun, sdPieceMax, sdocPlain
	t.Cleanup(func() { sdSegment, sdGroup, sdDirect, sdStrRun, sdPieceMax, sdocPlain = a, b, c, d, e, f })
	sdSegment, sdGroup, sdDirect, sdStrRun, sdPieceMax, sdocPlain = 48, 12, 2, 20, 700, 200
}

func df270Same(t *testing.T, s *Store, id string, gen uint64, m map[string]any) {
	t.Helper()
	rd := must2(s.RecordsOpen(id, gen))
	defer rd.Close()
	if rd.root.Records != int64(len(m)) {
		t.Fatalf("generation %d has %d records, %d are expected", gen, rd.root.Records, len(m))
	}
	size := int64(0)
	for k, v := range m {
		want := df270Text(v)
		size += int64(len(want))
		b, ok, err := rd.Get(k)
		if err != nil || !ok || !bytes.Equal(b, want) {
			t.Fatalf("generation %d, %q: %v\n%s\n%s", gen, k, err, b, want)
		}
	}
	if rd.root.ValueBytes != size {
		t.Fatalf("generation %d counts %d bytes of %d", gen, rd.root.ValueBytes, size)
	}
}

// Documents under random patches: every generation has what the oracle has, whatever came after it; the map is that of a collection that was
// written at once; what gc leaves is enough, and nothing too much; exports, all and from a base, bring the same commitments elsewhere.
func TestDF270Model(t *testing.T) {
	df270Small(t)
	for seed := range uint64(6) {
		r := rand.New(rand.NewPCG(270, seed))
		dir := t.TempDir()
		s := must2(OpenStore(dir))
		id := must2(s.RecordsCreate("")).ID
		m := map[string]any{}
		b := JSONBatch{}
		for i := range 8 {
			k := fmt.Sprintf("doc%d", i)
			m[k] = df270Gen(r, 2+i%5, 6)
			b.Docs = append(b.Docs, JSONEdit{Key: k, Put: df270Text(m[k])})
		}
		must2(s.JSONCommit(t.Context(), id, &b))
		past := map[uint64]map[string]any{2: m}
		for gen := uint64(3); gen < 28; gen++ {
			n := map[string]any{}
			for k, v := range m {
				n[k] = df270Clone(v)
			}
			b := JSONBatch{Expect: gen - 1}
			for _, i := range r.Perm(8)[:1+r.IntN(3)] {
				k := fmt.Sprintf("doc%d", i)
				v := n[k]
				var l []string
				for range 1 + r.IntN(6) {
					l = append(l, df270Op(r, &v))
				}
				if n[k] = v; len(df270Text(v)) > 40<<10 {
					n[k] = df270Gen(r, 4, 6)
					b.Docs = append(b.Docs, JSONEdit{Key: k, Put: df270Text(n[k])})
					continue
				}
				b.Docs = append(b.Docs, JSONEdit{Key: k, Patch: json.RawMessage("[" + strings.Join(l, ",") + "]")})
			}
			// what stays as it was may leave no new generation; a record beside makes one
			n["beside"] = strconv.Itoa(int(gen))
			b.Ops = []RecordOp{{Op: "put", Key: "beside", Value: []byte(n["beside"].(string))}}
			res, err := s.JSONCommit(t.Context(), id, &b)
			if err != nil {
				t.Fatalf("seed %d generation %d: %v", seed, gen, err)
			}
			if res.Root.Gen != gen {
				t.Fatalf("generation %d, not %d", res.Root.Gen, gen)
			}
			rd := must2(s.RecordsOpen(id, 0))
			for i, e := range b.Docs { // parts at paths, and versions
				ps := df270Places(n[e.Key])
				for range 4 {
					p := ps[r.IntN(len(ps))]
					got, err := rd.JSONGet(e.Key, p.path)
					if err != nil || !bytes.Equal(got.Value, df270Text(p.val)) || got.Version != res.Docs[i].Version {
						t.Fatalf("seed %d: %q at %q: %v %+v", seed, e.Key, p.path, err, got)
					}
				}
			}
			rd.Close()
			m, past[gen] = n, n
			df270Same(t, s, id, 0, m)
			if gen%8 == 0 {
				s.Close()
				must2(gcCollect(dir, true))
				s = must2(OpenStore(dir))
			}
		}
		other := must2(OpenStore(t.TempDir()))
		once := JSONBatch{}
		for k, v := range m {
			once.Docs = append(once.Docs, JSONEdit{Key: k, Put: df270Text(v)})
		}
		oid := must2(other.RecordsCreate("")).ID
		if a, b := must2(other.JSONCommit(t.Context(), oid, &once)).Root, must2(s.RecordsRootAt(id, 0)); a.Contents() != b.Contents() {
			t.Fatalf("seed %d: the map depends on how the documents came to be", seed)
		}
		var whole, half, rest bytes.Buffer
		must2(s.RecordsExport(&whole, id, 0, 0))
		must2(s.RecordsExport(&half, id, 0, 15))
		must2(s.RecordsExport(&rest, id, 15, 0))
		if rest.Len() > whole.Len()*3/4 {
			t.Errorf("seed %d: from generation 15 on %d bytes, all %d", seed, rest.Len(), whole.Len())
		}
		for _, files := range [][][]byte{{whole.Bytes()}, {half.Bytes(), rest.Bytes()}} {
			d := must2(OpenStore(t.TempDir()))
			for _, f := range files {
				must2(d.RecordsImport(bytes.NewReader(f), false))
			}
			if a, b := must2(d.RecordsRootAt(id, 0)), must2(s.RecordsRootAt(id, 0)); a.Commitment() != b.Commitment() {
				t.Fatal("an import has another commitment")
			}
			if v := must2(d.Verify(true)); !v.OK() || v.UnreachableChunks != 0 {
				t.Fatalf("after an import: %+v", v)
			}
			if !d.hasFeature(sdocFeature) {
				t.Fatal("the store does not say that it has structured documents")
			}
			d.Close()
		}
		other.Close()
		for _, g := range must2(s.RecordsGenerations(id))[1:] {
			df270Same(t, s, id, g, past[g])
			if g%9 == 0 {
				if c := must2(s.JSONCheck(t.Context(), id, g)); c.Structured == 0 || c.Structured+c.Canonical != c.Root.Records {
					t.Fatalf("check: %+v", c)
				}
			}
		}
		must2(s.RecordsRetain(id, 2))
		s.Close()
		must2(gcCollect(dir, true))
		s = must2(OpenStore(dir))
		df270Same(t, s, id, 0, m)
		if v := must2(s.Verify(true)); !v.OK() || v.UnreachableChunks != 0 {
			t.Fatalf("verify: %+v", v)
		}
		s.Close()
		must2(repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true})) // only what is named goes along
		s = must2(OpenStore(dir))
		df270Same(t, s, id, 0, m)
		s.Close()
	}
}

// Shapes that random documents do not have: the same element many times, long strings and long names, and little that is left of much.
func TestDF270Shapes(t *testing.T) {
	df270Small(t)
	store := map[[32]byte]any{}
	cut := func(v any) []sdPart { l, _ := df270Parts(sdText(df270Text(v)), store); return l }
	flat := func(l []sdPart) (out []sdPart) {
		for i := range l {
			if g := &l[i]; g.segs > 0 {
				x := must2(sdParseNode(store[g.sum].([]byte), g))
				if len(x) > 4*sdGroup || len(x) < sdGroup/4 && i < len(l)-1 {
					t.Errorf("a group of %d segments", len(x))
				}
				out = append(out, x...)
			} else {
				out = append(out, *g)
			}
		}
		for i, x := range out {
			if x.n > int64(4*sdSegment+700) || x.n < int64(sdSegment/4) && i < len(out)-1 { // a name of 600 bytes may be cut, a number not
				t.Errorf("a segment of %d bytes", x.n)
			}
		}
		return out
	}
	same := []any{}
	for range 20000 {
		same = append(same, df270Obj{"a": "1", "b": "[]"})
	}
	long := strings.Repeat("0123 \x01\\\n\"é\U0001F600", 3000)
	r := rand.New(rand.NewPCG(2, 270))
	var chance strings.Builder
	for range 20000 {
		chance.WriteRune([]rune("abcdefgh \"\\é\x01\U0001F600")[r.IntN(14)])
	}
	text := df270Obj{"m": df270Quote(chance.String()), "p": df270Quote(long), strings.Repeat("n", 3000) + "1": `"zzz"`, strings.Repeat("n", 3000) + "2": "2", "o": df270Obj{strings.Repeat("ü\"", 700): "true"}}
	for name, v := range map[string]any{"same": df270Obj{"l": &same}, "text": text} {
		doc := df270Text(v)
		l := cut(v)
		whole := map[[32]byte]bool{}
		for _, x := range flat(l) {
			whole[x.sum] = true
		}
		d := df270Open(l, store)
		mustOK(t, d.add("/a", []byte(`{"first":[1,2,3]}`)))
		if d.read > int64(20*sdSegment) {
			t.Errorf("%s: %d bytes read to put something before %d", name, d.read, len(doc))
		}
		now, _ := df270Parts(d, store)
		n := 0
		for _, x := range flat(now) {
			n += b2i(!whole[x.sum])
			whole[x.sum] = true
		}
		if n > map[string]int{"same": 6, "text": 30}[name] { // text that repeats itself has no place to cut but by length; its segments are few all the same
			t.Errorf("%s: %d new segments for a member at the front", name, n)
		}
		mustOK(t, d.remove("/a"))
		if back, _ := df270Parts(d, store); !slices.Equal(back, l) {
			t.Errorf("%s: there and back", name)
		}
		if name == "text" {
			for _, p := range df270Places(v) {
				if got, err := df270Open(l, store).get(p.path); err != nil || !bytes.Equal(got, df270Text(p.val)) {
					t.Errorf("%.60s: %v", p.path, err)
				}
			}
			if _, err := df270Open(l, store).get("/" + strings.Repeat("n", 3000) + "15"); !errors.Is(err, errSdocPath) {
				t.Errorf("a name between two: %v", err)
			}
		}
	}
	// The end of a long name, a text that orders after what is looked for, and that, in one segment.
	for n := range 64 {
		v := df270Obj{"a": df270Quote(strings.ToValidUTF8(chance.String()[:400], "")), strings.Repeat("n", 500+n): `"zzz"`, "o": "1", "p": "2"} // what begins the document is not passed over
		if got, err := df270Open(cut(v), store).get("/o"); err != nil || string(got) != "1" {
			t.Fatalf("behind a name of %d bytes: %s %v", 500+n, got, err)
		}
	}
	some := same[:2000]
	// What is left of much is what it would be by itself, with groups or without.
	for n := range 80 {
		rest := []any{}
		for i := range n {
			rest = append(rest, strconv.Itoa(100000+i))
		}
		v := df270Obj{"much": &some, "x": &rest}
		d := df270Open(cut(v), store)
		mustOK(t, d.remove("/much"))
		delete(v, "much")
		if l, _ := df270Parts(d, store); !slices.Equal(l, cut(v)) {
			t.Fatalf("%d numbers left: %d parts, %d by themselves", n, len(l), len(cut(v)))
		}
	}
	// A path that goes on where the last one led, after it was changed there.
	for _, c := range [][3]string{
		{`{"o":{"k":{"x":1},"l":{"x":2}}}`, `[{"op":"remove","path":"/o/k"},{"op":"absent","path":"/o/k/x"},{"op":"absent","path":"/o/k"}]`, `{"o":{"l":{"x":2}}}`},
		{`{"o":{"k":{"x":1},"l":{"x":2}}}`, `[{"op":"test","path":"/o/k/x","value":1},{"op":"move","from":"/o/k","path":"/a"},{"op":"add","path":"/o/l/y","value":3}]`, `{"a":{"x":1},"o":{"l":{"x":2,"y":3}}}`},
		{`[[1,2],[3,4]]`, `[{"op":"test","path":"/0/1","value":2},{"op":"remove","path":"/0"},{"op":"test","path":"/0/1","value":4},{"op":"add","path":"/0","value":[5,6]},{"op":"test","path":"/0/1","value":6},{"op":"test","path":"/1/1","value":4}]`, `[[5,6],[3,4]]`},
		{`{"a":{"b":[1]}}`, `[{"op":"add","path":"/a/b/0","value":0},{"op":"replace","path":"/a","value":{"b":[7,8]}},{"op":"add","path":"/a/b/2","value":9},{"op":"replace","path":"","value":{"a":{"b":[]}}},{"op":"add","path":"/a/b/-","value":1}]`, `{"a":{"b":[1]}}`},
	} {
		d := sdText([]byte(c[0]))
		for i, o := range must2(sdOps([]byte(c[1]))) {
			if err := d.do(&o, recMaxValue); err != nil {
				t.Errorf("%s: operation %d: %v", c[0], i, err)
			}
		}
		if got := d.text(sdAt{}, sdAt{len(d.p), 0}); string(got) != c[2] {
			t.Errorf("%s %s: %s", c[0], c[1], got)
		}
	}
	// Whichever read fails, the operation fails with it, or needed none of it.
	lost := errors.New("lost")
	l := cut(df270Obj{"l": &some, "o": text, "z": "1"})
	for _, patch := range []string{`[{"op":"remove","path":"/o"}]`, `[{"op":"remove","path":"/l/1999"}]`, `[{"op":"move","from":"/o/o","path":"/a"}]`, `[{"op":"copy","from":"/l/700","path":"/l/3/c"}]`,
		`[{"op":"splice","path":"/l/300","remove":900,"insert":[1]},{"op":"add","path":"/l/-","value":1}]`, `[{"op":"test","path":"/z","value":1},{"op":"replace","path":"/l","value":[]}]`} {
		ops := must2(sdOps([]byte(patch)))
		for fail := 1; ; fail++ {
			n := 0
			d := df270Open(l, store)
			segment, group := d.segment, d.group
			d.segment = func(p *sdPart) ([]byte, error) {
				if n++; n == fail {
					return nil, lost
				}
				return segment(p)
			}
			d.group = func(p *sdPart) ([]sdPart, error) {
				if n++; n == fail {
					return nil, lost
				}
				return group(p)
			}
			var err error
			for i := 0; i < len(ops) && err == nil; i++ {
				err = d.do(&ops[i], recMaxValue)
			}
			if err == nil {
				_, err = d.parts(func(b []byte) ([32]byte, error) { return sha256.Sum256(b), nil }, func(l []sdPart) ([32]byte, uint32, error) { return [32]byte{}, 1, nil })
			}
			if n < fail {
				mustOK(t, err)
				break
			}
			if !errors.Is(err, lost) {
				t.Fatalf("%s: read %d fails: %v", patch, fail, err)
			}
		}
	}
	// A place that is remembered moves when the groups before it are opened, as by one who reads everything.
	first := df270Open(cut(df270Obj{"l": &some, "z": df270Obj{"a": "1", "b": df270Obj{"c": "2"}}}), store)
	for i, o := range must2(sdOps([]byte(`[{"op":"test","path":"/z/b/c","value":2},{"op":"copy","from":"","path":"/z/b/d"},{"op":"test","path":"/z/b/c","value":2},{"op":"test","path":"/z/b/d/z/a","value":1}]`))) {
		if err := first.do(&o, recMaxValue); err != nil {
			t.Fatalf("operation %d: %v", i, err)
		}
	}
	// Rows that are not of the one form, or that do not add up.
	v := recVal{size: int64(len(df270Text(text))), parts: cut(text)}
	if got, err := recDecode(v.encode()); err != nil || !slices.Equal(got.parts, v.parts) || got.size != v.size {
		t.Fatalf("a row: %v", err)
	}
	for name, change := range map[string]func(v *recVal){
		"size": func(v *recVal) { v.size++ }, "open": func(v *recVal) { v.parts[0].open++ }, "closed": func(v *recVal) { v.parts[len(v.parts)-1].up++ },
		"begins inside": func(v *recVal) { v.parts[0].mid = true }, "one less": func(v *recVal) { v.size -= v.parts[0].n; v.parts = v.parts[1:] },
		"few in groups": func(v *recVal) {
			for i := range v.parts {
				v.parts[i].segs = 0
			}
		},
	} {
		x := recVal{size: v.size, parts: slices.Clone(v.parts)}
		change(&x)
		if _, err := recDecode(x.encode()); !errors.Is(err, errRecordsNode) {
			t.Errorf("a row with %s changed is taken: %v", name, err)
		}
	}
}

func df270Open(l []sdPart, store map[[32]byte]any) *sdDoc {
	return sdOpen(l, func(p *sdPart) ([]byte, error) { return store[p.sum].([]byte), nil },
		func(p *sdPart) ([]sdPart, error) { return sdParseNode(store[p.sum].([]byte), p) })
}

// Cases of the oracle in Python (documents and patches with what has to come of them), and what makes one document of the other.
func TestDF270Oracle(t *testing.T) {
	for _, small := range []bool{false, true} {
		t.Run(fmt.Sprint(small), func(t *testing.T) {
			if small {
				df270Small(t)
			}
			n := 0
			for _, line := range bytes.Split(must2(os.ReadFile("testdata/df270_cases.jsonl")), []byte("\n")) {
				if len(line) == 0 {
					continue
				}
				var c struct {
					Doc, Patch, Merge string
					Want              *string
				}
				mustOK(t, json.Unmarshal(line, &c))
				n++
				doc := must2(sdCanonical([]byte(c.Doc)))
				do := func(l []sdOp, merge []byte) ([]byte, error) {
					store := map[[32]byte]any{}
					d := df270Stored(t, doc, store)
					if merge != nil {
						if err := d.merge("", merge, recMaxValue); err != nil {
							return nil, err
						}
					}
					for i := range l {
						if err := d.do(&l[i], recMaxValue); err != nil {
							return nil, err
						}
					}
					parts, groups := df270Parts(d, store)
					got := d.text(sdAt{}, sdAt{len(d.p), 0})
					again, _ := df270Parts(sdText(got), map[[32]byte]any{})
					if !slices.Equal(parts, again) {
						t.Fatalf("case %d: the parts depend on the edits (%d groups)", n, groups)
					}
					return got, d.err
				}
				var got []byte
				var err error
				if c.Merge != "" {
					got, err = do(nil, must2(sdCanonical([]byte(c.Merge))))
				} else if l, lerr := sdOps([]byte(c.Patch)); lerr != nil {
					err = lerr
				} else {
					got, err = do(l, nil)
				}
				if (err != nil) != (c.Want == nil) || err == nil && string(got) != *c.Want {
					t.Fatalf("case %d: %s\n%s%s\n got %s %v\nwant %v", n, doc, c.Patch, c.Merge, got, err, c.Want)
				}
				var pure []byte
				var perr error
				if c.Merge != "" {
					pure, perr = JSONMergePatch([]byte(c.Doc), []byte(c.Merge), false)
				} else {
					pure, _, perr = JSONPatch([]byte(c.Doc), []byte(c.Patch), false)
				}
				if (perr != nil) != (err != nil) || !bytes.Equal(pure, got) {
					t.Fatalf("case %d: by text alone %s %v", n, pure, perr)
				}
				if err != nil {
					continue
				}
				l := sdDiff(nil, "", doc, got)
				back, err := do(must2(sdOps(sdPatchJSON(l))), nil)
				if err != nil || !bytes.Equal(back, got) {
					t.Fatalf("case %d: the difference %s makes %s (%v) of %s, not %s", n, sdPatchJSON(l), back, err, doc, got)
				}
			}
			if n < 250 {
				t.Fatalf("%d cases", n)
			}
		})
	}
}

func df270Parts(d *sdDoc, store map[[32]byte]any) (l []sdPart, groups int) {
	l, err := d.parts(func(b []byte) ([32]byte, error) {
		sum := sha256.Sum256(b)
		store[sum] = bytes.Clone(b)
		return sum, nil
	}, func(l []sdPart) ([32]byte, uint32, error) {
		b := sdNode(l)
		sum := sha256.Sum256(b)
		store[sum], groups = b, groups+1
		return sum, uint32(len(b)), nil
	})
	if err != nil {
		panic(err)
	}
	return l, groups
}

func df270Stored(t *testing.T, doc []byte, store map[[32]byte]any) *sdDoc {
	l, _ := df270Parts(sdText(doc), store)
	return df270Open(l, store)
}

func TestDF270Canonical(t *testing.T) {
	for in, want := range map[string]string{
		" { \"b\" : 1 , \"a\" : [ ] } ": `{"a":[],"b":1}`, `"\u0041\/\u001F\u007f\ud83d\ude00\b"`: "\"A/\\u001f\x7f\U0001F600\\b\"",
		`{"\ufb33":1,"\ud83d\ude00":2,"1":3,"\r":4,"\u00f6":5,"\u20ac":6,"\u0080":7}`: "{\"\\r\":4,\"1\":3,\"\u0080\":7,\"ö\":5,\"€\":6,\"\U0001F600\":2,\"\ufb33\":1}", // RFC 8785, 3.2.3
		"1.0": "1", "-0": "0", "0e9": "0", "1e2": "100", "1E21": "1e+21", "123e18": "123000000000000000000", "0.000001": "0.000001", "1e-7": "1e-7", "-12.50e-3": "-0.0125",
		"333333333.33333329": "333333333.33333329", "1e400": "1e+400", "100000000000000000000000.5": "1.000000000000000000000005e+23", "9007199254740993": "9007199254740993",
		"[1,\n2]": "[1,2]", "null": "null", `{"a":{"a":{}}}`: `{"a":{"a":{}}}`,
	} {
		if got, err := sdCanonical([]byte(in)); err != nil || string(got) != want {
			t.Errorf("%s: %s %v, not %s", in, got, err, want)
		}
	}
	deep := strings.Repeat("[", sdMaxDepth) + strings.Repeat("]", sdMaxDepth)
	must2(sdCanonical([]byte(deep)))
	for _, in := range []string{"", " ", "{", "[1,]", `{"a":1,}`, `{"a":1,"a":2}`, `{"b":1,"a":1,"\u0062":2}`, `"\ud800"`, `"\udc00\ud800"`, `"\x"`, "\"\n\"", "\"\xff\"", "01", "1.", ".5", "+1", "1e", "-", "tru", "nul",
		"1 2", "'a'", `{"a" 1}`, `{1:2}`, "[" + deep + "]", "1" + strings.Repeat("0", 1025), "1e99999999999", "NaN", `"`, `"\`, `"\u12`, "\ufeff1"} {
		if got, err := sdCanonical([]byte(in)); !errors.Is(err, errSdocText) {
			t.Errorf("%.40q is taken: %s %v", in, got, err)
		}
	}
	c := sdCanon{in: []byte(`{"b":1,"a":1,"b":{"x":1,"x":2},"a":3,"a":null}`), last: true}
	if err := c.whole(); err != nil || string(c.out) != `{"a":null,"b":{"x":2}}` || c.twice != 4 {
		t.Errorf("the last counts: %s %d %v", c.out, c.twice, err)
	}
}

// What a batch promises: all or nothing, conditions, which error says what, and the values that are and are not touched.
func TestDF270Batch(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.RecordsCreate("")).ID
	big := []byte(`{"items":[`)
	for i := range 2000 {
		big = fmt.Appendf(big, `{"id":%d,"name":"item number %d","tags":["a","b"]},`, i, i)
	}
	big = append(big[:len(big)-1], `],"n":2000,"null":null}`...)
	text := "{ \"b\" : 1.50, \"a\" : \"\\u0041\" }"
	do := func(b JSONBatch) (*JSONBatchResult, error) { return s.JSONCommit(t.Context(), id, &b) }
	one := func(e JSONEdit) (*JSONBatchResult, error) { return do(JSONBatch{Docs: []JSONEdit{e}}) }
	res := must2(do(JSONBatch{Docs: []JSONEdit{{Key: "big", Put: big}, {Key: "as it is", Exact: &text}}, Ops: []RecordOp{{Op: "put", Key: "raw", Value: []byte{0, 1, 255}}}}))
	if !res.Root.Docs || res.New != 3 || res.Root.raw[8] != recRootDocs {
		t.Fatalf("%+v", res)
	}
	for v := range byte(9) { // no root of another version is taken for one of these
		raw := bytes.Clone(res.Root.raw[:len(res.Root.raw)-4])
		raw[8] = v
		raw = binary.LittleEndian.AppendUint32(raw, crc32.Checksum(raw, castagnoliTable))
		r, err := parseRecordsRoot(raw)
		if (err == nil) != (v == recRootVersion || v == recRootDocs) || err == nil && r.Docs != (v == recRootDocs) {
			t.Fatalf("version %d: %v", v, err)
		}
	}
	rd := must2(s.RecordsOpen(id, 0))
	defer rd.Close()
	if b, _, _ := rd.Get("as it is"); string(b) != text {
		t.Fatalf("exact bytes: %s", b)
	}
	if p := must2(rd.JSONGet("as it is", "/b")); string(p.Value) != "1.5" || p.Canonical {
		t.Fatalf("%+v", p)
	}
	canon := must2(sdCanonical(big))
	if b, _, _ := rd.Get("big"); !bytes.Equal(b, canon) {
		t.Fatal("the document is not its canonical text")
	}
	for path, want := range map[string]string{"/items/1999/id": "1999", "/items/0/tags/1": `"b"`, "/n": "2000", "/null": "null"} {
		if p := must2(rd.JSONGet("big", path)); string(p.Value) != want || p.Read > 20<<10 || p.Size != int64(len(canon)) {
			t.Fatalf("%s: %s, %d bytes read", path, p.Value, p.Read)
		}
	}
	for path, base := range map[string]error{"/items/2000": errSdocPath, "/x": errSdocPath, "/n/x": errSdocPath, "/items/-": errSdocPath, "/items/01": errSdocPath, "x": errSdoc, "/~2": errSdoc} {
		if _, err := rd.JSONGet("big", path); !errors.Is(err, base) {
			t.Errorf("%s: %v", path, err)
		}
	}
	if _, err := rd.JSONGet("raw", ""); !errors.Is(err, errSdocText) {
		t.Errorf("raw: %v", err)
	}
	head := must2(s.RecordsRootAt(id, 0))
	was := res.Docs[0].Version
	good := JSONEdit{Key: "as it is", Patch: json.RawMessage(`[{"op":"add","path":"/c","value":1}]`)}
	patch := func(s string) JSONEdit { return JSONEdit{Key: "big", Patch: json.RawMessage(s)} }
	for name, c := range map[string]struct {
		e    JSONEdit
		base error
		op   int
	}{
		"a test":             {patch(`[{"op":"add","path":"/x","value":1},{"op":"test","path":"/n","value":2001}]`), errSdocTest, 1},
		"null is not absent": {patch(`[{"op":"absent","path":"/null"}]`), errSdocTest, 0},
		"absent is not null": {patch(`[{"op":"test","path":"/no","value":null}]`), errSdocPath, 0},
		"no place":           {patch(`[{"op":"replace","path":"/no","value":1}]`), errSdocPath, 0},
		"past the end":       {patch(`[{"op":"add","path":"/items/2001","value":1}]`), errSdocPath, 0},
		"no parent":          {patch(`[{"op":"add","path":"/no/x","value":1}]`), errSdocPath, 0},
		"into itself":        {patch(`[{"op":"move","from":"/items","path":"/items/0"}]`), errSdoc, 0},
		"away with it":       {patch(`[{"op":"remove","path":""}]`), errSdoc, 0},
		"no operation":       {patch(`[{"op":"del","path":"/n"}]`), errSdoc, -1},
		"no value":           {patch(`[{"op":"add","path":"/n"}]`), errSdoc, -1},
		"no patch":           {patch(`{"op":"add"}`), errSdoc, -1},
		"two operations":     {patch(`[{"op":"remove","path":"/n","op":"add"}]`), errSdocText, -1},
		"splice too many":    {patch(`[{"op":"splice","path":"/items/1999","remove":2}]`), errSdocPath, 0},
		"splice no array":    {patch(`[{"op":"splice","path":"/n","remove":1}]`), errSdocPath, 0},
		"no document":        {JSONEdit{Key: "raw", Patch: json.RawMessage(`[]`)}, errSdocText, -1},
		"no record":          {JSONEdit{Key: "none", Patch: json.RawMessage(`[]`)}, errNoSuchRecord, -1},
		"twice a name":       {JSONEdit{Key: "x", Put: json.RawMessage(`{"a":1,"a":2}`)}, errSdocText, -1},
		"stale":              {JSONEdit{Key: "big", Merge: json.RawMessage(`{"n":1}`), IfVersion: strings.Repeat("0", 64)}, errRecordsCheck, -1},
		"there":              {JSONEdit{Key: "big", Put: json.RawMessage(`1`), If: "absent"}, errRecordsCheck, -1},
		"not there":          {JSONEdit{Key: "x", Put: json.RawMessage(`1`), If: "present"}, errRecordsCheck, -1},
		"too deep":           {patch(`[{"op":"add","path":"/items/0/id","value":` + strings.Repeat("[", 510) + strings.Repeat("]", 510) + `}]`), errSdocSize, 0},
	} {
		_, err := do(JSONBatch{Docs: []JSONEdit{good, c.e}, Ops: []RecordOp{{Op: "delete", Key: "raw"}}})
		var at *JSONFailed
		if name == "no document" {
			_, err = do(JSONBatch{Docs: []JSONEdit{good, c.e}})
		}
		if !errors.Is(err, c.base) || !errors.As(err, &at) || at.Edit != 1 || at.Operation != c.op || at.Key != c.e.Key {
			t.Errorf("%s: %v %+v", name, err, at)
		}
	}
	for name, b := range map[string]JSONBatch{
		"nothing": {}, "two things": {Docs: []JSONEdit{{Key: "a", Put: json.RawMessage("1"), Delete: true}}}, "no thing": {Docs: []JSONEdit{{Key: "a"}}},
		"a key twice": {Docs: []JSONEdit{good, good}}, "a key in both": {Docs: []JSONEdit{good}, Ops: []RecordOp{{Op: "delete", Key: good.Key}}},
		"no key": {Docs: []JSONEdit{{Put: json.RawMessage("1")}}}, "version": {Version: 9, Docs: []JSONEdit{good}},
	} {
		if _, err := do(b); err == nil {
			t.Errorf("%s is taken", name)
		}
	}
	if _, err := do(JSONBatch{Expect: 1, Docs: []JSONEdit{good}}); !errors.Is(err, errRecordsConflict) {
		t.Errorf("another head: %v", err)
	}
	if _, err := do(JSONBatch{Docs: []JSONEdit{good}, Ops: []RecordOp{{Op: "check", Key: "raw", If: "absent"}}}); !errors.Is(err, errRecordsCheck) {
		t.Errorf("a check beside: %v", err)
	}
	if now := must2(s.RecordsRootAt(id, 0)); now.Commitment() != head.Commitment() {
		t.Fatal("a batch that failed left something")
	}
	// Changes that are none, and little ones.
	if r := must2(one(patch(`[{"op":"add","path":"/x","value":1},{"op":"remove","path":"/x"}]`))); r.Unchanged != 1 || r.Docs[0].Version != was {
		t.Fatalf("there and back: %+v", r)
	}
	r := must2(one(JSONEdit{Key: "big", IfVersion: was, Patch: json.RawMessage(`[{"op":"add","path":"/items/0","value":"first"},{"op":"move","from":"/items/2000","path":"/items/1"},{"op":"set","path":"/null","value":{}}]`)}))
	if r.ChunkBytes > 30<<10 || r.Docs[0].Read > 40<<10 || r.Docs[0].Was != was || r.Docs[0].Respelled {
		t.Fatalf("a little change: %+v %+v", r.RecordBatchResult, r.Docs)
	}
	if r := must2(one(good)); !r.Docs[0].Respelled || r.Docs[0].Size != 23 {
		t.Fatalf("the first edit: %+v", r.Docs)
	}
	at, b, err := s.JSONOriginal(t.Context(), id, "as it is", 0)
	if err != nil || at != r.Root.Gen || string(b) != text {
		t.Fatalf("original: %d %s %v", at, b, err)
	}
	if _, _, err := s.JSONOriginal(t.Context(), id, "big", 0); !errors.Is(err, errNoSuchRecord) {
		t.Fatalf("original of a document without one: %v", err)
	}
	// An ordinary put of the same bytes changes nothing; of others it makes an ordinary value.
	now := must2(s.RecordsOpen(id, 0))
	defer now.Close()
	val, _, _ := now.Get("big")
	if r := must2(s.RecordsCommit(id, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "big", Value: val, SHA256: fmt.Sprintf("%x", sha256.Sum256(val))}}})); r.Unchanged != 1 {
		t.Fatalf("the same bytes: %+v", r)
	}
	must2(s.RecordsCommit(id, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "big", Value: append(val, ' ')}}}))
	if p := must2(one(patch(`[]`))); !p.Docs[0].Respelled {
		t.Fatalf("%+v", p.Docs)
	}
	if b, _, _ := must2(s.RecordsOpen(id, 0)).Get("big"); !bytes.Equal(b, val) {
		t.Fatal("canonical again")
	}
	// A merge makes a document; null takes away; delete.
	must2(do(JSONBatch{Docs: []JSONEdit{{Key: "new", Merge: json.RawMessage(`{"a":{"b":null,"c":1}}`)}, {Key: "big", Merge: json.RawMessage(`{"items":null,"null":null,"n":{"x":null}}`)}, {Key: "as it is", Delete: true}}}))
	last := must2(s.RecordsOpen(id, 0))
	defer last.Close()
	if a, _, _ := last.Get("new"); string(a) != `{"a":{"c":1}}` {
		t.Fatalf("new: %s", a)
	}
	if a, _, _ := last.Get("big"); string(a) != `{"n":{}}` {
		t.Fatalf("merged: %s", a)
	}
	if _, ok, _ := last.Get("as it is"); ok {
		t.Fatal("deleted")
	}
	// A field gets another name in every document that has it, in one generation; those that do not stay.
	var many []JSONEdit
	for i := range 300 {
		v := fmt.Sprintf(`{"old":%d}`, i)
		if i%3 == 0 {
			v = fmt.Sprintf(`{"other":%d}`, i)
		}
		many = append(many, JSONEdit{Key: fmt.Sprintf("m/%03d", i), Put: json.RawMessage(v)})
	}
	many = append(many, JSONEdit{Key: "m/big", Put: json.RawMessage(fmt.Sprintf(`{"old":"big","rest":%s}`, canon))})
	must2(do(JSONBatch{Docs: many}))
	all := JSONEdit{Each: &RecordsRange{Prefix: "m/"}, Patch: json.RawMessage(`[{"op":"test","path":"/other","value":0},{"op":"move","from":"/old","path":"/new"}]`)}
	all.Patch = json.RawMessage(strings.Replace(string(all.Patch), `"value":0`, `"value":-1`, 1))
	if r := must2(one(all)); r.Committed || r.Docs[0].Matched != 0 || r.Docs[0].Skipped != 301 {
		t.Fatalf("no document has it: %+v %+v", r.RecordBatchResult, r.Docs)
	}
	all.Patch = json.RawMessage(`[{"op":"absent","path":"/other"},{"op":"move","from":"/old","path":"/new"}]`)
	if r := must2(one(all)); r.Put != 201 || r.Docs[0].Matched != 201 || r.Docs[0].Skipped != 100 || r.Docs[0].Read > 50<<10 {
		t.Fatalf("each: %+v %+v", r.RecordBatchResult, r.Docs)
	}
	renamed := must2(s.RecordsOpen(id, 0))
	defer renamed.Close()
	if p := must2(renamed.JSONGet("m/big", "/new")); string(p.Value) != `"big"` {
		t.Fatalf("%s", p.Value)
	}
	var which *JSONFailed
	if _, err := one(all); !errors.Is(err, errSdocPath) || !errors.As(err, &which) || which.Key != "m/001" || which.Operation != 1 {
		t.Fatalf("a path that is not there is an error, a test that fails is none: %v", err)
	}
	must2(do(JSONBatch{Docs: []JSONEdit{{Each: &RecordsRange{Prefix: "m/"}, Merge: json.RawMessage(`{"new":null,"seen":true}`)}}}))
	var drop []RecordOp
	for _, e := range many {
		if p := must2(must2(s.RecordsOpen(id, 0)).JSONGet(e.Key, "/seen")); string(p.Value) != "true" {
			t.Fatalf("%s: %s", e.Key, p.Value)
		}
		drop = append(drop, RecordOp{Op: "delete", Key: e.Key})
	}
	must2(s.RecordsCommit(id, &RecordBatch{Ops: drop}))
	// Differences between generations are patches that do it.
	n := 0
	mustOK(t, s.JSONDiff(t.Context(), id, 2, "", 0, "", func(c *JSONChange) error {
		if n++; c.Key == "big" {
			c.Key = "again"
			must2(one(JSONEdit{Key: "again", Put: big}))
			must2(one(JSONEdit{Key: "again", Patch: c.Patch}))
			if b, _, _ := must2(s.RecordsOpen(id, 0)).Get("again"); string(b) != `{"n":{}}` {
				t.Fatalf("patched: %s", b)
			}
		} else if want := map[string]string{"new": "put", "as it is": "delete"}[c.Key]; c.Change != want {
			t.Fatalf("%+v", c)
		}
		return nil
	}))
	if n != 3 {
		t.Fatalf("%d differences", n)
	}
	// Collections that keep promises of their own take no edits.
	typed := must2(s.TypedCreate(df244Schema(t, `{"fields":[{"id":1,"name":"id","type":"int64"}],"key":["id"]}`), ""))
	if _, err := s.JSONCommit(t.Context(), typed.ID, &JSONBatch{Docs: []JSONEdit{{Key: "a", Put: json.RawMessage("1")}}}); !errors.Is(err, errRecordsTyped) {
		t.Fatalf("typed: %v", err)
	}
}

// A commit that is cut off before its root has its name leaves the head, and what it stored goes with gc; readers see one generation while
// others are made.
func TestDF270Interrupted(t *testing.T) {
	df270Small(t)
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	id := must2(s.RecordsCreate("")).ID
	var v any = df270Gen(rand.New(rand.NewPCG(1, 1)), 0, 1)
	a := []any{}
	for i := range 300 {
		a = append(a, df270Obj{"id": strconv.Itoa(i), "text": df270Quote(strings.Repeat("t", i%50))})
	}
	v = df270Obj{"list": &a}
	must2(s.JSONCommit(t.Context(), id, &JSONBatch{Docs: []JSONEdit{{Key: "d", Put: df270Text(v)}}}))
	cut := errors.New("cut off")
	for _, point := range []string{hookVolumeRootStaged} {
		func() {
			defer func() {
				if x := recover(); x != cut {
					t.Fatalf("recovered %v", x)
				}
			}()
			withTestHook(t, func(p string) {
				if p == point {
					panic(cut)
				}
			})
			s.JSONCommit(t.Context(), id, &JSONBatch{Docs: []JSONEdit{{Key: "d", Patch: json.RawMessage(`[{"op":"add","path":"/list/7","value":"lost lost lost"}]`)}, {Key: "e", Put: df270Text(v)}}})
		}()
		testHook = nil
		s.Close()
		must2(gcCollect(dir, true))
		s = must2(OpenStore(dir))
		if g := must2(s.RecordsGenerations(id)); !slices.Equal(g, []uint64{1, 2}) {
			t.Fatalf("generations %v", g)
		}
		df270Same(t, s, id, 0, map[string]any{"d": v})
		if x := must2(s.Verify(true)); !x.OK() || x.UnreachableChunks != 0 {
			t.Fatalf("%+v", x)
		}
	}
	defer s.Close()
	// Writers, readers and retention at once.
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for w := range 3 {
		wg.Go(func() {
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				rd, err := s.RecordsOpen(id, 0)
				if err != nil {
					t.Error(err)
					return
				}
				p, err := rd.JSONGet("d", "/n")
				if rd.root.Gen > 2 {
					q, err2 := rd.JSONGet("d", "/list/0")
					if err != nil || err2 != nil || string(p.Value) != strings.TrimSuffix(strings.TrimPrefix(string(q.Value), `{"n":`), "}") {
						t.Errorf("reader %d: generation %d is not whole: %v %v", w, rd.root.Gen, err, err2)
					}
				}
				rd.Close()
			}
		})
	}
	for i := range 40 {
		must2(s.JSONCommit(t.Context(), id, &JSONBatch{Docs: []JSONEdit{{Key: "d", Patch: json.RawMessage(fmt.Sprintf(`[{"op":"set","path":"/n","value":%d},{"op":"add","path":"/list/0","value":{"n":%d}}]`, i, i))}}}))
		if i%10 == 9 {
			must2(s.RecordsRetain(id, 3))
		}
	}
	close(stop)
	wg.Wait()
}

// Structured documents go where collections go: forks, captures, archives, other servers, other owners; damage is found; merges by key.
func TestDF270Life(t *testing.T) {
	df270Small(t)
	dir := t.TempDir()
	s := df163Open(t, dir)
	id := must2(s.RecordsCreate("")).ID
	a := []any{}
	for i := range 400 {
		a = append(a, df270Obj{"id": strconv.Itoa(i), "text": df270Quote(strings.Repeat("<&t>", i%50))})
	}
	v := df270Obj{"list": &a}
	must2(s.JSONCommit(t.Context(), id, &JSONBatch{Docs: []JSONEdit{{Key: "d", Put: df270Text(v)}, {Key: "e", Put: df270Text(v)}}}))
	m2 := map[string]any{"d": df270Clone(v), "e": df270Clone(v)}
	req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "app", Members: []CaptureMember{{Name: "docs", Kind: "records", ID: id}}}
	c := must2(s.CaptureTake(req, nil))
	fork := must2(s.RecordsFork(id, 0, "")).ID
	must2(s.JSONCommit(t.Context(), id, &JSONBatch{Docs: []JSONEdit{{Key: "d", Patch: json.RawMessage(`[{"op":"remove","path":"/list/0"}]`)}}}))
	a = a[1:]
	m3 := map[string]any{"d": v, "e": m2["e"]}
	df270Same(t, s, id, 2, m2)
	df270Same(t, s, id, 3, m3)
	size := len(df270Text(v))
	if d := must2(s.CaptureDiff(c.Series, 1, captureNow, 100)); d.Equal || d.NeedsBytes > int64(size/4) || d.NeedsBytes == 0 {
		t.Fatalf("a document of %d bytes lost one element; %+v", size, d)
	}
	// Merged by key: the fork changed the other document.
	must2(s.JSONCommit(t.Context(), fork, &JSONBatch{Docs: []JSONEdit{{Key: "e", Merge: json.RawMessage(`{"list":1}`)}}}))
	must2(s.RecordsMerge(id, &RecordsMergeRequest{From: RecordsAt{ID: fork}}))
	m4 := map[string]any{"d": v, "e": df270Obj{"list": "1"}}
	df270Same(t, s, id, 4, m4)
	if r := must2(s.RecordsRootAt(id, 0)); !r.Docs {
		t.Fatal("the merge does not say that it has structured documents")
	}
	// Archives, one after another and from the second on.
	out := t.TempDir()
	write := func(name string, bases []string, gens ...uint64) string {
		f := must2(os.Create(filepath.Join(out, name)))
		defer f.Close()
		var b *Store
		if len(bases) > 0 {
			b = must2(openBundles(bases, false))
			defer closeBundles(b)
		}
		var roots []archiveRoot
		for _, g := range gens {
			roots = append(roots, archiveRoot{Kind: "records", ID: id, Generation: g})
		}
		must2(writeArchive(s, b, roots, f, archiveOptions{codec: archLZMA}))
		return f.Name()
	}
	one := write("one.zsa", nil, 2, 3)
	two := write("two.zsa", []string{one}, 4)
	must2(verifyArchives([]string{two, one}))
	to := t.TempDir()
	must2(importArchiveFiles(to, []string{one}, nil))
	must2(importArchiveFiles(to, []string{two, one}, nil))
	d := df163Open(t, to)
	for g, m := range map[uint64]map[string]any{2: m2, 3: m3, 4: m4} {
		df270Same(t, d, id, g, m)
		if must2(d.RecordsRootAt(id, g)).Commitment() != must2(s.RecordsRootAt(id, g)).Commitment() {
			t.Fatal("another commitment")
		}
	}
	must2(d.JSONCheck(t.Context(), id, 0))
	// Files, below an owner: a generation, then what came since.
	exp := func(base, gen uint64) []byte {
		var w bytes.Buffer
		must2(s.RecordsExport(&w, id, base, gen))
		return w.Bytes()
	}
	e := df163Open(t, t.TempDir())
	ce := df145Serve(t, e)
	df231Owner(t, e, "team")
	df231Owner(t, e, "rival")
	post := func(who string, file []byte) error {
		_, err := df239Call(df231At(ce, who), http.MethodPost, zeros3RecordsPrefix+"import", url.Values{}, file, &RecordsImportResult{})
		return err
	}
	mustOK(t, post("team", exp(0, 2)))
	inc := exp(2, 0)
	if len(inc) > size/2 {
		t.Fatalf("an increment of %d bytes for one element of %d", len(inc), size)
	}
	if post("rival", inc) == nil {
		t.Fatal("another owner went on with the collection")
	}
	mustOK(t, post("team", inc))
	df270Same(t, e, id, 4, m4)
	// A file that says something else than its text is refused, whatever its digests say.
	if err := df270Forge(t, s, id); !errors.Is(err, errRecordsNode) {
		t.Fatalf("forged: %v", err)
	}
	// Collection while the store serves, then damage: of a segment, and of a group, which hides what it names.
	must2(s.CaptureVerify(c.Series, 0))
	for range 3 {
		must2(s.maintainOnline(t.Context(), b4Opts()))
	}
	df270Same(t, s, id, 2, m2)
	df270Same(t, s, id, 4, m4)
	if v := must2(s.Verify(true)); !v.OK() {
		t.Fatalf("%+v", v.Issues)
	}
	rd := must2(e.RecordsOpen(id, 2))
	defer rd.Close()
	row, _, _ := rd.row("d")
	groups, chunks, err := e.recContent(&row, nil, nil)
	mustOK(t, err)
	if len(groups) < 3 || len(chunks) < 100 {
		t.Fatalf("%d groups, %d segments", len(groups), len(chunks))
	}
	live, _ := df49Sets(must2(e.computeReachability(false)))
	for _, c := range append(slices.Clone(groups), chunks...) {
		if _, ok := live[c.sum]; !ok {
			t.Fatalf("%x is named by a document and not live", c.sum)
		}
	}
	for i, c := range []chunkSum{chunks[50], groups[1]} {
		df140Damage(t, e, c.sum)
		e.vols.cache = volCache{}
		if v := must2(e.Verify(true)); v.OK() {
			t.Fatalf("damage %d is not reported", i)
		}
		if _, err := rd.JSONGet("d", ""); err == nil {
			t.Fatalf("damage %d is read", i)
		}
		if rr := must2(e.computeReachability(false)); slices.Contains(rr.volumeNodesUnread, c.sum) != (i == 1) {
			t.Fatalf("damage %d: what the group names is not known, and that is said: %x", i, rr.volumeNodesUnread)
		}
		if p, err := rd.JSONGet("d", "/list/0/id"); err != nil || string(p.Value) != "0" {
			t.Fatalf("damage %d elsewhere: %v", i, err)
		}
	}
}

// df270Forge imports a collection whose document names, in the right form, summaries that its text does not have.
func df270Forge(t *testing.T, s *Store, id string) error {
	rd := must2(s.RecordsOpen(id, 2))
	defer rd.Close()
	row, _, _ := rd.row("d")
	l := slices.Clone(row.parts)
	g := slices.Clone(must2(s.sdocGroup(&l[1], nil)))
	i := slices.IndexFunc(g, func(p sdPart) bool { return p.commas > 0 })
	g[i].commas++ // an element more, for those who count
	all := g[0]
	for j := range g[1:] {
		all.sdSum, all.n = all.then(g[j+1].sdSum), all.n+g[j+1].n
	}
	node := sdNode(g)
	l[1] = sdPart{sdSum: all.sdSum, n: all.n, segs: int64(len(g)), node: uint32(len(node)), sum: sha256.Sum256(node)}
	d := newTestStore(t)
	k := d.newVolSink(0, &VolumeCommitStats{})
	mustOK(t, k.put(l[1].sum, node, true))
	groups, chunks, err := s.recContent(&row, nil, nil)
	mustOK(t, err)
	for _, c := range append(groups, chunks...) {
		mustOK(t, k.put(c.sum, must2(s.casReadH(c.sum, nil, nil)), false))
	}
	row.parts = l
	r := (&RecordsRoot{ID: newUUIDv7()}).succeed("")
	r.Docs, r.Records, r.KeyBytes, r.ValueBytes = true, 1, 1, row.size
	r.tree = must2(recMap.edit(d, k, volRef{}, []ftRow{{key: "d", val: row.encode()}}))
	mustOK(t, k.flush())
	r.seal()
	if _, err := recDecode(row.encode()); err != nil {
		t.Fatalf("the form is wrong already: %v", err)
	}
	return d.recAdmit(r)
}

// Indexes of JSON records go on with documents, in one decision if asked; of a large one they read what they need. Queries read members.
func TestDF270Index(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.RecordsCreate("")).ID
	doc := func(i int) json.RawMessage {
		return json.RawMessage(fmt.Sprintf(`{"info":{"name":"n%03d","at":{"n":%d}},"body":%s,"rank":%d}`, i, i%7, must2(json.Marshal(strings.Repeat(fmt.Sprintf("text %d ", i), 9000))), i))
	}
	b := JSONBatch{}
	for i := range 20 {
		b.Docs = append(b.Docs, JSONEdit{Key: fmt.Sprintf("d%02d", i), Put: doc(i)})
	}
	must2(s.JSONCommit(t.Context(), id, &b))
	ix := must2(s.IndexCreate(IndexDef{Source: id, Format: "json", Fields: []IndexField{{Path: "/info/name", Type: "text"}}, Include: []IndexField{{Path: "/info/at/n", Type: "int"}, {Path: "/gone", Type: "text"}}, Unique: true}, IndexRefreshOptions{}))
	answers := func(name string) (keys []string) {
		t.Helper()
		must2(s.IndexSelect(t.Context(), ix.Root.ID, 0, IndexQuery{Eq: []IndexValue{IndexText(name)}, Plan: "index"}, func(e IndexEntry) error { keys = append(keys, e.Key); return nil }))
		return keys
	}
	edit := func(indexes []string, l ...JSONEdit) (*JSONBatchResult, error) {
		return s.JSONCommit(t.Context(), id, &JSONBatch{Docs: l, Indexes: indexes})
	}
	rename := func(k, to string) JSONEdit {
		return JSONEdit{Key: k, Patch: json.RawMessage(fmt.Sprintf(`[{"op":"replace","path":"/info/name","value":%q}]`, to))}
	}
	r, err := edit([]string{ix.Root.ID}, rename("d03", "other"), rename("d04", "n003"))
	if err != nil || len(r.Indexes) != 1 || r.Put != 2 || r.Root == nil {
		t.Fatalf("%+v %v", r, err)
	}
	if a, b := answers("n003"), answers("other"); !slices.Equal(a, []string{"d04"}) || !slices.Equal(b, []string{"d03"}) {
		t.Fatalf("%v %v", a, b)
	}
	head := must2(s.RecordsRootAt(id, 0)).Gen
	if _, err := edit([]string{ix.Root.ID}, rename("d05", "other")); !errors.Is(err, errIndexUnique) {
		t.Fatalf("a name twice: %v", err)
	}
	if _, err := edit([]string{ix.Root.ID}, JSONEdit{Key: "d05", Patch: json.RawMessage(`[{"op":"replace","path":"/info/name","value":5}]`)}); !errors.Is(err, errIndexValue) {
		t.Fatalf("a name of another type: %v", err)
	}
	if must2(s.RecordsRootAt(id, 0)).Gen != head {
		t.Fatal("what an index refuses was done")
	}
	must2(edit(nil, rename("d06", "late")))
	if _, err := s.IndexFor(ix.Root.ID, must2(s.RecordsRootAt(id, 0))); !errors.Is(err, errIndexStale) {
		t.Fatalf("an index that did not follow answers: %v", err)
	}
	must2(s.IndexRefresh(ix.Root.ID, IndexRefreshOptions{}))
	if a := answers("late"); !slices.Equal(a, []string{"d06"}) {
		t.Fatalf("%v", a)
	}
	if c := must2(s.IndexVerify(t.Context(), ix.Root.ID, 0)); c == nil {
		t.Fatal("no check")
	}
	// The parts that an index wants, and what idxJSON would find in the whole.
	rd := must2(s.RecordsOpen(id, 0))
	defer rd.Close()
	row, _, _ := rd.row("d07")
	paths := [][]string{{"info", "name"}, {"info", "at"}, {"info", "at", "n"}, {"rank"}, {"rank", "x"}, {"none"}, {"info", "none"}, nil}
	part := must2(s.sdocFields(&row, paths))
	if string(part) != `{"info":{"at":{"n":0},"name":"n007"},"rank":7}` {
		t.Fatalf("%s", part)
	}
	q := RecordsQuery{Version: tqVersion, From: RecordsAt{ID: id}}
	mustOK(t, json.Unmarshal(fmt.Appendf(nil, `{"version":%d,"from":{"id":%q},"fields":[{"name":"rank","type":"int64"}],"where":{"field":"rank","op":"lt","value":3},"select":["rank"]}`, tqVersion, id), &q))
	if got := must2(s.queryReply(t.Context(), &q)); !strings.Contains(string(must2(json.Marshal(got))), `"rank":2`) {
		t.Fatalf("%s", must2(json.Marshal(got)))
	}
	// Two collections, an object and an index in one transaction.
	other := must2(s.RecordsCreate("")).ID
	tx := TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: id, Expect: must2(s.RecordsRootAt(id, 0)).Gen, Indexes: []string{ix.Root.ID}, Docs: &JSONBatch{Docs: []JSONEdit{rename("d08", "moved")}}},
		{Records: other, Expect: 1, Docs: &JSONBatch{Docs: []JSONEdit{{Key: "log", Merge: json.RawMessage(`{"last":"d08"}`)}}}}}}
	done, err := s.Transact(t.Context(), tx)
	if err != nil || done.Roots[0].Docs.Docs[0].Version == "" || done.Roots[0].Docs.Root == nil || done.Roots[1].Docs.New != 1 {
		t.Fatalf("%+v %v", done, err)
	}
	if a := answers("moved"); !slices.Equal(a, []string{"d08"}) {
		t.Fatalf("%v", a)
	}
}

func TestDF270Server(t *testing.T) {
	s := newTestStore(t)
	cfg := df145Serve(t, s)
	call := func(at syncClientConfig, method, op string, q url.Values, body string, want int, out any) string {
		t.Helper()
		resp, data, err := at.signAndDo(t.Context(), method, zeros3RecordsPrefix+op+"?"+q.Encode(), []byte(body), nil)
		mustOK(t, err)
		if resp.StatusCode != want {
			t.Fatalf("%s %s: %d %s", method, op, resp.StatusCode, data)
		}
		if out != nil {
			mustOK(t, json.Unmarshal(data, out))
		}
		return string(data)
	}
	df231Owner(t, s, "team")
	df231Owner(t, s, "rival")
	team, rival := df231At(cfg, "team"), df231At(cfg, "rival")
	var root RecordsRoot
	call(team, "POST", "create", nil, "", 200, &root)
	id := url.Values{"id": {root.ID}}
	with := func(kv ...string) url.Values {
		q := url.Values{"id": {root.ID}}
		for i := 0; i < len(kv); i += 2 {
			q.Set(kv[i], kv[i+1])
		}
		return q
	}
	var res JSONBatchResult
	call(team, "POST", "doc/edit", id, `{"docs":[{"key":"k","exact":"{ \"b\":[1,2], \"a\":\"<&>\" }"},{"key_base64":"AP8=","put":{"x":null}}]}`, 200, &res)
	if len(res.Docs) != 2 || res.Root.Gen != 2 {
		t.Fatalf("%+v", res)
	}
	call(rival, "POST", "doc/edit", id, `{"docs":[{"key":"k","delete":true}]}`, 404, nil)
	call(rival, "GET", "doc/get", with("key", "k"), "", 404, nil)
	var failed struct {
		Code   string
		Failed JSONFailed
	}
	for body, want := range map[string]struct {
		status int
		code   string
	}{
		`{"docs":[{"key":"k","patch":[{"op":"test","path":"/b/0","value":2}]}]}`: {412, "TestFailed"},
		`{"docs":[{"key":"k","patch":[{"op":"remove","path":"/b/2"}]}]}`:         {409, "NoSuchPath"},
		`{"docs":[{"key":"k","put":{"a":1,"a":2}}]}`:                             {422, "NotADocument"},
		`{"docs":[{"key":"k","patch":[{"op":"x","path":""}]}]}`:                  {400, "InvalidArgument"},
		`{"docs":[{"key":"k","put":1,"if":"absent"}]}`:                           {412, "RecordsConditionFailed"},
		`{"docs":[{"key":"none","patch":[]}]}`:                                   {404, "NoSuchKey"},
		`{"expect":1,"docs":[{"key":"k","put":1}]}`:                              {409, "RecordsConflict"},
	} {
		if failed.Code = ""; call(team, "POST", "doc/edit", id, body, want.status, &failed) == "" || failed.Code != want.code {
			t.Errorf("%s: %q", body, failed.Code)
		}
	}
	call(team, "POST", "doc/edit", id, `{"docs":[{"key":"k"}],"more":1}`, 400, nil)
	call(team, "POST", "doc/edit", id, `{"docs":[{"key":"k","patch":[{"op":"add","path":"/b/-","value":3}],"if_version":"`+res.Docs[0].Version+`"}]}`, 200, &res)
	if !res.Docs[0].Respelled || res.Docs[0].Operations != 1 {
		t.Fatalf("%+v", res.Docs)
	}
	var p JSONPart
	call(team, "GET", "doc/get", with("key", "k", "path", "/b"), "", 200, &p)
	if string(p.Value) != "[1,2,3]" || p.Generation != 3 {
		t.Fatalf("%+v", p)
	}
	var o sdocBytes
	call(team, "GET", "doc/original", with("key", "k"), "", 200, &o)
	if o.Value == nil || *o.Value != `{ "b":[1,2], "a":"<&>" }` || o.Generation != 2 {
		t.Fatalf("%+v", o)
	}
	var d JSONDiffReply
	call(team, "GET", "doc/diff", with("gen", "2"), "", 200, &d)
	if len(d.Changes) != 1 || string(d.Changes[0].Patch) != `[{"op":"add","path":"/b/2","value":3}]` {
		t.Fatalf("%+v", d.Changes)
	}
	if c := call(team, "GET", "doc/check", id, "", 200, nil); !strings.Contains(c, `"canonical":2`) {
		t.Fatal(c)
	}
	call(cfg, "GET", "doc/nothing", id, "", 400, nil)
	var theirs RecordsRoot
	call(rival, "POST", "create", nil, "", 200, &theirs)
	call(team, "POST", "doc/edit", id, `{"docs":[{"key":"k","put":1}],"indexes":["`+theirs.ID+`"]}`, 404, nil)
}

func TestDF270CLI(t *testing.T) {
	bin := buildZeros3Binary(t)
	dir := filepath.Join(t.TempDir(), "st")
	run := func(want int, args ...string) string {
		t.Helper()
		out, errOut, code := runZeros3CLI(t, bin, append([]string{"records"}, args...)...)
		if code != want {
			t.Fatalf("records %v: exit %d, want %d: %s %s", args, code, want, out, errOut)
		}
		return out
	}
	var root struct {
		ID string `json:"id"`
	}
	mustOK(t, json.Unmarshal([]byte(run(0, "create", "-store", dir)), &root))
	id := root.ID
	doc := func(want int, args ...string) string {
		t.Helper()
		return run(want, append([]string{"doc"}, append(args, "-store", dir)...)...)
	}
	file := filepath.Join(t.TempDir(), "f")
	text := "{\n  \"versions\": [\"1.0\", \"1.1\"],\n  \"a/b\": 1.0,\n  \"html\": \"<b>\"\n}\n"
	mustOK(t, os.WriteFile(file, []byte(text), 0o644))
	doc(0, "put", id, "pkg", "-file", file, "-exact")
	doc(0, "patch", id, "pkg", `[{"op":"add","path":"/versions/-","value":"2.0"}]`, "-if", "present", "-expect", "2")
	doc(1, "patch", id, "pkg", `[{"op":"remove","path":"/no"}]`)
	doc(1, "patch", id, "pkg", `[{"op":"remove","path":"/versions"}]`, "-expect", "2")
	doc(0, "set", id, "pkg", "/a~1b", "null")
	doc(0, "set", id, "pkg", "/versions/0", `"0.9"`)
	doc(0, "merge", id, "pkg", `{"time":{"2.0":"today"}}`)
	doc(0, "unset", id, "pkg", "/versions/1")
	if got := doc(0, "get", id, "pkg"); got != `{"a/b":null,"html":"<b>","time":{"2.0":"today"},"versions":["0.9","2.0"]}`+"\n" {
		t.Fatalf("get: %s", got)
	}
	if got := doc(0, "get", id, "pkg", "/versions/1"); got != "\"2.0\"\n" {
		t.Fatalf("get: %s", got)
	}
	if got := doc(0, "original", id, "pkg"); got != text {
		t.Fatalf("original: %q", got)
	}
	lines := filepath.Join(t.TempDir(), "edits")
	mustOK(t, os.WriteFile(lines, []byte(`{"key":"pkg","patch":[{"op":"move","from":"/time","path":"/when"}]}`+"\n\n"+`{"key":"new","put":[1,2],"if":"absent"}`+"\n"), 0o644))
	doc(0, "batch", id, lines)
	doc(1, "batch", id, lines)
	doc(2, "set", id, "pkg", "/x")
	doc(1, "put", id, "pkg", `{"a":1,"a":2}`)
	doc(0, "put", id, "twice", `{"a":1,"a":2}`, "-last")
	if got := doc(0, "diff", id, "pkg", "-gen", "7"); !strings.Contains(got, `{"op":"add","path":"/when"`) || strings.Count(got, "\n") != 1 {
		t.Fatalf("diff: %s", got)
	}
	doc(0, "patch", id, "-each", "p", `[{"op":"absent","path":"/seen"},{"op":"add","path":"/seen","value":true}]`)
	doc(2, "put", id, "-each", "p", `1`)
	if got := doc(0, "get", id, "pkg", "/seen"); got != "true\n" {
		t.Fatalf("each: %s", got)
	}
	doc(0, "delete", id, "twice")
	if got := doc(0, "check", id); !strings.Contains(got, `"canonical": 2`) {
		t.Fatalf("check: %s", got)
	}
}

// What is read from elsewhere is taken only in its one form, and canonical text and its parts hold together for any bytes.
func FuzzDF270Decode(f *testing.F) {
	df270Small(f)
	for _, s := range []string{`{"a":[1,2,{"b":null}],"long":"` + strings.Repeat("é\\n\\u0001x", 200) + `"}`, `[[[]],{},"",1e5]`, `{"b":1,"a":1,"b":2}`, `"`, "1e-7"} {
		f.Add([]byte(s))
		if c, err := sdCanonical([]byte(s)); err == nil {
			l, _ := df270Parts(sdText(c), map[[32]byte]any{})
			f.Add(sdNode(l))
			if int64(len(c)) > int64(sdocPlain) {
				f.Add((&recVal{size: int64(len(c)), parts: l}).encode())
			}
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if v, err := recDecode(data); err == nil && !bytes.Equal(v.encode(), data) {
			t.Fatal("a value taken is not its canonical form")
		}
		if len(data) > 8 {
			r := ftReader{b: data[8:]}
			if l, all := sdReadParts(&r, int(data[4]), false); !r.bad && data[5]|data[6]|data[7] == 0 && string(data[:4]) == sdNodeMagic {
				all.node = uint32(len(data))
				if g, err := sdParseNode(data, &all); err != nil || !slices.Equal(g, l) || !bytes.Equal(sdNode(l), data) {
					t.Fatal("a node taken is not its canonical form")
				}
			}
		}
		c, err := sdCanonical(data)
		if err != nil {
			return
		}
		if !json.Valid(data) {
			t.Fatalf("taken, and not JSON: %q", data)
		}
		if again, err := sdCanonical(c); err != nil || !bytes.Equal(again, c) {
			t.Fatalf("canonical text is not its own: %q %q", c, again)
		}
		store := map[[32]byte]any{}
		d := df270Stored(t, c, store)
		if x := d.text(sdAt{}, sdAt{len(d.p), 0}); !bytes.Equal(x, c) {
			t.Fatalf("parts are not the text: %q %q", x, c)
		}
	})
}
