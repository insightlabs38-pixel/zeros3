package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"sort"
)

type ipcFB3212 struct{ b []byte }

func (p ipcFB3212) table(at int) (v, n, size int, e error) {
	if at < 0 || at > len(p.b)-4 {
		return 0, 0, 0, fmt.Errorf("IPC table extent")
	}
	v64 := int64(at) - int64(int32(binary.LittleEndian.Uint32(p.b[at:])))
	if v64 < 0 || v64 > int64(len(p.b)-4) {
		return 0, 0, 0, fmt.Errorf("IPC vtable extent")
	}
	v = int(v64)
	n, size = int(binary.LittleEndian.Uint16(p.b[v:])), int(binary.LittleEndian.Uint16(p.b[v+2:]))
	if n < 4 || n%2 != 0 || n > len(p.b)-v || size < 4 || size > len(p.b)-at {
		return 0, 0, 0, fmt.Errorf("IPC table bounds")
	}
	return
}
func (p ipcFB3212) field(at, id, width int) (int, bool, error) {
	v, n, size, e := p.table(at)
	if e != nil {
		return 0, false, e
	}
	if 4+2*id+2 > n {
		return 0, false, nil
	}
	off := int(binary.LittleEndian.Uint16(p.b[v+4+2*id:]))
	if off == 0 {
		return 0, false, nil
	}
	if off < 4 || width > size-off {
		return 0, false, fmt.Errorf("IPC field extent")
	}
	return at + off, true, nil
}
func (p ipcFB3212) ptr(at int) (int, error) {
	if at < 0 || at > len(p.b)-4 {
		return 0, fmt.Errorf("IPC pointer extent")
	}
	off := uint64(binary.LittleEndian.Uint32(p.b[at:]))
	if off == 0 || off > uint64(len(p.b)-at-4) {
		return 0, fmt.Errorf("IPC pointer bounds")
	}
	return at + int(off), nil
}
func (p ipcFB3212) scalar64(at, id int) (int64, error) {
	f, ok, e := p.field(at, id, 8)
	if e != nil || !ok {
		return 0, e
	}
	return int64(binary.LittleEndian.Uint64(p.b[f:])), nil
}
func (p ipcFB3212) scalar8(at, id int) (byte, error) {
	f, ok, e := p.field(at, id, 1)
	if e != nil || !ok {
		return 0, e
	}
	return p.b[f], nil
}
func (p ipcFB3212) sub(at, id int) (int, bool, error) {
	f, ok, e := p.field(at, id, 4)
	if e != nil || !ok {
		return 0, ok, e
	}
	x, e := p.ptr(f)
	return x, true, e
}
func (p ipcFB3212) vector(at, id int) (int, int, error) {
	v, ok, e := p.sub(at, id)
	if e != nil || !ok {
		return 0, 0, e
	}
	n := uint64(binary.LittleEndian.Uint32(p.b[v:]))
	if n > uint64((len(p.b)-v-4)/4) {
		return 0, 0, fmt.Errorf("IPC field vector extent")
	}
	return v + 4, int(n), nil
}

type ipcFrame3212 struct {
	start, stop, end int64
	kind             byte
	header           int
	fb               ipcFB3212
	wire             []byte
	eos              bool
}
type ipcLimits3212 struct {
	meta, bytes, rows, dict int64
	messages, fields        int
}
type ipcPlan3212 struct {
	schemaEnd, bodyEnd, rows, meta int64
	messages, dicts, deltas        int
	schema                         []byte
}

