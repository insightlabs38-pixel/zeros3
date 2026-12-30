package main

import (
	"encoding/json"
	"math/rand"
	"os"
	"slices"
	"sort"
	"testing"
	"time"
)

func TestSparseBinSortedRanges4109(t *testing.T) {
	var m struct {
		Shift, Depth uint
		Refs         map[string][]uint32
		Cases        []struct {
			Reference  string
			Start, End uint64
			Want       []uint32
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4109/out/witness.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &m); e != nil {
		t.Fatal(e)
	}
	g, e := newBinGeometry4109(m.Shift, m.Depth)
	if e != nil {
		t.Fatal(e)
	}
	var sortedTime, scanTime time.Duration
	var total int
	for _, ids := range m.Refs {
		if e = g.checkSorted(ids); e != nil {
			t.Fatal(e)
		}
	}
	for _, q := range m.Cases {
		ids := m.Refs[q.Reference]
		start := time.Now()
		got, e := g.selectBins(ids, q.Start, q.End, nil)
		sortedTime += time.Since(start)
		if e != nil || !slices.Equal(got, q.Want) {
			t.Fatal(q, e, got)
		}
		start = time.Now()
		old := g.geometricOracle(ids, q.Start, q.End)
		scanTime += time.Since(start)
		if !slices.Equal(got, old) {
			t.Fatal("oracle")
		}
		total += len(got)
	}
	t.Logf("actual CSI scopes=%d bins returned=%d descriptive sorted=%s scan=%s", len(m.Cases), total, sortedTime, scanTime)
	rng := rand.New(rand.NewSource(4109))
	for _, size := range []int{1000, 100000} {
		set := map[uint32]bool{}
		for len(set) < size {
			set[uint32(rng.Int63n(int64(g.limit)))] = true
		}
		ids := make([]uint32, 0, size)
		for k := range set {
			ids = append(ids, k)
		}
		slices.Sort(ids)
		if e = g.checkSorted(ids); e != nil {
			t.Fatal(e)
		}
		type query struct{ a, z uint64 }
		qs := make([]query, 256)
		for i := range qs {
			a := uint64(rng.Int63n(int64(g.capacity)))
			w := uint64(1) << (14 + uint(i%25))
			qs[i] = query{a, min(g.capacity, a+w)}
		}
		qs[0] = query{0, g.capacity}
		for _, q := range qs {
			out, e := g.selectBins(ids, q.a, q.z, nil)
			if e != nil || !slices.Equal(out, g.geometricOracle(ids, q.a, q.z)) {
				t.Fatal("synthetic directory proof", size, q)
			}
		}
		// Price identical reusable output capacity, fixed query sequence, three rotations.
		var ref, srt [3]int64
		dst := make([]uint32, 0, size)
		for i := 0; i < 3; i++ {
			for _, method := range []int{i % 2, 1 - i%2} {
				start := time.Now()
				n := 0
				for _, q := range qs {
					if method == 0 {
						p, e := g.selectBins(ids, q.a, q.z, dst[:0])
						if e != nil {
							t.Fatal(e)
						}
						n += len(p)
					} else {
						n += len(g.geometricOracleInto(ids, q.a, q.z, dst[:0]))
					}
				}
				ns := time.Since(start).Nanoseconds()
				if n == 0 {
					t.Fatal("empty control")
				}
				if method == 0 {
					srt[i] = ns
				} else {
					ref[i] = ns
				}
			}
		}
		sort.Slice(srt[:], func(i, j int) bool { return srt[i] < srt[j] })
		sort.Slice(ref[:], func(i, j int) bool { return ref[i] < ref[j] })
		t.Logf("synthetic directory=%d queries=%d sortedNS=%d scanNS=%d", size, len(qs), srt[1], ref[1])
	}
	if _, e = g.selectBins(nil, 0, g.capacity+1, nil); e == nil {
		t.Fatal("coordinate bound")
	}
	if e = g.checkSorted([]uint32{1, 1}); e == nil {
		t.Fatal("duplicate bin")
	}
}
