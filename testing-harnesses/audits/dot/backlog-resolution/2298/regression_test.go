package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogProjectedRebaseCensus2298(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("focus"))
	must(s.KeepVersions("focus"))
	must(s.CreateBucket("others"))
	base := bytes.Clone(raw[:1<<20])
	target := bytes.Clone(base)
	for at := 4096; at < len(target); at += 4096 {
		target[at] ^= 1
	}
	put := func(bucket, key string, p []byte) manifestV1 {
		o, e := s.PutObject(bucket, key, p, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
		must(e)
		return m
	}
	put("focus", "history", base)
	put("focus", "history", target)
	rep, e := s.AuthorityMigrate(AuthPolicy{Bucket: "focus", Prefix: "history", Apply: true, AllowDelta: true, MinSaving: .001, MinObject: 32768, MaxDepth: 1, MaxBases: 1, Candidates: 4, Workers: 2, Order: "oldest"})
	must(e)
	anchor := bytes.Clone(raw[2<<20 : 3<<20])
	put("focus", "history", anchor)
	keep := 1
	pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "focus", Key: "history", KeepLast: &keep})
	must(e)
	must(s.ApplyHistoryPrune(&pr))
	for i := 0; i < 128; i++ {
		// Real source spans; some repeat prefixes from the expired pin and many
		// unrelated source regions. Keys and suffixes distinguish body identities.
		at := (i * 97313) % (len(raw) - (128 << 10))
		p := bytes.Clone(raw[at : at+(128<<10)])
		if i%8 == 0 {
			copy(p[:64<<10], base[:64<<10])
		}
		p = append(p, []byte(fmt.Sprintf("native row %d", i))...)
		m := put("others", fmt.Sprintf("obj/%03d", i), p)
		must(s.authEnsurePin(&authObj{sha: sha256.Sum256(p), man: m}))
	}
	rr, e := s.reachabilityScanOpts(reachOpts{dependencies: true})
	must(e)
	if !rr.OK() || rr.directChunks == nil {
		t.Fatal("actual verified reachability", rr.OK())
	}
	manifests := map[[32]byte]manifestV1{}
	must(s.eachLiveManifest(func(b, k string) bool { return b == "focus" && k == "history" }, func(lm liveMan) error {
		sha, e := decodeHexSHA256(lm.man.ObjectSHA256)
		if e != nil {
			return e
		}
		manifests[sha] = lm.man
		return nil
	}))
	var records = map[[32]byte]*authRecord{}
	children := map[[32]byte][][32]byte{}
	for _, id := range rr.AuthLive {
		sha, e := decodeHexSHA256(id)
		must(e)
		rec, e := s.authLoad(sha)
		must(e)
		if rec == nil {
			t.Fatal("record absent")
		}
		records[sha] = rec
		for _, base := range rec.Bases {
			children[base.SHA] = append(children[base.SHA], sha)
		}
	}
	candidates := map[[32]byte]bool{}
	projection := map[[32]byte]bool{}
	for sha, rec := range records {
		dependents := children[sha]
		if rr.authRoots[sha] || rec.Form != authFormPin || len(dependents) == 0 || len(dependents) > 8 {
			continue
		}
		eligible := true
		for _, id := range dependents {
			m, in := manifests[id]
			r := records[id]
			if !in || m.TotalLength > 32<<20 || !rr.authRoots[id] || len(children[id]) != 0 || r.Form != authFormDelta || len(r.Bases) != 1 {
				eligible = false
				break
			}
		}
		if eligible {
			candidates[sha] = true
			for _, p := range rec.Pieces {
				if !rr.directChunks.has(p.SHA) {
					projection[p.SHA] = true
				}
			}
		}
	}
	if len(candidates) == 0 || len(projection) == 0 {
		t.Fatalf("fixture did not produce actual eligible pin: records=%d manifests=%d report=%+v", len(records), len(manifests), rep)
	}
	t.Logf("actual authority records=%d eligible pins=%d projected=%d", len(records), len(candidates), len(projection))
	var expected map[[32]byte]int
	for rep := 0; rep < 3; rep++ {
		for j := 0; j < 2; j++ {
			arm := (rep + j) % 2
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			counts := map[[32]byte]int{}
			refsN := 0
			for _, id := range rr.AuthLive {
				sha, e := decodeHexSHA256(id)
				must(e)
				refs, e := s.authRecordChunks(records[sha])
				must(e)
				refsN += len(refs)
				seen := make(map[[32]byte]bool)
				if arm == 0 {
					seen = make(map[[32]byte]bool, len(refs))
				}
				for _, c := range refs {
					sum, e := decodeHexSHA256(c.SHA256)
					must(e)
					if arm == 1 && !projection[sum] {
						continue
					}
					if !seen[sum] {
						seen[sum] = true
						if arm == 0 || counts[sum] < 2 {
							counts[sum]++
						}
					}
				}
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&after)
			if arm == 0 && expected == nil {
				expected = counts
			}
			for x := range projection {
				if min(2, expected[x]) != min(2, counts[x]) {
					t.Fatal("singleton exact owner", x)
				}
			}
			t.Logf("arm=%d rep=%d full_ref_rows=%d retained=%d alloc=%d wall=%s", arm, rep, refsN, len(counts), after.TotalAlloc-before.TotalAlloc, elapsed)
		}
	}
	plan, e := s.authorityRebase(context.Background(), "focus", "history", false, 0, 0)
	must(e)
	_, body, e := s.GetObject("focus", "history")
	must(e)
	if !bytes.Equal(body, anchor) {
		t.Fatal("current authority unchanged")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual unchanged stock dry plan %+v", plan)
}
