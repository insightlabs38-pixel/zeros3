package main

import (
	"cmp"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strings"
)

// ---- Parquet files ------------------------------------------------------------------

// pqColumn is a field of a Parquet file's schema as a table sees it.
type pqColumn struct {
	name     string
	id       int // the file's field number, -1: none
	required bool
	typ      *iceType // nil: of no type that a table has (why); of nested ones only the kind
	why      string
	kids     []*pqColumn
	leaf     int  // of a primitive: the place among the column chunks
	whole    bool // a decimal kept in an integer
}

// pqStats is what the row groups together say of a column chunk's column.
type pqStats struct {
	size, values int64
	nulls        int64 // -1: not known
	lo, hi       []byte
	none         bool // a row group without bounds
}

// pqInfo is what a table needs of a data file.
type pqInfo struct {
	size, rows int64
	columns    []*pqColumn
	leaves     []*pqColumn
	stats      []pqStats
	splits     []int64
}

func pqRead(size int64, read func(off, n int64) ([]byte, error)) (*pqInfo, error) {
	damaged := errors.New("parquet: damaged footer")
	if size < 12 {
		return nil, tableErr("it is no Parquet file")
	}
	const first = 64 << 10
	n := min(size, first)
	end, err := read(size-n, n)
	if err != nil {
		return nil, err
	}
	foot := int64(binary.LittleEndian.Uint32(end[n-8:]))
	if string(end[n-4:]) != "PAR1" || foot > size-12 {
		return nil, tableErr("it is no Parquet file, or one with an encrypted footer")
	}
	if foot > pqFooterMax {
		return nil, tableErr("a Parquet footer of %d bytes", foot)
	}
	raw := end
	if foot+8 > n {
		if raw, err = read(size-8-foot, foot); err != nil {
			return nil, err
		}
	} else {
		raw = end[n-8-foot : n-8]
	}
	r := &tcReader{b: raw}
	meta := r.fields(0)
	if r.err != nil {
		return nil, r.err
	}
	if meta.index(8) >= 0 {
		return nil, tableErr("the Parquet file is encrypted")
	}
	list := func(f *tcFields, id int16) []*tcFields {
		l, _ := tcGet[*tcList](f, id)
		s, ok := tcStructs(l)
		if !ok && l != nil {
			r.fail()
		}
		return s
	}
	p := &pqInfo{size: size}
	p.rows, _ = tcGet[int64](meta, 3)
	schema := list(meta, 2)
	if len(schema) == 0 || p.rows < 0 {
		return nil, damaged
	}
	at := 1
	top, _ := tcGet[int64](schema[0], 5)
	for range top {
		c := p.column(schema, &at, 0)
		if c == nil {
			return nil, damaged
		}
		if c.why != "" {
			c.typ = nil
		}
		p.columns = append(p.columns, c)
	}
	if at != len(schema) {
		return nil, damaged
	}
	p.stats = make([]pqStats, len(p.leaves))
	orders := list(meta, 7)
	rows := int64(0)
	for _, g := range list(meta, 4) {
		cols := list(g, 1)
		if len(cols) != len(p.leaves) {
			return nil, damaged
		}
		n, _ := tcGet[int64](g, 3)
		rows += n
		for i, cc := range cols {
			md, ok := tcGet[*tcFields](cc, 3)
			if cc.index(1) >= 0 || cc.index(8) >= 0 || cc.index(9) >= 0 || !ok {
				return nil, tableErr("a column chunk is encrypted or in another file")
			}
			off, ok := tcGet[int64](md, 9)
			if d, there := tcGet[int64](md, 11); there && d > 0 && d < off {
				off = d
			}
			if !ok || off < 4 || off >= size {
				return nil, damaged
			}
			if i == 0 {
				p.splits = append(p.splits, off)
			}
			s := &p.stats[i]
			v, _ := tcGet[int64](md, 5)
			z, _ := tcGet[int64](md, 7)
			s.values += v
			s.size += z
			st, _ := tcGet[*tcFields](md, 12)
			nulls := int64(-1)
			var lo, hi []byte
			if st != nil {
				if x, ok := tcGet[int64](st, 3); ok && x >= 0 && x <= v {
					nulls = x
				}
				if i < len(orders) || p.leaves[i].plainOrder() { // otherwise the order that min and max follow is not known
					lo, _ = tcGet[[]byte](st, 6)
					hi, _ = tcGet[[]byte](st, 5)
				}
			}
			if nulls < 0 || s.nulls < 0 {
				s.nulls = -1
			} else {
				s.nulls += nulls
			}
			if nulls == v {
				continue // all null, or empty: no bounds, and none needed
			}
			if t := p.leaves[i].typ; t != nil {
				lo, hi = p.leaves[i].bound(lo), p.leaves[i].bound(hi)
				switch {
				case lo == nil || hi == nil || t.compare(lo, hi) > 0:
					s.none = true
				case s.lo == nil:
					s.lo, s.hi = lo, hi
				default:
					if t.compare(lo, s.lo) < 0 {
						s.lo = lo
					}
					if t.compare(hi, s.hi) > 0 {
						s.hi = hi
					}
				}
			}
		}
	}
	if r.err != nil {
		return nil, r.err
	}
	if rows != p.rows {
		return nil, damaged
	}
	if !slices.IsSorted(p.splits) {
		p.splits = nil
	}
	for i := range p.stats {
		if s := &p.stats[i]; s.none {
			s.lo, s.hi = nil, nil
		}
	}
	return p, nil
}

