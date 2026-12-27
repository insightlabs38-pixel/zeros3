package main

import (
	"testing"
)

func TestBacklogNativeRank2477(t *testing.T) {
	total := 0
	for k := 1; k <= protMaxData; k++ {
		for m := 1; m <= protMaxParity; m++ {
			count := 0
			var lost []int
			var visit func(int)
			visit = func(next int) {
				if len(lost) == m {
					var use []int
					for j := 0; j < k+m; j++ {
						ok := true
						for _, l := range lost {
							if j == l {
								ok = false
								break
							}
						}
						if ok {
							use = append(use, j)
						}
					}
					iv, e := protDecoder(k, use)
					if e != nil {
						t.Fatalf("native singular k=%d m=%d loss=%v %v", k, m, lost, e)
					}
					for i := 0; i < k; i++ {
						for j := 0; j < k; j++ {
							var a byte
							for z, v := range use {
								a ^= protMul(iv[i][z], protCoef(k, v, j))
							}
							want := byte(0)
							if i == j {
								want = 1
							}
							if a != want {
								t.Fatal("native inverse product", k, m, lost, i, j)
							}
						}
					}
					count++
					return
				}
				for j := next; j <= k+m-(m-len(lost)); j++ {
					lost = append(lost, j)
					visit(j + 1)
					lost = lost[:len(lost)-1]
				}
			}
			visit(0)
			total += count
			t.Logf("k=%d m=%d nativeMaxErasureMatrices=%d allIdentity", k, m, count)
		}
	}
	if total != 26312 {
		t.Fatal("geometry coverage", total)
	}
	t.Logf("actual native decoder verified %d matrices", total)
}
