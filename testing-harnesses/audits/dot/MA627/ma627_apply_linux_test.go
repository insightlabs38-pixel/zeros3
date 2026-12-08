package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func ma627Key(i int) string {
	return fmt.Sprintf("%s/%06d", [...]string{"hot", "cold", "warm"}[i%3], i)
}

func ma627NewOwnedSeed(t *testing.T, dir string, n int, production bool) {
	t.Helper()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("site"))
	// Populate two retained versions and a snapshot, with a part shared
	// by history and the otherwise independent active multipart root.
	mustPutObject(t, s, "site", "app.js", tierJoin("a", "d"), "text/javascript", nil)
	mustPutObject(t, s, "site", "app.js", tierJoin("a", "b"), "text/javascript", nil)
	tierPublishSnapshot(t, s, "site")
	mustPutObject(t, s, "site", "app.js", tierJoin("a", "c"), "text/javascript", nil)
	id, e := s.CreateMultipartUpload("site", "upload/big", "application/octet-stream", nil)
	mustOK(t, e)
	ing, e := s.ingestStream(bytes.NewReader(tierSeg("d")), true, ingestOptions{})
	mustOK(t, e)
	_, e = s.commitPart("site", "upload/big", id, 1, ing)
	mustOK(t, e)
	for i := range n {
		mustPutObject(t, s, "site", ma627Key(i), genRandomBytes(int64(627001+i), 8192), "application/octet-stream", nil)
		if production && i%24 == 23 {
			s.sealSegments()
		}
	}
	if production {
		s.sealSegments()
	}
	mustOK(t, s.Close())
	if !production {
		c, e := compactStore(dir, compactOptions{TargetBytes: 192 << 10, MinBytes: 0})
		mustOK(t, e)
		if c.PacksWritten < 3 {
			t.Fatalf("loose-origin fixture did not pack: %d", c.PacksWritten)
		}
	}
	tierMustSet(t, dir, "current", "site", "cold/", "cold")
	tierMustSet(t, dir, "current", "site", "warm/", "warm")
}

func TestMA627CreateSeeds(t *testing.T) {
	dir := os.Getenv("MA627_CREATE")
	n := 192
	if dir == "" {
		t.Skip("owned seed output directory required")
	}
	if os.Getenv("MA627_SCALE") == "1" {
		n = 1536
	}
	t.Run("loose", func(t *testing.T) {
		useLooseLayout(t, "ordinary compaction of loose records before Apply")
		ma627NewOwnedSeed(t, dir+"/loose", n, false)
	})
	t.Run("production", func(t *testing.T) {
		useProductionLayout(t)
		setSmallObjectPolicyForTest(t, true)
		ma627NewOwnedSeed(t, dir+"/production", n, true)
	})
}

func ma627CheckMembership(t *testing.T, s *Store, production bool) {
	t.Helper()
	tg := &tierTargets{raw616: map[[32]byte]chunkWant{}}
	pol, e := loadTierPolicy(s.root)
	mustOK(t, e)
	rr, e := s.tierPlacementScan618(tg, pol.resolver(), true)
	mustOK(t, e)
	if !rr.OK() || rr.tbl == nil || rr.manTbl == nil || rr.tbl.len() == 0 || (production && rr.manTbl.len() == 0) {
		t.Fatalf("membership setup not strict: ok=%t issues=%v", rr.OK(), rr.Issues)
	}
	old, now := liveSetFromMap(rr.live()), rr.liveSet()
	if old.anyManifests() != now.anyManifests() {
		t.Fatal("manifest-presence differs")
	}
	var records int
	for _, p := range s.packSnap().packs {
		_, es, e := loadPackFile(p.path)
		mustOK(t, e)
		for _, e := range es {
			records++
			if old.has(e.sha) != now.has(e.sha) || old.hasManifest(e.sha) != now.hasManifest(e.sha) {
				t.Fatalf("carry membership mismatch at %x", e.sha)
			}
		}
	}
	if records < 24 {
		t.Fatalf("fixture contains only %d packed membership probes", records)
	}
}

func TestMA627ApplyPaired(t *testing.T) {
	seed := os.Getenv("MA627_SEED")
	if seed == "" {
		t.Skip("owned pinned seed required")
	}
	order := []string{"loose", "production"}
	if os.Getenv("MA627_REVERSE") == "1" {
		order[0], order[1] = order[1], order[0]
	}
	reps := 1
	if os.Getenv("MA627_SCALE") == "1" {
		reps = 5
	}
	for _, shape := range order {
		t.Run(shape, func(t *testing.T) {
			for sample := range reps {
				dir := t.TempDir()
				mustOK(t, os.CopyFS(dir, os.DirFS(seed+"/"+shape)))
				if sample == 0 {
					s, e := OpenStore(dir)
					mustOK(t, e)
					ma627CheckMembership(t, s, shape == "production")
					mustOK(t, s.Close())
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				var flush int
				testHook = func(point string) {
					if point == hookRebalancePublished {
						flush++
					}
				}
				cpu, start := ma483CPU(t), time.Now()
				report, e := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: 64 << 10})
				cost, elapsed := ma483CPU(t)-cpu, time.Since(start)
				runtime.ReadMemStats(&b)
				testHook = nil
				mustOK(t, e)
				if !report.LiveSetOK || report.PacksDeleted < 3 || flush < 3 || report.RootCounts["history"] != 2 || report.RootCounts["snapshot"] != 1 || report.RootCounts["multipart"] != 1 {
					t.Fatalf("unrepresentative apply: flush=%d report=%+v", flush, report)
				}
				tierCheckFixture(t, dir)
				tierAssertConverged(t, dir)
				s, e := OpenStore(dir)
				mustOK(t, e)
				for _, i := range []int{0, 1, 2, 31, 32, 33, 189, 190, 191} {
					_, got, e := s.GetObject("site", ma627Key(i))
					mustOK(t, e)
					if !bytes.Equal(got, genRandomBytes(int64(627001+i), 8192)) {
						t.Fatalf("read %d differs", i)
					}
				}
				uploads := s.snapshotUploads()
				if len(uploads) != 1 || len(uploads[0].parts) != 1 {
					t.Fatal("active multipart root missing after apply")
				}
				type packProof struct {
					Tier, ID string
					SHA      [32]byte
				}
				var proof []packProof
				for _, p := range s.packSnap().packs {
					data, e := os.ReadFile(p.path)
					mustOK(t, e)
					proof = append(proof, packProof{p.tier.String(), p.id, sha256.Sum256(data)})
				}
				mustOK(t, s.Close())
				reportJSON, e := json.Marshal(report)
				mustOK(t, e)
				packJSON, e := json.Marshal(proof)
				mustOK(t, e)
				t.Logf("MA627 shape=%s sample=%d cpuNS=%d wallNS=%d allocB=%d flush=%d packs=%d report=%x fileSet=%x", shape, sample, cost, elapsed, b.TotalAlloc-a.TotalAlloc, flush, len(proof), sha256.Sum256(reportJSON), sha256.Sum256(packJSON))
			}
		})
	}
}
