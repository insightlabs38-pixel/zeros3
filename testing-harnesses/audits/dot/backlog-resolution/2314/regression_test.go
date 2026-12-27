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

func TestBacklogNativeProjectedRebase2314(t *testing.T) {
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
	targetMan := put("focus", "history", target)
	_, e = s.AuthorityMigrate(AuthPolicy{Bucket: "focus", Prefix: "history", Apply: true, AllowDelta: true, MinSaving: .001, MinObject: 32768, MaxDepth: 1, MaxBases: 1, Candidates: 4, Workers: 2, Order: "oldest"})
	must(e)
	anchor := bytes.Clone(raw[2<<20 : 3<<20])
	put("focus", "history", anchor)
	keep := 1
	pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "focus", Key: "history", KeepLast: &keep})
	must(e)
	must(s.ApplyHistoryPrune(&pr))
	created := 0
	for _, sz := range []int{128, 2048} {
		for ; created < sz; created++ {
			at := created * 97313 % (len(raw) - (32 << 10))
			p := bytes.Clone(raw[at : at+(32<<10)])
			if created%8 == 0 {
				copy(p[:16<<10], base[:16<<10])
			}
			p = append(p, []byte(fmt.Sprintf("native row %d", created))...)
			m := put("others", fmt.Sprintf("obj/%04d", created), p)
			must(s.authEnsurePin(&authObj{sha: sha256.Sum256(p), man: m}))
		}
		files, e := s.authFiles()
		must(e)
		var expected *AuthRebaseReport
		for rep := 0; rep < 3; rep++ {
			for j := 0; j < 2; j++ {
				arm := (rep + j) % 2
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				start := time.Now()
				var p AuthRebaseReport
				if arm == 0 {
					p, e = s.stockAuthorityRebase2314(context.Background(), "focus", "history", false, 0, 0)
				} else {
					p, e = s.authorityRebase(context.Background(), "focus", "history", false, 0, 0)
				}
				must(e)
				wall := time.Since(start)
				runtime.ReadMemStats(&after)
				q := p
				q.Elapsed = 0
				if expected == nil {
					expected = &q
				} else if q != *expected {
					t.Fatal("exact native dry plan", q, *expected)
				}
				t.Logf("actual body_records=%d unrelated=%d arm=%d rep=%d target=%d rebase=%d freed=%d added=%d staging=%d alloc=%d wall=%s", len(files), sz, arm, rep, q.Targets, q.Rebased, q.FreedRecordBytes, q.AddedBytes, q.StagingBytes, after.TotalAlloc-before.TotalAlloc, wall)
			}
		}
		// Ordinary noneligible scope likewise exactly refuses an unnecessary plan.
		a, e := s.stockAuthorityRebase2314(t.Context(), "others", "obj/0000", false, 0, 0)
		must(e)
		b, e := s.authorityRebase(t.Context(), "others", "obj/0000", false, 0, 0)
		must(e)
		a.Elapsed = 0
		b.Elapsed = 0
		if a != b {
			t.Fatal("noneligible exact scope")
		}
		current, e := s.manifestBytes(targetMan)
		must(e)
		if !bytes.Equal(current, target) {
			t.Fatal("exact retained authority bytes")
		}
		_, now, e := s.GetObject("focus", "history")
		must(e)
		if !bytes.Equal(now, anchor) {
			t.Fatal("exact current unchanged")
		}
		after, e := s.authFiles()
		must(e)
		if len(after) != len(files) {
			t.Fatal("dry plan changed committed records")
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
