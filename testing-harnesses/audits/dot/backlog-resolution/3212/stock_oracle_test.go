package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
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
	var out ipcFrame3212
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
