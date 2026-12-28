package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func hashStore2608(dir string) (map[string][32]byte, error) {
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

func TestBacklogProjectedRecoveryPlan2608(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if cli := os.Getenv("ZS_PLAN_CLI_2608"); cli != "" {
		var args []string
		must(json.Unmarshal([]byte(cli), &args))
		runRecoveryCmd(args)
		return
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner pin")
	}
	old, body := raw[:32768], raw[65536:98304]
	if dir := os.Getenv("ZS_PLAN_CUT_2608"); dir != "" {
		s, e := OpenStore(dir)
		must(e)
		id := os.Getenv("ZS_PLAN_TREE_2608")
		root, e := s.FileTreeRootAt(id, 0)
		must(e)
		req := TransactionRequest{Version: 2, Do: []TransactionChange{{Put: "s3://fixture/key", Base64: body}}, Roots: []TransactionRoot{{Tree: id, Expect: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment()), Do: []FileTreeOp{{Op: "put", Path: "/state", Data: body}}}, {Tree: os.Getenv("ZS_PLAN_NEW_2608"), Create: true, Do: []FileTreeOp{{Op: "put", Path: "/created", Data: body}}}}}
		testHook = func(p string) {
			if p == hookRootTxnDecided {
				os.Exit(73)
			}
		}
		_, e = s.Transact(t.Context(), req)
		must(e)
		t.Fatal("cut not reached")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	for _, b := range []string{"fixture", "adopted"} {
		must(s.CreateBucket(b))
		_, e = s.PutObject(b, "key", old, "", nil)
		must(e)
	}
	_, e = s.OwnerDo(OwnerRequest{Version: 1, Op: "create", Name: "plan-owner"})
	must(e)
	_, e = s.OwnerDo(OwnerRequest{Version: 1, Op: "adopt", Owner: "plan-owner", Roots: []string{"bucket:adopted"}})
	must(e)
	tr, e := s.FileTreeCreate()
	must(e)
	tw, e := s.FileTreeOpen(tr.Tree, tr.Gen)
	must(e)
	must(tw.Apply(&FileTreeOp{Op: "put", Path: "/state", Data: old}))
	tr, e = tw.Commit()
	must(e)
	must(tw.Close())
	initial, e := s.recoveryState()
	must(e)
	must(s.Close())
	newID := newUUIDv7()
	exe, e := os.Executable()
	must(e)
	c := exec.Command(exe, "-test.run", "^TestBacklogProjectedRecoveryPlan2608$")
	c.Env = append(os.Environ(), "ZS_PLAN_CUT_2608="+dir, "ZS_PLAN_TREE_2608="+tr.Tree, "ZS_PLAN_NEW_2608="+newID)
	out, e := c.CombinedOutput()
	var ex *exec.ExitError
	if !errors.As(e, &ex) || ex.ExitCode() != 73 {
		t.Fatal("owned process cut", e, string(out))
	}
	before, e := hashStore2608(dir)
	must(e)
	v, e := OpenDecidedRootView(dir)
	must(e)
	report := v.Report()
	if len(report.Roots) != 2 || report.PendingTransactions != 1 {
		t.Fatal("decision receipt", report)
	}
	plan, e := v.Plan()
	must(e)
	if plan.SourceCut != "exclusive-writer-lease/decided-roots" || plan.DecidedRoots == nil || !reflect.DeepEqual(*plan.DecidedRoots, report) {
		t.Fatal("provenance", plan)
	}
	must(plan.checkDecidedReceipt())
	if len(plan.Roots) != len(initial.Roots)+2 || len(plan.Uncovered) != len(plan.Roots) || len(plan.Sources) != 0 {
		t.Fatal("root/coverage inventory", plan)
	}
	if len(plan.Settings.Owners) != 1 || !reflect.DeepEqual(initial.Settings, plan.Settings) {
		t.Fatal("unrelated owner and settings changed", initial.Settings, plan.Settings)
	}
	must(v.Close())
	if _, e = v.Plan(); e == nil {
		t.Fatal("closed view admitted")
	}
	if e = writeDecidedRecoveryPlan(dir, filepath.Join(dir, "plan.json")); e == nil {
		t.Fatal("source internal output admitted")
	}
	parent := t.TempDir()
	must(os.Symlink(dir, filepath.Join(parent, "alias")))
	if e = writeDecidedRecoveryPlan(dir, filepath.Join(parent, "alias", "plan.json")); e == nil {
		t.Fatal("source parent alias admitted")
	}
	target := filepath.Join(parent, "plan.json")
	args, e := json.Marshal([]string{"decided-plan", "-store", dir, "-out", target})
	must(e)
	cli := exec.Command(exe, "-test.run", "^TestBacklogProjectedRecoveryPlan2608$")
	cli.Env = append(os.Environ(), "ZS_PLAN_CLI_2608="+string(args))
	cliout, e := cli.CombinedOutput()
	if e != nil {
		t.Fatal(e, string(cliout))
	}
	sealed, e := readRecoveryPlan(target)
	must(e)
	if !reflect.DeepEqual(sealed.Roots, plan.Roots) || !reflect.DeepEqual(sealed.Settings, plan.Settings) || !reflect.DeepEqual(sealed.DecidedRoots, plan.DecidedRoots) {
		t.Fatal("CLI exact plan")
	}
	// Old-format plan has no new fields and still seals and loads.
	legacy := *initial
	oldbytes, e := legacy.seal()
	must(e)
	oldpath := filepath.Join(parent, "legacy.json")
	must(os.WriteFile(oldpath, oldbytes, 0600))
	_, e = readRecoveryPlan(oldpath)
	must(e)
	after, e := hashStore2608(dir)
	must(e)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("source changed")
	}
	owner, e := OpenStore(dir)
	must(e)
	defer owner.Close()
	recovered, e := owner.recoveryState()
	must(e)
	if !reflect.DeepEqual(plan.Roots, recovered.Roots) || !reflect.DeepEqual(plan.Settings, recovered.Settings) || plan.JournalSeq != recovered.JournalSeq {
		t.Fatalf("projected plan differs from actual owner recovery: projected seq=%d roots=%+v settings=%+v actual seq=%d roots=%+v settings=%+v", plan.JournalSeq, plan.Roots, plan.Settings, recovered.JournalSeq, recovered.Roots, recovered.Settings)
	}
	check := sealed.compare(recovered)
	if len(check.Missing)+len(check.Different)+len(check.Extra) != 0 {
		t.Fatal(check)
	}
	verdict, e := owner.Verify(true)
	must(e)
	if !verdict.OK() {
		t.Fatal(verdict.Issues)
	}
	t.Logf("actual owner redo exact projected plan: physical initial roots=%d + decided roots=%d, uncovered=%d, owner roster=%d, journal=%d; source files unchanged=%d", len(initial.Roots), len(report.Roots), len(plan.Uncovered), len(plan.Settings.Owners), plan.JournalSeq, len(before))
}
