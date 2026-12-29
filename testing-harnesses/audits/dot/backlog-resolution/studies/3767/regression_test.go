package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

var protObserve3767 func(*os.File, int64)

func TestBacklogProtectionHelperAttribution3767(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	type item struct {
		Info packInfo
		Raw  []byte
	}
	var items []item
	at := 0
	for i := 0; i < 96; i++ {
		n := 2 + i%2
		b, e := s.newPackBuilder(tierHot, nil, n)
		must(e)
		for j := 0; j < n; j++ {
			body := src[at : at+(32<<10)]
			at += 32 << 10
			b.Add(sha256.Sum256(body), body)
		}
		p, entries, e := b.Finish()
		must(e)
		info, e := s.publishPackExact(tierHot, p, entries, &b.sum)
		must(e)
		raw, e := os.ReadFile(info.path)
		must(e)
		items = append(items, item{info, raw})
	}
	for _, top := range []struct {
		name    string
		n, k, m int
		paired  bool
	}{{"seven", 7, 2, 1, false}, {"nineteen", 19, 4, 2, false}, {"paired", 24, 6, 3, true}} {
		baseline := map[string]map[int][32]byte{}
		baseTolerance := map[string]int{}
		for _, mode := range []string{"stock", "hash", "cyclic", "adaptive"} {
			root := t.TempDir()
			p := &protPlaces{all: []protPlace{{dir: filepath.Join(root, "local"), local: true}}}
			for i := 0; i < top.n; i++ {
				group := i
				if top.paired {
					group = i / 2
				}
				p.all = append(p.all, protPlace{dir: filepath.Join(root, fmt.Sprintf("domain-%02d", i)), group: fmt.Sprint(group)})
			}
			for _, d := range p.all {
				must(os.MkdirAll(filepath.Join(d.dir, "tmp"), 0755))
			}
			touched := map[int]bool{}
			var st protEncodeStats
			start := time.Now()
			for _, x := range items {
				g := protGeom{k: top.k, m: top.m, slice: protPage, size: x.Info.size}
				if !g.valid() {
					t.Fatal("geometry")
				}
				ps := &protSet{id: x.Info.id, k: g.k, m: g.m, slice: g.slice}
				if mode == "stock" {
					must(protEncodePack(x.Info.path, x.Info.id, g, false, p, ps, nil, &st, touched))
				} else {
					must(protEncodePackRank3715(mode, x.Info.path, x.Info.id, g, false, p, ps, nil, &st, touched))
				}
			}
			for i := range touched {
				must(syncDir(p.all[i].dir))
			}
			encoded := time.Since(start)
			sets, e := scanProtSets(p)
			must(e)
			if len(sets) != len(items) {
				t.Fatal("actual protected set count", len(sets))
			}
			incidence := make([][]int64, top.n+1)
			for i := range incidence {
				incidence[i] = make([]int64, top.n+1)
			}
			var recovered, read, missed int64
			var pairs int
			domainGroup := map[string]string{}
			allGroups := map[string]bool{}
			for _, place := range p.all {
				if !place.local {
					domainGroup[place.dir] = place.group
					allGroups[place.group] = true
				}
			}
			actual := map[string]map[string]int64{}
			actualTotal := int64(0)
			for _, x := range items {
				ss := sets[x.Info.id]
				if len(ss) != 1 {
					t.Fatal("set identity")
				}
				ps := ss[0]
				g := protGeom{k: top.k, m: top.m, slice: protPage, size: x.Info.size}
				if !ps.complete(g, p, false) {
					t.Fatal("incomplete set")
				}
				have := ps.columns(g, p)
				tol := ps.spread(have, p)
				if mode == "stock" {
					baseTolerance[x.Info.id] = tol
					baseline[x.Info.id] = map[int][32]byte{}
				} else if tol < baseTolerance[x.Info.id] {
					t.Fatal("tolerance worsened")
				}
				groups := map[string]bool{}
				for _, i := range have {
					a := ps.files[i]
					groups[p.all[a.place].group] = true
					path := filepath.Join(p.all[a.place].dir, a.name)
					must(protFileSound(path, a))
					raw, e := os.ReadFile(path)
					must(e)
					h := sha256.Sum256(raw)
					if mode == "stock" {
						baseline[x.Info.id][a.first] = h
					} else if baseline[x.Info.id][a.first] != h {
						t.Fatal("column bytes differ", x.Info.id, a.first)
					}
					for _, j := range have {
						b := ps.files[j]
						if a.place != b.place {
							incidence[a.place][b.place] += b.size
						}
					}
				}
				for group := range groups {
					copySet := *ps
					copySet.files = slices.DeleteFunc(slices.Clone(ps.files), func(z protFile) bool { return p.all[z.place].group == group })
					r, e := openProtSet(&copySet, p, "")
					must(e)
					body := make([]byte, g.size)
					if actual[group] == nil {
						actual[group] = map[string]int64{}
					}
					before := actualTotal
					protObserve3767 = func(f *os.File, n int64) {
						helper, ok := domainGroup[filepath.Dir(f.Name())]
						if !ok || helper == group {
							t.Fatal("unexpected actual helper group", helper, group)
						}
						actual[group][helper] += n
						actualTotal += n
					}
					n, e := r.ReadAt(body, 0)
					protObserve3767 = nil
					must(e)
					if actualTotal-before != r.read {
						t.Fatal("actual helper read attribution", actualTotal-before, r.read)
					}
					if n != len(body) || !bytes.Equal(body, x.Raw) {
						r.close()
						t.Fatal("native degraded exact", group, x.Info.id)
					}
					recovered += int64(n)
					read += r.read
					missed += int64(r.missed)
					pairs++
					r.close()
				}
			}
			worst := 0.0
			for a := 1; a <= top.n; a++ {
				var total, high int64
				for b := 1; b <= top.n; b++ {
					if a == b {
						continue
					}
					v := incidence[a][b]
					total += v
					high = max(high, v)
				}
				if total > 0 {
					worst = max(worst, float64(high)*float64(top.n-1)/float64(total))
				}
			}
			var worstActual float64
			var worstGroup string
			for failed, helper := range actual {
				var sum, peak int64
				for group := range allGroups {
					if group == failed {
						continue
					}
					v := helper[group]
					sum += v
					peak = max(peak, v)
				}
				if sum > 0 {
					ratio := float64(peak) * float64(len(allGroups)-1) / float64(sum)
					if ratio > worstActual {
						worstActual = ratio
						worstGroup = failed
					}
				}
			}
			if actualTotal != read {
				t.Fatal("logical total attribution")
			}
			t.Logf("actual %s mode=%s actualWorstFailedGroup=%s actualWorstHelperRatio=%.4f actualRead=%d", top.name, mode, worstGroup, worstActual, actualTotal)
			t.Logf("actual %s mode=%s packs=%d encodedBytes=%d encodedWall=%s allAffectedGroupRecovery=%d reconstructedBytes=%d logicalHelperRead=%d missingSlices=%d worstPotentialWeightedPairRatio=%.4f exact physical columns/group recovery", top.name, mode, len(items), st.Written, encoded, pairs, recovered, read, missed, worst)
		}
	}
}
