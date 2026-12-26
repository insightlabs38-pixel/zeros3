package main

import (
	"bytes"
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func tree1612OK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestBacklogTreeIdentity1612(t *testing.T) {
	// Real source bodies, both inline and chunked, deterministic atomic
	// replacement with the same size and mtime, a different inode and mode.
	src, err := os.ReadFile("/tmp/zs-base199/zeros3.go")
	tree1612OK(t, err)
	for _, n := range []int{1024, 128 << 10} {
		dir := t.TempDir()
		p, q := filepath.Join(dir, "file"), filepath.Join(dir, "new")
		a, b := src[:n], src[n:2*n]
		stamp := time.Unix(1700000000, 123000000)
		tree1612OK(t, os.WriteFile(p, a, 0600))
		tree1612OK(t, os.Chtimes(p, stamp, stamp))
		old, err := os.Lstat(p)
		tree1612OK(t, err)
		tree1612OK(t, os.WriteFile(q, b, 0644))
		tree1612OK(t, os.Chtimes(q, stamp, stamp))
		tree1612OK(t, os.Rename(q, p))
		now, err := os.Lstat(p)
		tree1612OK(t, err)
		if os.SameFile(old, now) || old.Size() != now.Size() || !old.ModTime().Equal(now.ModTime()) || old.Mode() == now.Mode() {
			t.Fatal("invalid inode-race fixture")
		}
		d := &treeSend{ctx: context.Background(), memo: map[string]*treeWork{}, known: map[[32]byte]bool{}, places: map[[32]byte]treePlace{}}
		w := &treeWork{host: p, fi: old, op: ftAttrOp("file", ftHostAttr(old))}
		w.op.Op = "put"
		err = d.content(w)
		if os.Getenv("ZEROS3_1612_STOCK") == "1" {
			if err != nil || w.changing || w.read != int64(n) {
				t.Fatalf("stock witness not reproduced: err=%v changing=%v read=%d", err, w.changing, w.read)
			}
			if n == 1024 && !bytes.Equal(w.op.Data, b) {
				t.Fatal("stock did not read replacement")
			}
			t.Logf("tree1612 stock n=%d not flagged, original mode %o replacement mode %o, read=%d", n, old.Mode().Perm(), now.Mode().Perm(), w.read)
		} else {
			if !errors.Is(err, errTreeHostChanged) || w.read != 0 || len(d.memo) != 0 || d.batchN != 0 {
				t.Fatalf("replacement was not refused before read: err=%v read=%d", err, w.read)
			}
			t.Logf("tree1612 n=%d replacement refused before read", n)
		}
		// Retry with the new directory identity (the existing native retry
		// semantics). A genuine hard link opens the same inode.
		h := filepath.Join(dir, "alias")
		tree1612OK(t, os.Link(p, h))
		w = &treeWork{host: h, fi: now, op: ftAttrOp("alias", ftHostAttr(now))}
		w.op.Op = "put"
		tree1612OK(t, d.content(w))
		if w.changing || w.read != int64(n) {
			t.Fatal("stable retry or hardlink rejected", w.read)
		}
		if n == 1024 && !bytes.Equal(w.op.Data, b) {
			t.Fatal("wrong retried body")
		}
	}
}

func TestBacklogTreeIdentityOnline1612(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	tree1612OK(t, err)
	defer s.Close()
	cred := Credentials{AccessKeyID: "LOCAL1612", SecretAccessKey: "OwnedTreeIdentityFixture"}
	server := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer server.Close()
	cfg := syncClientConfig{Endpoint: server.URL, Bucket: "b", Key: "k", Creds: cred, Region: "us-east-1"}
	root, err := s.FileTreeCreate()
	tree1612OK(t, err)
	dir := t.TempDir()
	src, err := os.ReadFile("/tmp/zs-base199/zeros3.go")
	tree1612OK(t, err)
	a := src[:2048]
	b := src[4096 : 4096+128<<10]
	tree1612OK(t, os.WriteFile(filepath.Join(dir, "one"), a, 0600))
	tree1612OK(t, os.WriteFile(filepath.Join(dir, "two"), b, 0644))
	tree1612OK(t, os.Link(filepath.Join(dir, "two"), filepath.Join(dir, "alias")))
	r, err := syncTreeTo(treeSyncConfig{Peer: cfg, Tree: root.Tree, Dir: dir, Workers: 2, Opt: FileTreeSyncOptions{NoXattrs: true, Checksum: true}})
	tree1612OK(t, err)
	if r.Status != "committed" || len(r.Sync.Changing) != 0 {
		t.Fatal(r.Status, r.Sync.Changing)
	}
	rd, err := s.FileTreeOpenReader(root.Tree, 0)
	tree1612OK(t, err)
	defer rd.Close()
	tree1612OK(t, rd.Check())
	rep, err := s.Verify(true)
	tree1612OK(t, err)
	if !rep.OK() {
		t.Fatal(rep.Issues)
	}
	t.Logf("tree1612 actual signed online stable tree and hardlink native deep passed")
}
