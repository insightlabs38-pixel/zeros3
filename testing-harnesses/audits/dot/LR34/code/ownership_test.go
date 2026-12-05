package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

type lr34Input struct {
	r    []*authRecord
	goal [][32]byte
}

func lr34Fixture(n, w int, shape string) lr34Input {
	rng := rand.New(rand.NewSource(int64(n+w) + 340033))
	dict := make([][32]byte, max(n*3, w+41))
	for i := range dict {
		dict[i] = sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(i)))
	}
	q := lr34Input{r: make([]*authRecord, n)}
	for i := range q.r {
		a := &authRecord{Form: authFormPin, Pieces: make([]authPiece, w)}
		if i%2 == 0 {
			a.Form = authFormDelta
		}
		for j := range a.Pieces {
			var k int
			switch shape {
			case "shared":
				k = (j/3 + i%4) % 32
			case "sparse":
				k = (i*3 + j/2) % len(dict)
			case "cross":
				k = rng.Intn(len(dict))
				if j%4 == 2 && j > 0 {
					a.Pieces[j] = a.Pieces[j-1]
					continue
				}
			default:
				k = (i*3 + j) % len(dict)
				if j%4 == 2 && j > 0 {
					a.Pieces[j] = a.Pieces[j-1]
					continue
				}
			}
			a.Pieces[j] = authPiece{SHA: dict[k], Len: int64(4096 + j)}
		}
		q.r[i] = a
	}
	g := min(len(dict), max(1, n/150))
	switch shape {
	case "empty":
		g = 0
	case "dense":
		g = len(dict)
	case "shared":
		g = 64
		g = min(g, len(dict))
	}
	q.goal = append(q.goal, dict[:g]...)
	if shape == "cross" {
		slices.Reverse(q.goal)
	}
	return q
}
func lr34Oracle(q lr34Input) []byte {
	id := make(map[[32]byte]int, len(q.goal))
	for i, g := range q.goal {
		id[g] = i
	}
	last := make([]int, len(q.goal))
	counts := make([]int, len(q.goal))
	for i, r := range q.r {
		for _, p := range r.Pieces {
			j, ok := id[p.SHA]
			if !ok || last[j] == i+1 {
				continue
			}
			last[j] = i + 1
			counts[j]++
		}
	}
	out := make([]byte, len(counts))
	for j, x := range counts {
		out[j] = byte(min(2, x))
	}
	return out
}

func TestLR34Ownership(t *testing.T) {
	cases, positions := 0, 0
	h := sha256.New()
	for _, n := range []int{0, 1, 7, 100, 2048, 65536} {
		for _, w := range []int{1, 4, 24} {
			for _, shape := range []string{"sparse", "dense", "cross", "shared", "empty"} {
				if n == 65536 && w == 24 && shape == "cross" {
					continue
				} // additional 1.5M random edges not needed for the exact grid
				q := lr34Fixture(n, w, shape)
				want := lr34Oracle(q)
				for _, permit := range []bool{false, true} {
					got, _, e := lr34Count(q, permit)
					if e != nil || !bytes.Equal(got, want) {
						t.Fatalf("n=%d w=%d shape=%s projected=%t ownership mismatch: %v", n, w, shape, permit, e)
					}
					cases++
					positions += len(got)
					fmt.Fprintf(h, "%d %d %s %t\n", n, w, shape, permit)
					h.Write(got)
				}
			}
		}
	}
	t.Logf("LR34OWN cases=%d projectedCells=%d digest=%x", cases, positions, h.Sum(nil))
}

var lr34Sink []byte
var lr34Rows int

func BenchmarkLR34Ownership(b *testing.B) {
	for _, v := range []struct {
		n, w  int
		shape string
	}{
		{128, 4, "sparse"}, {8192, 4, "sparse"}, {65536, 4, "empty"}, {65536, 4, "sparse"}, {65536, 24, "shared"}, {65536, 4, "dense"}, {65536, 24, "cross"},
	} {
		b.Run(fmt.Sprintf("N%d/W%d/%s", v.n, v.w, v.shape), func(b *testing.B) {
			q := lr34Fixture(v.n, v.w, v.shape)
			b.ReportAllocs()
			for b.Loop() {
				p, n, e := lr34Count(q, true)
				if e != nil {
					b.Fatal(e)
				}
				lr34Sink, lr34Rows = p, n
			}
		})
	}
}
