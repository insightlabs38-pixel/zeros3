package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type revertParticipant1737 struct {
	Dir     string
	Request CaptureRequest
}
type revertIntent1737 struct{ Participants []revertParticipant1737 }

func TestBacklogNativeTwoStoreRevertReference1737(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if path := os.Getenv("ZS_REVERT_INTENT_1737"); path != "" {
		b, e := os.ReadFile(path)
		ok(e)
		var intent revertIntent1737
		ok(json.Unmarshal(b, &intent))
		p := intent.Participants[0]
		s, e := OpenStore(p.Dir)
		ok(e)
		r, e := s.CaptureRevert(t.Context(), p.Request, 100)
		ok(e)
		if r.Capture == nil {
			t.Fatal("native participant")
		}
		os.Exit(73)
	}
	for _, mode := range []string{"recover", "drift"} {
		t.Run(mode, func(t *testing.T) {
			ok := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			dir := t.TempDir()
			var intent revertIntent1737
			for _, name := range []string{"a", "b"} {
				root := filepath.Join(dir, name)
				s, e := OpenStore(root)
				ok(e)
				ok(s.CreateBucket("fixture"))
				_, e = s.PutObject("fixture", "file", []byte("old-state"), "", nil)
				ok(e)
				series := newUUIDv7()
				req := CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "app", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}}}
				old, e := s.CaptureTake(req, func() {})
				ok(e)
				_, e = s.PutObject("fixture", "file", []byte("new-state"), "", nil)
				ok(e)
				req.New = false
				req.Operation = newUUIDv7()
				req.Members = nil
				newer, e := s.CaptureTake(req, func() {})
				ok(e)
				restore := CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: old.Generation, Commitment: old.Commitment, Expect: newer.Generation}}
				intent.Participants = append(intent.Participants, revertParticipant1737{root, restore})
				ok(s.Close())
			}
			path := filepath.Join(dir, "decision.json")
			b, e := json.Marshal(intent)
			ok(e)
			ok(writeFileDurable(dir, path, b))
			ok(syncDir(dir))
			cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeTwoStoreRevertReference1737$")
			cmd.Env = append(os.Environ(), "ZS_REVERT_INTENT_1737="+path)
			out, e := cmd.CombinedOutput()
			var x *exec.ExitError
			if !errors.As(e, &x) || x.ExitCode() != 73 {
				t.Fatalf("child cut %s %v", out, e)
			}
			a, e := OpenStore(intent.Participants[0].Dir)
			ok(e)
			defer a.Close()
			bstore, e := OpenStore(intent.Participants[1].Dir)
			ok(e)
			defer bstore.Close()
			check := func(s *Store, want string) {
				t.Helper()
				_, b, e := s.GetObject("fixture", "file")
				ok(e)
				if string(b) != want {
					t.Fatal("member visible", string(b), want)
				}
			}
			check(a, "old-state")
			check(bstore, "new-state")
			// Durable requested decision cannot hide this already visible split.
			p := intent.Participants[0]
			head, e := a.CaptureAt(p.Request.Series, 0, true)
			ok(e)
			retried, e := a.CaptureRevert(t.Context(), p.Request, 100)
			ok(e)
			if retried.Capture == nil || !retried.Capture.Present || retried.Capture.Generation != head.Generation || retried.Capture.Commitment != head.Commitment {
				t.Fatal("idempotence")
			}
			q := intent.Participants[1]
			if mode == "drift" {
				_, e = bstore.PutObject("fixture", "file", []byte("independent-live-change"), "", nil)
				ok(e)
			}
			r, e := bstore.CaptureRevert(t.Context(), q.Request, 100)
			if mode == "recover" {
				ok(e)
				if r.Capture == nil {
					t.Fatal("second committed")
				}
				check(bstore, "old-state")
				r2, e := bstore.CaptureRevert(t.Context(), q.Request, 100)
				ok(e)
				if r2.Capture == nil || !r2.Capture.Present || r2.Capture.Commitment != r.Capture.Commitment {
					t.Fatal("second idempotence")
				}
			} else {
				if e == nil {
					t.Fatal("stale expected guard accepted")
				}
				check(bstore, "independent-live-change")
				current, e := bstore.CaptureAt(q.Request.Series, 0, false)
				ok(e)
				if current.Generation != q.Request.Revert.Expect {
					t.Fatal("unexpected capture advance")
				}
			}
			check(a, "old-state")
			for _, s := range []*Store{a, bstore} {
				v, e := s.Verify(true)
				ok(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
			}
			t.Logf("revert1737 mode=%s actual split after first participant, exact idempotent first retry, second conditional outcome and both native deep", mode)
		})
	}
}
