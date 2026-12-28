package main

import (
	"strings"
	"testing"
)

func TestBacklogIncumbentRecoveryPartial3297(t *testing.T) {
	x := makeRecoveryScopeFixture3297(t)
	full, e := checkRecovery(x.planFile, x.bucketCopy)
	if e != nil {
		t.Fatal(e)
	}
	if full.Same {
		t.Fatal("unrelated roots were silently ignored")
	}
	for _, d := range append(full.Missing, full.Different...) {
		if strings.HasPrefix(d, "bucket:alpha") || strings.HasPrefix(d, "bucket alpha ") {
			t.Fatal("actual partial copy differs in selected bucket", d)
		}
	}
	hasBeta := false
	for _, d := range full.Missing {
		hasBeta = hasBeta || d == "bucket:beta"
	}
	if !hasBeta {
		t.Fatal("unrelated bucket not reported", full)
	}
	owner, e := checkRecovery(x.planFile, x.ownerCopy)
	if e != nil {
		t.Fatal(e)
	}
	if owner.Same {
		t.Fatal("partial owner copy incorrectly full")
	}
	for _, d := range append(owner.Missing, owner.Different...) {
		if strings.HasPrefix(d, "bucket:alpha") || strings.HasPrefix(d, "bucket alpha ") || strings.HasPrefix(d, "owner team") || strings.HasPrefix(d, "tree:"+x.ownerID+"@") {
			t.Fatal("actual partial owner differs", d)
		}
	}
	t.Logf("actual bucket partial full check missing=%v different=%v; owner partial full check missing=%v different=%v", full.Missing, full.Different, owner.Missing, owner.Different)
}