func ipcFrameAt3212(r io.ReaderAt, size, at int64, left *int64) (ipcFrame3212, error) {
	fail := func(e error) (ipcFrame3212, error) { return ipcFrame3212{}, e }
	read := func(off int64, n int) ([]byte, error) {
		if n < 0 || off < 0 || off > size || int64(n) > size-off || int64(n) > *left {
			return nil, fmt.Errorf("IPC source metadata extent/budget")
		}
		*left -= int64(n)
		b := make([]byte, n)
		if e := repPQreadFull(r, b, off); e != nil {
			return nil, e
		}
		return b, nil
	}
	prefix, e := read(at, 4)
	if e != nil {
		return fail(e)
	}
	n := binary.LittleEndian.Uint32(prefix)
	p := at + 4
	if n == 0xffffffff {
		b, e := read(p, 4)
		if e != nil {
			return fail(e)
		}
		prefix = append(prefix, b...)
		n = binary.LittleEndian.Uint32(b)
		p += 4
	}
	if n == 0 {
		return ipcFrame3212{start: at, stop: p, end: p, eos: true, wire: prefix}, nil
	}
	if n < 4 || uint64(n) > uint64(math.MaxInt) {
		return fail(fmt.Errorf("IPC metadata length"))
	}
	b, e := read(p, int(n))
	if e != nil {
		return fail(e)
	}
	p += int64(n)
	fb := ipcFB3212{b}
	root, e := fb.ptr(0)
	if e != nil {
		return fail(e)
	}
	kind, e := fb.scalar8(root, 1)
	if e != nil || kind < 1 || kind > 3 {
		return fail(fmt.Errorf("IPC message type"))
	}
	h, ok, e := fb.sub(root, 2)
	if e != nil || !ok {
		return fail(fmt.Errorf("IPC header"))
	}
	if _, _, _, e = fb.table(h); e != nil {
		return fail(e)
	}
	body, e := fb.scalar64(root, 3)
	if e != nil || body < 0 || body > size-p || (p+body-at)%8 != 0 {
		return fail(fmt.Errorf("IPC body/alignment"))
	}
	return ipcFrame3212{start: at, stop: p, end: p + body, kind: kind, header: h, fb: fb, wire: append(prefix, b...)}, nil
}
func ipcSchemaIDs3212(f ipcFrame3212, maxFields int) (map[int64]bool, error) {
	if f.kind != 1 || f.end != f.stop {
		return nil, fmt.Errorf("IPC schema envelope")
	}
	ids := map[int64]bool{}
	seen := map[int]bool{}
	type q struct{ table, id int }
	stack := []q{{f.header, 1}}
	for len(stack) > 0 {
		z := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		v, n, e := f.fb.vector(z.table, z.id)
		if e != nil {
			return nil, e
		}
		if n > maxFields-len(seen) {
			return nil, fmt.Errorf("IPC field budget")
		}
		for i := 0; i < n; i++ {
			f0, e := f.fb.ptr(v + 4*i)
			if e != nil {
				return nil, e
			}
			if seen[f0] {
				continue
			}
			seen[f0] = true
			d, ok, e := f.fb.sub(f0, 4)
			if e != nil {
				return nil, e
			}
			if ok {
				id, e := f.fb.scalar64(d, 0)
				if e != nil {
					return nil, e
				}
				ids[id] = true
			}
			stack = append(stack, q{f0, 5})
		}
	}
	return ids, nil
}

