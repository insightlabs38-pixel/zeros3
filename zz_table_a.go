package main

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ---- types and schemas ------------------------------------------------------------

// iceType is a type of the Iceberg specification (version 2).
type iceType struct {
	kind   string     // boolean, int, long, ..., decimal, fixed; struct, list, map
	p, s   int        // decimal: precision and scale; fixed: p bytes
	fields []iceField // struct; list: the element; map: key and value
}

type iceField struct {
	id       int
	name     string
	required bool
	typ      *iceType
	doc      string
}

type iceSchema struct {
	id     int
	ident  []int // identifier fields
	fields []iceField
}

var icePrimitives = []string{"boolean", "int", "long", "float", "double", "date", "time", "timestamp", "timestamptz", "string", "uuid", "binary"}

func (t *iceType) nested() bool { return t.kind == "struct" || t.kind == "list" || t.kind == "map" }

func (t *iceType) String() string {
	switch t.kind {
	case "decimal":
		return fmt.Sprintf("decimal(%d, %d)", t.p, t.s)
	case "fixed":
		return fmt.Sprintf("fixed[%d]", t.p)
	}
	return t.kind
}

func iceParseType(x string) (*iceType, error) {
	x = strings.TrimSpace(x)
	if slices.Contains(icePrimitives, x) {
		return &iceType{kind: x}, nil
	}
	var t iceType
	if rest, ok := strings.CutPrefix(x, "decimal("); ok && strings.HasSuffix(rest, ")") {
		p, s, both := strings.Cut(strings.TrimSuffix(rest, ")"), ",")
		var e1, e2 error
		t.kind = "decimal"
		t.p, e1 = strconv.Atoi(strings.TrimSpace(p))
		t.s, e2 = strconv.Atoi(strings.TrimSpace(s))
		if both && e1 == nil && e2 == nil && t.p > 0 && t.p <= 38 && t.s >= 0 && t.s <= t.p {
			return &t, nil
		}
	} else if rest, ok := strings.CutPrefix(x, "fixed["); ok && strings.HasSuffix(rest, "]") {
		n, err := strconv.Atoi(strings.TrimSuffix(rest, "]"))
		if t = (iceType{kind: "fixed", p: n}); err == nil && n > 0 && n <= 1<<20 {
			return &t, nil
		}
	}
	return nil, tableErr("%q is no type of a table (format version 2)", x)
}

type iceFieldJSON struct {
	ID             int      `json:"id"`
	Name           string   `json:"name"`
	Required       bool     `json:"required"`
	Type           *iceType `json:"type"`
	Doc            string   `json:"doc,omitempty"`
	InitialDefault any      `json:"initial-default,omitempty"` // version 3: refused
	WriteDefault   any      `json:"write-default,omitempty"`
}

type iceTypeJSON struct {
	Type            string     `json:"type"`
	Fields          []iceField `json:"fields,omitempty"`
	ElementID       int        `json:"element-id,omitempty"`
	ElementRequired *bool      `json:"element-required,omitempty"`
	Element         *iceType   `json:"element,omitempty"`
	KeyID           int        `json:"key-id,omitempty"`
	Key             *iceType   `json:"key,omitempty"`
	ValueID         int        `json:"value-id,omitempty"`
	ValueRequired   *bool      `json:"value-required,omitempty"`
	Value           *iceType   `json:"value,omitempty"`
}

func (f iceField) MarshalJSON() ([]byte, error) {
	return json.Marshal(iceFieldJSON{ID: f.id, Name: f.name, Required: f.required, Type: f.typ, Doc: f.doc})
}

func (f *iceField) UnmarshalJSON(b []byte) error {
	var x iceFieldJSON
	if err := json.Unmarshal(b, &x); err != nil {
		return err
	}
	if x.InitialDefault != nil || x.WriteDefault != nil {
		return tableErr("column %q has a default value, which format version 2 does not know", x.Name)
	}
	if x.Type == nil {
		return tableErr("column %q has no type", x.Name)
	}
	*f = iceField{x.ID, x.Name, x.Required, x.Type, x.Doc}
	return nil
}

