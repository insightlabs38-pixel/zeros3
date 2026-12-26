package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func tree1613OK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestBacklogOfflineTreeRace1613(t *testing.T) {
	if os.Getenv("ZEROS3_TREE1613_CHILD") == "1" {
		s, err := OpenStore(t.TempDir())
		tree1613OK(t, err)
		defer s.Close()
		root, err := s.FileTreeCreate()
		tree1613OK(t, err)
		w, err := s.FileTreeOpen(root.Tree, root.Gen)
		tree1613OK(t, err)
		f, err := w.OpenFile("target", os.O_CREATE|os.O_RDWR, 0600)
		tree1613OK(t, err)
		oldBody := []byte("older stable target")
		_, err = f.WriteAt(oldBody, 0)
		tree1613OK(t, err)
		tree1613OK(t, f.Close())
		root, err = w.Commit()
		tree1613OK(t, err)
		tree1613OK(t, w.Close())
		for _, mode := range []string{"fifo", "regular", "symlink"} {
			w, err = s.FileTreeOpen(root.Tree, root.Gen)
			tree1613OK(t, err)
			f, err = w.OpenFile("target", os.O_RDWR, 0)
			tree1613OK(t, err)
			d := t.TempDir()
			p := filepath.Join(d, "host")
			tree1613OK(t, os.WriteFile(p, []byte("same length original"), 0600))
			fi, err := os.Lstat(p)
			tree1613OK(t, err)
			// Keep the old inode alive under another name: replacement
			// cannot be mistaken for inode reuse by the filesystem.
			tree1613OK(t, os.Rename(p, filepath.Join(d, "past")))
			switch mode {
			case "fifo":
				tree1613OK(t, syscall.Mkfifo(p, 0600))
			case "regular":
				tree1613OK(t, os.WriteFile(p, []byte("same length replaced"), 0644))
				tree1613OK(t, os.Chtimes(p, fi.ModTime(), fi.ModTime()))
			case "symlink":
				tree1613OK(t, os.Symlink(filepath.Join(d, "past"), p))
			}
			y := &ftSync{t: w, buf: make([]byte, 1<<20)}
			_, err = y.copy(p, "target", f, int64(len(oldBody)), fi)
			if !errors.Is(err, errTreeHostChanged) || y.res.BytesRead != 0 {
				t.Fatalf("%s must fail before reading: %v read=%d", mode, err, y.res.BytesRead)
			}
			got := make([]byte, len(oldBody))
			n, err := f.ReadAt(got, 0)
			if err != nil || n != len(got) || !bytes.Equal(got, oldBody) {
				t.Fatal("working file modified", mode, n, err)
			}
			tree1613OK(t, f.Close())
			tree1613OK(t, w.Close())
			t.Logf("tree1613 %s replacement refused before mutation", mode)
		}
		r, err := s.FileTreeRootAt(root.Tree, 0)
		tree1613OK(t, err)
		if r.Gen != root.Gen {
			t.Fatal("failed working state became durable")
		}
		rep, err := s.Verify(true)
		tree1613OK(t, err)
		if !rep.OK() {
			t.Fatal(rep.Issues)
		}
		return
	}
	// An accidental O_RDONLY blocking open on the FIFO would be detected
	// by the bounded owned child, not hang the test process indefinitely.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestBacklogOfflineTreeRace1613$", "-test.v")
	cmd.Env = append(os.Environ(), "ZEROS3_TREE1613_CHILD=1")
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("bounded native fixture failed: %v %s", err, b)
	}
	t.Log(string(b))
}

func TestBacklogOfflineTreeStable1613(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	tree1613OK(t, err)
	defer s.Close()
	w, err := s.fileTreeNew()
	tree1613OK(t, err)
	defer w.Close()
	dir := t.TempDir()
	src, err := os.ReadFile("/tmp/zs-base199/zeros3.go")
	tree1613OK(t, err)
	tree1613OK(t, os.WriteFile(filepath.Join(dir, "large"), src[:128<<10], 0600))
	tree1613OK(t, os.Link(filepath.Join(dir, "large"), filepath.Join(dir, "alias")))
	tree1613OK(t, os.WriteFile(filepath.Join(dir, "small"), src[128<<10:129<<10], 0644))
	r, err := w.SyncDir(dir, "", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	tree1613OK(t, err)
	if len(r.Changing) != 0 {
		t.Fatal(r.Changing)
	}
	root, err := w.Commit()
	tree1613OK(t, err)
	rd, err := s.FileTreeOpenReader(root.Tree, root.Gen)
	tree1613OK(t, err)
	defer rd.Close()
	tree1613OK(t, rd.Check())
	rep, err := s.Verify(true)
	tree1613OK(t, err)
	if !rep.OK() {
		t.Fatal(rep.Issues)
	}
	t.Log("tree1613 stable actual source files, hardlink, deep verification passed")
}
