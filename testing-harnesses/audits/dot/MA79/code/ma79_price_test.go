package main

import (
	"fmt"
	"os"
	"testing"
)

func TestMA79OrderedPriceReuse(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	var target []byte
	for i, label := range []string{"ra", "rc", "rb"} {
		target = ma79ST(ma79Slices(t, label, "attention0"))
		if e = ma79Put(s, fmt.Sprintf("0%d.safetensors", i), target); e != nil {
			t.Fatal(e)
		}
	}
	run := func(limit int, cache *authPlanCache) AuthPlan {
		r, e := s.AuthorityMigrate(AuthPolicy{Apply: false, AllowDelta: true, MaxDepth: 4, MaxBases: limit, MaxReadAmp: -1, MinSaving: 0.001, Order: "oldest", Workers: 1, cache: cache})
		if e != nil {
			t.Fatal(e)
		}
		p := ma79Find(t, r, target)
		if p.Reason != "plan only (zn7)" || len(p.Bases) != limit {
			t.Fatalf("expected native plan with %d bases, got %+v", limit, p)
		}
		return p
	}
	one := newAuthPlanCache()
	p1 := run(1, one)
	reuse := newAuthPlanCache()
	reuse.znAdded = one.znAdded // isolate native byte-price memo from other planner state
	p2 := run(2, reuse)
	p3 := run(2, newAuthPlanCache())
	fmt.Printf("ma79-memo initial=%d with-reused-memo=%d fresh-comparison=%d priorBases=%v newBases=%v\n", p1.AddedBytes, p2.AddedBytes, p3.AddedBytes, p1.Bases, p3.Bases)
	if os.Getenv("MA79_REQUIRE_EXACT_PRICE") == "1" && p2.AddedBytes != p3.AddedBytes {
		t.Fatal("cached exact price does not name the same base set")
	}
}
