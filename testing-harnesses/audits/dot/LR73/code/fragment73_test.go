package main

import (
	"fmt"
	"sort"
)

const ordFrag73 = ordShared73 + 1

type fragIndex73 map[byte][]int

func fragments73(ss []sig73, limit int, all bool) []string {
	cnt := map[string]int{}
	for _, s := range ss {
		b := s.masked
		if len(b) < 3 || len(b) > 256 {
			continue
		}
		for i := 0; i+3 <= len(b); i++ {
			for n := 3; n <= 8 && i+n <= len(b); n++ {
				if all || i == 0 || i+n == len(b) {
					cnt[string(b[i:i+n])]++
				}
			}
		}
	}
	var x []choice73
	for k, v := range cnt {
		score := v*(len(k)-1) - (len(k) + 1)
		if v >= 3 && score > 0 {
			x = append(x, choice73{k, v, score})
		}
	}
	sort.Slice(x, func(i, j int) bool {
		if x[i].score != x[j].score {
			return x[i].score > x[j].score
		}
		return x[i].key < x[j].key
	})
	var out []string
	for _, q := range x[:min(limit, len(x))] {
		out = append(out, q.key)
	}
	return out
}
func indexFragments73(keys []string) fragIndex73 {
	m := fragIndex73{}
	for i, k := range keys {
		m[k[0]] = append(m[k[0]], i)
	}
	return m
}

// DP prices both literal runs and overlapping dictionary candidates.
func encodeFragments73(s []byte, keys []string, m fragIndex73) []byte {
	if len(s) < 3 || len(s) > 256 {
		return nil
	}
	var cost [257]int
	var step [256]int
	var tag [256]int
	for i := len(s) - 1; i >= 0; i-- {
		best, j, kind := len(s)-i+2, len(s)-i, 0
		for run := 1; run <= 16 && i+run <= len(s); run++ {
			v := 2 + run + cost[i+run]
			if v < best {
				best, j, kind = v, run, 0
			}
		}
		for _, id := range m[s[i]] {
			k := keys[id]
			n := len(k)
			if i+n <= len(s) && string(s[i:i+n]) == k && 1+cost[i+n] < best {
				best, j, kind = 1+cost[i+n], n, id+1
			}
		}
		cost[i], step[i], tag[i] = best, j, kind
	}
	if cost[0]+2 >= len(s) {
		return nil
	}
	out := make([]byte, 0, cost[0])
	for i := 0; i < len(s); {
		n, id := step[i], tag[i]
		out = append(out, byte(id))
		if id == 0 {
			out = append(put73(out, n), s[i:i+n]...)
		}
		i += n
	}
	return out
}
func decodeFragments73(out []byte, b []byte, keys []string, n int) ([]byte, error) {
	r := reader73{b: b}
	start := len(out)
	for len(r.b) > 0 && r.err == nil {
		id := r.take(1)[0]
		switch {
		case id == 0:
			j := r.num(n)
			if j == 0 {
				return nil, fmt.Errorf("fragment literal width")
			}
			out = append(out, r.take(j)...)
		case int(id) > len(keys):
			return nil, fmt.Errorf("fragment dictionary index")
		default:
			out = append(out, keys[id-1]...)
		}
		if len(out)-start > n {
			return nil, fmt.Errorf("fragment logical bounds")
		}
	}
	if r.err != nil || len(out)-start != n {
		return nil, fmt.Errorf("fragment span")
	}
	return out, nil
}
