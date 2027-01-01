package main

import (
	"bufio"
	"bytes"
	"cmp"
	"container/heap"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"math/bits"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// =============================================================================
// 16zz9. Typed queries over one generation of a record collection (`zeros3 records query`, DF247)
//
// A query reads one generation, named with its commitment in the answer, and says which rows it wants by a typed expression, which
// fields of them, in which order and how many; or what count, min, max and sum are over them. It is a request in JSON, a tree of
// operations and not a language: what it does not know it refuses. There is one source and no join.
//
// Rows. A source (tqSource) gives rows by ranges of keys, in batches, and decodes the fields that are asked for. A field of a row
// has a value, or is null, or is missing, and these are three states. Values are integers (also timestamps and decimals: their
// unscaled integer) of up to 128 bits, floats, booleans, text and binary.
//
// Meaning. A comparison with a field that is null or missing is neither true nor false, and "not", "and", "or" treat it so (as in
// SQL); a row is selected if the expression is true. Only "is" looks at the states. Numbers compare by value: -0 equals 0. NaN equals NaN
// and is greater than every other float. Order is that of keys unless asked otherwise; missing comes before null, null before
// values, text and binary by bytes, and what is equal is in ascending order of keys, so that an answer is a function of the query
// and the generation. min and max ignore null and missing; sum is exact: of integers and decimals without overflow, in as many
// digits as it takes, and of floats the exact sum rounded once, which does not depend on the order.
//
// Execution. A batch holds up to tqBatchRows rows and a list of those still wanted. Parts of a conjunction run one after the other
// over what the ones before left, and a field is decoded when the first part needs it, so that the fields of the answer are decoded for
// rows that are in it. Comparisons of leading key fields become ranges of keys. An order other than that of keys keeps the best
// limit rows in memory, not the whole answer.
//
// Going on. An answer that stops at its limit has a token: the query, the generation's commitment and the place. With another query
// or generation it is refused. So pages of one query are one answer, whatever is committed meanwhile.
// =============================================================================

const (
	tqVersion    = 1
	tqBatchRows  = 1024
	tqMaxLimit   = 1 << 16 // rows kept for an order that the source does not have, and of one answer over HTTP
	tqMaxNodes   = 1024    // parts of an expression
	tqMaxDepth   = 32
	tqMaxRanges  = 1024 // ranges of keys that an expression may become
	tqMaxFields  = 1024
	tqReplyBytes = 8 << 20 // of one answer over HTTP, about
)

var (
	errQuery       = errors.New("records query: invalid argument")
	errQueryRow    = errors.New("records query: a row is not what the fields say")
	errQueryBudget = errors.New("records query: more rows to read than max_read allows")
	errQueryToken  = errors.New("records query: the token is of another query or generation")
)

func tqErr(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{errQuery}, a...)...)
}

// ---- values ---------------------------------------------------------------------

// tqInt is a signed integer of 128 bits.
type tqInt struct {
	hi int64
	lo uint64
}

func tqInt64(v int64) tqInt   { return tqInt{v >> 63, uint64(v)} }
func tqUint64(v uint64) tqInt { return tqInt{0, v} }

func (a tqInt) cmp(b tqInt) int {
	if a.hi != b.hi {
		return cmp.Compare(a.hi, b.hi)
	}
	return cmp.Compare(a.lo, b.lo)
}

func (a tqInt) big() *big.Int {
	x := new(big.Int).Lsh(big.NewInt(a.hi), 64)
	return x.Add(x, new(big.Int).SetUint64(a.lo))
}

func (a tqInt) small() (int64, bool) { v := int64(a.lo); return v, a.hi == v>>63 }

func tqBig(x *big.Int) (tqInt, bool) {
	if x.BitLen() > 127 && !(x.Sign() < 0 && x.BitLen() == 128 && x.TrailingZeroBits() == 127) {
		return tqInt{}, false
	}
	lo := new(big.Int).And(x, new(big.Int).SetUint64(math.MaxUint64))
	return tqInt{new(big.Int).Rsh(x, 64).Int64(), lo.Uint64()}, true
}

// Classes: how values of a type are kept and compared.
const (
	tqClassInt   = iota // int*, uint*, decimal, timestamp, bool
	tqClassFloat        // float32, float64
	tqClassBytes        // text, binary
)

// States of a field in a row.
const (
	tqMissing = iota
	tqNull
	tqValue
)

// tqField is a field of a source.
type tqField struct {
	Name string `json:"name"`
	Type string `json:"type"`          // int64, uint64, decimal(p,s), timestamp, bool, float32, float64, text, binary
	Key  int    `json:"key,omitempty"` // its place in the key, from 1; 0: not in it

	class uint8
	kind  string // Type without its numbers
	scale int
}

func (f *tqField) parse() error {
	kind, arg, _ := strings.Cut(f.Type, "(")
	f.kind = kind
	switch kind {
	case "int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64", "timestamp", "bool":
		f.class = tqClassInt
	case "decimal":
		f.class = tqClassInt
		p, sc, ok := strings.Cut(strings.TrimSuffix(arg, ")"), ",")
		digits, err1 := strconv.Atoi(strings.TrimSpace(p))
		scale, err2 := strconv.Atoi(strings.TrimSpace(sc))
		if !ok || !strings.HasSuffix(arg, ")") || err1 != nil || err2 != nil || digits < 1 || digits > 38 || scale < 0 || scale > digits {
			return tqErr("field %q: decimal needs digits, 1 to 38, and how many of them are after the point", f.Name)
		}
		f.scale, arg = scale, ""
	case "float32", "float64":
		f.class = tqClassFloat
	case "text", "binary":
		f.class = tqClassBytes
	default:
		return tqErr("field %q has the unknown type %q", f.Name, f.Type)
	}
	if arg != "" {
		return tqErr("field %q has the unknown type %q", f.Name, f.Type)
	}
	return nil
}

// like reports whether values of two fields can be compared as they are.
func (f *tqField) like(g *tqField) bool {
	group := func(k string) string {
		if strings.HasPrefix(k, "int") || strings.HasPrefix(k, "uint") {
			return "int"
		}
		return strings.TrimRight(k, "0123456789")
	}
	return group(f.kind) == group(g.kind) && f.scale == g.scale
}

// tqVal is one value with its state.
type tqVal struct {
	state uint8
	n     tqInt
	f     float64
	b     []byte
}

// tqCompare orders two values of a class as an order does: by bytes of their keys, so -0 before 0.
func tqCompare(class uint8, a, b *tqVal) int {
	if a.state != b.state || a.state != tqValue {
		return cmp.Compare(a.state, b.state)
	}
	switch class {
	case tqClassInt:
		return a.n.cmp(b.n)
	case tqClassFloat:
		if c := tqFloatCmp(a.f, b.f); c != 0 || a.f != 0 {
			return c
		}
		return cmp.Compare(math.Copysign(1, a.f), math.Copysign(1, b.f))
	}
	return bytes.Compare(a.b, b.b)
}

// tqFloatCmp compares by value; NaN is the greatest and equals itself.
func tqFloatCmp(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	case a == b:
		return 0
	}
	an, bn := a != a, b != b
	if an && bn {
		return 0
	} else if an {
		return 1
	}
	return -1
}

func tqDecimal(x *big.Int, scale int) string {
	s := new(big.Int).Abs(x).String()
	if scale > 0 {
		if len(s) <= scale {
			s = strings.Repeat("0", scale-len(s)+1) + s
		}
		s = s[:len(s)-scale] + "." + s[len(s)-scale:]
	}
	if x.Sign() < 0 {
		s = "-" + s
	}
	return s
}

