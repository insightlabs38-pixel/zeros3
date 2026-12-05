package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestLR49UnconstrainedProducer(t *testing.T) {
	for _, root := range []string{"LR49_FIT", "LR49_HELD"} {
		hash := sha256.New()
		rows := 0
		last := ""
		for _, x := range lr49NativeFiles(t, root) {
			if x.body == last {
				continue
			}
			last = x.body
			p := lr49ReadNative(t, root, last)
			for _, id := range []int{hcLz4z3PredDefault, hcLz4z3PredContinue, hcLz4z3PredDefault5} {
				for _, a := range []int{1, 8, 96, 128, 4096} {
					v, ok := hcLz4z3PredictBlock(id, p, a)
					if !ok {
						t.Fatalf("no target predict for %s %d/%d", last, id, a)
					}
					diff, _, e := hcLz4z3Decode(v, len(p), hcLz4z3Limits{})
					if e != nil || !bytes.Equal(diff, p) {
						t.Fatalf("unconstrained native forward replay %s %v", last, e)
					}
					fmt.Fprintf(hash, "%s/%d/%d/%d/", last, id, a, len(v))
					_, _ = hash.Write(v)
					rows++
				}
			}
		}
		fmt.Printf("unconstrained source=%s exact_rows=%d sha=%x\n", root, rows, hash.Sum(nil))
	}
}
