package main

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"slices"
	"testing"
)

type zipRestartRow1592 struct {
	ordinal, pos int32
	out, plain   int64
}
type zipSparse1592 struct {
	table []byte
	heads []zipRestartRow1592
	count int
}

func zipVar1592(t []byte, p *int) (int64, error) {
	if *p < 0 || *p >= len(t) {
		return 0, io.ErrUnexpectedEOF
	}
	v, n := binary.Uvarint(t[*p:])
	if n <= 0 || v > math.MaxInt64 {
		return 0, fmt.Errorf("invalid verified varint")
	}
	*p += n
	return int64(v), nil
}
func zipTake1592(t []byte, p *int, n int64) ([]byte, error) {
	if n < 0 || *p < 0 || *p > len(t) || n > int64(len(t)-*p) {
		return nil, io.ErrUnexpectedEOF
	}
	a := t[*p : *p+int(n)]
	*p += int(n)
	return a, nil
}
func zipScan1592(t []byte, p *int, out, plain int64) (zipSeg, error) {
	tag, e := zipTake1592(t, p, 1)
	if e != nil {
		return zipSeg{}, e
	}
	s := zipSeg{kind: tag[0], out: out, plain: plain}
	switch s.kind {
	case zipSegRaw:
		n, e := zipVar1592(t, p)
		if e != nil {
			return s, e
		}
		s.outLen = n
		s.raw, e = zipTake1592(t, p, n)
		if e != nil {
			return s, e
		}
	case zipSegStored:
		n, e := zipVar1592(t, p)
		if e != nil {
			return s, e
		}
		s.outLen, s.plainLen = n, n
	case zipSegDeflate, zipSegDeflateIdx:
		pl, e := zipVar1592(t, p)
		if e != nil {
			return s, e
		}
		cl, e := zipVar1592(t, p)
		if e != nil {
			return s, e
		}
		sl, e := zipVar1592(t, p)
		if e != nil {
			return s, e
		}
		s.outLen, s.plainLen = cl, pl
		s.skel, e = zipTake1592(t, p, sl)
		if e != nil {
			return s, e
		}
		nu, e := zipVar1592(t, p)
		if e != nil || nu > int64(len(t)-*p) {
			return s, fmt.Errorf("invalid verified units")
		}
		s.units = make([][]byte, 0, int(nu))
		for range nu {
			n, e := zipVar1592(t, p)
			if e != nil {
				return s, e
			}
			v, e := zipTake1592(t, p, n)
			if e != nil {
				return s, e
			}
			s.units = append(s.units, v)
		}
		if s.kind == zipSegDeflateIdx {
			n, e := zipVar1592(t, p)
			if e != nil {
				return s, e
			}
			s.index, e = zipTake1592(t, p, n)
			if e != nil {
				return s, e
			}
			s.kind = zipSegDeflate
		}
	default:
		return s, fmt.Errorf("invalid verified tag")
	}
	return s, nil
}
func makeSparse1592(t *testing.T, table []byte, validated []zipSeg, stride int) *zipSparse1592 {
	p := 0
	n, e := zipVar1592(table, &p)
	if e != nil || n != int64(len(validated)) {
		t.Fatal("verified table count", e)
	}
	z := &zipSparse1592{table: table, count: int(n), heads: make([]zipRestartRow1592, 0, (int(n)+stride-1)/stride)}
	var out, plain int64
	for i, v := range validated {
		if i%stride == 0 {
			z.heads = append(z.heads, zipRestartRow1592{int32(i), int32(p), out, plain})
		}
		s, e := zipScan1592(table, &p, out, plain)
		if e != nil || !same1592(s, v) {
			t.Fatal("full verified scan projection", i, e)
		}
		out += s.outLen
		plain += s.plainLen
	}
	if p != len(table) {
		t.Fatal("exact verified table consumption")
	}
	return z
}
func (z *zipSparse1592) selected(off, end int64) ([]zipSeg, int, error) {
	i, ok := slices.BinarySearchFunc(z.heads, off, func(h zipRestartRow1592, x int64) int { return cmp.Compare(h.out, x) })
	if !ok {
		i--
	}
	if i < 0 {
		return nil, 0, fmt.Errorf("missing restart")
	}
	h := z.heads[i]
	p, ordinal := int(h.pos), int(h.ordinal)
	out, plain := h.out, h.plain
	var segs []zipSeg
	first := -1
	for ordinal < z.count && out < end {
		s, e := zipScan1592(z.table, &p, out, plain)
		if e != nil {
			return nil, 0, e
		}
		if s.out+s.outLen > off {
			if first < 0 {
				first = ordinal
			}
			segs = append(segs, s)
		}
		out += s.outLen
		plain += s.plainLen
		ordinal++
	}
	if len(segs) == 0 || out < end {
		return nil, 0, fmt.Errorf("missing verified range")
	}
	return segs, first, nil
}
func sparseRead1592(c *repCall, z *zipSparse1592, body io.ReaderAt, off, n int64, w io.Writer) error {
	end := off + n
	segs, first, e := z.selected(off, end)
	if e != nil {
		return e
	}
	if e = c.decodeWork().step(int64(len(segs))); e != nil {
		return e
	}
	last := segs[len(segs)-1]
	p := last.plain + last.plainLen
	if last.kind == zipSegStored && end < last.out+last.outLen {
		p = last.plain + end - last.out
	}
	plain := &zipAhead{ra: body, size: p}
	for i := range segs {
		s := &segs[i]
		if e = zipWrite(c, first+i, s, plain, max(off, s.out)-s.out, min(end, s.out+s.outLen)-s.out, w); e != nil {
			return e
		}
	}
	return nil
}
