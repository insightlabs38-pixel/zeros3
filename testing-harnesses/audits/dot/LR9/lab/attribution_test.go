package main

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

func TestLR9Oracle(t *testing.T) {
	for _, name := range []string{"dev-2", "go-1", "kube-1", "python-1", "late-skew", "size-blind"} {
		f := lr9Load(t, name)
		batch := f.batch
		cost := make([]int64, len(batch))
		times := make([][5]int64, len(batch))
		c := newCompressor(true)
		var sink int
		for rep := -1; rep < 5; rep++ {
			for i := range batch {
				k := (i + (rep+1)*71) % len(batch)
				p := f.payload[batch[k].sum]
				tick := time.Now()
				out, codec := c.encode(p)
				ns := time.Since(tick).Nanoseconds()
				sink += len(out) + int(codec)
				if rep >= 0 {
					times[k][rep] = ns
				}
			}
		}
		for i := range cost {
			slices.Sort(times[i][:])
			cost[i] = times[i][2]
		}
		for lo, window := 0, 0; lo < len(batch); window++ {
			hi, bytes := lo, int64(0)
			for hi < len(batch) && hi-lo < stageWindowRecords && (hi == lo || bytes+batch[hi].size <= stageWindowBytes) {
				bytes += batch[hi].size
				hi++
			}
			for _, workers := range []int{2, 4} {
				var total, maxCost int64
				for _, v := range cost[lo:hi] {
					total += v
					maxCost = max(maxCost, v)
				}
				lower := max(maxCost, (total+int64(workers)-1)/int64(workers))
				for mode := 0; mode <= 4; mode++ {
					var order [stageWindowRecords]uint8
					for i := range batch[lo:hi] {
						order[i] = uint8(i)
					}
					if mode == 4 {
						slices.SortFunc(order[:hi-lo], func(a, b uint8) int {
							if ca, cb := cost[lo+int(a)], cost[lo+int(b)]; ca > cb {
								return -1
							} else if ca < cb {
								return 1
							}
							return int(a) - int(b)
						})
					} else {
						lr9Order(batch[lo:hi], workers, mode, &order)
					}
					var done [4]int64
					for _, k := range order[:hi-lo] {
						next := 0
						for w := 1; w < workers; w++ {
							if done[w] < done[next] {
								next = w
							}
						}
						done[next] += cost[lo+int(k)]
					}
					fmt.Printf("ORACLE,%s,%d,%d,%d,%d,%d,%d\n", name, workers, window, mode, hi-lo, lower, slices.Max(done[:workers]))
				}
			}
			lo = hi
		}
		if sink == 0 {
			t.Fatal("codec not executed")
		}
	}
}
