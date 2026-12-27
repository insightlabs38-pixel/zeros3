package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type continuation2447 struct {
	Step         int
	Workspace    string
	Generation   uint64
	Commitment   string
	WorkspaceSHA [32]byte
	SemanticSHA  [32]byte
	Previous     [32]byte
	// Explicit capability declaration: a durable semantic/filesystem record
	// never implies that a process or external handle can be restored.
	Process  string
	External string
}

func TestBacklogAtomicContinuationRecord2447(t *testing.T) {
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
	payload := func(step int) ([]byte, []byte) {
		at := step * 65536
		return raw[at : at+32768], raw[at+32768 : at+65536]
	}
	read := func(s *Store, id string, gen uint64, path string) []byte {
		rd, e := s.FileTreeOpenReader(id, gen)
		must(e)
		defer rd.Close()
		f, e := rd.Open(path)
		must(e)
		b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
		must(e)
		return b
	}
	publish := func(s *Store, workID, stateID string, step int, previous [32]byte) (TransactionResult, error) {
		w, e := s.FileTreeRootAt(workID, 0)
		if e != nil {
			return TransactionResult{}, e
		}
		st, e := s.FileTreeRootAt(stateID, 0)
		if e != nil {
			return TransactionResult{}, e
		}
		body, semantic := payload(step)
		req := TransactionRequest{Version: 2, Roots: []TransactionRoot{
			{Tree: workID, Expect: w.Gen, Commitment: fmt.Sprintf("%x", w.commit), Do: []FileTreeOp{{Op: "put", Path: "/workspace", Data: body}}},
			{Tree: stateID, Expect: st.Gen, Commitment: fmt.Sprintf("%x", st.commit), last: func(made []TransactionRooted) ([]FileTreeOp, error) {
				if len(made) != 2 || made[0].Tree != workID || made[0].Generation != w.Gen+1 || made[0].Commitment == "" || made[1].Tree != "" {
					return nil, errors.New("missing staged workspace identity")
				}
				rec := continuation2447{Step: step, Workspace: workID, Generation: made[0].Generation, Commitment: made[0].Commitment, WorkspaceSHA: sha256.Sum256(body), SemanticSHA: sha256.Sum256(semantic), Previous: previous, Process: "not-durable", External: "not-restored"}
				b, e := json.Marshal(rec)
				if e != nil {
					return nil, e
				}
				return []FileTreeOp{{Op: "put", Path: "/latest", Data: b}, {Op: "put", Path: fmt.Sprintf("/state-%03d", step), Data: b}, {Op: "put", Path: fmt.Sprintf("/semantic-%03d", step), Data: semantic}}, nil
			}},
		}}
		return s.Transact(t.Context(), req)
	}
	if cut := os.Getenv("ZS_CONTINUATION_CUT_2447"); cut != "" {
		s, e := OpenStore(os.Getenv("ZS_CONTINUATION_STORE_2447"))
		must(e)
		workID, stateID := os.Getenv("ZS_CONTINUATION_WORK_2447"), os.Getenv("ZS_CONTINUATION_STATE_2447")
		previous := sha256.Sum256(read(s, stateID, 0, "/latest"))
		testHook = func(point string) {
			if point == cut {
				os.Exit(73)
			}
		}
		_, e = publish(s, workID, stateID, 4, previous)
		must(e)
		t.Fatal("cut not reached")
	}
	dir := t.TempDir()
	base := filepath.Join(dir, "base")
	s, e := OpenStore(base)
	must(e)
	w, e := s.FileTreeCreate()
	must(e)
	st, e := s.FileTreeCreate()
	must(e)
	workID, stateID := w.Tree, st.Tree
	var previous [32]byte
	for step := 0; step < 4; step++ {
		res, e := publish(s, workID, stateID, step, previous)
		must(e)
		if len(res.Roots) != 2 {
			t.Fatal("one joint publication", res)
		}
		previous = sha256.Sum256(read(s, stateID, 0, "/latest"))
	}
	must(s.Close())
	check := func(ss *Store, last int) {
		var previous [32]byte
		for step := 0; step <= last; step++ {
			frame := read(ss, stateID, 0, fmt.Sprintf("/state-%03d", step))
			var rec continuation2447
			must(json.Unmarshal(frame, &rec))
			body, semantic := payload(step)
			if rec.Step != step || rec.Workspace != workID || rec.Previous != previous || rec.WorkspaceSHA != sha256.Sum256(body) || rec.SemanticSHA != sha256.Sum256(semantic) || rec.Process != "not-durable" || rec.External != "not-restored" {
				t.Fatal("exact continuation record", rec)
			}
			rt, e := ss.FileTreeRootAt(workID, rec.Generation)
			must(e)
			if rec.Commitment != fmt.Sprintf("%x", rt.commit) {
				t.Fatal("record staged commitment mismatch")
			}
			if !bytes.Equal(read(ss, workID, rec.Generation, "/workspace"), body) || !bytes.Equal(read(ss, stateID, 0, fmt.Sprintf("/semantic-%03d", step)), semantic) {
				t.Fatal("actual workspace or semantic payload")
			}
			if step == last {
				head, e := ss.FileTreeRootAt(workID, 0)
				must(e)
				if head.Gen != rec.Generation || !bytes.Equal(frame, read(ss, stateID, 0, "/latest")) {
					t.Fatal("latest split from actual workspace")
				}
			}
			previous = sha256.Sum256(frame)
		}
		v, e := ss.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
	for _, cut := range []string{hookRootTxnStaged, hookRootTxnDecided, hookRootTxnInstalled, hookRootTxnSynced} {
		clone := filepath.Join(dir, cut)
		must(os.CopyFS(clone, os.DirFS(base)))
		executable, e := os.Executable()
		must(e)
		cmd := exec.Command(executable, "-test.run", "^TestBacklogAtomicContinuationRecord2447$")
		cmd.Env = append(os.Environ(), "ZS_CONTINUATION_CUT_2447="+cut, "ZS_CONTINUATION_STORE_2447="+clone, "ZS_CONTINUATION_WORK_2447="+workID, "ZS_CONTINUATION_STATE_2447="+stateID)
		out, e := cmd.CombinedOutput()
		var exit *exec.ExitError
		if !errors.As(e, &exit) || exit.ExitCode() != 73 {
			t.Fatal("actual subprocess cut", cut, e, string(out))
		}
		s, e := OpenStore(clone)
		must(e)
		last := 4
		if cut == hookRootTxnStaged {
			last = 3
		}
		check(s, last)
		must(s.Close())
		t.Logf("actual_cut=%s last_durable_step=%d workspace_and_semantic_history_exact=true process_not_durable=true external_not_restored=true", cut, last)
	}
}
