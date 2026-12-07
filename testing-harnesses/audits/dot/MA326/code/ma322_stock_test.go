package main

func buildSyncPlanStock322(chunks []syncLocalChunk, total int64) syncPlan {
	plan := syncPlan{ordered: chunks, offsetBySHA: make(map[string]int64, len(chunks)), logicalBytes: total}
	seen := make(map[string]bool, len(chunks))
	for _, c := range chunks {
		if seen[c.SHA256] {
			continue
		}
		seen[c.SHA256] = true
		plan.unique = append(plan.unique, syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length})
		plan.offsetBySHA[c.SHA256] = c.Offset
	}
	return plan
}
