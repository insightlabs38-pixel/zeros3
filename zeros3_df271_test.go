package main

// Tests of section 16zz33 (DF271): documents in queries, and files of them. What paths, functions and JSON_TABLE mean is judged by PostgreSQL 18.6 (testdata/df271: random documents and
// queries with its answers, code/random_pg.py); what a text is by encoding/json; rows of arrays also by a model here that walks decoded values.

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"math/big"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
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

// df271Docs are records for the tests below, by key.
var df271Docs = []string{
	"a", `{"id":"a","tags":["x","y"],"items":[{"sku":"p","qty":1},{"sku":"q","qty":5}],"n":1.50,"by":{"name":"Ann"}}`,
	"b", `{"id":"b","tags":[],"items":[{"sku":"p","qty":5},{"sku":"q","qty":1}],"n":null}`,
	"c", `{"id":"c","tags":"x","items":{"sku":"p","qty":5},"n":"7"}`,
	"d", `{"id":"d","items":null}`,
	"e", `{"id":"e","tags":[["x"]],"items":[{"sku":"p","qty":5},{"sku":"p","qty":5}],"n":12345678901234567890123}`,
}

// df271Says compares an answer, rows in any order, each cell as fmt writes it.
func df271Says(t *testing.T, s *Store, from map[string]SQLFrom, sql string, want ...string) *df259Answer {
	t.Helper()
	a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: sql, From: from})
	if err != nil {
		t.Errorf("%s: %v", sql, err)
		return nil
	}
	var got []string
	for _, r := range a.rows {
		l := make([]string, len(r))
		for i, v := range r {
			l[i] = fmt.Sprint(v)
		}
		got = append(got, strings.Join(l, "|"))
	}
	if !strings.Contains(sql, "ORDER BY") {
		slices.Sort(got)
		slices.Sort(want)
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s\n got %q\nwant %q", sql, got, want)
	}
	return a
}

