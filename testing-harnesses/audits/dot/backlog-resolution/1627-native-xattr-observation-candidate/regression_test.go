package main

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBacklogXattrObservation1627(t *testing.T) {
	// Each platform capability simulation starts a separate test process;
	// never mutate the global host capability while a server is active.
	mode := os.Getenv("ZEROS3_1627_CHILD")
	if mode == "" {
		for _, m := range []string{"known", "unavailable"} {
			cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogXattrObservation1627$", "-test.v")
			cmd.Env = append(os.Environ(), "ZEROS3_1627_CHILD="+m)
			b, e := cmd.CombinedOutput()
			t.Logf("%s: %s", m, b)
			if e != nil {
				t.Fatal(e)
			}
		}
		return
	}
	if mode == "unavailable" {
		hostCalls.listxattr = 0
	}
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	src, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	b := src[:8192]
	host := t.TempDir()
	p := filepath.Join(host, "data")
	ok(os.WriteFile(p, b, 0600))
	if mode == "known" {
		ok(setHostXattr(p, false, "user.keep", []byte("updated"), false))
	}
	cred := Credentials{AccessKeyID: "LOCAL1627", SecretAccessKey: "OwnedAttributeFixture"}
	server := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer server.Close()
	for _, kind := range []string{"offline", "signed"} {
		root, e := s.FileTreeCreate()
		ok(e)
		w, e := s.FileTreeOpen(root.Tree, root.Gen)
		ok(e)
		f, e := w.OpenFile("data", os.O_CREATE|os.O_RDWR, 0600)
		ok(e)
		n, e := f.WriteAt(b, 0)
		ok(e)
		if n != len(b) {
			t.Fatal("short")
		}
		ok(f.Close())
		ok(w.SetXattr("data", "user.keep", []byte("old")))
		ok(w.SetXattr("data", "user.other", []byte{0, 1, 2}))
		_, e = w.Commit()
		ok(e)
		ok(w.Close())
		var sync FileTreeSyncResult
		if kind == "offline" {
			w, e = s.FileTreeOpen(root.Tree, 0)
			ok(e)
			sync, e = w.SyncDir(host, "", FileTreeSyncOptions{Checksum: true})
			ok(e)
			_, e = w.Commit()
			ok(e)
			ok(w.Close())
		} else {
			r, e := syncTreeTo(treeSyncConfig{Peer: syncClientConfig{Endpoint: server.URL, Bucket: "b", Key: "k", Creds: cred, Region: "us-east-1"}, Tree: root.Tree, Dir: host, Workers: 2, Opt: FileTreeSyncOptions{Checksum: true}})
			ok(e)
			if r.Status != "committed" && r.Status != "unchanged" {
				t.Fatal(r.Status)
			}
			sync = r.Sync
		}
		r, e := s.FileTreeOpenReader(root.Tree, 0)
		ok(e)
		a, e := r.Xattrs("data")
		ok(e)
		f0, e := r.Open("data")
		ok(e)
		got := make([]byte, len(b))
		n, e = f0.ReadAt(got, 0)
		ok(e)
		if n != len(b) || !bytes.Equal(got, b) {
			t.Fatal("body")
		}
		want := map[string][]byte{"user.keep": []byte("old"), "user.other": []byte{0, 1, 2}}
		if mode == "known" {
			want = map[string][]byte{"user.keep": []byte("updated")}
			if sync.Xattrs != 2 || sync.XattrsUnknown != 0 {
				t.Fatal("known report", sync)
			}
		}
		if mode == "unavailable" && (sync.Xattrs != 0 || sync.XattrsUnknown < 1) {
			t.Fatal("unknown report", sync)
		}
		if len(a) != len(want) {
			t.Fatal("attr inventory", a)
		}
		for _, x := range a {
			if !bytes.Equal(x.Value, want[x.Name]) {
				t.Fatal(x)
			}
		}
		ok(r.Close())
		t.Logf("xattr1627 %s mode=%s mutations=%d unknown=%d attrs=%d", kind, mode, sync.Xattrs, sync.XattrsUnknown, len(a))
	}
	rep, e := s.Verify(true)
	ok(e)
	if !rep.OK() {
		t.Fatal(fmt.Sprint(rep.Issues))
	}
}
