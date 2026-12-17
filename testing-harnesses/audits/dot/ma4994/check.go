package main

import (
	"encoding/binary"
	"runtime"
	"slices"
	"testing"
)

func idMA4994(n int, size int64) remoteProtID {
	var r remoteProtID
	binary.BigEndian.PutUint64(r.ID[:8], uint64(n))
	r.Size = size
	return r
}
func shapeMA4994(k, n, mode int) [][]remoteProtID {
	out := make([][]remoteProtID, k)
	for j := range k {
		r := make([]remoteProtID, n)
		for i := range n {
			id, z := i, int64(100+i%31)
			switch mode {
			case 1:
				id += j * n // total disjoint ranges
			case 2:
				id = i*k + j // total disjoint interleaved ranges
			case 3:
				if i%21 == 0 {
					id = n + i*k + j
				} // high overlap, many scattered divergences
			case 4:
				z += int64(j) // equal IDs, distinct observed sizes
			case 5:
				if j%3 == 0 {
					id = n + i*k + j
				}
			case 6:
				if i == n-1 && j&1 == 1 {
					id = n + i*k + j
				}
			}
			r[i] = idMA4994(id, z)
		}
		slices.SortFunc(r, cmpProtID)
		out[j] = r
	}
	return out
}
func TestMA4994Exact(t *testing.T) {
	ncase := 0
	for _, k := range []int{0, 1, 2, 3, 8, 31} {
		for _, n := range []int{0, 1, 2, 83, 547} {
			for case_ := range 7 {
				r := shapeMA4994(k, n, case_)
				want := mergeSortedIDs(r)
				for arm := 1; arm <= 3; arm++ {
					got := unionMA4994(r, arm)
					if !slices.Equal(got, want) {
						t.Fatalf("k=%d n=%d shape=%d arm=%d changed exact results", k, n, case_, arm)
					}
				}
				ncase++
			}
		}
	}
	r := [][]remoteProtID{{idMA4994(2, 7)}, nil, {idMA4994(2, 9)}, nil, {idMA4994(2, 7)}}
	for arm := range 4 {
		got := unionMA4994(r, arm)
		if len(got) != 1 || got[0].Size != 7 {
			t.Fatal("earliest row lost")
		}
	}
	t.Logf("MA4994 exact ordered unions %d plus earliest-row and empties", ncase)
}

var unionSinkMA4994 []remoteProtID

func TestMA4994Paired(t *testing.T) {
	for _, shape := range []struct{ k, n, m int }{{2, 64, 1}, {16, 1024, 0}, {16, 1024, 2}, {16, 1024, 3}, {16, 1024, 4}, {16, 1024, 5}, {12, 8192, 0}, {12, 8192, 3}} {
		r := shapeMA4994(shape.k, shape.n, shape.m)
		for round := range 4 {
			for j := range 4 {
				arm := (round + j) % 4
				b := testing.Benchmark(func(b *testing.B) {
					b.ReportAllocs()
					for range b.N {
						unionSinkMA4994 = unionMA4994(r, arm)
					}
				})
				t.Logf("MA4994 k=%d n=%d shape=%d r=%d arm=%d ns=%d allocBytes=%d allocs=%d unique=%d", shape.k, shape.n, shape.m, round, arm, b.NsPerOp(), b.AllocedBytesPerOp(), b.AllocsPerOp(), len(unionSinkMA4994))
			}
		}
	}
}
func TestMA4994Retained(t *testing.T) {
	// Each run is immutable and stays equally live across all arms. Only the
	// returned arrays (including identity aliases back into inputs) are counted.
	for _, s := range []struct {
		m    int
		name string
	}{{0, "unchanged"}, {3, "near"}, {4, "first-size"}, {2, "disjoint"}} {
		r := shapeMA4994(12, 8192, s.m)
		for arm := range 4 {
			inputs := make([][]remoteProtID, 12)
			unionSinkMA4994 = nil
			runtime.GC()
			var m, n runtime.MemStats
			runtime.ReadMemStats(&m)
			for i := range inputs {
				inputs[i] = unionMA4994(r, arm)
			}
			runtime.GC()
			runtime.ReadMemStats(&n)
			t.Logf("MA4994 retained shape=%s arm=%d heap_delta=%d unique=%d runs=%d", s.name, arm, int64(n.HeapAlloc)-int64(m.HeapAlloc), len(inputs[0]), len(inputs))
			runtime.KeepAlive(inputs)
			runtime.KeepAlive(r)
		}
	}
}
