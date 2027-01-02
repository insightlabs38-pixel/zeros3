package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"maps"
	"math/big"
	"math/rand/v2"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func df268Doc(t testing.TB, text string) []byte {
	t.Helper()
	b, err := DocumentOf([]byte(text), DocRefuse)
	if err != nil {
		t.Fatalf("%.100s: %v", text, err)
	}
	return b
}

func df268JSON(t testing.TB, b []byte) string {
	t.Helper()
	return string(must2(DocIn(b).AppendJSON(nil)))
}

// df268Value is what encoding/json makes of a text, with numbers as rationals: the meaning of a document without the code under test.
func df268Value(t testing.TB, text []byte) any {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(text))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("%.100q: %v", text, err)
	}
	var walk func(v any) any
	walk = func(v any) any {
		switch x := v.(type) {
		case json.Number:
			r, ok := new(big.Rat).SetString(x.String())
			if !ok {
				t.Fatal(x)
			}
			return "#" + r.String()
		case []any:
			for i := range x {
				x[i] = walk(x[i])
			}
		case map[string]any:
			for k := range x {
				x[k] = walk(x[k])
			}
		}
		return v
	}
	return walk(v)
}

// df268Gen writes a random JSON text, with spaces and escapes as they come.
func df268Gen(r *rand.Rand, depth int) string {
	space := []string{"", "", " ", "\n\t"}[r.IntN(4)]
	str := func() string {
		b := []rune{}
		for range r.IntN(8) {
			b = append(b, []rune{'a', 'b', 'é', '漢', '😀', '"', '\\', '\n', 0, 0x2028, '/', '<'}[r.IntN(12)])
		}
		s := string(must2(json.Marshal(string(b))))
		if r.IntN(2) == 0 {
			s = strings.ReplaceAll(s, "é", `\u00e9`)
		}
		return s
	}
	k := r.IntN(9)
	if depth > 4 {
		k = r.IntN(6)
	}
	switch k {
	case 0:
		return space + []string{"null", "true", "false"}[r.IntN(3)]
	case 1, 2:
		return space + []string{"0", "-0", "-1", "1.50", "1.5", "15e-1", "9223372036854775807", "9223372036854775808", "-9223372036854775808", "1e30", "-2.5e-20", "0.1", strconv.Itoa(r.IntN(1e6)), fmt.Sprint(r.Float64())}[r.IntN(14)]
	case 3, 4, 5:
		return space + str()
	}
	n := []int{0, 1, 2, 5, 9}[r.IntN(5)]
	if depth < 2 && r.IntN(12) == 0 {
		n = 60 + r.IntN(400)
	}
	var l []string
	for i := range n {
		v := df268Gen(r, depth+1)
		if k < 8 {
			l = append(l, v)
		} else {
			l = append(l, strconv.Quote(fmt.Sprintf("%c%d", 'a'+r.IntN(26), i))+space+":"+v)
		}
	}
	return space + "[{"[k/8:k/8+1] + strings.Join(l, space+",") + "]}"[k/8:k/8+1]
}

// The form, against bytes that code/zdoc.py made from its description; what is refused; and that only the one form of a value passes the check.
func TestDF268Form(t *testing.T) {
	var golden []struct {
		Text, Hex, SHA256 string
		Bytes             int
	}
	mustOK(t, json.Unmarshal(must2(os.ReadFile("testdata/df268/golden.json")), &golden))
	for _, g := range golden {
		b := df268Doc(t, g.Text)
		if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) != g.SHA256 || g.Hex != "" && hex.EncodeToString(b) != g.Hex || len(b) != g.Bytes {
			t.Errorf("%.80s: %x", g.Text, b[:min(len(b), 100)])
		}
		mustOK(t, docCheck(b))
		if again := df268JSON(t, b); !bytes.Equal(df268Doc(t, again), b) || !reflect.DeepEqual(df268Value(t, []byte(again)), df268Value(t, []byte(g.Text))) {
			t.Errorf("%.80s gives %.80s", g.Text, again)
		}
	}
	for in, want := range map[string]string{
		` { "b" : 1.50 , "a" : [ ] } `: `{"a":[],"b":1.5}`, "1e21": "1e21", "100e18": "100000000000000000000", "1234.5e-9": "0.0000012345", "1.2345e-7": "1.2345e-7", "-12e300": "-1.2e301",
		`"\u001f\u007f\b\u2028/<"`: "\"\\u001f\u007f\\b\u2028/<\"", "-0": "0", "0e99999999999": "0", "1e+05": "100000", "1e-00000000000002": "0.01",
	} {
		if got := df268JSON(t, df268Doc(t, in)); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
	deep := func(n int) string { return strings.Repeat("[", n) + strings.Repeat("]", n) }
	df268Doc(t, deep(docMaxDepth))
	df268Doc(t, strings.Repeat("9", docMaxDigits))
	for _, in := range []string{"", " ", "nul", "truex", "01", "1.", ".5", "+1", "1e", "-", "NaN", "Infinity", "0x1", "[1,]", "[1 2]", "[", "{", `{"a"}`, `{"a":}`, `{"a":1,}`, `{a:1}`, `{'a':1}`, `{"a":1 "b":2}`, "1 2", "[]]",
		`"a`, "\"\n\"", `"\x"`, `"\u12g4"`, `"\ud800"`, `"\udc00"`, `"\ud800\u0041"`, "\"\xff\"", "\"\xed\xa0\x80\"", "\ufeff1", "//\n1", `{"a":1,"a":1}`, `{"a":1,"\u0061":2}`, "1e1000000001", "1e-1000000001", "1e99999999999999999999",
		strings.Repeat("9", docMaxDigits+1), deep(docMaxDepth + 1), strings.Repeat("[", 1<<20), `{"` + strings.Repeat("n", docMaxName+1) + `":1}`, `"` + strings.Repeat("x", docMaxBytes) + `"`} {
		if b, err := DocumentOf([]byte(in), DocRefuse); !errors.Is(err, errDocumentText) {
			t.Errorf("%.60q: %x %v", in, b[:min(len(b), 20)], err)
		}
	}
	if _, err := DocumentOf(make([]byte, docMaxText+1), DocRefuse); !errors.Is(err, errDocumentText) {
		t.Error(err)
	}
	twice := `{"a":1,"b":{"x":1,"x":2},"a":3}`
	if a, b := must2(DocumentOf([]byte(twice), DocFirst)), must2(DocumentOf([]byte(twice), DocLast)); df268JSON(t, a) != `{"a":1,"b":{"x":1}}` || df268JSON(t, b) != `{"a":3,"b":{"x":2}}` {
		t.Errorf("%s %s", df268JSON(t, a), df268JSON(t, b))
	}
	// Any byte that changes gives another document or none, and never one in a second form.
	r := rand.New(rand.NewPCG(268, 1))
	for range 60 {
		b := df268Doc(t, df268Gen(r, 0))
		for range 80 {
			c := bytes.Clone(b)
			switch i := r.IntN(len(c)); r.IntN(4) {
			case 0:
				c = slices.Delete(c, i, i+1)
			case 1:
				c = slices.Insert(c, i, byte(r.Uint32()))
			default:
				c[i] = byte(r.Uint32()) >> r.IntN(8)
			}
			df268Same(t, c)
		}
	}
	for _, x := range []string{"", "0a", "07", "0000", "0301", "04", "0400", "040000", "04000a", "040001", "040105" /* p -1 */, "06ff", "0800ff", "0802", "080201", "08020100ff", "0904010101016100010100" /* a twice */, "0902010162" /* cut */, "03808000"} {
		df268Same(t, must2(hex.DecodeString(x)))
	}
	if docCheck(must2(hex.DecodeString("040105"))) != nil {
		t.Error("0.5 is 5 * 10^-1")
	}
}

