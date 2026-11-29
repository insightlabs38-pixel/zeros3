//go:build linux

package main

import (
	"fmt"
	"maps"
	"math/rand"
	"os"
	"slices"
	"testing"
)

type df8Arc struct {
	to, reverse int
	remaining   int64
}

// df8MaximumClosure solves the fixed catalog with one candidate per
// frame. Private frame charges are per occurrence. A page is paid once
// regardless of how many activated frames require it.
func df8MaximumClosure(savings, prices []int64, dependencies [][]int) ([]bool, int64) {
	sink, src := len(savings)+len(prices), len(savings)+len(prices)+1
	graph := make([][]df8Arc, src+1)
	edge := func(a, b int, cost int64) {
		graph[a] = append(graph[a], df8Arc{b, len(graph[b]), cost})
		graph[b] = append(graph[b], df8Arc{a, len(graph[a]) - 1, 0})
	}
	var total int64
	for _, saving := range savings {
		total += max(saving, 0)
	}
	for i, saving := range savings {
		if saving <= 0 {
			continue
		}
		edge(src, i, saving)
		for _, page := range dependencies[i] {
			edge(i, len(savings)+page, total+1)
		}
	}
	for i, price := range prices {
		edge(len(savings)+i, sink, price)
	}

	distance, cursor := make([]int, len(graph)), make([]int, len(graph))
	findLevels := func() bool {
		for i := range distance {
			distance[i] = -1
		}
		queue := []int{src}
		distance[src] = 0
		for front := 0; front < len(queue); front++ {
			v := queue[front]
			for _, next := range graph[v] {
				if next.remaining > 0 && distance[next.to] < 0 {
					distance[next.to] = distance[v] + 1
					queue = append(queue, next.to)
				}
			}
		}
		return distance[sink] >= 0
	}

	var push func(int, int64) int64
	push = func(v int, capacity int64) int64 {
		if v == sink {
			return capacity
		}
		for cursor[v] < len(graph[v]) {
			e := &graph[v][cursor[v]]
			if e.remaining > 0 && distance[e.to] == distance[v]+1 {
				amount := push(e.to, min(capacity, e.remaining))
				if amount > 0 {
					e.remaining -= amount
					graph[e.to][e.reverse].remaining += amount
					return amount
				}
			}
			cursor[v]++
		}
		return 0
	}

	var flow int64
	for findLevels() {
		clear(cursor)
		for {
			newFlow := push(src, total+1)
			if newFlow == 0 {
				break
			}
			flow += newFlow
		}
	}
	selected := make([]bool, len(savings))
	for i := range selected {
		selected[i] = distance[i] >= 0
	}
	return selected, total - flow
}

func TestDF8FixedClosureCut(t *testing.T) {
	rng := rand.New(rand.NewSource(208))
	for range 160 {
		gain, cost := make([]int64, 9), make([]int64, 5)
		deps := make([][]int, len(gain))
		for p := range cost {
			cost[p] = int64(rng.Intn(12))
		}
		for i := range gain {
			gain[i] = int64(rng.Intn(18) - 4)
			for p := range cost {
				if rng.Intn(3) == 0 {
					deps[i] = append(deps[i], p)
				}
			}
		}
		value := func(active func(int) bool) int64 {
			var total int64
			pages := make([]bool, len(cost))
			for i, g := range gain {
				if active(i) {
					total += g
					for _, p := range deps[i] {
						pages[p] = true
					}
				}
			}
			for p, used := range pages {
				if used {
					total -= cost[p]
				}
			}
			return total
		}
		best := int64(0)
		for mask := range 1 << len(gain) {
			best = max(best, value(func(i int) bool { return mask&(1<<i) != 0 }))
		}
		selected, got := df8MaximumClosure(gain, cost, deps)
		if got != best || value(func(i int) bool { return selected[i] }) != best {
			t.Fatalf("cut %d does not match exhaustive %d", got, best)
		}
	}
}

// Group the full candidate catalog before selecting frames. This
// prices co-resident unused definitions and avoids granting an
// independent partial-page price to each reference.
func df8SelectFixedPages(c *df8Physical) {
	var saved []int64
	var deps [][]int
	c.used = make([]map[uint32]bool, len(c.plans))
	ids := make([]map[uint32]bool, 0)
	coder := newCompressor(true)
	for i := range c.plans {
		c.used[i] = make(map[uint32]bool)
		for j := range c.plans[i].frames {
			frame := &c.plans[i].frames[j]
			need := make(map[uint32]bool)
			for _, u := range frame.uses {
				df8VisitDefinitions(&c.book, need, u.definition)
			}
			ids = append(ids, need)
			maps.Copy(c.used[i], need)
		}
	}
	df8GroupPages(c)
	prices := make([]int64, len(c.pages))
	for p, page := range c.pages {
		prices[p] = int64(df8Packed(coder, page) + packRecordHeaderSize + packIndexEntrySize)
	}
	at := 0
	var basePrice int64
	for i := range c.plans {
		for j := range c.plans[i].frames {
			f := &c.plans[i].frames[j]
			uses := make(map[int]bool)
			for id := range ids[at] {
				uses[c.locators[id].Page] = true
			}
			pageIDs := slices.Sorted(maps.Keys(uses))
			f.packet = df8Packet(f.uses)
			raw := df8Packed(coder, f.raw)
			alt := df8Packed(coder, f.packet)
			basePrice += int64(raw)
			// Two records with the same frame position and hash fields
			// share those charges. Charge target token header fields
			// conservatively before the final real index is built.
			if len(f.uses) == 0 {
				saved = append(saved, 0)
				c.floatPrice += raw
			} else {
				saved = append(saved, int64(raw-alt-16-2*len(f.phase.Header.CLSyms)))
				c.floatPrice += min(raw, alt)
			}
			deps = append(deps, pageIDs)
			at++
		}
	}
	selected, gain := df8MaximumClosure(saved, prices, deps)
	c.closurePrice = basePrice - gain
	at = 0
	for i := range c.plans {
		clear(c.used[i])
		for j := range c.plans[i].frames {
			f := &c.plans[i].frames[j]
			if !selected[at] {
				f.phase.Raw, f.phase.Header, f.packet = true, repIRBlockMeta{}, f.raw
			} else {
				maps.Copy(c.used[i], ids[at])
			}
			at++
		}
	}
}

func TestDF8DevelopmentClosureCut(t *testing.T) {
	root := os.Getenv("ZEROS3_DF8_DEVELOPMENT")
	if root == "" {
		t.Skip("requires pinned curl and Lua archives")
	}
	fixtures := df8Fixtures(t, "development")
	for _, family := range slices.Sorted(maps.Keys(fixtures)) {
		t.Run(family, func(t *testing.T) {
			var inputs []df8Compressed
			for _, f := range fixtures[family] {
				wire, off, st := f.read(t, root)
				inputs = append(inputs, df8Compressed{wire, off, st})
			}
			for _, count := range []int{2, len(inputs)} {
				for _, lane := range []string{"flat-exact", "factor-relative", "hierarchical", "factor-relative-bit-spans", "hierarchical-bit-spans"} {
					t.Run(fmt.Sprintf("n%d/%s", count, lane), func(t *testing.T) {
						model := df8CatalogPlan(inputs[:count], 128, lane+"-page-cut")
						roots := make([]int, count)
						for j := range roots {
							roots[j] = j
						}
						df8MaterializeCatalog(t, lane+"-page-cut", inputs, &model, roots)
						df8MaterializeCatalog(t, lane+"-page-cut", inputs, &model, roots[count-1:])
					})
				}
			}
		})
	}
}
