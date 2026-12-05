package main

import (
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestLR40NativeBridge(t *testing.T) {
	root, fam := os.Getenv("LR40_FIXTURES"), os.Getenv("LR40_FAMILY")
	if fam == "" {
		t.Skip("native bridge fixture needed")
	}
	var l *authLab
	if fam == "df32" {
		l = df32Lab(t)
	} else {
		l = &authLab{t: t, dir: t.TempDir()}
		mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(root, fam))))
		l.open()
		defer l.close()
	}
	cap := filepath.Join(l.dir, rgPlanCacheDir)
	p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: "global", Discovery: "region"})
	digest := func(r OptimizeReport) [32]byte {
		buf, e := json.Marshal([]any{r.CDCOnly, r.Current, r.Local, r.Planned, r.Changes, r.Encodes, r.Evals, r.WorkBytes})
		mustOK(t, e)
		return sha256.Sum256(buf)
	}
	cold, e := l.s.AuthorityOptimize(t.Context(), p)
	mustOK(t, e)
	if cold.Reuse == nil || cold.Reuse.Written == 0 {
		t.Fatal("native bridge couldn't acquire a valid cold cache", cold.Reuse)
	}
	frames, e := lr40ReadFrames(cap)
	mustOK(t, e)
	parent := t.TempDir()
	pk := filepath.Join(parent, "packed")
	mustOK(t, lr40Build(pk, frames, 256<<10))
	physical, e := lr40Usage(pk)
	mustOK(t, e)
	fmtBefore := time.Now()
	view, e := lr40Open(pk, false, true)
	mustOK(t, e)
	attachNS := time.Since(fmtBefore).Nanoseconds()
	defer view.close()
	stash := filepath.Join(parent, "loose-stash")
	order := []string{"loose", "pack"}
	if os.Getenv("LR40_REVERSE") == "1" {
		order[0], order[1] = order[1], order[0]
	}
	var baseSig [32]byte
	processed := 0
	packedCount := 0
	for _, mode := range order {
		if mode == "pack" {
			mustOK(t, os.Rename(cap, stash))
			lr40PackFrame = func(dir string, k lr40Key) ([]byte, error) {
				if dir != cap {
					return nil, lr40Missing
				}
				got, e := view.readFrame(k)
				if e == nil {
					packedCount++
				}
				return got, e
			}
			lr40PackTouch = func(dir string, k lr40Key) bool {
				if dir != cap {
					return false
				}
				_, ok := view.span(k)
				return ok
			}
		}
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		warm, e := l.s.AuthorityOptimize(t.Context(), p)
		ns := time.Since(start).Nanoseconds()
		runtime.ReadMemStats(&b)
		lr40PackFrame, lr40PackTouch = nil, nil
		mustOK(t, e)
		if warm.Reuse == nil || warm.Reuse.Written > 0 || warm.Reuse.Skipped > 0 || warm.Reuse.Corrupt > 0 || warm.Failed != 0 {
			t.Fatal("native warm path differed in writes, misses or errors", warm.Reuse)
		}
		sig := digest(warm)
		if processed == 0 {
			baseSig = sig
		} else if sig != baseSig {
			t.Fatal("pack new route changed native plan", baseSig, sig)
		}
		if mode == "pack" {
			if packedCount == 0 {
				t.Fatal("pack warm lane never hit")
			}
			if _, e := os.Stat(cap); !os.IsNotExist(e) {
				t.Fatal("warm pack lane created a new loose cache")
			}
			mustOK(t, os.Rename(stash, cap))
		}
		processed++
		hit := warm.Reuse.FeatureHits + warm.Reuse.ShortlistHits + warm.Reuse.EstimateHits + warm.Reuse.OptionHits + warm.Reuse.LayoutHits + warm.Reuse.ReadHits
		t.Logf("LR40BRIDGE family=%s mode=%s ns=%d alloc=%d mallocs=%d hits=%d pack_reads=%d files=%d loose_bytes=%d pack_bytes=%d attach_ns=%d plan=%x", fam, mode, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, hit, packedCount, physical.files, cold.Reuse.Bytes, physical.allocated, attachNS, sig)
	}
}