func (p *pqInfo) column(schema []*tcFields, at *int, depth int) *pqColumn {
	if *at >= len(schema) || depth > 32 {
		return nil
	}
	f := schema[*at]
	*at++
	name, _ := tcGet[[]byte](f, 4)
	c := &pqColumn{name: string(name), id: -1, leaf: -1}
	if id, ok := tcGet[int64](f, 9); ok && id >= 0 && id < 1<<31 {
		c.id = int(id)
	}
	rep, _ := tcGet[int64](f, 3)
	c.required = rep == 0
	conv, hasConv := tcGet[int64](f, 6)
	logical := int16(0)
	var arg *tcFields
	if l, ok := tcGet[*tcFields](f, 10); ok && len(*l) == 1 {
		logical = (*l)[0].id
		arg, _ = (*l)[0].v.(*tcFields)
	}
	n, _ := tcGet[int64](f, 5)
	if f.index(1) >= 0 { // a primitive
		if n > 0 {
			return nil
		}
		c.leaf = len(p.leaves)
		p.leaves = append(p.leaves, c)
		c.typ, c.why = pqPrimitive(f, logical, arg, conv, hasConv)
		phys, _ := tcGet[int64](f, 1)
		c.whole = phys == 1 || phys == 2
	} else {
		for ; n > 0; n-- {
			k := p.column(schema, at, depth+1)
			if k == nil {
				return nil
			}
			c.kids = append(c.kids, k)
		}
		c.group(logical, conv, hasConv && (rep != 2 || conv != 2)) // what is repeated in a map has this mark, too
	}
	if rep == 2 && c.why == "" { // group looks at what is repeated by itself; anywhere else it is an old form of a list
		c.why = "a repeated field"
	}
	return c
}

// group finds what a group stands for. Of lists and maps the forms with three levels are known.
func (c *pqColumn) group(logical int16, conv int64, hasConv bool) {
	usable := func(k *pqColumn) bool { return k.typ != nil && k.why == "" }
	old := len(c.kids) == 1 && (c.kids[0].name == "array" || c.kids[0].name == c.name+"_tuple") // the repeated group is the element itself
	fail := func(why string) { c.typ, c.kids, c.why = nil, nil, why }
	switch {
	case logical == 3 || logical == 0 && hasConv && conv == 3:
		if len(c.kids) != 1 || c.kids[0].why != "a repeated field" || len(c.kids[0].kids) != 1 || !usable(c.kids[0].kids[0]) || old {
			fail("a list of another form than three levels, or of an unknown type")
			return
		}
		c.typ, c.kids = &iceType{kind: "list"}, c.kids[0].kids
	case logical == 2 || logical == 0 && hasConv && (conv == 1 || conv == 2):
		if len(c.kids) != 1 || c.kids[0].why != "a repeated field" || len(c.kids[0].kids) != 2 || !usable(c.kids[0].kids[0]) || !usable(c.kids[0].kids[1]) {
			fail("a map of another form than three levels, or of an unknown type")
			return
		}
		c.typ, c.kids = &iceType{kind: "map"}, c.kids[0].kids
	case logical != 0 || hasConv:
		fail(fmt.Sprintf("a group of the logical type %d", max(int64(logical), conv)))
	case !slices.ContainsFunc(c.kids, usable):
		fail("a group without a column of a known type")
	default:
		for _, k := range c.kids {
			if k.why != "" {
				k.typ = nil
			}
		}
		c.typ = &iceType{kind: "struct"}
	}
}

