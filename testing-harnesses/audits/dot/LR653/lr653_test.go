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

type lr653Visit struct {
	key   string
	bytes int64
	union bool
}

func lr653Sim(events []lr653Visit, budget int64, unionOnly bool) (miss, hit, uncache int, hitBytes int64) {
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
func TestLR653ReusableAnchorStreamOpportunity(t *testing.T) {
	root := os.Getenv("LR653_STORES")
	if root == "" {
		t.Fatal("seeded immutable fixture root required")
	}
	for _, family := range []string{"curl", "nginx"} {
		for _, n := range []int{2} {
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

				var events []lr653Visit
				var members []lr653Visit
				var mu sync.Mutex
				hook := func(x *dwDcoreIndex) {
					key := fmt.Sprintf("%+v", x.p)
					cost := int64(cap(x.table)) * 8
					var this []lr653Visit
					for _, b := range x.bases {
						h := sha256.Sum256(b)
						key += fmt.Sprintf("/%x:%d", h, len(b))
						cost += int64(cap(b))
						// Count the exact ordered anchors admitted by this build's sampling;
						// reusable representation costs two separate arrays (8+4 bytes/anchor).
						var count int64
						if w := x.p.Window; len(b) >= w {
							g := x.hash0(b)
							for i := 0; ; i++ {
								if x.sampled(g) {
									count++
								}
								if i+w >= len(b) {
									break
								}
								g = dwDcore_rollNext(g, b[i], b[i+w], w)
							}
						}
						this = append(this, lr653Visit{fmt.Sprintf("%x:%d/W%d/S%d", h, len(b), x.p.Window, x.nbits), count*12 + 64, len(x.bases) > 1})
					}
					mu.Lock()
					members = append(members, this...)
					events = append(events, lr653Visit{key, cost, len(x.bases) > 1})
					mu.Unlock()
				}

				lr653BuildTrace.Store(&hook)
				g := df24Graph(t, s, p)
				lr653BuildTrace.Store(nil)
				if df24Sig(g) != sig || g.encs != g0.encs || g.disc.Features != g0.disc.Features {
					t.Fatal("instrumented graph changed")
				}
				t.Logf("LR653 graph %s max_bases=%d signature=%x builds=%d encodes=%d", family, n, sig, len(events), g.encs)
				for pos, m := range members {
					t.Logf("LR653 trace family=%s pos=%d stream=%s charge=%d union=%t", family, pos, m.key, m.bytes, m.union)
				}

				for _, b := range []int64{1 << 20, 4 << 20, 16 << 20, 64 << 20} {
					miss, hit, uncache, bytes := lr653Sim(members, b, false)
					t.Logf("LR653 member family=%s max_bases=%d budget=%d total=%d hits=%d misses=%d too_large=%d potential_read_bytes=%d", family, n, b, len(members), hit, miss, uncache, bytes)
					var unique = map[string]bool{}
					var repeats int
					for _, m := range members {
						if unique[m.key] {
							repeats++
						}
						unique[m.key] = true
					}
					t.Logf("LR653 distinct family=%s max_bases=%d distinct=%d repeats=%d", family, n, len(unique), repeats)
				}

				for _, b := range []int64{8 << 20, 24 << 20, 48 << 20} {
					for _, union := range []bool{false, true} {
						miss, hit, tooLarge, covered := lr653Sim(events, b, union)
						t.Logf("LR653 row %s max_bases=%d budget=%d union_only=%t hits=%d misses=%d oversize=%d potential_retained_bytes_reused=%d", family, n, b, union, hit, miss, tooLarge, covered)
					}
				}
			})
		}
	}
}
