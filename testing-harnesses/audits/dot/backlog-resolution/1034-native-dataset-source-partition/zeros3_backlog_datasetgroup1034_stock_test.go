package main

import ("fmt"; "slices")
func datasetCutsStock1034(refs []datasetRef, url string, size int64) (ranges []ComposeRange, err error) {
	ends := []int64{0, size}
	for _, r := range refs {
		if r.url != url || r.n < 0 {
			continue
		}
		if r.off > size || r.n > size-r.off {
			return nil, fmt.Errorf("catalog: %q lies outside %s (%d bytes)", r.key, url, size)
		}
		ends = append(ends, r.off, r.off+r.n)
	}
	slices.Sort(ends)
	ends = slices.Compact(ends)
	zero := 0
	for i := range len(ends) - 1 {
		n := ends[i+1] - ends[i]
		ranges = append(ranges, ComposeRange{Source: &zero, Offset: ends[i], Length: &n})
	}
	return ranges, nil
}

