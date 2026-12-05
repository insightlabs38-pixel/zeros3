package main

import (
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA64NativeFeatureCache(t *testing.T) {
	root, fam := os.Getenv("MA64_FIXTURES"), os.Getenv("MA64_FAMILY")
	var l *authLab
	if fam == "" || fam == "df32" {
		fam = "df32"
		l = df32Lab(t)
	} else {
		if root == "" {
			t.Skip("explicit holdout store required")
		}
		l = &authLab{t: t, dir: t.TempDir()}
		mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(root, fam))))
		l.open()
		defer l.close()
	}
	feel := func(r OptimizeReport) [32]byte {
		b, e := json.Marshal([]any{r.CDCOnly, r.Current, r.Local, r.Planned, r.Changes, r.Applied, r.Written, r.Failed})
		mustOK(t, e)
		return sha256.Sum256(b)
	}
	p := OptimizePolicy{Profile: "archive", Algorithm: "global", Discovery: "region"}
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	start := time.Now()
	cold := ma64Plan(t, l, p)
	coldNS := time.Since(start).Nanoseconds()
	runtime.ReadMemStats(&b)
	coldAlloc := b.TotalAlloc - a.TotalAlloc
	cache := filepath.Join(l.dir, rgPlanCacheDir)
	d, err := os.ReadDir(cache)
	mustOK(t, err)
	var count, encoded, physical int64
	var rawKind byte
	for _, f := range d {
		if !f.Type().IsRegular() || len(f.Name()) != 64 {
			continue
		}
		p, err := os.Open(filepath.Join(cache, f.Name()))
		mustOK(t, err)
		var prefix [5]byte
		_, err = p.ReadAt(prefix[:], 0)
		mustOK(t, err)
		mustOK(t, p.Close())
		if prefix[4] != 'F' && prefix[4] != 'Q' {
			continue
		}
		if rawKind != 0 && rawKind != prefix[4] {
			t.Fatal("generated fixture unexpectedly mixes feature namespaces")
		}
		rawKind = prefix[4]
		st, e := f.Info()
		mustOK(t, e)
		count++
		encoded += st.Size()
		physical += st.Sys().(*syscall.Stat_t).Blocks * 512
	}
	if count == 0 || rawKind == 0 {
		t.Fatal("native feature output not captured")
	}
	runtime.GC()
	runtime.ReadMemStats(&a)
	start = time.Now()
	w := ma64Plan(t, l, p)
	warmNS := time.Since(start).Nanoseconds()
	runtime.ReadMemStats(&b)
	old, got := feel(cold), feel(w)
	if old != got || w.Reuse.Written != 0 || w.Reuse.FeatureHits == 0 || w.Reuse.OptionHits == 0 {
		t.Fatal("native fixed/cache feature did not reproduce cold plan", old, got, w.Reuse)
	}
	t.Logf("MA64FIXED family=%s kind=%c entries=%d encoded=%d phys=%d total_cache=%d total_write=%d cold_ns=%d cold_B=%d warm_ns=%d warm_B=%d feature=%d option=%d shortlist=%d plan=%x",
		fam, rawKind, count, encoded, physical, cold.Reuse.Bytes, cold.Reuse.WrittenBytes, coldNS, coldAlloc, warmNS, b.TotalAlloc-a.TotalAlloc, w.Reuse.FeatureHits, w.Reuse.OptionHits, w.Reuse.ShortlistHits, got)
}