// tqParseDecimal reads digits with at most scale of them after the point, and gives the unscaled integer.
func tqParseDecimal(s string, scale int) (*big.Int, bool) {
	t := strings.TrimPrefix(s, "-")
	whole, frac, point := strings.Cut(t, ".")
	if whole == "" || point && frac == "" || len(frac) > scale || len(t) > 64 || strings.Trim(whole+frac, "0123456789") != "" {
		return nil, false
	}
	x, ok := new(big.Int).SetString(whole+frac+strings.Repeat("0", scale-len(frac)), 10)
	if ok && len(t) < len(s) {
		x.Neg(x)
	}
	return x, ok
}

const tqTimeForm = "2006-01-02T15:04:05.999999Z07:00"

// parse reads a value of the field from JSON: numbers for integers and floats (or a string, for what JSON's readers would round, and for
// NaN, Infinity and -Infinity), strings of digits for decimals, RFC 3339 or microseconds for timestamps, base64 for binary.
func (f *tqField) value(raw []byte) (v tqVal, err error) {
	bad := func(why string) (tqVal, error) {
		return tqVal{}, tqErr("field %q is %s: %s: %.80s", f.Name, f.Type, why, raw)
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return bad("no value")
	}
	if string(raw) == "null" {
		return tqVal{state: tqNull}, nil
	}
	var s string
	text := raw[0] == '"'
	if text {
		if err := json.Unmarshal(raw, &s); err != nil {
			return bad("no string")
		}
	} else {
		s = string(raw)
	}
	v.state = tqValue
	switch f.kind {
	case "bool":
		if s != "true" && s != "false" || text {
			return bad("true or false is needed")
		}
		if s == "true" {
			v.n.lo = 1
		}
	case "text", "binary":
		if !text {
			return bad("a string is needed")
		}
		if v.b = []byte(s); f.kind == "binary" {
			if v.b, err = base64.StdEncoding.DecodeString(s); err != nil {
				return bad("base64 is needed")
			}
		}
	case "float32", "float64":
		width := 64
		if f.kind == "float32" {
			width = 32
		}
		switch {
		case text && s == "NaN":
			v.f = math.NaN()
		case text && (s == "Infinity" || s == "-Infinity"):
			v.f = math.Inf(1)
			if s[0] == '-' {
				v.f = math.Inf(-1)
			}
		case text && strings.Trim(s, "0123456789+-.eE") != "":
			return bad("a number is needed")
		default:
			if v.f, err = strconv.ParseFloat(s, width); err != nil {
				return bad("no number of this type")
			}
		}
	case "timestamp":
		if text {
			t, err := time.Parse(time.RFC3339Nano, s)
			if err != nil || t.Nanosecond()%1000 != 0 {
				return bad("RFC 3339 with at most microseconds is needed")
			}
			v.n = tqInt64(t.UnixMicro())
			break
		}
		fallthrough
	default:
		if f.kind == "decimal" && !text {
			return bad("decimals are strings of digits")
		}
		x, ok := tqParseDecimal(s, f.scale)
		if !ok {
			return bad("digits are needed, as many after the point as the type has")
		}
		if v.n, ok = tqBig(x); !ok {
			return bad("out of range")
		}
	}
	return v, nil
}

// append writes a value as JSON, in the form that value reads back exactly.
func (f *tqField) append(b []byte, v *tqVal) []byte {
	if v.state != tqValue {
		return append(b, "null"...)
	}
	str := func(s string) []byte { x, _ := json.Marshal(s); return append(b, x...) }
	switch f.kind {
	case "bool":
		return strconv.AppendBool(b, v.n.lo == 1)
	case "text":
		if utf8.Valid(v.b) {
			return str(string(v.b))
		}
		return str(strings.ToValidUTF8(string(v.b), "\ufffd")) // a source refuses such text
	case "binary":
		return str(base64.StdEncoding.EncodeToString(v.b))
	case "float32", "float64":
		switch {
		case v.f != v.f:
			return str("NaN")
		case math.IsInf(v.f, 1):
			return str("Infinity")
		case math.IsInf(v.f, -1):
			return str("-Infinity")
		}
		width := 64
		if f.kind == "float32" {
			width = 32
		}
		form := byte('g')
		if a := math.Abs(v.f); a == 0 || a >= 1e-6 && a < 1e21 {
			form = 'f'
		}
		return strconv.AppendFloat(b, v.f, form, -1, width)
	case "timestamp":
		if us, ok := v.n.small(); ok {
			if t := time.UnixMicro(us).UTC(); t.Year() >= 0 && t.Year() <= 9999 {
				return str(t.Format(tqTimeForm))
			}
		}
	case "decimal":
		return str(tqDecimal(v.n.big(), f.scale))
	}
	if x, ok := v.n.small(); ok {
		return strconv.AppendInt(b, x, 10)
	}
	return append(b, v.n.big().String()...)
}

// ---- batches and sources ----------------------------------------------------------

// tqCol is one field of a batch, by row. Which slice has the values depends on the class.
type tqCol struct {
	state []uint8
	n     []tqInt
	f     []float64
	b     [][]byte
}

func (c *tqCol) reset(class uint8, n int) {
	c.state = slices.Grow(c.state[:0], n)[:n]
	clear(c.state)
	switch class {
	case tqClassInt:
		c.n = slices.Grow(c.n[:0], n)[:n]
	case tqClassFloat:
		c.f = slices.Grow(c.f[:0], n)[:n]
	default:
		c.b = slices.Grow(c.b[:0], n)[:n]
	}
}

func (c *tqCol) set(class uint8, i int, v *tqVal) {
	if c.state[i] = v.state; v.state != tqValue {
		return
	}
	switch class {
	case tqClassInt:
		c.n[i] = v.n
	case tqClassFloat:
		c.f[i] = v.f
	default:
		c.b[i] = v.b
	}
}

func (c *tqCol) get(class uint8, i int) (v tqVal) {
	if v.state = c.state[i]; v.state != tqValue {
		return v
	}
	switch class {
	case tqClassInt:
		v.n = c.n[i]
	case tqClassFloat:
		v.f = c.f[i]
	default:
		v.b = c.b[i]
	}
	return v
}

// tqBatch is some rows of a source: their keys and rows as stored, and the fields decoded so far.
type tqBatch struct {
	keys []string
	rows [][]byte
	cols []tqCol
	have []bool
}

// tqRange is a range of stored keys, [lo, hi).
type tqRange struct{ lo, hi string }

// tqSource gives the rows of one generation.
type tqSource interface {
	fields() []tqField
	// scan calls fn for the rows in a range in the order of keys, or the reverse, in batches of at most max rows, until it says stop.
	scan(ctx context.Context, r tqRange, reverse bool, max int, fn func(*tqBatch) (stop bool, err error)) error
	// decode fills the given fields of the batch for the rows in sel.
	decode(b *tqBatch, sel []int32, fields []int) error
	// whole is the range of all rows; count how many there are.
	whole() tqRange
	count() int64
	// tuple gives the range of the keys that begin with prefix and then have a value of the field that compares equal to v, or with
	// part one that begins with v. next is the start that all these keys have, if the next key field follows it directly. ok is false
	// if the order of keys says nothing of the field.
	tuple(prefix []byte, field int, v *tqVal, part bool) (r tqRange, next []byte, ok bool)
}

func tqKeyEnd(p string) string { // "": no end
	end, _ := recPrefixEnd(p)
	return end
}

// ---- requests -------------------------------------------------------------------