// TestDF271Meaning has what PostgreSQL does not judge: where this section says something else or more, and what each thing looks like.
func TestDF271Meaning(t *testing.T) {
	s := newTestStore(t)
	from := map[string]SQLFrom{"d": {Records: df271Put(t, s, "", df271Docs...).ID}}
	for _, c := range [][]string{
		// One element has both, or two have one each.
		{`SELECT _id FROM d WHERE JSON_EXISTS(_doc, '$.items[*] ? (@.sku == "p" && @.qty == 5)')`, "b", "c", "e"},
		{`SELECT _id FROM d WHERE JSON_EXISTS(_doc, '$.items[*] ? (@.sku == "p")') AND JSON_EXISTS(_doc, '$.items[*] ? (@.qty == 5)')`, "a", "b", "c", "e"},
		{`SELECT d._id FROM d, JSON_TABLE(d._doc, '$.items[*]' COLUMNS (sku text, qty int)) i WHERE i.sku = 'p' AND i.qty = 5`, "b", "c", "e", "e"}, // items, so e is there twice
		{`SELECT _id FROM d WHERE JSON_EXISTS(_doc, 'strict $.items[*] ? (@.sku == "p" && @.qty == 5)')`, "b", "e"},
		// Missing, null and a value.
		{`SELECT _id, JSON_EXISTS(_doc, '$.n'), JSON_VALUE(_doc, '$.n'), JSON_QUERY(_doc, '$.n'), JSON_VALUE(_doc, '$.n' DEFAULT 'none' ON EMPTY) FROM d`,
			"a|true|1.50|1.50|1.50", "b|true|<nil>|null|<nil>", "c|true|7|\"7\"|7", "d|false|<nil>|<nil>|none", "e|true|12345678901234567890123|12345678901234567890123|12345678901234567890123"},
		{`SELECT _id, JSON_VALUE(_doc, '$.n' RETURNING decimal(38,1)), JSON_VALUE(_doc, '$.n' RETURNING bigint DEFAULT -1 ON ERROR) FROM d`, "a|1.5|-1", "b|<nil>|<nil>", "c|7.0|7", "d|<nil>|<nil>", "e|12345678901234567890123.0|-1"},
		{`SELECT _id FROM d WHERE JSON_EXISTS(_doc, '$.n ? (@ == 1.5)')`, "a"},
		{`SELECT _id FROM d WHERE JSON_EXISTS(_doc, '$.n ? (@ > 12345678901234567890122.9999)')`, "e"},
		{`SELECT _id FROM d WHERE JSON_EXISTS(_doc, '$.n ? ((@ < 8) is unknown)')`, "c"},
		{`SELECT JSON_VALUE('{"x":1.0}', '$.x' RETURNING int), JSON_VALUE('{"x":1e2}', '$.x'), JSON_VALUE('{"x":true}', '$.x'), JSON_VALUE('1', '$' RETURNING boolean)`, "1|1e2|true|<nil>"},
		{`SELECT JSON_VALUE('{"x":"2026-01-02"}', '$.x' RETURNING date), JSON_VALUE('{"x":"2026-01-02T03:04:05Z"}', '$.x' RETURNING timestamp)`, "2026-01-02|2026-01-02T03:04:05Z"},
		{`SELECT JSON_QUERY(' { "a" : [ 1 , 2.50 ] } ', '$.a'), JSON_QUERY('{"a":"\u00e9"}', '$.a'), JSON_QUERY('{"a":"\u00e9"}', '$.a' OMIT QUOTES)`, `[ 1 , 2.50 ]|"\u00e9"|é`},
		{`SELECT JSON_VALUE('{"a":1,"a":2}', '$.a'), JSON_QUERY('{"a":1,"b":3,"a":2}', '$.*' WITH WRAPPER)`, "2|[3,2]"},
		// Arrays as rows.
		{`SELECT d._id, t.n, t.tag FROM d, JSON_TABLE(d._doc, '$.tags[*]' COLUMNS (n FOR ORDINALITY, tag text PATH '$')) t`, "a|1|x", "a|2|y", "c|1|x", "e|1|<nil>"},
		{`SELECT d._id, t.tag FROM d LEFT JOIN JSON_TABLE(d._doc, '$.tags[*]' COLUMNS (tag text PATH '$')) t ON true`, "a|x", "a|y", "b|<nil>", "c|x", "d|<nil>", "e|<nil>"},
		{`SELECT d._id, t.tag FROM d LEFT JOIN JSON_TABLE(d._doc, '$.tags[*]' COLUMNS (tag text PATH '$')) t ON true WHERE t.tag = 'x'`, "a|x", "c|x"},
		{`SELECT d._id, t.sku, t.tag FROM d, JSON_TABLE(d._doc, '$' COLUMNS (NESTED PATH '$.items[*]' COLUMNS (sku text), NESTED '$.tags[*]' COLUMNS (tag text PATH '$'))) t WHERE d._id = 'a'`,
			"a|p|<nil>", "a|q|<nil>", "a|<nil>|x", "a|<nil>|y"},
		{`SELECT count(*), sum(t.qty) FROM d, JSON_TABLE(d._doc, '$.items[*]' COLUMNS (qty int)) t`, "8|27"},
		{`SELECT t.sku, sum(t.qty) AS q FROM d JOIN JSON_TABLE(d._doc, '$.items[*]' COLUMNS (sku text, qty int)) t ON t.qty > 1 GROUP BY t.sku ORDER BY t.sku`, "p|20", "q|5"},
		{`SELECT i.sku, t.tag FROM d, JSON_TABLE(d._doc, '$.items[*]' COLUMNS (sku text)) i, JSON_TABLE(d._doc, '$.tags[*]' COLUMNS (tag text PATH '$')) t WHERE d._id = 'a'`, "p|x", "p|y", "q|x", "q|y"},
		{`SELECT t.j, t.e FROM JSON_TABLE('[{"a":[1,2]},{}]', '$[*]' COLUMNS (j jsonb PATH '$.a', e int EXISTS PATH '$.a')) t`, "[1,2]|1", "<nil>|0"},
		{`SELECT t.b FROM JSON_TABLE('[1,2,3]', '$[*] ? (@ >= $lo)' PASSING 2 AS lo COLUMNS (b boolean EXISTS PATH '$ ? (@ == $lo)')) t`, "true", "false"},
		{`SELECT d._id, i.sku, x.v FROM d, JSON_TABLE(d._doc, '$.items[*]' COLUMNS (sku text)) i LEFT JOIN (SELECT 'q' AS v) x ON x.v = i.sku WHERE d._id < 'c'`, "a|p|<nil>", "a|q|q", "b|p|<nil>", "b|q|q"},
		{`SELECT _id FROM d WHERE JSON_EXISTS(_doc, '$.by ? (@.name == $who)' PASSING 'Ann' AS who)`, "a"},
		{`SELECT _id FROM d WHERE JSON_EXISTS(_doc, '$.id ? (@ == $k)' PASSING _id AS k)`, "a", "b", "c", "d", "e"},
		{`WITH x AS (SELECT _id AS k, _doc AS j FROM d WHERE _id < 'c') SELECT x.k, t.sku FROM x, JSON_TABLE(x.j, '$.items[0]' COLUMNS (sku text)) t`, "a|p", "b|p"},
		{`SELECT a._id, b._id FROM d a, d b, JSON_TABLE(a._doc, '$.items[*]' COLUMNS (sku text)) t WHERE b._id = a._id AND t.sku = 'q'`, "a|a", "b|b"},
		// What is JSON.
		{`SELECT x.v IS JSON, x.v IS JSON OBJECT, x.v IS NOT JSON ARRAY, x.v IS JSON SCALAR FROM (SELECT '{}' AS v UNION ALL SELECT '[1]' UNION ALL SELECT 'no' UNION ALL SELECT '1') x`,
			"true|true|true|false", "true|false|false|false", "false|false|true|false", "true|false|true|true"},
		{`SELECT JSON_EXISTS('no', '$'), JSON_VALUE('no', '$' DEFAULT 'bad' ON ERROR), JSON_EXISTS('no', '$' UNKNOWN ON ERROR)`, "false|bad|<nil>"},
		{`SELECT count(*) FROM JSON_TABLE('no', '$' COLUMNS (a int)) t`, "0"},
	} {
		df271Says(t, s, from, c[0], c[1:]...)
	}
}