func (t *iceType) MarshalJSON() ([]byte, error) {
	switch t.kind {
	case "struct":
		return json.Marshal(iceTypeJSON{Type: t.kind, Fields: t.fields})
	case "list":
		return json.Marshal(iceTypeJSON{Type: t.kind, ElementID: t.fields[0].id, ElementRequired: &t.fields[0].required, Element: t.fields[0].typ})
	case "map":
		return json.Marshal(iceTypeJSON{Type: t.kind, KeyID: t.fields[0].id, Key: t.fields[0].typ,
			ValueID: t.fields[1].id, ValueRequired: &t.fields[1].required, Value: t.fields[1].typ})
	}
	return json.Marshal(t.String())
}

func (t *iceType) UnmarshalJSON(b []byte) error {
	var name string
	if json.Unmarshal(b, &name) == nil {
		x, err := iceParseType(name)
		if err == nil {
			*t = *x
		}
		return err
	}
	var x iceTypeJSON
	if err := json.Unmarshal(b, &x); err != nil {
		return err
	}
	yes := func(b *bool) bool { return b != nil && *b }
	*t = iceType{kind: x.Type}
	switch {
	case x.Type == "struct":
		t.fields = x.Fields
	case x.Type == "list" && x.Element != nil:
		t.fields = []iceField{{x.ElementID, "element", yes(x.ElementRequired), x.Element, ""}}
	case x.Type == "map" && x.Key != nil && x.Value != nil:
		t.fields = []iceField{{x.KeyID, "key", true, x.Key, ""}, {x.ValueID, "value", yes(x.ValueRequired), x.Value, ""}}
	default:
		return tableErr("%q is no type of a table (format version 2)", x.Type)
	}
	return nil
}

type iceSchemaJSON struct {
	Type   string     `json:"type"`
	ID     int        `json:"schema-id"`
	Ident  []int      `json:"identifier-field-ids,omitempty"`
	Fields []iceField `json:"fields"`
}

func (s *iceSchema) MarshalJSON() ([]byte, error) {
	return json.Marshal(iceSchemaJSON{"struct", s.id, s.ident, append([]iceField{}, s.fields...)})
}

func (s *iceSchema) UnmarshalJSON(b []byte) error {
	var x iceSchemaJSON
	if err := json.Unmarshal(b, &x); err != nil {
		return err
	}
	if x.Type != "struct" {
		return tableErr("a schema is a struct, not %q", x.Type)
	}
	*s = iceSchema{x.ID, x.Ident, x.Fields}
	return nil
}

// iceWalk calls fn for every field below, with its path of names; fn returns false to stay out of a nested one.
func iceWalk(fields []iceField, prefix string, fn func(path string, f *iceField, in *iceType) bool) {
	iceWalkIn(fields, prefix, nil, fn)
}

func iceWalkIn(fields []iceField, prefix string, in *iceType, fn func(path string, f *iceField, in *iceType) bool) {
	for i := range fields {
		f := &fields[i]
		if p := prefix + f.name; fn(p, f, in) && f.typ.nested() {
			iceWalkIn(f.typ.fields, p+".", f.typ, fn)
		}
	}
}

func (s *iceSchema) byID(id int) (path string, out *iceField) {
	iceWalk(s.fields, "", func(p string, f *iceField, _ *iceType) bool {
		if f.id == id {
			path, out = p, f
		}
		return out == nil
	})
	return path, out
}

func (s *iceSchema) byPath(path string) (out *iceField) {
	iceWalk(s.fields, "", func(p string, f *iceField, _ *iceType) bool {
		if p == path {
			out = f
		}
		return out == nil && strings.HasPrefix(path, p+".")
	})
	return out
}

func (s *iceSchema) clone() *iceSchema {
	c := *s
	c.ident, c.fields = slices.Clone(s.ident), iceCloneFields(s.fields)
	return &c
}

func iceCloneFields(l []iceField) []iceField {
	l = slices.Clone(l)
	for i := range l {
		t := *l[i].typ
		t.fields = iceCloneFields(t.fields)
		l[i].typ = &t
	}
	return l
}

func (t *iceType) equal(u *iceType) bool {
	return t.kind == u.kind && t.p == u.p && t.s == u.s && slices.EqualFunc(t.fields, u.fields, func(a, b iceField) bool {
		return a.id == b.id && a.name == b.name && a.required == b.required && a.doc == b.doc && a.typ.equal(b.typ)
	})
}

