package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestMA1413RawExactOwnership(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, c := range []struct {
		name     string
		n, width int
		compress bool
	}{
		{"many-small-raw", 1400, 1024, false},
		{"large-raw", 192, 131072, false},
		{"coded-control", 1600, 1024, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			want := make([][]byte, c.n)
			for i := range want {
				if c.compress {
					want[i] = df72Text(3900+i, c.width)
				} else {
					want[i] = b4Body(3900+i, c.width)
				}
				_, e = s.PutObject("b", fmt.Sprintf("k/%07d", i), want[i], "text/plain", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			for i := 0; i < len(want); i += 3 {
				mustOK(t, s.DeleteObject("b", fmt.Sprintf("k/%07d", i)))
				want[i] = nil
			}
			k := 0
			plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &k})
			mustOK(t, e)
			mustOK(t, s.ApplyHistoryPrune(&plan))
			mustOK(t, s.Close())
			oldProof := ingestAblate.fullVerify
			defer func() { ingestAblate.fullVerify = oldProof }()
			for pair := range 2 {
				var previous []string
				for slot := range 2 {
					mode := (pair + slot) % 2
					dir := t.TempDir()
					copyTreeT(t, root, dir)
					ingestAblate.fullVerify = mode == 0
					r, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 90, Compress: c.compress})
					mustOK(t, e)
					if r.PacksWritten == 0 {
						t.Fatal("no real pack rewrite")
					}
					st, e := OpenStore(dir)
					mustOK(t, e)
					v, e := st.Verify(true)
					mustOK(t, e)
					if !v.OK() {
						t.Fatal("deep verify")
					}
					names := []string{}
					for _, p := range st.packSnap().packs {
						names = append(names, filepath.Base(p.path))
					}
					slices.Sort(names)
					if slot == 0 {
						previous = names
					} else if !slices.Equal(previous, names) {
						t.Fatal("pack file identity changed")
					}
					for i, w := range want {
						if i%11 != 0 || w == nil {
							continue
						}
						_, got, e := st.GetObject("b", fmt.Sprintf("k/%07d", i))
						mustOK(t, e)
						if !bytes.Equal(got, w) {
							t.Fatal("visible object changed")
						}
					}
					mustOK(t, st.Close())
					t.Logf("MA1413 shape=%s full=%t pair=%d packs=%d", c.name, mode == 0, pair, r.PacksWritten)
				}
			}
		})
	}
}
