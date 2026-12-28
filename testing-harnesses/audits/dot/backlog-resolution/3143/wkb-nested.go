package main

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
)

type envelope struct {
	mask   uint8
	lo, hi [4]float64
}

func (b *envelope) add(axis int, x float64) error {
	if math.IsNaN(x) {
		return nil
	}
	if math.IsInf(x, 0) {
		return fmt.Errorf("nonfinite WKB coordinate")
	}
	m := uint8(1) << uint(axis)
	if b.mask&m == 0 {
		b.mask |= m
		b.lo[axis], b.hi[axis] = x, x
		return nil
	}
	if x < b.lo[axis] || x == 0 && b.lo[axis] == 0 && math.Signbit(x) {
		b.lo[axis] = x
	}
	if x > b.hi[axis] || x == 0 && b.hi[axis] == 0 && !math.Signbit(x) {
		b.hi[axis] = x
	}
	return nil
}

type wkbCursor struct {
	p                           []byte
	nodes, coords, rings, depth int
	box                         envelope
}

func (c *wkbCursor) take(n int) ([]byte, error) {
	if n < 0 || n > len(c.p) {
		return nil, io.ErrUnexpectedEOF
	}
	v := c.p[:n]
	c.p = c.p[n:]
	return v, nil
}
func (c *wkbCursor) geometry(depth int, expected, dimension uint32) (uint32, error) {
	if depth > c.depth || c.nodes == 0 {
		return 0, fmt.Errorf("WKB node/depth budget")
	}
	c.nodes--
	h, e := c.take(5)
	if e != nil {
		return 0, e
	}
	var o binary.ByteOrder
	switch h[0] {
	case 0:
		o = binary.BigEndian
	case 1:
		o = binary.LittleEndian
	default:
		return 0, fmt.Errorf("WKB endian")
	}
	code := o.Uint32(h[1:])
	kind, dim := code%1000, code/1000
	if dim > 3 || kind < 1 || kind > 7 || expected != 0 && (kind != expected || dim != dimension) {
		return 0, fmt.Errorf("unsupported WKB type/dimension")
	}
	axes := [4]int{0, 1, 2, 3}
	nAxes := 2
	if dim == 1 || dim == 3 {
		nAxes = 3
	}
	if dim == 2 {
		axes[2] = 3
		nAxes = 3
	}
	if dim == 3 {
		nAxes = 4
	}
	count := func() (uint32, error) {
		p, e := c.take(4)
		if e != nil {
			return 0, e
		}
		return o.Uint32(p), nil
	}
	points := func(n uint32) error {
		if uint64(n) > uint64(c.coords) || uint64(n) > uint64(len(c.p)/(8*nAxes)) {
			return fmt.Errorf("WKB point budget/extent")
		}
		c.coords -= int(n)
		for i := uint32(0); i < n; i++ {
			for j := 0; j < nAxes; j++ {
				p, e := c.take(8)
				if e != nil {
					return e
				}
				if e = c.box.add(axes[j], math.Float64frombits(o.Uint64(p))); e != nil {
					return e
				}
			}
		}
		return nil
	}
	switch kind {
	case 1:
		if e = points(1); e != nil {
			return 0, e
		}
	case 2:
		n, e := count()
		if e != nil {
			return 0, e
		}
		if e = points(n); e != nil {
			return 0, e
		}
	case 3:
		n, e := count()
		if e != nil {
			return 0, e
		}
		if uint64(n) > uint64(c.rings) || uint64(n) > uint64(len(c.p)/4) {
			return 0, fmt.Errorf("WKB ring budget/extent")
		}
		c.rings -= int(n)
		for i := uint32(0); i < n; i++ {
			k, e := count()
			if e != nil {
				return 0, e
			}
			if e = points(k); e != nil {
				return 0, e
			}
		}
	default:
		n, e := count()
		if e != nil {
			return 0, e
		}
		if uint64(n) > uint64(c.nodes) || uint64(n) > uint64(len(c.p)/5) {
			return 0, fmt.Errorf("WKB child budget/extent")
		}
		child := uint32(0)
		if kind < 7 {
			child = kind - 3
		}
		for i := uint32(0); i < n; i++ {
			if _, e = c.geometry(depth+1, child, dim); e != nil {
				return 0, e
			}
		}
	}
	return code, nil
}
func parse(p []byte, nodes, coords, rings, depth int) (uint32, envelope, error) {
	var z envelope
	if nodes < 0 || coords < 0 || rings < 0 || depth < 0 {
		return 0, z, fmt.Errorf("invalid WKB budget")
	}
	c := wkbCursor{p: p, nodes: nodes, coords: coords, rings: rings, depth: depth}
	code, e := c.geometry(0, 0, 0)
	if e != nil {
		return 0, z, e
	}
	if len(c.p) != 0 {
		return 0, z, fmt.Errorf("trailing WKB")
	}
	return code, c.box, nil
}
func main() {
	p, e := os.ReadFile(os.Args[1])
	if e != nil {
		panic(e)
	}
	var rows []struct {
		WKB    string
		Code   uint32
		Lo, Hi [4]*float64
	}
	if e = json.Unmarshal(p, &rows); e != nil {
		panic(e)
	}
	for i, x := range rows {
		b, e := hex.DecodeString(x.WKB)
		if e != nil {
			panic(e)
		}
		code, g, e := parse(b, 1000, 10000, 1000, 32)
		if e != nil || code != x.Code {
			panic(fmt.Sprintf("actual nested %d %v", i, e))
		}
		for j := 0; j < 4; j++ {
			if x.Lo[j] == nil || x.Hi[j] == nil {
				if g.mask&(1<<uint(j)) != 0 {
					panic("unexpected dimension")
				}
			} else if g.mask&(1<<uint(j)) == 0 || g.lo[j] != *x.Lo[j] || g.hi[j] != *x.Hi[j] {
				panic("coordinate bound")
			}
		}
		if g.mask != 0 {
			if _, _, e = parse(b, 1, 10000, 1000, 32); e == nil {
				panic("child node budget")
			}
			if _, _, e = parse(b, 1000, 10000, 1000, 0); e == nil {
				panic("depth budget")
			}
			if _, _, e = parse(b, 1000, 0, 1000, 32); e == nil {
				panic("coordinate budget")
			}
		}
		if _, _, e = parse(append(append([]byte(nil), b...), 0), 1000, 10000, 1000, 32); e == nil {
			panic("trailing bytes")
		}
	}
	fmt.Printf("actual complex nested/multipart ISO WKB envelopes exact=%d, outer types and optional axes; bounded node/depth/coordinate controls\n", len(rows))
}
