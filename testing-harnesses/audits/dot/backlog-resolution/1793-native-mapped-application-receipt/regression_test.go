package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"testing"
)

func TestBacklogNativeCaptureMappedReceipt1793(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if os.Getenv("ZS_MAPPED_APPLY_CHILD_1793") == "1" {
		testHook = func(p string) {
			if p == hookRootTxnDecided {
				os.Exit(73)
			}
		}
		s, e := OpenStore(os.Getenv("ZS_MAPPED_APPLY_STORE_1793"))
		ok(e)
		var q CaptureApplyMappedRequest
		ok(json.Unmarshal([]byte(os.Getenv("ZS_MAPPED_APPLY_REQ_1793")), &q))
		_, e = s.CaptureApplyMapped(t.Context(), q)
		ok(e)
		t.Fatal("missing decision cut")
	}
	if os.Getenv("ZS_MAPPED_CLI_1793") == "1" {
		runCapture([]string{"apply-map", "-store", os.Getenv("ZS_MAPPED_APPLY_STORE_1793"), "-plan", os.Getenv("ZS_MAPPED_FILE_1793")})
		os.Exit(0)
	}
	src, e := OpenStore(t.TempDir())
	ok(e)
	defer src.Close()
	root := t.TempDir()
	dst, e := OpenStore(root)
	ok(e)
	defer func() { dst.Close() }()
	src.writeSnapCatalogs = true
	dst.writeSnapCatalogs = true
	ok(src.CreateBucket("fixture"))
	ok(dst.CreateBucket("fixture"))
	data, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for i := range 1024 {
		off := (i % 256) * 4096
		_, e = src.PutObject("fixture", fmt.Sprintf("key/%05d", i), data[off:off+4096], "", nil)
		ok(e)
	}
	v, e := src.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	tr, e := src.FileTreeCreate()
	ok(e)
	change := func(text string) {
		w, e := src.VolumeOpenWriter(v.Volume, v.Gen)
		ok(e)
		_, e = w.WriteAt([]byte(text), 0)
		ok(e)
		v, e = w.Commit()
		ok(e)
		ok(w.Close())
		tw, e := src.FileTreeOpen(tr.Tree, tr.Gen)
		ok(e)
		ok(tw.Apply(&FileTreeOp{Op: "put", Path: "state", Text: &text}))
		tr, e = tw.Commit()
		ok(e)
		ok(tw.Close())
	}
	change("first")
	series := newUUIDv7()
	one, e := src.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "mapped", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}, {Name: "disk", Kind: "volume", ID: v.Volume}, {Name: "tree", Kind: "tree", ID: tr.Tree}}}, func() {})
	ok(e)
	cred := Credentials{AccessKeyID: "LOCAL1793", SecretAccessKey: "OwnedCaptureTransferOnly"}
	a := httptest.NewServer(NewServer(src, cred, "us-east-1"))
	defer a.Close()
	b := httptest.NewServer(NewServer(dst, cred, "us-east-1"))
	defer b.Close()
	cfg := rootTransferConfig{Source: syncClientConfig{Endpoint: a.URL, Creds: cred, Region: "us-east-1"}, Dest: syncClientConfig{Endpoint: b.URL, Creds: cred, Region: "us-east-1"}, ID: series, Generation: one.Generation, Workers: 2}
	r1, e := sendCapture(cfg)
	ok(e)
	c, e := dst.CaptureAt(series, one.Generation, true)
	ok(e)
	if len(c.Missing) != 0 || c.Commitment != one.Commitment {
		t.Fatal(c)
	}
	member := func(c *CaptureResult, n string) CaptureMember {
		for _, m := range c.Members {
			if m.Name == n {
				return m
			}
		}
		t.Fatal(n)
		return CaptureMember{}
	}
	liveV, e := dst.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	liveT, e := dst.FileTreeCreate()
	ok(e)
	request := func(target, previous *CaptureResult) CaptureApplyMappedRequest {
		q := CaptureApplyMappedRequest{Version: captureVersion, Series: target.Series, Generation: target.Generation, Commitment: target.Commitment, Targets: []CaptureApplyTarget{
			{Member: "objects", Bucket: "fixture"},
			{Member: "disk", ID: liveV.Volume, Generation: liveV.Gen, Commitment: hex.EncodeToString(liveV.commit[:])},
			{Member: "tree", ID: liveT.Tree, Generation: liveT.Gen, Commitment: hex.EncodeToString(liveT.commit[:])},
		}}
		if previous != nil {
			q.Previous = previous.Generation
			q.PreviousCommitment = previous.Commitment
		}
		return q
	}
	q0 := request(one, nil)
	// Missing/unknown/duplicate binding and invalid source witness refuse.
	bad := q0
	bad.Targets = bad.Targets[:2]
	if _, e = dst.CaptureApplyMapped(t.Context(), bad); e == nil {
		t.Fatal("missing mapping")
	}
	bad = q0
	bad.Targets = append([]CaptureApplyTarget(nil), q0.Targets...)
	bad.Targets[1].ID = member(one, "disk").ID
	if _, e = dst.CaptureApplyMapped(t.Context(), bad); e == nil {
		t.Fatal("source target")
	}
	bad = q0
	bad.Commitment = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if _, e = dst.CaptureApplyMapped(t.Context(), bad); e == nil {
		t.Fatal("bad commitment")
	}
	// Actual stopped-store CLI dry run, not a mock.
	file := t.TempDir() + "/mapped.json"
	raw0, e := json.Marshal(q0)
	ok(e)
	ok(os.WriteFile(file, raw0, 0600))
	b.Close()
	ok(dst.Close())
	cmd0 := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeCaptureMappedReceipt1793$")
	cmd0.Env = append(os.Environ(), "ZS_MAPPED_CLI_1793=1", "ZS_MAPPED_APPLY_STORE_1793="+root, "ZS_MAPPED_FILE_1793="+file)
	out0, e := cmd0.Output()
	ok(e)
	var dry CaptureApplyMappedResult
	ok(json.Unmarshal(out0, &dry))
	if !dry.Result.DryRun || dry.Result.Transaction != "" {
		t.Fatal(dry)
	}
	dst, e = OpenStore(root)
	ok(e)
	b = httptest.NewServer(NewServer(dst, cred, "us-east-1"))
	defer b.Close()
	cfg.Dest.Endpoint = b.URL
	dh, e := dst.VolumeRootAt(liveV.Volume, 0)
	ok(e)
	if dh.Gen != liveV.Gen {
		t.Fatal("dry run moved target")
	}
	q0.Operation = newUUIDv7()
	r, e := dst.CaptureApplyMapped(t.Context(), q0)
	ok(e)
	if len(r.Result.Roots) != 2 || r.Commitment != one.Commitment || r.Result.Operation != operationApplied {
		t.Fatal(r)
	}
	retry, e := dst.CaptureApplyMapped(t.Context(), q0)
	ok(e)
	if retry.Result.Operation != operationReplayed || retry.Result.Transaction != r.Result.Transaction || !slices.Equal(retry.Result.Roots, r.Result.Roots) {
		t.Fatal("initial receipt", r, retry)
	}
	bad = q0
	bad.Targets = slices.Clone(q0.Targets)
	bad.Targets[1].Generation++
	if _, e = dst.CaptureApplyMapped(t.Context(), bad); !errors.Is(e, errOperationMismatch) {
		t.Fatal("changed same ID", e)
	}
	dryBad := q0
	dryBad.DryRun = true
	if _, e = dst.CaptureApplyMapped(t.Context(), dryBad); e == nil {
		t.Fatal("dry operation ID accepted")
	}

	liveV, e = dst.VolumeRootAt(liveV.Volume, 0)
	ok(e)
	liveT, e = dst.FileTreeRootAt(liveT.Tree, 0)
	ok(e)
	readLive := func(text string, objects *CaptureResult) {
		vr, e := dst.VolumeOpenReader(liveV.Volume, 0)
		ok(e)
		defer vr.Close()
		p := make([]byte, len(text))
		_, e = vr.ReadAt(p, 0)
		ok(e)
		if string(p) != text {
			t.Fatal(p)
		}
		rd, e := dst.FileTreeOpenReader(liveT.Tree, 0)
		ok(e)
		defer rd.Close()
		f, e := rd.Open("state")
		ok(e)
		p = make([]byte, f.Info.Size)
		_, e = f.ReadAt(p, 0)
		ok(e)
		if string(p) != text {
			t.Fatal(p)
		}
		view, e := dst.SnapshotOpenView(member(objects, "objects").ID)
		ok(e)
		defer view.Close()
		for _, i := range []int{0, 17, 511, 1023} {
			key := fmt.Sprintf("key/%05d", i)
			sf, e := dst.SnapshotOpenFile(view.d.SnapshotID, key)
			ok(e)
			p = make([]byte, sf.Size)
			_, e = sf.ReadAt(p, 0)
			ok(e)
			_, body, e := dst.GetObject("fixture", key)
			ok(e)
			if !bytes.Equal(p, body) {
				t.Fatal("object", key)
			}
		}
	}
	readLive("first", one)
	for _, i := range []int{0, 17, 511, 1023} {
		_, e = src.PutObject("fixture", fmt.Sprintf("key/%05d", i), []byte("changed"), "", nil)
		ok(e)
	}
	change("second")
	two, e := src.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}, func() {})
	ok(e)
	cfg.Generation = two.Generation
	cfg.Before = one.Generation
	r2, e := sendCapture(cfg)
	ok(e)
	c, e = dst.CaptureAt(series, two.Generation, true)
	ok(e)
	if len(c.Missing) != 0 || c.Commitment != two.Commitment {
		t.Fatal(c)
	}
	// Source immutable transfer does not publish the separate application head.
	readLive("first", one)
	_, e = dst.PutObject("fixture", "key/00000", []byte("destination drift"), "", nil)
	ok(e)
	q := request(two, one)
	q.Operation = newUUIDv7()
	if _, e = dst.CaptureApplyMapped(t.Context(), q); !errors.Is(e, errTransactionCond) {
		t.Fatal("drift should refuse", e)
	}
	h, e := dst.VolumeRootAt(liveV.Volume, 0)
	ok(e)
	if h.Gen != liveV.Gen {
		t.Fatal("partial typed publication")
	}
	_, e = dst.Transact(t.Context(), TransactionRequest{Do: []TransactionChange{{RestorePrefix: "s3://fixture/", Snapshot: member(one, "objects").ID}}})
	ok(e)
	readLive("first", one)
	raw, e := json.Marshal(q)
	ok(e)
	b.Close()
	ok(dst.Close())
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeCaptureMappedReceipt1793$")
	cmd.Env = append(os.Environ(), "ZS_MAPPED_APPLY_CHILD_1793=1", "ZS_MAPPED_APPLY_STORE_1793="+root, "ZS_MAPPED_APPLY_REQ_1793="+string(raw))
	output, e := cmd.CombinedOutput()
	var ex *exec.ExitError
	if !errors.As(e, &ex) || ex.ExitCode() != 73 {
		t.Fatal(string(output), e)
	}
	dst, e = OpenStore(root)
	ok(e)
	readLive("second", two)
	ok(dst.nsConsolidate(true))
	replay, e := dst.CaptureApplyMapped(t.Context(), q)
	ok(e)
	if replay.Result.Operation != operationReplayed || replay.Result.Transaction == "" || len(replay.Result.Roots) != 2 {
		t.Fatal("recovered receipt", replay)
	}
	for _, x := range replay.Result.Roots {
		if x.Volume != "" {
			h, e := dst.VolumeRootAt(x.Volume, 0)
			ok(e)
			if h.Gen != x.Generation || hex.EncodeToString(h.commit[:]) != x.Commitment {
				t.Fatal(h, x)
			}
		} else {
			h, e := dst.FileTreeRootAt(x.Tree, 0)
			ok(e)
			if h.Gen != x.Generation || hex.EncodeToString(h.commit[:]) != x.Commitment {
				t.Fatal(h, x)
			}
		}
	}
	// A later local target publication must not be rolled back by receipt replay.
	h2, e := dst.VolumeRootAt(liveV.Volume, 0)
	ok(e)
	ww, e := dst.VolumeOpenWriter(liveV.Volume, h2.Gen)
	ok(e)
	later, e := ww.CommitNote([]byte(`{"later":"independent"}`))
	ok(e)
	ok(ww.Close())
	replay2, e := dst.CaptureApplyMapped(t.Context(), q)
	ok(e)
	if replay2.Result.Transaction != replay.Result.Transaction || !slices.Equal(replay2.Result.Roots, replay.Result.Roots) {
		t.Fatal("late replay changed receipt", replay, replay2)
	}
	now, e := dst.VolumeRootAt(liveV.Volume, 0)
	ok(e)
	if now.Gen != later.Gen || now.commit != later.commit {
		t.Fatal("receipt replay mutated live root")
	}
	c, e = dst.CaptureAt(series, 0, true)
	ok(e)
	if c.Commitment != two.Commitment || c.Generation != two.Generation || len(c.Missing) != 0 {
		t.Fatal("source series was modified", c)
	}
	for _, s := range []*Store{src, dst} {
		p, e := s.Verify(true)
		ok(e)
		if !p.OK() {
			t.Fatal(p.Issues)
		}
	}
	t.Logf("mapped1793 first native chunks=%d bytes=%d incremental chunks=%d bytes=%d exact mapped apply and durable operation receipt recovered after decision", r1.Chunks, r1.Bytes, r2.Chunks, r2.Bytes)
}

