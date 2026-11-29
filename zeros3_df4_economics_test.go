package main

import (
	"math"
	"testing"
)

const df4EconomicStates = 3

type df4EpochCost [df4EconomicStates]float64
type df4MoveCost [df4EconomicStates][df4EconomicStates]float64

// The state cost includes actual service cost and the priced residency for
// the epoch. All transitions, including reverting a durable change, count.
func df4Hindsight(costs []df4EpochCost, moves df4MoveCost) float64 {
	previous := df4EpochCost{0, math.Inf(1), math.Inf(1)}
	for _, costs := range costs {
		var next df4EpochCost
		for to := range next {
			next[to] = math.Inf(1)
			for from, value := range previous {
				next[to] = min(next[to], value+moves[from][to]+costs[to])
			}
		}
		previous = next
	}
	return min(previous[0], previous[1], previous[2])
}

// The policy observes an epoch before updating its next action. A one-epoch
// burst cannot immediately become the same epoch's durable write.
func df4Online(costs []df4EpochCost, moves df4MoveCost, mode string) (float64, [df4EconomicStates]int) {
	var total float64
	var debt df4EpochCost
	var switches, consecutive [df4EconomicStates]int
	at := 0
	for _, observed := range costs {
		total += observed[at]
		next := at
		var best float64
		for to, cost := range observed {
			if to == at {
				continue
			}
			benefit := observed[at] - cost
			switch mode {
			case "immediate":
				benefit -= moves[at][to]
			case "consecutive":
				benefit -= moves[at][to]
				if benefit > 0 {
					consecutive[to]++
				} else {
					consecutive[to] = 0
				}
				if consecutive[to] < 2 {
					continue
				}
			case "rent":
				debt[to] = max(0, debt[to]+benefit)
				benefit = debt[to] - moves[at][to] - moves[to][at]
			default:
				continue
			}
			if benefit > best {
				best, next = benefit, to
			}
		}
		if next != at {
			total += moves[at][next]
			switches[next]++
			at = next
			debt = df4EpochCost{}
			consecutive = [df4EconomicStates]int{}
		}
	}
	return total, switches
}

func TestDF4HindsightOracle(t *testing.T) {
	moves := df4MoveCost{{0, 20, 35}, {0, 0, 33}, {15, 17, 0}}
	costs := []df4EpochCost{{70, 10, 12}, {4, 15, 45}, {12, 15, 30}, {80, 26, 8}, {4, 6, 35}}
	want := math.Inf(1)
	var enumerate func(int, int, float64)
	enumerate = func(epoch, previous int, partial float64) {
		if epoch == len(costs) {
			want = min(want, partial)
			return
		}
		for to, cost := range costs[epoch] {
			enumerate(epoch+1, to, partial+cost+moves[previous][to])
		}
	}
	enumerate(0, 0, 0)
	if got := df4Hindsight(costs, moves); got != want {
		t.Fatalf("hindsight %.3f differs from enumerated minimum %.3f", got, want)
	}
	for _, policy := range []string{"keep", "immediate", "consecutive", "rent"} {
		if cost, _ := df4Online(costs, moves, policy); cost < want {
			t.Fatalf("online %s priced %.3f below hindsight %.3f", policy, cost, want)
		}
	}
}
