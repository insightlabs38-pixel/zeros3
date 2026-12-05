package main

import "testing"

func TestLR43NativePressure(t *testing.T) {
	for _, kind := range []string{"exe", "zip-stored", "gzip"} {
		t.Run(kind, func(t *testing.T) {
			x := l43Open(t, kind)
			w := newWinCache(512 << 10) // exactly two complete windows per shard
			groups := map[*winShard][]int64{}
			var slots []int64
			var first *winShard
			for k := int64(2); (k+1)*winSize <= int64(len(x.raw)); k++ {
				s := w.shard(winKey{x.call.ID, k})
				groups[s] = append(groups[s], k)
				if len(groups[s]) > len(slots) {
					slots, first = groups[s], s
				}
				if len(slots) == 6 {
					break
				}
			}
			if len(slots) < 4 {
				t.Fatalf("need at least four windows in one shard, got %v", slots)
			}
			var q []l43Query
			push := func(k int) { q = append(q, l43Query{slots[k]*winSize + 128, 128}) }
			for round := 0; round < 16; round++ {
				hot := 0
				if round >= 8 {
					hot = len(slots) - 2
				}
				push(hot)
				push(hot + 1)
				if round%2 == 0 {
					cold := 2 + (round/2)%2
					if len(slots) < 6 && hot != 0 {
						cold = round / 2 % 2
					}
					push(cold)
					push(cold)
				}
			}
			b, c, ns := int64(0), int64(0), int64(0)
			for _, p := range q {
				tn, tb, tc := x.read(t, p, w, 1)
				ns += tn
				b += tb
				c += tc
			}
			if first.tot > w.budget/winShards {
				t.Fatal("shard capacity exceeded")
			}
			l43Log(t, map[string]any{"type": "pressure", "kind": kind, "n": len(q), "slot": slots, "body_B": b, "calls": c, "ns": ns, "hits": w.st.hits.Load(), "evictions": w.st.evict.Load(), "misses": w.st.misses.Load(), "resident_B": first.tot})
		})
	}
}
