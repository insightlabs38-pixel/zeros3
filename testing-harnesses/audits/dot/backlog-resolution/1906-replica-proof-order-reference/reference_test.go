package main

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestOrderedProofReference1906(t *testing.T) {
	rng := rand.New(rand.NewPCG(1906, 211))
	mk := func(g, prev uint64) ReplicaProof {
		return ReplicaProof{Generation: g, Commitment: fmt.Sprintf("row-%d", g), At: time.Unix(int64(g)*60, 0), Since: prev, Chunks: int64(g), Bytes: int64(g) * 65536}
	}
	for k := 0; k < 250; k++ {
		start := make([]ReplicaProof, rng.IntN(256))
		for i := range start {
			start[i] = mk(uint64(rng.IntN(512)), uint64(rng.IntN(128)))
		}
		if k%2 == 0 {
			slices.SortStableFunc(start, func(a, b ReplicaProof) int {
				if a.Generation < b.Generation {
					return -1
				}
				if a.Generation > b.Generation {
					return 1
				}
				return 0
			})
		}
		a := replicaRecord{Proofs: slices.Clone(start)}
		b := orderedProofs{replicaRecord: replicaRecord{Proofs: slices.Clone(start)}, ordered: k%2 == 0}
		for j := 0; j < 100; j++ {
			x := mk(uint64(rng.IntN(1024)), uint64(rng.IntN(1024)))
			y := x
			a.add(&x)
			orderedProofAdd(&b, &y)
			if !reflect.DeepEqual(a.Proofs, b.Proofs) || x != y {
				t.Fatal("proof ordering and prior receipt", k, j)
			}
		}
	}
	cpu := func() int64 {
		var u syscall.Rusage
		_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)
		return u.Utime.Nano() + u.Stime.Nano()
	}
	for _, n := range []int{256, 2048, 16384} {
		for _, mode := range []int{0, 1, 2} {
			initial := make([]ReplicaProof, n)
			for i := range initial {
				initial[i] = mk(uint64(i+1), uint64(i))
			}
			work := make([]ReplicaProof, 256)
			for j := range work {
				g := uint64(n + j + 1)
				if mode == 1 {
					g = uint64((j*31)%n + 1)
				}
				if mode == 2 && j%2 == 0 {
					g = uint64((j*37)%n + 1)
				}
				work[j] = mk(g, g-1)
			}
			for p := 0; p < 5; p++ {
				var result [2][]ReplicaProof
				for arm := 0; arm < 2; arm++ {
					old := (p+arm)%2 == 0
					r := orderedProofs{replicaRecord: replicaRecord{Proofs: append(make([]ReplicaProof, 0, n+len(work)), initial...)}, ordered: true}
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					c := cpu()
					start := time.Now()
					for _, q := range work {
						if old {
							r.replicaRecord.add(&q)
						} else {
							orderedProofAdd(&r, &q)
						}
					}
					runtime.ReadMemStats(&z)
					t.Logf("size=%d mode=%d pair=%d old=%t wall=%d cpu=%d alloc=%d", n, mode, p, old, time.Since(start).Nanoseconds(), cpu()-c, z.TotalAlloc-a.TotalAlloc)
					idx := 0
					if !old {
						idx = 1
					}
					result[idx] = r.Proofs
				}
				if !reflect.DeepEqual(result[0], result[1]) {
					t.Fatal("batch exact")
				}
			}
		}
	}
}