func TestBacklogNativeCaptureMappedHelper1784(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if os.Getenv("ZS_MAPPED_APPLY_CHILD_1784") == "1" {
		testHook = func(p string) {
			if p == hookRootTxnDecided {
				os.Exit(73)
			}
		}
		s, e := OpenStore(os.Getenv("ZS_MAPPED_APPLY_STORE_1784"))
		ok(e)
		var q CaptureApplyMappedRequest
		ok(json.Unmarshal([]byte(os.Getenv("ZS_MAPPED_APPLY_REQ_1784")), &q))
		_, e = s.CaptureApplyMapped(t.Context(), q)
		ok(e)
		t.Fatal("missing decision cut")
	}
	if os.Getenv("ZS_MAPPED_CLI_1784") == "1" {
		runCapture([]string{"apply-map", "-store", os.Getenv("ZS_MAPPED_APPLY_STORE_1784"), "-plan", os.Getenv("ZS_MAPPED_FILE_1784")})
		os.Exit(0)
	}
	src, e := OpenStore(t.TempDir())
	ok(e)
	defer src.Close()
	root := t.TempDir()
	dst, e := OpenStore(root)
	ok(e)
	defer func() { dst.Close() }()
	src.writeSnapCatalogs = true
	dst.writeSnapCatalogs = true
	ok(src.CreateBucket("fixture"))
	ok(dst.CreateBucket("fixture"))
	data, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for i := range 1024 {
		off := (i % 256) * 4096
		_, e = src.PutObject("fixture", fmt.Sprintf("key/%05d", i), data[off:off+4096], "", nil)
		ok(e)
	}
	v, e := src.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	tr, e := src.FileTreeCreate()
	ok(e)
	change := func(text string) {
		w, e := src.VolumeOpenWriter(v.Volume, v.Gen)
		ok(e)
		_, e = w.WriteAt([]byte(text), 0)
		ok(e)
		v, e = w.Commit()
		ok(e)
		ok(w.Close())
		tw, e := src.FileTreeOpen(tr.Tree, tr.Gen)
		ok(e)
		ok(tw.Apply(&FileTreeOp{Op: "put", Path: "state", Text: &text}))
		tr, e = tw.Commit()
		ok(e)
		ok(tw.Close())
	}
	change("first")
	series := newUUIDv7()
	one, e := src.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "mapped", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}, {Name: "disk", Kind: "volume", ID: v.Volume}, {Name: "tree", Kind: "tree", ID: tr.Tree}}}, func() {})
	ok(e)
	cred := Credentials{AccessKeyID: "LOCAL1784", SecretAccessKey: "OwnedCaptureTransferOnly"}
	a := httptest.NewServer(NewServer(src, cred, "us-east-1"))
	defer a.Close()
	b := httptest.NewServer(NewServer(dst, cred, "us-east-1"))
	defer b.Close()
	cfg := rootTransferConfig{Source: syncClientConfig{Endpoint: a.URL, Creds: cred, Region: "us-east-1"}, Dest: syncClientConfig{Endpoint: b.URL, Creds: cred, Region: "us-east-1"}, ID: series, Generation: one.Generation, Workers: 2}
	r1, e := sendCapture(cfg)
	ok(e)
	c, e := dst.CaptureAt(series, one.Generation, true)
	ok(e)
	if len(c.Missing) != 0 || c.Commitment != one.Commitment {
		t.Fatal(c)
	}
	member := func(c *CaptureResult, n string) CaptureMember {
		for _, m := range c.Members {
			if m.Name == n {
				return m
			}
		}
		t.Fatal(n)
		return CaptureMember{}
	}
	liveV, e := dst.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	liveT, e := dst.FileTreeCreate()
	ok(e)
	request := func(target, previous *CaptureResult) CaptureApplyMappedRequest {
		q := CaptureApplyMappedRequest{Version: captureVersion, Series: target.Series, Generation: target.Generation, Commitment: target.Commitment, Targets: []CaptureApplyTarget{
			{Member: "objects", Bucket: "fixture"},
			{Member: "disk", ID: liveV.Volume, Generation: liveV.Gen, Commitment: hex.EncodeToString(liveV.commit[:])},
			{Member: "tree", ID: liveT.Tree, Generation: liveT.Gen, Commitment: hex.EncodeToString(liveT.commit[:])},
		}}
		if previous != nil {
			q.Previous = previous.Generation
			q.PreviousCommitment = previous.Commitment
		}
		return q
	}
	q0 := request(one, nil)
	// Missing/unknown/duplicate binding and invalid source witness refuse.
	bad := q0
	bad.Targets = bad.Targets[:2]
	if _, e = dst.CaptureApplyMapped(t.Context(), bad); e == nil {
		t.Fatal("missing mapping")
	}
	bad = q0
	bad.Targets = append([]CaptureApplyTarget(nil), q0.Targets...)
	bad.Targets[1].ID = member(one, "disk").ID
	if _, e = dst.CaptureApplyMapped(t.Context(), bad); e == nil {
		t.Fatal("source target")
	}
	bad = q0
	bad.Commitment = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if _, e = dst.CaptureApplyMapped(t.Context(), bad); e == nil {
		t.Fatal("bad commitment")
	}
	// Actual stopped-store CLI dry run, not a mock.
	file := t.TempDir() + "/mapped.json"
	raw0, e := json.Marshal(q0)
	ok(e)
	ok(os.WriteFile(file, raw0, 0600))
	b.Close()
	ok(dst.Close())
	cmd0 := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeCaptureMappedHelper1784$")
	cmd0.Env = append(os.Environ(), "ZS_MAPPED_CLI_1784=1", "ZS_MAPPED_APPLY_STORE_1784="+root, "ZS_MAPPED_FILE_1784="+file)
	out0, e := cmd0.Output()
	ok(e)
	var dry CaptureApplyMappedResult
	ok(json.Unmarshal(out0, &dry))
	if !dry.Result.DryRun || dry.Result.Transaction != "" {
		t.Fatal(dry)
	}
	dst, e = OpenStore(root)
	ok(e)
	b = httptest.NewServer(NewServer(dst, cred, "us-east-1"))
	defer b.Close()
	cfg.Dest.Endpoint = b.URL
	dh, e := dst.VolumeRootAt(liveV.Volume, 0)
	ok(e)
	if dh.Gen != liveV.Gen {
		t.Fatal("dry run moved target")
	}
	r, e := dst.CaptureApplyMapped(t.Context(), q0)
	ok(e)
	if len(r.Result.Roots) != 2 || r.Commitment != one.Commitment {
		t.Fatal(r)
	}
	liveV, e = dst.VolumeRootAt(liveV.Volume, 0)
	ok(e)
	liveT, e = dst.FileTreeRootAt(liveT.Tree, 0)
	ok(e)
	readLive := func(text string, objects *CaptureResult) {
		vr, e := dst.VolumeOpenReader(liveV.Volume, 0)
		ok(e)
		defer vr.Close()
		p := make([]byte, len(text))
		_, e = vr.ReadAt(p, 0)
		ok(e)
		if string(p) != text {
			t.Fatal(p)
		}
		rd, e := dst.FileTreeOpenReader(liveT.Tree, 0)
		ok(e)
		defer rd.Close()
		f, e := rd.Open("state")
		ok(e)
		p = make([]byte, f.Info.Size)
		_, e = f.ReadAt(p, 0)
		ok(e)
		if string(p) != text {
			t.Fatal(p)
		}
		view, e := dst.SnapshotOpenView(member(objects, "objects").ID)
		ok(e)
		defer view.Close()
		for _, i := range []int{0, 17, 511, 1023} {
			key := fmt.Sprintf("key/%05d", i)
			sf, e := dst.SnapshotOpenFile(view.d.SnapshotID, key)
			ok(e)
			p = make([]byte, sf.Size)
			_, e = sf.ReadAt(p, 0)
			ok(e)
			_, body, e := dst.GetObject("fixture", key)
			ok(e)
			if !bytes.Equal(p, body) {
				t.Fatal("object", key)
			}
		}
	}
	readLive("first", one)
	for _, i := range []int{0, 17, 511, 1023} {
		_, e = src.PutObject("fixture", fmt.Sprintf("key/%05d", i), []byte("changed"), "", nil)
		ok(e)
	}
	change("second")
	two, e := src.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}, func() {})
	ok(e)
	cfg.Generation = two.Generation
	cfg.Before = one.Generation
	r2, e := sendCapture(cfg)
	ok(e)
	c, e = dst.CaptureAt(series, two.Generation, true)
	ok(e)
	if len(c.Missing) != 0 || c.Commitment != two.Commitment {
		t.Fatal(c)
	}
	// Source immutable transfer does not publish the separate application head.
	readLive("first", one)
	_, e = dst.PutObject("fixture", "key/00000", []byte("destination drift"), "", nil)
	ok(e)
	q := request(two, one)
	if _, e = dst.CaptureApplyMapped(t.Context(), q); !errors.Is(e, errTransactionCond) {
		t.Fatal("drift should refuse", e)
	}
	h, e := dst.VolumeRootAt(liveV.Volume, 0)
	ok(e)
	if h.Gen != liveV.Gen {
		t.Fatal("partial typed publication")
	}
	_, e = dst.Transact(t.Context(), TransactionRequest{Do: []TransactionChange{{RestorePrefix: "s3://fixture/", Snapshot: member(one, "objects").ID}}})
	ok(e)
	readLive("first", one)
	raw, e := json.Marshal(q)
	ok(e)
	b.Close()
	ok(dst.Close())
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeCaptureMappedHelper1784$")
	cmd.Env = append(os.Environ(), "ZS_MAPPED_APPLY_CHILD_1784=1", "ZS_MAPPED_APPLY_STORE_1784="+root, "ZS_MAPPED_APPLY_REQ_1784="+string(raw))
	output, e := cmd.CombinedOutput()
	var ex *exec.ExitError
	if !errors.As(e, &ex) || ex.ExitCode() != 73 {
		t.Fatal(string(output), e)
	}
	dst, e = OpenStore(root)
	ok(e)
	readLive("second", two)
	c, e = dst.CaptureAt(series, 0, true)
	ok(e)
	if c.Commitment != two.Commitment || c.Generation != two.Generation || len(c.Missing) != 0 {
		t.Fatal("source series was modified", c)
	}
	for _, s := range []*Store{src, dst} {
		p, e := s.Verify(true)
		ok(e)
		if !p.OK() {
			t.Fatal(p.Issues)
		}
	}
	t.Logf("mapped1784 first native chunks=%d bytes=%d incremental chunks=%d bytes=%d exact mapped apply recovered after decision", r1.Chunks, r1.Bytes, r2.Chunks, r2.Bytes)
}