// df268Same: bytes pass the check exactly if they are what their own JSON is written as.
func df268Same(t testing.TB, b []byte) {
	t.Helper()
	ok := docCheck(b) == nil
	j, err := DocIn(b).AppendJSON(nil)
	if err != nil {
		if ok {
			t.Fatalf("%x passes, and cannot be read: %v", b, err)
		}
		return
	}
	again, err := DocumentOf(j, DocRefuse)
	if same := err == nil && bytes.Equal(again, b); same != ok {
		t.Fatalf("%x: check %v; as %s it is %x (%v)", b, docCheck(b), j, again, err)
	}
}

func FuzzDF268Form(f *testing.F) {
	r := rand.New(rand.NewPCG(268, 2))
	for range 20 {
		f.Add(df268Doc(f, df268Gen(r, 0)))
	}
	f.Fuzz(func(t *testing.T, b []byte) { df268Same(t, b) })
}

func FuzzDF268Text(f *testing.F) {
	f.Add([]byte(`{"a":[1,2.50,"x\u00e9\ud83d\ude00",null,true,{}],"b":{"c":-1e40}}`))
	f.Fuzz(func(t *testing.T, in []byte) {
		b, err := DocumentOf(in, DocRefuse)
		if err != nil {
			return
		}
		mustOK(t, docCheck(b))
		if !json.Valid(in) || !bytes.Equal(df268Doc(t, df268JSON(t, b)), b) {
			t.Fatalf("%q", in)
		}
		if len(in) < 200 && !bytes.ContainsAny(in, "eE") && !reflect.DeepEqual(df268Value(t, in), df268Value(t, []byte(df268JSON(t, b)))) {
			t.Fatalf("%q gives %s", in, df268JSON(t, b))
		}
	})
}

func FuzzDF268Path(f *testing.F) {
	for _, s := range []string{"$.a['b'][0][-1][*].*", "/a/0/~0~1", `$["a\"'"]['\'\u00e9']`} {
		f.Add(s)
	}
	d := DocIn(df268Doc(f, `{"a":[{"b":[1,2]},3],"0":{"1":4}}`))
	f.Fuzz(func(t *testing.T, s string) {
		p, err := ParseDocPath(s)
		if err != nil {
			return
		}
		mustOK(t, d.Select(p, func([]int, Doc) error { return nil }))
		if strings.HasPrefix(s, "/") {
			return
		}
		if q, err := ParseDocPath(p.String()); err != nil || !reflect.DeepEqual(p, q) {
			t.Fatalf("%q is %s: %v", s, p, err)
		}
	})
}

// Paths against a walk through what encoding/json read: what they lead to, in which order, and with which places.
func TestDF268Paths(t *testing.T) {
	d := DocIn(df268Doc(t, `{"a":{"b c":[1,{"x":2},{"x":3,"y":[4]}],"é":5,"'":6,"\"":7,"0":8,"":9},"1":{"2":10},"~/":null}`))
	for _, c := range []struct{ path, text, want string }{
		{"$", "$", "@"}, {"$.a['b c'][1].x", "$['a']['b c'][1]['x']", "2"}, {`$["a"]["é"]`, "$['a']['é']", "5"}, {`$.a['\u00e9']`, "$['a']['é']", "5"}, {`$.a.é`, "$['a']['é']", "5"}, {`$.a['\'']`, `$['a']['\'']`, "6"},
		{`$.a["'"]`, `$['a']['\'']`, "6"}, {`$.a["\""]`, `$['a']['"']`, "7"}, {`$.a['"']`, `$['a']['"']`, "7"}, {"$.a['']", "$['a']['']", "9"}, {"/a/b c/2/x", "$['a']['b c']['2']['x']", "3"}, {"/a/0", "$['a']['0']", "8"}, {"/a/", "$['a']['']", "9"},
		{"/1/2", "$['1']['2']", "10"}, {"/~0~1", "$['~/']", "null"}, {"/a/b c/01", "$['a']['b c']['01']", ""}, {"/a/b c/-", "$['a']['b c']['-']", ""}, {"$.a['b c'][-1].x", "$['a']['b c'][-1]['x']", "3"}, {"$.a['b c'][-4]", "$['a']['b c'][-4]", ""},
		{"$.a['b c'][3]", "$['a']['b c'][3]", ""}, {"$.a['b c'].x", "$['a']['b c']['x']", ""}, {"$.a[0]", "$['a'][0]", ""}, {"$.A", "$['A']", ""}, {"$.a['b c'][0].x", "$['a']['b c'][0]['x']", ""},
		{"$.a['b c'][*].x", "$['a']['b c'][*]['x']", "[1]2 [2]3"}, {"$.a['b c'][*]['y'][*]", "$['a']['b c'][*]['y'][*]", "[2 0]4"}, {"$['1'].*", "$['1'][*]", "[0]10"}, {"$.a['b c'][0][*]", "$['a']['b c'][0][*]", ""},
	} {
		p, err := ParseDocPath(c.path)
		if err != nil || p.String() != c.text {
			t.Errorf("%s: %s %v", c.path, p, err)
			continue
		}
		var got []string
		mustOK(t, d.Select(p, func(at []int, v Doc) error {
			s := string(must2(v.AppendJSON(nil)))
			if len(at) > 0 {
				s = fmt.Sprint(at) + s
			}
			got = append(got, s)
			return nil
		}))
		if c.want == "@" {
			c.want = string(must2(d.AppendJSON(nil)))
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%s: %q, want %q", c.path, got, c.want)
		}
		if v, ok, err := d.Find(p); p.Single() != (err == nil) || p.Single() && ok != (c.want != "") || ok && string(must2(v.AppendJSON(nil))) != c.want {
			t.Errorf("%s: found %v %v", c.path, ok, err)
		}
	}
	for _, s := range []string{"", "a", " $", "$ ", "$.", "$..a", "$[", "$[]", "$['a", "$['a'", "$[01]", "$[-0]", "$[+1]", "$[1.5]", "$[1:2]", "$[1,2]", "$['a','b']", "$[?@.a]", "$.a-b", "$.1", `$['\x']`, `$['\"']`, `$["\'"]`, "$['\n']", "/~", "/~2", "$[9007199254740993]", `$['\ud800']`, "$\xff",
		strings.Repeat("/a", docPathSteps+1), "$" + strings.Repeat(".a", docPathSteps+1)} {
		if p, err := ParseDocPath(s); !errors.Is(err, errDocument) {
			t.Errorf("%.40q: %s %v", s, p, err)
		}
	}
	// Random documents, every value of which is found by its path, from memory.
	r := rand.New(rand.NewPCG(268, 3))
	for range 60 {
		text := df268Gen(r, 0)
		d := DocIn(df268Doc(t, text))
		n := 0
		var walk func(v any, path string)
		walk = func(v any, path string) {
			if n++; n > 300 {
				return
			}
			p := must2(ParseDocPath(path))
			x, ok, err := d.Find(p)
			if err != nil || !ok || !reflect.DeepEqual(df268Value(t, must2(x.AppendJSON(nil))), v) {
				t.Fatalf("%s in %.200s: %v %v", path, text, ok, err)
			}
			if b := must2(x.Bytes()); docCheck(b) != nil || !bytes.Equal(df268Doc(t, string(must2(x.AppendJSON(nil)))), b) {
				t.Fatalf("%s: a part is no document", path)
			}
			switch v := v.(type) {
			case []any:
				if l := must2(x.Len()); l != len(v) {
					t.Fatal(l)
				}
				for i := range v {
					walk(v[i], path+fmt.Sprintf("[%d]", i-len(v)*r.IntN(2)))
				}
			case map[string]any:
				if l := must2(x.Len()); l != len(v) {
					t.Fatal(l)
				}
				for _, k := range slices.Sorted(maps.Keys(v)) {
					walk(v[k], path+string(docAppendStep(nil, k)))
				}
			}
		}
		walk(df268Value(t, []byte(text)), "$")
	}
}

