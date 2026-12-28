package main

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func (s *Store) arrayFactsBaseline2848(ctx context.Context, tree string, gen uint64, at, region string) (*ArrayFactsResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f, err := s.arrayOpen(tree, gen)
	if err != nil {
		return nil, err
	}
	defer f.close()
	a, err := f.array(at)
	if err != nil {
		return nil, err
	}
	sel, err := parseArraySel(region, a.shape, true)
	if err != nil {
		return nil, err
	}
	total, err := arrayFactsCount(sel.count)
	if err != nil {
		return nil, err
	}
	var acc *arrayFactsAccum
	var complex *arrayComplexAccum
	if a.dtype.kind == 'c' {
		complex, err = newArrayComplexAccum(a.dtype)
	} else {
		acc, err = newArrayFactsAccum(a.dtype)
	}
	if err != nil {
		return nil, err
	}
	add := func(b []byte, n uint64) error {
		if complex != nil {
			return complex.add(b, n)
		}
		return acc.add(arrayFactsBits(b), n)
	}
	out := &ArrayFactsResult{Tree: tree, Generation: f.rd.root.Gen, Commitment: fmt.Sprintf("%x", f.rd.root.Commitment()), Path: a.path, DataType: a.dtype.name, Shape: sel.count, Region: sel.String()}
	finish := func() {
		if complex != nil {
			v := complex.finish()
			out.Complex = &v
		} else {
			v := acc.finish()
			out.ArrayNumericFacts = &v
		}
	}
	if total == 0 {
		finish()
		return out, nil
	}
	// Root file count is a cheap upper bound on any array's real cells.
	// Prefer small exact direct selections, but for sparse or large requests
	// retain the existing actual stored-cell walk.
	limit := max(int64(8), 2*min(int64(256), f.rd.Root().Counts.Files))
	cells, direct := arrayFactsDirectCells(a, sel, limit)
	if direct {
		out.DirectCellLookups = uint64(len(cells))
	} else {
		cells, err = f.cells(a)
		if err != nil {
			return nil, err
		}
	}
	for _, c := range cells {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if direct {
			src, err := f.open(a.fileOf(c))
			if err != nil {
				return nil, err
			}
			if src == nil {
				continue
			}
		}
		origin := arrayOrigin(c, a.chunk)
		_, n, offset, step, ok := arrayPart(sel, origin, a.chunk, a.shape)
		if !ok {
			continue
		}
		start := make([]int64, len(origin))
		for i := range start {
			start[i] = origin[i] + offset[i]
		}
		sub := arraySel{start: start, step: step, count: n}
		b, st, err := f.readSel(a, sub)
		if err != nil {
			return nil, err
		}
		if len(b)%a.dtype.size != 0 {
			return nil, errArrayDamaged
		}
		elements := uint64(len(b) / a.dtype.size)
		want, err := arrayFactsCount(n)
		if err != nil {
			return nil, err
		}
		if elements != want || elements > total-out.ExaminedElements {
			return nil, errArrayDamaged
		}
		for i := 0; i < len(b); i += a.dtype.size {
			if i%(64<<10) == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			if err := add(b[i:i+a.dtype.size], 1); err != nil {
				return nil, err
			}
		}
		out.StoredCells++
		out.ExaminedElements += elements
		if st.Bytes < 0 || out.EncodedBytes > math.MaxInt64-st.Bytes {
			return nil, arrayErr("encoded read count overflow")
		}
		out.EncodedBytes += st.Bytes
		out.Chunks += st.Chunks
		out.Indexes += st.Indexes
	}
	out.AnalyticalFill = total - out.ExaminedElements
	if err := add(a.fill, out.AnalyticalFill); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	finish()
	return out, nil
}

func TestBacklogPairedArrayFactsMemo2848(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	hold := s.maintRun.hold()
	defer hold()
	for _, p := range []struct{ name, path string }{{"base", "/tmp/zs-resume/studies/1937/data/t5-zstd-base"}, {"edit", "/tmp/zs-resume/studies/1937/data/t5-zstd-edit"}, {"shard", "/tmp/zs-resume/studies/1937/data/t5-shard-edit"}, {"complex", "/tmp/zs-resume/studies/2838/fixtures/c128-shard"}} {
		root, e := s.ArrayImportDir(t.Context(), p.path, "", "")
		must(e)
		want, e := s.arrayFactsBaseline2848(t.Context(), root.Tree, root.Generation, "", "")
		must(e)
		for repeat := 0; repeat < 6; repeat++ {
			for arm := 0; arm < 2; arm++ {
				memo := (arm+repeat)%2 == 1
				s.purgeServingCaches()
				s.arrayMemo = arrayFactsMemo{}
				runtime.GC()
				for pass := 0; pass < 4; pass++ {
					runtime.GC()
					var u0, u1 syscall.Rusage
					must(syscall.Getrusage(syscall.RUSAGE_SELF, &u0))
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					at := time.Now()
					var got *ArrayFactsResult
					if memo {
						got, e = s.ArrayFacts(t.Context(), root.Tree, root.Generation, "", "")
					} else {
						got, e = s.arrayFactsBaseline2848(t.Context(), root.Tree, root.Generation, "", "")
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&m1)
					must(syscall.Getrusage(syscall.RUSAGE_SELF, &u1))
					must(e)
					if !reflect.DeepEqual(got.ArrayNumericFacts, want.ArrayNumericFacts) || !reflect.DeepEqual(got.Complex, want.Complex) || got.ExaminedElements != want.ExaminedElements || got.AnalyticalFill != want.AnalyticalFill {
						t.Fatal("exact reference differs", p.name, repeat, arm, pass)
					}
					if memo && pass == 0 && (len(s.arrayMemo.door) != 0 || len(s.arrayMemo.entries) != 0) {
						t.Fatal("first unshared query unexpectedly traversed memo recipes")
					}
					cpu := func(u syscall.Rusage) int64 {
						return (u.Utime.Sec+u.Stime.Sec)*1000000000 + (u.Utime.Usec+u.Stime.Usec)*1000
					}
					t.Logf("paired %s repeat=%d memo=%v pass=%d elapsed_ns=%d allocated=%d hits=%d encoded=%d avoided=%d cpu_ns=%d", p.name, repeat, memo, pass, elapsed.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc, got.MemoHits, got.EncodedBytes, got.MemoEncodedAvoided, cpu(u1)-cpu(u0))
				}
			}
		}
	}
}