// RecordsQuery is a request.
type RecordsQuery struct {
	Version   int              `json:"version"`
	From      RecordsAt        `json:"from"`
	Fields    []tqField        `json:"fields,omitempty"` // of a collection without a schema: its values are JSON objects with these
	Select    []string         `json:"select,omitempty"` // none: all
	Where     *QueryExpr       `json:"where,omitempty"`
	Order     []QueryOrder     `json:"order,omitempty"`
	Limit     int              `json:"limit,omitempty"`
	After     string           `json:"after,omitempty"` // the token of an answer: go on
	Aggregate []QueryAggregate `json:"aggregate,omitempty"`
	MaxRead   int64            `json:"max_read,omitempty"` // refuse to read more rows than this
	Explain   bool             `json:"explain,omitempty"`  // say how, and read nothing
}

// QueryExpr is a part of an expression: exactly one of And, Or, Not and Field.
type QueryExpr struct {
	And []QueryExpr `json:"and,omitempty"`
	Or  []QueryExpr `json:"or,omitempty"`
	Not *QueryExpr  `json:"not,omitempty"`

	Field  string            `json:"field,omitempty"`
	Op     string            `json:"op,omitempty"` // eq ne lt le gt ge, in (with Values), prefix (of text and binary), is
	Value  json.RawMessage   `json:"value,omitempty"`
	Values []json.RawMessage `json:"values,omitempty"`
	Other  string            `json:"other,omitempty"` // instead of Value: another field of the row
	State  string            `json:"state,omitempty"` // with is: missing, null, empty (either) or value
}

// QueryOrder is a field to order by.
type QueryOrder struct {
	Field string `json:"field"`
	Desc  bool   `json:"desc,omitempty"`
}

// QueryAggregate is a value over all selected rows: count (of rows, or of a field's values), min, max or sum of a field.
type QueryAggregate struct {
	Op    string `json:"op"`
	Field string `json:"field,omitempty"`
}

// QueryStats says how a query was carried out.
type QueryStats struct {
	Path     string   `json:"path"` // keys (ranges of them), all, count (the root says it) or none (nothing can be selected)
	Ranges   int      `json:"ranges,omitempty"`
	Why      []string `json:"why,omitempty"`    // what was not used, and why
	Sorted   bool     `json:"sorted,omitempty"` // the order was made, in memory
	RowsRead int64    `json:"rows_read"`
	Selected int64    `json:"selected"`
	Decoded  int64    `json:"fields_decoded"`
	Batches  int64    `json:"batches"`
}

// QueryRow is a row of an answer: the fields of the selection, in its order.
type QueryRow struct {
	key  string
	vals []tqVal
	sort []tqVal
}

// QueryResult is an answer without its rows.
type QueryResult struct {
	Root       RecordsAt         `json:"from"`
	Fields     []tqField         `json:"fields"`
	Next       string            `json:"next,omitempty"`
	Aggregates []json.RawMessage `json:"aggregates,omitempty"`
	Stats      QueryStats        `json:"stats"`
}

// AppendRow writes a row as a JSON object: what is missing is not in it.
func (r *QueryResult) AppendRow(b []byte, row *QueryRow) []byte {
	b = append(b, '{')
	first := true
	for i := range r.Fields {
		if row.vals[i].state == tqMissing {
			continue
		}
		if !first {
			b = append(b, ',')
		}
		first = false
		name, _ := json.Marshal(r.Fields[i].Name)
		b = append(append(b, name...), ':')
		b = r.Fields[i].append(b, &row.vals[i])
	}
	return append(b, '}')
}

// ---- expressions ------------------------------------------------------------------

// Truth of an expression for a row.
const (
	tqFalse = iota
	tqUnknown
	tqTrue
)

// tqNode is a checked expression.
type tqNode struct {
	op    string // and, or, not, eq..ge, in, prefix, is
	kids  []*tqNode
	field int
	other int // a field, or -1
	val   tqVal
	vals  []tqVal // in: ascending
	null  bool    // the value is null, or one of vals was: never true
	state [3]bool
	class uint8
	uses  []int // fields, each once
}

type tqCompiler struct {
	fields []tqField
	byName map[string]int
	nodes  int
}

func (c *tqCompiler) field(name string) (int, error) {
	i, ok := c.byName[name]
	if !ok {
		return 0, tqErr("there is no field %q", name)
	}
	return i, nil
}

func (c *tqCompiler) expr(e *QueryExpr, depth int) (*tqNode, error) {
	if c.nodes++; c.nodes > tqMaxNodes || depth > tqMaxDepth {
		return nil, tqErr("an expression has at most %d parts, %d deep", tqMaxNodes, tqMaxDepth)
	}
	kinds := 0
	for _, x := range []bool{e.And != nil, e.Or != nil, e.Not != nil, e.Field != ""} {
		if x {
			kinds++
		}
	}
	if kinds != 1 || e.Field == "" && (e.Op != "" || e.Value != nil || e.Values != nil || e.Other != "" || e.State != "") {
		return nil, tqErr("a part of an expression is one of and, or, not, or a field with op")
	}
	n := &tqNode{other: -1}
	use := func(l ...int) {
		for _, f := range l {
			if !slices.Contains(n.uses, f) {
				n.uses = append(n.uses, f)
			}
		}
	}
	if e.Field == "" {
		n.op = "and"
		kids := e.And
		if e.Or != nil {
			n.op, kids = "or", e.Or
		} else if e.Not != nil {
			n.op, kids = "not", []QueryExpr{*e.Not}
		}
		if len(kids) == 0 {
			return nil, tqErr("%q without parts", n.op)
		}
		for i := range kids {
			k, err := c.expr(&kids[i], depth+1)
			if err != nil {
				return nil, err
			}
			use(k.uses...)
			n.kids = append(n.kids, k)
		}
		return n, nil
	}
	var err error
	if n.field, err = c.field(e.Field); err != nil {
		return nil, err
	}
	use(n.field)
	f := &c.fields[n.field]
	n.op, n.class = e.Op, f.class
	given := 0
	for _, x := range []bool{e.Value != nil, e.Values != nil, e.Other != "", e.State != ""} {
		if x {
			given++
		}
	}
	if given != 1 {
		return nil, tqErr("field %q, op %q: one of value, values, other or state is needed", e.Field, e.Op)
	}
	switch e.Op {
	case "eq", "ne", "lt", "le", "gt", "ge":
		if e.Other != "" {
			if n.other, err = c.field(e.Other); err != nil {
				return nil, err
			}
			if !f.like(&c.fields[n.other]) {
				return nil, tqErr("fields %q (%s) and %q (%s) do not compare", f.Name, f.Type, e.Other, c.fields[n.other].Type)
			}
			use(n.other)
			return n, nil
		}
		if e.Value == nil {
			return nil, tqErr("field %q: %s needs a value", e.Field, e.Op)
		}
		if n.val, err = f.value(e.Value); err != nil {
			return nil, err
		}
		n.null = n.val.state != tqValue
	case "prefix":
		if e.Value == nil || f.class != tqClassBytes {
			return nil, tqErr("field %q: prefix needs a value, and a field of text or binary", e.Field)
		}
		if n.val, err = f.value(e.Value); err != nil {
			return nil, err
		}
		n.null = n.val.state != tqValue
	case "in":
		if e.Values == nil {
			return nil, tqErr("field %q: in needs values", e.Field)
		}
		if c.nodes += len(e.Values); c.nodes > 64*tqMaxNodes {
			return nil, tqErr("too many values")
		}
		for _, raw := range e.Values {
			v, err := f.value(raw)
			if err != nil {
				return nil, err
			}
			if v.state != tqValue {
				n.null = true
				continue
			}
			if f.class == tqClassFloat && v.f == 0 {
				v.f = 0 // not -0
			}
			n.vals = append(n.vals, v)
		}
		slices.SortFunc(n.vals, func(a, b tqVal) int { return tqCompare(f.class, &a, &b) })
		n.vals = slices.CompactFunc(n.vals, func(a, b tqVal) bool { return tqCompare(f.class, &a, &b) == 0 })
	case "is":
		switch e.State {
		case "missing":
			n.state[tqMissing] = true
		case "null":
			n.state[tqNull] = true
		case "empty":
			n.state[tqMissing], n.state[tqNull] = true, true
		case "value":
			n.state[tqValue] = true
		default:
			return nil, tqErr("field %q: is needs a state: missing, null, empty or value", e.Field)
		}
	default:
		return nil, tqErr("field %q: unknown op %q", e.Field, e.Op)
	}
	return n, nil
}