func df268Key(s string) json.RawMessage { return json.RawMessage(strconv.Quote(s)) }

// A collection against a map of texts: batches with conditions and versions, kept sources, every generation read again, pages in both directions, exports of old generations.
func TestDF268Model(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.typedCreateAs(newUUIDv7(), DocumentSchema(), "docs")).ID
	type entry struct {
		text string
		kept bool
	}
	r := rand.New(rand.NewPCG(268, 4))
	now := map[string]entry{}
	gens := map[uint64]map[string]entry{1: {}}
	version := func(text string) string {
		sum := sha256.Sum256(df268Doc(t, text))
		return hex.EncodeToString(sum[:])
	}
	for step := range 32 {
		next := maps.Clone(now)
		b := &DocumentBatch{}
		fails := false
		for _, i := range r.Perm(25)[:1+r.IntN(12)] {
			k := fmt.Sprintf("k%02d", i)
			old, had := now[k]
			o := DocumentOp{ID: df268Key(k)}
			if r.IntN(8) == 0 && had {
				o.Version = version(old.text)
				if r.IntN(6) == 0 {
					o.Version, fails = version(`"another"`), fails || version(old.text) != version(`"another"`)
				}
			}
			switch x := r.IntN(10); {
			case x == 0:
				o.Op = "delete"
				delete(next, k)
			case x == 1 && o.Version != "":
				o.Op = "check"
			default:
				text := df268Gen(r, 0)
				if r.IntN(10) == 0 {
					text = `{"big":[` + strings.Repeat(`{"n":1.10,"s":"abcdefgh"},`, 1500) + df268Gen(r, 2) + `]}`
				}
				e := entry{text, r.IntN(2) == 0}
				o.Op = "put"
				if x == 2 {
					o.Op, fails = "insert", fails || had
				}
				if o.Source = e.kept; e.kept || r.IntN(2) == 0 {
					o.Text = []byte(text)
				} else {
					o.Doc = json.RawMessage(text)
				}
				next[k] = e
			}
			b.Ops = append(b.Ops, o)
		}
		res, err := s.DocumentsCommit(id, b)
		if fails != errors.Is(err, errRecordsCheck) || !fails && err != nil {
			t.Fatalf("step %d: %v, fails %v", step, err, fails)
		}
		if err != nil {
			continue
		}
		for i, o := range b.Ops {
			if e := next[strings.Trim(string(o.ID), `"`)]; (o.Op == "put" || o.Op == "insert") && res.Versions[i] != version(e.text) {
				t.Fatal("version")
			}
		}
		now = next
		gens[res.Root.Gen] = now
	}
	if len(gens) < 20 {
		t.Fatal(len(gens))
	}
	for gen, want := range gens {
		rd := must2(s.DocumentsOpen(id, gen, ""))
		keys := slices.Sorted(maps.Keys(want))
		for _, reverse := range []bool{false, true} {
			got := []string{}
			for q := (TypedScan{Limit: 7, Reverse: reverse}); ; {
				st, err := rd.Documents(q, func(d *StoredDocument) error {
					k := strings.Trim(rd.schema.keyText(d.Tuple()), `[]"`)
					got = append(got, k)
					e := want[k]
					if x := must2(d.AppendJSON(nil)); !reflect.DeepEqual(df268Value(t, x), df268Value(t, []byte(e.text))) || hex.EncodeToString(d.Version[:]) != version(e.text) {
						t.Fatalf("generation %d, %s: %.100s, want %.100s", gen, k, x, e.text)
					}
					if src, ok, err := d.Source(); err != nil || ok != e.kept || ok && string(src) != e.text {
						t.Fatalf("generation %d, %s: source %.100s %v %v, want %.100s", gen, k, src, ok, err, e.text)
					}
					return nil
				})
				mustOK(t, err)
				if q.After = st.Next; q.After == "" {
					break
				}
			}
			if reverse {
				slices.Reverse(got)
			}
			if !slices.Equal(got, keys) {
				t.Fatalf("generation %d: %q, want %q", gen, got, keys)
			}
		}
		if gen%5 == 0 { // an export says the same, whatever was committed since, and makes the same collection elsewhere
			for _, source := range []bool{false, true} {
				var b bytes.Buffer
				if e := must2(rd.Export(&b, source)); e.Documents != int64(len(want)) {
					t.Fatal(e)
				}
				d := newTestStore(t)
				to := must2(d.typedCreateAs(newUUIDv7(), DocumentSchema(), "")).ID
				read := func(text []byte) (ops []DocumentOp, err error) {
					err = (&DocumentsFile{Format: "export"}).Read(bytes.NewReader(text), func(o DocumentOp) error { ops = append(ops, o); return nil })
					return ops, err
				}
				ops := must2(read(b.Bytes()))
				if res := must2(d.DocumentsCommit(to, &DocumentBatch{Ops: ops})); source && res.Root.Contents() != rd.Root().Contents() {
					t.Fatalf("generation %d: another collection after an export with sources", gen)
				}
				x := must2(d.DocumentsOpen(to, 0, ""))
				mustOK(t, cmp.Or(x.Close()))
				cut := b.Bytes()
				for _, bad := range [][]byte{cut[:len(cut)-2], cut[:bytes.LastIndexByte(cut[:len(cut)-1], '\n')+1], append(bytes.Clone(cut), '\n'), bytes.Replace(cut, []byte(`"id":`), []byte(`"id": `), 1), nil} {
					if _, err := read(bad); !errors.Is(err, errDocument) {
						t.Fatalf("a damaged export is read: %v", err)
					}
				}
			}
		}
		mustOK(t, rd.Close())
	}
	c := must2(must2(s.DocumentsOpen(id, 0, "")).check(t.Context()))
	kept := int64(0)
	for _, e := range now {
		kept += int64(b2i(e.kept))
	}
	if c.Documents != int64(len(now)) || c.Sources != kept {
		t.Fatalf("%+v", c)
	}
	if v := must2(s.Verify(true)); !v.OK() {
		t.Fatal(v.Issues)
	}
}

// df268Big is a document of many versions, as a package index has: n objects of about 1 KiB in an object, and as many in an array.
func df268Big(n int, change func(l []string) []string) string {
	r := rand.New(rand.NewPCG(268, 5))
	l := make([]string, n)
	for i := range l {
		b := make([]byte, 600)
		for j := range b {
			b[j] = byte(r.Uint32())
		}
		l[i] = fmt.Sprintf(`{"id":%d,"dist":{"size":%d.5,"sum":"%s"},"tags":["a",null]}`, i, i, base64.StdEncoding.EncodeToString(b))
	}
	if change != nil {
		l = change(l)
	}
	var b strings.Builder
	b.WriteString(`{"versions":{`)
	for i, x := range l {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `"v%06d":%s`, i, x)
	}
	return b.String() + `},"list":[` + strings.Join(l, ",") + `]}`
}

