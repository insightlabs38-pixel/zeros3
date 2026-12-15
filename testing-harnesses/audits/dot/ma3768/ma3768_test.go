package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"testing"
)

var ma3768On bool

func TestMA3768Pressure(t *testing.T) {
	defer func() { ma3768On = false }()
	n, rounds := 65536, 3
	if os.Getenv("MA3768_RACE") == "1" {
		n, rounds = 8192, 1
	}
	roots := make([]*repRoot, n)
	sigs := make([]repFileSignature, n)
	for i := range roots {
		roots[i] = &repRoot{ManifestUUID: fmt.Sprintf("root/%08x", i)}
		sigs[i] = repFileSignature{ino: uint64(i + 1)}
	}
	rootBytes := int64(n) * 512
	spare := rootBytes / 16
	max := rootBytes + spare
	type piece struct {
		id   [32]byte
		cost int64
	}
	for _, grain := range []int{4, 1024} {
		pieces := make([]piece, grain)
		for i := range pieces {
			binary.LittleEndian.PutUint64(pieces[i].id[:8], uint64(i+1))
			pieces[i].cost = rootBytes / int64(grain)
		}
		for r := 0; r < rounds; r++ {
			arms := []int{0, 1, 2}
			if r%2 != 0 {
				arms = []int{2, 1, 0}
			}
			for _, a := range arms {
				ma3768On = a == 1
				runtime.GC()
				var x, wide, after runtime.MemStats
				runtime.ReadMemStats(&x)
				c := newRepReadCache(max)
				for i, ro := range roots {
					c.putRoot(ro, 0, sigs[i])
				}
				capBefore := cap(c.order)
				runtime.GC()
				runtime.ReadMemStats(&wide)
				for _, p := range pieces {
					c.putDerived(p.id, 1, p.cost)
				}
				runtime.GC()
				runtime.GC()
				runtime.ReadMemStats(&after)
				want := int(spare / 512)
				if len(c.roots) != want || len(c.derived) != grain || c.cost != max || len(c.order) != want+grain {
					t.Fatal("pressure accounting differed")
				}
				for i, q := range roots {
					got := c.getRoot(q.ManifestUUID, sigs[i])
					if i < n-want && got != nil || i >= n-want && got != q {
						t.Fatal("wrong surviving root incarnation")
					}
				}
				for i, q := range c.order[:want] {
					if q.uuid != roots[n-want+i].ManifestUUID {
						t.Fatal("root FIFO order changed")
					}
				}
				for i, q := range c.order[want:] {
					if !q.derived || q.id != pieces[i].id || c.getDerived(q.id) != 1 {
						t.Fatal("derived FIFO order changed")
					}
				}
				t.Logf("MA3768 price pressure=%d r=%d arm=%d live=%d capInitial=%d capVisible=%d debt=%d heapWide=%d heapFinal=%d", grain, r, a, len(c.order), capBefore, cap(c.order), c.frontDebt, int64(wide.HeapAlloc)-int64(x.HeapAlloc), int64(after.HeapAlloc)-int64(x.HeapAlloc))
				runtime.KeepAlive(c)
			}
		}
	}
	t.Log("MA3768 exact: surviving roots, derived entries and ordered tickets match")
}