// widens reports whether values of from can be read as t: the promotions of the specification.
func (t *iceType) widens(from *iceType) bool {
	switch {
	case t.kind == from.kind && t.kind == "decimal":
		return t.s == from.s && t.p >= from.p
	case t.kind == from.kind:
		return !t.nested() && t.p == from.p
	}
	return t.kind == "long" && from.kind == "int" || t.kind == "double" && from.kind == "float"
}

// check validates a schema: names and numbers that are there once, and types this format has.
func (s *iceSchema) check() (last int, err error) {
	ids := map[int]bool{}
	var walk func(l []iceField, depth int)
	walk = func(l []iceField, depth int) {
		names := map[string]bool{}
		for i := range l {
			f := &l[i]
			switch {
			case err != nil:
			case f.typ == nil || depth > 32:
				err = tableErr("column %q has no type, or too deep a one", f.name)
			case f.name == "" || !utf8.ValidString(f.name) || strings.ContainsAny(f.name, "\x00"):
				err = tableErr("%q is no name of a column", f.name)
			case names[f.name]:
				err = tableErr("two columns are called %q", f.name)
			case f.id <= 0 || f.id >= 1<<30 || ids[f.id]:
				err = tableErr("column %q has the number %d, which another one has or none can have", f.name, f.id)
			default:
				ids[f.id], names[f.name] = true, true
				last = max(last, f.id)
				walk(f.typ.fields, depth+1)
			}
		}
	}
	if walk(s.fields, 0); err == nil && len(s.fields) == 0 {
		err = tableErr("a table needs a column")
	}
	for _, id := range s.ident {
		if err == nil && !ids[id] {
			err = tableErr("identifier field %d is no column", id)
		}
	}
	return last, err
}

// ---- values -----------------------------------------------------------------------
//
// A value is the bytes the specification gives a single one of its type ("binary single-value serialization"): what bounds are
// written as. nil is null. An int that became a long may still have four bytes.

func iceInt(b []byte) int64 {
	if len(b) == 4 {
		return int64(int32(binary.LittleEndian.Uint32(b)))
	}
	if len(b) == 8 {
		return int64(binary.LittleEndian.Uint64(b))
	}
	return 0
}

func iceFloat(b []byte) float64 {
	if len(b) == 4 {
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(b)))
	}
	if len(b) == 8 {
		return math.Float64frombits(binary.LittleEndian.Uint64(b))
	}
	return 0
}

func (t *iceType) putInt(v int64) []byte {
	if t.kind == "int" || t.kind == "date" {
		return binary.LittleEndian.AppendUint32(nil, uint32(int32(v)))
	}
	return binary.LittleEndian.AppendUint64(nil, uint64(v))
}

func iceBig(b []byte) *big.Int { // two's complement, big endian
	v := new(big.Int).SetBytes(b)
	if len(b) > 0 && b[0]&0x80 != 0 {
		v.Sub(v, new(big.Int).Lsh(big.NewInt(1), uint(8*len(b))))
	}
	return v
}

func iceUnbig(v *big.Int) []byte { // in the fewest bytes
	n := v.BitLen()/8 + 1
	if v.Sign() < 0 {
		if m := new(big.Int).Add(v, big.NewInt(1)); m.BitLen()/8+1 < n {
			n = m.BitLen()/8 + 1
		}
		v = new(big.Int).Add(v, new(big.Int).Lsh(big.NewInt(1), uint(8*n)))
	}
	return v.FillBytes(make([]byte, n))
}

func (t *iceType) integral() bool {
	switch t.kind {
	case "int", "long", "date", "time", "timestamp", "timestamptz":
		return true
	}
	return false
}

func (t *iceType) floating() bool { return t.kind == "float" || t.kind == "double" }

// sized reports whether b can be a value of t.
func (t *iceType) sized(b []byte) bool {
	switch t.kind {
	case "boolean":
		return len(b) == 1
	case "int", "date", "float":
		return len(b) == 4
	case "long", "time", "timestamp", "timestamptz", "double":
		return len(b) == 8 || len(b) == 4 && (t.kind == "long" || t.kind == "double")
	case "decimal":
		return len(b) > 0 && len(b) <= 17
	case "uuid":
		return len(b) == 16
	case "fixed":
		return len(b) == t.p
	}
	return true
}

