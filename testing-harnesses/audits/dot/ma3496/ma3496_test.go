package main

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"testing"
)

func TestMA3496CleanCountPriceSigned(t *testing.T) {
	useProductionLayout(t)
	for _, raw := range []bool{false, true} {
		t.Run(fmt.Sprint(raw), func(t *testing.T) {
			old, base, target := df16History(3496, 180<<10)
			l := newAuthLab(t)
			l.put("v0", old)
			l.put("v1", base)
			l.put("v2", target)
			rep := l.migrate(AuthPolicy{AllowDelta: true, NoZN7: true, MaxDepth: 2, Order: "oldest", MinSaving: .01, PriceCurrentStorage: raw})
			if rep.Admitted == 0 {
				t.Fatalf("migrate did not publish a delta: %+v", rep)
			}
			l.close()
			l.open()
			l.verifyOK("clean-count")
			creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
			const region = "us-east-1"
			ts := httptest.NewServer(NewServer(l.s, creds, region))
			defer ts.Close()
			for k, v := range l.want {
				got := getSyncObjectBytes(t, ts, creds, region, "b", k)
				if !bytes.Equal(got, v) {
					t.Fatal("signed post-reopen body differs")
				}
			}
		})
	}
	t.Log("MA3496 exact: signed native counted and raw pricing publish and reopen")
}
