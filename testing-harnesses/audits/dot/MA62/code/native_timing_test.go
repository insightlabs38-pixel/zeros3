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

func TestMA62NativeTiming(t *testing.T) {
	root, fam := os.Getenv("MA62_FIXTURES"), os.Getenv("MA62_FAMILY")
	if root == "" || fam == "" {
		t.Skip("explicit well-defined held-out graph required")
	}
	l := &authLab{t: t, dir: t.TempDir()}
	mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(root, fam))))
	l.open()
	defer l.close()
	g := df24Graph(t, l.s, df24NoCache(df24Policy(OptimizePolicy{Profile: "archive", Algorithm: "global", Discovery: "region"})))
	defer g.close()
	g.partition()
	e, _ := g.solve("global", 0)
	for _, lane := range []struct {
		name string
		n    int
	}{{"report", 16}, {"local", 16}, {"global", 8}} {
		switch lane.name {
		case "report":
			_ = e.state("warm", true)
		default:
			_, _ = g.solve(lane.name, 0)
		}
		runtime.GC()
		var a, z runtime.MemStats
		runtime.ReadMemStats(&a)
		st := time.Now()
		var rep OptimizeState
		var e2 *rgEval
		for range lane.n {
			if lane.name == "report" {
				rep = e.state("state", true)
			} else {
				e2, _ = g.solve(lane.name, 0)
			}
		}
		ns := time.Since(st).Nanoseconds() / int64(lane.n)
		runtime.ReadMemStats(&z)
		var sig [32]byte
		if lane.name == "report" {
			b, err := json.Marshal(rep)
			mustOK(t, err)
			sig = sha256.Sum256(b)
		} else {
			sig, _ = ma62Fingerprint(t, g, e2, 0, true, false)
		}
		t.Logf("MA62TIMING family=%s lane=%s loops=%d ns=%d bytes=%d allocs=%d plan=%x options=%x", fam, lane.name, lane.n, ns, (z.TotalAlloc-a.TotalAlloc)/uint64(lane.n), (z.Mallocs-a.Mallocs)/uint64(lane.n), sig, df24Sig(g))
	}
}
