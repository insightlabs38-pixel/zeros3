package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sort"
)

type CDFRevisionSpan struct {
	Target, Source, Length int64
	Named                  bool
}
type CDFRevisionPlan struct {
	TargetBytes, NamedBytes, LiteralBytes, ComparedBytes int64
	Spans                                                []CDFRevisionSpan
	Fallback                                             bool
}
type cdfNamedSpan struct{ target, source, length int64 }

func CDFPlanRevision(ctx context.Context, old, new io.ReaderAt, oldSize, newSize, maxHeader int64, maxSpans int) (CDFRevisionPlan, error) {
	var zero CDFRevisionPlan
	if ctx == nil || old == nil || new == nil || oldSize < 0 || newSize < 0 || maxSpans < 1 {
		return zero, cdfErr("revision arguments")
	}
	if e := ctx.Err(); e != nil {
		return zero, e
	}
	a, e := ParseClassicCDF(old, oldSize, maxHeader)
	if e != nil {
		return zero, e
	}
	b, e := ParseClassicCDF(new, newSize, maxHeader)
	if e != nil {
		return zero, e
	}
	p := CDFRevisionPlan{TargetBytes: newSize}
	if newSize == 0 {
		return p, nil
	}
	// Fixed-size candidate spans and header are few; record spans are examined
	// in physical order with adjacent hits merged immediately.
	var candidates []cdfNamedSpan
	if a.HeaderBytes == b.HeaderBytes {
		candidates = append(candidates, cdfNamedSpan{0, 0, b.HeaderBytes})
	}
	oldVars := make(map[string]CDFVariable, len(a.Variables))
	var ar, br []CDFVariable
	for _, v := range a.Variables {
		oldVars[v.Name] = v
		if v.Record {
			ar = append(ar, v)
		}
	}
	equalShape := func(x, y []int64) bool {
		if len(x) != len(y) {
			return false
		}
		for i := range x {
			if x[i] != y[i] {
				return false
			}
		}
		return true
	}
	for _, v := range b.Variables {
		if v.Record {
			br = append(br, v)
			continue
		}
		if w, ok := oldVars[v.Name]; ok && !w.Record && a.Version == b.Version && w.Type == v.Type && equalShape(w.Shape, v.Shape) && w.Raw == v.Raw {
			candidates = append(candidates, cdfNamedSpan{v.Begin, w.Begin, v.Raw})
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].target < candidates[j].target })
	var spans []CDFRevisionSpan
	var cursor int64
	bufA, bufB := make([]byte, 1<<20), make([]byte, 1<<20)
	emit := func(v CDFRevisionSpan) bool {
		if v.Length == 0 {
			return true
		}
		if len(spans) > 0 {
			last := &spans[len(spans)-1]
			if last.Target+last.Length == v.Target && last.Named == v.Named && (!v.Named || last.Source+last.Length == v.Source) {
				last.Length += v.Length
				return true
			}
		}
		if len(spans) == maxSpans {
			return false
		}
		spans = append(spans, v)
		return true
	}
	fallback := func() (CDFRevisionPlan, error) {
		p.Fallback = true
		p.Spans = []CDFRevisionSpan{{Target: 0, Length: newSize}}
		p.NamedBytes = 0
		p.LiteralBytes = newSize
		return p, nil
	}
	check := func(v cdfNamedSpan) (bool, error) {
		if v.length < 0 || v.target < cursor || v.target > newSize || v.length > newSize-v.target || v.source < 0 || v.source > oldSize || v.length > oldSize-v.source {
			return false, cdfErr("revision source range")
		}
		equal := true
		for n := int64(0); n < v.length; {
			if e := ctx.Err(); e != nil {
				return false, e
			}
			k := int(min(int64(len(bufA)), v.length-n))
			na, e := old.ReadAt(bufA[:k], v.source+n)
			if e != nil || na != k {
				return false, errors.Join(e, io.ErrUnexpectedEOF)
			}
			nb, e := new.ReadAt(bufB[:k], v.target+n)
			if e != nil || nb != k {
				return false, errors.Join(e, io.ErrUnexpectedEOF)
			}
			var ce error
			p.ComparedBytes, ce = cdfAdd(p.ComparedBytes, int64(k)*2)
			if ce != nil {
				return false, ce
			}
			if !bytes.Equal(bufA[:k], bufB[:k]) {
				equal = false
				break
			}
			n += int64(k)
		}
		// Mismatched intervals join preceding/following literals without retaining
		// unbounded per-record misses.
		if !emit(CDFRevisionSpan{Target: cursor, Length: v.target - cursor}) {
			return false, nil
		}
		if equal {
			if !emit(CDFRevisionSpan{Target: v.target, Source: v.source, Length: v.length, Named: true}) {
				return false, nil
			}
			p.NamedBytes += v.length
		} else {
			if !emit(CDFRevisionSpan{Target: v.target, Length: v.length}) {
				return false, nil
			}
		}
		cursor = v.target + v.length
		return true, nil
	}
	for _, v := range candidates {
		ok, e := check(v)
		if e != nil {
			return zero, e
		}
		if !ok {
			return fallback()
		}
	}
	// Record arrays are interleaved. Match the physical record layout, not
	// merely the header variable order, before reuse of entire slabs.
	sort.Slice(ar, func(i, j int) bool { return ar[i].Begin < ar[j].Begin })
	sort.Slice(br, func(i, j int) bool { return br[i].Begin < br[j].Begin })
	compatible := a.Version == b.Version && a.RecordStride > 0 && a.RecordStride == b.RecordStride && len(ar) > 0 && len(ar) == len(br)
	if compatible {
		for i, v := range br {
			w := ar[i]
			if v.Name != w.Name || v.Type != w.Type || v.Raw != w.Raw || !equalShape(v.Shape[1:], w.Shape[1:]) || v.Begin-br[0].Begin != w.Begin-ar[0].Begin {
				compatible = false
				break
			}
		}
	}
	if compatible {
		for i := int64(0); i < min(a.Records, b.Records); i++ {
			k, e := cdfMul(i, a.RecordStride)
			if e != nil {
				return zero, e
			}
			os, e := cdfAdd(ar[0].Begin, k)
			if e != nil {
				return zero, e
			}
			ns, e := cdfAdd(br[0].Begin, k)
			if e != nil {
				return zero, e
			}
			n := min(a.RecordStride, oldSize-os, newSize-ns)
			ok, e := check(cdfNamedSpan{ns, os, n})
			if e != nil {
				return zero, e
			}
			if !ok {
				return fallback()
			}
		}
	}
	if !emit(CDFRevisionSpan{Target: cursor, Length: newSize - cursor}) {
		return fallback()
	}
	p.Spans = spans
	p.LiteralBytes = newSize - p.NamedBytes
	return p, nil
}