// RecordBatch nodes and buffer descriptor vectors contain fixed-width
// structs, unlike the schema field offset vector.
func ipcStructs3212(f ipcFB3212, table, field, width int) (int, int, error) {
	at, ok, e := f.sub(table, field)
	if e != nil || !ok {
		return 0, 0, e
	}
	if at < 0 || at > len(f.b)-4 {
		return 0, 0, fmt.Errorf("IPC struct vector")
	}
	n := uint64(binary.LittleEndian.Uint32(f.b[at:]))
	at += 4
	if n > uint64((len(f.b)-at)/width) {
		return 0, 0, fmt.Errorf("IPC struct vector extent")
	}
	return at, int(n), nil
}
func ipcRecord3212(f ipcFrame3212, h int) (int64, error) {
	rows, e := f.fb.scalar64(h, 0)
	if e != nil || rows < 0 {
		return 0, fmt.Errorf("IPC record rows")
	}
	at, n, e := ipcStructs3212(f.fb, h, 1, 16)
	if e != nil {
		return 0, e
	}
	for i := 0; i < n; i++ {
		a := f.fb.b[at+i*16:]
		z := int64(binary.LittleEndian.Uint64(a))
		nulls := int64(binary.LittleEndian.Uint64(a[8:]))
		if z < 0 || nulls < 0 || nulls > z {
			return 0, fmt.Errorf("IPC node counts")
		}
	}
	at, n, e = ipcStructs3212(f.fb, h, 2, 16)
	if e != nil {
		return 0, e
	}
	body := f.end - f.stop
	for i := 0; i < n; i++ {
		a := f.fb.b[at+i*16:]
		off := int64(binary.LittleEndian.Uint64(a))
		size := int64(binary.LittleEndian.Uint64(a[8:]))
		if off < 0 || off > body || size < 0 || size > body-off {
			return 0, fmt.Errorf("IPC buffer extent")
		}
	}
	return rows, nil
}
func ipcPlanSource3212(r io.ReaderAt, size int64, l ipcLimits3212) (ipcPlan3212, error) {
	var out ipcPlan3212
	fail := func(e error) (ipcPlan3212, error) { return ipcPlan3212{}, e }
	if size <= 0 || size > l.bytes || l.meta <= 0 || l.messages <= 0 || l.fields <= 0 || l.rows < 0 || l.dict < 0 {
		return fail(fmt.Errorf("IPC source budget"))
	}
	left := l.meta
	f, e := ipcFrameAt3212(r, size, 0, &left)
	if e != nil {
		return fail(e)
	}
	ids, e := ipcSchemaIDs3212(f, l.fields)
	if e != nil {
		return fail(e)
	}
	out.schemaEnd = f.end
	out.schema = f.wire
	out.messages = 1
	at := f.end
	state := map[int64]int64{}
	for at < size {
		g, e := ipcFrameAt3212(r, size, at, &left)
		if e != nil {
			return fail(e)
		}
		if g.eos {
			if g.end != size {
				return fail(fmt.Errorf("IPC trailing bytes"))
			}
			out.bodyEnd = at
			at = g.end
			break
		}
		if out.messages >= l.messages {
			return fail(fmt.Errorf("IPC message budget"))
		}
		out.messages++
		switch g.kind {
		case 2:
			id, e := g.fb.scalar64(g.header, 0)
			if e != nil || !ids[id] {
				return fail(fmt.Errorf("IPC unknown dictionary ID"))
			}
			d, e := g.fb.scalar8(g.header, 2)
			if e != nil || d > 1 {
				return fail(fmt.Errorf("IPC dictionary delta"))
			}
			h, ok, e := g.fb.sub(g.header, 1)
			if e != nil || !ok {
				return fail(fmt.Errorf("IPC dictionary body"))
			}
			n, e := ipcRecord3212(g, h)
			if e != nil {
				return fail(e)
			}
			if d == 1 {
				old, ok := state[id]
				if !ok || n > l.dict-old {
					return fail(fmt.Errorf("IPC delta without source base/budget"))
				}
				n += old
				out.deltas++
			}
			if n > l.dict {
				return fail(fmt.Errorf("IPC dictionary count budget"))
			}
			state[id] = n
			out.dicts++
		case 3:
			if len(state) != len(ids) {
				return fail(fmt.Errorf("IPC source dictionary state"))
			}
			n, e := ipcRecord3212(g, g.header)
			if e != nil || n > l.rows-out.rows {
				return fail(fmt.Errorf("IPC record rows/budget"))
			}
			out.rows += n
		default:
			return fail(fmt.Errorf("IPC schema change/unsupported message"))
		}
		at = g.end
		out.bodyEnd = at
	}
	if out.bodyEnd == 0 {
		out.bodyEnd = out.schemaEnd
	}
	if at != size {
		return fail(fmt.Errorf("IPC incomplete source"))
	}
	out.meta = l.meta - left
	return out, nil
}

// Canonical semantics of known Apache Arrow Schema.fbs tables, independent
// of FlatBuffers physical offsets/vtable interning. Refuse nonzero unknown
// fields rather than silently erase future semantics.
func (p ipcFB3212) known(t, fields int) error {
	v, n, _, e := p.table(t)
	if e != nil {
		return e
	}
	for i := fields; 4+2*i+2 <= n; i++ {
		if binary.LittleEndian.Uint16(p.b[v+4+2*i:]) != 0 {
			return fmt.Errorf("unknown schema field")
		}
	}
	return nil
}

