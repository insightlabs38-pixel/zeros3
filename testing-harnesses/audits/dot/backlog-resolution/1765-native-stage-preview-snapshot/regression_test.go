package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestBacklogNativeStagePreviewSnapshot1765(t *testing.T) {
	if os.Getenv("ZS_STAGE_PREVIEW_CLI_1765") == "1" {
		runStage([]string{"preview", "-endpoint", os.Getenv("ZS_STAGE_PREVIEW_ENDPOINT_1765"), "-access-key", "LOCAL1765", "-secret-key", "LocalPreviewTestOnly", "-region", "us-east-1", "-snapshot", os.Getenv("ZS_STAGE_PREVIEW_SNAPSHOT_1765"), os.Getenv("ZS_STAGE_PREVIEW_ID_1765"), "s3://fixture/p"})
		return
	}
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	defer func() { s.Close() }()
	s.writeSnapCatalogs = true
	ok(s.CreateBucket("fixture"))
	ok(s.CreateBucket("control"))
	for _, k := range []string{"p/a", "p/remove", "p/both", "p/keep", "outside"} {
		_, e = s.PutObject("fixture", k, []byte("base-"+k), "text/plain", nil)
		ok(e)
	}
	_, e = s.PutObject("control", "key", []byte("control"), "", nil)
	ok(e)
	id := newStageID()
	call := func(q StageRequest) *StageReport {
		q.Version = stageVersion
		q.Stage = id
		r, e := s.StageDo(t.Context(), q)
		ok(e)
		return r
	}
	r := call(StageRequest{Op: "create", Scopes: []string{"s3://fixture/p", "s3://control/"}})
	call(StageRequest{Op: "edit", Delete: []string{"s3://fixture/p/remove", "s3://fixture/p/both"}})
	_, e = s.PutObject(r.Bucket, "fixture/p/a", []byte("new-a"), "text/plain", map[string]string{"test": "preview"})
	ok(e)
	_, e = s.PutObject(r.Bucket, "fixture/p/both", []byte("write-wins"), "text/plain", nil)
	ok(e)
	_, e = s.PutObject(r.Bucket, "fixture/p/new", []byte("new"), "", nil)
	ok(e)
	_, e = s.PutObject(r.Bucket, "control/key", []byte("new control"), "", nil)
	ok(e)
	checked := call(StageRequest{Op: "check"})
	if !checked.Ready {
		t.Fatal(checked)
	}
	srv := httptest.NewServer(NewServer(s, Credentials{AccessKeyID: "LOCAL1765", SecretAccessKey: "LocalPreviewTestOnly"}, "us-east-1"))
	defer srv.Close()
	snap := newUUIDv7()
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeStagePreviewSnapshot1765$")
	cmd.Env = append(os.Environ(), "ZS_STAGE_PREVIEW_CLI_1765=1", "ZS_STAGE_PREVIEW_ENDPOINT_1765="+srv.URL, "ZS_STAGE_PREVIEW_ID_1765="+id, "ZS_STAGE_PREVIEW_SNAPSHOT_1765="+snap)
	raw, e := cmd.Output()
	if e != nil {
		if x, yes := e.(*exec.ExitError); yes {
			t.Fatal(string(x.Stderr), string(raw), e)
		}
		t.Fatal(e)
	}
	var cli StageReport
	ok(json.Unmarshal(raw, &cli))
	if cli.Preview == nil || cli.Preview.Snapshot != snap || cli.Preview.ObjectIntent != checked.Prepared || cli.Preview.Objects != 4 {
		t.Fatal(cli.Preview)
	}
	read := func(snapshot string, want map[string]string) {
		d, frame, e := s.readSnapshotFrame(snapshot)
		ok(e)
		if len(d.Entries) != len(want) {
			t.Fatal("entry count", d)
		}
		if snapshot == snap {
			sum := sha256.Sum256(frame)
			if hex.EncodeToString(sum[:]) != cli.Preview.Commitment {
				t.Fatal("frame commitment")
			}
		}
		v, e := s.SnapshotOpenView(snapshot)
		ok(e)
		defer v.Close()
		for i := range d.Entries {
			entry := &d.Entries[i]
			w, yes := want[entry.Key]
			if !yes {
				t.Fatal(entry.Key)
			}
			f, e := v.open(entry)
			ok(e)
			p := make([]byte, f.Size)
			_, e = f.ReadAt(p, 0)
			ok(e)
			if string(p) != w {
				t.Fatal(entry.Key, p, w)
			}
		}
	}
	expect := map[string]string{"p/a": "new-a", "p/both": "write-wins", "p/new": "new", "p/keep": "base-p/keep"}
	read(snap, expect)
	again := call(StageRequest{Op: "preview", PreviewScope: "s3://fixture/p", PreviewSnapshot: snap})
	if !again.Present || *again.Preview != *cli.Preview {
		t.Fatal("retry", again.Preview, again.Present)
	}
	d, e := s.readSnapshot(snap)
	ok(e)
	for _, x := range d.Entries {
		if x.Key == "p/a" {
			sha, e := decodeHexSHA256(x.ManifestSHA256)
			ok(e)
			m, e := s.readVerifiedManifest(x.ManifestUUID, sha)
			ok(e)
			if len(m.Metadata) != 1 {
				t.Fatal(m.Metadata)
			}
		}
	}
	// Current unrelated change does not alter named-base projection.
	_, e = s.PutObject("fixture", "p/keep", []byte("live drift"), "", nil)
	ok(e)
	again = call(StageRequest{Op: "preview", PreviewScope: "s3://fixture/p", PreviewSnapshot: snap})
	if !again.Present || *again.Preview != *cli.Preview {
		t.Fatal(again.Preview)
	}
	checked = call(StageRequest{Op: "check"})
	if !checked.Ready || checked.Prepared != cli.Preview.ObjectIntent {
		t.Fatal(checked)
	}
	// A changed stage cannot reuse the previous immutable preview ID.
	_, e = s.PutObject(r.Bucket, "fixture/p/a", []byte("newer-a"), "", nil)
	ok(e)
	if _, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "preview", Stage: id, PreviewScope: "s3://fixture/p", PreviewSnapshot: snap}); e == nil {
		t.Fatal("changed overlay overwrote preview")
	}
	newer := newUUIDv7()
	preview := call(StageRequest{Op: "preview", PreviewScope: "s3://fixture/p", PreviewSnapshot: newer})
	expect["p/a"] = "newer-a"
	read(newer, expect)
	expect["p/a"] = "new-a"
	read(snap, expect)
	checked = call(StageRequest{Op: "check"})
	if !checked.Ready || checked.Prepared != preview.Preview.ObjectIntent {
		t.Fatal(checked)
	}
	call(StageRequest{Op: "commit", Prepared: checked.Prepared})
	_, body, e := s.GetObject("fixture", "p/keep")
	ok(e)
	if string(body) != "live drift" {
		t.Fatal(body)
	}
	_, body, e = s.GetObject("fixture", "p/a")
	ok(e)
	if string(body) != "newer-a" {
		t.Fatal(body)
	}
	_, body, e = s.GetObject("control", "key")
	ok(e)
	if string(body) != "new control" {
		t.Fatal(body)
	}
	read(snap, expect)
	// Whole-scope preview still exists and is readable if later drift refuses commit.
	id = newStageID()
	r = call(StageRequest{Op: "create", Scopes: []string{"s3://fixture/p"}})
	call(StageRequest{Op: "edit", Whole: "s3://fixture/p"})
	_, e = s.PutObject(r.Bucket, "fixture/p/a", []byte("whole-a"), "", nil)
	ok(e)
	whole := newUUIDv7()
	p := call(StageRequest{Op: "preview", PreviewScope: "s3://fixture/p", PreviewSnapshot: whole})
	if !p.Preview.Whole {
		t.Fatal(p.Preview)
	}
	_, e = s.PutObject("fixture", "p/keep", []byte("later drift"), "", nil)
	ok(e)
	check := call(StageRequest{Op: "check"})
	if check.Ready {
		t.Fatal("whole drift should refuse")
	}
	call(StageRequest{Op: "discard"})
	expect["p/a"] = "whole-a"
	expect["p/keep"] = "live drift"
	read(whole, expect)
	expect["p/a"] = "new-a"
	expect["p/keep"] = "base-p/keep"
	if ownerOps["POST "+zeros3StagePath] {
		t.Fatal("existing owner-scoped stage restriction changed")
	}
	srv.Close()
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	read(snap, expect)
	verify, e := s.Verify(true)
	ok(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
	t.Log("preview1765 signed native CLI exact immutable projection, retry/conflict, partial merge and whole refusal, independent preview survived commit/discard/reopen")
}
