package main

import (
	"os"
	"syscall"
	"testing"
)

func journal449Dir(t *testing.T) string {
	t.Helper()
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	if root == "" {
		t.Fatal("exact owned scratch root missing")
	}
	var fs syscall.Statfs_t
	if e := syscall.Statfs(root, &fs); e != nil {
		t.Fatal(e)
	}
	if fs.Type != 0xef53 {
		t.Fatalf("expected ext filesystem lab, got %#x", fs.Type)
	}
	if uint64(fs.Bavail)*uint64(fs.Bsize) < 32<<20 {
		t.Fatal("insufficient scratch margin")
	}
	dir, e := os.MkdirTemp(root, "journal449-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e = os.RemoveAll(dir); e != nil {
			t.Error(e)
		}
	})
	return dir
}