// TestDF271Refused: what is not offered or wrong is named, with its place; nothing is guessed.
func TestDF271Refused(t *testing.T) {
	s := newTestStore(t)
	from := map[string]SQLFrom{"d": {Records: df271Put(t, s, "", df271Docs...).ID}}
	for _, c := range []struct {
		sql  string
		kind error
		says string
	}{
		{`SELECT JSON_EXISTS(_doc, '$.a like_regex "x"') FROM d`, errSQL, ""},
		{`SELECT JSON_EXISTS(_doc, '$.a ? (@ like_regex "x")') FROM d`, errSQLOffers, "like_regex"},
		{`SELECT JSON_EXISTS(_doc, '$.a.size()') FROM d`, errSQLOffers, "size()"},
		{`SELECT JSON_EXISTS(_doc, '$.**.a') FROM d`, errSQLOffers, ".**"},
		{`SELECT JSON_EXISTS(_doc, '$.a + 1') FROM d`, errSQLOffers, "arithmetic"},
		{`SELECT JSON_EXISTS(_doc, '$.a ? (@.b + 1 == 2)') FROM d`, errSQLOffers, "arithmetic"},
		{`SELECT JSON_EXISTS(_doc, '$.a == 1') FROM d`, errSQL, "stands in ?"},
		{`SELECT JSON_EXISTS(_doc, '$.a ? (@ = 1)') FROM d`, errSQL, "equality is =="},
		{`SELECT JSON_EXISTS(_doc, 'a') FROM d`, errSQL, "begins with $"},
		{`SELECT JSON_EXISTS(_doc, '$.a ? (@ == $x)') FROM d`, errSQL, "PASSING"},
		{`SELECT JSON_EXISTS(_doc, '$.a' PASSING 1 AS x) FROM d`, errSQL, "does not use"},
		{`SELECT JSON_EXISTS(_doc, '$.a ? (@ == $x)' PASSING date '2026-01-01' AS x) FROM d`, errSQL, "CAST"},
		{`SELECT JSON_EXISTS(_doc, '$[-1]') FROM d`, errSQL, "place"},
		{`SELECT JSON_EXISTS(_doc, '$.a ? (!@.b)') FROM d`, errSQL, "!"},
		{`SELECT JSON_EXISTS(1, '$') FROM d`, errSQL, "no document"},
		{`SELECT JSON_VALUE(_doc, '$.a' NULL ON ERROR NULL ON EMPTY) FROM d`, errSQL, "once"},
		{`SELECT JSON_VALUE(_doc, '$.a' RETURNING jsonb) FROM d`, errSQLOffers, "JSON_QUERY"},
		{`SELECT JSON_QUERY(_doc, '$.a' WITH WRAPPER OMIT QUOTES) FROM d`, errSQL, "OMIT"},
		{`SELECT * FROM d RIGHT JOIN JSON_TABLE(d._doc, '$' COLUMNS (a int)) t ON true`, errSQLOffers, "RIGHT"},
		{`SELECT * FROM d, JSON_TABLE(d._doc, '$' COLUMNS (a int)) t RIGHT JOIN d e ON true`, errSQLOffers, "RIGHT"},
		{`SELECT * FROM d, JSON_TABLE(d._doc, '$' COLUMNS (a int)) t JOIN d e ON e._id = d._id`, errSQL, "no column"},
		{`SELECT * FROM d LEFT JOIN JSON_TABLE(d._doc, '$' COLUMNS (a int)) t ON t.a = 1`, errSQLOffers, "TRUE"},
		{`SELECT * FROM JSON_TABLE(d._doc, '$' COLUMNS (a int)) t, d`, errSQL, `"d._doc"`},
		{`SELECT * FROM d, JSON_TABLE(d._doc, '$' COLUMNS (a int, a text)) t`, errSQL, "twice"},
		{`SELECT * FROM d WHERE EXISTS (SELECT 1 FROM JSON_TABLE(d._doc, '$.items[*]' COLUMNS (sku text)) t WHERE t.sku = 'p')`, errSQLOffers, ""},
		{`SELECT * FROM d, JSON_TABLE(d._doc, '$' COLUMNS (a int) PLAN DEFAULT (INNER)) t`, errSQLOffers, "PLAN"},
		{`SELECT JSON_VALUE(_doc, 'strict $.zz' ERROR ON ERROR) FROM d`, errSQLValue, ""},
		{`SELECT JSON_VALUE(_doc, '$.zz' ERROR ON EMPTY) FROM d`, errSQLValue, ""},
		{`SELECT t.q FROM d, JSON_TABLE(d._doc, '$.n' COLUMNS (q int PATH '$' ERROR ON ERROR)) t`, errSQLValue, ""},
		{`SELECT 1 FROM d, JSON_TABLE(d._doc, '$.n' COLUMNS (q int PATH '$' ERROR ON ERROR)) t`, errSQLValue, ""}, // though nobody reads q
		{`SELECT t.q FROM d, JSON_TABLE(d._doc, 'strict $.zz' COLUMNS (q int) ERROR ON ERROR) t`, errSQLValue, ""},
	} {
		_, err := df259Ask(t.Context(), s, &SQLRequest{SQL: c.sql, From: from})
		if !errors.Is(err, c.kind) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", c.sql, err)
		}
	}
	// A record that is no document ends the query, as one that is not as declared does; asked whether it is one, it says no.
	bad := df271Put(t, s, "", "a", `{"a":1}`, "b", `{"a":`).ID
	from["b"] = SQLFrom{Records: bad}
	for _, sql := range []string{`SELECT JSON_VALUE(_doc, '$.a') FROM b`, `SELECT t.a FROM b, JSON_TABLE(b._doc, '$' COLUMNS (a int)) t`, `SELECT t.a FROM b, JSON_TABLE(b._doc, '$' COLUMNS (a int)) t WHERE t.a = 1`,
		`WITH x AS (SELECT _doc FROM b) SELECT JSON_EXISTS(_doc, '$') FROM x`} {
		if _, err := df259Ask(t.Context(), s, &SQLRequest{SQL: sql, From: from}); !errors.Is(err, errQueryRow) {
			t.Errorf("%s: %v", sql, err)
		}
	}
	df271Says(t, s, from, `SELECT _id FROM b WHERE _doc IS NOT JSON`, "b")
	df271Says(t, s, from, `SELECT _id, _doc FROM b`, "a|{\"a\":1}", "b|{\"a\":")
}

