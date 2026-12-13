package main

import (
	"bytes"
	"slices"
)

func ma2706OldPlan(descs []bundleChunkDesc) ([]bundleChunkDesc, error) {
	slices.SortFunc(descs, func(a, b bundleChunkDesc) int { return bytes.Compare(a.sha[:], b.sha[:]) })
	out := descs[:0]
	for _, d := range descs {
		if n := len(out); n > 0 && out[n-1].sha == d.sha {
			if out[n-1].length != d.length {
				return nil, bundleErr("chunk %x recorded with contradictory lengths %d and %d", d.sha, out[n-1].length, d.length)
			}
			continue
		}
		out = append(out, d)
	}
	return out, nil
}
