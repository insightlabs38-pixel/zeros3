package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestLR38WarmBlock(t *testing.T) {
	fixtures := os.Getenv("LR38_FIXTURES")
	if fixtures == "" {
		t.Skip("explicit fixtures")
	}
	family := os.Getenv("LR38_FAMILY")
	if family == "" {
		t.Fatal("LR38_FAMILY is required")
	}
	axis := os.Getenv("LR38_BLOCK_KIB")
	var sizes []int64
	if axis == "screen" {
		sizes = []int64{64 << 10, 1 << 10, 2 << 10, 4 << 10, 8 << 10, 16 << 10}
	} else if axis == "" {
		sizes = []int64{rgWarmBlockBytes / 1024}
	} else {
		n, e := strconv.ParseInt(axis, 10, 64)
		mustOK(t, e)
		if n <= 0 || n > 64<<10 {
			t.Fatal("invalid warm verification cap")
		}
		sizes = []int64{n}
	}
	stock := rgWarmBlockBytes
	t.Cleanup(func() { rgWarmBlockBytes = stock })
	l := &authLab{t: t, dir: t.TempDir()}
	mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(fixtures, family))))
	l.open()
	defer l.close()
	var want [32]byte
	var wantWork int64
	var wantEncodes, wantVerified int
	for i, kib := range sizes {
		rgWarmBlockBytes = kib * 1024
		p := df24NoCache(df24Policy(OptimizePolicy{Profile: "mixed", Discovery: "region"})).norm()
		g, e := l.s.rgBuild(t.Context(), p)
		mustOK(t, e)
		defer g.close()
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		fn := lr38BlockBegin()
		tx := time.Now()
		mustOK(t, g.generate(t.Context()))
		ns := time.Since(tx).Nanoseconds()
		builds, buildNS, charged := fn()
		runtime.ReadMemStats(&after)
		sig := df24Sig(g)
		if i == 0 {
			want, wantWork, wantEncodes, wantVerified = sig, g.work, g.encs, g.disc.Verified
		}
		if sig != want || g.work != wantWork || g.encs != wantEncodes || g.disc.Verified != wantVerified {
			t.Fatalf("grouped schedule changed exact graph or work: cap=%d scope=%s stock=%x new=%x work=%d/%d enc=%d/%d verify=%d/%d", kib, family, want, sig, g.work, wantWork, g.encs, wantEncodes, g.disc.Verified, wantVerified)
		}
		t.Logf("LR38BLOCK family=%s kib=%d ns=%d alloc=%d builds=%d build_ns=%d peak_retained=%d encodes=%d work=%d verified=%d sig=%x", family, kib, ns, after.TotalAlloc-before.TotalAlloc, builds, buildNS, charged, g.encs, g.work, g.disc.Verified, sig)
	}
}
