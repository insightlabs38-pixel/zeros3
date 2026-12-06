package main

import (
	"encoding/binary"
	"fmt"
	"math/rand"
	"reflect"
	"runtime"
	"testing"
)

func fixture141(n int) []compactCandidate {
	f := make([]compactCandidate, n)
	for i := range f {
		binary.LittleEndian.PutUint64(f[i].sum[:], uint64(i))
		f[i].size = int64([]int{64, 1024, 8192, 65536, 128 << 10}[i%5])
		f[i].rank = uint32(i % 8)
	}
	return f
}
func planRef141(cands []compactCandidate, target, min int64) (batches [][]compactCandidate, deferred []compactCandidate) {
	var cur []compactCandidate
	var curBytes int64
	for _, c := range cands {
		cur = append(cur, c)
		curBytes += c.size + packRecordHeaderSize
		if curBytes >= target {
			batches = append(batches, cur)
			cur, curBytes = nil, 0
		}
	}
	switch {
	case len(cur) == 0:
	case curBytes >= min:
		batches = append(batches, cur)
	case len(batches) > 0:
		batches[len(batches)-1] = append(batches[len(batches)-1], cur...)
	default:
		deferred = cur
	}
	return batches, deferred
}
func TestMA141PlanEquivalence(t *testing.T) {
	r := rand.New(rand.NewSource(310141))
	for i := 0; i < 8000; i++ {
		f := fixture141(r.Intn(200))
		for j := range f {
			if i%17 == 0 {
				f[j].size = int64(r.Intn(97872))
			}
		}
		target, min := int64(r.Intn(2<<20)), int64(r.Intn(4<<20))
		a, b := planRef141(f, target, min)
		got, tail := planPackBatches(f, target, min)
		if !reflect.DeepEqual(a, got) || !reflect.DeepEqual(b, tail) {
			t.Fatal("plan bytes or order changed", i)
		}
		for k, v := range got {
			if k+1 < len(got) && len(got[k+1]) > 0 {
				next := got[k+1][0]
				g := append(v, compactCandidate{})
				if len(g) != len(v)+1 || got[k+1][0] != next {
					t.Fatal("appending jumped batch boundary", i, k)
				}
			}
		}
	}
}

var plan141Sink [][]compactCandidate
var plan141Tail []compactCandidate

func BenchmarkMA141Planner(b *testing.B) {
	for _, n := range []int{4096, 262144} {
		f := fixture141(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				plan141Sink, plan141Tail = planPackBatches(f, 64<<20, 4<<20)
			}
			runtime.KeepAlive(f)
		})
	}
}