func tqHolds(op string, c int) bool {
	switch op {
	case "eq":
		return c == 0
	case "ne":
		return c != 0
	case "lt":
		return c < 0
	case "le":
		return c <= 0
	case "gt":
		return c > 0
	}
	return c >= 0
}

// eval sets out, by place in sel, to the truth of n for the rows in sel, whose fields are decoded.
func (n *tqNode) eval(b *tqBatch, sel []int32, out []uint8, scratch *[][]uint8) {
	switch n.op {
	case "not":
		n.kids[0].eval(b, sel, out, scratch)
		for i := range out {
			out[i] = tqTrue - out[i]
		}
		return
	case "and", "or":
		n.kids[0].eval(b, sel, out, scratch)
		var tmp []uint8
		if l := len(*scratch); l > 0 {
			tmp, *scratch = (*scratch)[l-1], (*scratch)[:l-1]
		}
		tmp = slices.Grow(tmp[:0], len(sel))[:len(sel)]
		for _, k := range n.kids[1:] {
			k.eval(b, sel, tmp, scratch)
			if n.op == "and" {
				for i, x := range tmp {
					out[i] = min(out[i], x)
				}
			} else {
				for i, x := range tmp {
					out[i] = max(out[i], x)
				}
			}
		}
		*scratch = append(*scratch, tmp)
		return
	}
	col := &b.cols[n.field]
	truth := func(ok bool) uint8 {
		if ok {
			return tqTrue
		}
		return tqFalse
	}
	switch {
	case n.op == "is":
		for i, r := range sel {
			out[i] = truth(n.state[col.state[r]])
		}
	case n.op == "in":
		for i, r := range sel {
			if col.state[r] != tqValue {
				out[i] = tqUnknown
				continue
			}
			v := col.get(n.class, int(r))
			if n.class == tqClassFloat && v.f == 0 {
				v.f = 0
			}
			_, ok := slices.BinarySearchFunc(n.vals, v, func(a, b tqVal) int { return tqCompare(n.class, &a, &b) })
			if out[i] = truth(ok); !ok && n.null {
				out[i] = tqUnknown
			}
		}
	case n.null:
		for i := range out {
			out[i] = tqUnknown
		}
	case n.op == "prefix":
		for i, r := range sel {
			if out[i] = tqUnknown; col.state[r] == tqValue {
				out[i] = truth(bytes.HasPrefix(col.b[r], n.val.b))
			}
		}
	case n.other >= 0:
		oc := &b.cols[n.other]
		for i, r := range sel {
			if out[i] = tqUnknown; col.state[r] != tqValue || oc.state[r] != tqValue {
				continue
			}
			c := 0
			switch n.class {
			case tqClassInt:
				c = col.n[r].cmp(oc.n[r])
			case tqClassFloat:
				c = tqFloatCmp(col.f[r], oc.f[r])
			default:
				c = bytes.Compare(col.b[r], oc.b[r])
			}
			out[i] = truth(tqHolds(n.op, c))
		}
	default:
		var is [3]uint8 // the truth for less, equal, greater
		for c := -1; c <= 1; c++ {
			is[c+1] = truth(tqHolds(n.op, c))
		}
		switch n.class {
		case tqClassInt:
			for i, r := range sel {
				if out[i] = tqUnknown; col.state[r] == tqValue {
					out[i] = is[col.n[r].cmp(n.val.n)+1]
				}
			}
		case tqClassFloat:
			for i, r := range sel {
				if out[i] = tqUnknown; col.state[r] == tqValue {
					out[i] = is[tqFloatCmp(col.f[r], n.val.f)+1]
				}
			}
		default:
			for i, r := range sel {
				if out[i] = tqUnknown; col.state[r] == tqValue {
					out[i] = is[bytes.Compare(col.b[r], n.val.b)+1]
				}
			}
		}
	}
}

// ---- ranges of keys ------------------------------------------------------------------

// tqRanges turns what conjuncts say about fields, in the order in which a key has them, into ranges of keys below a prefix. Every
// row for which the conjuncts are true has its key in one of them. They are ascending and apart. narrowed is how many of the
// fields were of use.
func tqRanges(conj []*tqNode, fields []int, prefix []byte, tuple func(prefix []byte, field int, v *tqVal, part bool) (tqRange, []byte, bool)) (out []tqRange, narrowed int) {
	prefixes := [][]byte{prefix}
	for _, f := range fields {
		// The values that the field must have, if the conjuncts list some.
		var vals []tqVal
		listed := false
		for _, n := range conj {
			if n.field != f || n.other >= 0 {
				continue
			}
			var l []tqVal
			switch {
			case n.op == "eq" && !n.null:
				l = []tqVal{n.val}
			case n.op == "eq":
			case n.op == "in":
				l = n.vals
			case n.op == "is" && !n.state[tqValue] && n.state[tqMissing] != n.state[tqNull]:
				l = []tqVal{{state: tqMissing}}
				if n.state[tqNull] {
					l[0].state = tqNull
				}
			default:
				continue
			}
			if !listed {
				vals, listed = slices.Clone(l), true
				continue
			}
			vals = slices.DeleteFunc(vals, func(v tqVal) bool {
				return !slices.ContainsFunc(l, func(x tqVal) bool { return tqSame(n.class, &v, &x) })
			})
		}
		if listed && len(prefixes)*len(vals) <= tqMaxRanges {
			var next [][]byte
			var ranges []tqRange
			for _, p := range prefixes {
				for i := range vals {
					r, follow, ok := tuple(p, f, &vals[i], false)
					if !ok {
						return tqClose(prefixes), narrowed
					}
					ranges = append(ranges, r)
					if follow != nil {
						next = append(next, follow)
					}
				}
			}
			if narrowed++; len(next) != len(ranges) || len(ranges) == 0 {
				return ranges, narrowed
			}
			prefixes = next
			continue
		}
		// Else bounds.
		bounded := false
		for _, p := range prefixes {
			r := tqRange{string(p), tqKeyEnd(string(p))}
			none := false
			for _, n := range conj {
				if n.field != f || n.other >= 0 || n.op != "lt" && n.op != "le" && n.op != "gt" && n.op != "ge" && n.op != "prefix" {
					continue
				}
				if n.null {
					none, bounded = true, true
					continue
				}
				x, _, ok := tuple(p, f, &n.val, n.op == "prefix")
				if !ok {
					continue
				}
				bounded = true
				if n.op != "lt" && n.op != "le" { // above, or at
					if n.op == "gt" {
						x.lo = x.hi
						none = none || x.hi == ""
					}
					r.lo = max(r.lo, x.lo)
				}
				if n.op != "gt" && n.op != "ge" {
					if n.op == "lt" {
						x.hi = x.lo
					}
					if x.hi != "" && (r.hi == "" || x.hi < r.hi) {
						r.hi = x.hi
					}
				}
			}
			if !none && (r.hi == "" || r.lo < r.hi) {
				out = append(out, r)
			}
		}
		if bounded {
			narrowed++
		}
		return out, narrowed
	}
	return tqClose(prefixes), narrowed
}

