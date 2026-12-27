package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogExactRecoverySettingCompare2431(t *testing.T) {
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
	must(s.CreateBucket("actual"))
	_, e = s.PutObject("actual", "data", raw[:65536], "application/octet-stream", nil)
	must(e)
	lifecycle := func(s *Store, days int) {
		prefix := ""
		l := &lifecycleConfig{Rules: []lifecycleSpec{{ID: "actual", Status: "Enabled", Prefix: &prefix, Expiration: &lifecycleExpiration{Days: &days}}}}
		b, e := json.Marshal(l)
		must(e)
		rules, e := parseLifecycleJSON(b)
		must(e)
		must(s.SetLifecycle("actual", rules))
	}
	lifecycle(s, 30)
	must(s.Close())
	must(saveTierPolicy(root, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "actual", Tier: "hot"}, {Scope: "history", Bucket: "actual", Tier: "cold"}}}))
	var domains []string
	for i := range 3 {
		p := filepath.Join(dir, fmt.Sprintf("d%d", i))
		must(os.Mkdir(p, 0700))
		domains = append(domains, p)
	}
	must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	must(e)
	p, e := s.recoveryState()
	must(e)
	_, e = p.seal()
	must(e)
	if p.Settings.Protection == nil || !p.Settings.Protection.Shared || p.Settings.Buckets[0].Lifecycle == "" || p.Settings.TierPolicy == "" {
		t.Fatal("actual fixture")
	}
	got, e := s.recoveryState()
	must(e)
	if !p.compare(got).Same {
		t.Fatal("same actual setting")
	}
	// A declared requirement for distinct-device protection must not be silently treated as
	// equivalent to the actual config permitting shared devices. No physical-device independence claim.
	desired := *p
	desired.Settings = p.Settings
	prot := *p.Settings.Protection
	prot.Shared = false
	desired.Settings.Protection = &prot
	delta := desired.compare(got)
	if delta.Same || len(delta.Different) != 1 || !strings.Contains(delta.Different[0], "shared-device-permitted") {
		t.Fatal("explicit declared policy mismatch", delta)
	}
	accepted := desired.compare(got, "protection")
	if !accepted.Same || len(accepted.Accepted) != 1 {
		t.Fatal("explicit policy acceptance", accepted)
	}
	// Diagnostics deliberately may be lossy: verify comparison is full before formatting.
	display := func(string) string { return "summary" }
	if recoverySettingDifference("setting", "first canonical value", "second canonical value", display) == "" || recoverySettingDifference("setting", "same", "same", display) != "" {
		t.Fatal("diagnostic renderer became equality predicate")
	}
	lifecycle(s, 90)
	must(s.Close())
	must(saveTierPolicy(root, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "actual", Tier: "warm"}, {Scope: "history", Bucket: "actual", Tier: "cold"}}}))
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	changed, e := s.recoveryState()
	must(e)
	delta = p.compare(changed)
	if delta.Same {
		t.Fatal("actual canonical settings changed")
	}
	var life, tier bool
	for _, d := range delta.Different {
		life = life || strings.HasPrefix(d, "bucket actual lifecycle:")
		tier = tier || strings.HasPrefix(d, "tier policy:")
		if strings.Contains(d, "\"rules\"") || strings.Contains(d, "\"expiration\"") {
			t.Fatal("raw full setting in diagnostic")
		}
	}
	if !life || !tier {
		t.Fatal("actual changes not reported", delta)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual lifecycle and tier policy differ; original shared-device declaration exact; diagnostics=%v", delta.Different)
}
