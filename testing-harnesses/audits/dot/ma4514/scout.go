package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"sort"
)

// Small read-only scout for the plain Vortex v1 footer. It intentionally does
// not process layout, compression or extension metadata. A refusal must not
// affect the caller's ordinary bytes path.
type vx4514Span struct{ Lo, Hi int64 }
type vx4514Table struct {
	b                    []byte
	p, v, fields, object int
}

func vx4514Error(why string) error { return fmt.Errorf("plain Vortex locator: %s", why) }
func vx4514TableAt(b []byte, p int) (vx4514Table, error) {
	if p < 0 || p > len(b)-4 {
		return vx4514Table{}, vx4514Error("table bounds")
	}
	v64 := int64(p) - int64(int32(binary.LittleEndian.Uint32(b[p:])))
	if v64 < 0 || v64 > int64(len(b)-4) {
		return vx4514Table{}, vx4514Error("vtable bounds")
	}
	v := int(v64)
	l := int(binary.LittleEndian.Uint16(b[v:]))
	o := int(binary.LittleEndian.Uint16(b[v+2:]))
	if l < 4 || l%2 != 0 || l > len(b)-v || o < 4 || o > len(b)-p {
		return vx4514Table{}, vx4514Error("table extent")
	}
	return vx4514Table{b, p, v, (l - 4) / 2, o}, nil
}
func (t vx4514Table) field(i, n int) (int, error) {
	if i < 0 || i >= t.fields {
		return 0, nil
	}
	z := int(binary.LittleEndian.Uint16(t.b[t.v+4+2*i:]))
	if z == 0 {
		return 0, nil
	}
	if z < 4 || z > t.object-n {
		return 0, vx4514Error("field extent")
	}
	return t.p + z, nil
}
func (t vx4514Table) scalar(i, n int) (uint64, error) {
	p, e := t.field(i, n)
	if e != nil || p == 0 {
		return 0, e
	}
	switch n {
	case 1:
		return uint64(t.b[p]), nil
	case 4:
		return uint64(binary.LittleEndian.Uint32(t.b[p:])), nil
	case 8:
		return binary.LittleEndian.Uint64(t.b[p:]), nil
	}
	return 0, vx4514Error("scalar size")
}
func vx4514Indirect(b []byte, p int) (int, error) {
	if p < 0 || p > len(b)-4 {
		return 0, vx4514Error("relative field")
	}
	o := uint64(binary.LittleEndian.Uint32(b[p:]))
	if o < 4 || o >= uint64(len(b)-p) {
		return 0, vx4514Error("relative target")
	}
	return p + int(o), nil
}
func vx4514Root(b []byte) (vx4514Table, error) {
	p, e := vx4514Indirect(b, 0)
	if e != nil {
		return vx4514Table{}, e
	}
	return vx4514TableAt(b, p)
}
func vx4514Locator(r io.ReaderAt, size int64) ([]vx4514Span, error) {
	if size < 28 {
		return nil, vx4514Error("short file")
	}
	pull := func(off, n int64) ([]byte, error) {
		if off < 0 || n < 0 || off > size || n > size-off || n > 16<<20 {
			return nil, vx4514Error("bounded input extent")
		}
		b := make([]byte, n)
		m, e := r.ReadAt(b, off)
		if m != len(b) {
			if e == nil {
				e = io.ErrUnexpectedEOF
			}
			return nil, e
		}
		return b, nil
	}
	head, e := pull(0, 4)
	if e != nil {
		return nil, e
	}
	end, e := pull(size-8, 8)
	if e != nil {
		return nil, e
	}
	if string(head) != "VTXF" || string(end[4:]) != "VTXF" || binary.LittleEndian.Uint16(end) != 1 {
		return nil, vx4514Error("not plain Vortex v1")
	}
	endLen := int64(binary.LittleEndian.Uint16(end[2:]))
	if endLen < 8 || endLen > 65527 || endLen > size-12 {
		return nil, vx4514Error("postscript length")
	}
	postOff := size - 8 - endLen
	ps, e := pull(postOff, endLen)
	if e != nil {
		return nil, e
	}
	post, e := vx4514Root(ps)
	if e != nil {
		return nil, e
	}
	if post.fields > 4 {
		return nil, vx4514Error("optional metadata unsupported")
	}
	var metadata []vx4514Span
	minOff := postOff
	var footer vx4514Span
	for i := 0; i < 4; i++ {
		p, e := post.field(i, 4)
		if e != nil {
			return nil, e
		}
		if p == 0 {
			if i == 1 || i == 3 {
				return nil, vx4514Error("required metadata locator")
			}
			continue
		}
		v, e := vx4514Indirect(ps, p)
		if e != nil {
			return nil, e
		}
		slot, e := vx4514TableAt(ps, v)
		if e != nil {
			return nil, e
		}
		if slot.fields > 3 {
			return nil, vx4514Error("footer codec or extension")
		}
		a, e := slot.scalar(0, 8)
		if e != nil {
			return nil, e
		}
		n, e := slot.scalar(1, 4)
		if e != nil {
			return nil, e
		}
		al, e := slot.scalar(2, 1)
		if e != nil {
			return nil, e
		}
		if a < 4 || a > uint64(postOff) || n == 0 || n > 16<<20 || n > uint64(postOff)-a || al > 20 {
			return nil, vx4514Error("metadata locator bounds")
		}
		z := vx4514Span{int64(a), int64(a + n)}
		metadata = append(metadata, z)
		minOff = min(minOff, z.Lo)
		if i == 3 {
			footer = z
		}
	}
	if footer.Hi == 0 {
		return nil, vx4514Error("footer absent")
	}
	fb, e := pull(footer.Lo, footer.Hi-footer.Lo)
	if e != nil {
		return nil, e
	}
	ft, e := vx4514Root(fb)
	if e != nil {
		return nil, e
	}
	if ft.fields > 3 {
		return nil, vx4514Error("compressed or encrypted segment map")
	}
	p, e := ft.field(2, 4)
	if e != nil {
		return nil, e
	}
	if p == 0 {
		return nil, vx4514Error("segment map absent")
	}
	v, e := vx4514Indirect(fb, p)
	if e != nil {
		return nil, e
	}
	if v > len(fb)-4 {
		return nil, vx4514Error("vector extent")
	}
	n := uint64(binary.LittleEndian.Uint32(fb[v:]))
	v += 4
	if n > 1<<20 || n*16 > uint64(len(fb)-v) {
		return nil, vx4514Error("vector bound")
	}
	out := make([]vx4514Span, 0, n)
	for i := 0; i < int(n); i++ {
		s := fb[v+i*16:]
		a := binary.LittleEndian.Uint64(s)
		w := uint64(binary.LittleEndian.Uint32(s[8:]))
		if a < 4 || a > uint64(minOff) || w > uint64(minOff)-a || s[12] > 20 || s[13] != 0 || binary.LittleEndian.Uint16(s[14:]) != 0 {
			return nil, vx4514Error("segment locator bounds")
		}
		if w > 0 {
			out = append(out, vx4514Span{int64(a), int64(a + w)})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Lo < out[j].Lo })
	var last int64 = 4
	for _, s := range out {
		if s.Lo < last {
			return nil, vx4514Error("overlapping data segments")
		}
		last = s.Hi
	}
	sort.Slice(metadata, func(i, j int) bool { return metadata[i].Lo < metadata[j].Lo })
	for _, s := range metadata {
		if s.Lo < last {
			return nil, vx4514Error("overlapping metadata")
		}
		last = s.Hi
	}
	return out, nil
}
