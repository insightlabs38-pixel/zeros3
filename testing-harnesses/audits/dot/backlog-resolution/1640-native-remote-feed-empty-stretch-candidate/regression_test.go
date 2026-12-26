package main

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestBacklogRemoteFeedEmpty1640(t *testing.T) {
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
	cred := Credentials{AccessKeyID: "LOCAL1640", SecretAccessKey: "OwnedRemoteFeedReference"}
	server := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer server.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	ok(s.CreateBucket("other"))
	data := src[:2<<20]
	_, e = s.PutObject("other", "offloaded", data, "", nil)
	ok(e)
	ok(s.Close())
	_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	ok(e)
	ok(RemoteInit(root, remoteConfig{Endpoint: server.URL, Bucket: "remote-packs", Prefix: "feed1640", Region: "us-east-1"}))
	s, e = OpenStore(root)
	ok(e)
	defer s.Close()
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
	b := src[1<<20 : 1<<20+128<<10]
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
	r, e := s.FileTreeOpenReader(tree.Tree, 0)
	ok(e)
	defer r.Close()
	// Actual native feed over immutable tree, remote planner genuinely active
	// because of the separate actual offloaded object.
	for _, stock := range []bool{true, false, false, true} {
		p, done := r.planned("")
		if p.plan == nil {
			t.Fatal("planner absent")
		}
		feed, stop := p.feedWalk("")
		calls := 0
		next := feed.next
		feed.next = func() ([]remoteWant, []int64, bool) { calls++; return next() }
		start := time.Now()
		if stock {
			feed.atStock1640(0)
		} else {
			feed.at(0)
		}
		elapsed := time.Since(start)
		if stock && calls < count || !stock && calls > remoteFeedEmptyBudget {
			t.Fatal("planning breadth", stock, calls)
		}
		stop()
		done()
		t.Logf("feed1640 actual tree inline=%d stock=%v first_planning_calls=%d elapsed_ns=%d", count, stock, calls, elapsed.Nanoseconds())
	}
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

func TestBacklogRemoteFeedEmptyProgress1640(t *testing.T) {
	// Dense nonempty wants retain incumbent window geometry; a run of empty
	// stretches must not make one call enumerate unboundedly.
	p := &remotePlanner{have: func(*[32]byte) bool { return true }}
	steps := 0
	f := &remoteFeed{p: p, next: func() ([]remoteWant, []int64, bool) {
		steps++
		if steps > 1024 {
			return nil, nil, false
		}
		return nil, nil, true
	}}
	for i := 0; i < 4; i++ {
		f.at(0)
		if steps != (i+1)*remoteFeedEmptyBudget {
			t.Fatal("bounded progress", steps)
		}
	}
	f.at(0)
	if !f.done || steps != 1025 {
		t.Fatal("completed empty progression", steps)
	}
	calls := 0
	g := &remoteFeed{p: p, next: func() ([]remoteWant, []int64, bool) {
		calls++
		if calls > 600 {
			return nil, nil, false
		}
		return []remoteWant{{len: 4096, hi: 4096}}, []int64{int64(calls * 4096)}, true
	}}
	g.at(0)
	if calls != 601 || !g.done {
		t.Fatal("dense nonempty behavior changed", calls)
	}
}