func (t *iceType) compare(a, b []byte) int {
	switch {
	case t.integral():
		return cmp.Compare(iceInt(a), iceInt(b))
	case t.floating():
		return cmp.Compare(iceFloat(a), iceFloat(b))
	case t.kind == "decimal":
		return iceBig(a).Cmp(iceBig(b))
	}
	return bytes.Compare(a, b)
}

func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

const iceDay = int64(86400e6)

// parse reads a value as people write it: format's inverse.
func (t *iceType) parse(x string) ([]byte, error) {
	bad := func() ([]byte, error) { return nil, tableErr("%q is no %s", x, t) }
	micros := func(layouts ...string) ([]byte, error) {
		for _, l := range layouts {
			if v, err := time.Parse(l, x); err == nil && v.Nanosecond()%1000 == 0 {
				return t.putInt(v.UnixMicro()), nil
			}
		}
		return bad()
	}
	switch t.kind {
	case "boolean":
		if x == "true" || x == "false" {
			return []byte{byte(len("false") - len(x))}, nil
		}
	case "int", "long":
		if v, err := strconv.ParseInt(x, 10, map[bool]int{true: 32, false: 64}[t.kind == "int"]); err == nil {
			return t.putInt(v), nil
		}
	case "float":
		if v, err := strconv.ParseFloat(x, 32); err == nil && v == v {
			return binary.LittleEndian.AppendUint32(nil, math.Float32bits(float32(v))), nil
		}
	case "double":
		if v, err := strconv.ParseFloat(x, 64); err == nil && v == v {
			return binary.LittleEndian.AppendUint64(nil, math.Float64bits(v)), nil
		}
	case "decimal":
		r, ok := new(big.Rat).SetString(x)
		if ok && len(x) < 100 && !strings.ContainsAny(x, "eEpP/_") {
			r.Mul(r, new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(t.s)), nil)))
			if r.IsInt() && len(new(big.Int).Abs(r.Num()).String()) <= t.p {
				return iceUnbig(r.Num()), nil
			}
		}
	case "date":
		if v, err := time.Parse(time.DateOnly, x); err == nil {
			return t.putInt(v.Unix() / 86400), nil
		}
	case "time":
		if v, err := time.Parse("15:04:05.999999999", x); err == nil && v.Nanosecond()%1000 == 0 {
			return t.putInt(int64(v.Sub(v.Truncate(24*time.Hour)) / time.Microsecond)), nil
		}
	case "timestamp":
		return micros("2006-01-02T15:04:05.999999999", "2006-01-02 15:04:05.999999999", time.DateOnly)
	case "timestamptz":
		return micros(time.RFC3339Nano, "2006-01-02 15:04:05.999999999Z07:00")
	case "string":
		return append([]byte{}, x...), nil
	case "uuid":
		if b, err := hex.DecodeString(strings.ReplaceAll(x, "-", "")); err == nil && len(b) == 16 && len(x) == 36 {
			return b, nil
		}
	case "fixed", "binary":
		if b, err := hex.DecodeString(x); err == nil && (t.kind == "binary" || len(b) == t.p) {
			return b, nil
		}
	}
	return bad()
}

func (t *iceType) format(b []byte) string {
	if !t.sized(b) {
		return "?" + hex.EncodeToString(b)
	}
	switch t.kind {
	case "boolean":
		return strconv.FormatBool(b[0] != 0)
	case "int", "long":
		return strconv.FormatInt(iceInt(b), 10)
	case "float":
		return strconv.FormatFloat(iceFloat(b), 'g', -1, len(b)*8)
	case "double":
		return strconv.FormatFloat(iceFloat(b), 'g', -1, 64)
	case "decimal":
		return new(big.Rat).SetFrac(iceBig(b), new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(t.s)), nil)).FloatString(t.s)
	case "date":
		return time.Unix(iceInt(b)*86400, 0).UTC().Format(time.DateOnly)
	case "time":
		return time.UnixMicro(iceInt(b)).UTC().Format("15:04:05.999999")
	case "timestamp":
		return time.UnixMicro(iceInt(b)).UTC().Format("2006-01-02T15:04:05.999999")
	case "timestamptz":
		return time.UnixMicro(iceInt(b)).UTC().Format("2006-01-02T15:04:05.999999Z")
	case "string":
		return string(b)
	case "uuid":
		h := hex.EncodeToString(b)
		return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
	}
	return hex.EncodeToString(b)
}

