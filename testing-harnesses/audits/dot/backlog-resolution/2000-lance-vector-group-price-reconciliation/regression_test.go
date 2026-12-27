package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogLanceGroupReconcile2000(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/1989/data"
	b, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	must(e)
	var rows []struct {
		Name, Group, SHA256 string
		Bytes               int
	}
	must(json.Unmarshal(b, &rows))
	for _, g := range []string{"t5", "llama", "all"} {
		t.Run(g, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("data"))
			for _, r := range rows {
				if g != "all" && r.Group != g {
					continue
				}
				b, e := os.ReadFile(filepath.Join(dir, r.Name+".lance"))
				must(e)
				if len(b) != r.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
					t.Fatal("source")
				}
				_, e = s.PutObject("data", r.Name, b, "application/octet-stream", nil)
				must(e)
			}
			p := AuthPolicy{AllowRep: true, MinSaving: .01}
			q, e := s.AuthorityMigrateContext(t.Context(), p)
			must(e)
			t.Logf("analysis group=%s admitted=%d kept=%d sumExclusiveCDC=%d sumMarginalAdded=%d", g, q.Admitted, q.KeptCDC, q.CDCBytes, q.AddedBytes)
			check := func(r AuthReport) {
				for _, z := range r.Plans {
					if z.Group != nil {
						x := z.Group
						t.Logf("plan form=%s ownCDC=%d marginal=%d groupMembers=%d groupReclaimable=%d groupUnion=%d admitted=%t saving=%f bound=%f", z.Form, z.CDCBytes, z.AddedBytes, x.Members, x.CDCBytes, x.AddedBytes, x.Admitted, x.Saving, x.Required)
						if x.Admitted && (x.Saving+1e-12 < x.Required || float64(x.AddedBytes) > float64(x.CDCBytes)*(1-x.Required)+1) {
							t.Fatal("group exact policy", x)
						}
					}
				}
			}
			check(q)
			p.Apply = true
			r, e := s.AuthorityMigrateContext(t.Context(), p)
			must(e)
			t.Logf("actual group=%s admitted=%d kept=%d sumExclusiveCDC=%d sumMarginalAdded=%d", g, r.Admitted, r.KeptCDC, r.CDCBytes, r.AddedBytes)
			check(r)
			if q.Admitted != r.Admitted || q.KeptCDC != r.KeptCDC {
				t.Fatal("plan/apply admission identity")
			}
			for _, x := range rows {
				if g != "all" && x.Group != g {
					continue
				}
				b, e := os.ReadFile(filepath.Join(dir, x.Name+".lance"))
				must(e)
				_, m, e := s.HeadObject("data", x.Name)
				must(e)
				v, e := s.manifestBytes(m)
				must(e)
				if !bytes.Equal(v, b) {
					t.Fatal("exact body")
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
