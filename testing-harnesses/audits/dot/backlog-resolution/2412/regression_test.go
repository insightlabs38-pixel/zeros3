package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBacklogRecoveryBudgetDeclaration2412(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "store")
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("data"))
	_, e = s.PutObject("data", "initial", raw[:4096], "application/octet-stream", nil)
	must(e)
	plan := filepath.Join(dir, "plan.json")
	budget := filepath.Join(dir, "policy.json")
	equiv := filepath.Join(dir, "equiv.json")
	other := filepath.Join(dir, "other.json")
	unit := fmt.Sprintf(`{"version":%d,"scopes":[{"name":"limit","members":["data"],"max_bytes":"64KiB","max_objects":3}]}`, budgetVersion)
	numeric := strings.Replace(unit, `"64KiB"`, "65536", 1)
	different := strings.Replace(numeric, "65536", "32768", 1)
	for p, b := range map[string]string{budget: unit, equiv: numeric, other: different} {
		must(os.WriteFile(p, []byte(b), 0600))
	}
	p, e := s.recoveryState()
	must(e)
	baseline, e := p.seal()
	must(e)
	if bytes.Contains(baseline, []byte("runtime_budgets")) {
		t.Fatal("ordinary plan changed")
	}
	arRoots, e := s.scopeRoots(scopeName("data", ""), nil)
	must(e)
	arch := filepath.Join(dir, "data.tar")
	af, e := os.Create(arch)
	must(e)
	_, e = writeArchive(s, nil, arRoots, af, archiveOptions{codec: archRaw, workers: 2})
	must(e)
	must(af.Close())
	must(s.Close())
	runRecoveryCmd([]string{"plan", "-store", root, "-budgets", budget, "-out", plan})
	saved, e := readRecoveryPlan(plan)
	must(e)
	if saved.RuntimeBudgets == nil || saved.RuntimeBudgets.Scopes[0].MaxBytes == nil || int64(*saved.RuntimeBudgets.Scopes[0].MaxBytes) != 65536 {
		t.Fatal("exact embedded declaration", saved)
	}
	plain, e := checkRecovery(plan, root)
	must(e)
	if !plain.Same || len(plain.RuntimeUnchecked) != 1 || len(plain.RuntimeChecked) != 0 {
		t.Fatal("not activated or falsely checked", plain)
	}
	for _, f := range []string{budget, equiv} {
		c, e := checkRecoveryWithBudget(plan, root, f)
		must(e)
		if !c.Same || len(c.RuntimeChecked) != 1 || len(c.RuntimeUnchecked) != 0 {
			t.Fatal("canonical equivalent", c)
		}
	}
	c, e := checkRecoveryWithBudget(plan, root, other)
	must(e)
	if c.Same || len(c.Different) != 1 || len(c.RuntimeChecked) != 1 {
		t.Fatal("explicit mismatch", c)
	}
	bad := filepath.Join(dir, "bad.json")
	must(os.WriteFile(bad, []byte(unit+" {}"), 0600))
	if _, e = recoveryBudgetFile(bad); e == nil {
		t.Fatal("trailing declaration")
	}
	must(os.WriteFile(bad, []byte(strings.Replace(unit, "max_objects", "unexpected", 1)), 0600))
	if _, e = recoveryBudgetFile(bad); e == nil {
		t.Fatal("unknown declaration")
	}
	// Embedded plan with a recomputed outer checksum must still validate budget semantics.
	malformed := *saved
	q := *saved.RuntimeBudgets
	q.Scopes = slicesCloneBudget2412(q.Scopes)
	q.Scopes[0].Members = nil
	malformed.RuntimeBudgets = &q
	mb, e := malformed.seal()
	must(e)
	must(os.WriteFile(bad, mb, 0600))
	if _, e = readRecoveryPlan(bad); e == nil {
		t.Fatal("malformed embedded declaration")
	}
	runRecoveryCmd([]string{"check", "-plan", plan, "-store", root, "-budgets", equiv})
	// Explicit existing server configuration, not recovery command application.
	restored := filepath.Join(dir, "restored")
	restoredCheck, e := runRecovery(plan, restored, recoveryOptions{Archives: []string{arch}})
	must(e)
	if !restoredCheck.Same || len(restoredCheck.RuntimeUnchecked) != 1 {
		t.Fatal("actual recovery declaration not applied", restoredCheck)
	}
	s, e = OpenStore(restored)
	must(e)
	defer s.Close()
	if s.budgets.Load() != nil {
		t.Fatal("declaration auto-activated")
	}
	must(s.loadBudgets(budget))
	cred := Credentials{AccessKeyID: "LOCAL2412", SecretAccessKey: "OwnedBudgetVerification"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	put := func(key string, body []byte) int {
		r, e := http.NewRequest("PUT", srv.URL+"/data/"+key, bytes.NewReader(body))
		must(e)
		must(signSigV4Request(r, cred, "us-east-1", fmt.Sprintf("%x", sha256.Sum256(body)), time.Now()))
		resp, e := srv.Client().Do(r)
		must(e)
		defer resp.Body.Close()
		_, e = io.Copy(io.Discard, resp.Body)
		must(e)
		return resp.StatusCode
	}
	small := put("small", raw[4096:8192])
	large := put("large", raw[:70<<10])
	if small < 200 || small >= 300 || large >= 200 && large < 300 {
		t.Fatal("actual verified runtime budget", small, large)
	}
	_, b, e := s.GetObject("data", "small")
	must(e)
	if !bytes.Equal(b, raw[4096:8192]) {
		t.Fatal("native byte proof")
	}
	if _, _, e = s.GetObject("data", "large"); e == nil {
		t.Fatal("overbudget native object published")
	}
	third := put("third", raw[8192:12288])
	fourth := put("fourth", raw[12288:16384])
	if third < 200 || third >= 300 || fourth >= 200 && fourth < 300 {
		t.Fatal("actual object limit", third, fourth)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	out, e := json.Marshal(saved.RuntimeBudgets)
	must(e)
	t.Logf("canonical_declaration_bytes=%d exact_check=true mismatch_detected=%v explicit_signed_small=%d explicit_signed_large=%d", len(out), c.Different, small, large)
}
func slicesCloneBudget2412(x []BudgetScope) []BudgetScope { return append([]BudgetScope(nil), x...) }
