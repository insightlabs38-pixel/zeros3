package main

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"testing"
	"time"
)

// df28Lab is a store of fams families of three 192 KiB text versions each, optimized and reclaimed.
func df28Lab(t *testing.T, fams int) *authLab {
	t.Helper()
	l := newAuthLab(t)
	for fam := range fams {
		v := b5Text(uint64(9000+fam), 192<<10)
		for i := range 3 {
			l.put(fmt.Sprintf("f%03d/v%d", fam, i), v)
			v = b5Mutate(v, uint64(fam*100+i), 10)
		}
	}
	l.reclaim()
	df24Optimize(t, l, OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}})
	l.reclaim()
	return l
}

func df28Pass(t *testing.T, l *authLab, p OptimizePolicy) PlanReuse {
	t.Helper()
	rep := df24Optimize(t, l, p)
	if rep.Reuse == nil {
		t.Fatal("no plan cache")
	}
	return *rep.Reuse
}

func df28Misses(r PlanReuse) int {
	return r.FeatureMisses + r.ShortlistMisses + r.EstimateMisses + r.OptionMisses + r.LayoutMisses + r.ReadMisses
}

// df28Warm runs unchanged passes until one misses nothing (the first after publication still prices new
// records) and returns it.
func df28Warm(t *testing.T, l *authLab) PlanReuse {
	t.Helper()
	for range 3 {
		if r := df28Pass(t, l, OptimizePolicy{}); df28Misses(r) == 0 {
			return r
		}
	}
	t.Fatal("unchanged passes do not become warm")
	return PlanReuse{}
}

func df28CacheBytes(t *testing.T, l *authLab) (n int64) {
	ents, _ := os.ReadDir(filepath.Join(l.s.root, rgPlanCacheDir))
	for _, e := range ents {
		n += allocatedBytes(filepath.Join(l.s.root, rgPlanCacheDir, e.Name()))
	}
	return n
}

// TestDF28PlanCacheUpgrade (F10-001): after an upgrade that changes every kind's identity the old key space
// is unreachable. A complete pass reclaims it, so the next unchanged pass is fully warm and the cache holds
// one generation, even when two generations would not fit the budget. (DF45: a new executable alone no longer
// changes the identity of kinds whose producers did not change, so the upgrade here also changes the
// toolchain identity, which every kind binds; TestDF45UpgradeKeepsProducerKinds covers the executable alone.)
func TestDF28PlanCacheUpgrade(t *testing.T) {
	if testing.Short() {
		t.Skip("several optimizer passes")
	}
	orig, origBuild := rgExecSum, rgBuildIdent
	t.Cleanup(func() { rgExecSum, rgBuildIdent = orig, origBuild })
	exe := func(k int) {
		rgExecSum = func() ([32]byte, error) { return sha256.Sum256(fmt.Append(nil, "df28 executable ", k)), nil }
		rgBuildIdent = func() (string, bool) { return fmt.Sprint("df28 toolchain ", k), true }
	}
	exe(0)
	l := df28Lab(t, 24)
	gen := df28Warm(t, l).Bytes
	t.Setenv("ZEROS3_PLAN_CACHE", strconv.FormatInt(gen*3/2>>20+1, 10))
	exe(1)
	p1 := df28Pass(t, l, OptimizePolicy{})
	if p1.Evicted == 0 || p1.Bytes > gen*11/10 {
		t.Fatalf("upgrade pass kept the old generation: %+v (one generation %d)", p1, gen)
	}
	// The first pass could not write while the old generation filled the budget; the second can.
	df28Pass(t, l, OptimizePolicy{})
	if p3 := df28Pass(t, l, OptimizePolicy{}); df28Misses(p3) != 0 || p3.Written != 0 || p3.Evicted != 0 || p3.Bytes > gen*11/10 {
		t.Fatalf("third pass after an upgrade is not warm within one generation: %+v", p3)
	}
}

