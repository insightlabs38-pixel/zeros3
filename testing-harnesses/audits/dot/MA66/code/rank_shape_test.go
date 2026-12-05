package main

import (
	"os"
	"slices"
	"testing"
)

func TestMA66RankShape(t *testing.T) {
	var feat, rare, common, chunk []int
	uni, z, denseRare, denseCommon := 0, 0, 0, 0
	ma66RankObs = func(n, r, c int, s []int32) {
		feat = append(feat, n)
		rare = append(rare, r)
		common = append(common, c)
		if len(s) == 0 {
			z++
			return
		}
		d := max(1, s[0])
		same := true
		for _, v := range s[1:] {
			if max(1, v) != d {
				same = false
				break
			}
		}
		if same {
			uni++
		}
		if r/4 > 24 {
			denseRare++
		}
		if c/4 > 4 {
			denseCommon++
		}
	}
	ma66ChunkObs = func(n int) { chunk = append(chunk, n) }
	defer func() { ma66RankObs = nil; ma66ChunkObs = nil }()
	TestMA66NativeRegion(t)
	if len(chunk) == 0 || len(feat) == 0 {
		t.Fatal("shape hooks did not run")
	}
	count := func(vs []int) (int, int, int) { slices.Sort(vs); n := len(vs); return vs[n/2], vs[(n-1)*9/10], vs[n-1] }
	f, f9, fm := count(feat)
	r, r9, rm := count(rare)
	c, c9, cm := count(common)
	h, h9, hm := count(chunk)
	small := 0
	for _, x := range chunk {
		if x <= 8 {
			small++
		}
	}
	t.Logf("MA66SHAPE family=%s calls=%d uniform=%d nil=%d features_p50=%d features_p90=%d features_max=%d rare_p50=%d rare_p90=%d rare_max=%d common_p50=%d common_p90=%d common_max=%d chunks_p50=%d chunks_p90=%d chunks_max=%d small_chunks=%d heavy_rare=%d heavy_common=%d", os.Getenv("MA66_FAMILY"), len(feat), uni, z, f, f9, fm, r, r9, rm, c, c9, cm, h, h9, hm, small, denseRare, denseCommon)
}