func pqPrimitive(f *tcFields, logical int16, arg *tcFields, conv int64, hasConv bool) (*iceType, string) {
	phys, _ := tcGet[int64](f, 1)
	width, _ := tcGet[int64](f, 2)
	is := func(kind string) (*iceType, string) { return &iceType{kind: kind}, "" }
	physical := []string{"BOOLEAN", "INT32", "INT64", "INT96", "FLOAT", "DOUBLE", "BYTE_ARRAY", "FIXED_LEN_BYTE_ARRAY"}
	if phys < 0 || phys >= int64(len(physical)) {
		return nil, "an unknown physical type"
	}
	no := func(what string) (*iceType, string) { return nil, what + " in " + physical[phys] }
	if logical == 0 && hasConv { // the older annotation, as the newer one
		utc := &tcFields{{1, tcTrue, true}}
		unit := func(n int16) { utc.set(2, tcStruct, &tcFields{{n, tcStruct, &tcFields{}}}) }
		whole := func(bits int64, signed bool) { arg = &tcFields{{1, 3, bits}, {2, tcTrue, signed}} }
		switch conv {
		case 0:
			logical = 1
		case 4:
			logical = 4
		case 5:
			logical = 5
			s, _ := tcGet[int64](f, 7)
			p, _ := tcGet[int64](f, 8)
			arg = &tcFields{{1, tcI32, s}, {2, tcI32, p}}
		case 6:
			logical = 6
		case 7, 8:
			logical, arg = 7, utc
			unit(int16(conv - 6))
		case 9, 10:
			logical, arg = 8, utc
			unit(int16(conv - 8))
		case 11, 12, 13, 14:
			logical = 10
			whole(8<<(conv-11), false)
		case 15, 16, 17, 18:
			logical = 10
			whole(8<<(conv-15), true)
		case 19:
			logical = 12
		case 20:
			logical = 13
		default:
			return no(fmt.Sprintf("the converted type %d", conv))
		}
	}
	unit := func() int16 {
		if u, _ := tcGet[*tcFields](arg, 2); u != nil && len(*u) == 1 {
			return (*u)[0].id
		}
		return 0
	}
	if arg == nil {
		arg = &tcFields{}
	}
	switch logical {
	case 0:
		switch phys {
		case 0:
			return is("boolean")
		case 1:
			return is("int")
		case 2:
			return is("long")
		case 4:
			return is("float")
		case 5:
			return is("double")
		case 6:
			return is("binary")
		case 7:
			if width > 0 && width <= 1<<20 {
				return &iceType{kind: "fixed", p: int(width)}, ""
			}
		}
		return nil, physical[phys]
	case 1:
		if phys == 6 {
			return is("string")
		}
	case 5:
		s, _ := tcGet[int64](arg, 1)
		p, _ := tcGet[int64](arg, 2)
		if p > 0 && p <= 38 && s >= 0 && s <= p && (phys == 1 || phys == 2 || phys == 6 || phys == 7) {
			return &iceType{kind: "decimal", p: int(p), s: int(s)}, ""
		}
		return no("a decimal")
	case 6:
		if phys == 1 {
			return is("date")
		}
	case 7:
		if phys == 2 && unit() == 2 {
			return is("time")
		}
		return no("a time that is not in microseconds")
	case 8:
		utc, _ := tcGet[bool](arg, 1)
		if u := unit(); phys == 2 && (u == 1 || u == 2) {
			t := &iceType{kind: map[bool]string{true: "timestamptz", false: "timestamp"}[utc]}
			if u == 1 {
				t.s = 1 // milliseconds; only here
			}
			return t, ""
		}
		return no("a time stamp in nanoseconds")
	case 10:
		w, _ := tcGet[int64](arg, 1)
		if signed, _ := tcGet[bool](arg, 2); !signed {
			return no("unsigned integers")
		}
		if phys == 1 && w <= 32 {
			return is("int")
		}
		if phys == 2 && w == 64 {
			return is("long")
		}
	case 14:
		if phys == 7 && width == 16 {
			return is("uuid")
		}
	}
	names := map[int16]string{4: "an enumeration", 11: "nothing but nulls", 12: "JSON", 13: "BSON", 15: "half precision", 16: "a variant", 17: "a geometry", 18: "a geography"}
	return no(cmp.Or(names[logical], fmt.Sprintf("the logical type %d", logical)))
}

