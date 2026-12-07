package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA281SegmentBatchLookupGeometry(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	recs := make([]segRecord, 4096)
	for i := range recs {
		b := []byte(fmt.Sprintf("layout probe %d", i))
		recs[i] = segRecord{sum: sha256.Sum256(b), data: b}
	}
	if e = s.segs.commit(recs); e != nil {
		t.Fatal(e)
	}
	st := s.packSnap()
	for _, n := range []int{7, 64, 257, 1024} {
		for kind := range 3 {
			in := make([]segRecord, n)
			for i := range in {
				switch kind {
				case 0:
					in[i] = recs[i]
				case 1:
					in[i] = recs[i%8]
				case 2:
					in[i].sum = sha256.Sum256([]byte(fmt.Sprintf("miss %d", i)))
				}
			}
			keyCopies := make([][32]byte, n)
			ptrs := make([]*[32]byte, n)
			ref := make([]*locRec, n)
			out := make([]*locRec, n)
			for i := range in {
				keyCopies[i] = in[i].sum
				ptrs[i] = &in[i].sum
			}
			st.bestMany(keyCopies, ref)
			st.bestManyPtrs281(ptrs, out)
			if !reflect.DeepEqual(ref, out) {
				t.Fatal(n, kind)
			}
			count := 480
			if n > 200 {
				count = 128
			}
			for r := range 9 {
				for q := range 4 {
					mode := (q + r) % 4
					runtime.GC()
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					start := time.Now()
					for range count {
						switch mode {
						case 1:
							var ss [64]*[32]byte
							temp := ss[:0]
							for i := range in {
								temp = append(temp, &in[i].sum)
							}
							st.bestManyPtrs281(temp, out)
						case 2:
							var ss [64][32]byte
							temp := ss[:0]
							var list [64]int
							mapping := list[:0]
							seen := make(map[[32]byte]int)
							for _, v := range in {
								idx, ok := seen[v.sum]
								if !ok {
									idx = len(temp)
									seen[v.sum] = idx
									temp = append(temp, v.sum)
								}
								mapping = append(mapping, idx)
							}
							var got = [64]*locRec{}
							u := got[:0]
							if len(temp) > 64 {
								u = make([]*locRec, len(temp))
							} else {
								u = u[:len(temp)]
							}
							st.bestMany(temp, u)
							for i, j := range mapping {
								out[i] = u[j]
							}
						default:
							var ss [64][32]byte
							temp := ss[:0]
							for _, v := range in {
								temp = append(temp, v.sum)
							}
							st.bestMany(temp, out)
						}
					}
					ms := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&y)
					if !reflect.DeepEqual(ref, out) {
						t.Fatal(n, kind, mode)
					}
					fmt.Printf("MA281 %d %d %d %d %d %d %d\n", n, kind, r, mode, count, y.TotalAlloc-x.TotalAlloc, ms)
				}
			}
		}
	}
}
