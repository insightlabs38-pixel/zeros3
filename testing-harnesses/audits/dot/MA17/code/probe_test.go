package main

import (
	"bytes"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"
)

func (s *Store) probeReconFamilyMA17(fam []*authRecord, live *liveSet, budget int) (*reconFamily, error) {
	f := &reconFamily{recs: fam, pieces: map[[32]byte]*reconPiece{}}
	var coord int64
	for _, r := range fam {
		var off int64
		for _, p := range r.Pieces {
			if !live.has(p.SHA) {
				return nil, nil
			}
			if _, ok := f.pieces[p.SHA]; !ok {
				rp := &reconPiece{size: p.Len, depth: int(r.Depth), coord: -1, of: r}
				if r.Form == authFormPin {
					rp.coord = coord + off
				}
				f.pieces[p.SHA] = rp
				f.order = append(f.order, p.SHA)
			}
			off += p.Len
		}
		if r.Form == authFormPin {
			coord += r.Size
		}
	}
	var coords []int64
	var seen map[[32]byte]bool
	var sample [4096]byte
	for _, r := range fam {
		if r.Form != authFormDelta {
			continue
		}
		k := int(min(int64(reconProbesPerBody), max(1, r.Size/reconProbeSpacing)))
		if budget -= k; budget < 0 {
			return nil, nil
		}
		first := len(f.probes)
		var prev int64 = -1
		for i := range k {
			off := (int64(i)*2 + 1) * r.Size / int64(2*k)
			n := min(4096, r.Size-off)
			var got [][32]byte
			var mu sync.Mutex
			ctx := s.newAuthCtx()
			ctx.sparse, ctx.cc = true, nil
			ctx.trace = func(kind byte, sha [32]byte, _, _ int64) {
				if kind == 'r' {
					mu.Lock()
					got = append(got, sha)
					mu.Unlock()
				}
			}
			body, _, err := ctx.body(r.SHA, 0, 1)
			if err == nil {
				_, err = body.ReadAt(sample[:n], off)
			}
			ctx.close()
			if err != nil {
				return nil, err
			}
			f.probes = append(f.probes, got)
			// The probe's anchor is the median base coordinate it read (else the previous probe's).
			cs := coords[:0]
			for _, sha := range got {
				if p := f.pieces[sha]; p != nil && p.coord >= 0 {
					cs = append(cs, p.coord)
				}
			}
			coords = cs
			a := prev
			if len(cs) > 0 {
				slices.Sort(cs)
				a = cs[len(cs)/2]
			}
			prev = a
			if seen == nil {
				seen = map[[32]byte]bool{}
			} else {
				clear(seen)
			}
			for _, sha := range got {
				if p := f.pieces[sha]; p != nil && !seen[sha] {
					seen[sha] = true
					p.reads++
					if a >= 0 {
						p.anchors = append(p.anchors, a)
					}
				}
			}
		}
		for _, part := range r.Pieces {
			if p := f.pieces[part.SHA]; p.of == r {
				p.probesOfBody = len(f.probes) - first
			}
		}
	}
	return f, nil
}

func TestMA17RealProbe(t *testing.T) {
	l := b5Family(t)
	s := l.s
	live := b5Live(t, s)
	shas, e := s.authFiles()
	if e != nil {
		t.Fatal(e)
	}
	slices.SortFunc(shas, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	var fam []*authRecord
	for _, sha := range shas {
		r, e := s.authLoad(sha)
		if e != nil {
			t.Fatal(e)
		}
		if r != nil && (r.Form == authFormPin || r.Form == authFormDelta) {
			fam = append(fam, r)
		}
	}
	old, e := s.probeReconFamily(fam, live, reconMaxProbes)
	if e != nil || old == nil || len(old.probes) == 0 {
		t.Fatal("old fixture", e)
	}
	got, e := s.probeReconFamilyMA17(fam, live, reconMaxProbes)
	if e != nil || !reflect.DeepEqual(old, got) {
		t.Fatalf("native trace changed: err %v", e)
	}
	fmt.Printf("PROBEINFO,%d,%d,%d\n", len(fam), len(old.probes), len(old.pieces))
	for k := range 5 {
		for j := range 2 {
			mode := (k + j) % 2
			m := s.probeReconFamily
			if mode == 1 {
				m = s.probeReconFamilyMA17
			}
			out := testing.Benchmark(func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					f, e := m(fam, live, reconMaxProbes)
					if e != nil || f == nil {
						b.Fatal("probe fixture", e)
					}
				}
			})
			fmt.Printf("PROBE,%d,%d,%d,%d,%d\n", k, mode, out.NsPerOp(), out.AllocedBytesPerOp(), out.AllocsPerOp())
		}
	}
}
