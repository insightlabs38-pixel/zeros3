package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

type geoWKBBox3131 struct {
	Mask   uint8
	Lo, Hi [4]float64
}

func (b *geoWKBBox3131) add(i int, v float64) error {
	if math.IsNaN(v) {
		return nil
	}
	if math.IsInf(v, 0) {
		return fmt.Errorf("nonfinite coordinate")
	}
	m := uint8(1) << uint(i)
	if b.Mask&m == 0 {
		b.Mask |= m
		b.Lo[i], b.Hi[i] = v, v
		return nil
	}
	if v < b.Lo[i] || v == 0 && b.Lo[i] == 0 && math.Signbit(v) {
		b.Lo[i] = v
	}
	if v > b.Hi[i] || v == 0 && b.Hi[i] == 0 && !math.Signbit(v) {
		b.Hi[i] = v
	}
	return nil
}
func geoWKBEnvelope3131(p []byte, budget int) (uint32, geoWKBBox3131, error) {
	var out geoWKBBox3131
	fail := func(e error) (uint32, geoWKBBox3131, error) { return 0, geoWKBBox3131{}, e }
	if len(p) < 5 || budget < 0 {
		return fail(fmt.Errorf("short/budget"))
	}
	var o binary.ByteOrder
	switch p[0] {
	case 0:
		o = binary.BigEndian
	case 1:
		o = binary.LittleEndian
	default:
		return fail(fmt.Errorf("endian"))
	}
	code := o.Uint32(p[1:])
	kind, dim := code%1000, code/1000
	if dim > 3 || kind < 1 || kind > 3 {
		return fail(fmt.Errorf("unsupported WKB geometry"))
	}
	p = p[5:]
	axes := []int{0, 1}
	if dim == 1 || dim == 3 {
		axes = append(axes, 2)
	}
	if dim == 2 || dim == 3 {
		axes = append(axes, 3)
	}
	count := func() (uint32, error) {
		if len(p) < 4 {
			return 0, io.ErrUnexpectedEOF
		}
		v := o.Uint32(p)
		p = p[4:]
		return v, nil
	}
	coords := func(n uint32) error {
		if uint64(n) > uint64(budget) || uint64(n) > uint64(len(p)/(8*len(axes))) {
			return fmt.Errorf("WKB coordinate extent/budget")
		}
		budget -= int(n)
		for i := uint32(0); i < n; i++ {
			for _, axis := range axes {
				v := math.Float64frombits(o.Uint64(p))
				p = p[8:]
				if e := out.add(axis, v); e != nil {
					return e
				}
			}
		}
		return nil
	}
	switch kind {
	case 1:
		if e := coords(1); e != nil {
			return fail(e)
		}
	case 2:
		n, e := count()
		if e != nil {
			return fail(e)
		}
		if e = coords(n); e != nil {
			return fail(e)
		}
	case 3:
		n, e := count()
		if e != nil {
			return fail(e)
		}
		if uint64(n) > uint64(len(p)/4) || uint64(n) > uint64(budget)+1 {
			return fail(fmt.Errorf("WKB ring extent/budget"))
		}
		for i := uint32(0); i < n; i++ {
			j, e := count()
			if e != nil {
				return fail(e)
			}
			if e = coords(j); e != nil {
				return fail(e)
			}
		}
	}
	if len(p) != 0 {
		return fail(fmt.Errorf("trailing WKB bytes"))
	}
	return code, out, nil
}
