package main

import "slices"

func stockBrotliDerive1868(payload, body []byte, tr *hcBrotliz3Trace, firstQuality int) (hcBrotliz3Recipe, bool) {
	if tr == nil || tr.LgWin < 17 || tr.LgWin > 24 || len(body) >= hcBrotliz3_maxStream {
		return hcBrotliz3Recipe{}, false
	}
	order := []int{8, 9, 5, 6, 7}
	if firstQuality >= 5 && firstQuality <= 9 {
		order = slices.DeleteFunc(order, func(q int) bool { return q == firstQuality })
		order = append([]int{firstQuality}, order...)
	}
	bigFirst := len(body) >= 1<<20
	for _, fl := range hcBrotliz3_flushCandidates(tr, body) {
		// stage 1: the encoder's default block size; stage 2: an explicit one. Legacy ring handling only
		// matters once the data reaches the end of the ring, an empty finish only after a full block.
		for stage := 0; stage < 2; stage++ {
			for _, q := range order {
				for _, big := range []bool{bigFirst, !bigFirst} {
					for _, legacy := range []bool{false, true} {
						for _, lb := range hcBrotliz3_lgBlockCandidates(q, tr.LgWin, stage) {
							ring := 1 << uint(1+max(tr.LgWin, hcBrotliz3Params{Quality: q, LgWin: tr.LgWin, LgBlock: lb}.lgBlock()))
							if legacy && len(body) <= ring-1<<uint(hcBrotliz3Params{Quality: q, LgWin: tr.LgWin, LgBlock: lb}.lgBlock()) {
								continue
							}
							for _, empty := range []bool{false, true} {
								r := hcBrotliz3Recipe{Quality: q, LgWin: tr.LgWin, LgBlock: lb, BigHint: big, Legacy: legacy, EmptyLast: empty, Flushes: fl}
								if empty && !hcBrotliz3_emptyPossible(r, len(body)) {
									continue
								}
								if denseBrotliMatches1868(r, payload, body, hcBrotliz3_newCmdProbe(tr)) {
									return r, true
								}
							}
						}
					}
				}
			}
		}
	}
	return hcBrotliz3Recipe{}, false
}
