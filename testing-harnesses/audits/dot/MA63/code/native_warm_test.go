package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA63NativeReadWarm(t *testing.T) {
	fam := os.Getenv("MA63_FAMILY")
	var l *authLab
	if fam == "" || fam == "df32" {
		fam = "df32"
		l = df32Lab(t)
	} else {
		root := os.Getenv("MA63_FIXTURES")
		if root == "" {
			t.Skip("fixture root is required")
		}
		l = &authLab{t: t, dir: t.TempDir()}
		mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(root, fam))))
		l.open()
		defer l.close()
	}
	cold := ma63NativePlan(t, l, false)
	if cold.Reuse.Written == 0 {
		t.Fatal("warm fixture did not write its initial cache")
	}
	expected := ma63PlanDigest(t, cold)
	runtime.GC()
	var u, v runtime.MemStats
	runtime.ReadMemStats(&u)
	start := time.Now()
	warm := ma63NativePlan(t, l, false)
	ns := time.Since(start).Nanoseconds()
	runtime.ReadMemStats(&v)
	got := ma63PlanDigest(t, warm)
	if got != expected {
		t.Fatal("warm plan differs from cold plan", expected, got)
	}
	hits := warm.Reuse.FeatureHits + warm.Reuse.ShortlistHits + warm.Reuse.OptionHits + warm.Reuse.ReadHits
	if hits == 0 {
		t.Fatal("native warm path didn't exercise hits")
	}
	t.Logf("MA63WARM family=%s ns=%d bytes=%d allocs=%d hits=%d writes=%d plan=%x", fam, ns, v.TotalAlloc-u.TotalAlloc, v.Mallocs-u.Mallocs, hits, warm.Reuse.Written, got)
}
