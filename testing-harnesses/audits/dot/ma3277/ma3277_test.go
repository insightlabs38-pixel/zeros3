package main

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

type ma3277Job struct {
	sha [32]byte
	rec *authRecord
}

func ma3277Digest(x int) (d [32]byte)               { binary.LittleEndian.PutUint64(d[:], uint64(x)); return }
func ma3277Key(j ma3277Job) ([32]byte, *authRecord) { return j.sha, j.rec }
func ma3277Fixture(n, seed int, shape string) []ma3277Job {
	r := rand.New(rand.NewPCG(uint64(seed), uint64(n)))
	jobs := make([]ma3277Job, n)
	empty := &authRecord{}
	for i := range jobs {
		j := &jobs[i]
		j.sha, j.rec = ma3277Digest(i), empty
		if i%23 == 0 {
			j.rec = nil
		}
		base := []int(nil)
		switch shape {
		case "flat":
		case "sparse":
			if i%257 == 0 {
				base = []int{max(0, i-1)}
			}
		case "wide":
			if i > 0 {
				base = []int{0}
			}
		case "layered":
			if i%4 > 1 {
				base = []int{i - 1, i - 2, i - 2}
			}
		case "no-live":
			base = []int{n + 5}
		case "mixed":
			if r.IntN(7) == 0 {
				j.sha = ma3277Digest(max(0, i-1))
			}
			if r.IntN(4) == 0 {
				for range r.IntN(12) + 1 {
					base = append(base, r.IntN(n+4))
				}
			}
		}
		if len(base) == 0 {
			continue
		}
		j.rec = &authRecord{Bases: make([]xdBaseRef, len(base))}
		for k, b := range base {
			j.rec.Bases[k].SHA = ma3277Digest(b)
		}
	}
	return jobs
}

var ma3277Keep []int

func TestMA3277OrderExact(t *testing.T) {
	count := 0
	for _, n := range []int{0, 1, 2, 31, 999, 16384} {
		for _, shape := range []string{"flat", "sparse", "wide", "layered", "no-live", "mixed"} {
			for seed := 0; seed < 5; seed++ {
				jobs := ma3277Fixture(n, seed, shape)
				if n > 2 && shape == "mixed" && seed == 0 {
					for i := range jobs {
						jobs[i].rec = &authRecord{Bases: []xdBaseRef{{SHA: jobs[(i+1)%n].sha}, {SHA: jobs[i].sha}}}
					}
				}
				want := bodyProofOrder(jobs, ma3277Key)
				for _, v := range []bool{false, true} {
					got := ma3277Order(jobs, ma3277Key, v)
					if len(got) != n || !slices.Equal(want, got) {
						t.Fatalf("n=%d seed=%d shape=%s selective=%v", n, seed, shape, v)
					}
					count++
				}
			}
		}
	}
	t.Run("stock owner graph", TestDF97BodyProofOrder)
	t.Logf("MA3277 exact orders=%d", count)
}
func BenchmarkMA3277ProofOrder(b *testing.B) {
	for _, n := range []int{65536, 262144} {
		for _, shape := range []string{"sparse", "wide", "layered", "no-live", "mixed"} {
			jobs := ma3277Fixture(n, 9, shape)
			for arm := 0; arm < 4; arm++ {
				b.Run(fmt.Sprintf("%d/%s/arm%d", n, shape, arm), func(b *testing.B) {
					b.ReportAllocs()
					for range b.N {
						if arm == 0 || arm == 3 {
							ma3277Keep = bodyProofOrder(jobs, ma3277Key)
						} else {
							ma3277Keep = ma3277Order(jobs, ma3277Key, arm == 2)
						}
					}
				})
			}
		}
	}
}
