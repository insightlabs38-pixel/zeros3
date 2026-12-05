package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func ma64Plan(t *testing.T, l *authLab, p OptimizePolicy) OptimizeReport {
	r, err := l.s.AuthorityOptimize(t.Context(), df24Policy(p))
	mustOK(t, err)
	if r.Failed != 0 || r.Reuse == nil || r.Reuse.Corrupt != 0 {
		t.Fatalf("unexpected cached plan outcome: %d reuse=%+v", r.Failed, r.Reuse)
	}
	return r
}
func ma64Digest(t *testing.T, r OptimizeReport) [32]byte {
	b, err := json.Marshal([]any{r.CDCOnly, r.Current, r.Local, r.Planned, r.Changes, r.Applied, r.Written, r.Failed})
	mustOK(t, err)
	return sha256.Sum256(b)
}
func TestMA64NativeCache(t *testing.T) {
	root, fam := os.Getenv("MA64_FIXTURES"), os.Getenv("MA64_FAMILY")
	var l *authLab
	if fam == "" || fam == "df32" {
		fam = "df32"
		l = df32Lab(t)
	} else {
		if root == "" {
			t.Skip("fixture root required")
		}
		l = &authLab{t: t, dir: t.TempDir()}
		mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(root, fam))))
		l.open()
		defer l.close()
	}
	p := OptimizePolicy{Profile: "archive", Algorithm: "global", Discovery: "region"}
	r := ma64Plan(t, l, p)
	if r.Reuse.Written == 0 {
		t.Fatal("cold cache fixture did not write")
	}
	base := ma64Digest(t, r)
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	start := time.Now()
	warm := ma64Plan(t, l, p)
	ns := time.Since(start).Nanoseconds()
	runtime.ReadMemStats(&b)
	sig := ma64Digest(t, warm)
	if sig != base {
		t.Fatal("warm cache changed normalized selected/report state", sig, base)
	}
	if warm.Reuse.FeatureHits == 0 || warm.Reuse.OptionHits == 0 || warm.Reuse.ShortlistHits == 0 || warm.Reuse.Written != 0 {
		t.Fatalf("warm native fixture missed measured codec paths: %+v", warm.Reuse)
	}
	t.Logf("MA64NATIVE family=%s warm_ns=%d warm_B=%d warm_allocs=%d feature=%d option=%d shortlist=%d writes=%d cold_evals=%d warm_evals=%d plan=%x", fam, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, warm.Reuse.FeatureHits, warm.Reuse.OptionHits, warm.Reuse.ShortlistHits, warm.Reuse.Written, r.Evals, warm.Evals, sig)
	if fam != "df32" {
		return
	}
	p.Apply = true
	done := ma64Plan(t, l, p)
	if done.Applied == 0 {
		t.Fatal("native changed records weren't exercised")
	}
	l.exact("cached plans applied")
	l.verifyOK("cached plans applied")
	l.close()
	l.open()
	l.exact("cached plans reopened")
	l.verifyOK("cached plans reopened")
	f, err := l.s.authFiles()
	mustOK(t, err)
	slices.SortFunc(f, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	h := sha256.New()
	for _, x := range f {
		r, err := l.s.authLoad(x)
		mustOK(t, err)
		if r != nil {
			fmt.Fprintf(h, "%x %v %v %v %v", x, r.Form, r.Pieces, r.Bases, r.Root)
		}
	}
	t.Logf("MA64APPLY records=%d native=%x", done.Applied, h.Sum(nil))
}
