package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"testing"
)

func TestBacklogNativeWorkspaceBucketBoundary1822(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if os.Getenv("ZS_WORKSPACE_BUCKET_CHILD_1822") == "1" {
		s, e := OpenStore(os.Getenv("STORE1822"))
		ok(e)
		testHook = func(pt string) {
			if pt == hookWorkspaceForked {
				os.Exit(73)
			}
		}
		_, e = s.captureFork(t.Context(), &CaptureRequest{Version: captureVersion, Series: os.Getenv("WORK1822"), New: true, Name: "workspace", Operation: os.Getenv("OP1822"), Fork: &CaptureForkRequest{Of: os.Getenv("BASE1822")}})
		ok(e)
		os.Exit(88)
	}
	for _, mode := range []string{"tree-foreign", "nonempty", "upload", "versioned", "new", "empty-retry", "cut"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			ok(e)
			defer func() { s.Close(); testHook = nil }()
			source, work, op := newUUIDv7(), newUUIDv7(), newUUIDv7()
			bucket := workBucket + work
			var member CaptureMember
			if mode == "tree-foreign" {
				r, e := s.FileTreeCreate()
				ok(e)
				member = CaptureMember{Name: "tree", Kind: "tree", ID: r.Tree}
			} else {
				ok(s.CreateBucket("source"))
				_, e = s.PutObject("source", "body", []byte("workspace-body"), "", nil)
				ok(e)
				member = CaptureMember{Name: "objects", Kind: "snapshot", Bucket: "source"}
			}
			cap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: source, New: true, Name: "base", Operation: newUUIDv7(), Members: []CaptureMember{member}}, func() {})
			ok(e)
			base := fmt.Sprintf("%s@%d", source, cap.Generation)
			if mode != "new" && mode != "cut" {
				ok(s.CreateBucket(bucket))
			}
			body := []byte("independent-local-object")
			var upload string
			switch mode {
			case "tree-foreign", "nonempty":
				_, e = s.PutObject(bucket, "unrelated/body", body, "", nil)
				ok(e)
			case "upload":
				upload, e = s.CreateMultipartUpload(bucket, "unrelated/body", "", nil)
				ok(e)
			case "versioned":
				ok(s.KeepVersions(bucket))
			case "cut":
				ok(s.Close())
				ex, e := os.Executable()
				ok(e)
				cmd := exec.Command(ex, "-test.run", "^TestBacklogNativeWorkspaceBucketBoundary1822$")
				cmd.Env = append(os.Environ(), "ZS_WORKSPACE_BUCKET_CHILD_1822=1", "STORE1822="+dir, "WORK1822="+work, "OP1822="+op, "BASE1822="+base)
				data, e := cmd.CombinedOutput()
				var ee *exec.ExitError
				if !errors.As(e, &ee) || ee.ExitCode() != 73 {
					t.Fatal("cut", e, string(data))
				}
				s, e = OpenStore(dir)
				ok(e)
				ok(s.HeadBucket(bucket))
			}
			req := CaptureRequest{Version: captureVersion, Series: work, New: true, Name: "workspace", Operation: op, Fork: &CaptureForkRequest{Of: base}}
			r, e := s.captureFork(t.Context(), &req)
			switch mode {
			case "nonempty", "upload", "versioned":
				if e == nil {
					t.Fatal("foreign bucket accepted", r)
				}
				ok(s.HeadBucket(bucket))
				if _, e = s.CaptureAt(work, 0, false); !errors.Is(e, errNoSuchFileTree) {
					t.Fatal("partial workspace", e)
				}
				if mode == "nonempty" {
					_, got, e := s.GetObject(bucket, "unrelated/body")
					ok(e)
					if !bytes.Equal(got, body) {
						t.Fatal("foreign body lost")
					}
				}
				if mode == "upload" {
					p, e := s.ListMultipartUploads(bucket, "", "", "", "", 100)
					ok(e)
					if len(p.uploads) != 1 || p.uploads[0].uploadID != upload {
						t.Fatal("unrelated upload lost")
					}
				}
				t.Logf("refused unrelated existing bucket mode=%s", mode)
			default:
				ok(e)
				if r.Fork == nil {
					t.Fatal("no workspace")
				}
				x, e := s.WorkspaceDelete(work)
				ok(e)
				if mode == "tree-foreign" {
					if x.Bucket {
						t.Fatal("unrelated bucket deleted")
					}
					_, got, e := s.GetObject(bucket, "unrelated/body")
					ok(e)
					if !bytes.Equal(got, body) {
						t.Fatal("foreign body lost")
					}
				} else {
					if !x.Bucket || !errors.Is(s.HeadBucket(bucket), errNoSuchBucket) {
						t.Fatal("normal workspace bucket remains", x)
					}
					_, got, e := s.GetObject("source", "body")
					ok(e)
					if string(got) != "workspace-body" {
						t.Fatal("source changed")
					}
				}
				t.Logf("native workspace mode=%s exact cleanup", mode)
			}
			v, e := s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
