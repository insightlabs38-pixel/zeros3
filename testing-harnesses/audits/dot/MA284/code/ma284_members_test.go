package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"sort"
	"testing"
	"time"
)

func memberFind284(base, need []remoteBundleMember, mode int) int {
	if mode == 0 {
		for i, x := range need {
			if !slices.Contains(base, x) {
				return i
			}
		}
		return -1
	}
	if mode == 2 && len(base) >= 24 && len(need) >= 6 {
		ordered := true
		for i := 1; i < len(base); i++ {
			if base[i-1].Offset >= base[i].Offset {
				ordered = false
				break
			}
		}
		if ordered {
			for i, x := range need {
				pos := sort.Search(len(base), func(j int) bool { return base[j].Offset >= x.Offset })
				if pos == len(base) || base[pos] != x {
					return i
				}
			}
			return -1
		}
	}
	if len(base) < 24 || len(need) < 6 {
		return memberFind284(base, need, 0)
	}
	by := make(map[remoteBundleMember]struct{}, len(base))
	for _, x := range base {
		by[x] = struct{}{}
	}
	for i, x := range need {
		if _, ok := by[x]; !ok {
			return i
		}
	}
	return -1
}

func makeMembers284(n int, rng *rand.Rand) []remoteBundleMember {
	out := make([]remoteBundleMember, n)
	var off int64
	for i := range out {
		size := int64(rng.IntN(1<<13) + 4096)
		out[i] = remoteBundleMember{ID: fmt.Sprintf("%08x%08x%08x%08x", rng.Uint32(), rng.Uint32(), rng.Uint32(), rng.Uint32()), Offset: off, Size: size}
		off += size
	}
	return out
}
func TestMA284FirstMissingEquivalence(t *testing.T) {
	rng := rand.New(rand.NewPCG(2114, 3341))
	for k := 0; k < 6000; k++ {
		full := makeMembers284(rng.IntN(573), rng)
		need := slices.Clone(full)
		rng.Shuffle(len(need), func(i, j int) { need[i], need[j] = need[j], need[i] })
		need = need[:rng.IntN(len(need)+1)]
		if k%3 == 0 && len(full) > 1 {
			full[1].Offset = full[0].Offset
		}
		if k%7 == 0 && len(full) > 1 {
			full[1] = full[0]
		}
		if k%3 == 1 {
			rng.Shuffle(len(full), func(i, j int) { full[i], full[j] = full[j], full[i] })
		}
		if len(need) > 0 && k%2 == 0 {
			at := rng.IntN(len(need))
			need[at].Size++
		}
		ref := memberFind284(full, need, 0)
		if firstMissingRemoteMember284(full, need) != ref {
			t.Fatal("exact selected mismatch", k)
		}
		for mode := 1; mode < 3; mode++ {
			if got := memberFind284(full, need, mode); got != ref {
				t.Fatal("first mismatch", k, mode, got, ref)
			}
		}
	}
}

func TestMA284NativeTrailerCheckCost(t *testing.T) {
	rng := rand.New(rand.NewPCG(284, 33))
	for _, n := range []int{2, 8, 32, 64, 256, 1024, 4096} {
		for shape := 0; shape < 4; shape++ {
			base := makeMembers284(n, rng)
			need := slices.Clone(base)
			rng.Shuffle(len(need), func(i, j int) { need[i], need[j] = need[j], need[i] })
			switch shape {
			case 1:
				need = need[:max(1, len(need)/8)]
			case 2:
				rng.Shuffle(len(base), func(i, j int) { base[i], base[j] = base[j], base[i] })
			case 3:
				need[len(need)-1].Size++
			}
			body, err := json.Marshal(remoteBundleTrailer{Members: base})
			if err != nil {
				t.Fatal(err)
			}
			want := memberFind284(base, need, 0)
			count := max(10, min(2400, 50000/n))
			for whole := range 2 {
				for r := range 7 {
					for v := range 4 {
						arm := (v + r) % 4
						mode := arm
						if mode == 3 {
							mode = 0
						}
						hits := 0
						start := time.Now()
						for range count {
							all := base
							if whole != 0 {
								var tr remoteBundleTrailer
								if e := json.Unmarshal(body, &tr); e != nil {
									t.Fatal(e)
								}
								all = tr.Members
							}
							hits += memberFind284(all, need, mode)
						}
						ns := time.Since(start).Nanoseconds()
						if hits != want*count {
							t.Fatal(n, shape, whole, r, arm, hits, want)
						}
						fmt.Printf("MA284 %d %d %d %d %d %d %d %d\n", n, shape, whole, r, arm, count, len(body), ns)
					}
				}
			}
		}
	}
}