type schemaCanon struct {
	p             ipcFB3212
	b             []byte
	limit, fields int
}

func (c *schemaCanon) put(p []byte) error {
	if len(p) > c.limit-len(c.b) {
		return fmt.Errorf("schema canonical budget")
	}
	c.b = append(c.b, p...)
	return nil
}
func (c *schemaCanon) uv(v uint64) error { return c.put(binary.AppendUvarint(nil, v)) }
func (c *schemaCanon) num(t, id, w int, def uint64) (uint64, error) {
	a, ok, e := c.p.field(t, id, w)
	if e != nil {
		return 0, e
	}
	if !ok {
		return def, nil
	}
	switch w {
	case 1:
		return uint64(c.p.b[a]), nil
	case 2:
		return uint64(binary.LittleEndian.Uint16(c.p.b[a:])), nil
	case 4:
		return uint64(binary.LittleEndian.Uint32(c.p.b[a:])), nil
	case 8:
		return binary.LittleEndian.Uint64(c.p.b[a:]), nil
	}
	return 0, fmt.Errorf("schema scalar width")
}
func (c *schemaCanon) scalar(t, id, w int, def uint64) error {
	v, e := c.num(t, id, w, def)
	if e != nil {
		return e
	}
	return c.uv(v)
}
func (c *schemaCanon) boolean(t, id int, def uint64) error {
	v, e := c.num(t, id, 1, def)
	if e != nil || v > 1 {
		return fmt.Errorf("schema boolean")
	}
	return c.uv(v)
}
func (c *schemaCanon) str(t, id int) error {
	a, ok, e := c.p.sub(t, id)
	if e != nil {
		return e
	}
	if !ok {
		return c.uv(0)
	}
	if a > len(c.p.b)-4 {
		return fmt.Errorf("schema string extent")
	}
	n := uint64(binary.LittleEndian.Uint32(c.p.b[a:]))
	a += 4
	if n >= uint64(len(c.p.b)-a) || c.p.b[a+int(n)] != 0 {
		return fmt.Errorf("schema string length")
	}
	if e = c.uv(n + 1); e != nil {
		return e
	}
	return c.put(c.p.b[a : a+int(n)])
}
func (c *schemaCanon) vec(t, id, w int) (int, int, error) {
	a, ok, e := c.p.sub(t, id)
	if e != nil || !ok {
		return 0, 0, e
	}
	if a > len(c.p.b)-4 {
		return 0, 0, fmt.Errorf("schema vector extent")
	}
	n := uint64(binary.LittleEndian.Uint32(c.p.b[a:]))
	a += 4
	if n > uint64((len(c.p.b)-a)/w) {
		return 0, 0, fmt.Errorf("schema vector length")
	}
	return a, int(n), nil
}
func (c *schemaCanon) meta(t, id int) error {
	a, n, e := c.vec(t, id, 4)
	if e != nil {
		return e
	}
	if e = c.uv(uint64(n)); e != nil {
		return e
	}
	for i := 0; i < n; i++ {
		v, e := c.p.ptr(a + i*4)
		if e != nil {
			return e
		}
		if e = c.p.known(v, 2); e != nil {
			return e
		}
		if e = c.str(v, 0); e != nil {
			return e
		}
		if e = c.str(v, 1); e != nil {
			return e
		}
	}
	return nil
}
func (c *schemaCanon) typ(tag uint64, t int) error {
	switch tag {
	case 1, 4, 5, 6, 12, 13, 19, 20, 21, 22, 23, 24, 25, 26:
		return c.p.known(t, 0)
	case 2:
		if e := c.p.known(t, 2); e != nil {
			return e
		}
		if e := c.scalar(t, 0, 4, 0); e != nil {
			return e
		}
		return c.boolean(t, 1, 0)
	case 3, 11:
		if e := c.p.known(t, 1); e != nil {
			return e
		}
		return c.scalar(t, 0, 2, 0)
	case 7:
		if e := c.p.known(t, 3); e != nil {
			return e
		}
		for i, d := range []uint64{0, 0, 128} {
			if e := c.scalar(t, i, 4, d); e != nil {
				return e
			}
		}
		return nil
	case 8, 18:
		if e := c.p.known(t, 1); e != nil {
			return e
		}
		return c.scalar(t, 0, 2, 1)
	case 9:
		if e := c.p.known(t, 2); e != nil {
			return e
		}
		if e := c.scalar(t, 0, 2, 1); e != nil {
			return e
		}
		return c.scalar(t, 1, 4, 32)
	case 10:
		if e := c.p.known(t, 2); e != nil {
			return e
		}
		if e := c.scalar(t, 0, 2, 0); e != nil {
			return e
		}
		return c.str(t, 1)
	case 14:
		if e := c.p.known(t, 2); e != nil {
			return e
		}
		if e := c.scalar(t, 0, 2, 0); e != nil {
			return e
		}
		a, n, e := c.vec(t, 1, 4)
		if e != nil {
			return e
		}
		if e = c.uv(uint64(n)); e != nil {
			return e
		}
		for i := 0; i < n; i++ {
			if e = c.uv(uint64(binary.LittleEndian.Uint32(c.p.b[a+4*i:]))); e != nil {
				return e
			}
		}
		return nil
	case 15, 16:
		if e := c.p.known(t, 1); e != nil {
			return e
		}
		return c.scalar(t, 0, 4, 0)
	case 17:
		if e := c.p.known(t, 1); e != nil {
			return e
		}
		return c.boolean(t, 0, 0)
	default:
		return fmt.Errorf("unknown schema type %d", tag)
	}
}
func (c *schemaCanon) dict(t int) error {
	if e := c.p.known(t, 4); e != nil {
		return e
	}
	if e := c.scalar(t, 0, 8, 0); e != nil {
		return e
	}
	v, ok, e := c.p.sub(t, 1)
	if e != nil {
		return e
	}
	if ok {
		if e = c.typ(2, v); e != nil {
			return e
		}
	} else {
		if e = c.uv(32); e != nil {
			return e
		}
		if e = c.uv(1); e != nil {
			return e
		}
	}
	if e = c.boolean(t, 2, 0); e != nil {
		return e
	}
	return c.scalar(t, 3, 2, 0)
}
func canonicalSchema(p ipcFB3212, t, maxFields, maxBytes int) ([]byte, error) {
	c := schemaCanon{p: p, limit: maxBytes, fields: maxFields}
	if maxFields <= 0 || maxBytes <= 0 {
		return nil, fmt.Errorf("schema budget")
	}
	if e := p.known(t, 4); e != nil {
		return nil, e
	}
	if e := c.scalar(t, 0, 2, 0); e != nil {
		return nil, e
	}
	if e := c.meta(t, 2); e != nil {
		return nil, e
	}
	a, n, e := c.vec(t, 3, 8)
	if e != nil {
		return nil, e
	}
	if n > maxBytes/8 {
		return nil, fmt.Errorf("schema feature budget")
	}
	features := make([]uint64, n)
	for i := range features {
		features[i] = binary.LittleEndian.Uint64(p.b[a+8*i:])
	}
	sort.Slice(features, func(i, j int) bool { return features[i] < features[j] })
	if e = c.uv(uint64(n)); e != nil {
		return nil, e
	}
	for _, x := range features {
		if e = c.uv(x); e != nil {
			return nil, e
		}
	}
	a, n, e = c.vec(t, 1, 4)
	if e != nil {
		return nil, e
	}
	if n > maxFields {
		return nil, fmt.Errorf("schema field budget")
	}
	if e = c.uv(uint64(n)); e != nil {
		return nil, e
	}
	var stack []int
	for i := n - 1; i >= 0; i-- {
		v, e := p.ptr(a + 4*i)
		if e != nil {
			return nil, e
		}
		stack = append(stack, v)
	}
	seen := 0
	for len(stack) > 0 {
		z := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		seen++
		if seen > maxFields {
			return nil, fmt.Errorf("schema field budget")
		}
		if e = p.known(z, 7); e != nil {
			return nil, e
		}
		if e = c.str(z, 0); e != nil {
			return nil, e
		}
		if e = c.boolean(z, 1, 0); e != nil {
			return nil, e
		}
		tag, e := c.num(z, 2, 1, 0)
		if e != nil {
			return nil, e
		}
		if e = c.uv(tag); e != nil {
			return nil, e
		}
		q, ok, e := p.sub(z, 3)
		if e != nil || !ok {
			return nil, fmt.Errorf("schema type table")
		}
		if e = c.typ(tag, q); e != nil {
			return nil, e
		}
		q, ok, e = p.sub(z, 4)
		if e != nil {
			return nil, e
		}
		if ok {
			if e = c.uv(1); e != nil {
				return nil, e
			}
			if e = c.dict(q); e != nil {
				return nil, e
			}
		} else if e = c.uv(0); e != nil {
			return nil, e
		}
		if e = c.meta(z, 6); e != nil {
			return nil, e
		}
		a, n, e = c.vec(z, 5, 4)
		if e != nil || n > maxFields-seen-len(stack) {
			return nil, fmt.Errorf("schema child field budget")
		}
		if e = c.uv(uint64(n)); e != nil {
			return nil, e
		}
		for i := n - 1; i >= 0; i-- {
			q, e := p.ptr(a + 4*i)
			if e != nil {
				return nil, e
			}
			stack = append(stack, q)
		}
	}
	return c.b, nil
}