// TestDF271Numbers compares numbers as paths do with exact fractions.
func TestDF271Numbers(t *testing.T) {
	l := []string{"0", "-0", "0.0", "1", "-1", "1.0", "10e-1", "0.1e1", "100e-2", "1e2", "100", "99.999999999999999999999", "123456789012345678", "1234567890123456789", "12345678901234567890.5", "0.1", "0.10000000000000001", "1e-30", "-1e-30", "1e30",
		"1000000000000000000000000000000", "-5.25", "-5.250", "5E+1", "50"}
	for _, a := range l {
		for _, b := range l {
			x, _ := new(big.Rat).SetString(a)
			y, _ := new(big.Rat).SetString(b)
			if got := djCompare([]byte(a), []byte(b)); got != x.Cmp(y) {
				t.Errorf("%s and %s: %d", a, b, got)
			}
		}
	}
	for _, c := range [][3]string{{"1e999999999999999999999", "1e5", "1"}, {"1e-999999999999999999999", "0", "1"}, {"-1e999999999999", "-1", "-1"}, {"0e999999999999", "0", "0"}} {
		if got := fmt.Sprint(djCompare([]byte(c[0]), []byte(c[1]))); got != c[2] {
			t.Errorf("%s and %s: %s", c[0], c[1], got)
		}
	}
	dec := TypedType{Kind: TypedDecimal, Precision: 5, Scale: 2}
	for _, c := range []struct {
		t    TypedType
		s, v string
	}{{sqlInt, "9223372036854775807", "9223372036854775807"}, {sqlInt, "9223372036854775808", ""}, {sqlInt, "-9223372036854775808", "-9223372036854775808"}, {sqlInt, "1.5", ""}, {sqlInt, "15e-1", ""}, {sqlInt, "150e-1", "15"},
		{sqlInt, "1e400000000000", ""}, {sqlInt, "0e40", "0"}, {TypedType{Kind: TypedInt32}, "2147483648", ""}, {dec, "2.675", "2.68"}, {dec, "-2.675", "-2.68"}, {dec, "2.6749999", "2.67"}, {dec, "999.994", "999.99"}, {dec, "999.995", ""},
		{dec, "0.005", "0.01"}, {dec, "0.0049", "0.00"}, {dec, "5e-9", "0.00"}, {dec, "12e1", "120.00"}, {sqlFloat, "0.1", "0.1"}, {sqlFloat, "1e999", ""}, {sqlBool, "1", ""}} {
		v, err := djInto(c.t, djScalar{'0', []byte(c.s)})
		got := ""
		if err == nil {
			got = strings.Trim(string(c.t.appendJSON(nil, &v)), `"`)
		}
		if got != c.v {
			t.Errorf("%s as %s: %q (%v), not %q", c.s, c.t, got, err, c.v)
		}
	}
}

// TestDF271Cut: documents, rows and history in one question; what was asked of a generation stays its answer.
func TestDF271Cut(t *testing.T) {
	s := newTestStore(t)
	docs := df271Put(t, s, "", df271Docs...)
	parts := df259New(t, s, `{"fields":[{"name":"sku","type":"text"},{"name":"title","type":"text"},{"name":"price","type":"decimal(8,2)"}],"key":["sku"]}`,
		`{"op":"put","row":{"sku":"p","title":"Pen","price":"1.25"}}`, `{"op":"put","row":{"sku":"q","title":"Quill","price":"3.00"}}`)
	from := map[string]SQLFrom{"d": {Records: docs.ID}, "parts": {Records: parts}}
	sql := `SELECT d._id, sum(i.qty * p.price) AS total FROM d, JSON_TABLE(d._doc, '$.items[*]' COLUMNS (sku text, qty int)) i JOIN parts p ON p.sku = i.sku GROUP BY d._id ORDER BY d._id`
	a := df271Says(t, s, from, sql, "a|16.25", "b|9.25", "c|6.25", "e|12.50")
	old := from["d"]
	old.Generation = docs.Gen
	df271Put(t, s, docs.ID, "a", `{"items":[{"sku":"q","qty":2}]}`)
	df271Says(t, s, from, sql, "a|6.00", "b|9.25", "c|6.25", "e|12.50")
	df271Says(t, s, map[string]SQLFrom{"d": old, "parts": from["parts"]}, sql, "a|16.25", "b|9.25", "c|6.25", "e|12.50")
	df271Says(t, s, from, fmt.Sprintf(`SELECT n._id, JSON_QUERY(o._doc, '$.items[0]'), JSON_QUERY(n._doc, '$.items[0]') FROM d n JOIN d FOR SYSTEM_VERSION AS OF %d o ON o._id = n._id WHERE o._doc <> n._doc`, docs.Gen),
		`a|{"sku":"p","qty":1}|{"sku":"q","qty":2}`)
	if _, err := df259Ask(t.Context(), s, &SQLRequest{SQL: sql, From: from, Cut: a.head.Cut}); !errors.Is(err, errSQLCut) {
		t.Errorf("the cut is another: %v", err)
	}
	// An answer that is kept is rows with types.
	into, err := df259Ask(t.Context(), s, &SQLRequest{SQL: `SELECT d._id, i.n, i.sku, i.qty FROM d, JSON_TABLE(d._doc, '$.items[*]' COLUMNS (n FOR ORDINALITY, sku text, qty int)) i`, From: from, Into: &SQLInto{Key: []string{"_id", "n"}}})
	mustOK(t, err)
	from["kept"] = SQLFrom{Records: into.end.Into.Records}
	df271Says(t, s, from, `SELECT _id, n, sku, qty FROM kept WHERE sku = 'q'`, "a|1|q|2", "b|2|q|1")
	// Conditions on rows of arrays are asked where documents are read, and change no answer.
	x, err := df259Ask(t.Context(), s, &SQLRequest{SQL: `SELECT i.qty FROM d, JSON_TABLE(d._doc, '$.items[*]' COLUMNS (sku text, qty int)) i WHERE i.sku = 'q' AND i.qty < 2`, From: from, Explain: true})
	mustOK(t, err)
	if !strings.Contains(x.head.Plan, "some item of _doc") {
		t.Errorf("the plan does not ask documents first:\n%s", x.head.Plan)
	}
	// Fields and the document of one source.
	both := SQLFrom{Records: docs.ID, Fields: []tqField{{Name: "k", Type: sqlText, Key: 1}, {Name: "id", Type: sqlText}, {Name: "whole", Type: sqlText, Doc: true}}}
	df271Says(t, s, map[string]SQLFrom{"d": both}, `SELECT k, id, JSON_VALUE(whole, '$.by.name') FROM d WHERE id IN ('a', 'b')`, "b|b|<nil>")
	both.Fields[2].Key = 2
	if _, err := df259Ask(t.Context(), s, &SQLRequest{SQL: `SELECT k FROM d`, From: map[string]SQLFrom{"d": both}}); !errors.Is(err, errQuery) {
		t.Errorf("a document as a key: %v", err)
	}
}

