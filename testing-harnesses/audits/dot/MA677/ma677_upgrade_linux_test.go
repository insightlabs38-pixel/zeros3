package main

import (
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA677JointCacheUpgradeCost(t *testing.T) {
	// Only the test changes executable/producer identity to emulate reopening
	// an established cache, using values taken from both exact Go sources.
	stock, e := os.ReadFile(os.Getenv("MA674_STOCK"))
	mustOK(t, e)
	compat, _, e := df45ProducerSums(stock)
	mustOK(t, e)
	native := rgProducerSums
	if !rgSourceVerified() {
		t.Fatal("candidate source receipt must be real")
	}
	defer func() { rgProducerSums = native; poolPlan670 = false; poolRead676 = false }()
	for _, k := range []byte{'D', 'E', 'O', 'P', 'R', 'S'} {
		if native[k] == "" || compat[k] == native[k] {
			t.Fatalf("unexpected finalized identity for %c", k)
		}
	}
	l := df24Lab(t)
	want := df24Sig(df24Graph(t, l.s, df24NoCache(OptimizePolicy{})))
	seq := []struct {
		tag       string
		old, pool bool
		exe       int
	}{
		{"stock-cold", true, false, 0},
		{"stock-warm", true, false, 0},
		{"changed-compiled", false, true, 1},
		{"new-warm", false, true, 1},
	}
	for _, r := range seq {
		if r.old {
			rgProducerSums = compat
		} else {
			rgProducerSums = native
		}
		poolPlan670 = r.pool
		poolRead676 = r.pool
		df45SetExe(t, r.exe)
		var a, b runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&a)
		started := time.Now()
		g := df24Graph(t, l.s, OptimizePolicy{})
		ns := time.Since(started).Nanoseconds()
		runtime.ReadMemStats(&b)
		if x := df24Sig(g); x != want {
			t.Fatalf("graph changed in phase %s", r.tag)
		}
		st := g.pc.st
		t.Logf("MA677 tag=%s plan=%x alloc=%d ns=%d all_plan_cache=%+v", r.tag, want, b.TotalAlloc-a.TotalAlloc, ns, st)
		if r.tag == "stock-warm" || r.tag == "new-warm" {
			if st.OptionHits == 0 || st.OptionMisses != 0 {
				t.Fatalf("warm state lost: %+v", st)
			}
		}
		if r.tag == "changed-compiled" && st.OptionMisses == 0 {
			t.Fatal("changed synthetic executable did not price real upgrade")
		}
	}
}