func (c *pqColumn) plainOrder() bool {
	return c.typ != nil && (c.typ.integral() || c.typ.kind == "boolean")
}

// bound turns a minimum or maximum of the file into a value; nil: not usable. Decimals and milliseconds are written in another form there.
func (c *pqColumn) bound(b []byte) []byte {
	t := c.typ
	if b == nil {
		return nil
	}
	switch {
	case t.kind == "decimal":
		if c.whole {
			if len(b) != 4 && len(b) != 8 {
				return nil
			}
			return iceUnbig(big.NewInt(iceInt(b)))
		}
		if len(b) == 0 || len(b) > 32 {
			return nil
		}
		if b = iceUnbig(iceBig(b)); len(b) > 16 {
			return nil
		}
		return b
	case t.s == 1 && t.kind != "decimal":
		if v := iceInt(b); len(b) == 8 && v < math.MaxInt64/1000 && v > math.MinInt64/1000 {
			return binary.LittleEndian.AppendUint64(nil, uint64(v*1000))
		}
		return nil
	case !t.sized(b):
		return nil
	case t.floating():
		if v := iceFloat(b); v != v {
			return nil
		}
	}
	return slices.Clone(b)
}

// ---- schemas out of files, and what a file is to a schema --------------------------------

// ids reports how many columns of a table's types have a field number, and how many there are.
func (p *pqInfo) ids() (with, all int) {
	var walk func(l []*pqColumn)
	walk = func(l []*pqColumn) {
		for _, c := range l {
			if c.typ == nil {
				continue
			}
			if all++; c.id > 0 {
				with++
			}
			walk(c.kids)
		}
	}
	walk(p.columns)
	return with, all
}

// iceTypeOf makes the type of a file's column, each field numbered by next.
func (c *pqColumn) iceTypeOf(next func(*pqColumn) int) *iceType {
	t := *c.typ
	if t.kind != "decimal" {
		t.s = 0
	}
	t.fields = nil
	names := map[string][]string{"list": {"element"}, "map": {"key", "value"}}[t.kind]
	for i, k := range c.kids {
		if k.typ == nil {
			continue
		}
		f := iceField{name: k.name, required: k.required, id: next(k)}
		if names != nil {
			f.name = names[i]
		}
		f.typ = k.iceTypeOf(next)
		t.fields = append(t.fields, f)
	}
	return &t
}

// iceName is an entry of a name mapping: which names in files without field numbers mean a field.
type iceName struct {
	ID     *int      `json:"field-id,omitempty"`
	Names  []string  `json:"names"`
	Fields []iceName `json:"fields,omitempty"`
}

