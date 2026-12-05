package main

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
)

func ma66cpu() int64 {
	var r syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &r) != nil {
		return 0
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA66WarmOnly(t *testing.T) {
	root, fam, store, mode := os.Getenv("MA66_FIXTURES"), os.Getenv("MA66_FAMILY"), os.Getenv("MA66_SEED_STORE"), os.Getenv("MA66_PHASE")
	if root == "" || store == "" || mode == "" {
		t.Skip("explicit scratch cache and fixture required")
	}
	switch fam {
	case "text-wide", "ladder-wide", "binary-wide":
	default:
		t.Fatal("unknown generated fixture")
	}
	if mode == "seed" {
		mustOK(t, os.Mkdir(store, 0700))
		mustOK(t, os.CopyFS(store, os.DirFS(filepath.Join(root, fam))))
	} else if mode != "warm" {
		t.Fatal("unknown phase")
	}
	l := &authLab{t: t, dir: store}
	l.open()
	defer l.close()
	p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: "global", Discovery: "region"})
	if mode == "seed" {
		r, h := ma66NativePlan(t, l, p, "seed", fam)
		if r.Reuse == nil || r.Reuse.Written == 0 {
			t.Fatal("warm seed never wrote cache")
		}
		mustOK(t, os.WriteFile(store+".plan", []byte(hex.EncodeToString(h[:])), 0600))
		return
	}
	stable, err := os.ReadFile(store + ".plan")
	mustOK(t, err)
	for i := range 6 {
		runtime.GC()
		a := ma66cpu()
		r, h := ma66NativePlan(t, l, p, "warm", fam)
		b := ma66cpu()
		if string(stable) != hex.EncodeToString(h[:]) || r.Reuse == nil || r.Reuse.Written != 0 || r.Reuse.OptionHits == 0 || r.Reuse.ShortlistHits == 0 {
			t.Fatalf("warm isolation altered plan: %s %x %+v", stable, h, r.Reuse)
		}
		if b <= a {
			t.Fatal("missing process CPU observations")
		}
		t.Logf("MA66WARMCPU sample=%d cpu_ns=%d", i, b-a)
	}
}
