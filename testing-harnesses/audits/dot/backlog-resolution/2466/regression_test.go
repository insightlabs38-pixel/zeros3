package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

func TestBacklogNativeMigrationGroupPrice2466(t *testing.T) {
	for _, n := range []int64{0, 1, 2734461, 1 << 53, math.MaxInt64} {
		for _, sv := range []float64{-1e100, -10, -.5, 0, .1, .9, 1, 1.1, 1e100} {
			v := float64(n) * (1 - sv)
			got := authRepSavingBound(n, sv)
			switch {
			case v >= float64(math.MaxInt64):
				if got != math.MaxInt64 {
					t.Fatal("upper saturation")
				}
			case v <= float64(math.MinInt64):
				if got != math.MinInt64 {
					t.Fatal("lower saturation")
				}
			default:
				if got != int64(v) {
					t.Fatal("safe conversion changed")
				}
			}
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	raw = raw[1<<20 : 3<<20]
	var bodies [][]byte
	for _, level := range []int{1, 3, 6, 9} {
		var b bytes.Buffer
		w, e := gzip.NewWriterLevel(&b, level)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(raw); e != nil {
			t.Fatal(e)
		}
		if e = w.Close(); e != nil {
			t.Fatal(e)
		}
		bodies = append(bodies, bytes.Clone(b.Bytes()))
	}
	for _, saving := range []float64{0, .10, .90, 1, 1.1, -.5, -10, -1e100, 1e100, math.NaN(), math.Inf(1), math.Inf(-1)} {
		t.Run(fmt.Sprint(saving), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("history"); e != nil {
				t.Fatal(e)
			}
			for i, b := range bodies {
				_, e = s.PutObject("history", fmt.Sprintf("gzip/%d", i), b, "application/octet-stream", nil)
				if e != nil {
					t.Fatal(e)
				}
			}
			p := AuthPolicy{Bucket: "history", Prefix: "gzip/", AllowRep: true, CodecReplay: true, MinObject: 4096, MinSaving: saving, Apply: false, Workers: 2, NoReadCost: true, Strategy: "forced"}
			_, before := s.journalEnd()
			r, e := s.AuthorityMigrate(p)
			if math.IsNaN(saving) || math.IsInf(saving, 0) {
				if e == nil || !strings.Contains(e.Error(), "minimum saving must be finite") {
					t.Fatal("nonfinite policy not rejected", e)
				}
				_, after := s.journalEnd()
				if before != after || len(r.Plans) != 0 {
					t.Fatal("nonfinite policy performed work")
				}
				p.Apply = true
				_, e = s.AuthorityMigrate(p)
				if e == nil {
					t.Fatal("invalid apply")
				}
				_, after = s.journalEnd()
				if before != after {
					t.Fatal("invalid apply wrote journal")
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			var group *AuthGroup
			for _, plan := range r.Plans {
				if plan.Group != nil {
					group = plan.Group
					break
				}
			}
			if group == nil {
				t.Fatal("actual structural group missing")
			}
			_, jsonErr := json.Marshal(r)
			oracle := !math.IsNaN(saving) && !group.Abandoned && float64(group.AddedBytes) <= float64(group.CDCBytes)*(1-saving)
			t.Logf("saving=%g actual group=%s members=%d cdc=%d added=%d admitted=%v abandoned=%v arithmeticOracle=%v jsonError=%v", saving, group.Kind, group.Members, group.CDCBytes, group.AddedBytes, group.Admitted, group.Abandoned, oracle, jsonErr)
			if group.Members != len(bodies) || group.CDCBytes <= 0 || group.AddedBytes <= 0 {
				t.Fatal("not a real complete group")
			}
			if group.Admitted != oracle {
				t.Fatal("ordinary threshold disagreement")
			}
			if !math.IsNaN(saving) && !math.IsInf(saving, 0) && jsonErr != nil {
				t.Fatal(jsonErr)
			}
			if saving == -1e100 {
				p.Apply = true
				applied, e := s.AuthorityMigrate(p)
				if e != nil || applied.Admitted != len(bodies) {
					t.Fatal("real finite extreme admission", e, applied.Admitted)
				}
				t.Logf("actual finite permissive migration published=%d", applied.Admitted)
			}
			for i, b := range bodies {
				en, e := s.lookupObject("history", fmt.Sprintf("gzip/%d", i))
				if e != nil {
					t.Fatal(e)
				}
				m, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.manifestBytes(m)
				if e != nil || !bytes.Equal(got, b) {
					t.Fatal("original mismatch", e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep", e, v.Issues)
			}
		})
	}
}
