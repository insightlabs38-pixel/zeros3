package main

import (
	"cmp"
	"math/bits"
	"slices"
)

func ma403Reference(p rsParams, feats [][]rsFeat, lvl []uint8) *rsIndex {
	n := 0
	for _, f := range feats {
		n += len(f)
	}
	b := min(max(bits.Len(uint(n/4)), 8), 22)
	x := &rsIndex{p: p, hs: make([]uint64, n), nodes: make([]int32, n), dir: make([]uint32, 1<<b+1), shift: uint8(64 - b), feats: feats, lvl: lvl}
	// A counting sort on the top bits builds the directory and leaves small buckets to sort: the
	// fingerprints are uniform, so this is linear where one comparison sort of every posting was not.
	for _, fs := range feats {
		for _, f := range fs {
			x.dir[f.h>>x.shift+1]++
		}
	}
	for k := 1; k < len(x.dir); k++ {
		x.dir[k] += x.dir[k-1]
	}
	post := make([]ma403RefPost, n)
	next := slices.Clone(x.dir[:len(x.dir)-1])
	for v, fs := range feats {
		for _, f := range fs {
			k := f.h >> x.shift
			post[next[k]] = ma403RefPost{f.h, int32(v)}
			next[k]++
		}
	}
	for k := range len(x.dir) - 1 {
		if bucket := post[x.dir[k]:x.dir[k+1]]; len(bucket) > 1 {
			slices.SortFunc(bucket, func(a, b ma403RefPost) int { return cmp.Or(cmp.Compare(a.h, b.h), cmp.Compare(a.node, b.node)) })
		}
	}
	for k, q := range post {
		x.hs[k], x.nodes[k] = q.h, q.node
	}
	return x
}

type ma403RefPost struct {
	h    uint64
	node int32
}
