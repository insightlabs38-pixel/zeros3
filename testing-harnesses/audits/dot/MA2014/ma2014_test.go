package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
)

type ma2014Visit struct {
	key   string
	bytes int64
	union bool
}

func ma2014Sim(events []ma2014Visit, budget int64, unionOnly bool) (miss, hit, uncache int, hitBytes int64) {
	used := int64(0)
	known := map[string]int64{}
	var order []string
	for _, v := range events {
		if unionOnly && !v.union {
			continue
		}
		if _, ok := known[v.key]; ok {
			hit++
			hitBytes += v.bytes
			ix := slices.Index(order, v.key)
			order = append(slices.Delete(order, ix, ix+1), v.key)
			continue
		}
		miss++
		if v.bytes > budget {
			uncache++
			continue
		}
		for used+v.bytes > budget && len(order) > 0 {
			first := order[0]
			order = order[1:]
			used -= known[first]
			delete(known, first)
		}
		known[v.key] = v.bytes
		used += v.bytes
		order = append(order, v.key)
	}
	return
}
func TestMA2014CurrentMatcherIndexReuseOpportunity(t *testing.T) {
	root := os.Getenv("MA2014_STORES")
	if root == "" {
		t.Fatal("seeded immutable fixture root required")
	}
	for _, family := range []string{"curl", "nginx"} {
		for _, n := range []int{2, 4} {
			t.Run(fmt.Sprintf("%s-bases%d", family, n), func(t *testing.T) {
				s, e := OpenStore(filepath.Join(root, family))
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				p := df24NoCache(OptimizePolicy{Discovery: "region", Profile: "archive",
					AuthPolicy: AuthPolicy{Order: "oldest", Candidates: 8, MaxBases: n, MaxDepth: 1}})
				g0 := df24Graph(t, s, p)
				sig := df24Sig(g0)
				var events []ma2014Visit
				var mu sync.Mutex
				hook := func(x *dwDcoreIndex) {
					key := fmt.Sprintf("%+v", x.p)
					cost := int64(cap(x.table)) * 8
					for _, b := range x.bases {
						h := sha256.Sum256(b)
						key += fmt.Sprintf("/%x:%d", h, len(b))
						cost += int64(cap(b))
					}
					mu.Lock()
					events = append(events, ma2014Visit{key, cost, len(x.bases) > 1})
					mu.Unlock()
				}
				ma2014BuildTrace.Store(&hook)
				g := df24Graph(t, s, p)
				ma2014BuildTrace.Store(nil)
				if df24Sig(g) != sig || g.encs != g0.encs || g.disc.Features != g0.disc.Features {
					t.Fatal("instrumented graph changed")
				}
				t.Logf("MA2014 graph %s max_bases=%d signature=%x builds=%d encodes=%d", family, n, sig, len(events), g.encs)
				for _, b := range []int64{8 << 20, 24 << 20, 48 << 20} {
					for _, union := range []bool{false, true} {
						miss, hit, tooLarge, covered := ma2014Sim(events, b, union)
						t.Logf("MA2014 row %s max_bases=%d budget=%d union_only=%t hits=%d misses=%d oversize=%d potential_retained_bytes_reused=%d", family, n, b, union, hit, miss, tooLarge, covered)
					}
				}
			})
		}
	}
}
