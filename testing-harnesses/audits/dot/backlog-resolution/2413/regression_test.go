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

func TestBacklogRecoveryPlanTermination2413(t *testing.T) {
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
	root := filepath.Join(dir, "source")
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("plan-data"))
	must(s.KeepVersions("plan-data"))
	for i := range 2 {
		_, e = s.PutObject("plan-data", "source", raw[i*65536:(i+1)*65536], "application/octet-stream", nil)
		must(e)
	}
	_, e = s.FileTreeCreate()
	must(e)
	_, e = s.VolumeCreate(1<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	p, e := s.recoveryState()
	must(e)
	b, e := p.seal()
	must(e)
	must(s.Close())
	plan := filepath.Join(dir, "plan")
	for i, tail := range []string{"", "\n\t  ", "\r\n"} {
		v := append(bytes.Clone(b), tail...)
		must(os.WriteFile(plan, v, 0600))
		a, e := stockReadRecoveryPlan2413(plan)
		must(e)
		c, e := readRecoveryPlan(plan)
		must(e)
		if a.Sum != p.Sum || c.Sum != p.Sum {
			t.Fatal("canonical plan identity", i)
		}
		checked, e := checkRecovery(plan, root)
		must(e)
		if !checked.Same {
			t.Fatal("valid actual full root proof", checked)
		}
	}
	for i, tail := range []string{" {}", " null", " []", " 0", " false", " \"extra\"", "\n{", "\nnot-json", "\x00"} {
		v := append(bytes.Clone(b), tail...)
		must(os.WriteFile(plan, v, 0600))
		a, e := stockReadRecoveryPlan2413(plan)
		must(e)
		if a.Sum != p.Sum {
			t.Fatal("stock plan identity", i)
		}
		if _, e = readRecoveryPlan(plan); e == nil || !strings.Contains(e.Error(), "trailing data") {
			t.Fatal("explicit boundary", i, e)
		}
		if _, e = checkRecovery(plan, root); e == nil {
			t.Fatal("invalid check", i)
		}
		dest := filepath.Join(dir, fmt.Sprint("dest", i))
		_, e = runRecovery(plan, dest, recoveryOptions{Archives: []string{"not-needed-invalid-plan"}})
		if e == nil || !strings.Contains(e.Error(), "trailing data") {
			t.Fatal("explicit preflight", i, e)
		}
		if _, e = os.Stat(dest + recoveryStageExt); !os.IsNotExist(e) {
			t.Fatal("staging unexpectedly created", i, e)
		}
	}
	t.Logf("actual_roots=%d plan_sha=%s valid_whitespace=3 trailing_refusals=9 no_staging=true", len(p.Roots), p.Sum)
}
