package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMA648NativeStartupStatParity(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "cache")
	mustOK(t, os.Mkdir(dir, 0700))
	target := filepath.Join(root, "relative-target")
	mustOK(t, os.WriteFile(target, []byte("owned cache stat accounting"), 0600))
	mustOK(t, os.WriteFile(filepath.Join(dir, "empty.rpc"), nil, 0600))
	mustOK(t, os.WriteFile(filepath.Join(dir, "small.rpc"), []byte{1}, 0600))
	mustOK(t, os.WriteFile(filepath.Join(dir, "cleanup"), []byte{1}, 0600))
	mustOK(t, os.Symlink("../relative-target", filepath.Join(dir, "linked.rpc")))
	mustOK(t, os.Symlink("../missing", filepath.Join(dir, "dangling.rpc")))
	f, err := os.Create(filepath.Join(dir, "sparse.rpc"))
	mustOK(t, err)
	_, err = f.WriteAt([]byte{1}, 10<<20)
	mustOK(t, err)
	mustOK(t, f.Close())
	var want int64
	for _, name := range []string{"empty.rpc", "small.rpc", "linked.rpc", "dangling.rpc", "sparse.rpc", "missing.rpc"} {
		p := filepath.Join(dir, name)
		got, ref := remoteCacheStartupBlocks(p), allocatedBytes(p)
		if got != ref {
			t.Fatalf("%s stat charge=%d want %d", name, got, ref)
		}
		want += ref
	}
	var stats remoteStats
	x := openRemoteDiskCache(dir, 1<<20, &stats)
	if x == nil {
		t.Fatal("owned cache did not open")
	}
	defer x.close()
	if x.bytes() != want || len(x.files) != 0 || x.open != 0 {
		t.Fatalf("usage=%d want=%d, file count=%d/open=%d", x.bytes(), want, len(x.files), x.open)
	}
	if _, err := os.Stat(filepath.Join(dir, "cleanup")); !os.IsNotExist(err) {
		t.Fatal("debris retained")
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatal("owned symlink target changed")
	}
}
