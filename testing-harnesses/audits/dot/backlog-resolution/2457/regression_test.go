package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"testing"
)

func TestBacklogNativeExplicitNoGenericForms2457(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if os.Getenv("ZS_EXPLICIT_NO_FORMS_2457") == "1" {
		runAuthority([]string{"optimize", "-store", os.Getenv("ZS_NO_FORMS_STORE_2457"), "-apply", "-no-rep", "-no-delta", "-profile", "archive", "-workers", "2"})
		os.Exit(0)
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	if p := (OptimizePolicy{}).norm(); !p.AllowDelta || p.AllowRep {
		t.Fatal("implicit programmatic default changed")
	}
	if p := (OptimizePolicy{AuthPolicy: AuthPolicy{AllowRep: true}}).norm(); p.AllowDelta || !p.AllowRep {
		t.Fatal("rep-only policy changed")
	}
	if p := (OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true}}).norm(); !p.AllowDelta || p.AllowRep {
		t.Fatal("delta-only policy changed")
	}
	explicit := (OptimizePolicy{ExplicitNoGenericForms: true}).norm()
	if explicit.AllowDelta || explicit.AllowRep || explicit.norm().AllowDelta {
		t.Fatal("explicit disabled forms not stable")
	}
	a, e := json.Marshal(explicit)
	must(e)
	b, e := json.Marshal((OptimizePolicy{}).norm())
	must(e)
	if bytes.Equal(a, b) {
		t.Fatal("explicit policy not distinct cache key")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	must(s.CreateBucket("memo"))
	for i := range 32 {
		at := (i * 8191) % (len(raw) - 16384)
		_, e = s.PutObject("memo", fmt.Sprintf("key-%04d", i), raw[at:at+16384], "", nil)
		must(e)
	}
	s.sealSegments()
	must(s.Close())
	exe, e := os.Executable()
	must(e)
	cmd := exec.Command(exe, "-test.run", "^TestBacklogNativeExplicitNoGenericForms2457$")
	cmd.Env = append(os.Environ(), "ZS_EXPLICIT_NO_FORMS_2457=1", "ZS_NO_FORMS_STORE_2457="+dir, "ZEROS3_PLAN_CACHE=off")
	out, e := cmd.Output()
	must(e)
	var rep OptimizeReport
	must(json.Unmarshal(out, &rep))
	if rep.Applied != 0 || rep.Failed != 0 || len(rep.Changes) != 0 {
		t.Fatal("explicit no generic forms performed actual publication", rep.Changes)
	}
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	for i := range 32 {
		at := (i * 8191) % (len(raw) - 16384)
		_, b, e := s.GetObject("memo", fmt.Sprintf("key-%04d", i))
		must(e)
		if !bytes.Equal(b, raw[at:at+16384]) {
			t.Fatal("exact retained object")
		}
		r, e := s.authLoad(sha256.Sum256(b))
		must(e)
		if r != nil {
			t.Fatal("unexpected new authority form")
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Log("actual explicit dual-disable CLI applied zero generic forms on original 32-object source family; implicit default and single disables preserved")
}
