package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBacklogNativeRecoverableArtifactReceipt2455(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if cmd := os.Getenv("ZS_RECOVERABLE_CMD_2455"); cmd != "" {
		args := []string{cmd, "-store", os.Getenv("ZS_RECOVERABLE_STORE_2455")}
		if x := os.Getenv("ZS_RECOVERABLE_GEN_2455"); x != "" {
			args = append(args, "-gen", x)
		}
		args = append(args, os.Getenv("ZS_RECOVERABLE_TREE_2455"), os.Getenv("ZS_RECOVERABLE_SPEC_2455"))
		runTree(args)
		os.Exit(0)
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	executable, e := os.Executable()
	must(e)
	bin, e := os.ReadFile(executable)
	must(e)
	builder := fmt.Sprintf("%x", sha256.Sum256(bin))
	params := fmt.Sprintf("%x", sha256.Sum256([]byte("gzip-best-speed; output-index-v1")))
	gzipIt := func(b []byte) []byte {
		var buf bytes.Buffer
		w, e := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
		must(e)
		_, e = w.Write(b)
		must(e)
		must(w.Close())
		return buf.Bytes()
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	defer func() { s.Close() }()
	source, e := s.FileTreeCreate()
	must(e)
	artifacts, e := s.FileTreeCreate()
	must(e)
	receipt, e := s.FileTreeCreate()
	must(e)
	apply := func(r *FileTreeRoot, ops ...FileTreeOp) *FileTreeRoot {
		x, e := s.FileTreeApply(r.Tree, FileTreeApplyOptions{Expect: r.Gen, Commitment: r.commit}, func(fn func(int, *FileTreeOp) error) error {
			for i := range ops {
				if e := fn(i+1, &ops[i]); e != nil {
					return e
				}
			}
			return nil
		})
		must(e)
		return x.Root
	}
	ref := func(r *FileTreeRoot) TransactionFrom {
		return TransactionFrom{ID: r.Tree, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.commit)}
	}
	outputs := func(p []byte) []FileTreeOp {
		b := gzipIt(p)
		idx := []byte(fmt.Sprintf("source=%x gz=%x\n", sha256.Sum256(p), sha256.Sum256(b)))
		return []FileTreeOp{{Op: "put", Path: "/output.gz", Data: b, Mode: "0644"}, {Op: "put", Path: "/index", Data: idx, Mode: "0640"}}
	}
	firstBody := raw[:1<<20]
	secondBody := raw[1<<20 : 2<<20]
	source = apply(source, FileTreeOp{Op: "put", Path: "/source.go", Data: firstBody, Mode: "0640"})
	artifacts = apply(artifacts, outputs(firstBody)...)
	spec := RecoverableSpec{Source: ref(source), Artifacts: ref(artifacts), Builder: builder, Parameters: params, Inputs: []string{"/source.go"}, Outputs: []string{"/output.gz", "/index"}}
	unrelated, e := s.FileTreeCreate()
	must(e)
	unrelated = apply(unrelated, FileTreeOp{Op: "put", Path: recoverableFile, Data: []byte("ordinary user data")})
	if _, e = s.FileTreeRecordRecoverable(unrelated.Tree, spec); e == nil {
		t.Fatal("overwrote unrelated receipt path")
	}
	unchanged, e := s.FileTreeRootAt(unrelated.Tree, 0)
	must(e)
	if unchanged.commit != unrelated.commit {
		t.Fatal("unrelated root changed")
	}
	first, e := s.FileTreeRecordRecoverable(receipt.Tree, spec)
	must(e)
	if len(first.Receipt.Outputs) != 2 || first.Receipt.Outputs[0].Path != "/index" || first.Root.Generation != receipt.Gen+1 {
		t.Fatal("canonical receipt", first)
	}
	check := func(gen uint64, replacement *TransactionFrom, sourceOK, outputOK, needs bool) {
		c, e := s.FileTreeCheckRecoverable(receipt.Tree, gen, replacement)
		must(e)
		if c.SourceVerified != sourceOK || c.OutputsVerified != outputOK || c.NeedsRegeneration != needs {
			t.Fatal("recoverable receipt result", c)
		}
	}
	check(first.Root.Generation, nil, true, true, false)
	source = apply(source, FileTreeOp{Op: "put", Path: "/source.go", Data: secondBody, Mode: "0640"})
	artifacts = apply(artifacts, outputs(secondBody)...)
	if _, e = s.FileTreeRecordRecoverable(receipt.Tree, spec); e == nil {
		t.Fatal("old head conditions accepted")
	}
	h, e := s.FileTreeRootAt(receipt.Tree, 0)
	must(e)
	if h.Gen != first.Root.Generation {
		t.Fatal("stale record advanced receipt")
	}
	spec2 := spec
	spec2.Source = ref(source)
	spec2.Artifacts = ref(artifacts)
	path := filepath.Join(t.TempDir(), "spec.json")
	wire, e := json.Marshal(spec2)
	must(e)
	must(os.WriteFile(path, wire, 0600))
	// Actual offline command publishes second receipt after exact root checks.
	must(s.Close())
	cli := func(cmd, file, gen string) []byte {
		x := exec.Command(executable, "-test.run", "^TestBacklogNativeRecoverableArtifactReceipt2455$")
		x.Env = append(os.Environ(), "ZS_RECOVERABLE_CMD_2455="+cmd, "ZS_RECOVERABLE_STORE_2455="+dir, "ZS_RECOVERABLE_TREE_2455="+receipt.Tree, "ZS_RECOVERABLE_SPEC_2455="+file, "ZS_RECOVERABLE_GEN_2455="+gen)
		b, e := x.Output()
		must(e)
		return b
	}
	var second RecoverableRecorded
	must(json.Unmarshal(cli("recoverable-record", path, ""), &second))
	if second.Root.Generation != first.Root.Generation+1 || second.Receipt.Sum == first.Receipt.Sum {
		t.Fatal("CLI exact second receipt", second)
	}
	s, e = OpenStore(dir)
	must(e)
	check(first.Root.Generation, nil, true, true, false)
	check(second.Root.Generation, nil, true, true, false)
	// Receipt metadata never retains generated output generations. Missing
	// historical output is not silently replaced by the current sidecar.
	_, e = s.FileTreeRetain(artifacts.Tree, 1)
	must(e)
	check(first.Root.Generation, nil, true, false, true)
	replacement, e := s.FileTreeCreate()
	must(e)
	replacement = apply(replacement, outputs(firstBody)...)
	candidate := ref(replacement)
	check(first.Root.Generation, &candidate, true, true, false)
	changedMode := apply(replacement, FileTreeOp{Op: "setattr", Path: "/output.gz", Mode: "0600"})
	modeCandidate := ref(changedMode)
	check(first.Root.Generation, &modeCandidate, true, false, true)

	wrong, e := s.FileTreeCreate()
	must(e)
	wrong = apply(wrong, outputs(secondBody)...)
	bad := ref(wrong)
	check(first.Root.Generation, &bad, true, false, true)
	b, e := json.Marshal(candidate)
	must(e)
	candidatePath := filepath.Join(filepath.Dir(path), "candidate.json")
	must(os.WriteFile(candidatePath, b, 0600))
	must(s.Close())
	var cliCheck RecoverableCheck
	must(json.Unmarshal(cli("recoverable-check", candidatePath, fmt.Sprint(first.Root.Generation)), &cliCheck))
	if !cliCheck.SourceVerified || !cliCheck.OutputsVerified || cliCheck.NeedsRegeneration {
		t.Fatal("actual CLI replacement check", cliCheck)
	}
	s, e = OpenStore(dir)
	must(e)
	// Source pruning is also visible. A valid independent output does not
	// manufacture source availability or suggest it is regenerable.
	_, e = s.FileTreeRetain(source.Tree, 1)
	must(e)
	check(first.Root.Generation, &candidate, false, true, false)
	check(first.Root.Generation, nil, false, false, false)
	check(second.Root.Generation, nil, true, true, false)
	s.sealSegments()
	must(s.Close())
	_, e = gcCollect(dir, true)
	must(e)
	s, e = OpenStore(dir)
	must(e)
	check(first.Root.Generation, &candidate, false, true, false)
	check(second.Root.Generation, nil, true, true, false)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Log("actual stale receipt refused; exact historic artifact missing after native retention; explicit independently regenerated replacement verified; wrong candidate refused; source loss distinguished; two offline CLI operations and reopen exact")
}
