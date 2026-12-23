package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type cache219Identity struct {
	sha  [32]byte
	size int64
}

func cache219Roots(t *testing.T, s *Store) map[cache219Identity]bool {
	t.Helper()
	roots := map[cache219Identity]bool{}
	if err := s.eachLiveManifest(nil, func(m liveMan) error {
		sha, e := decodeHexSHA256(m.man.ObjectSHA256)
		if e != nil {
			return e
		}
		roots[cache219Identity{sha, m.man.TotalLength}] = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// This study does not apply optimizer plans: verify no authority records
	// before treating the manifest census as the complete content set.
	f, e := s.authFiles()
	if e != nil || len(f) != 0 {
		t.Fatal("authority records outside census", len(f), e)
	}
	return roots
}

func cache219Entries(t *testing.T, c *rgPlanCache) map[string]int64 {
	t.Helper()
	c.mu.Lock()
	c.loadSmall()
	c.mu.Unlock()
	m := map[string]int64{}
	for n, e := range c.small {
		m[n] = int64(37 + len(e.payload))
	}
	es, e := os.ReadDir(c.dir)
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range es {
		n := f.Name()
		if len(n) != 65 || n[0] == 'B' || f.IsDir() {
			continue
		}
		fi, e := f.Info()
		if e != nil {
			t.Fatal(e)
		}
		m[n] = fi.Size()
	}
	return m
}
func cache219Digests(t *testing.T, c *rgPlanCache, entries map[string]int64) map[string][32]byte {
	t.Helper()
	out := map[string][32]byte{}
	for name := range entries {
		if z := c.small[name]; z != nil {
			out[name] = sha256.Sum256(z.payload)
			continue
		}
		raw, e := os.ReadFile(filepath.Join(c.dir, name))
		if e != nil {
			t.Fatal(e)
		}
		out[name] = sha256.Sum256(raw)
	}
	return out
}
func cache219Names(c *rgPlanCache, roots map[cache219Identity]bool) map[string]bool {
	out := map[string]bool{}
	for i := range roots {
		for _, k := range []byte{'F', 'E', 'N'} {
			out[rgPlanName(k, c.key(k, rgSizeKey(i.sha, i.size)))] = true
		}
	}
	return out
}
func cache219Sizes(entries map[string]int64, names map[string]bool) (n int, bytes int64) {
	for k, v := range entries {
		if names[k] {
			n++
			bytes += v
		}
	}
	return
}
func TestBacklogCache219PrunedContent(t *testing.T) {
	t.Setenv("ZEROS3_PLAN_CACHE", "64")
	t.Setenv("ZEROS3_PLAN_CACHE_IDENTITY", "exe") // compare one fixed executable and policy
	base := os.Getenv("ZEROS3_BACKLOG_219_ROOT")
	corpus := filepath.Join(base, "wholetrace47/corpus")
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e", "acf2bf82de896654b4f975ba9620f85de9106e7e", "8ac0aa78d7a14b41367e2120a29530ae62e2fdc3"}
	var sources [][]byte
	for _, id := range ids {
		b, e := os.ReadFile(filepath.Join(corpus, id+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		sources = append(sources, b)
		t.Logf("source=%s sha=%x length=%d", id, sha256.Sum256(b), len(b))
	}
	for _, families := range []int{2, 6} {
		t.Run(fmt.Sprint(families), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(filepath.Join(dir, "store"))
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			if e = s.ensureFeature(agFeature); e != nil {
				t.Fatal(e)
			}
			s.writeBinaryManifests = true
			keepBodies := map[string][]byte{}
			for fam := 0; fam < families; fam++ {
				key := fmt.Sprintf("f/%02d/current", fam)
				for v, src := range sources {
					off := fam * (512 << 10)
					body := src[off : off+(512<<10)]
					if _, e = seal199Put(s, "b", key, body, "application/octet-stream", nil); e != nil {
						t.Fatal(e)
					}
					if v == 0 && fam%2 == 0 {
						alias := fmt.Sprintf("alias/%02d", fam)
						if _, e = seal199Put(s, "b", alias, body, "application/octet-stream", nil); e != nil {
							t.Fatal(e)
						}
						keepBodies[alias] = body
					}
					if v == len(sources)-1 {
						keepBodies[key] = body
					}
				}
			}
			before := cache219Roots(t, s)
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", AllowDelta: true, MaxBases: 2, Candidates: 4, Workers: 2, MaxDepth: 3}, Profile: "archive", Algorithm: "global", FastReencode: true}
			run := func(p OptimizePolicy) OptimizeReport {
				at := time.Now()
				r, e := s.AuthorityOptimize(t.Context(), p)
				if e != nil || r.Failed != 0 || r.Reuse == nil {
					t.Fatal(e, r.Failed, r.Reuse)
				}
				t.Logf("scope=%s elapsed=%s reuse=%+v", p.Prefix, time.Since(at), *r.Reuse)
				return r
			}
			run(pol)
			c := s.newPlanCache(pol.norm())
			if c == nil {
				t.Fatal("cache unavailable")
			}
			entries := cache219Entries(t, c)
			if len(entries) == 0 {
				t.Fatal("no real cache entries")
			}
			keep := 1
			pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Prefix: "f/", KeepLast: &keep})
			if e != nil {
				t.Fatal(e)
			}
			if e = s.ApplyHistoryPrune(&pr); e != nil {
				t.Fatal(e)
			}
			after := cache219Roots(t, s)
			dead := map[cache219Identity]bool{}
			for i := range before {
				if !after[i] {
					dead[i] = true
				}
			}
			names := cache219Names(c, dead)
			survivors := cache219Names(c, after)
			for n := range names {
				if survivors[n] {
					t.Fatal("key overlap", n)
				}
			}
			c = s.newPlanCache(pol.norm())
			baseline := cache219Entries(t, c)
			baselineDigest := cache219Digests(t, c, baseline)
			n, b := cache219Sizes(entries, names)
			n0, b0 := cache219Sizes(baseline, names)
			if n == 0 || len(dead) == 0 || n != n0 || b != b0 {
				t.Fatal("unexpected absent/changed dead entries", len(dead), n, n0, b, b0)
			}
			t.Logf("families=%d pruned=%d exact_root_before=%d after=%d dead=%d all_entries=%d dead_FEN_entries=%d dead_FEN_wire_bytes=%d", families, pr.VersionsPruned, len(before), len(after), len(dead), len(baseline), n0, b0)
			// Copy only this owned fixture's disposable cache, while store closed.
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			orig := filepath.Join(dir, "original-cache")
			cacheDir := filepath.Join(s.root, rgPlanCacheDir)
			if e = os.CopyFS(orig, os.DirFS(cacheDir)); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(filepath.Join(dir, "store"))
			if e != nil {
				t.Fatal(e)
			}
			scope := pol
			scope.Bucket = "b"
			scope.Prefix = "f/00/"
			stock := run(scope)
			c = s.newPlanCache(pol.norm())
			postScope := cache219Entries(t, c)
			ns, bs := cache219Sizes(postScope, names)
			t.Logf("ordinary_scoped_remaining_dead=%d wire=%d", ns, bs)
			stockComplete := run(pol)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			if e = os.RemoveAll(cacheDir); e != nil {
				t.Fatal(e)
			}
			if e = os.CopyFS(cacheDir, os.DirFS(orig)); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(filepath.Join(dir, "store"))
			if e != nil {
				t.Fatal(e)
			}
			c = s.newPlanCache(pol.norm())
			got := cache219Entries(t, c)
			if !reflect.DeepEqual(baseline, got) {
				t.Fatal("cache copy differs")
			}
			// Reference only: exact content-only F/E/N entries from complete root census,
			// fixed policy, no authority records, no concurrent planner. Do not purport
			// to purge other policies, dependency keys, or physical secure deletion.
			at := time.Now()
			for name := range names {
				if _, ok := got[name]; !ok {
					continue
				}
				if !c.dropSmall(name) {
					if e = os.Remove(filepath.Join(c.dir, name)); e != nil {
						t.Fatal(e)
					}
				}
			}
			c.flushSmall()
			removedWall := time.Since(at)
			c = s.newPlanCache(pol.norm())
			left := cache219Entries(t, c)
			leftDigest := cache219Digests(t, c, left)
			for k, v := range baseline {
				if names[k] {
					if _, ok := left[k]; ok {
						t.Fatal("dead key survives", k)
					}
				} else if left[k] != v || leftDigest[k] != baselineDigest[k] {
					t.Fatal("non-target entry changed", k)
				}
			}
			for k := range left {
				if _, ok := baseline[k]; !ok {
					t.Fatal("new entry generated", k)
				}
			}
			// All surviving payloads still read through ordinary validation.
			for k := range survivors {
				if _, ok := left[k]; !ok {
					continue
				}
				d, e := hex.DecodeString(k[1:])
				if e != nil {
					t.Fatal(e)
				}
				if c.get(k[0], [32]byte(d)) == nil {
					t.Fatal("invalid surviving entry", k)
				}
			}
			target := run(scope)
			if !reflect.DeepEqual(stock.Planned, target.Planned) {
				t.Fatal("targeted purge changed scoped plan")
			}
			t.Logf("reference_eviction_wall=%s exact_scoped_plan=true remaining_entries=%d", removedWall, len(left))
			targetComplete := run(pol)
			if !reflect.DeepEqual(stockComplete.Planned, targetComplete.Planned) {
				t.Fatal("targeted purge changed complete plan")
			}
			c = s.newPlanCache(pol.norm())
			end := cache219Entries(t, c)
			ne, be := cache219Sizes(end, names)
			t.Logf("native_complete_remaining_dead=%d wire=%d", ne, be)
			proof, e := s.Verify(true)
			if e != nil || !proof.OK() {
				t.Fatal(e, proof.Issues)
			}
			for k, want := range keepBodies {
				_, m, e := s.headServed("b", k)
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, int64(len(want)))
				if e != nil || !bytes.Equal(got, want) {
					t.Fatal(k, e)
				}
			}
		})
	}
}
