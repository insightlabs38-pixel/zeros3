package main

import "slices"

// Don't charge large genuine inventories for a histogram when they are already
// ordered. A sparse trial can only decide to do a full ordering check.
func lr17Guard(ds []bundleChunkDesc) {
	if len(ds) < 8192 {
		slices.SortFunc(ds, lr17Less)
		return
	}
	ordered := true
	stride := max(len(ds)/32, 1)
	for p := stride; p < len(ds); p += stride {
		if lr17UintLess(ds[p-stride], ds[p]) > 0 {
			ordered = false
			break
		}
	}
	if ordered && slices.IsSortedFunc(ds, lr17UintLess) {
		return
	}
	lr17Radix(ds, 0, true)
}
