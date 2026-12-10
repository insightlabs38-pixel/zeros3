package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

func TestMA856FreshGitRefOnlyAdmission(t *testing.T) {
	groups := []struct {
		name string
		keys []string
	}{
		{"dual-width", []string{"git-ref", "git-h256-ref", "libarchive-ref", "libarchive-h256-ref"}},
		{"natural-single-format", []string{"natural-jq-ref", "natural-nginx-ref", "natural-curl-ref"}},
	}
	for _, g := range groups {
		for _, threshold := range []float64{.01, .05} {
			tag := g.name + "/ordinary"
			if threshold == .05 {
				tag = g.name + "/stricter"
			}
			t.Run(tag, func(t *testing.T) {
				l := newAuthLab(t)
				names := map[string]string{}
				for _, key := range g.keys {
					b, e := os.ReadFile("testing-harnesses/z3/gitz3/testdata/" + key + ".pack")
					mustOK(t, e)
					l.put(key, b)
					d := sha256.Sum256(b)
					names[hex.EncodeToString(d[:])] = key
				}
				l.reclaim()
				before := ma855TotalFiles(t, l.dir)
				p := AuthPolicy{AllowRep: true, AllowDelta: false, MinSaving: threshold, Order: "oldest"}
				dry, e := l.s.AuthorityMigrate(p)
				mustOK(t, e)
				for _, plan := range dry.Plans {
					if plan.Group != nil {
						c := plan.Group
						t.Logf("MA856 plan group=%s key=%s threshold=%.2f form=%s cdc=%d added=%d group_cdc=%d group_added=%d group_saving=%.6f group_members=%d group_admitted=%v reason=%s", g.name, names[plan.SHA], threshold, plan.Form, plan.CDCBytes, plan.AddedBytes, c.CDCBytes, c.AddedBytes, c.Saving, c.Members, c.Admitted, plan.Reason)
					} else {
						t.Logf("MA856 plan group=%s key=%s threshold=%.2f form=%s cdc=%d added=%d saving=%.6f reason=%s", g.name, names[plan.SHA], threshold, plan.Form, plan.CDCBytes, plan.AddedBytes, plan.Saving, plan.Reason)
					}
				}
				applied := l.migrate(p)
				l.reclaim()
				l.offline(func() {})
				l.exact("fresh REF admission exact physical verification")
				l.verifyOK("fresh REF admission deep")
				after := ma855TotalFiles(t, l.dir)
				st, e := l.s.AuthorityStatus()
				mustOK(t, e)
				t.Logf("MA856 result group=%s threshold=%.2f dry=%d applied=%d rep=%d block_before=%d block_after=%d sizes_before=%d sizes_after=%d", g.name, threshold, dry.Admitted, applied.Admitted, st.ByForm["rep"], before.blocks, after.blocks, before.sizes, after.sizes)
			})
		}
	}
}