// iceNames brings a mapping up to date with a schema: what is there is known by its name, too. Older names stay.
func iceNames(old []iceName, fields []iceField) []iceName {
	out := slices.Clone(old)
	for i := range fields {
		f := &fields[i]
		j := slices.IndexFunc(out, func(n iceName) bool { return n.ID != nil && *n.ID == f.id })
		if j < 0 {
			j, out = len(out), append(out, iceName{ID: &f.id})
		}
		if !slices.Contains(out[j].Names, f.name) {
			out[j].Names = append(slices.Clone(out[j].Names), f.name)
		}
		if f.typ.nested() {
			out[j].Fields = iceNames(out[j].Fields, f.typ.fields)
		}
	}
	return out
}

func (m *tableMetadata) names() (out []iceName, err error) {
	if x := m.Properties[tableMapping]; x != "" {
		if err = json.Unmarshal([]byte(x), &out); err != nil {
			err = fmt.Errorf("%w: property %s: %v", errTableFile, tableMapping, err)
		}
	}
	return out, err
}

// tableMatch says which field each column of a file is.
type tableMatch struct {
	m        *tableMetadata
	schema   *iceSchema
	file     *pqInfo
	byID     bool
	field    map[*pqColumn]int      // leaves of the table's types: the field
	typ      map[*pqColumn]*iceType // ... its type now
	repeated map[*pqColumn]bool
	unknown  []string // columns that the table has no field for
	opaque   []string // of types that no table has
}

// tableUnknown is a column that a schema lacks, or one that it has narrower.
type tableUnknown struct {
	path  string
	in    int // the struct's field, 0: the table
	c     *pqColumn
	field int // the one to widen
}

// match finds each column's field. News are what merge may add.
func (m *tableMetadata) match(p *pqInfo, schema *iceSchema) (x *tableMatch, news []tableUnknown, err error) {
	with, all := p.ids()
	x = &tableMatch{m: m, schema: schema, file: p, byID: with > 0, field: map[*pqColumn]int{}, typ: map[*pqColumn]*iceType{}, repeated: map[*pqColumn]bool{}}
	if with > 0 && with < all {
		return nil, nil, tableErr("only %d of the file's %d columns have a field number", with, all)
	}
	names, err := m.names()
	if err != nil {
		return nil, nil, err
	}
	names = iceNames(names, schema.fields)
	seen := map[int]string{}
	var walk func(l []*pqColumn, fields []iceField, names []iceName, prefix string, in int, kind string, rep bool) error
	walk = func(l []*pqColumn, fields []iceField, names []iceName, prefix string, in int, kind string, rep bool) error {
		for i, c := range l {
			name := c.name
			if kind == "list" {
				name = "element"
			} else if kind == "map" {
				name = []string{"key", "value"}[i]
			}
			at := prefix + name
			if c.typ == nil {
				x.opaque = append(x.opaque, at+" ("+c.why+")")
				continue
			}
			id := 0
			var sub []iceName
			if x.byID {
				id = c.id
			} else if j := slices.IndexFunc(names, func(n iceName) bool { return n.ID != nil && slices.Contains(n.Names, name) }); j >= 0 {
				id, sub = *names[j].ID, names[j].Fields
			}
			if was, twice := seen[id]; id != 0 && twice {
				return tableErr("columns %s and %s of the file are the same field %d", was, at, id)
			}
			seen[id] = at
			j := slices.IndexFunc(fields, func(f iceField) bool { return f.id == id })
			if j < 0 {
				if old := m.column(id); id != 0 && old != nil { // it was dropped, or is elsewhere now
					if cur, _ := schema.byID(id); cur != "" {
						return tableErr("column %s of the file has the number of %s", at, cur)
					}
					if x.byID && !m.called(id, name) {
						return tableErr("column %s of the file has the number %d, which was another column's", at, id)
					}
					continue
				}
				x.unknown = append(x.unknown, at)
				news = append(news, tableUnknown{at, in, c, 0})
				continue
			}
			f := &fields[j]
			if x.byID && kind == "" && !m.called(id, name) {
				return tableErr("column %s of the file has the number %d, which the table calls %s: the file is another table's", at, id, f.name)
			}
			t := c.iceTypeOf(func(*pqColumn) int { return 0 })
			if f.typ.kind != t.kind && (f.typ.nested() || t.nested()) {
				return tableErr("column %s is a %s in the file and a %s in the table", at, t.kind, f.typ.kind)
			}
			if t.nested() {
				if err := walk(c.kids, f.typ.fields, sub, at+".", f.id, strings.TrimPrefix(t.kind, "struct"), rep || t.kind != "struct"); err != nil {
					return err
				}
				continue
			}
			if !f.typ.widens(t) {
				if t.widens(f.typ) {
					news = append(news, tableUnknown{at, in, c, f.id})
					x.field[c], x.typ[c], x.repeated[c] = f.id, t, rep
					continue
				}
				return tableErr("column %s is a %s in the file and a %s in the table", at, t, f.typ)
			}
			if s := p.stats[c.leaf]; f.required && !rep && !c.required && s.nulls != 0 {
				return tableErr("column %s must not be null, and the file does not say that it never is", at)
			}
			x.field[c], x.typ[c], x.repeated[c] = f.id, f.typ, rep
		}
		return nil
	}
	if err := walk(p.columns, schema.fields, names, "", 0, "", false); err != nil {
		return nil, nil, err
	}
	for i := range schema.fields { // a required column that the file lacks
		if f := &schema.fields[i]; f.required {
			if _, there := seen[f.id]; !there {
				return nil, nil, tableErr("the file lacks the column %s, which must not be null", f.name)
			}
		}
	}
	return x, news, nil
}

