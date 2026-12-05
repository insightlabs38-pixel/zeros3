package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func ma59WriterMeasure(t *testing.T, l *authLab, tag string, p OptimizePolicy, expect bool) {
	t.Helper()
	var want [32]byte
	for _, mode := range []string{"cold", "warm", "budget"} {
		if mode != "cold" {
			l.close()
			l.open()
		}
		q := p
		if mode == "budget" {
			q.WorkBudget = 7 << 20
		}
		g, err := l.s.rgBuild(t.Context(), q.norm())
		mustOK(t, err)
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		mustOK(t, g.generate(t.Context()))
		ns := time.Since(start).Nanoseconds()
		runtime.ReadMemStats(&b)
		sig := df24Sig(g)
		if mode == "cold" {
			want = sig
			if g.encs == 0 {
				t.Fatal("expected native encodes")
			}
		}
		if mode == "warm" && want != sig {
			t.Fatalf("warm graph %x != cold %x", sig, want)
		}
		if mode == "warm" && expect && g.encs != 0 {
			t.Fatalf("warm whole-set cache re-encoded %d", g.encs)
		}
		hits, misses := 0, 0
		if g.pc != nil {
			hits, misses = g.pc.st.OptionHits, g.pc.st.OptionMisses
		}
		t.Logf("MA59WRITERNATIVE fixture=%s mode=%s ns=%d alloc=%d encodes=%d hits=%d misses=%d work=%d deferred=%d sig=%x", tag, mode, ns, b.TotalAlloc-a.TotalAlloc, g.encs, hits, misses, g.work, g.deferred, sig)
		g.close()
	}
}
func TestMA59WriterGenerateNative(t *testing.T) {
	fixtures := os.Getenv("MA59_FIXTURES")
	if fixtures == "" {
		t.Skip("set MA59_FIXTURES to LR37 scratch fixtures")
	}
	family := os.Getenv("MA59_FAMILY")
	if family == "" {
		t.Fatal("set MA59_FAMILY")
	}
	l := &authLab{t: t, dir: t.TempDir()}
	mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(fixtures, family))))
	mustOK(t, os.RemoveAll(filepath.Join(l.dir, rgPlanCacheDir)))
	l.open()
	defer l.close()
	p := df24Policy(OptimizePolicy{Profile: "mixed", Discovery: "region"})
	ma59WriterMeasure(t, l, family, p, os.Getenv("MA59_EXPECT_HIT") == "1")
}
func TestMA59WriterGenerateSmall(t *testing.T) {
	for _, scope := range []string{"all", "doc"} {
		t.Run(fmt.Sprint(scope), func(t *testing.T) {
			l := df24Lab(t)
			p := df24Policy(OptimizePolicy{Profile: "mixed", Discovery: "region"})
			if scope == "doc" {
				p.Bucket, p.Prefix = "b", "doc"
			}
			ma59WriterMeasure(t, l, scope, p, os.Getenv("MA59_EXPECT_HIT") == "1")
		})
	}
}
