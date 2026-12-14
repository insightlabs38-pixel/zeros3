package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"
)

func TestMA3136ReleaseWarmLifetime(t *testing.T) {
	root := os.Getenv("MA3136_FIXTURES")
	if root == "" {
		t.Fatal("fixture root is needed")
	}
	defer ma3127Drop.Store(false)
	n := 0
	for _, c := range []struct {
		name  string
		paths []string
	}{
		{"curl", []string{"lr735/fixture/curl-8.23.0.tar.gz", "lr735/fixture/curl-8.24.0.tar.gz"}},
		{"cmake", []string{"lr752/tmp/cmake-4.2.3.tar.gz", "lr735/fixture/cmake-4.3.5.tar.gz", "lr735/fixture/cmake-4.3.6.tar.gz"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			snapshots := make([]map[string][]byte, 0, len(c.paths))
			for _, f := range c.paths {
				snapshots = append(snapshots, ma3120Tree(t, filepath.Join(root, f)))
			}
			var roster []string
			for path, first := range snapshots[0] {
				if len(first) < 12<<10 {
					continue
				}
				complete, changed := true, false
				for _, snap := range snapshots[1:] {
					b, ok := snap[path]
					complete = complete && ok
					changed = changed || (ok && !bytes.Equal(first, b))
				}
				if complete && changed {
					roster = append(roster, path)
				}
			}
			sort.Strings(roster)
			roster = slices.Clip(roster[:min(16, len(roster))])
			if len(roster) < 3 {
				t.Fatal("unqualified release roster", c.name, len(roster))
			}
			l := newAuthLab(t)
			for _, p := range roster {
				for _, snap := range snapshots {
					l.put("release/"+p, snap[p])
				}
			}
			l.reclaim()
			for _, b := range []int{3, 0} {
				p := OptimizePolicy{}
				p.Candidates = b
				for _, reuse := range []bool{false, true} {
					if !reuse {
						p = df24NoCache(p)
					} else {
						p.noPlanCache = false
						ma3127Drop.Store(false)
						prime := df24Graph(t, l.s, p)
						prime.close()
					}
					ma3127Drop.Store(false)
					g := df24Graph(t, l.s, p)
					a, x := ma3127Payload(g)
					ref := df24Sig(g)
					var stockHits, candidateHits int64
					if g.pc != nil {
						stockHits = int64(g.pc.st.OptionHits)
					}
					g.close()
					ma3127Drop.Store(true)
					g = df24Graph(t, l.s, p)
					got, y := ma3127Payload(g)
					match := df24Sig(g) == ref
					if g.pc != nil {
						candidateHits = int64(g.pc.st.OptionHits)
					}
					g.close()
					if got+y != 0 || !match {
						t.Fatal("graph changed or scratch remains", got, y)
					}
					t.Logf("MA3136_LANE family=%s paths=%d candidates=%d reuse_policy=%v raw=%d compact=%d stock_option_hits=%d candidate_option_hits=%d", c.name, len(roster), b, reuse, a, x, stockHits, candidateHits)
					n++
				}
			}
			l.close()
			l.open()
			l.exact(fmt.Sprintf("MA3136 %s", c.name))
		})
	}
	t.Logf("MA3136 exact held-out graph comparisons=%d", n)
}
