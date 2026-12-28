package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
)

type box struct {
	Mask   uint8
	Lo, Hi [4]float64
}

func (b *box) add(i int, v float64) error {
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
func parse(p []byte, budget int) (uint32, box, error) {
	var out box
	fail := func(e error) (uint32, box, error) { return 0, box{}, e }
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
		if uint64(n) > uint64(len(p)/4) || uint64(n) > uint64(budget+1) {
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
func main() {
	p, e := os.ReadFile(os.Args[1])
	if e != nil {
		panic(e)
	}
	o, e := os.ReadFile(os.Args[2])
	if e != nil {
		panic(e)
	}
	var want []struct {
		ID   int
		Kind *uint32
		Box  []float64
	}
	if e = json.Unmarshal(o, &want); e != nil {
		panic(e)
	}
	n := 0
	for len(p) > 0 {
		if len(p) < 8 {
			panic("frame")
		}
		id, k := binary.LittleEndian.Uint32(p), int32(binary.LittleEndian.Uint32(p[4:]))
		p = p[8:]
		if int(id) != n {
			panic("ordinal")
		}
		z := want[n]
		if k == -1 {
			if z.Kind != nil {
				panic("null")
			}
		} else {
			if k < 0 || int(k) > len(p) {
				panic("frame extent")
			}
			raw := p[:k]
			p = p[k:]
			kind, b, e := parse(raw, 100000)
			if e != nil {
				panic(e)
			}
			if z.Kind == nil || kind != *z.Kind {
				panic("kind")
			}
			var got []float64
			if b.Mask&3 == 3 {
				got = []float64{b.Lo[0], b.Lo[1], b.Hi[0], b.Hi[1]}
			}
			if !reflect.DeepEqual(got, z.Box) {
				panic(fmt.Sprintf("box %d %v %v", n, got, z.Box))
			}
			if _, _, e = parse(raw, 0); e == nil && b.Mask != 0 {
				panic("coordinate budget")
			}
			if _, _, e = parse(append(append([]byte(nil), raw...), 0), 100000); e == nil {
				panic("trailing")
			}
		}
		n++
	}
	if n != len(want) {
		panic("count")
	}
	fmt.Printf("actual WKB geometry envelopes exact=%d, null, empty, endian, coordinate budget/trailing\n", n)
	// Independent dimension source and aggregated expected group masks.
	p, e = os.ReadFile(os.Args[3])
	if e != nil {
		panic(e)
	}
	o, e = os.ReadFile(os.Args[4])
	if e != nil {
		panic(e)
	}
	var groups []struct {
		Bounds      map[string]*float64
		Types       []uint32
		Null, Empty int
	}
	if e = json.Unmarshal(o, &groups); e != nil {
		panic(e)
	}
	n = 0
	for gi, z := range groups {
		var all box
		types := map[uint32]bool{}
		null, empty := 0, 0
		for i := 0; i < 32; i++ {
			if len(p) < 8 {
				panic("dim frame")
			}
			id, k := binary.LittleEndian.Uint32(p), int32(binary.LittleEndian.Uint32(p[4:]))
			p = p[8:]
			if int(id) != n {
				panic("dim ordinal")
			}
			n++
			if k == -1 {
				null++
				continue
			}
			if k < 0 || int(k) > len(p) {
				panic("dim extent")
			}
			kind, b, e := parse(p[:k], 100000)
			if e != nil {
				panic(e)
			}
			p = p[k:]
			types[kind] = true
			if b.Mask == 0 {
				empty++
			}
			for j := 0; j < 4; j++ {
				if b.Mask&(1<<uint(j)) != 0 {
					if e = all.add(j, b.Lo[j]); e != nil {
						panic(e)
					}
					if e = all.add(j, b.Hi[j]); e != nil {
						panic(e)
					}
				}
			}
		}
		if null != z.Null || empty != z.Empty || len(types) != len(z.Types) {
			panic("actual dimensions/counts")
		}
		for _, k := range z.Types {
			if !types[k] {
				panic("type")
			}
		}
		for j, c := range []string{"x", "y", "z", "m"} {
			lo, hi := z.Bounds[c+"min"], z.Bounds[c+"max"]
			if lo == nil || hi == nil {
				if all.Mask&(1<<uint(j)) != 0 {
					panic("missing dimension")
				}
			} else if all.Mask&(1<<uint(j)) == 0 || all.Lo[j] != *lo || all.Hi[j] != *hi {
				panic(fmt.Sprintf("dimension %d %s", gi, c))
			}
		}
	}
	if n != 256 || len(p) != 0 {
		panic("dimension count")
	}
	fmt.Printf("actual WKB XYZ/XYM/XYZM dimensions exact=%d across %d groups\n", n, len(groups))
}
