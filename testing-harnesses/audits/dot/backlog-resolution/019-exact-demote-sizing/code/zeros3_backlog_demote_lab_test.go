//go:build backloglab

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

func BenchmarkBacklogDemote(b *testing.B) {
	for _, n := range []int{8, 128, 4096} {
		for _, shape := range []string{"same-diagonal", "literal", "one-change", "many-change"} {
			b.Run(fmt.Sprintf("%s-%d", shape, n), func(b *testing.B) {
				target := make([]byte, n*64)
				ops := make([]xdOp, 0, 2*n)
				for i := range n {
					at := int64(i * 64)
					if shape == "one-change" && i == n/2 || shape == "many-change" && i%4 == 3 {
						ops = append(ops, xdOp{tpos: at, n: 32, base: 1, off: at}, xdOp{tpos: at + 32, n: 32, base: -1, lit: target[at+32 : at+64]})
					} else if shape == "literal" || i%2 == 1 && shape == "same-diagonal" {
						ops = append(ops, xdOp{tpos: at, n: 64, base: -1, lit: target[at : at+64]})
					} else {
						ops = append(ops, xdOp{tpos: at, n: 64, base: 0, off: at})
					}
				}
				wantChange := shape == "one-change" || shape == "many-change"
				out := xdDemote(ops, target, 0)
				if (out != nil) != wantChange {
					b.Fatal("unexpected result")
				}
				h := sha256.New()
				for _, op := range out {
					h.Write(binary.LittleEndian.AppendUint64(nil, uint64(op.tpos)))
					h.Write(binary.LittleEndian.AppendUint64(nil, uint64(op.n)))
					h.Write(binary.LittleEndian.AppendUint64(nil, uint64(op.base)))
					h.Write(binary.LittleEndian.AppendUint64(nil, uint64(op.off)))
					h.Write(op.lit)
				}
				b.Logf("shape=%s rows=%d digest=%x", shape, len(out), h.Sum(nil))
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					if (xdDemote(ops, target, 0) != nil) != wantChange {
						b.Fatal("changed result")
					}
				}
			})
		}
	}
}