// iceShort cuts a bound of text or bytes to 16 characters, as writers of the format do; nil if there is no greater one.
func (t *iceType) short(b []byte, upper bool) []byte {
	const most = 16
	if t.kind == "string" {
		at := 0
		for range most {
			if at >= len(b) {
				return b
			}
			_, n := utf8.DecodeRune(b[at:])
			at += n
		}
		if at >= len(b) || !upper {
			return b[:at]
		}
		for r := []rune(string(b[:at])); len(r) > 0; r = r[:len(r)-1] {
			x := r[len(r)-1] + 1
			if x == 0xd800 {
				x = 0xe000
			}
			if x <= utf8.MaxRune {
				return []byte(string(append(r[:len(r)-1], x)))
			}
		}
		return nil
	}
	if t.kind == "binary" && len(b) > most {
		if b = slices.Clone(b[:most]); !upper {
			return b
		}
		for ; len(b) > 0; b = b[:len(b)-1] {
			if b[len(b)-1]++; b[len(b)-1] != 0 {
				return b
			}
		}
		return nil
	}
	return b
}

// ---- partitions ---------------------------------------------------------------------

// icePart is a field of a partition specification.
type icePart struct {
	Source    int    `json:"source-id"`
	ID        int    `json:"field-id"`
	Name      string `json:"name"`
	Transform string `json:"transform"`
}

type iceSpec struct {
	ID     int       `json:"spec-id"`
	Fields []icePart `json:"fields"`
}

var iceDate, iceIntType = &iceType{kind: "date"}, &iceType{kind: "int"}

// iceTransform splits "bucket[16]" into its name and number.
func iceTransform(x string) (name string, n int64, err error) {
	name, arg, has := strings.Cut(x, "[")
	switch name {
	case "identity", "year", "month", "day", "hour", "void":
		if !has {
			return name, 0, nil
		}
	case "bucket", "truncate":
		if n, err = strconv.ParseInt(strings.TrimSuffix(arg, "]"), 10, 32); err == nil && n > 0 && strings.HasSuffix(arg, "]") {
			return name, n, nil
		}
	}
	return "", 0, tableErr("%q is no transform of a partition: identity, bucket[N], truncate[W], year, month, day, hour, void", x)
}

// result is the type of a partition value made from t, or an error if the transform does not take t.
func (p *icePart) result(t *iceType) (*iceType, error) {
	name, _, err := iceTransform(p.Transform)
	if err != nil {
		return nil, err
	}
	ok := !t.nested()
	switch name {
	case "bucket":
		ok = ok && t.kind != "boolean" && !t.floating()
	case "truncate":
		ok = slices.Contains([]string{"int", "long", "decimal", "string", "binary"}, t.kind)
	case "year", "month", "day":
		ok = slices.Contains([]string{"date", "timestamp", "timestamptz"}, t.kind)
	case "hour":
		ok = t.kind == "timestamp" || t.kind == "timestamptz"
	}
	if !ok {
		return nil, tableErr("partition %s: %s does not take a %s", p.Name, p.Transform, t)
	}
	switch name {
	case "identity", "truncate", "void":
		return t, nil
	case "day":
		return iceDate, nil
	}
	return iceIntType, nil
}

// monotone reports whether a greater value never has a smaller partition.
func (p *icePart) monotone() bool {
	return p.Transform != "void" && !strings.HasPrefix(p.Transform, "bucket")
}