// TestDF28PlanCacheRetention (F10-006): after a family is deleted and collected, the next complete pass
// drops its entries; the surviving working set is untouched (the following pass misses nothing).
func TestDF28PlanCacheRetention(t *testing.T) {
	if testing.Short() {
		t.Skip("several optimizer passes")
	}
	l := df28Lab(t, 12)
	before := df28Warm(t, l)
	for fam := range 6 {
		for i := range 3 {
			mustOK(t, l.s.DeleteObject("b", fmt.Sprintf("f%03d/v%d", fam, i)))
			delete(l.want, fmt.Sprintf("f%03d/v%d", fam, i))
		}
	}
	l.s.maintPruneHistory(0)
	l.reclaim()
	p := df28Pass(t, l, OptimizePolicy{})
	if p.Evicted == 0 || p.Bytes > before.Bytes*3/4 {
		t.Fatalf("retention left the cache at %d of %d bytes: %+v", p.Bytes, before.Bytes, p)
	}
	if q := df28Pass(t, l, OptimizePolicy{}); df28Misses(q) != 0 || q.Written != 0 {
		t.Fatalf("eviction after retention removed live entries: %+v", q)
	}
	l.exact("after retention")
}

// TestDF28PlanCacheScopedKeeps: a pass scoped to one family cannot tell other families' entries from dead
// ones and keeps them within the budget; the next whole-store pass is still warm.
func TestDF28PlanCacheScopedKeeps(t *testing.T) {
	if testing.Short() {
		t.Skip("several optimizer passes")
	}
	l := df28Lab(t, 8)
	before := df28Warm(t, l)
	p := df28Pass(t, l, OptimizePolicy{AuthPolicy: AuthPolicy{Bucket: "b", Prefix: "f003/"}})
	if p.Evicted != 0 || p.Bytes < before.Bytes {
		t.Fatalf("scoped pass evicted: %+v vs %+v", p, before)
	}
	if q := df28Pass(t, l, OptimizePolicy{}); df28Misses(q) != 0 {
		t.Fatalf("whole pass after a scoped one misses: %+v", q)
	}
}

// TestDF28SpaceGateTrimsPlanCache (F10-002): at the free-space floor the gate removes disposable plan-cache
// entries before it refuses a payload, and refuses only when that is not enough.
func TestDF28SpaceGateTrimsPlanCache(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, rgPlanCacheDir)
	mustOK(t, os.MkdirAll(dir, 0o755))
	for i := range 8 {
		mustOK(t, os.WriteFile(filepath.Join(dir, fmt.Sprintf("%064x", i)), make([]byte, 4096), 0o644))
	}
	g, fs := newDF26Gate(100, 50)
	g.statfs = func(string) (int64, int64, error) {
		ents, _ := os.ReadDir(dir)
		return fs.avail.Load() + int64(8-len(ents))*10, 1 << 40, nil
	}
	// 100 free, floor 50: a 60-byte body needs 10 more; the trim leaves a quarter floor of headroom (12),
	// three entries' worth here, so the next admissions near the floor do not trim again.
	a, err := g.admit(root, 60)
	mustOK(t, err)
	a.release()
	if ents, _ := os.ReadDir(dir); len(ents) != 5 {
		t.Fatalf("trimmed %d entries, want 3", 8-len(ents))
	}
	// 170 free after trimming everything: 200 bytes cannot be admitted.
	if _, err := g.admit(root, 200); err == nil {
		t.Fatal("admitted past the floor")
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 0 {
		t.Fatalf("%d entries left after a refusal", len(ents))
	}
	// nothing left to trim: further refusals near the floor stop listing the directory for a while
	if _, err := g.admit(root, 200); err == nil || !g.idle.After(time.Now()) {
		t.Fatalf("refusal with an empty cache: err=%v idle=%v", err, g.idle)
	}
}

