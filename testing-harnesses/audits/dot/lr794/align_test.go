package main

func lr794Aligned(a, b []uint32, cost []int64) (members, seq []uint32, matched int64, cells int) {
	stride := len(b) + 1
	cells = (len(a) + 1) * stride
	if cells > 4<<20 {
		panic("controlled alignment input exceeds bound")
	}
	dp := make([]int64, cells)
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			v := max(dp[(i+1)*stride+j], dp[i*stride+j+1])
			if a[i] == b[j] {
				v = max(v, dp[(i+1)*stride+j+1]+cost[a[i]])
			}
			dp[i*stride+j] = v
		}
	}
	members = make([]uint32, 0, len(a)+len(b))
	seq = make([]uint32, 0, cap(members))
	for i, j := 0, 0; i < len(a) || j < len(b); {
		if i < len(a) && j < len(b) && a[i] == b[j] && dp[i*stride+j] == cost[a[i]]+dp[(i+1)*stride+j+1] {
			members = append(members, 0, 1)
			seq = append(seq, a[i], b[j])
			i++
			j++
		} else if j == len(b) || i < len(a) && dp[(i+1)*stride+j] >= dp[i*stride+j+1] {
			members = append(members, 0)
			seq = append(seq, a[i])
			i++
		} else {
			members = append(members, 1)
			seq = append(seq, b[j])
			j++
		}
	}
	return members, seq, dp[0], cells
}
