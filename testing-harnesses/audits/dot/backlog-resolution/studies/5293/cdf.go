package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"unicode/utf8"
)

type CDFDimension struct {
	Name   string
	Length int64
}
type CDFAttribute struct {
	Name  string
	Type  uint32
	Count int64
	Raw   []byte
}
type CDFPadding struct {
	Kind   string
	Offset int64
	Bytes  []byte
}
type CDFVariable struct {
	Name                       string
	IDs                        []int64
	Type                       uint32
	Attrs                      []CDFAttribute
	Raw, Padded, Begin, Stride int64
	Record                     bool
	Shape                      []int64
	Dimensions                 []string
}
type CDFMetadata struct {
	Version                            byte
	HeaderBytes, Records, RecordStride int64
	Dimensions                         []CDFDimension
	Attributes                         []CDFAttribute
	Variables                          []CDFVariable
	NonzeroPadding                     []CDFPadding
}
type cdfParser struct {
	r              io.ReaderAt
	size, cap, pos int64
	width          int
	meta           CDFMetadata
}

func cdfErr(s string) error { return errors.New("classic CDF: " + s) }
func cdfAdd(a, b int64) (int64, error) {
	if a < 0 || b < 0 || a > math.MaxInt64-b {
		return 0, cdfErr("extent overflow")
	}
	return a + b, nil
}
func cdfMul(a, b int64) (int64, error) {
	if a < 0 || b < 0 || (b > 0 && a > math.MaxInt64/b) {
		return 0, cdfErr("extent overflow")
	}
	return a * b, nil
}
func cdfPad(n int64) (int64, error) { x, e := cdfAdd(n, 3); return x &^ 3, e }
func cdfTypeSize(typ uint32, version byte) (int64, error) {
	if typ > 6 && version != 5 {
		return 0, cdfErr("type not supported in version")
	}
	switch typ {
	case 1, 2, 7:
		return 1, nil
	case 3, 8:
		return 2, nil
	case 4, 5, 9:
		return 4, nil
	case 6, 10, 11:
		return 8, nil
	}
	return 0, cdfErr("invalid type")
}
func (p *cdfParser) read(n int64) ([]byte, error) {
	if n < 0 || n > p.cap-p.pos || n > p.size-p.pos || n > math.MaxInt {
		return nil, cdfErr("header extent or budget")
	}
	b := make([]byte, int(n))
	if n > 0 {
		k, e := p.r.ReadAt(b, p.pos)
		if k != len(b) || e != nil {
			return nil, errors.Join(e, io.ErrUnexpectedEOF)
		}
	}
	p.pos += n
	return b, nil
}
func (p *cdfParser) number(w int) (uint64, error) {
	b, e := p.read(int64(w))
	if e != nil {
		return 0, e
	}
	if w == 4 {
		return uint64(binary.BigEndian.Uint32(b)), nil
	}
	return binary.BigEndian.Uint64(b), nil
}
func (p *cdfParser) num() (int64, error) {
	u, e := p.number(p.width)
	if e != nil {
		return 0, e
	}
	if u > math.MaxInt64 {
		return 0, cdfErr("metadata count overflow")
	}
	return int64(u), nil
}
func (p *cdfParser) padded(n int64, kind string) ([]byte, error) {
	k, e := cdfPad(n)
	if e != nil {
		return nil, e
	}
	off := p.pos
	b, e := p.read(k)
	if e != nil {
		return nil, e
	}
	for _, v := range b[n:] {
		if v != 0 {
			p.meta.NonzeroPadding = append(p.meta.NonzeroPadding, CDFPadding{kind, off + n, append([]byte(nil), b[n:]...)})
			break
		}
	}
	return b[:n:n], nil
}
func (p *cdfParser) name() (string, error) {
	n, e := p.num()
	if e != nil {
		return "", e
	}
	b, e := p.padded(n, "name")
	if e != nil {
		return "", e
	}
	if len(b) == 0 || !utf8.Valid(b) {
		return "", cdfErr("invalid name")
	}
	return string(b), nil
}
func (p *cdfParser) list(tag uint64, fn func() error) error {
	t, e := p.number(4)
	if e != nil {
		return e
	}
	n, e := p.num()
	if e != nil {
		return e
	}
	if t == 0 && n == 0 {
		return nil
	}
	if t != tag || n > (p.cap-p.pos)/int64(p.width) {
		return cdfErr("list tag or budget")
	}
	for i := int64(0); i < n; i++ {
		if e = fn(); e != nil {
			return e
		}
	}
	return nil
}
func (p *cdfParser) attributes() ([]CDFAttribute, error) {
	var a []CDFAttribute
	seen := map[string]bool{}
	e := p.list(12, func() error {
		name, e := p.name()
		if e != nil {
			return e
		}
		if seen[name] {
			return cdfErr("duplicate attribute")
		}
		seen[name] = true
		t, e := p.number(4)
		if e != nil {
			return e
		}
		size, e := cdfTypeSize(uint32(t), p.meta.Version)
		if e != nil {
			return e
		}
		count, e := p.num()
		if e != nil {
			return e
		}
		n, e := cdfMul(count, size)
		if e != nil {
			return e
		}
		raw, e := p.padded(n, "attribute")
		if e != nil {
			return e
		}
		a = append(a, CDFAttribute{name, uint32(t), count, raw})
		return nil
	})
	return a, e
}
func (p *cdfParser) variable() (CDFVariable, error) {
	var v CDFVariable
	var e error
	v.Name, e = p.name()
	if e != nil {
		return v, e
	}
	rank, e := p.num()
	if e != nil {
		return v, e
	}
	if rank > (p.cap-p.pos)/int64(p.width) {
		return v, cdfErr("rank budget")
	}
	raw := int64(1)
	for i := int64(0); i < rank; i++ {
		id, e := p.num()
		if e != nil {
			return v, e
		}
		if id >= int64(len(p.meta.Dimensions)) {
			return v, cdfErr("dimension id")
		}
		dim := p.meta.Dimensions[id]
		v.IDs = append(v.IDs, id)
		v.Dimensions = append(v.Dimensions, dim.Name)
		if dim.Length == 0 {
			if i != 0 {
				return v, cdfErr("unlimited dimension position")
			}
			v.Record = true
			v.Shape = append(v.Shape, p.meta.Records)
		} else {
			raw, e = cdfMul(raw, dim.Length)
			if e != nil {
				return v, e
			}
			v.Shape = append(v.Shape, dim.Length)
		}
	}
	v.Attrs, e = p.attributes()
	if e != nil {
		return v, e
	}
	t, e := p.number(4)
	if e != nil {
		return v, e
	}
	v.Type = uint32(t)
	width, e := cdfTypeSize(v.Type, p.meta.Version)
	if e != nil {
		return v, e
	}
	v.Raw, e = cdfMul(raw, width)
	if e != nil {
		return v, e
	}
	v.Padded, e = cdfPad(v.Raw)
	if e != nil {
		return v, e
	}
	vs, e := p.num()
	if e != nil {
		return v, e
	}
	expect := v.Padded
	if p.width == 4 && expect > 0xfffffffc {
		expect = 0xffffffff
	}
	if vs != expect {
		return v, cdfErr("inconsistent variable size")
	}
	bw := 8
	if p.meta.Version == 1 {
		bw = 4
	}
	b, e := p.number(bw)
	if e != nil {
		return v, e
	}
	if b > math.MaxInt64 {
		return v, cdfErr("begin overflow")
	}
	v.Begin = int64(b)
	return v, nil
}
func ParseClassicCDF(r io.ReaderAt, size, maxHeader int64) (CDFMetadata, error) {
	var empty CDFMetadata
	if r == nil || size < 4 || maxHeader < 4 {
		return empty, cdfErr("size or header budget")
	}
	p := cdfParser{r: r, size: size, cap: min(size, maxHeader), width: 4}
	b, e := p.read(4)
	if e != nil {
		return empty, e
	}
	if string(b[:3]) != "CDF" || (b[3] != 1 && b[3] != 2 && b[3] != 5) {
		return empty, cdfErr("signature")
	}
	p.meta.Version = b[3]
	if b[3] == 5 {
		p.width = 8
	}
	records, e := p.number(p.width)
	if e != nil {
		return empty, e
	}
	if (p.width == 4 && records == math.MaxUint32) || records == math.MaxUint64 {
		return empty, cdfErr("indeterminate record count")
	}
	if records > math.MaxInt64 {
		return empty, cdfErr("record count")
	}
	p.meta.Records = int64(records)
	seen := map[string]bool{}
	unlimited := false
	e = p.list(10, func() error {
		n, e := p.name()
		if e != nil {
			return e
		}
		if seen[n] {
			return cdfErr("duplicate dimension")
		}
		seen[n] = true
		d, e := p.num()
		if e != nil {
			return e
		}
		if d == 0 {
			if unlimited {
				return cdfErr("multiple unlimited dimensions")
			}
			unlimited = true
		}
		p.meta.Dimensions = append(p.meta.Dimensions, CDFDimension{n, d})
		return nil
	})
	if e != nil {
		return empty, e
	}
	p.meta.Attributes, e = p.attributes()
	if e != nil {
		return empty, e
	}
	seen = map[string]bool{}
	e = p.list(11, func() error {
		v, e := p.variable()
		if e != nil {
			return e
		}
		if seen[v.Name] {
			return cdfErr("duplicate variable")
		}
		seen[v.Name] = true
		p.meta.Variables = append(p.meta.Variables, v)
		return nil
	})
	if e != nil {
		return empty, e
	}
	p.meta.HeaderBytes = p.pos
	var fixed, rec []*CDFVariable
	for i := range p.meta.Variables {
		v := &p.meta.Variables[i]
		if v.Begin < p.pos {
			return empty, cdfErr("header overlap")
		}
		if v.Record {
			rec = append(rec, v)
			p.meta.RecordStride, e = cdfAdd(p.meta.RecordStride, v.Padded)
			if e != nil {
				return empty, e
			}
		} else {
			fixed = append(fixed, v)
		}
	}
	if len(rec) == 1 {
		p.meta.RecordStride = rec[0].Raw
	}
	sort.Slice(fixed, func(i, j int) bool { return fixed[i].Begin < fixed[j].Begin })
	sort.Slice(rec, func(i, j int) bool { return rec[i].Begin < rec[j].Begin })
	var end int64
	for _, v := range fixed {
		if v.Begin < end {
			return empty, cdfErr("fixed extent overlap")
		}
		end, e = cdfAdd(v.Begin, v.Raw)
		if e != nil || end > size {
			return empty, cdfErr("fixed extent outside file")
		}
	}
	if len(rec) > 0 && rec[0].Begin < end {
		return empty, cdfErr("record overlaps fixed extent")
	}
	for i, v := range rec {
		v.Stride = p.meta.RecordStride
		if i > 0 {
			prev := rec[i-1]
			want, e := cdfAdd(prev.Begin, prev.Padded)
			if e != nil || v.Begin != want {
				return empty, cdfErr("record slab geometry")
			}
		}
		if p.meta.Records > 0 {
			off, e := cdfMul(p.meta.Records-1, v.Stride)
			if e != nil {
				return empty, e
			}
			end, e = cdfAdd(v.Begin, off)
			if e != nil {
				return empty, e
			}
			end, e = cdfAdd(end, v.Raw)
			if e != nil || end > size {
				return empty, cdfErr("record outside file")
			}
		}
	}
	return p.meta, nil
}
func (v CDFVariable) PointExtent(version byte, point []int64) (int64, int64, error) {
	if len(point) != len(v.Shape) {
		return 0, 0, cdfErr("rank mismatch")
	}
	for i, x := range point {
		if x < 0 || x >= v.Shape[i] {
			return 0, 0, cdfErr("coordinate out of shape")
		}
	}
	start := 0
	if v.Record {
		start = 1
	}
	off := int64(0)
	for i := start; i < len(point); i++ {
		var e error
		off, e = cdfMul(off, v.Shape[i])
		if e != nil {
			return 0, 0, e
		}
		off, e = cdfAdd(off, point[i])
		if e != nil {
			return 0, 0, e
		}
	}
	width, e := cdfTypeSize(v.Type, version)
	if e != nil {
		return 0, 0, e
	}
	off, e = cdfMul(off, width)
	if e != nil {
		return 0, 0, e
	}
	off, e = cdfAdd(v.Begin, off)
	if e != nil {
		return 0, 0, e
	}
	if v.Record {
		extra, e := cdfMul(point[0], v.Stride)
		if e != nil {
			return 0, 0, e
		}
		off, e = cdfAdd(off, extra)
		if e != nil {
			return 0, 0, e
		}
	}
	return off, width, nil
}
func ReadCDFPoint(r io.ReaderAt, size int64, version byte, v CDFVariable, point []int64) ([]byte, error) {
	off, n, e := v.PointExtent(version, point)
	if e != nil {
		return nil, e
	}
	if off > size || n > size-off {
		return nil, cdfErr("point source extent")
	}
	b := make([]byte, int(n))
	k, e := r.ReadAt(b, off)
	if e != nil || k != len(b) {
		return nil, fmt.Errorf("classic CDF point: %w", errors.Join(e, io.ErrUnexpectedEOF))
	}
	return b, nil
}