// A large document: a path reads the chunks that it needs and no more, a change stores the chunks around it, and damage in a chunk is met where it is read.
func TestDF268Large(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.typedCreateAs(newUUIDv7(), DocumentSchema(), "")).ID
	put := func(text string) *DocumentResult {
		t.Helper()
		return must2(s.DocumentsCommit(id, &DocumentBatch{Ops: []DocumentOp{{Op: "put", ID: df268Key("p"), Doc: json.RawMessage(text)}}}))
	}
	const n = 4000
	first := put(df268Big(n, nil))
	rd := must2(s.DocumentsOpen(id, 0, ""))
	defer rd.Close()
	key := []TypedValue{TypedBytes("p")}
	whole := must2(rd.Document(key))
	if whole.Size < 6<<20 || first.ChunksNew < 50 {
		t.Fatalf("%d bytes, %d chunks", whole.Size, first.ChunksNew)
	}
	for _, c := range [][2]string{{"$.versions.v000000.id", "0"}, {"$.versions.v003999.dist.size", "3999.5"}, {"$.list[2000].id", "2000"}, {"$.list[-1].tags[1]", "null"}, {"$.versions.v9", ""}, {"$.list[4000]", ""}, {"/list/17/id", "17"}} {
		d := must2(rd.Document(key))
		v, ok, err := d.Find(must2(ParseDocPath(c[0])))
		mustOK(t, err)
		if ok != (c[1] != "") || ok && string(must2(v.AppendJSON(nil))) != c[1] {
			t.Fatalf("%s: %v", c[0], ok)
		}
		if k, b := d.Read(); k > 4 || b > d.Size/8 {
			t.Errorf("%s read %d chunks, %d bytes of %d", c[0], k, b, d.Size)
		}
	}
	if got := must2(whole.AppendJSON(nil)); !bytes.Equal(got, must2(DocIn(df268Doc(t, df268Big(n, nil))).AppendJSON(nil))) {
		t.Fatal("the whole document reads differently by its chunks")
	}
	if k, _ := whole.Read(); k > int64(first.ChunksNew)*11/10 {
		t.Errorf("to read all of it in order took %d reads of %d chunks", k, first.ChunksNew)
	}
	change := put(df268Big(n, func(l []string) []string { l[n/2] = `{"id":-1}`; return l }))
	if change.ChunksNew > 8 {
		t.Errorf("an element changed in an object and an array: %d new chunks of %d", change.ChunksNew, first.ChunksNew)
	}
	list := func(change func(l []string) []string) string {
		_, l, _ := strings.Cut(df268Big(n, change), `,"list":`)
		return strings.TrimSuffix(l, "}")
	}
	base := put(list(nil))
	moved := put(list(func(l []string) []string {
		return slices.Concat([]string{`{"id":"new"}`}, l, []string{`{"id":"last"}`})
	}))
	if moved.ChunksNew > 8 || base.ChunksNew > 2 { // the array's elements are as they were within the document before
		t.Errorf("elements before and after all others: %d new chunks (the array alone: %d)", moved.ChunksNew, base.ChunksNew)
	}
	// One chunk damaged: what is beside it is read, what is in it is refused.
	old := must2(rd.Document(key))
	at := len(old.large.v.chunks) * 3 / 4
	c := old.large.v.chunks[at]
	bad := docStoredOf(s, old.large.v)
	bad.v.chunks = slices.Clone(bad.v.chunks)
	bad.v.chunks[at].sum = old.large.v.chunks[0].sum
	x := Doc{bad, 0, old.Size}
	if _, ok, err := x.Find(must2(ParseDocPath("$.list[7].id"))); !ok || err != nil {
		t.Error(ok, err)
	}
	if _, err := x.AppendJSON(nil); !errors.Is(err, errRecordsNode) {
		t.Errorf("another chunk in the place of %x: %v", c.sum, err)
	}
}

// df268Ask sends one operation of the API to the store, and wants an error of a kind or an answer with every one of some parts.
func df268Ask(t *testing.T, s *Store, op string, q url.Values, body string, want ...any) string {
	t.Helper()
	v, err := s.recordsOp(t.Context(), op, q.Encode(), []byte(body))
	if kind, ok := want[0].(error); ok {
		if !errors.Is(err, kind) {
			t.Errorf("%s %s %s: %v, want %v", op, q.Encode(), body, err, kind)
		}
		return ""
	}
	if err != nil {
		t.Errorf("%s %s %s: %v", op, q.Encode(), body, err)
		return ""
	}
	got := string(must2(json.Marshal(v)))
	for _, w := range want {
		if !strings.Contains(got, w.(string)) {
			t.Errorf("%s %s %s: %s\nwant %s", op, q.Encode(), body, got, w)
		}
	}
	return got
}

