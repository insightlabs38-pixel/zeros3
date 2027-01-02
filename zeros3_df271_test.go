package main

// Tests of section 16zz33 (DF271): documents in queries, and files of them. What paths, functions and JSON_TABLE mean is judged by PostgreSQL 18.6 (testdata/df271: random documents and
// queries with its answers, code/random_pg.py); what a text is by encoding/json; rows of arrays also by a model here that walks decoded values.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

type df271Query struct {
	SQL   string      `json:"sql"`
	Kind  int         `json:"kind"` // 1: the last column is a JSON text
	Error string      `json:"error"`
	Rows  [][]*string `json:"rows"`
}

type df271Golden struct {
	Docs    []string     `json:"docs"`
	Queries []df271Query `json:"queries"`
}

func df271Read(t testing.TB, file string) (g df271Golden) {
	t.Helper()
	b, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(b, &g)
	}
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// df271Put makes a collection of records.
func df271Put(t testing.TB, s *Store, id string, kv ...string) *RecordsRoot {
	t.Helper()
	if id == "" {
		r, err := s.RecordsCreate("")
		if err != nil {
			t.Fatal(err)
		}
		id = r.ID
	}
	b := &RecordBatch{}
	for i := 0; i < len(kv); i += 2 {
		b.Ops = append(b.Ops, RecordOp{Op: "put", Key: kv[i], Value: []byte(kv[i+1])})
	}
	r, err := s.RecordsCommit(id, b)
	if err != nil {
		t.Fatal(err)
	}
	return r.Root
}

// df271Cells are the rows of an answer as psql writes their values.
func df271Cells(a *df259Answer, kind int) (out []string) {
	for _, r := range a.rows {
		l := make([]string, len(r))
		for i, v := range r {
			switch x := v.(type) {
			case nil:
				l[i] = `\N`
			case bool:
				l[i] = map[bool]string{true: "t", false: "f"}[x]
			case string:
				if l[i] = x; kind != 1 && (x == "true" || x == "false") { // JSON's true as a text: PostgreSQL writes t
					l[i] = x[:1]
				}
			default:
				l[i] = fmt.Sprint(x)
			}
			if kind == 1 && i == len(r)-1 && v != nil {
				l[i] = df271Canon(l[i])
			}
		}
		out = append(out, strings.Join(l, "\x1f"))
	}
	slices.Sort(out)
	return out
}

func df271Canon(s string) string {
	d := json.NewDecoder(strings.NewReader(s))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return "no JSON: " + s
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// df271Judge asks the queries of g, and says which answers are not those of PostgreSQL.
func df271Judge(t *testing.T, s *Store, g *df271Golden, most int) (bad int) {
	t.Helper()
	var kv []string
	for i, d := range g.Docs {
		kv = append(kv, fmt.Sprintf("%03d", i), d)
	}
	id := df271Put(t, s, "", kv...).ID
	for i := range g.Queries {
		q := &g.Queries[i]
		sql := strings.NewReplacer("d.id", "d._id", "d.doc", "d._doc").Replace(q.SQL)
		a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: sql, From: map[string]SQLFrom{"d": {Records: id}}})
		if q.Error != "" {
			if err == nil {
				t.Errorf("%s: an answer, where PostgreSQL says %s", sql, q.Error)
				bad++
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", sql, err)
			bad++
			continue
		}
		var want []string
		for _, r := range q.Rows {
			l := make([]string, len(r))
			for k, c := range r {
				if l[k] = `\N`; c != nil {
					if l[k] = *c; q.Kind == 1 && k == len(r)-1 {
						l[k] = df271Canon(*c)
					}
				}
			}
			want = append(want, strings.Join(l, "\x1f"))
		}
		slices.Sort(want)
		if got := df271Cells(a, q.Kind); !slices.Equal(got, want) {
			bad++
			k := 0
			for k < len(got) && k < len(want) && got[k] == want[k] {
				k++
			}
			t.Errorf("%s: %d rows, not %d; at %d %q, not %q", sql, len(got), len(want), k, got[k:min(k+1, len(got))], want[k:min(k+1, len(want))])
		}
		if bad >= most {
			break
		}
	}
	return bad
}

func TestDF271Golden(t *testing.T) {
	g := df271Read(t, "testdata/df271/golden.json")
	df271Judge(t, newTestStore(t), &g, 10)
}

// TestDF271Text compares what a text is with encoding/json, and its nodes with decoded values.
func TestDF271Text(t *testing.T) {
	for _, x := range []string{`{}`, `[]`, ` [1, 2.5e-3 ,{"a":[null,true,false]}] `, `"\u00e9\n\ud83d\ude00/\/"`, `0`, `-0`, `-`, `01`, `1.`, `.5`, `1e`, `1e+`, `1E-2`, `{"a"}`, `{"a":}`, `{"a":1,}`, `[1,]`, `[1 2]`, `{a:1}`,
		`"`, `"\`, `"\u12`, `"\x"`, "\"\n\"", "\"\x7f\"", "\"\xff\"", `tru`, `truex`, `null null`, ``, ` `, `[`, `{`, `{"a":1`, `[[[]]`, `{"a":{"b":[{"c":1},{"c":2}]},"a":3}`, `{"":1}`, `1a`, `"12345678\"abcdefgh"`, "\"1234567\x01\"", `[1]]`, `{]`, `[}`} {
		nodes, err := djParse([]byte(x), nil)
		if (err == nil) != (json.Valid([]byte(x)) && typedJSONText([]byte(x)) == nil) {
			t.Errorf("%q: %v", x, err)
		}
		if err != nil {
			if !errors.Is(err, errDocText) {
				t.Errorf("%q: %v", x, err)
			}
			continue
		}
		df271Nodes(t, &djDoc{[]byte(x), nodes})
	}
	for _, x := range []string{`"\ud800"`, `"\udc00\ud800"`, `"\ud800\u0041"`} { // encoding/json would repair them
		if _, err := djParse([]byte(x), nil); !errors.Is(err, errDocText) {
			t.Errorf("%s: %v", x, err)
		}
	}
	if _, err := djParse([]byte(strings.Repeat("[", djMaxDepth)+strings.Repeat("]", djMaxDepth)), nil); err != nil {
		t.Error(err)
	}
	if _, err := djParse([]byte(strings.Repeat("[", djMaxDepth+1)+strings.Repeat("]", djMaxDepth+1)), nil); !errors.Is(err, errDocText) {
		t.Error("a text that is too deep:", err)
	}
}

// df271Nodes compares the nodes of a document with what encoding/json reads of its text.
func df271Nodes(t testing.TB, d *djDoc) {
	t.Helper()
	var look func(n uint32) any
	look = func(n uint32) any {
		x := &d.nodes[n]
		switch x.kind {
		case '{':
			m := map[string]any{}
			for k := n + 1; k < x.next; k = d.nodes[k+1].next {
				m[string(d.str(k))] = look(k + 1)
			}
			return m
		case '[':
			l := []any{}
			for k := n + 1; k < x.next; k = d.nodes[k].next {
				l = append(l, look(k))
			}
			return l
		case '"':
			return string(d.str(n))
		case '0':
			return json.Number(d.raw(n))
		case 't', 'f':
			return x.kind == 't'
		}
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(d.text))
	dec.UseNumber()
	var want any
	if err := dec.Decode(&want); err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(look(0))
	if b, _ := json.Marshal(want); !bytes.Equal(a, b) {
		t.Errorf("%s: %s, not %s", d.text, a, b)
	}
}
