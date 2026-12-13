package main

import (
	"maps"
	"slices"
)

func ma2720StockConsolidate(us, sel []packUsage, below int64, minCount int, res *RepackResult) []packUsage {
	chosen := map[int32]bool{}
	for _, u := range sel {
		chosen[u.idx] = true
	}
	small := map[tier][]packUsage{}
	for _, u := range us {
		if u.Size < below && u.LiveRecords > 0 {
			small[u.tier] = append(small[u.tier], u)
		}
	}
	for _, t := range slices.Sorted(maps.Keys(small)) {
		if len(small[t]) < minCount {
			continue
		}
		for _, u := range small[t] {
			if !chosen[u.idx] {
				sel = append(sel, u)
				res.ConsolidatedPacks++
				res.ConsolidatedBytes += u.Size
			}
		}
	}
	return sel
}

func ma2723IndexConsolidate(us, sel []packUsage, below int64, minCount int, res *RepackResult) []packUsage {
	chosen := map[int32]bool{}
	for _, u := range sel {
		chosen[u.idx] = true
	}
	// Tier lists only need positions. Copy a usage record when it
	// actually joins the result, not while collecting candidates.
	small := map[tier][]int{}
	for i := range us {
		u := &us[i]
		if u.Size < below && u.LiveRecords > 0 {
			small[u.tier] = append(small[u.tier], i)
		}
	}
	for _, t := range slices.Sorted(maps.Keys(small)) {
		if len(small[t]) < minCount {
			continue
		}
		for _, i := range small[t] {
			u := &us[i]
			if !chosen[u.idx] {
				sel = append(sel, *u)
				res.ConsolidatedPacks++
				res.ConsolidatedBytes += u.Size
			}
		}
	}
	return sel
}
