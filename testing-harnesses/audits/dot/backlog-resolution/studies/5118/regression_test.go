package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
)

type subtree5096 struct {
	sum       [32]byte
	ids       map[uint64]bool
	root      uint64
	present   bool
	rows, raw int64
}

func fullSubtree5096(rd *FileTreeReader, path string) (out subtree5096, err error) {
	out.ids = map[uint64]bool{}
	root, e := rd.Stat(path)
	if errors.Is(e, fs.ErrNotExist) || errors.Is(e, syscall.ENOTDIR) {
		return out, nil
	}
	if e != nil {
		return out, e
	}
	out.present, out.root = true, root.Ino
	h := sha256.New()
	add := func(b []byte) { h.Write(binary.AppendUvarint(nil, uint64(len(b)))); h.Write(b) }
	e = rd.Walk(path, func(i FileTreeInfo) error {
		add([]byte(i.Path))
		h.Write(binary.BigEndian.AppendUint64(nil, i.Ino))
		out.ids[i.Ino] = true
		return nil
	})
	if e != nil {
		return out, e
	}
	ids := make([]uint64, 0, len(out.ids))
	for id := range out.ids {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		p := ftKey(id, 0)[:8]
		it := rd.st.view.iter(p)
		for it.next() && strings.HasPrefix(it.key, p) {
			add([]byte(it.key))
			add(it.val)
			out.rows++
			out.raw += int64(len(it.key) + len(it.val))
		}
		if e = it.err(); e != nil {
			return out, e
		}
	}
	copy(out.sum[:], h.Sum(nil))
	return out, nil
}
func TestNativeTreeSubtreeConditions5118(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var source []struct {
		Path, Family, SHA256 string
		Size                 int
	}
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_ROOT5118"), "studies/5096/out/source.json"))
	must(e)
	must(json.Unmarshal(b, &source))
	if len(source) != 850 {
		t.Fatal("actual sources", len(source))
	}
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	paths := map[string][]string{}
	for _, r := range source {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_GO_ROOT5118"), "src", r.Path))
		must(e)
		h := sha256.Sum256(b)
		if len(b) != r.Size || hex.EncodeToString(h[:]) != r.SHA256 {
			t.Fatal("source pin", r.Path)
		}
		must(w.MkdirAll(filepath.ToSlash(filepath.Dir(r.Path)), 0755))
		f, e := w.OpenFile(r.Path, os.O_CREATE|os.O_WRONLY, 0644)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("short write")
		}
		must(f.Close())
		paths[r.Family] = append(paths[r.Family], r.Path)
	}
	base, e := w.Commit()
	must(e)
	must(w.Close())
	versions := []*FileTreeRoot{base}
	edit := func(w *FileTree, path string) {
		f, e := w.OpenFile(path, os.O_RDWR, 0644)
		must(e)
		p := []byte("actual-change")
		_, e = f.WriteAt(p, 0)
		must(e)
		must(f.Close())
	}
	result, e := s.RecordsCreate("transaction result")
	must(e)
	ctx := context.Background()
	queries := []string{"", "cmd/compile/internal/ssa", "net", "crypto", "encoding", "encoding-old", "net/not-present.go", paths["crypto"][0], paths["net"][0], paths["net"][1], "encoding/external-link.go", "encoding-old/external-link.go"}
	requests := 0
	accepted := 0
	rejected := 0
	makeReq := func(since *FileTreeRoot, p string, dry bool) TransactionRequest {
		return TransactionRequest{Version: 4, DryRun: dry, If: []TransactionCondition{{Tree: root.Tree, Since: since.Gen, Commitment: hex.EncodeToString(since.commit[:]), TreePaths: []string{p}}}, Roots: []TransactionRoot{{Records: result.ID, Batch: []RecordOp{{Op: "put", Key: "result", Value: []byte(fmt.Sprintf("%d-%s-%d", since.Gen, p, requests))}}}}}
	}
	for phase := 1; phase <= 5; phase++ {
		w, e = s.FileTreeOpen(root.Tree, versions[len(versions)-1].Gen)
		must(e)
		switch phase {
		case 1:
			edit(w, paths["crypto"][0])
		case 2:
			must(w.SetXattr(paths["net"][0], "user.zs5096", []byte("source-derived attribute")))
		case 3:
			must(w.Link(paths["net"][1], "encoding/external-link.go"))
			edit(w, "encoding/external-link.go")
		case 4:
			must(w.Rename("encoding", "encoding-old"))
		case 5:
			must(w.Remove("encoding-old/external-link.go"))
		}
		h, e := w.Commit()
		must(e)
		must(w.Close())
		versions = append(versions, h)
		for _, j := range []int{0, len(versions) - 2} {
			a, e := s.FileTreeOpenReader(root.Tree, versions[j].Gen)
			must(e)
			b, e := s.FileTreeOpenReader(root.Tree, h.Gen)
			must(e)
			for _, p := range queries {
				x, e := fullSubtree5096(a, p)
				must(e)
				y, e := fullSubtree5096(b, p)
				must(e)
				want := x.present != y.present || x.root != y.root || x.sum != y.sum
				requests++
				before, e := s.RecordsRootAt(result.ID, 0)
				must(e)
				_, e = s.Transact(ctx, makeReq(versions[j], p, false))
				after, err := s.RecordsRootAt(result.ID, 0)
				must(err)
				if want {
					if !errors.Is(e, errTransactionCond) || after.commit != before.commit {
						t.Fatal("changed cut not refused", phase, p, e)
					}
					rejected++
				} else {
					must(e)
					if after.Gen != before.Gen+1 {
						t.Fatal("equal cut not admitted", phase, p, after.Gen, before.Gen)
					}
					accepted++
				}
			}
			must(a.Close())
			must(b.Close())
			if phase == 1 {
				break
			}
		}
	}
	// Hold the predicate's base during staging, then change the selected tree
	// before the final reserve. A disjoint commit remains eligible; a selected
	// edit is refused. Use the exact incumbent staging/decision interfaces.
	for _, affected := range []bool{false, true} {
		head, e := s.FileTreeRootAt(root.Tree, 0)
		must(e)
		q := makeReq(head, "crypto", false)
		done := s.beginOp()
		x, e := s.stageRoots(ctx, &q)
		must(e)
		w, e := s.FileTreeOpen(root.Tree, head.Gen)
		must(e)
		path := paths["net"][0]
		if affected {
			path = paths["crypto"][0]
		}
		f, e := w.OpenFile(path, os.O_RDWR, 0644)
		must(e)
		_, e = f.WriteAt([]byte(fmt.Sprint("staged-head-change-", affected)), 0)
		must(e)
		must(f.Close())
		_, e = w.Commit()
		must(e)
		must(w.Close())
		s.commitMu.Lock()
		e = x.reserve()
		s.commitMu.Unlock()
		x.end()
		done()
		if affected {
			if !errors.Is(e, errTransactionCond) {
				t.Fatal("late selected edit admitted", e)
			}
		} else {
			must(e)
		}
	}
	// A path below a regular file is absent in the namespace, not a
	// corrupt tree. Check disappearance, two absent cuts and reappearance.
	prior, e := s.FileTreeRootAt(root.Tree, 0)
	must(e)
	w, e = s.FileTreeOpen(root.Tree, prior.Gen)
	must(e)
	must(w.MkdirAll("transition/child", 0755))
	f, e := w.OpenFile("blocked", os.O_CREATE|os.O_WRONLY, 0644)
	must(e)
	must(f.Close())
	directory, e := w.Commit()
	must(e)
	must(w.Close())
	w, e = s.FileTreeOpen(root.Tree, directory.Gen)
	must(e)
	must(w.RemoveAll("transition"))
	f, e = w.OpenFile("transition", os.O_CREATE|os.O_WRONLY, 0644)
	must(e)
	must(f.Close())
	file, e := w.Commit()
	must(e)
	must(w.Close())
	_, e = s.Transact(ctx, makeReq(directory, "transition/child", false))
	if !errors.Is(e, errTransactionCond) {
		t.Fatal("disappearing child", e)
	}
	_, e = s.Transact(ctx, makeReq(directory, "blocked/child", false))
	must(e)
	w, e = s.FileTreeOpen(root.Tree, file.Gen)
	must(e)
	must(w.Remove("transition"))
	must(w.MkdirAll("transition/child", 0755))
	_, e = w.Commit()
	must(e)
	must(w.Close())
	_, e = s.Transact(ctx, makeReq(file, "transition/child", false))
	if !errors.Is(e, errTransactionCond) {
		t.Fatal("reappearing child", e)
	}
	_, e = s.Transact(ctx, makeReq(file, "blocked/child", false))
	must(e)
	head, e := s.FileTreeRootAt(root.Tree, 0)
	must(e)
	q := makeReq(head, "crypto", true)
	q.Version = 3
	if _, e = s.Transact(ctx, q); e == nil {
		t.Fatal("version 3 accepted new predicate")
	}
	q = makeReq(head, "../escape", true)
	if _, e = s.Transact(ctx, q); e == nil {
		t.Fatal("invalid path accepted")
	}
	q = makeReq(head, "crypto", true)
	q.If[0].Commitment = strings.Repeat("0", 64)
	if _, e = s.Transact(ctx, q); !errors.Is(e, errTransactionCond) {
		t.Fatal("wrong base commitment accepted", e)
	}
	q = makeReq(head, "crypto", true)
	q.If[0].Check = []RecordOp{{Op: "check", Key: "x", If: "present"}}
	if _, e = s.Transact(ctx, q); e == nil {
		t.Fatal("mixed checks accepted")
	}
	q = makeReq(head, "", true)
	q.If[0].TreePaths = []string{"crypto", "net"}
	must(func() error { _, e := s.Transact(ctx, q); return e }())
	creds := Credentials{AccessKeyID: "test-tree-condition-admin", SecretAccessKey: "test-owned-scratch-tree-key"}
	server := httptest.NewServer(NewServer(s, creds, defaultRegion))
	defer server.Close()
	cfg := syncClientConfig{Endpoint: server.URL, Creds: creds, Region: defaultRegion, HTTPClient: server.Client()}
	must(cfg.find())
	d, e := discoverZeroS3(cfg)
	must(e)
	if d.Transaction != 4 {
		t.Fatal("discovery", d.Transaction)
	}
	q = makeReq(head, "crypto", true)
	_, e = postTransaction(cfg, &q, "")
	must(e)
	if q.Version != 4 {
		t.Fatal("client version")
	}
	check, e := s.Verify(true)
	must(e)
	if !check.OK() {
		t.Fatal(check)
	}
	t.Logf("actual_files=%d requests=%d accepted=%d rejected=%d late_recheck=true signed_version4=true", len(source), requests, accepted, rejected)
}