// TestDF271Workers: what several workers read is what one reads, in the same order, from collections of any size; with little memory, too.
func TestDF271Workers(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(271, 1))
	var kv []string
	want := map[string]int64{}
	rows := int64(0)
	for i := range 6000 {
		var l []string
		for range r.IntN(5) {
			sku := fmt.Sprintf("s%d", r.IntN(40))
			l = append(l, fmt.Sprintf(`{"sku":%q,"pad":%q}`, sku, strings.Repeat("x", r.IntN(200))))
			want[sku]++
			rows++
		}
		kv = append(kv, fmt.Sprintf("k%06d", i), `{"items":[`+strings.Join(l, ",")+`]}`)
	}
	from := map[string]SQLFrom{"d": {Records: df271Put(t, s, "", kv...).ID}}
	rel, err := s.RelationOpen(RelFrom{Kind: "records", ID: from["d"].Records, Fields: []tqField{{Name: "_doc", Type: sqlText, Doc: true}}})
	mustOK(t, err)
	parts, err := rel.docParts([]tqRange{{}}, 64)
	mustOK(t, err)
	for i, p := range parts {
		if i > 0 && parts[i-1].hi != p.lo {
			t.Fatalf("parts %d and %d do not meet: %q, %q", i-1, i, parts[i-1].hi, p.lo)
		}
	}
	if len(parts) < 8 || parts[0].lo != "" || parts[len(parts)-1].hi != "" {
		t.Fatalf("%d parts", len(parts))
	}
	some, err := rel.docParts([]tqRange{{"k000010", "k000020"}, {"k003000", "k003001"}}, 64)
	mustOK(t, err)
	for _, p := range some {
		if p.lo < "k000010" || p.hi > "k003001" || p.lo >= "k000020" && p.lo < "k003000" {
			t.Errorf("a part beyond what was asked: %q", p)
		}
	}
	mustOK(t, rel.Close())
	a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: `SELECT _id, _doc FROM d`, From: from})
	mustOK(t, err)
	for i, x := range a.rows {
		if x[0] != kv[2*i] || x[1] != kv[2*i+1] {
			t.Fatalf("row %d is %v", i, x[0])
		}
	}
	if len(a.rows) != 6000 {
		t.Fatalf("%d rows", len(a.rows))
	}
	for _, memory := range []int64{0, 5 << 20} {
		a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: `SELECT i.sku, count(*) AS n FROM d, JSON_TABLE(d._doc, '$.items[*]' COLUMNS (sku text)) i GROUP BY i.sku`, From: from, Memory: memory})
		mustOK(t, err)
		n := int64(0)
		for _, x := range a.rows {
			c, _ := x[1].(json.Number).Int64()
			if n += c; c != want[x[0].(string)] {
				t.Errorf("%s: %d, not %d", x[0], c, want[x[0].(string)])
			}
		}
		if n != rows || len(a.rows) != len(want) {
			t.Errorf("%d rows in %d groups", n, len(a.rows))
		}
	}
	df271Says(t, s, from, `SELECT _id FROM d WHERE _id >= 'k000100' AND _id < 'k000103' AND JSON_EXISTS(_doc, '$.items')`, "k000100", "k000101", "k000102")
	df271Says(t, s, from, `SELECT _id FROM d WHERE JSON_EXISTS(_doc, '$.items') ORDER BY _id LIMIT 2`, "k000000", "k000001")
	// A row that is no document is named whoever meets it, and the rows before it are given.
	df271Put(t, s, from["d"].Records, "k005000", "{")
	got := 0
	_, err = s.SQL(t.Context(), &SQLRequest{Version: sqlVersion, SQL: `SELECT JSON_EXISTS(_doc, '$.items') FROM d`, From: from}, func(*SQLHead) error { return nil }, func([]byte) error { got++; return nil })
	if !errors.Is(err, errQueryRow) || !strings.Contains(err.Error(), fmt.Sprintf("%x", "k005000")) || got != 5000 {
		t.Errorf("after %d rows: %v", got, err)
	}
}

