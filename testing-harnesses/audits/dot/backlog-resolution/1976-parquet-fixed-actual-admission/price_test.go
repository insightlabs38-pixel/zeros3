package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestParquetFixedAdmission1976(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, cohort := range []string{"original", "cross-version"} {
		for _, mode := range []string{"rep-only", "best"} {
			t.Run(cohort+"/"+mode, func(t *testing.T) {
				dir := "/tmp/zs-resume/studies/1926/data"
				if cohort == "cross-version" {
					dir = "/tmp/zs-resume/studies/1970/data"
				}
				files, e := filepath.Glob(filepath.Join(dir, "*.parquet"))
				ok(e)
				s, e := OpenStore(t.TempDir())
				ok(e)
				defer s.Close()
				ok(s.CreateBucket("test"))
				bodies := map[string][]byte{}
				for _, p := range files {
					b, e := os.ReadFile(p)
					ok(e)
					name := filepath.Base(p)
					bodies[name] = b
					_, e = s.PutObject("test", name, b, "application/octet-stream", nil)
					ok(e)
				}
				pol := AuthPolicy{AllowRep: true, AllowDelta: mode == "best", Strategy: "best", MinSaving: .01, Apply: true}
				report, e := s.AuthorityMigrateContext(t.Context(), pol)
				ok(e)
				if len(report.Plans) == 0 {
					t.Fatal("plan unavailable")
				}
				if report.AddedBytes > report.CDCBytes && report.Admitted > 0 {
					t.Fatal("aggregate admission negative", report.AddedBytes, report.CDCBytes)
				}
				groups := map[string]AuthGroup{}
				for _, p := range report.Plans {
					if p.Group != nil {
						g := *p.Group
						groups[fmt.Sprintf("%s/%d/%d", g.Kind, g.CDCBytes, g.AddedBytes)] = g
					}
				}
				features := 0
				for name, b := range bodies {
					_, m, e := s.HeadObject("test", name)
					ok(e)
					actual, e := s.manifestBytes(m)
					ok(e)
					if !bytes.Equal(actual, b) {
						t.Fatal("whole replay", name)
					}
					sha, e := decodeHexSHA256(m.ObjectSHA256)
					ok(e)
					r, e := s.authLoad(sha)
					if e == nil && r != nil {
						fs, e := s.authRecordFeatures(r)
						ok(e)
						if slices.Contains(fs, "pqdeltafixed") {
							features++
						}
					}
				}
				v, e := s.Verify(true)
				ok(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
				raw, e := json.Marshal(groups)
				ok(e)
				t.Logf("arm=%s cohort=%s mode=%s files=%d admitted=%d kept=%d added=%d cdc=%d namedFeatures=%d groups=%s", os.Getenv("ZS_DOT_PQ1970_EXPECT"), cohort, mode, len(files), report.Admitted, report.KeptCDC, report.AddedBytes, report.CDCBytes, features, raw)
			})
		}
	}
}