func tqClose(prefixes [][]byte) (out []tqRange) {
	for _, p := range prefixes {
		out = append(out, tqRange{string(p), tqKeyEnd(string(p))})
	}
	return out
}

// tqSame reports that two values compare equal.
func tqSame(class uint8, a, b *tqVal) bool {
	if class == tqClassFloat && a.state == tqValue && b.state == tqValue {
		return tqFloatCmp(a.f, b.f) == 0
	}
	return tqCompare(class, a, b) == 0
}

// ---- aggregates ----------------------------------------------------------------------

type tqAgg struct {
	op    string
	field int // -1: rows
	n     int64
	best  tqVal
	acc   tqInt
	over  *big.Int // what did not fit acc any more
	sum   *tqFloatSum
}

// tqFloatSum is an exact sum of floats: a fixed-point number of 2^-1074 as digits of 32 bits, each in 64 so that carries wait.
type tqFloatSum struct {
	digit    [67]int64
	n        int
	pos, neg bool // infinities
	nan      bool
}

func (s *tqFloatSum) add(x float64) {
	u := math.Float64bits(x)
	e, m := int(u>>52&0x7ff), u&(1<<52-1)
	if e == 0x7ff {
		s.nan, s.pos, s.neg = s.nan || m != 0, s.pos || m == 0 && x > 0, s.neg || m == 0 && x < 0
		return
	}
	if e > 0 {
		m |= 1 << 52
		e--
	}
	hi, lo := bits.Mul64(m, 1<<(e&31))
	i := e >> 5
	d := [3]int64{int64(uint32(lo)), int64(lo >> 32), int64(hi)}
	if u>>63 == 0 {
		s.digit[i] += d[0]
		s.digit[i+1] += d[1]
		s.digit[i+2] += d[2]
	} else {
		s.digit[i] -= d[0]
		s.digit[i+1] -= d[1]
		s.digit[i+2] -= d[2]
	}
	if s.n++; s.n == 1<<30 {
		s.n = 0
		var c int64
		for i := range s.digit[:len(s.digit)-1] {
			v := s.digit[i] + c
			c = v >> 32
			s.digit[i] = v & (1<<32 - 1)
		}
		s.digit[len(s.digit)-1] += c
	}
}

// value is the sum rounded once, to the nearest float.
func (s *tqFloatSum) value() float64 {
	switch {
	case s.nan || s.pos && s.neg:
		return math.NaN()
	case s.pos:
		return math.Inf(1)
	case s.neg:
		return math.Inf(-1)
	}
	x := new(big.Int)
	for i := len(s.digit) - 1; i >= 0; i-- {
		x.Add(x.Lsh(x, 32), big.NewInt(s.digit[i]))
	}
	if x.Sign() == 0 {
		return 0
	}
	f := new(big.Float).SetPrec(uint(max(x.BitLen(), 64))).SetInt(x)
	v, _ := f.SetMantExp(f, -1074).Float64()
	return v
}

func (a *tqAgg) add(class uint8, col *tqCol, sel []int32) {
	if a.field < 0 {
		a.n += int64(len(sel))
		return
	}
	for _, r := range sel {
		if col.state[r] != tqValue {
			continue
		}
		a.n++
		switch a.op {
		case "min", "max":
			v := col.get(class, int(r))
			c := 0
			if a.best.state == tqValue {
				c = tqCompare(class, &v, &a.best)
			}
			if a.best.state != tqValue || a.op == "min" && c < 0 || a.op == "max" && c > 0 {
				a.best = v
			}
		case "sum":
			if class == tqClassFloat {
				if a.sum == nil {
					a.sum = &tqFloatSum{}
				}
				a.sum.add(col.f[r])
				continue
			}
			x := col.n[r]
			lo, carry := bits.Add64(a.acc.lo, x.lo, 0)
			hi := a.acc.hi + x.hi + int64(carry)
			if (a.acc.hi >= 0) == (x.hi >= 0) && (hi >= 0) != (x.hi >= 0) {
				if a.over == nil {
					a.over = new(big.Int)
				}
				a.over.Add(a.over, a.acc.big())
				a.acc = x
				continue
			}
			a.acc = tqInt{hi, lo}
		}
	}
}

// result writes an aggregate as JSON: null if there was no value.
func (a *tqAgg) result(fields []tqField) json.RawMessage {
	if a.op == "count" {
		return strconv.AppendInt(nil, a.n, 10)
	}
	f := fields[a.field]
	switch {
	case a.n == 0:
		return json.RawMessage("null")
	case a.op != "sum":
		return f.append(nil, &a.best)
	case f.class == tqClassFloat:
		f.kind = "float64"
		return f.append(nil, &tqVal{state: tqValue, f: a.sum.value()})
	}
	x := a.acc.big()
	if a.over != nil {
		x.Add(x, a.over)
	}
	if f.kind == "decimal" {
		return json.RawMessage(strconv.Quote(tqDecimal(x, f.scale)))
	}
	return json.RawMessage(x.String())
}

// ---- carrying a query out -----------------------------------------------------------------

// tqPlan is a checked query over a source.
type tqPlan struct {
	src    tqSource
	q      *RecordsQuery
	res    QueryResult
	fields []tqField
	conj   []*tqNode
	sel    []int // the fields of an answer
	order  []int
	desc   []bool
	sorted bool // the order must be made
	back   bool // keys from the last to the first
	ranges []tqRange
	sum    [32]byte // of the query
	aggs   []*tqAgg
	after  *tqPlace
}

// tqPlace is where an answer stopped.
type tqPlace struct {
	key  string
	sort []tqVal
}