func (p *icePart) apply(t *iceType, b []byte) []byte {
	name, n, _ := iceTransform(p.Transform)
	if b == nil || name == "void" {
		return nil
	}
	switch name {
	case "bucket":
		return iceIntType.putInt(int64(iceHash(t, b)&math.MaxInt32) % n)
	case "truncate":
		switch t.kind {
		case "int", "long":
			v := iceInt(b)
			return t.putInt(v - ((v%n)+n)%n)
		case "decimal":
			v, w := iceBig(b), big.NewInt(n)
			return iceUnbig(new(big.Int).Sub(v, new(big.Int).Mod(v, w)))
		case "string":
			at := 0
			for ; n > 0 && at < len(b); n-- {
				_, k := utf8.DecodeRune(b[at:])
				at += k
			}
			return b[:at]
		}
		return b[:min(int64(len(b)), n)]
	case "year", "month", "day", "hour":
		us := iceInt(b)
		if t.kind == "date" {
			us *= iceDay
		}
		day := floorDiv(us, iceDay)
		y, m, _ := time.Unix(day*86400, 0).UTC().Date()
		switch name {
		case "year":
			return iceIntType.putInt(int64(y - 1970))
		case "month":
			return iceIntType.putInt(int64((y-1970)*12 + int(m) - 1))
		case "day":
			return iceDate.putInt(day)
		}
		return iceIntType.putInt(floorDiv(us, 3600e6))
	}
	return b
}

// text writes a partition value for people and for names of directories; read is its inverse.
func (p *icePart) text(t *iceType, b []byte) string {
	if b == nil {
		return "null"
	}
	switch v := iceInt(b); p.Transform {
	case "year":
		return strconv.FormatInt(v+1970, 10)
	case "month":
		return fmt.Sprintf("%04d-%02d", 1970+floorDiv(v, 12), v-12*floorDiv(v, 12)+1)
	case "hour":
		return time.Unix(v*3600, 0).UTC().Format("2006-01-02-15")
	}
	return t.format(b)
}

func (p *icePart) read(t *iceType, x string) ([]byte, error) {
	layout := map[string]string{"year": "2006", "month": "2006-01", "hour": "2006-01-02-15"}[p.Transform]
	if layout == "" {
		return t.parse(x)
	}
	v, err := time.Parse(layout, x)
	if err != nil {
		return nil, tableErr("%q is no partition %s (%s)", x, p.Name, layout)
	}
	return p.apply(&iceType{kind: "timestamp"}, binary.LittleEndian.AppendUint64(nil, uint64(v.UnixMicro()))), nil
}

// iceHash is the 32-bit Murmur3 (x86, seed 0) of a value as the specification hashes it.
func iceHash(t *iceType, b []byte) uint32 {
	if t.integral() {
		b = binary.LittleEndian.AppendUint64(nil, uint64(iceInt(b)))
	}
	h, n := uint32(0), len(b)
	mix := func(k uint32) uint32 { return bits.RotateLeft32(k*0xcc9e2d51, 15) * 0x1b873593 }
	for ; len(b) >= 4; b = b[4:] {
		h = bits.RotateLeft32(h^mix(binary.LittleEndian.Uint32(b)), 13)*5 + 0xe6546b64
	}
	if len(b) > 0 {
		var last [4]byte
		copy(last[:], b)
		h ^= mix(binary.LittleEndian.Uint32(last[:]))
	}
	h ^= uint32(n)
	h = (h ^ h>>16) * 0x85ebca6b
	h = (h ^ h>>13) * 0xc2b2ae35
	return h ^ h>>16
}

// ---- Avro ---------------------------------------------------------------------------

var errTableFile = errors.New("table: damaged metadata file")

// avType is a type of a file's own schema. Fields are found by the numbers the specification gives them.
type avType struct {
	kind   string
	fields []avField // record
	of     []*avType // union: its branches; array, map: the item
	size   int       // fixed
	date   bool      // an int that is a date
}

type avField struct {
	name string
	id   int // -1: none
	typ  *avType
}

