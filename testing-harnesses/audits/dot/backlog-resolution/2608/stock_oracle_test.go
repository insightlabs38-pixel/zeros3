package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func hashStore2608b(dir string) (map[string][32]byte, error) {
	m := map[string][32]byte{}
	e := filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(dir, p)
		if e != nil {
			return e
		}
		m[rel] = sha256.Sum256(b)
		return nil
	})
	return m, e
}
func ordinaryCoverage2608b(v *DecidedRootView) (int, error) {
	s := v.store
	f := s.formatSnapshot()
	if !slices.Contains(f.Features, txnPubFeature) {
		return 0, nil
	}
	units, e := txnUnitsOf(s.root, f, false, nil)
	if e != nil {
		return 0, e
	}
	n := 0
	for _, u := range units {
		if u.end() > s.journal.writeOffset {
			n++
		}
	}
	return n, nil
}
func TestBacklogDecidedViewOrdinaryPending2608b(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(source)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source pin")
	}
	old, newBody := source[:32768], source[65536:98304]
	if dir := os.Getenv("ZS_DECIDED_PENDING_UNIT_2608b"); dir != "" {
		s, e := OpenStore(dir)
		must(e)
		testHook = func(point string) {
			if point == hookTxnUnitDurable {
				os.Exit(73)
			}
		}
		_, e = s.PutObject("fixture", "key", newBody, "", nil)
		must(e)
		t.Fatal("ordinary durable unit cut not reached")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	must(s.CreateBucket("fixture"))
	_, e = s.PutObject("fixture", "key", old, "", nil)
	must(e)
	must(s.Close())
	initial, e := hashStore2608b(dir)
	must(e)
	v, e := OpenDecidedRootView(dir)
	must(e)
	cleanPlan, e := v.Plan()
	must(e)
	if cleanPlan.DecidedRoots == nil || len(cleanPlan.Roots) != 1 {
		t.Fatal("clean plan", cleanPlan)
	}
	uncovered, e := ordinaryCoverage2608b(v)
	must(e)
	if uncovered != 0 {
		t.Fatal("clean source ordinary coverage", uncovered)
	}
	if len(v.Report().Roots) != 0 || v.Report().PendingTransactions != 0 {
		t.Fatal("clean source report", v.Report())
	}
	must(v.Close())
	same, e := hashStore2608b(dir)
	must(e)
	if len(same) != len(initial) {
		t.Fatal("clean names changed")
	}
	for k, x := range initial {
		if same[k] != x {
			t.Fatal("clean source changed", k)
		}
	}
	exe, e := os.Executable()
	must(e)
	c := exec.Command(exe, "-test.run", "^TestBacklogDecidedViewOrdinaryPending2608b$")
	c.Env = append(os.Environ(), "ZS_DECIDED_PENDING_UNIT_2608b="+dir)
	reply, e := c.CombinedOutput()
	var ex *exec.ExitError
	if !errors.As(e, &ex) || ex.ExitCode() != 73 {
		t.Fatal("actual ordinary source cut", e, string(reply))
	}
	before, e := hashStore2608b(dir)
	must(e)
	ro, e := OpenStoreSharedPrefix(dir)
	must(e)
	pending := ro.txnPending

	_, b, e := ro.GetObject("fixture", "key")
	must(e)
	if !bytes.Equal(b, old) {
		t.Fatal("read-only journal prefix incorrectly advanced")
	}
	must(ro.Close())
	v, e = OpenDecidedRootView(dir)
	if pending != 0 {
		if e == nil {
			v.Close()
			t.Fatal("unconfirmed ordinary pending publication admitted")
		}
	}
	if pending == 0 {
		must(e)
		if _, e = v.Plan(); e == nil {
			t.Fatal("ordinary pending unit accepted in recovery plan")
		}
		uncovered, e = ordinaryCoverage2608b(v)
		must(e)
		if uncovered == 0 {
			t.Fatal("pending durable ordinary unit not distinguished")
		}
		if len(v.Report().Roots) != 0 || v.Report().PendingTransactions != 0 {
			t.Fatal("ordinary unacknowledged unit projected")
		}
		must(v.Close())
	}
	after, e := hashStore2608b(dir)
	must(e)
	if len(before) != len(after) {
		t.Fatal("source names changed")
	}
	for k, x := range before {
		if after[k] != x {
			t.Fatal("source bytes changed", k)
		}
	}
	owner, e := OpenStore(dir)
	must(e)
	defer owner.Close()
	_, b, e = owner.GetObject("fixture", "key")
	must(e)
	if !bytes.Equal(b, newBody) {
		t.Fatal("owner redo data missing")
	}
	verify, e := owner.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
	t.Logf("actual ordinary unit cut shared pending=%d, uncovered authenticated ordinary units=%d, no ordinary unit projected, source files unchanged=%d, owner redo exact", pending, uncovered, len(before))
}