// df271Call is what a command says to a store or a server.
func df271Call(s *Store, c *syncClientConfig) recordsCall {
	return func(op string, q url.Values, body []byte) (json.RawMessage, error) {
		if c == nil {
			v, err := s.recordsOp(context.Background(), op, q.Encode(), body)
			if err != nil {
				return nil, err
			}
			return json.Marshal(v)
		}
		method, name, _ := strings.Cut(op, " ")
		resp, data, err := c.signAndDo(context.Background(), method, zeros3RecordsPrefix+name+"?"+q.Encode(), body, nil)
		if err == nil {
			err = volReplyError("test", resp, data)
		}
		return data, err
	}
}

func df271Gens(t *testing.T, s *Store) map[string]int {
	t.Helper()
	ids, err := s.Records()
	mustOK(t, err)
	m := map[string]int{}
	for _, id := range ids {
		g, err := s.RecordsGenerations(id)
		mustOK(t, err)
		m[id] = len(g)
	}
	return m
}

// TestDF271Files: documents come back byte for byte, in one generation; a file with an error, a key that is there twice or a head that moved changes nothing, and no stage stays.
func TestDF271Files(t *testing.T) {
	s := newTestStore(t)
	served := df145Serve(t, s)
	df231Owner(t, s, "team")
	own := df231At(served, "team")
	docs := []string{`{"id":"b", "v":1.50,"s":"\u00e9 \/"}`, `{"id":"a","v":[1,  2]}`, `{"id":30,"v":null}`, `{"id":"c d","v":{"id":"x"}}`}
	digest := func(kv map[string]string) string {
		h := sha256.New()
		for _, k := range slices.Sorted(maps.Keys(kv)) {
			sum := sha256.Sum256([]byte(kv[k]))
			binary.Write(h, binary.LittleEndian, uint32(len(k)))
			h.Write([]byte(k))
			h.Write(sum[:])
		}
		return hex.EncodeToString(h.Sum(nil))
	}
	all := map[string]string{"b": docs[0], "a": docs[1], "30": docs[2], "c d": docs[3]}
	for name, c := range map[string]*syncClientConfig{"store": nil, "server": &served, "owner": &own} {
		t.Run(name, func(t *testing.T) {
			call := df271Call(s, c)
			before := df271Gens(t, s)
			files := map[string]string{
				"lines":  docs[0] + "\n\n" + docs[1] + "\r\n  " + docs[2] + " \n" + docs[3],
				"array":  "\xef\xbb\xbf [" + strings.Join(docs, " ,\n") + " ]\n",
				"pretty": "[\n" + strings.Join(docs, "\n,\n") + "\n]",
			}
			var first *DocumentsLoaded
			for _, kind := range []string{"lines", "array", "pretty"} {
				l, err := docRecordsLoad(call, iotest.OneByteReader(strings.NewReader(files[kind])), &DocumentsLoad{Keys: []string{"$.id"}, Note: kind})
				if err != nil {
					t.Fatalf("%s: %v", kind, err)
				}
				if l.Generation != 1 || l.Documents != 4 || l.Digest != digest(all) {
					t.Errorf("%s: %+v, not %s", kind, l, digest(all))
				}
				first = cmp.Or(first, l)
			}
			id := first.Records
			rd, err := s.RecordsOpen(id, 0)
			mustOK(t, err)
			for k, v := range all {
				if b, ok, err := rd.Get(k); err != nil || !ok || string(b) != v {
					t.Errorf("%q is %q (%v), not %q", k, b, err, v)
				}
			}
			mustOK(t, rd.Close())
			for _, format := range []string{"ndjson", "json", "digest"} {
				var out bytes.Buffer
				d, err := docRecordsDump(call, &out, &DocumentsDump{ID: id, Format: format})
				mustOK(t, err)
				if d.Digest != first.Digest || d.Commitment != first.Commitment {
					t.Errorf("%s: %+v, not %+v", format, d, first)
				}
				if format == "digest" {
					if out.Len() > 0 {
						t.Errorf("a digest and %d bytes", out.Len())
					}
					continue
				}
				again, err := docRecordsLoad(call, &out, &DocumentsLoad{Keys: []string{"id"}})
				if err != nil || again.Digest != first.Digest {
					t.Errorf("%s, and back: %+v, %v", format, again, err)
				}
			}
			var out bytes.Buffer
			_, err = docRecordsDump(call, &out, &DocumentsDump{ID: id, Where: `$.v ? (@ == 1.5 || @ == 2)`})
			mustOK(t, err)
			if out.String() != docs[1]+"\n"+docs[0]+"\n" {
				t.Errorf("where: %q", out.String())
			}
			// Modes, prefixes and keys.
			load := func(text string, l DocumentsLoad) (*DocumentsLoaded, error) {
				return docRecordsLoad(call, strings.NewReader(text), &l)
			}
			keys := func(id string) string {
				r, err := s.RecordsOpen(id, 0)
				mustOK(t, err)
				defer r.Close()
				var l []string
				_, err = r.Scan(RecordsScan{}, func(r Record) error { l = append(l, r.Key); return nil })
				mustOK(t, err)
				return strings.Join(l, " ")
			}
			put, err := load(`{"id":"a","v":2}`+"\n"+`{"id":"z"}`, DocumentsLoad{To: id, Keys: []string{"$.id"}})
			mustOK(t, err)
			if put.Generation != 2 || keys(id) != "30 a b c d z" {
				t.Errorf("put: %+v, %s", put, keys(id))
			}
			if _, err := load(`{"id":"z","v":2}`, DocumentsLoad{To: id, Keys: []string{"$.id"}, Mode: "insert"}); err == nil {
				t.Error("insert over a document")
			}
			ins, err := load("1\n[2]", DocumentsLoad{To: id, Prefix: "n/", Format: "ndjson", Mode: "insert"})
			mustOK(t, err)
			if ins.Generation != 3 || keys(id) != "30 a b c d n/000000000001 n/000000000002 z" {
				t.Errorf("insert: %+v, %s", ins, keys(id))
			}
			rep, err := load(`[{"a":"x","b":10e1},{"a":"x","b":2}]`, DocumentsLoad{To: id, Mode: "replace", Keys: []string{"a", "$.b"}, Note: "anew"})
			mustOK(t, err)
			if rep.Generation != 4 || keys(id) != "x/100 x/2" {
				t.Errorf("replace: %+v, %s", rep, keys(id))
			}
			if r, err := s.RecordsRootAt(id, 0); err != nil || r.Note != "anew" || r.ParentGen != 3 {
				t.Errorf("the head: %+v, %v", r, err)
			}
			// Nothing of these is written.
			was := df271Gens(t, s)
			for text, l := range map[string]DocumentsLoad{
				`{"id":"q"}` + "\n" + `{"id":"q","v":1}`: {To: id, Keys: []string{"$.id"}},
				`{"id":"q"}` + "\n" + `{"id":`:           {To: id, Keys: []string{"$.id"}},
				`{"id":"q"} {"id":"r"}`:                  {To: id, Keys: []string{"$.id"}},
				`[{"id":"q"},{"id":"r"}`:                 {To: id, Keys: []string{"$.id"}},
				`[{"id":"q"},]`:                          {To: id, Keys: []string{"$.id"}},
				`[{"id":"q"}] 1`:                         {To: id, Keys: []string{"$.id"}},
				`{"id":"q"}`:                             {To: id, Keys: []string{"$.id"}, Expect: 2},
				`{"id":1.5}`:                             {To: id, Keys: []string{"$.id"}},
				`{"id":true}`:                            {To: id, Keys: []string{"$.id"}},
				`{"id":["a","b"]}`:                       {To: id, Keys: []string{"$.id[*]"}},
				`{"no":1}`:                               {To: id, Keys: []string{"$.id"}},
				`{"id":"a/b","v":1}`:                     {To: id, Keys: []string{"$.id", "$.v"}},
				`{"id":""}`:                              {To: id, Keys: []string{"$.id"}},
				"{\"id\":\"\xff\"}":                      {To: id, Keys: []string{"$.id"}},
				`{"id":"q" }`:                            {To: id, Mode: "merge"},
			} {
				if _, err := load(text, l); err == nil {
					t.Errorf("%q is loaded", text)
				}
			}
			// The head moves while a load is under way.
			moved := func(op string, q url.Values, body []byte) (json.RawMessage, error) {
				if op == "POST publish" {
					df271Put(t, s, id, "other", `{}`)
				}
				return call(op, q, body)
			}
			if _, err := docRecordsLoad(moved, strings.NewReader(`{"id":"q"}`), &DocumentsLoad{To: id, Keys: []string{"$.id"}}); err == nil {
				t.Error("a load over a head that moved")
			}
			was[id]++
			if now := df271Gens(t, s); !maps.Equal(now, was) {
				t.Errorf("collections are %v, not %v", now, was)
			}
			if len(was) != len(before)+5 {
				t.Errorf("%d collections came, stages among them", len(was)-len(before))
			}
		})
	}
	// What is somebody else's is not there; typed collections and indexes take no documents.
	id := df271Put(t, s, "", "a", "1").ID
	call := df271Call(s, &own)
	if _, err := docRecordsLoad(call, strings.NewReader("1"), &DocumentsLoad{To: id}); err == nil {
		t.Error("an owner loads into another's collection")
	}
	stage, err := call("POST create", nil, nil)
	mustOK(t, err)
	var root struct {
		ID string `json:"id"`
	}
	mustOK(t, json.Unmarshal(stage, &root))
	body, _ := json.Marshal(RecordsPublish{To: id, Expect: 2, Generation: 1})
	if _, err := call("POST publish", url.Values{"id": {root.ID}}, body); err == nil || !strings.Contains(err.Error(), "NoSuchRecords") {
		t.Errorf("an owner publishes into another's collection: %v", err)
	}
	typed := df259New(t, s, `{"fields":[{"name":"k","type":"text"}],"key":["k"]}`)
	if _, err := docRecordsLoad(df271Call(s, nil), strings.NewReader("1"), &DocumentsLoad{To: typed, Mode: "replace"}); !errors.Is(err, errRecordsTyped) {
		t.Errorf("documents into a typed collection: %v", err)
	}
}

