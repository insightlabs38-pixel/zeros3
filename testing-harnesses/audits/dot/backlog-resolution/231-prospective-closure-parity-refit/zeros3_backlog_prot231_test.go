package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type prot231Inventory struct {
	packs []prot228Pack
	idx   map[[32]byte][]int
	total int64
}

func prot231Capture(t *testing.T, s *Store, domains int) prot231Inventory {
	t.Helper()
	inv := prot231Inventory{idx: map[[32]byte][]int{}}
	files, e := listPackInventory(s.root, s.formatSnapshot().StoreFormatVersion)
	if e != nil {
		t.Fatal(e)
	}
	cfgBase := &protectConfig{K: 4, M: 2, Slice: protDefaultSlice, Column: protDefaultColumn, Domains: make([]protDomainConf, domains)}
	cfgExtra := &protectConfig{K: 4, M: 3, Slice: protDefaultSlice, Column: protDefaultColumn, Domains: make([]protDomainConf, domains)}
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
		cost := x.allocated(false) - b.allocated(false)
		if cost < 0 {
			t.Fatal("negative upgrade cost")
		}
		i := len(inv.packs)
		inv.packs = append(inv.packs, prot228Pack{maskBase: prot228Mask(id, b, domains), maskExtra: prot228Mask(id, x, domains), baseK: bk, extraK: xk, size: fi.Size(), cost: cost, records: len(es)})
		inv.total += b.allocated(false)
		for _, r := range es {
			inv.idx[r.sha] = append(inv.idx[r.sha], i)
		}
	}
	return inv
}
func prot231Roots(t *testing.T, s *Store, inv prot231Inventory) ([]prot228Root, []int64) {
	t.Helper()
	// Exact current graph references with pack inventory frozen; no synthetic
	// root lifetime assumptions and no native erasure policy modifications.
	var roots []prot228Root
	weighted := make([]int64, len(inv.packs))
	for i := range inv.packs {
		inv.packs[i].refs = 0
	}
	if e := s.eachLiveManifest(nil, func(r liveMan) error {
		parts := [][]int{}
		seen := map[int]bool{}
		add := func(sha [32]byte) error {
			l := inv.idx[sha]
			if len(l) == 0 {
				return fmt.Errorf("non-pack reference outside fixture")
			}
			parts = append(parts, l)
			for _, i := range l {
				seen[i] = true
			}
			return nil
		}
		if e := add(r.hash); e != nil {
			return e
		}
		for _, v := range r.man.Chunks {
			sha, e := decodeHexSHA256(v.SHA256)
			if e != nil {
				return e
			}
			if e = add(sha); e != nil {
				return e
			}
		}
		for i := range seen {
			inv.packs[i].refs++
			weighted[i] += r.man.TotalLength
		}
		roots = append(roots, prot228Root{parts: parts, bytes: r.man.TotalLength})
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return roots, weighted
}
func prot231Select(ps []prot228Pack, weights []int64, budget int64, byBytes bool) []bool {
	ids := make([]int, len(ps))
	for i := range ids {
		ids[i] = i
	}
	score := func(i int) float64 {
		if byBytes {
			return float64(weights[i]) / float64(max(1, ps[i].cost))
		}
		return float64(ps[i].refs) / float64(max(1, ps[i].cost))
	}
	slices.SortStableFunc(ids, func(a, b int) int {
		sa, sb := score(a), score(b)
		if sa > sb {
			return -1
		}
		if sa < sb {
			return 1
		}
		return a - b
	})
	var spent int64
	out := make([]bool, len(ps))
	for _, i := range ids {
		if ps[i].refs == 0 {
			continue
		}
		if spent+ps[i].cost <= budget {
			out[i] = true
			spent += ps[i].cost
		}
	}
	return out
}
func TestBacklogProt231Prospective(t *testing.T) {
	const domains = 8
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
	rng := rand.New(rand.NewPCG(231, 19))
	var snapID string
	for i := 0; i < 640; i++ {
		size := 4 << 10
		if i%8 == 0 {
			size = 320 << 10
		}
		body := make([]byte, size)
		for j := range body {
			body[j] = byte(rng.Uint32())
		}
		if i%8 != 0 {
			for j := range body {
				body[j] = byte((j + i%17) % 251)
			}
		}
		key := fmt.Sprintf("objects/%04d", i%160)
		if _, e = seal199Put(s, "b", key, body, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
		if i == 319 {
			entries, e := s.captureSnapshotEntries("b", "")
			if e != nil {
				t.Fatal(e)
			}
			snapID = newUUIDv7()
			if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snapID, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}); e != nil {
				t.Fatal(e)
			}
		}
	}
	s.sealSegments()
	inv := prot231Capture(t, s, domains)
	budget := inv.total / 20
	roots, weights := prot231Roots(t, s, inv)
	oldCount := prot231Select(inv.packs, weights, budget, false)
	oldBytes := prot231Select(inv.packs, weights, budget, true)
	base := make([]bool, len(inv.packs))
	logCase := func(epoch, policy string, chosen []bool) {
		var spent int64
		unneeded, n := 0, 0
		for i, v := range chosen {
			if v {
				spent += inv.packs[i].cost
				n++
				if inv.packs[i].refs == 0 {
					unneeded++
				}
			}
		}
		if spent > budget {
			t.Fatal("budget")
		}
		for _, width := range []int{2, 3, 4} {
			lost, worst, trials, byteSum, byteWorst := prot228Evaluate(inv.packs, roots, chosen, domains, width)
			if width == 2 && lost != 0 {
				t.Fatal("two-loss semantics")
			}
			t.Logf("epoch=%s policy=%s packs=%d roots=%d upgraded=%d unused=%d spent=%d scope=%d trials=%d mean_lost=%.3f worst=%d mean_bytes=%.0f worst_bytes=%d", epoch, policy, len(inv.packs), len(roots), n, unneeded, spent, width, trials, float64(lost)/float64(trials), worst, float64(byteSum)/float64(trials), byteWorst)
		}
	}
	logCase("T0", "baseline", base)
	logCase("T0", "count", oldCount)
	logCase("T0", "bytes", oldBytes)
	for _, epoch := range []string{"prune", "snapshot-delete"} {
		if epoch == "prune" {
			keep := 1
			pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
			if e != nil {
				t.Fatal(e)
			}
			if e = s.ApplyHistoryPrune(&pr); e != nil {
				t.Fatal(e)
			}
		} else {
			if e = s.deleteSnapshot(snapID); e != nil {
				t.Fatal(e)
			}
		}
		p, e := s.Verify(true)
		if e != nil || !p.OK() {
			t.Fatal(e, p.Issues)
		}
		// No physical collection or new writes: compare prospective T0 choices
		// on a real changed root closure against a new optimizer view.
		now := prot231Capture(t, s, domains)
		if len(now.packs) != len(inv.packs) {
			t.Fatal("fixture inventory changed")
		}
		// Native inventory order must be unchanged; compare every part membership.
		for sha, inds := range inv.idx {
			if !slices.Equal(inds, now.idx[sha]) {
				t.Fatal("pack ordering changed")
			}
		}
		roots, weights = prot231Roots(t, s, inv)
		logCase(epoch, "baseline", base)
		logCase(epoch, "frozen-count", oldCount)
		logCase(epoch, "frozen-bytes", oldBytes)
		newCount, newBytes := prot231Select(inv.packs, weights, budget, false), prot231Select(inv.packs, weights, budget, true)
		logCase(epoch, "refit-count", newCount)
		logCase(epoch, "refit-bytes", newBytes)
		for _, c := range []struct {
			name     string
			old, new []bool
		}{{"count", oldCount, newCount}, {"bytes", oldBytes, newBytes}} {
			changes := 0
			var sourceBytes, addedBytes int64
			for i := range c.old {
				if c.old[i] != c.new[i] {
					changes++
					sourceBytes += inv.packs[i].size
					if c.new[i] {
						addedBytes += inv.packs[i].cost
					}
				}
			}
			t.Logf("epoch=%s objective=%s reclassifications=%d source_pack_bytes_touched=%d modeled_added_parity_bytes=%d", epoch, c.name, changes, sourceBytes, addedBytes)
		}
	}
}
