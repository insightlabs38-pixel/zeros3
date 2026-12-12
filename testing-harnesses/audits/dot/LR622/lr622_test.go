//go:build linux

package main

import (
	"bytes"
	"compress/flate"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLR622FirstTrialRetentionProxy(t *testing.T) {
	root := os.Getenv("LR622_CORPUS")
	if root == "" {
		t.Fatal("release archives required")
	}
	archives := map[string][]string{
		"nginx": {"nginx-1.24.0", "nginx-1.26.3", "nginx-1.28.0", "nginx-1.28.3"},
		"curl":  {"curl-8.14.1", "curl-8.15.0", "curl-8.16.0", "curl-8.17.0"},
		"zstd":  {"zstd-1.5.4", "zstd-1.5.5", "zstd-1.5.6", "zstd-1.5.7"},
	}
	p := rsDefaultParams()
	const budget = 4
	for _, family := range []string{"nginx", "curl", "zstd"} {
		t.Run(family, func(t *testing.T) {
			var unique []lr620File
			seen := map[[32]byte]bool{}
			previous := map[string]lr620File{}
			live := make(map[int]map[[32]byte]bool)
			prices := make(map[int32]int)
			changes := map[int][]int32{}
			controls := map[int][]int32{}
			for generation, name := range archives[family] {
				rows := lr620Read(t, filepath.Join(root, name+".tar.gz"), generation)
				if len(rows) < 15 {
					t.Fatal("too few eligible source files", name, len(rows))
				}
				live[generation] = make(map[[32]byte]bool)
				for _, r := range rows {
					live[generation][r.sum] = true
					prior, existed := previous[r.n]
					if !seen[r.sum] {
						id := int32(len(unique))
						seen[r.sum] = true
						unique = append(unique, r)
						if existed && prior.sum != r.sum {
							changes[generation] = append(changes[generation], id)
						}
						if !existed {
							controls[generation] = append(controls[generation], id)
						}
					}
					previous[r.n] = r
				}
			}
			feats := make([][]rsFeat, len(unique))
			lvls := make([]uint8, len(unique))
			history := map[string][]int32{}
			for i, r := range unique {
				feats[i], lvls[i] = p.features(r.b)
				history[r.n] = append(history[r.n], int32(i))
			}
			index := newRSIndex(p, feats, lvls)
			for gen := range 4 {
				if gen < 1 {
					continue
				}
				type result struct {
					bytes, baseBytes, trials, hit, regressed, largestExtra int
					retained                                               map[int32]bool
				}
				for _, lane := range []string{"updated", "new-path"} {
					targets := slices.Clone(changes[gen])
					if lane == "new-path" {
						targets = slices.Clone(controls[gen])
					}
					// Deterministic SHA rank, fixed cap, no selection by delta outcome.
					slices.SortFunc(targets, func(i, j int32) int { return bytes.Compare(unique[i].sum[:], unique[j].sum[:]) })
					targets = targets[:min(len(targets), 64)]
					if len(targets) == 0 {
						t.Logf("LR622 empty family=%s release=%d lane=%s", family, gen, lane)
						continue
					}
					var scores [4]result
					for i := range scores {
						scores[i].retained = make(map[int32]bool)
					}
					for _, v := range targets {
						target := unique[v]
						ok := func(u int32) bool { return u != v && unique[u].release <= gen }
						ranked := index.rank(v, int64(len(target.b)), ok, history[target.n], nil)
						var baseline []int32
						for _, c := range ranked {
							if len(baseline) == budget {
								break
							}
							baseline = append(baseline, c.u)
						}
						reordered := slices.Clone(baseline)
						// Only move a historical same-path member already in top four.
						// Candidate membership is unchanged; a miss still tries all four.
						for i, u := range reordered {
							if unique[u].release < gen && unique[u].n == target.n {
								copy(reordered[1:i+1], reordered[:i])
								reordered[0] = u
								break
							}
						}
						literal, _, e := xdEncodeOps(nil, []xdOp{{n: int64(len(target.b)), base: -1, lit: target.b}}, target.b, 64<<10)
						if e != nil {
							t.Fatal(e)
						}
						lr620Verify(t, target, literal, nil)
						type trial struct{ bytes, baseBytes int }
						memo := map[int32]trial{}
						for _, u := range baseline {
							b := unique[u]
							payload, _, e := xdEncode([]xdSrc{{sha: b.sum, data: b.b}}, target.b, 64<<10)
							if e != nil {
								t.Fatal(e)
							}
							memo[u] = trial{len(payload), lr620Verify(t, target, payload, &b)}
						}
						exactBest, winningBase := len(literal), int32(-1)
						for _, u := range baseline {
							if memo[u].bytes < exactBest {
								exactBest, winningBase = memo[u].bytes, u
							}
						}
						for mode, bound := range []int{0, math.MaxInt, 128, 256} {
							q := &scores[mode]
							best, win := exactBest, winningBase
							attempted := len(baseline)
							if mode != 0 && len(reordered) > 0 {
								u := reordered[0]
								a := memo[u]
								if a.baseBytes > 0 && a.bytes*100 <= len(literal)*5 && a.bytes <= bound {
									best, win = a.bytes, u
									attempted = 1
									q.hit++
								}
							}
							if win >= 0 && memo[win].baseBytes > 0 {
								q.baseBytes += memo[win].baseBytes
								if !live[gen][unique[win].sum] {
									q.retained[win] = true
								}
							}
							q.trials += attempted
							q.bytes += best
							if extra := best - exactBest; extra > 0 {
								q.regressed++
								q.largestExtra = max(q.largestExtra, extra)
							}
						}
					}
					t.Logf("LR622 rows family=%s release=%d lane=%s targets=%d unique=%d budget=%d", family, gen, lane, len(targets), len(unique), budget)
					for m, s := range scores {
						retainedBytes := 0
						for u := range s.retained {
							size, ok := prices[u]
							if !ok {
								size = xdDeflateLen(unique[u].b, flate.BestSpeed)
								prices[u] = size
							}
							retainedBytes += size
						}
						t.Logf("LR622 mode family=%s release=%d lane=%s mode=%d envelope=%d base_if_full_read=%d trials=%d trigger=%d regressed=%d max_extra=%d retained_roots=%d retained_deflate_proxy=%d", family, gen, lane, m, s.bytes, s.baseBytes, s.trials, s.hit, s.regressed, s.largestExtra, len(s.retained), retainedBytes)
					}
				}
			}
		})
	}
}
