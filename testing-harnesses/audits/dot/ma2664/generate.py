from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
start=s.index('func (r *remoteStore) prefetch(')
end=s.index('// ---- persistent page cache',start)
m=s[start:end]
a=m.index('\tslices.SortFunc')
b=m.index('\t\t// Admitted before any page',a)
m=m[:a]+'''	for i, x := range ranges {
		lo, hi := max(0, x[0]), min(size, x[1])
		if lo >= hi {
			ranges[i] = [2]int64{}
			continue
		}
		// Page units avoid spending the budget twice on a shared edge.
		ranges[i] = [2]int64{lo / remotePageBytes, 1 + (hi-1)/remotePageBytes}
	}
	ranges = slices.DeleteFunc(ranges, func(x [2]int64) bool { return x[0] == x[1] })
	if len(ranges) == 0 {
		return
	}
	slices.SortFunc(ranges, func(a, b [2]int64) int { return cmp.Compare(a[0], b[0]) })
	limit := remoteCacheBytes / 2
	available := (limit - r.ahead.Load()) / remotePageBytes
	if available <= 0 {
		return
	}
	gap := r.gapBytes() / remotePageBytes
	// Cancel gap overfetch if merged span would crowd actual needed pages
	// out of this speculative window. This is a sample, not a reservation.
	var needed int64
	l, h := ranges[0][0], ranges[0][1]
	for _, x := range ranges[1:] {
		if x[0]-h <= gap {
			h = max(h, x[1])
		} else {
			needed += h - l
			l, h = x[0], x[1]
		}
	}
	if needed+h-l > available {
		gap = 0
	}
	merged := ranges[:1]
	for _, x := range ranges[1:] {
		if m := &merged[len(merged)-1]; x[0]-m[1] <= gap {
			m[1] = max(m[1], x[1])
		} else {
			merged = append(merged, x)
		}
	}
	for _, x := range merged {
		first, last := x[0], x[1]-1
		bytes := (last - first + 1) * remotePageBytes
		if !reserveBudget(&r.ahead, bytes, limit) {
			if limit-r.ahead.Load() < remotePageBytes {
				return
			}
			continue // a later, narrower group can still fit
		}
'''+m[b:]
Path(sys.argv[2]).write_text(s[:start]+m+s[end:])
