package main

func ma2726StockBatches(cands []compactCandidate, target, min int64) (batches [][]compactCandidate, deferred []compactCandidate) {
	var cur []compactCandidate
	var curBytes int64
	for _, c := range cands {
		cur = append(cur, c)
		curBytes += c.size + packRecordHeaderSize
		if curBytes >= target {
			batches = append(batches, cur)
			cur, curBytes = nil, 0
		}
	}
	switch {
	case len(cur) == 0:
	case curBytes >= min:
		batches = append(batches, cur)
	case len(batches) > 0:
		batches[len(batches)-1] = append(batches[len(batches)-1], cur...)
	default:
		deferred = cur
	}
	return batches, deferred
}