// TestDF271Command: the commands, offline and through a server.
func TestDF271Command(t *testing.T) {
	s := newTestStore(t)
	c := df145Serve(t, s)
	dir := t.TempDir()
	at := []string{"-endpoint", c.Endpoint, "-access-key", c.Creds.AccessKeyID, "-secret-key", c.Creds.SecretAccessKey, "-region", c.Region}
	run := func(cmd, in string, args ...string) (string, string, error) {
		var out, errs bytes.Buffer
		err := docCommand(cmd, append(slices.Clone(at), args...), strings.NewReader(in), &out, &errs)
		return out.String(), errs.String(), err
	}
	text, _, err := run("load", `{"id":"a","l":[1,2]}`+"\n"+`{"id":"b","l":[3]}`, "-", "-into", "new", "-key", "id")
	mustOK(t, err)
	var l DocumentsLoaded
	mustOK(t, json.Unmarshal([]byte(text), &l))
	file := filepath.Join(dir, "out.json")
	_, _, err = run("dump", "", l.Records, "-format", "json", "-out", file)
	mustOK(t, err)
	if b, err := os.ReadFile(file); err != nil || string(b) != "[\n{\"id\":\"a\",\"l\":[1,2]},\n{\"id\":\"b\",\"l\":[3]}\n]\n" {
		t.Errorf("%q, %v", b, err)
	}
	if _, _, err := run("dump", "", l.Records, "-out", file); err == nil {
		t.Error("a dump over a file")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".zeros3*")); len(left) > 0 {
		t.Errorf("left: %v", left)
	}
	if _, errs, err := run("load", "", "-"); !errors.Is(err, flag.ErrHelp) || !strings.Contains(errs, "usage") {
		t.Errorf("%v: %s", err, errs)
	}
	var out, errs bytes.Buffer
	mustOK(t, sqlCommand(append(slices.Clone(at), "-from", "d="+l.Records, "-format", "csv", `SELECT d._id, x.n FROM d, JSON_TABLE(d._doc, '$.l[*]' COLUMNS (n int PATH '$')) x ORDER BY x.n`), nil, &out, &errs))
	if out.String() != "_id,n\na,1\na,2\nb,3\n" {
		t.Errorf("%q %s", out.String(), errs.String())
	}
	// Offline.
	own := filepath.Join(dir, "store")
	at = []string{"-store", own}
	text, _, err = run("load", "[]", "-", "-into", "new")
	mustOK(t, err)
	mustOK(t, json.Unmarshal([]byte(text), &l))
	text, _, err = run("dump", "", l.Records, "-format", "json")
	if err != nil || text != "[]\n" {
		t.Errorf("%q, %v", text, err)
	}
}

