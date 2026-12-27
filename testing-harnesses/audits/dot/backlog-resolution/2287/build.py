from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old='''\tsrc.prefetchSums(sums, nil)
}

type repPrefetchEnt'''
new='''	// Generic local prefetch hints often overlap the preceding window (for
	// example repeated CAR blocks). Retain the incumbent high-water reset,
	// then skip already verified whole chunks and duplicate requests. Do not
	// change remote hint ordering, descriptor-length hints, or PrefetchSet.
	if remoteBodyCount.Load() == 0 && len(sums) >= 2 && len(src.snapshot().packs) != 0 {
		if src.preB > repPrefetchCap/2 {
			src.pre, src.preB = nil, 0
		}
		unique := sums[:0]
		if len(sums) <= 32 {
			for _, id := range sums {
				if src.pre[id] != nil || src.lastD != nil && id == src.last || slices.Contains(unique, id) {
					continue
				}
				unique = append(unique, id)
			}
		} else {
			seen := make(map[[32]byte]bool, len(sums))
			for _, id := range sums {
				if src.pre[id] != nil || src.lastD != nil && id == src.last || seen[id] {
					continue
				}
				seen[id] = true
				unique = append(unique, id)
			}
		}
		sums = unique
	}
	src.prefetchSums(sums, nil)
}

type repPrefetchEnt'''
assert s.count(old)==1
Path(sys.argv[2]).write_text(s.replace(old,new))
