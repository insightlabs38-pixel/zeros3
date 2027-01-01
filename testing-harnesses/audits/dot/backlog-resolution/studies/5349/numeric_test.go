package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/big"
)

type num5347 struct {
	t    uint32
	bits uint64
}

func size5347(t uint32) int {
	switch t {
	case 1, 7:
		return 1
	case 3, 8:
		return 2
	case 4, 5, 9:
		return 4
	case 6, 10, 11:
		return 8
	}
	return 0
}
func signed5347(t uint32) bool { return t == 1 || t == 3 || t == 4 || t == 10 }
func unsigned5347(t uint32) uint32 {
	switch t {
	case 1:
		return 7
	case 3:
		return 8
	case 4:
		return 9
	case 10:
		return 11
	}
	return t
}
func float5347(t uint32) bool { return t == 5 || t == 6 }
func mask5347(t uint32) uint64 {
	w := size5347(t)
	if w == 8 {
		return math.MaxUint64
	}
	return uint64(1)<<(w*8) - 1
}
func read5347(t uint32, b []byte) num5347 {
	v := num5347{t: t}
	switch size5347(t) {
	case 1:
		v.bits = uint64(b[0])
	case 2:
		v.bits = uint64(binary.BigEndian.Uint16(b))
	case 4:
		v.bits = uint64(binary.BigEndian.Uint32(b))
	case 8:
		v.bits = binary.BigEndian.Uint64(b)
	}
	return v
}
func (n num5347) i() int64 {
	switch n.t {
	case 1:
		return int64(int8(n.bits))
	case 3:
		return int64(int16(n.bits))
	case 4:
		return int64(int32(n.bits))
	default:
		return int64(n.bits)
	}
}
func (n num5347) f() float64 {
	switch n.t {
	case 5:
		return float64(math.Float32frombits(uint32(n.bits)))
	case 6:
		return math.Float64frombits(n.bits)
	default:
		if signed5347(n.t) {
			return float64(n.i())
		}
		return float64(n.bits)
	}
}
func (n num5347) f32() float32 {
	if float5347(n.t) {
		return float32(n.f())
	}
	if signed5347(n.t) {
		return float32(n.i())
	}
	return float32(n.bits)
}
func (n num5347) key() uint64 {
	if float5347(n.t) {
		x := n.f()
		if math.IsNaN(x) {
			return 0x7ff8000000000000
		}
		if x == 0 {
			return 0
		}
	}
	return n.bits
}
func (n num5347) less(o num5347) bool {
	if float5347(n.t) {
		return n.f() < o.f()
	}
	if signed5347(n.t) {
		return n.i() < o.i()
	}
	return n.bits < o.bits
}
func (n num5347) nan() bool { return float5347(n.t) && math.IsNaN(n.f()) }
func (n num5347) write(b []byte) {
	switch size5347(n.t) {
	case 1:
		b[0] = byte(n.bits)
	case 2:
		binary.BigEndian.PutUint16(b, uint16(n.bits))
	case 4:
		binary.BigEndian.PutUint32(b, uint32(n.bits))
	case 8:
		binary.BigEndian.PutUint64(b, n.bits)
	}
}
func (n num5347) rat() *big.Rat {
	r := new(big.Rat)
	if float5347(n.t) {
		return r.SetFloat64(n.f())
	}
	if signed5347(n.t) {
		return r.SetInt64(n.i())
	}
	return r.SetInt(new(big.Int).SetUint64(n.bits))
}
func exact5347(n num5347, t uint32) (num5347, bool) {
	if n.t == t {
		return n, true
	}
	if float5347(t) && float5347(n.t) && (math.IsInf(n.f(), 0) || math.IsNaN(n.f()) || n.f() == 0) {
		if t == 5 {
			return num5347{t, uint64(math.Float32bits(n.f32()))}, true
		}
		return num5347{t, math.Float64bits(n.f())}, true
	}
	r := n.rat()
	if r == nil {
		return num5347{}, false
	}
	if t == 5 {
		x, exact := r.Float32()
		return num5347{t, uint64(math.Float32bits(x))}, exact
	}
	if t == 6 {
		x, exact := r.Float64()
		return num5347{t, math.Float64bits(x)}, exact
	}
	if !r.IsInt() {
		return num5347{}, false
	}
	i := r.Num()
	if signed5347(t) {
		if !i.IsInt64() {
			return num5347{}, false
		}
		x := i.Int64()
		width := size5347(t) * 8
		if width < 64 {
			bound := int64(1) << (width - 1)
			if x < -bound || x >= bound {
				return num5347{}, false
			}
		}
		return num5347{t, uint64(x) & mask5347(t)}, true
	}
	if !i.IsUint64() || i.Uint64() > mask5347(t) {
		return num5347{}, false
	}
	return num5347{t, i.Uint64()}, true
}
func defaultFill5347(t uint32) (num5347, bool) {
	var x uint64
	switch t {
	case 1:
		return num5347{}, false
	case 3:
		x = uint64(uint16(32769))
	case 4:
		x = uint64(uint32(2147483649))
	case 10:
		x = 0x8000000000000002
	case 7:
		x = 255
	case 8:
		x = 65535
	case 9:
		x = math.MaxUint32
	case 11:
		x = math.MaxUint64 - 1
	case 5:
		x = uint64(math.Float32bits(float32(9.969209968386869e36)))
	case 6:
		x = math.Float64bits(9.969209968386869e36)
	default:
		return num5347{}, false
	}
	return num5347{t, x}, true
}

type plan5347 struct {
	storage, domain, out uint32
	missing              map[uint64]bool
	lo, hi               *num5347
	scale, offset        *num5347
}

