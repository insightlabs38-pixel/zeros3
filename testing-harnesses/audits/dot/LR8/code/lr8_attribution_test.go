package main

import (
	"fmt"
	"testing"
)

type lr8Key struct {
	h [32]byte
	n uint32
}

type lr8Pos struct {
	at, n int
}

func lr8Positions(v []lr8Ref) map[lr8Key]lr8Pos {
	p := make(map[lr8Key]lr8Pos, len(v))
	for i, r := range v {
		k := lr8Key{r.h, r.n}
		x := p[k]
		x.at, x.n = i, x.n+1
		p[k] = x
	}
	return p
}

// Probe conservative overlap using only uniquely matched rows. Duplicates
// break runs rather than being assigned arbitrary predecessor positions.
func TestLR8ReuseRoom(t *testing.T) {
	fmt.Println("ROOM,family,newRev,newRows,uniqueMatching,longestRun,rowsInRuns256,rowsInRuns512,rowsInRuns768")
	for _, name := range []string{"go", "python", "kube"} {
		prev := lr8Read(t, name+"-0")
		for rev := 1; rev <= 2; rev++ {
			next := lr8Read(t, fmt.Sprintf("%s-%d", name, rev))
			a, b := lr8Positions(prev.ref), lr8Positions(next.ref)
			var run, longest, matches, a256, a512, a768 int
			done := func() {
				longest = max(longest, run)
				if run >= 256 {
					a256 += run
				}
				if run >= 512 {
					a512 += run
				}
				if run >= 768 {
					a768 += run
				}
				run = 0
			}
			prevPos := -2
			for _, r := range next.ref {
				k := lr8Key{r.h, r.n}
				here, there := b[k], a[k]
				if here.n != 1 || there.n != 1 {
					done()
					prevPos = -2
					continue
				}
				matches++
				if there.at != prevPos+1 {
					done()
				}
				run++
				prevPos = there.at
			}
			done()
			fmt.Printf("ROOM,%s,%d,%d,%d,%d,%d,%d,%d\n", name, rev, len(next.ref), matches, longest, a256, a512, a768)
			prev = next
		}
	}
}