func avParse(v any, names map[string]*avType, depth int) (*avType, error) {
	bad := fmt.Errorf("%w: Avro schema", errTableFile)
	if depth > 40 {
		return nil, bad
	}
	switch x := v.(type) {
	case string:
		if slices.Contains([]string{"null", "boolean", "int", "long", "float", "double", "bytes", "string"}, x) {
			return &avType{kind: x}, nil
		}
		if t := names[x]; t != nil {
			return t, nil
		}
	case []any:
		t := &avType{kind: "union"}
		for _, b := range x {
			u, err := avParse(b, names, depth+1)
			if err != nil {
				return nil, err
			}
			t.of = append(t.of, u)
		}
		return t, nil
	case map[string]any:
		kind, ok := x["type"].(string)
		if !ok {
			return avParse(x["type"], names, depth+1)
		}
		t := &avType{kind: kind}
		if name, ok := x["name"].(string); ok && (kind == "record" || kind == "fixed" || kind == "enum") {
			names[name] = t
		}
		switch kind {
		case "record":
			l, _ := x["fields"].([]any)
			for _, f := range l {
				m, _ := f.(map[string]any)
				name, _ := m["name"].(string)
				id, ok := m["field-id"].(float64)
				if !ok {
					id = -1
				}
				u, err := avParse(m["type"], names, depth+1)
				if err != nil {
					return nil, err
				}
				t.fields = append(t.fields, avField{name, int(id), u})
			}
			return t, nil
		case "array", "map":
			u, err := avParse(x[map[string]string{"array": "items", "map": "values"}[kind]], names, depth+1)
			t.of = []*avType{u}
			return t, err
		case "fixed":
			n, _ := x["size"].(float64)
			if t.size = int(n); t.size <= 0 || t.size > 1<<20 {
				return nil, bad
			}
			return t, nil
		case "enum":
			return t, nil
		}
		u, err := avParse(kind, names, depth+1)
		if logical, _ := x["logicalType"].(string); err == nil && logical == "date" {
			u.date = true
		}
		return u, err
	}
	return nil, bad
}

// avReader reads values; after a failure bad is set and nothing is left.
type avReader struct {
	b   []byte
	bad bool
}

func (r *avReader) fail() { r.bad, r.b = true, nil }

func (r *avReader) long() int64 {
	v, n := binary.Varint(r.b)
	if n <= 0 {
		r.fail()
		return 0
	}
	r.b = r.b[n:]
	return v
}

func (r *avReader) take(n int64) []byte {
	if n < 0 || n > int64(len(r.b)) {
		r.fail()
		return nil
	}
	x := r.b[:n:n]
	r.b = r.b[n:]
	return x
}

// pick resolves unions; nil: the value is null.
func (r *avReader) pick(t *avType) *avType {
	for t.kind == "union" {
		i := r.long()
		if i < 0 || i >= int64(len(t.of)) || r.bad {
			r.fail()
			return nil
		}
		t = t.of[i]
	}
	if t.kind == "null" {
		return nil
	}
	return t
}

func (r *avReader) items(fn func()) {
	for !r.bad {
		n := r.long()
		if n == 0 {
			return
		}
		if n < 0 {
			n = -n
			r.long()
		}
		if n < 0 || n > int64(len(r.b)) { // no item here is empty
			r.fail()
		}
		for ; n > 0 && !r.bad; n-- {
			fn()
		}
	}
}

func (r *avReader) skip(t *avType) {
	if t = r.pick(t); t == nil || r.bad {
		return
	}
	switch t.kind {
	case "boolean":
		r.take(1)
	case "int", "long", "enum":
		r.long()
	case "float":
		r.take(4)
	case "double":
		r.take(8)
	case "bytes", "string":
		r.take(r.long())
	case "fixed":
		r.take(int64(t.size))
	case "record":
		for i := range t.fields {
			r.skip(t.fields[i].typ)
		}
	case "array":
		r.items(func() { r.skip(t.of[0]) })
	case "map":
		r.items(func() { r.take(r.long()); r.skip(t.of[0]) })
	}
}

func (r *avReader) num(t *avType) (v int64, ok bool) {
	if t = r.pick(t); t == nil {
		return 0, false
	}
	switch t.kind {
	case "int", "long":
		return r.long(), true
	case "boolean":
		if b := r.take(1); b != nil {
			return int64(b[0]), true
		}
		return 0, false
	}
	r.fail()
	return 0, false
}

func (r *avReader) data(t *avType) []byte {
	if t = r.pick(t); t == nil {
		return nil
	}
	switch t.kind {
	case "bytes", "string":
		return r.take(r.long())
	case "fixed":
		return r.take(int64(t.size))
	}
	r.fail()
	return nil
}

