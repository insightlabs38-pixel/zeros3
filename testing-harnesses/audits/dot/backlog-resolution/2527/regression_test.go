package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeGroupSafeClassGeometry2522(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source")
	}
	for _, groups := range [][]string{{"a", "a", "b", "b", "c", "c"}, {"a", "a", "a", "b", "b", "b", "c", "d"}} {
		t.Run(fmt.Sprint(len(groups)), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(filepath.Join(root, "store"))
			must(e)
			must(s.Close())
			var ds []string
			for i, g := range groups {
				dir := filepath.Join(root, fmt.Sprintf("domain-%d", i))
				must(os.Mkdir(dir, 0700))
				ds = append(ds, g+"="+dir)
			}
			storeRoot := filepath.Join(root, "store")
			must(protectInit(storeRoot, protInitOptions{K: 4, M: 2, Domains: ds, SharedDevice: true}))
			cfg, e := readProtectConfig(storeRoot)
			must(e)
			if cfg.tolerates(protGeom{k: cfg.K, m: 1}) != 0 || cfg.tolerates(protGeom{k: cfg.K, m: 2}) < 1 {
				t.Fatal("actual geometry precondition")
			}
			lowK := len(groups)/2 - 1
			if len(groups) == 8 {
				lowK = 3
			}
			if cfg.classDataLimit(1) != lowK {
				t.Fatal("safe class max", cfg.classDataLimit(1), lowK)
			}
			s, e = OpenStore(storeRoot)
			must(e)
			defer s.Close()
			for i, b := range []string{"normal", "selected"} {
				must(s.CreateBucket(b))
				for j := 0; j < 24; j++ {
					at := (i * 3 << 20) + j*65536
					_, e = s.PutObject(b, fmt.Sprint(j), raw[at:at+65536], "", nil)
					must(e)
				}
			}
			s.sealSegments()
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			if !rr.OK() {
				t.Fatal(rr.Issues)
			}
			_, e = s.repack(&rr, repackOptions{TargetBytes: 256 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
			must(e)
			cfg, e = protectSetClass(storeRoot, protClass{Root: "bucket:selected", M: 1}, false)
			must(e)
			for _, m := range []int64{4096, 256 << 10, 8 << 20, 1 << 30} {
				g := cfg.geomFor(m, protNeed{m: 1})
				if g.k > lowK || cfg.tolerates(g) < 1 {
					t.Fatal("unsafe selected shape", g)
				}
			}
			cl, e := s.protClassify(cfg)
			must(e)
			if !cl.complete {
				t.Fatal(cl.why)
			}
			_, e = s.protectSync(context.Background(), 0, nil, nil)
			must(e)
			rc, e := s.protectCommitments(context.Background(), true)
			must(e)
			if !rc.Complete || len(rc.Roots) != 1 || !rc.Roots[0].Met || !strings.Contains(rc.Roots[0].Survives, "(1 declared groups)") {
				t.Fatal("exact scoped receipt", rc)
			}
			places, e := openProtPlaces(storeRoot, cfg, false)
			must(e)
			defer places.close()
			sets, e := scanProtSets(places)
			must(e)
			groupSet := map[string]bool{}
			for _, g := range groups {
				groupSet[g] = true
			}
			low, normal, recoveries := 0, 0, 0
			var helper int64
			snap := s.packSnap()
			for idx, pk := range snap.packs {
				if pk.open || snap.isGone(uint32(idx)) {
					continue
				}
				need := cl.need(cfg, pk.id)
				want, e := os.ReadFile(pk.path)
				must(e)
				var set *protSet
				var shape protGeom
				for _, ss := range sets[pk.id] {
					g := protGeom{k: ss.k, m: ss.m, slice: ss.slice, size: pk.size}
					if need.meets(g, false) && ss.complete(g, places, false) && ss.spread(ss.columns(g, places), places) >= 1 {
						set, shape = ss, g
						break
					}
				}
				if set == nil {
					t.Fatal("actual safe set missing", pk.id)
				}
				if need.m == 1 {
					low++
					if shape.k > lowK || shape.m != 1 {
						t.Fatal("actual class did not select bounded geometry", shape)
					}
				} else {
					normal++
				}
				for group := range groupSet {
					part := *set
					part.files = nil
					for _, f := range set.files {
						if places.all[f.place].group != group {
							part.files = append(part.files, f)
						}
					}
					rd, e := openProtSet(&part, places, "")
					must(e)
					got := make([]byte, len(want))
					_, e = rd.ReadAt(got, 0)
					must(e)
					if !bytes.Equal(got, want) {
						t.Fatal("actual group omission failed", group)
					}
					helper += rd.read
					rd.close()
					recoveries++
				}
			}
			if low == 0 || normal == 0 {
				t.Fatal("actual distinct class packs", low, normal)
			}
			t.Logf("actual declared groups=%d class maximum k=%d base packs=%d lower-parity safe packs=%d exact group-loss recoveries=%d helper=%d", len(groupSet), lowK, normal, low, recoveries, helper)
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}

func TestBacklogClassGroupCapacity2527(t *testing.T) {
	count := 0
	rng := rand.New(rand.NewSource(2527))
	for i := 0; i < 256; i++ {
		n := 2 + rng.Intn(40)
		groups := 1 + rng.Intn(n)
		cfg := protectConfig{K: 1 + rng.Intn(16), M: rng.Intn(5)}
		for j := 0; j < n; j++ {
			g := fmt.Sprint(rng.Intn(groups))
			if j%7 == 0 {
				g = ""
			}
			cfg.Domains = append(cfg.Domains, protDomainConf{ID: fmt.Sprintf("%032x", j+1), Group: g})
		}
		for m := 0; m <= 4; m++ {
			for k := 1; k <= 16; k++ {
				cfg.K = k
				want := min(k, n-m)
				if m > 0 && m != cfg.M {
					for want > 0 && cfg.tolerates(protGeom{k: want, m: m}) == 0 {
						want--
					}
				}
				got := cfg.classDataLimit(m)
				if got != want {
					t.Fatal("exact native capacity", i, k, m, got, want)
				}
				count++
			}
		}
	}
	t.Logf("actual native independent placement equality cases=%d", count)
}
