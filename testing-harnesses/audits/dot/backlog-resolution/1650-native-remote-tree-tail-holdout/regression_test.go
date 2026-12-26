package main

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"testing"
)

func TestBacklogRemoteFeedRemoteTail1650(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	remote, e := OpenStore(t.TempDir())
	ok(e)
	defer remote.Close()
	ok(remote.CreateBucket("remote-packs"))
	cred := Credentials{AccessKeyID: "LOCAL1650", SecretAccessKey: "OwnedRemoteFeedReference"}
	server := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer server.Close()
	oldDisk := remoteDiskCacheBytes
	remoteDiskCacheBytes = 0
	defer func() { remoteDiskCacheBytes = oldDisk }()
	t.Setenv("ZEROS3_REMOTE_DISK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	ok(s.CreateBucket("other"))
	data := src[:2<<20]
	_, e = s.PutObject("other", "offloaded", data, "", nil)
	ok(e)
	s.sealSegments() // source has an actual sealed pack before tier move
	ok(s.Close())
	_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	ok(e)
	ok(RemoteInit(root, remoteConfig{Endpoint: server.URL, Bucket: "remote-packs", Prefix: "feed1650", Region: "us-east-1"}))
	s, e = OpenStore(root)
	ok(e)
	defer func() { s.Close() }()
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	rep, e := s.remoteOffload(opt)
	ok(e)
	if rep.Packs == 0 || !s.hasRemoteBodies() {
		t.Fatal("actual remote fixture", rep)
	}
	tree, e := s.FileTreeCreate()
	ok(e)
	w, e := s.FileTreeOpen(tree.Tree, 0)
	ok(e)
	const count = 4096
	expect := map[string][]byte{}
	for i := 0; i < count; i++ {
		name := fmt.Sprintf("f%05d", i)
		b := src[i*11 : i*11+64]
		f, e := w.OpenFile(name, os.O_CREATE|os.O_RDWR, 0600)
		ok(e)
		n, e := f.WriteAt(b, 0)
		ok(e)
		if n != len(b) {
			t.Fatal("short")
		}
		ok(f.Close())
		expect[name] = b
	}
	// Noninline local payload after a long run of inline native files.
	name := "z-large"
	f, e := w.OpenFile(name, os.O_CREATE|os.O_RDWR, 0600)
	ok(e)
	b := src[3<<20 : 5<<20]
	n, e := f.WriteAt(b, 0)
	ok(e)
	if n != len(b) {
		t.Fatal("short")
	}
	ok(f.Close())
	expect[name] = b
	_, e = w.Commit()
	ok(e)
	ok(w.Close())
	// Move actual tree data packs to the cold tier, not just the independent
	// object that turns the planner on. Close and reopen to price cold reads.
	s.sealSegments()
	ok(s.Close())
	_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	ok(e)
	s, e = OpenStore(root)
	ok(e)
	newRep, e := s.remoteOffload(opt)
	ok(e)
	if newRep.Packs == 0 {
		t.Fatal("no actual new remote packs")
	}
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	r, e := s.FileTreeOpenReader(tree.Tree, 0)
	ok(e)
	defer r.Close()
	tail, e := r.Stat(name)
	ok(e)
	ext, e := r.st.view.extents(tail.Ino, 0, tail.Size)
	ok(e)
	st := s.packSnap()
	remoteRecords := 0
	for _, x := range ext {
		if x.flags == ftInline || x.flags == ftWoven {
			continue
		}
		loc, ok := packPrimary(s, st, nil, x.sum, x.clen)
		if ok && int(loc.pack) < len(st.packs) && remoteBodyAt(st.packs[loc.pack].path) != nil {
			remoteRecords++
		}
	}
	if remoteRecords == 0 {
		t.Fatal("tail lacks actual remote body")
	}
	t.Logf("feed1650 actual tail remote records=%d new packs=%d", remoteRecords, newRep.Packs)
	// Actual native feed over immutable tree, remote planner genuinely active
	// because of the separate actual offloaded object.
	rs, e := remoteStoreFor(root)
	ok(e)
	before := rs.snapshot()
	var tarBytes bytes.Buffer
	_, e = r.Tar("", &tarBytes)
	ok(e)
	tr := tar.NewReader(&tarBytes)
	seen := map[string]bool{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		ok(e)
		if h.Typeflag == tar.TypeDir {
			continue
		}
		got, e := io.ReadAll(tr)
		ok(e)
		want, found := expect[h.Name]
		if !found || seen[h.Name] || !bytes.Equal(got, want) {
			t.Fatal("exact tar", h.Name)
		}
		seen[h.Name] = true
	}
	delta := remoteStatsDelta(rs.snapshot(), before)
	t.Logf("feed1650 cold actual remote tail GETs=%d bytes=%d", delta.Gets, delta.GetBytes)
	if delta.Gets == 0 || delta.GetBytes == 0 {
		t.Fatal("expected actual cold remote reads")
	}
	if len(seen) != len(expect) {
		t.Fatal("tar completeness", len(seen))
	}
	_, body, e := s.GetObject("other", "offloaded")
	ok(e)
	if !bytes.Equal(body, data) {
		t.Fatal("offloaded object exact")
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