// TestDF271Readers: questions go on, each over one generation, while loads replace everything.
func TestDF271Readers(t *testing.T) {
	s := newTestStore(t)
	file := func(n int) string {
		var b strings.Builder
		for i := range 300 {
			fmt.Fprintf(&b, `{"id":"k%d","gen":%d,"l":[%s0]}`+"\n", i, n, strings.Repeat("1,", i%7))
		}
		return b.String()
	}
	l, err := docRecordsLoad(df271Call(s, nil), strings.NewReader(file(0)), &DocumentsLoad{Keys: []string{"id"}})
	mustOK(t, err)
	from := map[string]SQLFrom{"d": {Records: l.Records}}
	var wg sync.WaitGroup
	done := make(chan struct{})
	for range 3 {
		wg.Go(func() {
			for n := 0; ; n++ {
				select {
				case <-done:
					if n > 0 {
						return
					}
				default:
				}
				a, err := df259Ask(t.Context(), s, &SQLRequest{SQL: `SELECT JSON_VALUE(d._doc, '$.gen' RETURNING int) AS g, count(*) AS n FROM d, JSON_TABLE(d._doc, '$.l[*]' COLUMNS (x int PATH '$')) t GROUP BY JSON_VALUE(d._doc, '$.gen' RETURNING int)`, From: from})
				if err != nil || len(a.rows) != 1 || fmt.Sprint(a.rows[0][1]) != "1197" || fmt.Sprint(a.rows[0][0]) != fmt.Sprint(a.head.From[0].Generation-1) {
					t.Errorf("generation %v: %v, %v", a.head.From, a.rows, err)
					return
				}
			}
		})
	}
	for n := 1; n <= 8; n++ {
		if _, err := docRecordsLoad(df271Call(s, nil), strings.NewReader(file(n)), &DocumentsLoad{To: l.Records, Mode: "replace", Keys: []string{"id"}}); err != nil {
			t.Error(err)
		}
	}
	close(done)
	wg.Wait()
}

func FuzzDF271Text(f *testing.F) {
	for _, x := range []string{`{"a":[1,2.5e-3,{"b":"\u00e9\ud83d\ude00"}],"a":null}`, `[[],{},"",true,false]`, `"12345678\n"`, `{"a":1,}`, `-0.0E+10`} {
		f.Add([]byte(x))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		nodes, err := djParse(b, nil)
		if (err == nil) != (json.Valid(b) && typedJSONText(b) == nil) {
			t.Fatalf("%q: %v", b, err)
		}
		if err == nil {
			df271Nodes(t, &djDoc{b, nodes})
		}
		r, err := newDocReader(bytes.NewReader(b), "")
		for err == nil {
			var x []byte
			if x, _, err = r.next(); x == nil {
				break
			}
		}
	})
}

func FuzzDF271Path(f *testing.F) {
	for _, x := range []string{`$.a[*] ? (@.b == 1 && !(exists(@.c)))`, `strict $."a"[0, last - 1 to last].*`, `lax $ ? ((@ starts with "x") is unknown || $x < -1.5e3)`, `$[last]`, `$ ? (@ == $.a[*])`} {
		f.Add(x, `{"a":[{"b":1},{"b":[1,2],"c":null}],"x":"xy"}`)
	}
	f.Fuzz(func(t *testing.T, path, doc string) {
		p, _, err := djPathOf(path, []string{"x"})
		if err != nil {
			return
		}
		nodes, err := djParse([]byte(doc), nil)
		if err != nil || len(nodes) > 60 || len(path) > 80 {
			return
		}
		w := &djWalk{djDoc: &djDoc{[]byte(doc), nodes}, vars: []djScalar{{'0', []byte("1")}}}
		n := 0
		w.find(p, 0, func(k uint32) int {
			if int(k) >= len(nodes) || nodes[k].kind == 'k' {
				t.Fatalf("%s in %s: no value", path, doc)
			}
			if n++; n > 1000 {
				return djEnd
			}
			return djOn
		})
	})
}
