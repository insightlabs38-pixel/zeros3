package main

import (
	"context"
	"errors"
	"io"
)

func cdfFusedWindow5301(ctx context.Context, r io.ReaderAt, size int64, version byte, v CDFVariable, lo, hi []int64, maxBytes int64, emit func([]byte) error) error {
	if ctx == nil || r == nil || emit == nil || size < 0 || maxBytes < 0 || len(lo) != len(v.Shape) || len(hi) != len(v.Shape) {
		return cdfErr("window arguments")
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	empty := false
	n := int64(1)
	for i, d := range v.Shape {
		if lo[i] < 0 || hi[i] < lo[i] || hi[i] > d {
			return cdfErr("window bounds")
		}
		if lo[i] == hi[i] {
			empty = true
		}
	}
	if empty {
		return nil
	}
	for i := range lo {
		var e error
		n, e = cdfMul(n, hi[i]-lo[i])
		if e != nil {
			return e
		}
	}
	width, e := cdfTypeSize(v.Type, version)
	if e != nil {
		return e
	}
	total, e := cdfMul(n, width)
	if e != nil {
		return e
	}
	if maxBytes > 0 && total > maxBytes {
		return cdfErr("output budget")
	}
	rank := len(v.Shape)
	strides := make([]int64, rank)
	s := width
	for i := rank - 1; i >= 0; i-- {
		strides[i] = s
		if i > 0 {
			s, e = cdfMul(s, v.Shape[i])
			if e != nil {
				return e
			}
		}
	}
	if v.Record {
		if rank == 0 {
			return cdfErr("record rank")
		}
		strides[0] = v.Stride
	}
	// A contiguous suffix can extend across a selected axis only when the
	// next physical step lands exactly after the current selected suffix.
	// A one-element axis can always join without changing the span.
	suffix := rank
	span := width
	for i := rank - 1; i >= 0; i-- {
		count := hi[i] - lo[i]
		if count > 1 && strides[i] != span {
			break
		}
		span, e = cdfMul(span, count)
		if e != nil {
			return e
		}
		suffix = i
	}
	point := append([]int64(nil), lo...)
	buf := make([]byte, int(min(int64(1<<20), span)))
	for {
		if e = ctx.Err(); e != nil {
			return e
		}
		off, _, e := v.PointExtent(version, point)
		if e != nil {
			return e
		}
		if off > size || span > size-off {
			return cdfErr("window extent")
		}
		for p := int64(0); p < span; {
			if e = ctx.Err(); e != nil {
				return e
			}
			k := int(min(int64(len(buf)), span-p))
			got, x := r.ReadAt(buf[:k], off+p)
			if x != nil || got != k {
				return errors.Join(x, io.ErrUnexpectedEOF)
			}
			if e = emit(buf[:k]); e != nil {
				return e
			}
			p += int64(k)
		}
		i := suffix - 1
		for ; i >= 0; i-- {
			point[i]++
			if point[i] < hi[i] {
				break
			}
			point[i] = lo[i]
		}
		if i < 0 {
			break
		}
	}
	return nil
}
