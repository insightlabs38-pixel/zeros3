package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func readProjectedTree2604(s *Store, r *FileTreeRoot, path string) ([]byte, error) {
	s.vols.mu.Lock()
	if s.vols.readers == nil {
		s.vols.readers = map[string]int{}
	}
	s.vols.readers[volKey(r.Tree, r.Gen)]++
	s.vols.mu.Unlock()
	rd := &FileTreeReader{root: r}
	rd.st = ftState{s: s}
	defer rd.Close()
	view, e := s.ftOpenView(r)
	if e != nil {
		return nil, e
	}
	rd.st.view = view
	f, e := rd.Open(path)
	if e != nil {
		return nil, e
	}
	return io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
}
func readProjectedVolume2604(s *Store, r *VolumeRoot, n int) ([]byte, error) {
	s.vols.mu.Lock()
	if s.vols.readers == nil {
		s.vols.readers = map[string]int{}
	}
	s.vols.readers[r.key()]++
	s.vols.mu.Unlock()
	rd := &VolumeReader{s: s, root: r}
	defer rd.Close()
	v, e := s.volOpenView(r)
	if e != nil {
		return nil, e
	}
	rd.view = v
	b := make([]byte, n)
	nn, e := rd.ReadAt(b, 0)
	if e != nil || nn != n {
		return nil, fmt.Errorf("projected volume read: %d %v", nn, e)
	}
	return b, nil
}
func hashTree2604(dir string) (map[string][32]byte, error) {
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
func TestBacklogNativeDecidedRootView2604(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if raw := os.Getenv("ZS_DECIDED_CLI_2604"); raw != "" {
		var args []string
		must(json.Unmarshal([]byte(raw), &args))
		runJournal(args)
		return
	}
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(source)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source pin")
	}
	old, newBody := source[0:32768], source[65536:98304]
	volumeBody := source[98304:131072]
	objectBody := source[131072:163840]
	if cut := os.Getenv("ZS_READONLY_DECISION_CUT_2604"); cut != "" {
		s, e := OpenStore(os.Getenv("ZS_READONLY_DECISION_STORE_2604"))
		must(e)
		tree, vol := os.Getenv("ZS_READONLY_DECISION_TREE_2604"), os.Getenv("ZS_READONLY_DECISION_VOL_2604")
		tr, e := s.FileTreeRootAt(tree, 0)
		must(e)
		vr, e := s.VolumeRootAt(vol, 0)
		must(e)
		req := TransactionRequest{Version: 2, Do: []TransactionChange{{Put: "s3://fixture/key", Base64: objectBody}}, Roots: []TransactionRoot{{Tree: tree, Expect: tr.Gen, Commitment: fmt.Sprintf("%x", tr.Commitment()), Do: []FileTreeOp{{Op: "put", Path: "/state", Data: newBody}}}, {Volume: vol, Expect: vr.Gen, Commitment: fmt.Sprintf("%x", vr.commit), Write: []TransactionWrite{{Offset: 0, Ranges: []RootRange{{Data: volumeBody}}}}}}}
		testHook = func(p string) {
			if p == cut {
				os.Exit(73)
			}
		}
		_, e = s.Transact(t.Context(), req)
		must(e)
		t.Fatal("process cut not reached")
	}
	dir := t.TempDir()
	base := filepath.Join(dir, "base")
	s, e := OpenStore(base)
	must(e)
	must(s.CreateBucket("fixture"))
	_, e = s.PutObject("fixture", "key", old, "", nil)
	must(e)
	tr, e := s.FileTreeCreate()
	must(e)
	tw, e := s.FileTreeOpen(tr.Tree, tr.Gen)
	must(e)
	must(tw.Apply(&FileTreeOp{Op: "put", Path: "/state", Data: old}))
	tr, e = tw.Commit()
	must(e)
	must(tw.Close())
	vr, e := s.VolumeCreate(1<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	vw, e := s.VolumeOpenWriter(vr.Volume, vr.Gen)
	must(e)
	n, e := vw.WriteAt(old, 0)
	must(e)
	if n != len(old) {
		t.Fatal("seed volume")
	}
	vr, e = vw.Commit()
	must(e)
	must(vw.Close())
	must(s.Close())
	for _, cut := range []string{hookRootTxnStaged, hookRootTxnDecided, hookRootTxnInstalled, hookRootTxnSynced} {
		t.Run(cut, func(t *testing.T) {
			clone := filepath.Join(dir, cut)
			must(os.CopyFS(clone, os.DirFS(base)))
			exe, e := os.Executable()
			must(e)
			c := exec.Command(exe, "-test.run", "^TestBacklogNativeDecidedRootView2604$")
			c.Env = append(os.Environ(), "ZS_READONLY_DECISION_CUT_2604="+cut, "ZS_READONLY_DECISION_STORE_2604="+clone, "ZS_READONLY_DECISION_TREE_2604="+tr.Tree, "ZS_READONLY_DECISION_VOL_2604="+vr.Volume)
			output, e := c.CombinedOutput()
			var ex *exec.ExitError
			if !errors.As(e, &ex) || ex.ExitCode() != 73 {
				t.Fatal("actual owned cut", e, string(output))
			}
			before, e := hashTree2604(clone)
			must(e)
			ro, e := OpenStoreSharedPrefix(clone)
			must(e)
			decided := cut != hookRootTxnStaged
			expectedObject := old
			if decided {
				expectedObject = objectBody
			}
			_, body, e := ro.GetObject("fixture", "key")
			must(e)
			if !bytes.Equal(body, expectedObject) {
				t.Fatal("journal visibility")
			}
			pending := ro.vols.txns.pending
			must(ro.Close())
			strict, e := OpenStoreShared(clone)
			if pending > 0 {
				if e == nil {
					t.Fatal("ordinary shared refusal changed")
				}
			} else {
				must(e)
				must(strict.Close())
			}
			view, e := OpenDecidedRootView(clone)
			must(e)
			report := view.Report()
			if report.SourceCut != "exclusive-writer-lease" || report.PendingTransactions != pending || report.JournalSeq == 0 {
				t.Fatal("view receipt", report)
			}
			if owner, e := OpenStore(clone); e == nil {
				owner.Close()
				t.Fatal("source writer was admitted under view")
			}
			var treeCommit, volCommit [32]byte
			if !decided {
				if len(report.Roots) != 0 {
					t.Fatal("uncommitted intent projected", report)
				}
				if _, e = view.ReadTree(context.Background(), tr.Tree, 0, "/state", 0, -1, io.Discard); e == nil {
					t.Fatal("staged data visible")
				}
			}
			if decided {
				if len(report.Roots) != 2 || report.DecidedIntents != 1 {
					t.Fatal("decided roots", report)
				}
				for _, r := range report.Roots {
					if cut == hookRootTxnDecided && r.Installed || cut != hookRootTxnDecided && !r.Installed {
						t.Fatal("installation evidence", r, cut)
					}
					var x [32]byte
					var decode []byte
					decode, e = hex.DecodeString(r.Commitment)
					must(e)
					copy(x[:], decode)
					if r.Kind == "tree" {
						treeCommit = x
					} else if r.Kind == "volume" {
						volCommit = x
					}
				}
				var out bytes.Buffer
				n, e := view.ReadTree(context.Background(), tr.Tree, 0, "/state", 0, -1, &out)
				must(e)
				if n != int64(len(newBody)) || !bytes.Equal(out.Bytes(), newBody) {
					t.Fatal("tree exact")
				}
				out.Reset()
				n, e = view.ReadVolume(context.Background(), vr.Volume, 0, 0, int64(len(volumeBody)), &out)
				must(e)
				if n != int64(len(volumeBody)) || !bytes.Equal(out.Bytes(), volumeBody) {
					t.Fatal("volume exact")
				}
				out.Reset()
				n, e = view.ReadTree(context.Background(), tr.Tree, 0, "/state", 123, 456, &out)
				must(e)
				if n != 456 || !bytes.Equal(out.Bytes(), newBody[123:579]) {
					t.Fatal("range exact")
				}
				if n, e = view.ReadTree(context.Background(), tr.Tree, 999999, "/state", 0, -1, io.Discard); e == nil || n != 0 {
					t.Fatal("unknown decided generation")
				}
				if _, e = view.ReadVolume(context.Background(), vr.Volume, 0, 1<<20, 1, io.Discard); e == nil {
					t.Fatal("invalid range")
				}
			}
			must(view.Close())
			if _, e = view.ReadTree(context.Background(), tr.Tree, 0, "/state", 0, -1, io.Discard); e == nil {
				t.Fatal("closed view")
			}
			if cut == hookRootTxnDecided {
				run := func(args []string) ([]byte, error) {
					raw, e := json.Marshal(args)
					must(e)
					cmd := exec.Command(exe, "-test.run", "^TestBacklogNativeDecidedRootView2604$")
					cmd.Env = append(os.Environ(), "ZS_DECIDED_CLI_2604="+string(raw))
					return cmd.CombinedOutput()
				}
				reply, e := run([]string{"decided-roots", "-store", clone})
				must(e)
				var actual DecidedRootReport
				must(json.NewDecoder(bytes.NewReader(reply)).Decode(&actual))
				if len(actual.Roots) != 2 || actual.PendingTransactions != 1 {
					t.Fatal("CLI report", actual)
				}
				// The subprocess test harness prints PASS. Compare only the
				// raw requested byte count; no normal command text precedes it.
				actualBytes, e := run([]string{"read-decided", "-store", clone, "-tree", tr.Tree, "-path", "/state", "-offset", "123", "-length", "456"})
				must(e)
				if len(actualBytes) < 456 || !bytes.Equal(actualBytes[:456], newBody[123:579]) {
					t.Fatal("CLI exact bytes", len(actualBytes))
				}
			}
			after, e := hashTree2604(clone)
			must(e)
			if len(before) != len(after) {
				t.Fatal("source names changed")
			}
			for k, v := range before {
				if after[k] != v {
					t.Fatal("source bytes changed", k)
				}
			}
			owner, e := OpenStore(clone)
			must(e)
			troot, e := owner.FileTreeRootAt(tr.Tree, 0)
			must(e)
			vroot, e := owner.VolumeRootAt(vr.Volume, 0)
			must(e)
			if decided {
				if troot.commit != treeCommit || vroot.commit != volCommit {
					t.Fatal("owner recovery differs from projected commitments")
				}
			} else if troot.commit != tr.commit || vroot.commit != vr.commit {
				t.Fatal("staged transaction installed")
			}
			tdata, e := readProjectedTree2604(owner, troot, "/state")
			must(e)
			vdata, e := readProjectedVolume2604(owner, vroot, len(old))
			must(e)
			wantT, wantV := old, old
			if decided {
				wantT, wantV = newBody, volumeBody
			}
			if !bytes.Equal(tdata, wantT) || !bytes.Equal(vdata, wantV) {
				t.Fatal("recovered body differs")
			}
			verify, e := owner.Verify(true)
			must(e)
			if !verify.OK() {
				t.Fatal(verify.Issues)
			}
			must(owner.Close())
			t.Logf("actual owned cut=%s read-only pending=%d exact decided roots=%d actual object/tree/volume agreement and source files unchanged=%d", cut, pending, len(report.Roots), len(before))
		})
	}
}
