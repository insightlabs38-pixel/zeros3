package main

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
)

func TestBacklogNativeWorkspaceBucketBoundary1821(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, object := range []bool{false, true} {
		t.Run(fmt.Sprint(object), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			source := newUUIDv7()
			work := newUUIDv7()
			bucket := workBucket + work
			var member CaptureMember
			if object {
				ok(s.CreateBucket("source"))
				_, e = s.PutObject("source", "body", []byte("workspace-body"), "", nil)
				ok(e)
				member = CaptureMember{Name: "objects", Kind: "snapshot", Bucket: "source"}
			} else {
				r, e := s.FileTreeCreate()
				ok(e)
				member = CaptureMember{Name: "tree", Kind: "tree", ID: r.Tree}
			}
			cap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: source, New: true, Name: "base", Operation: newUUIDv7(), Members: []CaptureMember{member}}, func() {})
			ok(e)
			// A normal, preexisting bucket in this disposable native store. The key
			// belongs to no workspace member. This fixture models accidental name overlap.
			ok(s.CreateBucket(bucket))
			body := []byte("independent-local-object")
			_, e = s.PutObject(bucket, "unrelated/body", body, "", nil)
			ok(e)
			req := CaptureRequest{Version: captureVersion, Series: work, New: true, Name: "work", Operation: newUUIDv7(), Fork: &CaptureForkRequest{Of: fmt.Sprintf("%s@%d", source, cap.Generation)}}
			r, e := s.captureFork(t.Context(), &req)
			ok(e)
			if r.Fork == nil {
				t.Fatal("no native workspace")
			}
			_, got, e := s.GetObject(bucket, "unrelated/body")
			ok(e)
			if !bytes.Equal(got, body) {
				t.Fatal("preexisting object changed at fork")
			}
			if object {
				t.Logf("stock object workspace reused nonempty preexisting bucket outside its member prefix")
			} else {
				x, e := s.WorkspaceDelete(work)
				ok(e)
				t.Logf("stock tree-only workspace deletion bucket=%v", x.Bucket)
				if !x.Bucket || !errors.Is(s.HeadBucket(bucket), errNoSuchBucket) {
					t.Fatal("did not confirm accidental bucket deletion", x)
				}
			}
			v, e := s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
