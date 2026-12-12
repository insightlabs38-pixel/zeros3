package main

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
)

func TestMA1751AuthorityInventoryMatchesReference(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	old, oldT := agWanted, agTargetBytes
	defer func() { agWanted, agTargetBytes = old, oldT }()
	for _, mixed := range []bool{false, true} {
		t.Run(fmt.Sprintf("mixed=%v", mixed), func(t *testing.T) {
			// Legacy phase is deliberately only needed for the mixed control.
			agWanted, agTargetBytes = !mixed, 8<<10
			l := newAuthLab(t)
			defer l.close()
			var group []string
			for i := range 144 {
				if mixed && i == 48 {
					agWanted = true
				}
				name := fmt.Sprintf("i/%04d", i)
				l.put(name, b5Text(uint64(500+i), 64<<10))
				_, m, e := l.s.HeadObject("b", name)
				mustOK(t, e)
				d, e := decodeHexSHA256(m.ObjectSHA256)
				mustOK(t, e)
				mustOK(t, l.s.authEnsurePin(&authObj{sha: d, man: m, bucket: "b", key: name}))
				if agWanted {
					group = append(group, name)
				}
			}
			for stage := range 2 {
				got, e := l.s.authFiles()
				mustOK(t, e)
				live, decided, e := l.s.agLive()
				mustOK(t, e)
				legacy, e := l.s.authLegacyFiles()
				mustOK(t, e)
				if len(live) == 0 || (mixed && len(legacy) == 0) || (stage == 1 && len(live) >= len(decided)) {
					t.Fatal("required native group/legacy/retirement lane was not exercised")
				}
				want := slices.DeleteFunc(legacy, func(sha [32]byte) bool { return decided[sha] })
				for sha := range live {
					want = append(want, sha)
				}
				slices.SortFunc(want, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
				if !slices.Equal(got, want) {
					t.Fatal("ordered native inventory differs")
				}
				if stage == 0 {
					for _, name := range group[:len(group)*3/4] {
						_, m, e := l.s.HeadObject("b", name)
						mustOK(t, e)
						d, e := decodeHexSHA256(m.ObjectSHA256)
						mustOK(t, e)
						mustOK(t, l.s.DeleteObject("b", name))
						delete(l.want, name)
						mustOK(t, l.s.authRetire(d))
					}
				}
				l.exact("surviving pins")
			}
		})
	}
}
