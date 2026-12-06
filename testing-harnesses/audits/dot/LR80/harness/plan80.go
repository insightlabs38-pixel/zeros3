package main

// lr80Ranges compares merging after page normalization to merging raw byte
// ranges. Each packed span is charged the contiguous pages it will own;
// no individual merged run exceeds the current transport piece limit.
// This heuristic's break-even penalty is gap/page pages, not a cloud price.
func lr80Ranges(ranges [][2]int64, size, gap, piece int64) [][2]int64 {
	page := remotePageBytes
	a := make([][2]int64, 0, len(ranges))
	for _, span := range ranges {
		lo, hi := max(0, span[0]), min(size, span[1])
		if lo >= hi {
			continue
		}
		lo = lo / page
		hi = (hi-1)/page + 1
		if n := len(a); n > 0 && a[n-1][1] >= lo {
			a[n-1][1] = max(a[n-1][1], hi)
		} else {
			a = append(a, [2]int64{lo, hi})
		}
	}
	if gap < 0 || len(a) < 2 || len(a)>96 {
		for i := range a { a[i][0]*=page; a[i][1]=min(size,a[i][1]*page) }
		return a
	}
	maxPages := max(1, piece/page)
	penalty := max(1, gap/page)
	n := len(a)
	dp := make([]int64, n+1)
	parent := make([]int, n+1)
	for j := 1; j <= n; j++ {
		// A single long useful run is split by remoteStore.fill in all lanes.
		w := a[j-1][1] - a[j-1][0]
		dp[j] = dp[j-1] + w + penalty*((w+maxPages-1)/maxPages)
		parent[j] = j - 1
		for i := j - 2; i >= 0; i-- {
			w = a[j-1][1] - a[i][0]
			if w > maxPages {
				break
			}
			if v := dp[i] + w + penalty; v < dp[j] {
				dp[j], parent[j] = v, i
			}
		}
	}
	out := make([][2]int64, 0, n)
	for j := n; j > 0; {
		i := parent[j]
		out = append(out, [2]int64{a[i][0] * page, min(size, a[j-1][1]*page)})
		j = i
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}
