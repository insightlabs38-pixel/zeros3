package main

import (
	"fmt"
	"testing"
)

func TestMA3311RecentStaleMatrix(t *testing.T) {
	for _, compact := range []bool{false, true} {

		for w := range 16 {
			n := 3 + w%5
			r := make([]authorityRecent, n)
			for j := w; j < w+n; j++ {
				p := &authReplStep{}
				p.p.plan.unique = []syncChunkDescriptor{{SHA256: fmt.Sprint(j % 5), Length: int64(j)}}
				if j%4 == 0 {
					p.err = fmt.Errorf("failed-%d", j)
				}
				r[j%n] = p.recentWitness()
			}
			for key := range 5 {
				for epoch := w - 2; epoch <= w+n; epoch++ {
					next := &authReplStep{epoch: epoch}
					next.p.missing = map[string]bool{fmt.Sprint(key): true}
					expected := false
					for k := max(w, epoch); k < w+n; k++ {
						if k%4 != 0 && k%5 == key {
							expected = true
						}
					}
					if next.stale(r, w+n) != expected {
						t.Fatal("stale decision changed", compact, w, key, epoch)
					}
				}
			}
		}
		t.Logf("MA3308 exact variant=%t stale ring matrix", compact)
	}
}
