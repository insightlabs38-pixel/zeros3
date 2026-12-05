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
	"strconv"
	"testing"
	"time"
)

func ma63NativePlan(t *testing.T, l *authLab, apply bool) OptimizeReport {
	p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: "global", Discovery: "region", Apply: apply})
	r, err := l.s.AuthorityOptimize(t.Context(), p)
	mustOK(t, err)
	if r.Reuse == nil || r.Failed != 0 {
		t.Fatal("cache-enabled plan failed", r.Reuse, r.Failed)
	}
	return r
}
func ma63PlanDigest(t *testing.T, r OptimizeReport) [32]byte {
	b, err := json.Marshal([]any{r.CDCOnly, r.Current, r.Local, r.Planned, r.Changes, r.Applied, r.Bridges, r.Retired, r.Written, r.Failed, r.Deferred})
	mustOK(t, err)
	return sha256.Sum256(b)
}
func TestMA63NativeCacheReceipt(t *testing.T) {
	l := df32Lab(t)
	r := ma63NativePlan(t, l, true)
	if r.Applied == 0 || r.Reuse.Written == 0 {
		t.Fatal("native plan did not apply with active cache", r.Applied, r.Reuse)
	}
	l.exact("cached plan publication")
	l.verifyOK("cached plan publication")
	l.close()
	l.open()
	l.exact("cached plan reopening")
	l.verifyOK("cached plan reopening")
	files, err := l.s.authFiles()
	mustOK(t, err)
	slices.SortFunc(files, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	h := sha256.New()
	for _, f := range files {
		rec, err := l.s.authLoad(f)
		mustOK(t, err)
		if rec != nil {
			fmt.Fprintf(h, "%x %v %v %v %v", f, rec.Form, rec.Pieces, rec.Bases, rec.Root)
		}
	}
	t.Logf("MA63NATIVE applied=%d plan=%x records=%x writes=%d skips=%d cache_bytes=%d files=%d", r.Applied, ma63PlanDigest(t, r), h.Sum(nil), r.Reuse.Written, r.Reuse.Skipped, r.Reuse.Bytes, r.Reuse.Files)
}
func TestMA63NativeCacheTiming(t *testing.T) {
	fam := os.Getenv("MA63_FAMILY")
	var l *authLab
	if fam == "" || fam == "df32" {
		fam = "df32"
		l = df32Lab(t)
	} else {
		root := os.Getenv("MA63_FIXTURES")
		if root == "" {
			t.Skip("a disposable fixture source is required")
		}
		l = &authLab{t: t, dir: t.TempDir()}
		mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(root, fam))))
		l.open()
		defer l.close()
	}
	if _, err := os.Stat(filepath.Join(l.dir, rgPlanCacheDir)); !os.IsNotExist(err) {
		t.Fatalf("cold plan fixture should not already contain a cache, err=%v", err)
	}
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	start := time.Now()
	r := ma63NativePlan(t, l, false)
	ns := time.Since(start).Nanoseconds()
	runtime.ReadMemStats(&b)
	if r.Reuse.Written == 0 {
		t.Fatal("no writes measured")
	}
	t.Logf("MA63TIMING family=%s elapsed_ns=%d alloc_bytes=%d mallocs=%d plan=%x work=%d encodes=%d writes=%d skips=%d cache_bytes=%d files=%d", fam, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, ma63PlanDigest(t, r), r.WorkBytes, r.Encodes, r.Reuse.Written, r.Reuse.Skipped, r.Reuse.Bytes, r.Reuse.Files)
}
func TestMA63PrepareMemo(t *testing.T) {
	out := os.Getenv("MA63_MEMO_FIXTURE")
	if out == "" {
		t.Skip("explicit disposable memo fixture destination")
	}
	n, err := strconv.Atoi(os.Getenv("MA63_MEMO_OBJECTS"))
	if err != nil || n <= 0 || n > 2048 {
		t.Fatal("memo fixture size outside documented bound", n, err)
	}
	l := newAuthLab(t)
	for i := range n {
		seed := sha256.Sum256([]byte(fmt.Sprint("ma63", i)))
		l.put(fmt.Sprintf("k%05d", i), bytes.Repeat(seed[:], 3+i%11))
	}
	l.reclaim()
	l.verifyOK("memo fixture")
	l.close()
	mustOK(t, os.MkdirAll(out, 0700))
	mustOK(t, os.CopyFS(out, os.DirFS(l.dir)))
	t.Logf("MA63MEMOFIXTURE objects=%d", n)
}