// Documents beside other fields of a typed collection: batches, schemas, queries, relations, SQL, and what is refused.
func TestDF268Typed(t *testing.T) {
	s := newTestStore(t)
	for _, bad := range []string{`{"fields":[{"name":"k","type":"document"}],"key":["k"]}`, `{"fields":[{"name":"k","type":"int64"},{"name":"d","type":"document","nullable":true}],"key":["k"]}`,
		`{"fields":[{"name":"k","type":"int64"},{"name":"d","type":"document","default":{"a":1,"a":2}}],"key":["k"]}`} {
		if err := (&TypedSchema{}).UnmarshalJSON([]byte(bad)); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
	id := must2(s.TypedCreate(df244Schema(t, `{"fields":[{"name":"k","type":"int64"},{"name":"n","type":"int32","nullable":true}],"key":["k"]}`), "")).ID
	on := url.Values{"id": {id}}
	if r := must2(s.RecordsRootAt(id, 0)); r.Documents || slices.Contains(s.formatSnapshot().Features, docFeature) {
		t.Fatal("no document is there yet")
	}
	df268Ask(t, s, "GET document/scan", on, "", errDocument)
	must2(s.TypedCommit(id, &TypedBatch{Raw: []json.RawMessage{json.RawMessage(`{"op":"put","row":{"k":0,"n":1}}`)}}))
	df268Ask(t, s, "POST typed/batch", on, `{"evolve":[{"op":"add","field":{"name":"d","type":"document","optional":true}}],"ops":[
		{"op":"put","row":{"k":1,"n":1,"d": {"b":[{"x":1,"y":2},{"x":2,"y":1}],"p":12.50,"at":"2020-01-02T03:04:05Z","s":"one","t":true,"z":null,"big":18446744073709551615,"f":0.1}}},
		{"op":"put","row":{"k":2,"n":2,"d":null}},{"op":"put","row":{"k":3,"d":{"p":"12.50","s":7,"b":{"x":1},"big":1e400},"n":null}},{"op":"put","row":{"k":4,"n":4}}]}`, `"documents":true`, `"inserted":4`)
	if r := must2(s.RecordsRootAt(id, 0)); !r.Documents || r.raw[8] != 4 || !slices.Contains(s.formatSnapshot().Features, docFeature) {
		t.Fatalf("%+v", r)
	}
	df268Ask(t, s, "POST typed/batch", on, `{"ops":[{"op":"put","row":{"k":9,"d":{"a":1,"a":1}}}]}`, errDocumentText)
	df268Ask(t, s, "POST typed/batch", on, `{"ops":[{"op":"update","row":{"k":1,"n":9},"where":{"d":{"p":1}}}]}`, errRecordsCheck)
	df268Ask(t, s, "POST typed/batch", on, `{"ops":[{"op":"update","row":{"k":2,"n":3},"where":{"d": null }}]}`, `"updated":1`) // the document null
	df268Ask(t, s, "POST typed/batch", on, `{"ops":[{"op":"update","row":{"k":4,"n":5},"where":{"d":null}}]}`, errRecordsCheck) // no document
	get := url.Values{"id": {id}, "q": {`{"keys":[[0],[2],[3],[4]],"fields":["k","d"]}`}}
	df268Ask(t, s, "GET typed/get", get, "", `"rows":[{"k":0},{"k":2,"d":null},{"k":3,"d":{"b":{"x":1},"big":1e400,"p":"12.50","s":7}},{"k":4}]`)
	df268Ask(t, s, "GET document/get", url.Values{"id": {id}, "q": {`{"ids":[1,[2],0,7],"paths":[{"name":"x","path":"$.b[*].x"},{"path":"/p"},{"path":"$.z"}],"places":true}`}}, "",
		`"values":{"x":[{"at":[0],"value":1},{"at":[1],"value":2}],"/p":12.5,"$.z":null}}`, `"id":2,`, `"values":{"x":[]}},null,null]`)
	df268Ask(t, s, "GET document/get", url.Values{"id": {id}, "q": {`{"ids":[1],"source":true}`}}, "", `"doc":{`)
	df268Ask(t, s, "POST document/batch", on, `{"ops":[{"op":"put","id":5,"text":"e30=","source":true}]}`, errDocument) // no field for it
	df268Ask(t, s, "POST document/batch", on, `{"ops":[{"op":"put","id":4,"doc":[1]},{"op":"delete","id":9}]}`, `"absent":1`, `"versions":["`)
	df268Ask(t, s, "GET typed/get", url.Values{"id": {id}, "q": {`{"keys":[[4]]}`}}, "", `{"k":4,"n":4,"d":[1]}`) // other fields stay

	from := `{"version":1,"from":{"kind":"records","id":"` + id + `"},"select":["k",{"name":"v","expr":%s}],"where":%s}`
	rel := func(expr, where string, want ...any) {
		t.Helper()
		df268Ask(t, s, "POST relation", nil, fmt.Sprintf(from, expr, where), want...)
	}
	all := `{"op":"ge","args":[{"field":"k"},{"value":0}]}`
	doc := func(op, path, to string) string {
		if to != "" {
			to = `,"to":"` + to + `"`
		}
		return `{"op":"` + op + `","args":[{"field":"d"},{"value":"` + path + `"}]` + to + `}`
	}
	for _, c := range [][4]string{ // of documents 1 and 3
		{"try_doc_value", "$.p", "decimal(5,2)", `"12.50" null`}, {"try_doc_value", "$.p", "decimal(5,1)", `"12.5" null`}, {"try_doc_value", "$.p", "decimal(5,0)", `null null`}, {"try_doc_value", "$.p", "float64", `12.5 null`}, {"try_doc_value", "$.p", "text", `null "12.50"`},
		{"try_doc_value", "$.p", "int64", `null null`}, {"try_doc_value", "$.s", "text", `"one" null`}, {"try_doc_value", "$.s", "int32", `null 7`}, {"try_doc_value", "$.s", "uint32", `null 7`}, {"try_doc_value", "$.t", "bool", `true -`}, {"try_doc_value", "$.at", "timestamp", `"2020-01-02T03:04:05Z" -`},
		{"try_doc_value", "$.big", "uint64", `18446744073709551615 null`}, {"try_doc_value", "$.big", "int64", `null null`}, {"try_doc_value", "$.big", "float64", `18446744073709552000.0 null`}, {"try_doc_value", "$.big", "decimal(38,0)", `"18446744073709551615" null`}, {"try_doc_value", "$.f", "float64", `0.1 -`}, {"try_doc_value", "$.f", "float32", `0.1 -`},
		{"doc_value", "$.z", "int64", `null -`}, {"doc_query", "$.b[0]", "", `{"x":1,"y":2} -`}, {"doc_query", "$.b", "", `[{"x":1,"y":2},{"x":2,"y":1}] {"x":1}`}, {"doc_exists", "$.z", "", `true false`}, {"doc_exists", "$.b[*].x", "", `true false`}, {"doc_kind", "$.b", "", `"array" "object"`}, {"doc_len", "$.b", "", `2 1`}, {"doc_len", "$.s", "", `null null`},
	} {
		a, b, _ := strings.Cut(c[3], " ")
		if i := strings.Index(c[3], "] {"); i > 0 {
			a, b = c[3][:i+1], c[3][i+2:]
		}
		rel(doc(c[0], c[1], c[2]), `{"op":"in","args":[{"field":"k"},{"value":1},{"value":3}]}`, `{"k":1,"v":`+a+`}`, strings.Replace(`{"k":3,"v":`+b+`}`, `,"v":-`, "", 1)) // -: nothing is there, which is not null
	}
	rel(doc("doc_value", "$.p", "int64"), all, errRelValue)
	rel(doc("doc_value", "$.b", "text"), all, errRelValue)
	rel(doc("doc_value", "$.b[*].x", "int64"), all, errRel)
	rel(doc("doc_value", "$..x", "int64"), all, errRel)
	rel(doc("doc_value", "$.p", "document"), all, errRel)
	rel(doc("doc_value", "$.p", ""), all, errRel)
	rel(`{"op":"doc_kind","args":[{"field":"k"}]}`, all, errRel)
	rel(`{"op":"doc_kind","args":[{"field":"d"},{"field":"n"}]}`, all, errRel)
	rel(`{"op":"bytes","args":[{"field":"d"}]}`, all, errRel)
	rel(`{"op":"eq","args":[{"field":"d"},{"field":"d"}]}`, all, errRel)
	rel(`{"op":"coalesce","args":[{"field":"d"},{"field":"d"}]}`, all, errRel)
	rel(`{"op":"is_missing","args":[{"field":"d"}]}`, all, `{"k":0,"v":true}`, `{"k":2,"v":false}`)
	rel(`{"op":"is_missing","args":[`+doc("try_doc_value", "$.z", "text")+`]}`, all, `{"k":1,"v":false}`, `{"k":3,"v":true}`) // null is there
	rel(`{"op":"cast","args":[{"field":"d"}],"to":"text"}`, all, `{"k":3,"v":"{\"b\":{\"x\":1},\"big\":1e400,\"p\":\"12.50\",\"s\":7}"}`)
	rel(doc("doc_kind", "$", ""), `{"op":"gt","args":[`+doc("try_doc_value", "$.p", "float64")+`,{"value":12}]}`, `"rows":[{"k":1,"v":"object"}]`)

	query := func(q string, want ...any) {
		t.Helper()
		df268Ask(t, s, "POST query", nil, `{"version":1,"from":{"id":"`+id+`"},`+q[1:], want...)
	}
	query(`{"select":["k","d"],"where":{"field":"d","op":"is","state":"missing"}}`, `{"k":0}`)
	query(`{"select":["k"],"where":{"field":"d","op":"eq","value":1}}`, errQuery)
	query(`{"select":["k"],"order":[{"field":"d"}]}`, errQuery)

	sql := func(text string, want string) {
		t.Helper()
		var got []string
		_, err := s.SQL(t.Context(), &SQLRequest{Version: sqlVersion, SQL: text, From: map[string]SQLFrom{"t": {Records: id}}}, func(*SQLHead) error { return nil }, func(b []byte) error { got = append(got, string(b)); return nil })
		if want == "" {
			if !errors.Is(err, errSQL) && !errors.Is(err, errSQLOffers) {
				t.Errorf("%s: %q %v", text, got, err)
			}
			return
		}
		if err != nil || strings.Join(got, " ") != want {
			t.Errorf("%s: %q %v, want %s", text, got, err, want)
		}
	}
	sql(`SELECT k, d FROM t WHERE k >= 2 AND k < 4 ORDER BY k`, `[2,null] [3,{"b":{"x":1},"big":1e400,"p":"12.50","s":7}]`)
	sql(`SELECT count(d), count(*) FROM t`, `[4,5]`)
	sql(`SELECT k FROM t WHERE CAST(d AS text) LIKE '%12.50%' ORDER BY k LIMIT 1`, `[3]`)
	sql(`SELECT a.k, b.d FROM t a JOIN t b ON a.k = b.n WHERE a.k = 3`, `[3,null]`)
	for _, bad := range []string{`SELECT DISTINCT d FROM t`, `SELECT d, count(*) FROM t GROUP BY d`, `SELECT k FROM t ORDER BY d`, `SELECT min(d) FROM t`, `SELECT k FROM t WHERE d = 1`, `SELECT coalesce(d, d) FROM t`, `SELECT k FROM t WHERE d = d`, `SELECT count(DISTINCT d) FROM t`} {
		sql(bad, "")
	}
	query(`{"aggregate":[{"op":"count","field":"d"}]}`, `"aggregates":[4]`)
	must2(s.RecordsAnalyze(t.Context(), RecordsAt{ID: id}, nil))
	query(`{"aggregate":[{"op":"min","field":"d"}]}`, errQuery)
	if _, err := s.IndexCreate(IndexDef{Version: 1, Source: id, Format: "typed", Schema: hex.EncodeToString(must2(s.RecordsRootAt(id, 0)).SchemaHash[:]), Fields: []IndexField{{ID: 3, Type: "text"}}}, IndexRefreshOptions{}); err == nil {
		t.Error("an index of whole documents")
	}
	if _, err := s.GraphCreate(&GraphSchema{VertexProperties: []typedFieldJSON{{Name: "d", Type: TypedType{Kind: TypedDocument}, Optional: true}}, Labels: []GraphLabel{{Name: "L"}}, EdgeProperties: []typedFieldJSON{}, Types: []GraphType{}}, ""); err == nil {
		t.Error("a graph with documents as properties")
	}
	must2(s.TypedCommit(id, &TypedBatch{Evolve: []TypedChange{{Op: "drop", Name: "d"}}}))
	if r := must2(s.RecordsRootAt(id, 0)); !r.Documents {
		t.Error("old rows still have documents")
	}
	must2(s.TypedCheck(id, 0))
}

// Roots that come from elsewhere: a document in a second form, one that is none, a root that does not say what it has, and sources that are of something else.
func TestDF268Admission(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.typedCreateAs(newUUIDv7(), DocumentSchema(), "")).ID
	long := `{"a":"` + strings.Repeat("long ", 400) + `","b":1}`
	must2(s.DocumentsCommit(id, &DocumentBatch{Ops: []DocumentOp{{Op: "put", ID: df268Key("a"), Text: []byte(` {"x" : 1.0}`), Source: true}, {Op: "put", ID: df268Key("b"), Doc: json.RawMessage(long)}}}))
	var good bytes.Buffer
	must2(s.RecordsExport(&good, id, 0, 0))
	x := DocumentSchema()
	mustOK(t, x.seal())
	tuple := func(k string) string { return string(must2(x.Tuple([]TypedValue{TypedBytes(k)}))) }
	row := func(k string, d, src []byte) []RecordOp {
		vals := []TypedValue{TypedBytes(d), {}}
		if src != nil {
			vals[1] = TypedBytes(src)
		}
		b, large, err := x.encodeRow(vals, nil)
		mustOK(t, err)
		ops := []RecordOp{{Op: "put", Key: typedPartRow + tuple(k), Value: b}}
		for _, l := range large {
			ops = append(ops, RecordOp{Op: "put", Key: typedLargeKey(l.id, tuple(k)), Value: l.v.B})
		}
		return ops
	}
	mark := recTyped{1, x.hash, 2, false, true}
	unsorted := must2(hex.DecodeString("09040102010201026261" + "03020304"))
	badLong := slices.Concat([]byte{docText}, bytes.Repeat([]byte{0xff}, 3000))
	for _, c := range []struct {
		name string
		ops  []RecordOp
		mark recTyped
		ok   bool // the collection is whole; only the source is wrong
	}{
		{"no document", row("a", []byte{77}, nil), mark, false},
		{"members out of order", row("a", unsorted, nil), mark, false},
		{"a number in a second form", row("a", []byte{docPos, 0, 1}, nil), mark, false},
		{"a large one that is no text", row("b", badLong, nil), mark, false},
		{"an empty one", row("a", nil, nil), mark, false},
		{"a root without the mark", row("a", []byte{docNull}, nil), recTyped{1, x.hash, 2, false, false}, false},
		{"a root with vectors, which it has not", row("a", []byte{docNull}, nil), recTyped{1, x.hash, 2, true, true}, false},
		{"another source", row("a", df268Doc(t, "1"), []byte("2")), mark, true},
		{"a source that is no JSON", row("a", df268Doc(t, "1"), []byte("1 1")), mark, true},
	} {
		f := must2(s.RecordsImport(bytes.NewReader(good.Bytes()), true))
		rd := must2(s.RecordsOpen(f.ID, 0))
		unlock := s.recLock(f.ID)
		_, err := s.recApply(rd, &RecordBatch{Ops: c.ops}, &c.mark)
		unlock()
		rd.Close()
		mustOK(t, err)
		if _, err := s.TypedCheck(f.ID, 0); (err == nil) != c.ok {
			t.Errorf("%s: typed check: %v", c.name, err)
		}
		df268Ask(t, s, "GET document/check", url.Values{"id": {f.ID}}, "", map[bool]error{true: errRecordsCheck, false: errRecordsNode}[c.ok])
		var b bytes.Buffer
		must2(s.RecordsExport(&b, f.ID, 0, 0))
		if _, err := newTestStore(t).RecordsImport(&b, false); (err == nil) != c.ok {
			t.Errorf("%s: import: %v", c.name, err)
		}
		if c.ok {
			d := must2(s.DocumentsOpen(f.ID, 0, ""))
			e := must2(d.Document([]TypedValue{TypedBytes("a")}))
			if src, ok, err := e.Source(); !errors.Is(err, errRecordsCheck) || ok || src != nil {
				t.Errorf("%s: given out: %q", c.name, src)
			}
			d.Close()
		}
	}
	root := must2(s.RecordsRootAt(id, 0))
	for _, v := range []byte{0, 1, 2, 3, 5, 6} {
		b := bytes.Clone(root.raw[:len(root.raw)-4])
		b[8] = v
		b = appendCRC32C(b)
		if r, err := parseRecordsRoot(b); err == nil && r.Documents && !r.Vectors {
			t.Errorf("version %d reads as 4", v)
		}
	}
}

