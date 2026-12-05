package main

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA64IsolatedWarm(t *testing.T) {
	root, work, phase, fam := os.Getenv("MA64_FIXTURES"), os.Getenv("MA64_WARM_STORE"), os.Getenv("MA64_WARM_PHASE"), os.Getenv("MA64_FAMILY")
	if root == "" || work == "" || phase == "" {
		t.Skip("explicit generated scratch warm stores required")
	}
	if fam != "text-wide" && fam != "ladder-wide" {
		t.Fatal("wide fixture required")
	}
	if phase == "seed" {
		mustOK(t, os.Mkdir(work, 0700))
		mustOK(t, os.CopyFS(work, os.DirFS(filepath.Join(root, fam))))
	} else if phase != "warm" {
		t.Fatal("unknown phase")
	}
	l := &authLab{t: t, dir: work}
	l.open()
	defer l.close()
	p := OptimizePolicy{Profile: "archive", Algorithm: "global", Discovery: "region"}
	if phase == "seed" {
		r := ma64Plan(t, l, p)
		if r.Reuse.Written == 0 {
			t.Fatal("expected initial cold seed")
		}
		d := ma64Digest(t, r)
		mustOK(t, os.WriteFile(work+".plan", []byte(hex.EncodeToString(d[:])), 0600))
		return
	}
	wanted, err := os.ReadFile(work + ".plan")
	mustOK(t, err)
	for j := 0; j < 7; j++ {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		r := ma64Plan(t, l, p)
		ns := time.Since(start).Nanoseconds()
		runtime.ReadMemStats(&b)
		d := ma64Digest(t, r)
		if string(wanted) != hex.EncodeToString(d[:]) || r.Reuse.Written != 0 || r.Reuse.FeatureHits == 0 || r.Reuse.ShortlistHits == 0 {
			t.Fatal("warm plan/reuse mismatch", r.Reuse)
		}
		t.Logf("MA64WARM run=%d family=%s ns=%d B=%d allocs=%d feature=%d option=%d shortlist=%d evals=%d plan=%x", j, fam, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, r.Reuse.FeatureHits, r.Reuse.OptionHits, r.Reuse.ShortlistHits, r.Evals, d)
	}
}
