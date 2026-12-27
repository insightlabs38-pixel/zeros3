package main
import("math";"slices")
func (e *rgEval) stockOracle2393(part []int32, limit int64) bool {
	prod := int64(1)
	for _, v := range part {
		k := int64(0)
		for o := range int32(len(e.g.nodes[v].opts)) {
			if e.allowed(v, o) {
				k++
			}
		}
		prod *= max(k, 1)
		if prod > limit {
			return false
		}
	}
	best := slices.Clone(e.sel)
	bestJ := math.Inf(1)
	if e.feasibleAll(part) {
		bestJ = e.objective()
	}
	var rec func(k int)
	rec = func(k int) {
		if k == len(part) {
			// DF153: storage alone first, then whether the combination is one at all, then its reads. Most combinations
			// of a family are cycles, and pricing the reads of one walks its COPYs round and round to the depth limit.
			if e.storageBelow(bestJ) && e.feasibleAll(part) {
				if j := e.objectiveBelow(bestJ); j < bestJ-1e-6 {
					bestJ = j
					copy(best, e.sel)
				}
			}
			return
		}
		v := part[k]
		old := e.sel[v]
		for o := range int32(len(e.g.nodes[v].opts)) {
			if !e.allowed(v, o) {
				continue
			}
			e.set(v, o)
			rec(k + 1)
		}
		e.set(v, old)
	}
	rec(0)
	for _, v := range part {
		e.set(v, best[v])
	}
	return true
}