func appendCRC32C(b []byte) []byte {
	c := crc32.Checksum(b, castagnoliTable)
	return append(b, byte(c), byte(c>>8), byte(c>>16), byte(c>>24))
}

// Documents go with their collection: forks, merges by field, transactions, archives, a server with owners.
func TestDF268Elsewhere(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.typedCreateAs(newUUIDv7(), DocumentSchema(), "")).ID
	on := url.Values{"id": {id}}
	commit := func(id, k, text string) {
		t.Helper()
		must2(s.DocumentsCommit(id, &DocumentBatch{Ops: []DocumentOp{{Op: "put", ID: df268Key(k), Doc: json.RawMessage(text)}}}))
	}
	big := df268Big(200, nil)
	commit(id, "a", `{"v":1}`)
	commit(id, "b", big)
	fork := must2(s.RecordsFork(id, 0, ""))
	if !fork.Documents {
		t.Fatal("a fork without the mark")
	}
	commit(fork.ID, "a", `{"v":2}`)
	commit(fork.ID, "c", `{"v":[3]}`)
	commit(id, "d", `null`)
	if m := must2(s.RecordsMerge(id, &RecordsMergeRequest{From: RecordsAt{ID: fork.ID}})); m.Status != "merged" || !m.Root.Documents {
		t.Fatalf("%+v", m)
	}
	scan := `"doc":{"v":2}},`
	df268Ask(t, s, "GET document/scan", url.Values{"id": {id}, "q": {`{"paths":[{"path":"$.v"}]}`}}, "", `"id":"a"`, `"values":{"$.v":2}`, `"values":{"$.v":[3]}`, `"id":"d"`, `"values":{}`)
	df268Ask(t, s, "GET document/scan", url.Values{"id": {id}, "q": {`{"prefix":["a"]}`}}, "", strings.TrimSuffix(scan, ","))
	commit(fork.ID, "a", `{"v":3}`)
	commit(id, "a", `{"v":4}`)
	if m := must2(s.RecordsMerge(id, &RecordsMergeRequest{From: RecordsAt{ID: fork.ID}})); m.Status != "conflict" || m.ConflictCount != 1 {
		t.Fatalf("one document changed on both sides: %+v", m)
	}
	must2(s.RecordsMerge(id, &RecordsMergeRequest{From: RecordsAt{ID: fork.ID}, Prefer: "theirs"}))
	df268Ask(t, s, "GET document/get", url.Values{"id": {id}, "q": {`{"ids":["a"]}`}}, "", `{"v":3}`)
	head := must2(s.RecordsRootAt(id, 0))
	df268Ask(t, s, "POST revert", url.Values{"id": {id}, "gen": {"2"}, "expect": {fmt.Sprint(head.Gen)}}, "", `{`)
	if r := must2(s.RecordsRootAt(id, 0)); !r.Documents || r.Contents() != must2(s.RecordsRootAt(id, 2)).Contents() {
		t.Fatal("reverted to another state")
	}
	commit(id, "b", big)
	must2(s.TypedCheck(id, 0))

	name := filepath.Join(t.TempDir(), "a.zsa")
	f := must2(os.Create(name))
	must2(writeArchive(s, nil, must2(s.archiveSelect(true, nil, nil)), f, archiveOptions{codec: archLZMA}))
	mustOK(t, f.Close())
	d := t.TempDir()
	must2(importArchiveFiles(d, []string{name}, nil))
	x := must2(OpenStore(d))
	defer x.Close()
	for _, gen := range must2(s.RecordsGenerations(id)) {
		if !slices.Contains(must2(x.RecordsGenerations(id)), gen) {
			continue
		}
		var a, b bytes.Buffer
		r1, r2 := must2(s.DocumentsOpen(id, gen, "")), must2(x.DocumentsOpen(id, gen, ""))
		must2(r1.Export(&a, true))
		must2(r2.Export(&b, true))
		r1.Close()
		r2.Close()
		if !bytes.Equal(a.Bytes(), b.Bytes()) {
			t.Fatalf("generation %d reads differently out of the archive", gen)
		}
	}
	if !slices.Contains(x.formatSnapshot().Features, docFeature) {
		t.Fatal("the archive's import left out the feature")
	}

	cfg := df145Serve(t, s)
	df231Owner(t, s, "one")
	df231Owner(t, s, "two")
	call := func(c syncClientConfig, op string, q url.Values, body string, want int) []byte {
		t.Helper()
		method, path, _ := strings.Cut(op, " ")
		resp, data, err := c.signAndDo(t.Context(), method, zeros3RecordsPrefix+path+"?"+q.Encode(), []byte(body), nil)
		mustOK(t, err)
		if resp.StatusCode != want {
			t.Fatalf("%s: %d %s", op, resp.StatusCode, data)
		}
		return data
	}
	a, b := df231At(cfg, "one"), df231At(cfg, "two")
	var root RecordsRoot
	mustOK(t, json.Unmarshal(call(a, "POST document/create", nil, "", 200), &root))
	on = url.Values{"id": {root.ID}}
	call(a, "POST document/batch", on, `{"ops":[{"op":"insert","id":"x","doc":{"a":[1,2]}}]}`, 200)
	call(a, "POST document/batch", on, `{"ops":[{"op":"insert","id":"x","doc":{"a":[1,2]}}]}`, 412)
	call(a, "POST document/batch", on, `{"expect":1,"ops":[{"op":"delete","id":"x"}]}`, 409)
	call(a, "POST document/batch", on, `{"ops":[{"op":"insert","id":"y","doc":{"a":1,"a":2}}]}`, 422)
	call(a, "POST document/batch", on, `{"ops":[{"op":"upsert","id":"y","doc":1}]}`, 400)
	call(a, "GET document/get", url.Values{"id": {root.ID}, "q": {`{"ids":["x"],"paths":[{"path":"$..a"}]}`}}, "", 400)
	if got := call(a, "GET document/get", url.Values{"id": {root.ID}, "q": {`{"ids":["x"],"paths":[{"path":"$.a[-1]"}]}`}}, "", 200); !bytes.Contains(got, []byte(`{"$.a[-1]":2}`)) {
		t.Fatalf("%s", got)
	}
	if got := call(a, "GET document/export", on, "", 200); !bytes.Contains(got, []byte(`{"id":"x","doc":{"a":[1,2]}}`)) || !bytes.Contains(got, []byte(`"documents":1`)) {
		t.Fatalf("%s", got)
	}
	call(a, "GET document/check", on, "", 200)
	for _, op := range []string{"POST document/batch", "GET document/get", "GET document/scan", "GET document/export", "GET document/check"} {
		call(b, op, on, `{"ops":[{"op":"delete","id":"x"}]}`, 404)
	}
}

