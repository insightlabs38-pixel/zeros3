package main

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"
)

func TestBacklogNativeCaptureAliasPlacement1796(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ok(e)
	defer func() { s.Close() }()
	ok(s.CreateBucket("fixture"))
	_, e = s.PutObject("fixture", "key", []byte("pinned exact bytes"), "", nil)
	ok(e)
	series := newUUIDv7()
	original, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "original", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}}}, func() {})
	ok(e)
	root, e := s.FileTreeRootAt(series, original.Generation)
	ok(e)
	time.Sleep(4 * time.Millisecond)
	alias := func() *CaptureResult {
		r, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "pin", Operation: newUUIDv7(), Of: fmt.Sprintf("%s@%d", series, original.Generation)}, nil)
		ok(e)
		return r
	}
	a := alias()
	ar, e := s.FileTreeRootAt(a.Series, a.Generation)
	ok(e)
	time.Sleep(4 * time.Millisecond)
	b := alias()
	br, e := s.FileTreeRootAt(b.Series, b.Generation)
	ok(e)
	if a.Series == b.Series || a.Commitment == b.Commitment || a.Created != original.Created || b.Created != original.Created || !ar.Created.After(root.Created) || !br.Created.After(ar.Created) {
		t.Fatal("alias timestamp semantics", original.Created, a.Created, b.Created, root.Created, ar.Created, br.Created)
	}
	if a.Members[0].ID != original.Members[0].ID || b.Members[0].ID != original.Members[0].ID {
		t.Fatal("alias copied data")
	}
	ok(s.Close())
	s, e = OpenStore(dir)
	ok(e)
	verifyRoot := func(s *Store, c *CaptureResult, r *FileTreeRoot) {
		x, e := s.CaptureAt(c.Series, c.Generation, true)
		ok(e)
		rr, e := s.FileTreeRootAt(c.Series, c.Generation)
		ok(e)
		if x.Commitment != c.Commitment || x.Created != original.Created || len(x.Missing) != 0 || rr.Created != r.Created || rr.commit != r.commit || x.Of != c.Of {
			t.Fatal(x, rr)
		}
	}
	verifyRoot(s, a, ar)
	verifyRoot(s, b, br)
	dst, e := OpenStore(t.TempDir())
	ok(e)
	defer dst.Close()
	cred := Credentials{AccessKeyID: "LOCAL1796", SecretAccessKey: "NativeAliasTransferOnly"}
	x := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer x.Close()
	y := httptest.NewServer(NewServer(dst, cred, "us-east-1"))
	defer y.Close()
	cfg := rootTransferConfig{Source: syncClientConfig{Endpoint: x.URL, Creds: cred, Region: "us-east-1"}, Dest: syncClientConfig{Endpoint: y.URL, Creds: cred, Region: "us-east-1"}, ID: a.Series, Generation: a.Generation, Workers: 2}
	_, e = sendCapture(cfg)
	ok(e)
	verifyRoot(dst, a, ar)
	if _, e = dst.CaptureAt(series, 0, false); !errors.Is(e, errNoSuchFileTree) {
		t.Fatal("source original should be absent", e)
	}
	sf, e := dst.SnapshotOpenFile(a.Members[0].ID, "key")
	ok(e)
	buf := make([]byte, sf.Size)
	_, e = sf.ReadAt(buf, 0)
	ok(e)
	if string(buf) != "pinned exact bytes" {
		t.Fatal(buf)
	}
	v, e := dst.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("aliasPlacement1796 source capture=%s source record=%s alias A=%s B=%s exact alias timestamp survives transfer without source record", original.Created, root.Created, ar.Created, br.Created)
}
