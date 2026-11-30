//go:build linux

package main

import (
	"crypto/sha256"
	"math/rand"
	"testing"
)

type df9Record struct {
	id    [32]byte
	bytes int64
}

func df9RecordOf(price *packCompressor, raw []byte) df9Record {
	return df9Record{sha256.Sum256(raw), int64(detachedDeflatePackedPrice(price, raw) + packRecordBytes)}
}

type df9Frame struct {
	root, block   int
	raw, detached df9Record
	pages         []int
	// Local profitability under the unchanged DF8 rule.
	eligible bool
}

type df9Prices struct {
	pages                      bool
	rootPage, translatedHeader int64
}

// df9Closure is exact for fixed packets, nonnegative prices and distinct
// raw vs positive namespaces. Within the positive namespace, pages and
// packets share record activation. A raw record disappears iff all of its
// users switch. The positive rebate node implies every switch in that set.
// Index compression, changed offsets and store allocation are measured
// separately. The prices are not bounds on those physical costs.
func df9Closure(frames []df9Frame, pages []df9Record, policy df9Prices) ([]bool, int64, int64) {
	type rawGroup struct {
		record df9Record
		users  []int
	}
	raw := make(map[[32]byte]int)
	var groups []rawGroup
	var baseline int64
	for i, f := range frames {
		if _, ok := raw[f.raw.id]; !ok {
			raw[f.raw.id] = len(groups)
			groups = append(groups, rawGroup{record: f.raw})
			baseline += f.raw.bytes
		}
		g := &groups[raw[f.raw.id]]
		g.users = append(g.users, i)
	}
	// The existing bipartite closure admits dependencies on cost nodes.
	// Each frame switch is a cost node, including its positive implications.
	// Collapse the implication graph into rebate-to-cost edges by taking
	// the union of all required switches and their charges for each rebate.
	// There is no benefit from selecting a switch that cannot remove any
	// raw record: it only adds nonnegative costs in this declared model.
	var charges []int64
	cost := func(n int64) int {
		id := len(charges)
		charges = append(charges, n)
		return id
	}
	records := make(map[[32]byte]int)
	activate := func(r df9Record) int {
		if id, ok := records[r.id]; ok {
			return id
		}
		id := cost(r.bytes)
		records[r.id] = id
		return id
	}
	type rootPage struct {
		root, page int
	}
	locators := make(map[rootPage]int)
	var savings []int64
	var dependencies, switches [][]int
	for _, g := range groups {
		canSwitch := true
		for _, i := range g.users {
			if !frames[i].eligible {
				canSwitch = false
				break
			}
		}
		if !canSwitch {
			continue
		}
		var deps []int
		for _, i := range g.users {
			f := frames[i]
			deps = append(deps, activate(f.detached))
			if policy.translatedHeader > 0 {
				deps = append(deps, cost(policy.translatedHeader))
			}
			for _, j := range f.pages {
				if policy.pages {
					deps = append(deps, activate(pages[j]))
				}
				if policy.rootPage > 0 {
					key := rootPage{f.root, j}
					id, ok := locators[key]
					if !ok {
						id = cost(policy.rootPage)
						locators[key] = id
					}
					deps = append(deps, id)
				}
			}
		}
		savings = append(savings, g.record.bytes)
		dependencies = append(dependencies, deps)
		switches = append(switches, g.users)
	}
	chosen, saving := df8MaximumClosure(savings, charges, dependencies)
	selected := make([]bool, len(frames))
	for g, yes := range chosen {
		if yes {
			for _, i := range switches[g] {
				selected[i] = true
			}
		}
	}
	return selected, baseline - saving, baseline
}

func TestDF9ClosureExhaustive(t *testing.T) {
	rng := rand.New(rand.NewSource(903881))
	record := func(kind byte, i, n int) df9Record {
		return df9Record{[32]byte{kind, byte(i)}, int64(n)}
	}
	for trial := range 280 {
		raw, detached, pages := make([]df9Record, 6), make([]df9Record, 5), make([]df9Record, 4)
		for i := range raw {
			raw[i] = record(1, i, rng.Intn(16))
		}
		for i := range detached {
			detached[i] = record(2, i, rng.Intn(16))
		}
		for i := range pages {
			pages[i] = record(3, i, rng.Intn(16))
		}
		pages[3] = pages[1]
		policy := df9Prices{pages: trial%3 != 0, rootPage: int64(trial % 4), translatedHeader: int64(trial % 5)}
		frames := make([]df9Frame, trial%10)
		for i := range frames {
			f := &frames[i]
			f.root, f.raw, f.detached = i%3, raw[rng.Intn(len(raw))], detached[rng.Intn(len(detached))]
			f.eligible = rng.Intn(7) > 0
			for j := range pages {
				if rng.Intn(3) == 0 {
					f.pages = append(f.pages, j)
				}
			}
		}
		value := func(selected func(int) bool) int64 {
			seen := make(map[[32]byte]bool)
			locators := make(map[[2]int]bool)
			var cost int64
			add := func(r df9Record) {
				if !seen[r.id] {
					seen[r.id] = true
					cost += r.bytes
				}
			}
			for i, f := range frames {
				if !selected(i) {
					add(f.raw)
					continue
				}
				if !f.eligible {
					return 1 << 60
				}
				add(f.detached)
				cost += policy.translatedHeader
				for _, j := range f.pages {
					key := [2]int{f.root, j}
					if policy.pages {
						add(pages[j])
					}
					if !locators[key] {
						locators[key] = true
						cost += policy.rootPage
					}
				}
			}
			return cost
		}
		best := int64(1 << 60)
		for mask := range 1 << len(frames) {
			best = min(best, value(func(i int) bool { return mask&(1<<i) != 0 }))
		}
		selected, got, rawCost := df9Closure(frames, pages, policy)
		if got != best || got != value(func(i int) bool { return selected[i] }) ||
			rawCost != value(func(int) bool { return false }) {
			t.Fatalf("trial %d: selected %v costs %d, exhaustive %d; baseline %d", trial, selected, got, best, rawCost)
		}
	}
}