func build5347(v CDFVariable, compat bool) (plan5347, error) {
	p := plan5347{storage: v.Type, domain: v.Type, out: v.Type, missing: map[uint64]bool{}}
	fail := func(s string) (plan5347, error) { return plan5347{}, fmt.Errorf("CDF numeric profile: %s", s) }
	if size5347(v.Type) == 0 {
		return fail("unsupported numeric")
	}
	attrs := map[string]CDFAttribute{}
	for _, a := range v.Attrs {
		if _, ok := attrs[a.Name]; ok {
			return fail("duplicate attribute")
		}
		attrs[a.Name] = a
	}
	if a, ok := attrs["_Unsigned"]; ok {
		if a.Type != 2 || a.Count != int64(len(a.Raw)) {
			return fail("unsigned attribute")
		}
		switch string(a.Raw) {
		case "true", "True":
			if float5347(v.Type) {
				return fail("unsigned noninteger")
			}
			p.domain = unsigned5347(v.Type)
			p.out = p.domain
		case "false", "False":
		default:
			return fail("unsigned attribute")
		}
	}
	unpack := func(a CDFAttribute, packed bool) ([]num5347, error) {
		width := size5347(a.Type)
		if width == 0 || len(a.Raw)%width != 0 || a.Count != int64(len(a.Raw)/width) || a.Count < 1 {
			return nil, fmt.Errorf("attribute geometry %s", a.Name)
		}
		out := make([]num5347, 0, len(a.Raw)/width)
		for off := 0; off < len(a.Raw); off += width {
			x := read5347(a.Type, a.Raw[off:])
			if packed && a.Type != v.Type {
				if !compat {
					return nil, fmt.Errorf("attribute type %s", a.Name)
				}
				y, ok := exact5347(x, v.Type)
				if !ok {
					return nil, fmt.Errorf("attribute inexact %s", a.Name)
				}
				x = y
			}
			if packed {
				x.t = p.domain
			}
			out = append(out, x)
		}
		return out, nil
	}
	for _, name := range []string{"_FillValue", "missing_value"} {
		if a, ok := attrs[name]; ok {
			values, e := unpack(a, true)
			if e != nil {
				return fail(e.Error())
			}
			if name == "_FillValue" && len(values) != 1 {
				return fail("fill cardinality")
			}
			for _, x := range values {
				p.missing[x.key()] = true
			}
		}
	}
	if _, ok := attrs["_FillValue"]; !ok {
		if x, yes := defaultFill5347(v.Type); yes {
			x.t = p.domain
			p.missing[x.key()] = true
		}
	}
	if a, ok := attrs["valid_range"]; ok {
		if _, yes := attrs["valid_min"]; yes {
			return fail("conflicting range")
		}
		if _, yes := attrs["valid_max"]; yes {
			return fail("conflicting range")
		}
		values, e := unpack(a, true)
		if e != nil || len(values) != 2 {
			return fail("invalid range")
		}
		p.lo, p.hi = &values[0], &values[1]
	} else {
		if a, ok := attrs["valid_min"]; ok {
			x, e := unpack(a, true)
			if e != nil || len(x) != 1 {
				return fail("invalid min")
			}
			p.lo = &x[0]
		}
		if a, ok := attrs["valid_max"]; ok {
			x, e := unpack(a, true)
			if e != nil || len(x) != 1 {
				return fail("invalid max")
			}
			p.hi = &x[0]
		}
	}
	if p.lo != nil && p.lo.nan() || p.hi != nil && p.hi.nan() || p.lo != nil && p.hi != nil && p.hi.less(*p.lo) {
		return fail("invalid range")
	}
	for _, name := range []string{"scale_factor", "add_offset"} {
		if a, ok := attrs[name]; ok {
			x, e := unpack(a, false)
			if e != nil || len(x) != 1 || !float5347(x[0].t) || math.IsNaN(x[0].f()) || math.IsInf(x[0].f(), 0) {
				return fail("invalid scale/offset")
			}
			if p.scale != nil && p.scale.t != x[0].t {
				return fail("mixed scale/offset")
			}
			p.out = x[0].t
			if name == "scale_factor" {
				p.scale = &x[0]
			} else {
				p.offset = &x[0]
			}
		}
	}
	return p, nil
}
func (p plan5347) decode(raw []byte) ([]byte, []byte, error) {
	w, ow := size5347(p.storage), size5347(p.out)
	if w == 0 || ow == 0 || len(raw)%w != 0 {
		return nil, nil, fmt.Errorf("numeric extent")
	}
	n := len(raw) / w
	if n > math.MaxInt/ow {
		return nil, nil, fmt.Errorf("numeric output extent")
	}
	data := make([]byte, n*ow)
	mask := make([]byte, n)
	for i := 0; i < n; i++ {
		x := read5347(p.domain, raw[i*w:])
		if p.missing[x.key()] || p.lo != nil && x.less(*p.lo) || p.hi != nil && p.hi.less(x) {
			mask[i] = 1
			continue
		}
		if p.scale == nil && p.offset == nil {
			copy(data[i*ow:], raw[i*w:i*w+w])
			continue
		}
		var bits uint64
		if p.out == 5 {
			f := x.f32()
			if p.scale != nil {
				f = float32(float64(f) * float64(p.scale.f32()))
			}
			if p.offset != nil {
				f = float32(float64(f) + float64(p.offset.f32()))
			}
			bits = uint64(math.Float32bits(f))
		} else {
			f := x.f()
			if p.scale != nil {
				f = float64(f * p.scale.f())
			}
			if p.offset != nil {
				f = float64(f + p.offset.f())
			}
			bits = math.Float64bits(f)
		}
		num5347{p.out, bits}.write(data[i*ow:])
	}
	return data, mask, nil
}