// called reports whether a schema of the table ever gave the field this name.
func (m *tableMetadata) called(id int, name string) bool {
	return slices.ContainsFunc(m.Schemas, func(s *iceSchema) bool { _, f := s.byID(id); return f != nil && f.name == name })
}

// fill writes the statistics of the file into its entry, and returns the exact ones by field.
func (x *tableMatch) fill(f *tableFile) map[int]pqStats {
	exact := map[int]pqStats{}
	f.rows, f.size, f.splits, f.sort = x.file.rows, x.file.size, x.file.splits, -1
	kept := 0
	for i, c := range x.file.leaves {
		id, ok := x.field[c]
		if !ok {
			continue
		}
		s, t := x.file.stats[i], x.typ[c]
		if s.lo != nil && t.kind == "long" && len(s.lo) == 4 {
			s.lo, s.hi = t.putInt(iceInt(s.lo)), t.putInt(iceInt(s.hi))
		} else if s.lo != nil && t.kind == "double" && len(s.lo) == 4 {
			wide := func(b []byte) []byte { return binary.LittleEndian.AppendUint64(nil, math.Float64bits(iceFloat(b))) }
			s.lo, s.hi = wide(s.lo), wide(s.hi)
		}
		if s.lo != nil && t.floating() { // a writer may leave out the sign of zero
			if iceFloat(s.lo) == 0 {
				s.lo = make([]byte, len(s.lo))
				s.lo[len(s.lo)-1] = 0x80
			}
			if iceFloat(s.hi) == 0 {
				s.hi = make([]byte, len(s.hi))
			}
		}
		if !x.repeated[c] {
			exact[id] = s
		}
		if kept++; kept > tableMaxStats {
			continue
		}
		f.sizes = append(f.sizes, iceCount{id, s.size})
		f.counts = append(f.counts, iceCount{id, s.values})
		if x.repeated[c] {
			continue
		}
		if s.nulls >= 0 {
			f.nulls = append(f.nulls, iceCount{id, s.nulls})
		}
		if s.lo != nil {
			if b := t.short(s.lo, false); b != nil {
				f.lower = append(f.lower, iceBound{id, b})
			}
			if b := t.short(s.hi, true); b != nil {
				f.upper = append(f.upper, iceBound{id, b})
			}
		}
	}
	byID := func(a, b iceCount) int { return cmp.Compare(a.id, b.id) }
	slices.SortFunc(f.sizes, byID)
	slices.SortFunc(f.counts, byID)
	slices.SortFunc(f.nulls, byID)
	slices.SortFunc(f.lower, func(a, b iceBound) int { return cmp.Compare(a.id, b.id) })
	slices.SortFunc(f.upper, func(a, b iceBound) int { return cmp.Compare(a.id, b.id) })
	return exact
}
