package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestMA4178RestartBoundaries(t *testing.T) {
	defer func() { zsIgnoreReach = false; ma4178Probe.Store(0) }()
	ma4178Probe.Store(16)
	for _, name := range []string{"curl-multi.zst", "nginx-concat.zst"} {
		t.Run(name, func(t *testing.T) {
			p, e := os.ReadFile(filepath.Join(os.Getenv("MA4144_ROOT"), "fixture", name))
			mustOK(t, e)
			l := newAuthLab(t)
			l.put(name, p)
			root, rep := reachRoot(t, l, name)
			_, widths, reaches, e := zstdRecipeReach(rep)
			mustOK(t, e)
			if len(widths) < 2 || len(reaches) != len(widths) {
				t.Fatal("no genuine reachable block restarts")
			}
			sk := seekOf(t, l.s, root).(*zsSeek)
			if len(sk.segs) == 0 {
				t.Fatal("no usable replay boundaries")
			}
			var seen int
			for i, r := range sk.segs {
				if r.block < 0 || (len(sk.segs) > 16 && i%7 != 0) {
					continue
				}
				start := max(int64(0), r.off-3)
				for _, q := range []int64{1, 4096, 256 << 10} {
					n := min(int64(len(p))-start, q)
					if n <= 0 {
						continue
					}
					for _, disable := range []bool{false, true} {
						zsIgnoreReach = disable
						l.s.purgeReadCaches()
						l.s.rep.rc.Store(nil)
						out, e := seekRead(t, l.s, root, start, n)
						mustOK(t, e)
						if !bytes.Equal(out, p[start:start+n]) {
							t.Fatal("block boundary reconstruction changed", i, disable, start, n)
						}
					}
					seen++
				}
			}
			if seen < 3 {
				t.Fatal("too few restart witnesses")
			}
			t.Logf("MA4178 genuine restart fixture=%s blocks=%d ranges=%d raw_and_reach_exact", name, len(widths), seen)
		})
	}
}
