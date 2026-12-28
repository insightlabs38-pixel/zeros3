package main

import (
	"context"
	"fmt"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type unitSrc2843 struct {
	src    arraySrc
	off, n int64
}

func (s unitSrc2843) size() int64 { return s.n }
func (s unitSrc2843) readAt(off, n int64) ([]byte, error) {
	if off < 0 || n < 0 || off > s.n || n > s.n-off {
		return nil, errArrayDamaged
	}
	return s.src.readAt(s.off+off, n)
}

type unitFacts2843 struct {
	scalar                              *ArrayNumericFacts
	complex                             *ArrayComplexFacts
	outer, actual, innerFill, outerFill uint64
	bytes                               int64
	chunks, indexes                     int
}

func scanUnits2843(ctx context.Context, s *Store, tree string, gen uint64, region string) (result unitFacts2843, err error) {
	f, err := s.arrayOpen(tree, gen)
	if err != nil {
		return
	}
	defer f.close()
	a, err := f.array("")
	if err != nil {
		return
	}
	sel, err := parseArraySel(region, a.shape, true)
	if err != nil {
		return
	}
	total, err := arrayFactsCount(sel.count)
	if err != nil {
		return
	}
	var scalar *arrayFactsAccum
	var complex *arrayComplexAccum
	if a.dtype.kind == 'c' {
		complex, err = newArrayComplexAccum(a.dtype)
	} else {
		scalar, err = newArrayFactsAccum(a.dtype)
	}
	if err != nil {
		return
	}
	add := func(b []byte, n uint64) error {
		if complex != nil {
			return complex.add(b, n)
		}
		return scalar.add(arrayFactsBits(b), n)
	}
	if total == 0 {
		if complex != nil {
			v := complex.finish()
			result.complex = &v
		} else {
			v := scalar.finish()
			result.scalar = &v
		}
		return
	}
	var visit func(arraySrc, *arrayChain, []int64, []int64) error
	visit = func(src arraySrc, ch *arrayChain, cs, origin []int64) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		_, n, at, step, ok := arrayPart(sel, origin, cs, a.shape)
		if !ok {
			return nil
		}
		if ch.ab.shard == nil {
			raw, e := src.readAt(0, src.size())
			if e != nil {
				return e
			}
			result.bytes += int64(len(raw))
			result.chunks++
			decoded, e := ch.decode(raw, cs, a.dtype)
			if e != nil {
				return e
			}
			count, e := arrayFactsCount(n)
			if e != nil {
				return e
			}
			result.actual += count
			return arrayEach(n, func(_ int64, q []int64) error {
				pos := int64(0)
				for i := range q {
					pos = pos*cs[i] + at[i] + q[i]*step[i]
				}
				lo := pos * int64(a.dtype.size)
				hi := lo + int64(a.dtype.size)
				if lo < 0 || hi > int64(len(decoded)) {
					return errArrayDamaged
				}
				return add(decoded[lo:hi], 1)
			})
		}
		sh := ch.ab.shard
		per := make([]int64, len(cs))
		for i := range cs {
			per[i] = cs[i] / sh.inner[i]
		}
		var st arrayReadStats
		ix, e := a.readShardIndex(src, sh, per, &st)
		if e != nil {
			return e
		}
		result.bytes += st.Bytes
		result.indexes += st.Indexes
		return arrayEach(per, func(j int64, q []int64) error {
			if ix[j*2] == arrayEmpty && ix[j*2+1] == arrayEmpty {
				return nil
			}
			off, n := ix[j*2], ix[j*2+1]
			if off > uint64(src.size()) || n > uint64(src.size())-off {
				return errArrayDamaged
			}
			origin2 := make([]int64, len(origin))
			for i := range q {
				origin2[i] = origin[i] + q[i]*sh.inner[i]
			}
			return visit(unitSrc2843{src, int64(off), int64(n)}, sh.chain, sh.inner, origin2)
		})
	}
	cells, err := f.cells(a)
	if err != nil {
		return
	}
	for _, c := range cells {
		origin := arrayOrigin(c, a.chunk)
		_, n, _, _, ok := arrayPart(sel, origin, a.chunk, a.shape)
		if !ok {
			continue
		}
		src, e := f.open(a.fileOf(c))
		if e != nil {
			err = e
			return
		}
		if src == nil {
			continue
		}
		count, e := arrayFactsCount(n)
		if e != nil {
			err = e
			return
		}
		result.outer += count
		if err = visit(src, a.chain, a.chunk, origin); err != nil {
			return
		}
	}
	if result.actual > result.outer || result.outer > total {
		err = fmt.Errorf("unit coverage")
		return
	}
	result.innerFill = result.outer - result.actual
	result.outerFill = total - result.outer
	if err = add(a.fill, total-result.actual); err != nil {
		return
	}
	if complex != nil {
		v := complex.finish()
		result.complex = &v
	} else {
		v := scalar.finish()
		result.scalar = &v
	}
	return
}

func TestBacklogArrayUnitFactsTraversal2843(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, p := range []struct{ path, region string }{
		{"/tmp/zs-resume/studies/1937/data/t5-shard-edit", ""},
		{"/tmp/zs-resume/studies/1937/data/t5-shard-edit", "7:32100:113,1:32:7"},
		{"/tmp/zs-resume/studies/1937/data/bert-shard-control", ""},
		{"/tmp/zs-resume/studies/2835/fixtures/f64-shard", "1:511:3,2:19:4"},
		{"/tmp/zs-resume/studies/2838/fixtures/c128-shard", ""},
		{"/tmp/zs-resume/studies/2838/fixtures/c128-shard", "1:15:2,1:25:3,2:27:4"},
	} {
		s, e := OpenStore(t.TempDir())
		must(e)
		r, e := s.ArrayImportDir(t.Context(), p.path, "", "")
		must(e)
		for i := 0; i < 3; i++ {
			var direct unitFacts2843
			var native *ArrayFactsResult
			var unitTime, nativeTime time.Duration
			var unitAlloc, nativeAlloc uint64
			for _, ref := range []bool{i%2 == 0, i%2 != 0} {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				if ref {
					direct, e = scanUnits2843(t.Context(), s, r.Tree, r.Generation, p.region)
					must(e)
					unitTime = time.Since(start)
					runtime.ReadMemStats(&b)
					unitAlloc = b.TotalAlloc - a.TotalAlloc
				} else {
					native, e = s.ArrayFacts(t.Context(), r.Tree, r.Generation, "", p.region)
					must(e)
					nativeTime = time.Since(start)
					runtime.ReadMemStats(&b)
					nativeAlloc = b.TotalAlloc - a.TotalAlloc
				}
			}
			if !reflect.DeepEqual(direct.scalar, native.ArrayNumericFacts) || !reflect.DeepEqual(direct.complex, native.Complex) || direct.outer != native.ExaminedElements || direct.outerFill != native.AnalyticalFill || direct.bytes != native.EncodedBytes || direct.chunks != native.Chunks || direct.indexes != native.Indexes {
				t.Fatalf("exact same native traversal %s %s got=%+v native=%+v", p.path, p.region, direct, native)
			}
			t.Logf("%s region=%q repeat=%d actual=%d innerFill=%d outerFill=%d encoded=%d unit=%s/%dB native=%s/%dB", filepath.Base(p.path), p.region, i, direct.actual, direct.innerFill, direct.outerFill, direct.bytes, unitTime, unitAlloc, nativeTime, nativeAlloc)
		}
		deep, e := s.Verify(true)
		must(e)
		if !deep.OK() {
			t.Fatal(deep.Issues)
		}
		must(s.Close())
	}
}
