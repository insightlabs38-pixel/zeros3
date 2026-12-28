package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func projectedRoots2603(s *Store) (map[string]*bundleRoot, error) {
	if !s.sharedOpen || s.txnPending != 0 || s.vols.txns.pending < 0 || s.journal == nil || s.journal.tail != nil && !s.journal.tailProven {
		return nil, fmt.Errorf("read-only evidence incomplete")
	}
	names, e := s.rootIntents()
	if e != nil {
		return nil, e
	}
	out := map[string]*bundleRoot{}
	for _, name := range names {
		b, e := os.ReadFile(name)
		if e != nil {
			return nil, e
		}
		from, roots, e := parseRootIntent(b)
		if e != nil {
			return nil, e
		}
		decided, e := s.decidedRoots(from, roots)
		if e != nil {
			return nil, e
		}
		if !decided {
			continue
		}
		for _, r := range roots {
			_, gone, e := s.rootInPlace(r)
			if e != nil {
				return nil, e
			}
			if gone {
				continue
			}
			key := r.kind.name() + ":" + r.id
			if prior := out[key]; prior != nil {
				if prior.gen == r.gen && prior.commit != r.commit {
					return nil, fmt.Errorf("root decision identity conflict")
				}
				if prior.gen >= r.gen {
					continue
				}
			}
			out[key] = r
		}
	}
	return out, nil
}
func readProjectedTree2603(s *Store, r *FileTreeRoot, path string) ([]byte, error) {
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
func readProjectedVolume2603(s *Store, r *VolumeRoot, n int) ([]byte, error) {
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
func hashTree2603(dir string) (map[string][32]byte, error) {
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
func TestBacklogDecidedReadOnlyRoot2603(t *testing.T) {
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
	old, newBody := source[0:32768], source[65536:98304]
	volumeBody := source[98304:131072]
	objectBody := source[131072:163840]
	if cut := os.Getenv("ZS_READONLY_DECISION_CUT_2603"); cut != "" {
		s, e := OpenStore(os.Getenv("ZS_READONLY_DECISION_STORE_2603"))
		must(e)
		tree, vol := os.Getenv("ZS_READONLY_DECISION_TREE_2603"), os.Getenv("ZS_READONLY_DECISION_VOL_2603")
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
			c := exec.Command(exe, "-test.run", "^TestBacklogDecidedReadOnlyRoot2603$")
			c.Env = append(os.Environ(), "ZS_READONLY_DECISION_CUT_2603="+cut, "ZS_READONLY_DECISION_STORE_2603="+clone, "ZS_READONLY_DECISION_TREE_2603="+tr.Tree, "ZS_READONLY_DECISION_VOL_2603="+vr.Volume)
			output, e := c.CombinedOutput()
			var ex *exec.ExitError
			if !errors.As(e, &ex) || ex.ExitCode() != 73 {
				t.Fatal("actual owned cut", e, string(output))
			}
			before, e := hashTree2603(clone)
			must(e)
			ro, e := OpenStoreSharedPrefix(clone)
			must(e)
			projected, e := projectedRoots2603(ro)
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
			if !decided && len(projected) != 0 {
				t.Fatal("uncommitted root projected")
			}
			var treeCommit, volCommit [32]byte
			pending := ro.vols.txns.pending
			if decided {
				a, b := projected["tree:"+tr.Tree], projected["volume:"+vr.Volume]
				if a == nil || b == nil {
					t.Fatal("missing authoritative decided roots", projected)
				}
				treeCommit, volCommit = a.commit, b.commit
				tdata, e := readProjectedTree2603(ro, a.tree, "/state")
				must(e)
				if !bytes.Equal(tdata, newBody) {
					t.Fatal("tree exact projected")
				}
				vdata, e := readProjectedVolume2603(ro, b.vol, len(volumeBody))
				must(e)
				if !bytes.Equal(vdata, volumeBody) {
					t.Fatal("volume exact projected")
				}
			}
			must(ro.Close())
			after, e := hashTree2603(clone)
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
			tdata, e := readProjectedTree2603(owner, troot, "/state")
			must(e)
			vdata, e := readProjectedVolume2603(owner, vroot, len(old))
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
			t.Logf("actual owned cut=%s read-only pending=%d exact decided roots=%d actual object/tree/volume agreement and source files unchanged=%d", cut, pending, len(projected), len(before))
		})
	}
}