// TestDF28RSIndexExact: the bucketed index equals one comparison sort of every posting, and postings
// returns exactly the run of a fingerprint, for clustered, shared and absent fingerprints.
func TestDF28RSIndexExact(t *testing.T) {
	rng := rand.New(rand.NewPCG(28, 1))
	for trial := range 20 {
		n := 1 + rng.IntN(300)
		feats := make([][]rsFeat, n)
		var pool []uint64
		for range 1 + rng.IntN(2000) {
			h := rng.Uint64()
			if trial%3 == 0 {
				h &= 0xffff_0000_0000_00ff // everything in a few buckets
			}
			pool = append(pool, h)
		}
		for v := range feats {
			for range rng.IntN(64) {
				feats[v] = append(feats[v], rsFeat{h: pool[rng.IntN(len(pool))]})
			}
		}
		x := newRSIndex(rsParams{}, feats, make([]uint8, n))
		var want []rsPost
		for v, fs := range feats {
			for _, f := range fs {
				want = append(want, rsPost{f.h, int32(v)})
			}
		}
		slices.SortFunc(want, func(a, b rsPost) int { return cmp.Or(cmp.Compare(a.h, b.h), cmp.Compare(a.node, b.node)) })
		got := make([]rsPost, len(x.hs))
		for k := range got {
			got[k] = rsPost{x.hs[k], x.nodes[k]}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("trial %d: postings differ", trial)
		}
		for b := range len(x.dir) - 1 {
			lo, hi := x.dir[b], x.dir[b+1]
			if lo > hi || (lo < hi && (x.hs[lo]>>x.shift != uint64(b) || x.hs[hi-1]>>x.shift != uint64(b))) {
				t.Fatalf("trial %d: directory bucket %d wrong", trial, b)
			}
		}
		for q := range 500 {
			h := pool[rng.IntN(len(pool))]
			if q%4 == 0 {
				h ^= 1
			}
			i := sort.Search(len(want), func(k int) bool { return want[k].h >= h })
			j := sort.Search(len(want), func(k int) bool { return want[k].h > h })
			var nodes []int32
			for _, q := range want[i:j] {
				nodes = append(nodes, q.node)
			}
			if got := x.postings(h); !slices.Equal(got, nodes) {
				t.Fatalf("trial %d: postings(%x) = %d entries, want %d", trial, h, len(got), j-i)
			}
		}
	}
}

// TestDF28WarmVerifyExact: verifying shortlists a block of targets ahead, base-major, builds the graph
// target-by-target verification builds (every option of every node), with and without the plan cache, at
// block sizes from one target to the whole store; and it verifies each pair once, as before.
func TestDF28WarmVerifyExact(t *testing.T) {
	l := newAuthLab(t)
	for fam := range 3 {
		v := b5Text(uint64(2800+fam), 96<<10)
		for i := range 9 {
			l.put(fmt.Sprintf("fam%d/k%d", fam, i), v)
			v = b5Mutate(v, uint64(fam*100+i), 6)
		}
	}
	l.reclaim()
	orig := rgWarmBlockBytes
	t.Cleanup(func() { rgWarmBlockBytes = orig })
	for _, cache := range []bool{false, true} {
		pol := func(p OptimizePolicy) OptimizePolicy {
			if !cache {
				p = df24NoCache(p)
			}
			os.RemoveAll(filepath.Join(l.s.root, rgPlanCacheDir)) // each graph from a cold cache
			return p
		}
		ref := df24Graph(t, l.s, pol(OptimizePolicy{noWarmVerify: true}))
		if ref.disc.Verified == 0 {
			t.Fatal("fixture verifies no shortlist")
		}
		for _, blk := range []int64{1, 300 << 10, 64 << 20} {
			rgWarmBlockBytes = blk
			g := df24Graph(t, l.s, pol(OptimizePolicy{}))
			if df24Sig(g) != df24Sig(ref) || g.disc.Verified != ref.disc.Verified {
				t.Fatalf("cache=%v block=%d: graph differs (verified %d vs %d)", cache, blk, g.disc.Verified, ref.disc.Verified)
			}
		}
	}
	// warm plan cache: shortlists and estimates come from it; nothing is verified ahead needlessly
	rgWarmBlockBytes = orig
	ref := df24Graph(t, l.s, OptimizePolicy{noWarmVerify: true})
	g := df24Graph(t, l.s, OptimizePolicy{})
	if df24Sig(g) != df24Sig(ref) || g.disc.Verified != 0 || ref.disc.Verified != 0 {
		t.Fatalf("warm cache: equal=%v verified %d / %d", df24Sig(g) == df24Sig(ref), g.disc.Verified, ref.disc.Verified)
	}
}