// value reads a partition value into the bytes of a value of type of.
func (r *avReader) value(t *avType, of *iceType) []byte {
	if t = r.pick(t); t == nil {
		return nil
	}
	switch t.kind {
	case "int":
		return iceIntType.putInt(r.long())
	case "long":
		return (&iceType{kind: "long"}).putInt(r.long())
	case "boolean":
		return r.take(1)
	case "float":
		return r.take(4)
	case "double":
		return r.take(8)
	}
	b := r.data(t)
	if of.kind == "decimal" && b != nil {
		return iceUnbig(iceBig(b))
	}
	if b == nil {
		return []byte{}
	}
	return b
}

// avRecords reads an object container file of records and calls fn for each.
func avRecords(b []byte, fn func(r *avReader, t *avType) error) (meta map[string]string, err error) {
	bad := func() (map[string]string, error) { return nil, fmt.Errorf("%w: Avro container", errTableFile) }
	if len(b) < 4 || string(b[:4]) != "Obj\x01" {
		return bad()
	}
	r := &avReader{b: b[4:]}
	meta = map[string]string{}
	r.items(func() {
		k := string(r.take(r.long()))
		meta[k] = string(r.take(r.long()))
	})
	sync := r.take(16)
	var js any
	if r.bad || json.Unmarshal([]byte(meta["avro.schema"]), &js) != nil {
		return bad()
	}
	t, err := avParse(js, map[string]*avType{}, 0)
	if err != nil {
		return nil, err
	}
	codec := meta["avro.codec"]
	if t.kind != "record" || codec != "" && codec != "null" && codec != "deflate" {
		return nil, fmt.Errorf("%w: Avro codec %q", errTableFile, codec)
	}
	for len(r.b) > 0 {
		n, size := r.long(), r.long()
		block := r.take(size)
		if end := r.take(16); r.bad || n < 0 || !bytes.Equal(end, sync) {
			return bad()
		}
		if codec == "deflate" {
			if block, err = tableInflate(block); err != nil {
				return nil, err
			}
		}
		in := &avReader{b: block}
		for ; n > 0; n-- {
			if len(in.b) == 0 {
				return bad()
			}
			if err := fn(in, t); err != nil {
				return nil, err
			}
			if in.bad {
				return bad()
			}
		}
		if len(in.b) != 0 {
			return bad()
		}
	}
	return meta, nil
}

func avBytes[T string | []byte](b []byte, x T) []byte {
	return append(binary.AppendVarint(b, int64(len(x))), x...)
}

func avOpt(b []byte, there bool) []byte { return append(b, map[bool]byte{false: 0, true: 2}[there]) }

// avWriter makes a container of blocks of about most bytes, each compressed by itself. The marker between them follows from the schema, not
// from chance, so that long files that say nearly the same share chunks.
type avWriter struct {
	out, block []byte
	most       int
	n          int64
	sync       [16]byte
}

func newAvWriter(schema string, most int, meta [][2]string) *avWriter {
	w := &avWriter{out: []byte("Obj\x01"), most: most}
	h := sha256Sum16("zeros3 table " + schema)
	w.sync = h
	meta = append([][2]string{{"avro.schema", schema}, {"avro.codec", "deflate"}}, meta...)
	w.out = binary.AppendVarint(w.out, int64(len(meta)))
	for _, kv := range meta {
		w.out = avBytes(avBytes(w.out, kv[0]), kv[1])
	}
	w.out = append(append(w.out, 0), w.sync[:]...)
	return w
}

func (w *avWriter) end() {
	if w.n++; len(w.block) >= w.most {
		w.flush()
	}
}

func (w *avWriter) flush() {
	if w.n > 0 {
		z := tableDeflate(w.block)
		w.out = binary.AppendVarint(binary.AppendVarint(w.out, w.n), int64(len(z)))
		w.out = append(append(w.out, z...), w.sync[:]...)
	}
	w.n, w.block = 0, w.block[:0]
}

func (w *avWriter) done() []byte { w.flush(); return w.out }

// avName makes a name that Avro takes out of any other.
func avName(x string) string {
	var b strings.Builder
	for i, r := range x {
		switch {
		case r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || i > 0 && r >= '0' && r <= '9':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteString("_" + string(r))
		default:
			fmt.Fprintf(&b, "_x%X", r)
		}
	}
	return b.String()
}
