package main

import (
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
)

type ma3272Job struct {
	sum [32]byte
	rec *authRecord
}

func ma3272Key(x ma3272Job) ([32]byte, *authRecord) { return x.sum, x.rec }
func ma3272KeyFor(n int) (out [32]byte)             { binary.LittleEndian.PutUint64(out[:], uint64(n)); return }
func ma3272Jobs(n int, shape string) []ma3272Job {
	q := make([]ma3272Job, n)
	pin := &authRecord{}
	for i := range q {
		q[i] = ma3272Job{sum: ma3272KeyFor(i), rec: pin}
		if i%11 == 0 {
			q[i].rec = nil
		}
	}
	if n == 0 {
		return q
	}
	rec := func(base int) *authRecord { return &authRecord{Bases: []xdBaseRef{{SHA: ma3272KeyFor(base)}}} }
	switch shape {
	case "last-declares":
		q[n-1].rec = rec(n + 1)
	case "two-layer":
		for i := 1; i < n; i += 2 {
			q[i].rec = rec(i - 1)
		}
	case "cycle":
		for i := range q {
			q[i].rec = rec((i + 1) % n)
		}
	}
	return q
}
func TestMA3272ProofOrderMatches(t *testing.T) {
	defer ma3272FlatOrder.Store(false)
	for _, size := range []int{0, 1, 31, 1024, 16384} {
		for _, shape := range []string{"flat", "last-declares", "two-layer", "cycle"} {
			jobs := ma3272Jobs(size, shape)
			ma3272FlatOrder.Store(false)
			stock := bodyProofOrder(jobs, ma3272Key)
			ma3272FlatOrder.Store(true)
			next := bodyProofOrder(jobs, ma3272Key)
			if !slices.Equal(stock, next) || len(next) != len(jobs) {
				t.Fatalf("order changed %d %s", size, shape)
			}
		}
	}
	// Reuse the new owner's full order contract, including two bases.
	t.Run("burn-in official graph", TestDF97BodyProofOrder)
	t.Log("MA3272 exact orders=20 plus owner multi-base reference")
}

var ma3272Order []int

func BenchmarkMA3272ProofOrder(b *testing.B) {
	defer ma3272FlatOrder.Store(false)
	for _, n := range []int{1024, 65536, 262144} {
		for _, shape := range []string{"flat", "last-declares", "two-layer"} {
			jobs := ma3272Jobs(n, shape)
			for arm := range 3 {
				b.Run(fmt.Sprintf("%d/%s/arm%d", n, shape, arm), func(b *testing.B) {
					ma3272FlatOrder.Store(arm == 1)
					b.ReportAllocs()
					for range b.N {
						ma3272Order = bodyProofOrder(jobs, ma3272Key)
					}
				})
			}
		}
	}
}
