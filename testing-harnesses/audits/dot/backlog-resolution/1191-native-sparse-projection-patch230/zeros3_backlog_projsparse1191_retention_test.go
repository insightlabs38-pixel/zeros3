package main

import (
	"crypto/sha256"
	"fmt"
	"runtime"
	"testing"
)

func TestBacklogProjectionSparse1191Retention(t *testing.T) {
	boundary := sha256.Sum256([]byte("owned-projection-retention1191"))
	for _, n := range []int{256, 2048, 4096} {
		rows := make([]projectionRow, n)
		for i := range rows {
			rows[i] = newProjectionRow(boundary, fmt.Sprintf("entry/%08d", i), sha256.Sum256(fmt.Appendf(nil, "body-%d", i%17)))
		}
		for rot := 0; rot < 3; rot++ {
			for j := 0; j < 2; j++ {
				arm := (rot + j) % 2
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				var keep []*projectionTree
				const count = 12
				for i := 0; i < count; i++ {
					var p *projectionTree
					var e error
					if arm == 0 {
						p, e = newProjectionTreeDense1191(boundary, rows)
					} else {
						p, e = newProjectionTree(boundary, rows)
					}
					if e != nil {
						t.Fatal(e)
					}
					keep = append(keep, p)
				}
				runtime.GC()
				runtime.ReadMemStats(&after)
				runtime.KeepAlive(keep)
				delta := int64(after.HeapAlloc) - int64(before.HeapAlloc)
				t.Logf("retain1191 rows=%d rot=%d arm=%d trees=%d heap_delta=%d per_tree=%d", n, rot, arm, count, delta, delta/count)
			}
		}
	}
}