// Readers of pinned generations beside writers and retention see one state each.
func TestDF268Together(t *testing.T) {
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	id := must2(s.typedCreateAs(newUUIDv7(), DocumentSchema(), "")).ID
	pad := strings.Repeat("0123456789abcdef", 6000)
	batch := func(v int) *DocumentBatch { // in each generation all documents say the same number, near their front and at their end
		b := &DocumentBatch{}
		for i := range 8 {
			b.Ops = append(b.Ops, DocumentOp{Op: "put", ID: df268Key(fmt.Sprint(i)), Doc: json.RawMessage(fmt.Sprintf(`{"a":%d,"pad":["%s%d"],"z":{"v":%d}}`, v, pad, i, v))})
		}
		return b
	}
	must2(s.DocumentsCommit(id, batch(0)))
	stop := make(chan struct{})
	var readers, writer sync.WaitGroup
	fail := make(chan error, 8)
	paths := []DocPath{must2(ParseDocPath("$.a")), must2(ParseDocPath("$.z.v"))}
	for range 4 {
		readers.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				r, err := s.DocumentsOpen(id, 0, "")
				if errors.Is(err, errNoSuchRecords) { // retention was faster than the open
					continue
				}
				if err != nil {
					fail <- err
					return
				}
				seen := map[string]bool{}
				n := 0
				_, err = r.Documents(TypedScan{}, func(d *StoredDocument) error {
					n++
					for _, p := range paths {
						v, ok, err := d.Find(p)
						if err != nil || !ok {
							return fmt.Errorf("%v %v", ok, err)
						}
						seen[string(must2(v.AppendJSON(nil)))] = true
					}
					return nil
				})
				r.Close()
				if err != nil || n != 8 || len(seen) != 1 {
					fail <- fmt.Errorf("%d documents say %v: %v", n, seen, err)
					return
				}
			}
		})
	}
	writer.Go(func() {
		for v := range 30 {
			if _, err := s.DocumentsCommit(id, batch(v+1)); err != nil {
				fail <- err
				return
			}
			if v%4 == 3 {
				if _, err := s.RecordsRetain(id, 2); err != nil {
					fail <- err
					return
				}
			}
		}
	})
	writer.Wait()
	close(stop)
	readers.Wait()
	select {
	case err := <-fail:
		t.Fatal(err)
	default:
	}
	must2(must2(s.DocumentsOpen(id, 0, "")).check(t.Context()))
}