type ipcFileSpan3228 struct{ off, n int64 }
type ipcFilePlan3228 struct {
	spans                  []ipcFileSpan3228
	rows, bytes, meta      int64
	dicts, deltas, batches int
	schema                 []byte
}

func ipcFilePlanSource3228(r io.ReaderAt, size int64, l ipcLimits3212) (ipcFilePlan3228, error) {
	var out ipcFilePlan3228
	fail := func(e error) (ipcFilePlan3228, error) { return ipcFilePlan3228{}, e }
	if size < 18 || size > l.bytes || l.meta <= 0 || l.messages <= 0 || l.fields <= 0 || l.rows < 0 || l.dict < 0 {
		return fail(fmt.Errorf("IPC file budget"))
	}
	left := l.meta
	read := func(off int64, n int) ([]byte, error) {
		if n < 0 || off < 0 || off > size || int64(n) > size-off || int64(n) > left {
			return nil, fmt.Errorf("IPC file metadata extent/budget")
		}
		left -= int64(n)
		b := make([]byte, n)
		if e := repPQreadFull(r, b, off); e != nil {
			return nil, e
		}
		return b, nil
	}
	h, e := read(0, 8)
	if e != nil {
		return fail(e)
	}
	tail, e := read(size-10, 10)
	if e != nil {
		return fail(e)
	}
	if string(h[:6]) != "ARROW1" || string(tail[4:]) != "ARROW1" {
		return fail(fmt.Errorf("IPC file magic"))
	}
	n := uint64(binary.LittleEndian.Uint32(tail))
	if n < 4 || n > uint64(size-18) || n > uint64(math.MaxInt) {
		return fail(fmt.Errorf("IPC file footer extent"))
	}
	footerAt := size - 10 - int64(n)
	b, e := read(footerAt, int(n))
	if e != nil {
		return fail(e)
	}
	fb := ipcFB3212{b}
	ft, e := fb.ptr(0)
	if e != nil {
		return fail(e)
	}
	if e = fb.known(ft, 5); e != nil {
		return fail(e)
	}
	fSchema, ok, e := fb.sub(ft, 1)
	if e != nil || !ok {
		return fail(fmt.Errorf("IPC footer schema"))
	}
	c := schemaCanon{p: fb}
	_, metadata, e := c.vec(ft, 4, 4)
	if e != nil || metadata != 0 {
		return fail(fmt.Errorf("IPC file-level metadata cannot be preserved in a stream"))
	}
	m, e := ipcFrameAt3212(r, footerAt, 8, &left)
	if e != nil {
		return fail(e)
	}
	ids, e := ipcSchemaIDs3212(m, l.fields)
	if e != nil {
		return fail(e)
	}
	mr, e := m.fb.ptr(0)
	if e != nil {
		return fail(e)
	}
	a, e := c.num(ft, 0, 2, 0)
	if e != nil {
		return fail(e)
	}
	mc := schemaCanon{p: m.fb}
	z, e := mc.num(mr, 0, 2, 0)
	if e != nil || a != z || a > 4 {
		return fail(fmt.Errorf("IPC file metadata version"))
	}
	budget := int(min(l.meta, int64(math.MaxInt)))
	sc, e := canonicalSchema(fb, fSchema, l.fields, budget)
	if e != nil {
		return fail(e)
	}
	sm, e := canonicalSchema(m.fb, m.header, l.fields, budget)
	if e != nil || !bytes.Equal(sc, sm) {
		return fail(fmt.Errorf("IPC file initial/footer schema mismatch"))
	}
	out.schema = m.wire
	out.spans = append(out.spans, ipcFileSpan3228{8, m.end - 8})
	out.bytes = m.end - 8
	state := map[int64]int64{}
	physical := make([]ipcFileSpan3228, 0)
	for kind := 2; kind <= 3; kind++ {
		at, count, e := ipcStructs3212(fb, ft, kind, 24)
		if e != nil {
			return fail(e)
		}
		if count > l.messages-1-len(physical) {
			return fail(fmt.Errorf("IPC file message budget"))
		}
		for j := 0; j < count; j++ {
			q := b[at+j*24:]
			off := int64(binary.LittleEndian.Uint64(q))
			meta := int64(int32(binary.LittleEndian.Uint32(q[8:])))
			body := int64(binary.LittleEndian.Uint64(q[16:]))
			if off < m.end || off > footerAt || meta <= 0 || body < 0 || meta > footerAt-off || body > footerAt-off-meta {
				return fail(fmt.Errorf("IPC footer block geometry"))
			}
			f, e := ipcFrameAt3212(r, footerAt, off, &left)
			if e != nil {
				return fail(e)
			}
			if f.eos || int(f.kind) != kind || f.stop-off != meta || f.end-f.stop != body {
				return fail(fmt.Errorf("IPC footer/message extent mismatch"))
			}
			if kind == 2 {
				id, e := f.fb.scalar64(f.header, 0)
				if e != nil || !ids[id] {
					return fail(fmt.Errorf("IPC file dictionary ID"))
				}
				delta, e := f.fb.scalar8(f.header, 2)
				if e != nil || delta > 1 {
					return fail(fmt.Errorf("IPC file dictionary delta"))
				}
				dh, ok, e := f.fb.sub(f.header, 1)
				if e != nil || !ok {
					return fail(fmt.Errorf("IPC dictionary record"))
				}
				nn, e := ipcRecord3212(f, dh)
				if e != nil {
					return fail(e)
				}
				old, seen := state[id]
				if delta == 1 {
					if !seen || nn > l.dict-old {
						return fail(fmt.Errorf("IPC file delta without base/budget"))
					}
					nn += old
					out.deltas++
				} else if seen {
					return fail(fmt.Errorf("IPC file dictionary replacement"))
				}
				if nn > l.dict {
					return fail(fmt.Errorf("IPC file dictionary budget"))
				}
				state[id] = nn
				out.dicts++
			} else {
				if len(state) != len(ids) {
					return fail(fmt.Errorf("IPC file incomplete dictionary state"))
				}
				nn, e := ipcRecord3212(f, f.header)
				if e != nil || nn > l.rows-out.rows {
					return fail(fmt.Errorf("IPC file rows/budget"))
				}
				out.rows += nn
				out.batches++
			}
			span := ipcFileSpan3228{off, meta + body}
			if span.n > l.bytes-out.bytes {
				return fail(fmt.Errorf("IPC converted size budget"))
			}
			out.bytes += span.n
			out.spans = append(out.spans, span)
			physical = append(physical, span)
		}
	}
	sort.Slice(physical, func(i, j int) bool { return physical[i].off < physical[j].off })
	last := m.end
	for _, z := range physical {
		if z.off < last {
			return fail(fmt.Errorf("IPC file blocks overlap"))
		}
		last = z.off + z.n
	}
	if 8 > l.bytes-out.bytes {
		return fail(fmt.Errorf("IPC EOS budget"))
	}
	out.bytes += 8
	out.meta = l.meta - left
	return out, nil
}
