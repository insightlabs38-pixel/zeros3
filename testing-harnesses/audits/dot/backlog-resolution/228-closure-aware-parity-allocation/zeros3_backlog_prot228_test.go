package main

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type prot228Pack struct {
	maskBase, maskExtra uint16
	baseK, extraK       int
	size, cost          int64
	records, refs       int
}
type prot228Root struct {
	parts [][]int
	bytes int64
}

func prot228Mask(id string, g protGeom, domains int) uint16 {
	sum, e := decodeHexSHA256(id)
	if e != nil {
		panic(e)
	}
	start := int(binary.BigEndian.Uint64(sum[:8]) % uint64(domains))
	var mask uint16
	for j := 0; j < g.k+g.m; j++ {
		if g.colBytes(j) > 0 {
			mask |= 1 << uint((start+j)%domains)
		}
	}
	return mask
}
func prot228Loss(ps []prot228Pack, roots []prot228Root, extra []bool, fail uint16) (int, int, int64) {
	bad := make([]bool, len(ps))
	n := 0
	for i, p := range ps {
		mask, k := p.maskBase, p.baseK
		if extra[i] {
			mask, k = p.maskExtra, p.extraK
		}
		bad[i] = bits.OnesCount16(mask&^fail) < k
		if bad[i] {
			n++
		}
	}
	lost := 0
	var lostBytes int64
	for _, r := range roots {
		ok := true
		for _, copies := range r.parts {
			available := false
			for _, i := range copies {
				if !bad[i] {
					available = true
					break
				}
			}
			if !available {
				ok = false
				break
			}
		}
		if !ok {
			lost++
			lostBytes += r.bytes
		}
	}
	return lost, n, lostBytes
}
func prot228Evaluate(ps []prot228Pack, roots []prot228Root, extra []bool, domainCount, width int) (int, int, int, int64, int64) {
	total, worst, scenarios := 0, 0, 0
	var totalBytes, worstBytes int64
	for i := uint16(0); i < 1<<domainCount; i++ {
		if bits.OnesCount16(i) != width {
			continue
		}
		n, _, b := prot228Loss(ps, roots, extra, i)
		totalBytes += b
		worstBytes = max(worstBytes, b)
		total += n
		worst = max(worst, n)
		scenarios++
	}
	return total, worst, scenarios, totalBytes, worstBytes
}
func TestBacklogProt228Density(t *testing.T) {
	const domains = 8
	for _, profile := range []string{"dense-and-large", "shared-and-retained"} {
		t.Run(profile, func(t *testing.T) {
			old, oldMin := segTargetBytes, segMinSealBytes
			defer func() { segTargetBytes, segMinSealBytes = old, oldMin }()
			segTargetBytes, segMinSealBytes = 1<<20, 1<<18
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			rng := rand.New(rand.NewPCG(228, 19))
			for i := 0; i < 600; i++ {
				size := 4 << 10
				if i%8 == 0 {
					size = 320 << 10
				}
				body := make([]byte, size)
				for j := range body {
					body[j] = byte(rng.Uint32())
				}
				if profile == "shared-and-retained" && i%8 != 0 {
					// Deliberately repeated body blocks, but distinct manifest identities.
					for j := range body {
						body[j] = byte((j + i%13) % 251)
					}
				}
				key := fmt.Sprintf("objects/%04d", i)
				if profile == "shared-and-retained" {
					key = fmt.Sprintf("objects/%04d", i%140)
				}
				if _, e = seal199Put(s, "b", key, body, "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
				if i == 299 {
					entries, e := s.captureSnapshotEntries("b", "")
					if e != nil {
						t.Fatal(e)
					}
					if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}); e != nil {
						t.Fatal(e)
					}
				}
			}
			s.sealSegments()
			p, e := s.Verify(true)
			if e != nil || !p.OK() {
				t.Fatal(e, p.Issues)
			}
			af, e := s.authFiles()
			if e != nil || len(af) != 0 {
				t.Fatal("fixture must have direct body closure", e)
			}
			files, e := listPackInventory(s.root, s.formatSnapshot().StoreFormatVersion)
			if e != nil {
				t.Fatal(e)
			}
			var ps []prot228Pack
			loc := map[[32]byte][]int{}
			cfgBase := &protectConfig{K: 4, M: 2, Slice: protDefaultSlice, Column: protDefaultColumn, Domains: make([]protDomainConf, domains)}
			cfgExtra := &protectConfig{K: 4, M: 3, Slice: protDefaultSlice, Column: protDefaultColumn, Domains: make([]protDomainConf, domains)}
			var total int64
			for _, f := range files {
				fi, e := os.Stat(f.path)
				if e != nil {
					t.Fatal(e)
				}
				id := strings.TrimSuffix(filepath.Base(f.path), packFileSuffix)
				_, es, e := verifyPackFile(f.path)
				if e != nil {
					t.Fatal(e)
				}
				b, x := cfgBase.geom(fi.Size()), cfgExtra.geom(fi.Size())
				cost := x.allocated(false) - b.allocated(false)
				bk, xk := b.k, x.k
				for j := range b.k {
					if b.colBytes(j) == 0 {
						bk--
					}
				}
				for j := range x.k {
					if x.colBytes(j) == 0 {
						xk--
					}
				}
				if cost < 0 {
					t.Fatal("negative extra parity allocation")
				}
				i := len(ps)
				ps = append(ps, prot228Pack{maskBase: prot228Mask(id, b, domains), maskExtra: prot228Mask(id, x, domains), baseK: bk, extraK: xk, size: fi.Size(), cost: cost, records: len(es)})
				total += b.allocated(false)
				for _, r := range es {
					loc[r.sha] = append(loc[r.sha], i)
				}
			}
			var roots []prot228Root
			var looseRefs int
			if e = s.eachLiveManifest(nil, func(r liveMan) error {
				parts := [][]int{}
				seen := map[int]bool{}
				add := func(sum [32]byte) {
					if l := loc[sum]; len(l) > 0 {
						parts = append(parts, l)
						for _, i := range l {
							seen[i] = true
						}
					} else {
						looseRefs++
					}
				}
				add(r.hash)
				for _, c := range r.man.Chunks {
					sha, e := decodeHexSHA256(c.SHA256)
					if e != nil {
						return e
					}
					add(sha)
				}
				for i := range seen {
					ps[i].refs++
				}
				if len(parts) > 0 {
					roots = append(roots, prot228Root{parts: parts, bytes: r.man.TotalLength})
				}
				return nil
			}); e != nil {
				t.Fatal(e)
			}
			if len(ps) < 4 || len(roots) == 0 {
				t.Fatal("no actual closure corpus", len(ps), len(roots))
			}
			budget := total / 20 // extra 5% physical allocation of baseline sets
			t.Logf("family=%s actual_packs=%d distinct_pack_referenced_manifests=%d loose_reference_count=%d baseline_alloc=%d extra_budget=%d", profile, len(ps), len(roots), looseRefs, total, budget)
			// All choices at same hard space budget. Baseline/no-extra is an exact
			// geometry model; this is not actual independent fault-domain evidence.
			for _, policy := range []string{"baseline", "density", "roots-per-byte", "uniform-size", "greedy-train-three-loss"} {
				chosen := make([]bool, len(ps))
				spent := int64(0)
				n := 0
				candidates := make([]int, len(ps))
				for i := range candidates {
					candidates[i] = i
				}
				score := func(i int) float64 {
					p := ps[i]
					switch policy {
					case "density":
						return float64(p.records) / float64(p.size)
					case "roots-per-byte":
						return float64(p.refs) / float64(max(1, p.cost))
					case "uniform-size":
						return float64(p.size)
					default:
						return 0
					}
				}
				slices.SortStableFunc(candidates, func(a, b int) int {
					sa, sb := score(a), score(b)
					if sa > sb {
						return -1
					}
					if sa < sb {
						return 1
					}
					return a - b
				})
				if policy != "baseline" && policy != "greedy-train-three-loss" {
					for _, i := range candidates {
						if spent+ps[i].cost <= budget {
							chosen[i] = true
							spent += ps[i].cost
							n++
						}
					}
				}
				if policy == "greedy-train-three-loss" {
					// Select by exact scenario loss delta on three-failure patterns only;
					// report four failures separately as a held-out severity.
					for {
						old, _, _, _, _ := prot228Evaluate(ps, roots, chosen, domains, 3)
						best, bestScore := -1, 0.0
						for i, p := range ps {
							if chosen[i] || spent+p.cost > budget {
								continue
							}
							chosen[i] = true
							after, _, _, _, _ := prot228Evaluate(ps, roots, chosen, domains, 3)
							chosen[i] = false
							s := float64(old-after) / float64(max(1, p.cost))
							if s > bestScore {
								best, bestScore = i, s
							}
						}
						if best < 0 {
							break
						}
						chosen[best] = true
						spent += ps[best].cost
						n++
					}
				}
				for _, width := range []int{2, 3, 4} {
					lost, worst, trials, bytesTotal, bytesWorst := prot228Evaluate(ps, roots, chosen, domains, width)
					if width == 2 && lost != 0 {
						t.Fatal("declared tolerance lost a manifest", policy, lost)
					}
					t.Logf("profile=%s policy=%s upgraded=%d spent=%d loss_width=%d scenarios=%d lost_sum=%d mean=%.4f worst=%d lost_logical_bytes_sum=%d bytes_worst=%d", profile, policy, n, spent, width, trials, lost, float64(lost)/float64(trials), worst, bytesTotal, bytesWorst)
				}
			}
		})
	}
}
