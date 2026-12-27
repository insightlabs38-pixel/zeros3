package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogRecoveryOwnerName2491(t *testing.T) {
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
	home := t.TempDir()
	root := filepath.Join(home, "store")
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	for i, b := range []string{"alpha", "beta"} {
		must(s.CreateBucket(b))
		_, e = s.PutObject(b, "actual", raw[i*65536:(i+1)*65536], "application/octet-stream", nil)
		must(e)
	}
	a, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "original-owner"})
	must(e)
	b, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "unrelated-owner"})
	must(e)
	_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: a.ID, Roots: []string{"bucket:alpha"}})
	must(e)
	_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: b.ID, Roots: []string{"bucket:beta"}})
	must(e)
	original, e := s.recoveryState()
	must(e)
	wire, e := original.seal()
	must(e)
	planPath := filepath.Join(home, "plan.json")
	must(os.WriteFile(planPath, wire, 0600))
	must(s.Close())
	same, e := checkRecovery(planPath, root)
	must(e)
	if !same.Same {
		t.Fatal("original actual owner plan", same)
	}
	s, e = OpenStore(root)
	must(e)
	_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "rename", Owner: a.ID, Name: "renamed-owner"})
	must(e)
	live, e := s.recoveryState()
	must(e)
	if len(live.Settings.Owners) != 2 {
		t.Fatal("owner fixture")
	}
	c := original.compare(live)
	if c.Same || len(c.Missing) != 0 || len(c.Extra) == 0 || len(c.Different) != 1 || !strings.Contains(c.Different[0], "original-owner name: renamed-owner") {
		t.Fatal("actual owner name difference", c)
	}
	must(s.Close())
	checked, e := checkRecovery(planPath, root)
	must(e)
	if checked.Same || !strings.Contains(strings.Join(checked.Different, ";"), "renamed-owner") {
		t.Fatal("native check missed name", checked)
	}
	s, e = OpenStore(root)
	must(e)
	_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "rename", Owner: a.ID, Name: "original-owner"})
	must(e)
	live, e = s.recoveryState()
	must(e)
	c = original.compare(live)
	if !c.Same || len(c.Extra) == 0 {
		t.Fatal("existing extra root advisory semantics changed", c)
	}
	for i, b := range []string{"alpha", "beta"} {
		_, got, e := s.GetObject(b, "actual")
		must(e)
		if !bytes.Equal(got, raw[i*65536:(i+1)*65536]) {
			t.Fatal("actual owner body changed")
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual owner name difference=%v; restored original name with %d additional owner root generations accepted as incumbent extra-root advisory", checked.Different, len(c.Extra))
}
