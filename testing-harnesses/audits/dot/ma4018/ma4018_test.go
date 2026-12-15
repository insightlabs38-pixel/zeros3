package main

import (
	"context"
	"os"
	"runtime"
	"testing"
)

func TestMA4018PlannerProfile(t *testing.T) {
	arm := os.Getenv("MA4018_ARM")
	if arm != "setup" && arm != "stock" && arm != "no-zn7" {
		t.Fatalf("unknown arm %q", arm)
	}
	l, _ := df110History(t)
	l.close()
	l.open()
	runtime.GC()
	if arm == "setup" {
		t.Log("MA4018 exact: baseline fixture established")
		return
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	p := df110ZN7Policy(arm == "no-zn7")
	p.Apply = false
	p.noPlanCache = true
	r, e := l.s.AuthorityOptimize(context.Background(), p)
	runtime.ReadMemStats(&after)
	mustOK(t, e)
	if r.Failed != 0 || r.Nodes != 4 || r.Applied != 0 || r.Written != 0 {
		t.Fatalf("bad dry run: %+v", r)
	}
	if arm == "stock" && (r.ZN7 == nil || r.ZN7.Options < 1) {
		t.Fatal("no real ZN7 work offered")
	}
	if arm == "no-zn7" && r.ZN7 != nil && r.ZN7.Options > 0 {
		t.Fatal("NoZN7 still offered ZN7")
	}
	z := 0
	if r.ZN7 != nil {
		z = r.ZN7.Options
	}
	t.Logf("MA4018 exact: arm=%s nodes=%d options=%d zn7=%d planned=%d alloc=%d calls=%d gc=%d", arm, r.Nodes, r.Options, z, r.Planned.Bytes, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, after.NumGC-before.NumGC)
}
