package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA48ThresholdOverBudget(t *testing.T) {
	g1CDCSpecific(t, "hook")
	l, h := ma48PlanLab(t)
	p0 := ma48Policy(h, "off", true)
	stock, e := l.s.AuthorityMigrateContext(context.Background(), p0)
	if e != nil {
		t.Fatal(e)
	}
	p1 := ma48Policy(h, "no-ratio", true)
	// Valid positive estimates force the threshold condition to be evaluated;
	// a deliberately much larger delta cost must not skip the real tar group.
	for _, v := range h {
		k, e := decodeHexSHA256(v)
		if e != nil {
			t.Fatal(e)
		}
		p1.cache.deltaAdd[k] = 1 << 40
	}
	got, e := l.s.AuthorityMigrateContext(context.Background(), p1)
	if e != nil {
		t.Fatal(e)
	}
	a, e := json.Marshal(stock.Plans)
	if e != nil {
		t.Fatal(e)
	}
	b, e := json.Marshal(got.Plans)
	if e != nil {
		t.Fatal(e)
	}
	if got.RepNotBuilt != 0 || !bytes.Equal(a, b) {
		t.Fatalf("over-budget delta changed storage plan: old=%s new=%s", a, b)
	}
}

func TestMA48NativeDeltaPlans(t *testing.T) {
	g1CDCSpecific(t, "hook")
	d, err := os.ReadFile(filepath.Join(os.Getenv("MA48_FIXTURES"), "lua.tar"))
	if err != nil {
		t.Fatal(err)
	}
	base := d[:310000]
	l := newAuthLab(t)
	for i := 0; i < 7; i++ {
		v := append([]byte(nil), base...)
		for j := 3901 + i*13; j < len(v); j += 10883 {
			v[j] ^= byte(i + 33)
		}
		l.put(fmt.Sprintf("delta/%02d", i), v)
	}
	l.offline(func() {})
	for _, order := range []string{"oldest", "newest"} {
		for _, k := range []int{2, 8} {
			p := AuthPolicy{AllowDelta: true, NoReadCost: true, Order: order, Strategy: "forced", Candidates: k, MinSaving: .01, PriceCurrentStorage: true}
			r, e := l.s.AuthorityMigrateContext(context.Background(), p)
			if e != nil || len(r.Plans) != 7 {
				t.Fatalf("delta plan: %v %+v", e, r)
			}
			deltas := 0
			for _, x := range r.Plans {
				if x.Form == "delta?" {
					deltas++
				}
			}
			if deltas == 0 {
				t.Fatalf("missing real native delta admissions %+v", r)
			}
			data, e := json.Marshal(r.Plans)
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("MA48DELTAPLAN order=%s k=%d plans=%d deltas=%d wire=%x", order, k, len(r.Plans), deltas, sha256.Sum256(data))
		}
	}
}
