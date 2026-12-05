package main

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestMA69RestartOracle(t *testing.T) {
	r := rand.New(rand.NewPCG(17959, 43773))
	var checked int
	for x := range 256 {
		size := int64(1 + r.IntN(6*exeBlock))
		if x%17 == 0 {
			size = 7 * exeBlock
		}
		var list [][2]int64
		for at := int64(0); at < size; {
			n := int64(5 + r.IntN(3))
			if at+n > size {
				break
			}
			list = append(list, [2]int64{at, at + n})
			at += n
			if x%17 == 0 {
				at += int64(x % 5)
			} else {
				at += int64(r.IntN(30))
			}
		}
		b := exeRestartRuns{out: make([]uint16, (size+exeBlock-1)/exeBlock)}
		for _, sp := range list {
			b.add(sp[0], sp[1])
		}
		b.flush()
		if v := exeRestarts(list, size); !slices.Equal(v, b.out) {
			t.Fatalf("size %d run %d stock=%v stream=%v", size, x, v, b.out)
		}
		checked += len(b.out)
	}
	t.Logf("checked %d restart offsets across 256 deterministic geometries", checked)
}