func tqPlanOf(src tqSource, at RecordsAt, q *RecordsQuery) (*tqPlan, error) {
	if q.Version != tqVersion {
		return nil, tqErr("version %d (this build speaks %d)", q.Version, tqVersion)
	}
	if q.Limit < 0 || q.MaxRead < 0 {
		return nil, tqErr("a negative limit")
	}
	p := &tqPlan{src: src, q: q, fields: src.fields()}
	p.res.Root = at
	c := tqCompiler{fields: p.fields, byName: map[string]int{}}
	for i := range p.fields {
		c.byName[p.fields[i].Name] = i
	}
	if q.Where != nil {
		n, err := c.expr(q.Where, 1)
		if err != nil {
			return nil, err
		}
		var flat func(n *tqNode)
		flat = func(n *tqNode) {
			if n.op != "and" {
				p.conj = append(p.conj, n)
				return
			}
			for _, k := range n.kids {
				flat(k)
			}
		}
		flat(n)
	}
	for i := range q.Aggregate {
		a := &q.Aggregate[i]
		x := &tqAgg{op: a.Op, field: -1}
		if a.Field != "" {
			var err error
			if x.field, err = c.field(a.Field); err != nil {
				return nil, err
			}
		}
		switch {
		case a.Op != "count" && a.Op != "min" && a.Op != "max" && a.Op != "sum":
			return nil, tqErr("unknown aggregate %q", a.Op)
		case a.Op != "count" && a.Field == "":
			return nil, tqErr("%s needs a field", a.Op)
		case a.Op == "sum" && (p.fields[x.field].class == tqClassBytes || p.fields[x.field].kind == "timestamp" || p.fields[x.field].kind == "bool"):
			return nil, tqErr("field %q is %s: no sum", a.Field, p.fields[x.field].Type)
		}
		p.aggs = append(p.aggs, x)
	}
	if len(p.aggs) > tqMaxFields || len(p.aggs) > 0 && (len(q.Select) > 0 || len(q.Order) > 0 || q.Limit > 0 || q.After != "") {
		return nil, tqErr("aggregates, at most %d, are over all rows: no select, order, limit or after", tqMaxFields)
	}
	if len(q.Select) == 0 && len(p.aggs) == 0 {
		for i := range p.fields {
			p.sel = append(p.sel, i)
		}
	}
	for _, name := range q.Select {
		i, err := c.field(name)
		if err != nil {
			return nil, err
		}
		if slices.Contains(p.sel, i) {
			return nil, tqErr("field %q is selected twice", name)
		}
		p.sel = append(p.sel, i)
	}
	p.res.Fields = []tqField{}
	for _, i := range p.sel {
		p.res.Fields = append(p.res.Fields, p.fields[i])
	}
	var keys []int
	for k := 1; ; k++ {
		i := slices.IndexFunc(p.fields, func(f tqField) bool { return f.Key == k })
		if i < 0 {
			break
		}
		keys = append(keys, i)
	}
	// The order. A field that the expression fixes to one value orders nothing.
	fixed := func(f int) bool {
		return p.fields[f].class != tqClassFloat && slices.ContainsFunc(p.conj, func(n *tqNode) bool { return n.op == "eq" && n.field == f && n.other < 0 })
	}
	for _, o := range q.Order {
		i, err := c.field(o.Field)
		if err != nil {
			return nil, err
		}
		if slices.Contains(p.order, i) {
			return nil, tqErr("field %q is in the order twice", o.Field)
		}
		if !fixed(i) {
			p.order, p.desc = append(p.order, i), append(p.desc, o.Desc)
		}
	}
	free := slices.DeleteFunc(slices.Clone(keys), fixed)
	switch n := min(len(p.order), len(free)); {
	case len(free) > 0 && slices.Equal(p.order[:n], free[:n]) && !slices.Contains(p.desc[:n], true) && (n == len(p.order) || n == len(free)):
	case n == len(free) && n > 0 && slices.Equal(p.order[:n], free) && !slices.Contains(p.desc[:n], false):
		p.back = true
	default:
		p.sorted = len(p.order) > 0
	}
	if !p.sorted {
		p.order, p.desc = nil, nil
	}
	p.res.Stats.Sorted = p.sorted
	if p.sorted && q.Limit > tqMaxLimit {
		return nil, tqErr("an order other than that of keys keeps at most %d rows: ask for less and go on with after", tqMaxLimit)
	}
	// What is read.
	whole := src.whole()
	p.ranges, p.res.Stats.Path = []tqRange{whole}, "all"
	if len(p.conj) > 0 && len(keys) > 0 {
		if r, n := tqRanges(p.conj, keys, []byte(whole.lo), src.tuple); n > 0 {
			slices.SortFunc(r, func(a, b tqRange) int { return strings.Compare(a.lo, b.lo) })
			if p.ranges, p.res.Stats.Path, p.res.Stats.Ranges = r, "keys", len(r); len(r) == 0 {
				p.res.Stats.Path = "none"
			}
		}
	}
	if len(p.conj) == 0 && len(p.aggs) > 0 && !slices.ContainsFunc(p.aggs, func(a *tqAgg) bool { return a.field >= 0 }) {
		p.res.Stats.Path, p.ranges = "count", nil
	}
	plain := *q
	plain.Limit, plain.After, plain.MaxRead, plain.Explain, plain.From = 0, "", 0, false, RecordsAt{}
	text, err := json.Marshal(&plain)
	if err != nil {
		return nil, tqErr("%v", err)
	}
	p.sum = sha256.Sum256(text)
	if q.After != "" {
		if p.after, err = p.place(q.After); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// token names the place after a row: a digest of the query, the generation and the place | u8 1 if sorted | values | the key.
func (p *tqPlan) token(at *tqPlace) string {
	var b []byte
	for i := range at.sort {
		v := &at.sort[i]
		if b = append(b, v.state); v.state != tqValue {
			continue
		}
		switch p.fields[p.order[i]].class {
		case tqClassInt:
			b = binary.BigEndian.AppendUint64(binary.BigEndian.AppendUint64(b, uint64(v.n.hi)), v.n.lo)
		case tqClassFloat:
			b = binary.BigEndian.AppendUint64(b, math.Float64bits(v.f))
		default:
			b = append(binary.AppendUvarint(b, uint64(len(v.b))), v.b...)
		}
	}
	b = append(b, at.key...)
	sum := p.seal(b)
	return base64.RawURLEncoding.EncodeToString(append(sum[:16:16], b...))
}

func (p *tqPlan) seal(place []byte) [32]byte {
	h := sha256.New()
	h.Write(p.sum[:])
	h.Write([]byte(p.res.Root.Commitment))
	h.Write(place)
	return [32]byte(h.Sum(nil))
}

func (p *tqPlan) place(token string) (*tqPlace, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) < 16 {
		return nil, errQueryToken
	}
	b := raw[16:]
	if sum := p.seal(b); !bytes.Equal(sum[:16], raw[:16]) {
		return nil, errQueryToken
	}
	at := &tqPlace{}
	take := func(n int) []byte {
		if n < 0 || n > len(b) {
			err, b = errQueryToken, nil
			return make([]byte, min(max(n, 0), 16))
		}
		x := b[:n]
		b = b[n:]
		return x
	}
	for _, f := range p.order {
		v := tqVal{state: take(1)[0]}
		if v.state == tqValue {
			switch p.fields[f].class {
			case tqClassInt:
				v.n = tqInt{int64(binary.BigEndian.Uint64(take(8))), binary.BigEndian.Uint64(take(8))}
			case tqClassFloat:
				v.f = math.Float64frombits(binary.BigEndian.Uint64(take(8)))
			default:
				n, k := binary.Uvarint(b)
				take(max(k, 0))
				v.b = take(int(min(n, 1<<30)))
			}
		}
		if at.sort = append(at.sort, v); err != nil {
			return nil, err
		}
	}
	at.key = string(b)
	return at, nil
}

// less orders places in the answer.
func (p *tqPlan) cmp(a, b *tqPlace) int {
	for i, f := range p.order {
		if c := tqCompare(p.fields[f].class, &a.sort[i], &b.sort[i]); c != 0 {
			if p.desc[i] {
				return -c
			}
			return c
		}
	}
	return strings.Compare(a.key, b.key)
}

// tqBest keeps the first rows of an order; the last of them is on top.
type tqBest struct {
	p    *tqPlan
	rows []tqKept
}

type tqKept struct {
	at   tqPlace
	vals []tqVal
}

func (h *tqBest) Len() int           { return len(h.rows) }
func (h *tqBest) Less(i, j int) bool { return h.p.cmp(&h.rows[i].at, &h.rows[j].at) > 0 }
func (h *tqBest) Swap(i, j int)      { h.rows[i], h.rows[j] = h.rows[j], h.rows[i] }
func (h *tqBest) Push(x any)         { h.rows = append(h.rows, x.(tqKept)) }
func (h *tqBest) Pop() any {
	x := h.rows[len(h.rows)-1]
	h.rows = h.rows[:len(h.rows)-1]
	return x
}

// run carries the plan out. emit gets the rows of the answer in order, and may say stop: the answer then ends after this row. The
// row and its values are valid during the call only.
func (p *tqPlan) run(ctx context.Context, emit func(*QueryRow) (stop bool, err error)) (*QueryResult, error) {
	st := &p.res.Stats
	if p.q.Explain {
		return &p.res, nil
	}
	if st.Path == "count" {
		for _, a := range p.aggs {
			a.n = p.src.count()
		}
		st.Selected = p.src.count()
	}
	limit := p.q.Limit
	if p.sorted && limit == 0 {
		limit = tqMaxLimit
	}
	var sel []int32
	var truth []uint8
	var scratch [][]uint8
	decode := func(b *tqBatch, fields []int) error {
		var need []int
		for _, f := range fields {
			if !b.have[f] && !slices.Contains(need, f) {
				need = append(need, f)
			}
		}
		if len(need) == 0 || len(sel) == 0 {
			return nil
		}
		st.Decoded += int64(len(need)) * int64(len(sel))
		for _, f := range need {
			b.have[f] = true
		}
		return p.src.decode(b, sel, need)
	}
	best := &tqBest{p: p}
	more := false
	var last tqPlace
	emitted := 0
	row := &QueryRow{vals: make([]tqVal, len(p.sel))}
	var aggFields []int
	for _, a := range p.aggs {
		if a.field >= 0 {
			aggFields = append(aggFields, a.field)
		}
	}
	batch := func(b *tqBatch) (stop bool, err error) {
		if err := ctx.Err(); err != nil {
			return true, err
		}
		n := len(b.keys)
		st.Batches++
		if st.RowsRead += int64(n); p.q.MaxRead > 0 && st.RowsRead > p.q.MaxRead {
			return true, fmt.Errorf("%w (%d; read by %s)", errQueryBudget, p.q.MaxRead, st.Path)
		}
		if len(b.cols) != len(p.fields) {
			b.cols, b.have = make([]tqCol, len(p.fields)), make([]bool, len(p.fields))
		}
		clear(b.have)
		sel = sel[:0]
		for i := range n {
			sel = append(sel, int32(i))
		}
		for _, c := range p.conj {
			if len(sel) == 0 {
				return false, nil
			}
			if err := decode(b, c.uses); err != nil {
				return true, err
			}
			truth = slices.Grow(truth[:0], len(sel))[:len(sel)]
			c.eval(b, sel, truth, &scratch)
			k := 0
			for i, r := range sel {
				sel[k] = r
				if truth[i] == tqTrue {
					k++
				}
			}
			sel = sel[:k]
		}
		if len(p.aggs) > 0 {
			st.Selected += int64(len(sel))
			if err := decode(b, aggFields); err != nil {
				return true, err
			}
			for _, a := range p.aggs {
				if a.field < 0 {
					a.add(0, nil, sel)
				} else {
					a.add(p.fields[a.field].class, &b.cols[a.field], sel)
				}
			}
			return false, nil
		}
		if p.sorted {
			if err := decode(b, p.order); err != nil {
				return true, err
			}
			var taken []tqKept
			k := 0
			for _, r := range sel {
				at := tqPlace{key: b.keys[r], sort: make([]tqVal, len(p.order))}
				for i, f := range p.order {
					at.sort[i] = b.cols[f].get(p.fields[f].class, int(r))
				}
				if p.after != nil && p.cmp(&at, p.after) <= 0 {
					continue
				}
				st.Selected++
				if len(best.rows) == limit && p.cmp(&at, &best.rows[0].at) >= 0 {
					more = true
					continue
				}
				taken = append(taken, tqKept{at: at})
				sel[k] = r
				k++
			}
			sel = sel[:k]
			if err := decode(b, p.sel); err != nil {
				return true, err
			}
			own := func(v tqVal) tqVal { v.b = bytes.Clone(v.b); return v } // not the whole node that it is in
			for i, r := range sel {
				x := taken[i]
				if len(best.rows) == limit && p.cmp(&x.at, &best.rows[0].at) >= 0 {
					more = true
					continue
				}
				for j := range x.at.sort {
					x.at.sort[j] = own(x.at.sort[j])
				}
				for _, f := range p.sel {
					x.vals = append(x.vals, own(b.cols[f].get(p.fields[f].class, int(r))))
				}
				if heap.Push(best, x); len(best.rows) > limit {
					heap.Pop(best)
					more = true
				}
			}
			return false, nil
		}
		if limit > 0 && len(sel) > limit-emitted {
			sel, more = sel[:limit-emitted], true
		}
		if err := decode(b, p.sel); err != nil {
			return true, err
		}
		for i, r := range sel {
			row.key = b.keys[r]
			for j, f := range p.sel {
				row.vals[j] = b.cols[f].get(p.fields[f].class, int(r))
			}
			st.Selected++
			emitted++
			last = tqPlace{key: row.key}
			if stop, err := emit(row); err != nil || stop {
				more = more || stop && (i < len(sel)-1 || int(r) < n-1)
				return true, err
			}
		}
		return limit > 0 && emitted == limit, nil
	}
	size := 64
	if limit == 0 || p.sorted || len(p.aggs) > 0 {
		size = tqBatchRows
	}
	stopped := false
	for i := range p.ranges {
		r := p.ranges[i]
		if p.back {
			r = p.ranges[len(p.ranges)-1-i]
		}
		if p.after != nil && !p.sorted {
			if p.back {
				if r.hi == "" || p.after.key < r.hi {
					r.hi = p.after.key
				}
			} else {
				r.lo = max(r.lo, p.after.key+"\x00")
			}
			if r.hi != "" && r.lo >= r.hi {
				continue
			}
		}
		err := p.src.scan(ctx, r, p.back, size, func(b *tqBatch) (bool, error) {
			stop, err := batch(b)
			stopped = stopped || stop
			return stop, err
		})
		if err != nil {
			return nil, err
		}
		if size = tqBatchRows; stopped {
			break
		}
	}
	if p.sorted {
		slices.SortFunc(best.rows, func(a, b tqKept) int { return p.cmp(&a.at, &b.at) })
		for i := range best.rows {
			x := &best.rows[i]
			row.key, row.vals, last = x.at.key, x.vals, x.at
			if stop, err := emit(row); err != nil {
				return nil, err
			} else if stop {
				more = more || i < len(best.rows)-1
				break
			}
		}
	} else {
		more = more || stopped // the rows after the last one were not looked at: there may be none
	}
	if more && len(p.aggs) == 0 {
		p.res.Next = p.token(&last)
	}
	for _, a := range p.aggs {
		p.res.Aggregates = append(p.res.Aggregates, a.result(p.fields))
	}
	return &p.res, nil
}

// ---- collections without a schema --------------------------------------------------------------

// tqJSONRows reads the values of a collection as JSON objects with fields that the request declares. At most one field is the key itself.
type tqJSONRows struct {
	rd  *RecordsReader
	fs  []tqField
	key int // or -1
}

func (s *Store) tqJSONSource(rd *RecordsReader, fields []tqField) (*tqJSONRows, error) {
	x := &tqJSONRows{rd: rd, fs: slices.Clone(fields), key: -1}
	if len(fields) == 0 || len(fields) > tqMaxFields {
		return nil, tqErr("collection %s has no schema: the query says what its JSON objects have, 1 to %d fields", rd.root.ID, tqMaxFields)
	}
	seen := map[string]bool{}
	for i := range x.fs {
		f := &x.fs[i]
		if f.Name == "" || seen[f.Name] {
			return nil, tqErr("field %d needs a name of its own", i)
		}
		seen[f.Name] = true
		if err := f.parse(); err != nil {
			return nil, err
		}
		if f.Key != 0 {
			if f.Key != 1 || x.key >= 0 || f.class != tqClassBytes {
				return nil, tqErr("field %q: the key of a collection without a schema is one field of text or binary", f.Name)
			}
			x.key = i
		}
	}
	return x, nil
}

func (x *tqJSONRows) fields() []tqField { return x.fs }
func (x *tqJSONRows) whole() tqRange    { return tqRange{} }
func (x *tqJSONRows) count() int64      { return x.rd.root.Records }

func (x *tqJSONRows) tuple(prefix []byte, field int, v *tqVal, part bool) (r tqRange, next []byte, ok bool) {
	if field != x.key {
		return r, nil, false
	}
	if v.state != tqValue { // a key always has one
		return tqRange{"\x00", "\x00"}, nil, true
	}
	r.lo = string(v.b)
	if r.hi = r.lo + "\x00"; part {
		r.hi = tqKeyEnd(r.lo)
	}
	return r, nil, true
}

func (x *tqJSONRows) scan(ctx context.Context, r tqRange, reverse bool, max int, fn func(*tqBatch) (bool, error)) error {
	return x.rd.s.recBatches(x.rd, r, reverse, max, fn)
}

// recBatches gives the rows of a map in a range, as they are encoded.
func (s *Store) recBatches(rd *RecordsReader, r tqRange, reverse bool, max int, fn func(*tqBatch) (stop bool, err error)) error {
	defer s.beginRead()()
	if r.hi != "" && r.lo >= r.hi {
		return nil
	}
	b := &tqBatch{}
	end := errors.New("end")
	flush := func() error {
		if len(b.keys) == 0 {
			return nil
		}
		stop, err := fn(b)
		if b.keys, b.rows = b.keys[:0], b.rows[:0]; err == nil && stop {
			err = end
		}
		max = tqBatchRows
		return err
	}
	add := func(k string, v []byte) error {
		if b.keys, b.rows = append(b.keys, k), append(b.rows, v); len(b.keys) >= max {
			return flush()
		}
		return nil
	}
	var err error
	if reverse {
		err = s.recDescend(rd.root.tree, r.hi, func(k string, v []byte) error {
			if k < r.lo {
				return cmp.Or(flush(), end)
			}
			return add(k, v)
		})
	} else {
		it := rd.view.iter(r.lo)
		for err == nil && it.next() && (r.hi == "" || it.key < r.hi) {
			err = add(it.key, it.val)
		}
		err = cmp.Or(err, it.err())
	}
	if err == nil {
		err = flush()
	}
	if err == end {
		err = nil
	}
	return err
}

func (x *tqJSONRows) decode(b *tqBatch, sel []int32, fields []int) error {
	parse := false
	for _, f := range fields {
		b.cols[f].reset(x.fs[f].class, len(b.keys))
		parse = parse || f != x.key
	}
	for _, r := range sel {
		bad := func(err error) error { return fmt.Errorf("%w: key %q: %v", errQueryRow, b.keys[r], err) }
		var obj map[string]json.RawMessage
		if parse {
			v, err := recDecode(b.rows[r])
			if err != nil {
				return err
			}
			raw, err := x.rd.s.recValue(&v)
			if err != nil {
				return err
			}
			if err := json.Unmarshal(raw, &obj); err != nil || obj == nil {
				return bad(cmp.Or(err, errors.New("no JSON object")))
			}
		}
		for _, f := range fields {
			var v tqVal
			if f == x.key {
				v = tqVal{state: tqValue, b: []byte(b.keys[r])}
				if x.fs[f].kind == "text" && !utf8.Valid(v.b) {
					return bad(errors.New("the key is not text"))
				}
			} else if raw, ok := obj[x.fs[f].Name]; ok {
				var err error
				if v, err = x.fs[f].value(raw); err != nil {
					return bad(err)
				}
			}
			b.cols[f].set(x.fs[f].class, int(r), &v)
		}
	}
	return nil
}

// ---- requests to a store -----------------------------------------------------------------------

// RecordsQuery answers q; emit gets the rows in order (tqPlan.run).
func (s *Store) RecordsQuery(ctx context.Context, q *RecordsQuery, emit func(*QueryResult, *QueryRow) (stop bool, err error)) (*QueryResult, error) {
	if !validSnapshotUUID(q.From.ID) || !rootCommitment(q.From.Commitment) {
		return nil, tqErr("from names a collection")
	}
	rd, err := s.RecordsOpen(q.From.ID, q.From.Generation)
	if err != nil {
		return nil, err
	}
	defer rd.Close()
	if err := composeCommitment(q.From.Commitment, rd.root.commit); err != nil {
		return nil, fmt.Errorf("%w: from %s: %v", errRecordsConflict, q.From, err)
	}
	src, err := s.tqJSONSource(rd, q.Fields)
	if err != nil {
		return nil, err
	}
	p, err := tqPlanOf(src, RecordsAt{rd.root.ID, rd.root.Gen, hex.EncodeToString(rd.root.commit[:])}, q)
	if err != nil {
		return nil, err
	}
	return p.run(ctx, func(r *QueryRow) (bool, error) { return emit(&p.res, r) })
}

// queryReply is RecordsQuery as one answer of a server: at most tqMaxLimit rows and about tqReplyBytes, the rest with its token.
func (s *Store) queryReply(ctx context.Context, q *RecordsQuery) (any, error) {
	if q.Limit == 0 || q.Limit > tqMaxLimit {
		if len(q.Aggregate) == 0 {
			q.Limit = tqMaxLimit
		}
	}
	rows := []byte{'['}
	res, err := s.RecordsQuery(ctx, q, func(x *QueryResult, r *QueryRow) (bool, error) {
		if len(rows) > 1 {
			rows = append(rows, ',')
		}
		rows = x.AppendRow(rows, r)
		return len(rows) >= tqReplyBytes, nil
	})
	if err != nil {
		return nil, err
	}
	return struct {
		*QueryResult
		Rows json.RawMessage `json:"rows"`
	}{res, append(rows, ']')}, nil
}

// queryPages prints the rows of a query as JSON lines, page after page until its limit or the end, or its aggregates as one line. The
// first answer names the generation, which the others are asked for.
func queryPages(q *RecordsQuery, w io.Writer, call func(body []byte) (json.RawMessage, error)) error {
	out := bufio.NewWriter(w)
	for left := q.Limit; ; {
		body, err := json.Marshal(q)
		if err != nil {
			return err
		}
		data, err := call(body)
		if err != nil {
			return errors.Join(err, out.Flush())
		}
		var r struct {
			QueryResult
			Rows []json.RawMessage `json:"rows"`
		}
		if err := json.Unmarshal(data, &r); err != nil {
			return err
		}
		if len(q.Aggregate) > 0 || q.Explain {
			if q.Explain {
				data, err = json.Marshal(r.Stats)
			} else {
				data, err = json.Marshal(r.Aggregates)
			}
			out.Write(append(data, '\n'))
			return errors.Join(err, out.Flush())
		}
		for _, x := range r.Rows {
			out.Write(append(x, '\n'))
		}
		if left > 0 {
			if left -= len(r.Rows); left <= 0 {
				return out.Flush()
			}
			q.Limit = left
		}
		if r.Next == "" {
			return out.Flush()
		}
		q.From, q.After = r.Root, r.Next
	}
}
