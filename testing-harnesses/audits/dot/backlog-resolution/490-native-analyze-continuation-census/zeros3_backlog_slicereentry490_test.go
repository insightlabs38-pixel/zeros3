package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestBacklogSliceReentry490(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	paths := []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "elf116-corpus/rg-14.1.1.elf", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "elf116-corpus/rg-15.0.0.elf", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", "elf116-corpus/rg-15.1.0.elf"}
	var data [][]byte
	for _, p := range paths {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		data = append(data, b)
		t.Logf("source=%s bytes=%d sha=%x", p, len(b), sha256.Sum256(b))
	}
	dir := t.TempDir()
	stash := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	s.writeBinaryManifests = true
	if e = s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	for i, b := range data {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", fmt.Sprintf("ver/%02d", i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	state := ce465Immutable(t, s, len(data)-1)
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, AllowRep: true, Order: "newest", Workers: 2, MaxDepth: 3}, Profile: "archive", FastReencode: true, Locality: []int{0, 32}, analyze: true}
	var complete [3]OptimizeReport
	var doneArm [3]bool
	cache := filepath.Join(dir, rgPlanCacheDir)
	// Different advisory directories in same owned immutable authority; only move when closed.
	for arm, budget := range []int64{0, 24 << 20, 64 << 20} {
		q := pol
		q.WorkBudget = budget
		var totalWork int64
		var candidate, rank, extract, verify, encode, search, totalWall float64
		for slice := 0; slice < 24; slice++ {
			before := ce465Immutable(t, s, len(data)-1)
			if before != state {
				t.Fatal("authority state changed")
			}
			at := time.Now()
			r, e := s.AuthorityOptimize(t.Context(), q)
			dt := time.Since(at).Seconds()
			if e != nil || r.Failed != 0 || r.Reuse == nil || r.Reuse.Corrupt != 0 {
				t.Fatal("valid dry analysis", e, r.Failed)
			}
			if ce465Immutable(t, s, len(data)-1) != state {
				t.Fatal("dry pass changed state")
			}
			totalWork += r.WorkBytes
			candidate += r.CandidateSeconds
			encode += r.EncodeSeconds
			search += r.SearchSeconds
			totalWall += dt
			if r.Discovery != nil {
				rank += r.Discovery.RankSeconds
				extract += r.Discovery.ExtractSeconds
				verify += r.Discovery.VerifySeconds
			}
			j, _ := json.Marshal(struct {
				Discovery *DiscoveryStats
				Reuse     *PlanReuse
			}{r.Discovery, r.Reuse})
			t.Logf("arm=%d budget=%d slice=%d work=%d deferred=%d options=%d current=%d planned=%d candidate=%.6f search=%.6f encode=%.6f wall=%.6f source_hits=%d source_misses=%d detail=%s", arm, budget, slice, r.WorkBytes, r.Deferred, r.Options, r.Current.Bytes, r.Planned.Bytes, r.CandidateSeconds, r.SearchSeconds, r.EncodeSeconds, dt, r.SourceHits, r.SourceMisses, j)
			if r.Deferred == 0 {
				complete[arm] = r
				doneArm[arm] = true
				break
			}
			if r.WorkBytes == 0 && r.Reuse.Written == 0 {
				t.Log("no-progress slice; bounded diagnostic stop")
				break
			}
		}
		t.Logf("arm=%d complete=%t total_work=%d candidate=%.6f extract=%.6f rank=%.6f verify=%.6f encode=%.6f search=%.6f wall=%.6f", arm, doneArm[arm], totalWork, candidate, extract, rank, verify, encode, search, totalWall)
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s = nil
		if _, e = os.Stat(cache); e == nil {
			if e = os.Rename(cache, filepath.Join(stash, fmt.Sprintf("cache-%d", arm))); e != nil {
				t.Fatal(e)
			}
		} else if !os.IsNotExist(e) {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
	}
	if !doneArm[0] {
		t.Fatal("unlimited native reference incomplete")
	}
	for i := 1; i < 3; i++ {
		if doneArm[i] {
			a, b := complete[0], complete[i]
			exact := a.Current == b.Current && a.Planned == b.Planned && a.Options == b.Options && reflect.DeepEqual(a.Changes, b.Changes)
			t.Logf("arm=%d complete_same_state_plan_exact=%t options=%d/%d bytes=%d/%d", i, exact, a.Options, b.Options, a.Planned.Bytes, b.Planned.Bytes)
		}
	}
	// Apply only the ordinary unlimited reference, not a partial analysis.
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = nil
	if e = os.Rename(filepath.Join(stash, "cache-0"), cache); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	q := pol
	q.analyze = false
	q.Apply = true
	r, e := s.AuthorityOptimize(t.Context(), q)
	if e != nil || r.Failed != 0 {
		t.Fatal("ordinary apply", e)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	for i, b := range data {
		o447Check(t, s, fmt.Sprintf("ver/%02d", i), b)
	}
	o447Deep(t, s)
}