// The command, offline and against a server: files of every format, texts byte for byte, conditions, pages, exports that are cut.
func TestDF268CLI(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "zeros3")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	dir := t.TempDir()
	served := newTestStore(t)
	cfg := df145Serve(t, served)
	file := func(name, data string) string {
		p := filepath.Join(dir, name)
		mustOK(t, os.WriteFile(p, []byte(data), 0o644))
		return p
	}
	var exports []string
	for _, at := range [][]string{{"-store", filepath.Join(dir, "S")}, {"-endpoint", cfg.Endpoint, "-region", cfg.Region, "-access-key", cfg.Creds.AccessKeyID, "-secret-key", cfg.Creds.SecretAccessKey}} {
		run := func(ok bool, args ...string) (string, string) {
			t.Helper()
			c := exec.Command(bin, slices.Concat([]string{"document", args[0]}, at, args[1:])...)
			var out, errs bytes.Buffer
			c.Stdout, c.Stderr = &out, &errs
			if err := c.Run(); (err == nil) != ok {
				t.Fatalf("%q: %v %s", args, err, errs.String())
			}
			return out.String(), errs.String()
		}
		is := func(want string, args ...string) {
			t.Helper()
			if got, _ := run(true, args...); got != want {
				t.Fatalf("%q: %q, want %q", args, got, want)
			}
		}
		var root RecordsRoot
		made, _ := run(true, "create", "-note", "n")
		mustOK(t, json.Unmarshal([]byte(made), &root))
		id := root.ID
		line := `{ "id" : "a" , "n" : 1.50, "html":"<&>" }`
		run(true, "import", id, file("l.jsonl", line+"\n\n"+`{"id":17,"n":[1,{"m":2}]}`), "-id", "$.id", "-source", "-batch", "1")
		is(line, "get", id, "a", "-source")
		is(`{"html":"<&>","id":"a","n":1.5}`+"\n", "get", id, "a")
		is(`{"m":2,"$.n[0]":1}`+"\n", "get", id, "17", "-path", "m=$.n[-1].m", "-path", "$.n[0]", "-path", "$.none")
		if _, e := run(false, "import", id, file("again.jsonl", `{"id":"b"}`+"\n"+`{"id":"a"}`), "-id", "$.id"); !strings.Contains(e, "present") {
			t.Fatal(e)
		}
		if _, e := run(false, "import", id, file("none.jsonl", `{"x":1}`), "-id", "$.id"); !strings.Contains(e, "document 1") {
			t.Fatal(e)
		}
		run(true, "import", id, file("arr.json", ` [ {"id":"a","v":2} , {"id":"c","twice":1,"twice":2} ] `), "-format", "array", "-id", "/id", "-replace", "-duplicates", "last")
		is(`{"id":"c","twice":2}`+"\n", "get", id, "c")
		if _, e := run(false, "get", id, "a", "-source"); !strings.Contains(e, "not kept") {
			t.Fatal(e)
		}
		run(false, "get", id, "nobody")
		is(line, "get", id, "a", "-source", "-gen", "2")
		put, _ := run(true, "put", id, "d", file("d.json", `[1, 2]`), "-if", "absent", "-source")
		var res DocumentResult
		mustOK(t, json.Unmarshal([]byte(put), &res))
		run(false, "put", id, "d", file("d2.json", `[3]`), "-if", "absent")
		run(true, "put", id, "d", file("d2.json", `[3]`), "-version", res.Versions[0])
		run(false, "put", id, "d", file("d3.json", `[4]`), "-version", res.Versions[0])
		run(true, "batch", id, file("ops", `{"op":"check","id":"d","if":"present"}`+"\n"+`{"op":"put","id":"e","doc":null}`))
		run(true, "delete", id, "c", "-if", "present")
		var all []string
		for after := ""; ; {
			out, next := run(true, "scan", id, "-limit", "2", "-after", after, "-path", "$.id", "-gen", "0")
			all = append(all, strings.Split(strings.TrimSpace(out), "\n")...)
			if after = strings.TrimSpace(next); after == "" {
				break
			}
		}
		if len(all) != 4 || !strings.Contains(all[0], `"id":"17"`) || !strings.HasSuffix(all[3], `"values":{}}`) {
			t.Fatalf("%q", all)
		}
		out := filepath.Join(dir, "e.jsonl")
		run(true, "export", id, "-source", "-out", out)
		text := string(must2(os.ReadFile(out)))
		std, _ := run(true, "export", id, "-source")
		if std != text {
			t.Fatal("two exports of one generation differ")
		}
		_, lines, _ := strings.Cut(text, "\n") // what it is of comes first and differs
		exports = append(exports, lines[:strings.LastIndex(strings.TrimSpace(lines), "\n")])
		made, _ = run(true, "create")
		mustOK(t, json.Unmarshal([]byte(made), &root))
		run(true, "import", root.ID, out, "-format", "export")
		is("[3]\n", "get", root.ID, "d")
		_, e := run(false, "import", root.ID, file("cut", text[:len(text)-30]), "-format", "export", "-replace")
		if !strings.Contains(e, "last line") {
			t.Fatal(e)
		}
		if got, _ := run(true, "check", root.ID); !strings.Contains(got, `"documents": 4`) || !strings.Contains(got, `"sources": 1`) {
			t.Fatal(got)
		}
		run(false, "export", id, "-gen", "99", "-out", filepath.Join(dir, "never"))
		if l := must2(filepath.Glob(filepath.Join(dir, ".zeros3-documents-*"))); len(l) != 0 {
			t.Fatal(l)
		}
		if _, err := os.Stat(filepath.Join(dir, "never")); err == nil {
			t.Fatal("an export that failed has a file")
		}
	}
	if exports[0] != exports[1] {
		t.Fatal("the server exports other lines than the command")
	}
}
