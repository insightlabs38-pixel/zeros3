package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestBacklogExactProtectedRestore2821(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "source")
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	must(s.CreateBucket("ordinary"))
	_, e = s.PutObject("ordinary", "kept", raw[:65536], "application/octet-stream", nil)
	must(e)
	tr, e := s.FileTreeCreate()
	must(e)
	vr, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	writeTree := func(old *FileTreeRoot, body []byte) *FileTreeRoot {
		w, e := s.FileTreeOpen(old.Tree, old.Gen)
		must(e)
		f, e := w.OpenFile("/source", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
		must(e)
		n, e := f.WriteAt(body, 0)
		must(e)
		if n != len(body) {
			t.Fatal("tree body")
		}
		must(f.Close())
		r, e := w.Commit()
		must(e)
		must(w.Close())
		return r
	}
	writeVol := func(old *VolumeRoot, body []byte) *VolumeRoot {
		w, e := s.VolumeOpenWriter(old.Volume, old.Gen)
		must(e)
		n, e := w.WriteAt(body, 8192)
		must(e)
		if n != len(body) {
			t.Fatal("volume body")
		}
		r, e := w.Commit()
		must(e)
		must(w.Close())
		return r
	}
	tr = writeTree(tr, raw[1<<20:(1<<20)+65536])
	vr = writeVol(vr, raw[2<<20:(2<<20)+65536])
	must(s.Close())
	var domains []string
	for i := range 3 {
		p := filepath.Join(dir, fmt.Sprint("domain", i))
		must(os.Mkdir(p, 0700))
		domains = append(domains, p)
	}
	must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	must(e)
	mark := func() (*liveSet, error) {
		r, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		if !r.OK() {
			return nil, fmt.Errorf("native closure incomplete")
		}
		return r.liveSet(), nil
	}
	sync := func() {
		r, e := s.protectSync(context.Background(), 0, mark, nil)
		must(e)
		if r.Meta == nil || !r.Meta.Published || r.Uncovered != 0 {
			t.Fatal("native generation", r)
		}
	}
	sync()
	identify := func(ds []string) (string, *protGeneration) {
		places, set, e := protRestorePlaces(ds, "")
		must(e)
		defer places.close()
		mp, e := protMetaPlaces(places, false)
		must(e)
		gens, e := scanProtGens(mp)
		must(e)
		if gens.newest == nil {
			t.Fatal("missing intact root")
		}
		return set, gens.newest
	}
	set, old := identify(domains)
	st, e := protectStatus(root)
	must(e)
	if st.Metadata == nil || st.Metadata.GenerationSHA256 != old.Sum {
		t.Fatal("status exact generation identity", st)
	}
	// Exact old cut restore, one polarity absent, then native new typed roots at the same journal sequence.
	dest := filepath.Join(dir, "old-restore")
	rep, deep, e := protectRestoreExpected(t.Context(), domains[:2], set, dest, old.Sum)
	must(e)
	if !deep.OK() || rep.GenerationSHA256 != old.Sum || rep.Seq != old.Seq {
		t.Fatal("exact old restore receipt", rep)
	}
	oldTree := tr
	newTree := writeTree(tr, raw[3<<20:(3<<20)+65536])
	_ = writeVol(vr, raw[4<<20:(4<<20)+65536])
	sync()
	_, newest := identify(domains)
	if newest.Sum == old.Sum || newest.Seq <= old.Seq || newest.JournalSeq != old.JournalSeq {
		t.Fatalf("expected new typed generation without namespace sequence change old=%+v new=%+v", old, newest)
	}
	st, e = protectStatus(root)
	must(e)
	if st.Metadata.GenerationSHA256 != newest.Sum {
		t.Fatal("status new digest")
	}
	// Expired expected cut and malformed expected values fail before any destination publication.
	for i, want := range []string{old.Sum, strings.Repeat("0", 64), "not-a-digest"} {
		bad := filepath.Join(dir, fmt.Sprintf("refused-%d", i))
		if _, _, e = protectRestoreExpected(t.Context(), domains, set, bad, want); e == nil {
			t.Fatal("unmatched commitment restored")
		}
		if _, e = os.Lstat(bad); !os.IsNotExist(e) {
			t.Fatal("unexpected destination", e)
		}
	}
	// Actual CLI dispatch in a fresh process with exact current expectation.
	args := []string{"-test.run=^TestBacklogExactProtectedRestoreCLIHelper2821$", "--", "-set", set, "-commitment", newest.Sum}
	for _, d := range domains[:2] {
		args = append(args, "-domain", d)
	}
	target := filepath.Join(dir, "cli-current")
	c := exec.Command(os.Args[0], append(args, target)...)
	c.Env = append(os.Environ(), "ZERO_PROTECT_RESTORE_2821=1")
	b, e := c.CombinedOutput()
	if e != nil {
		t.Fatalf("CLI restore %v: %s", e, b)
	}
	var out struct {
		Restore protRestoreReport `json:"restore"`
		Deep    bool              `json:"deep_verify_ok"`
	}
	must(json.Unmarshal(b, &out))
	if !out.Deep || out.Restore.GenerationSHA256 != newest.Sum || out.Restore.JournalSeq != old.JournalSeq {
		t.Fatal("CLI exact receipt", string(b))
	}
	restored, e := OpenStoreShared(target)
	must(e)
	r, e := restored.FileTreeRootAt(newTree.Tree, 0)
	must(e)
	if r.Commitment() != newTree.Commitment() || r.Commitment() == oldTree.Commitment() {
		t.Fatal("actual newest restored tree")
	}
	must(restored.Close())
	// Historical caller selecting latest with no explicit expectation remains supported.
	target = filepath.Join(dir, "latest-legacy")
	rep, deep, e = protectRestore(t.Context(), domains, set, target)
	must(e)
	if !deep.OK() || rep.GenerationSHA256 != newest.Sum {
		t.Fatal("legacy latest")
	}
	t.Logf("actual protected K2M1 old generation=%d new=%d identical journal sequence=%d exact full degraded old/current, stale digest refusals and legacy newest", old.Seq, newest.Seq, old.JournalSeq)
}
func TestBacklogExactProtectedRestoreCLIHelper2821(t *testing.T) {
	if os.Getenv("ZERO_PROTECT_RESTORE_2821") != "1" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runProtectRestore(os.Args[i+1:])
			os.Exit(0)
		}
	}
	os.Exit(97)
}

func TestBacklogProtectedDomainPlan2824(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "source")
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	must(s.CreateBucket("ordinary"))
	must(s.KeepVersions("ordinary"))
	_, e = s.PutObject("ordinary", "kept", raw[:65536], "application/octet-stream", nil)
	must(e)
	tr, e := s.FileTreeCreate()
	must(e)
	vr, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	writeTree := func(old *FileTreeRoot, body []byte) *FileTreeRoot {
		w, e := s.FileTreeOpen(old.Tree, old.Gen)
		must(e)
		f, e := w.OpenFile("/source", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
		must(e)
		n, e := f.WriteAt(body, 0)
		must(e)
		if n != len(body) {
			t.Fatal("tree body")
		}
		must(f.Close())
		r, e := w.Commit()
		must(e)
		must(w.Close())
		return r
	}
	writeVol := func(old *VolumeRoot, body []byte) *VolumeRoot {
		w, e := s.VolumeOpenWriter(old.Volume, old.Gen)
		must(e)
		n, e := w.WriteAt(body, 8192)
		must(e)
		if n != len(body) {
			t.Fatal("volume body")
		}
		r, e := w.Commit()
		must(e)
		must(w.Close())
		return r
	}
	_, e = s.PutObject("ordinary", "old", raw[:2<<20], "application/octet-stream", nil)
	must(e)
	_, e = s.PutObject("ordinary", "old", raw[2<<20:4<<20], "application/octet-stream", nil)
	must(e)
	_, e = s.PutObject("ordinary", "large", raw[4<<20:8<<20], "application/octet-stream", nil)
	must(e)
	_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "ordinary"}, s.publishSnapshotData)
	must(e)
	tr = writeTree(tr, raw[1<<20:(1<<20)+65536])
	vr = writeVol(vr, raw[2<<20:(2<<20)+65536])
	owner, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "protected-owner"})
	must(e)
	_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: owner.ID, Roots: []string{"bucket:ordinary"}})
	must(e)
	must(s.Close())
	var domains []string
	for i := range 3 {
		p := filepath.Join(dir, fmt.Sprint("domain", i))
		must(os.Mkdir(p, 0700))
		domains = append(domains, p)
	}
	must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	must(e)
	mark := func() (*liveSet, error) {
		r, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		if !r.OK() {
			return nil, fmt.Errorf("native closure incomplete")
		}
		return r.liveSet(), nil
	}
	sync := func() {
		r, e := s.protectSync(context.Background(), 0, mark, nil)
		must(e)
		if r.Meta == nil || !r.Meta.Published || r.Uncovered != 0 {
			t.Fatal("native generation", r)
		}
	}
	sync()
	before, e := s.recoveryState()
	must(e)
	if len(before.Settings.Owners) != 1 {
		t.Fatal("expected actual owner")
	}
	must(s.Close())
	unavailable := root + "-temporarily-unavailable"
	must(os.Rename(root, unavailable))
	// Actual original live source path is absent. Only protected domains and
	// newly created private scratch are available to inventory and full proof.
	defer func() {
		if _, e := os.Stat(unavailable); e == nil {
			os.Rename(unavailable, root)
		}
	}()
	p, rep, e := makeProtectedRecoveryPlan(t.Context(), domains, "", dir, false)
	must(e)
	if p.ProtectedCut == nil || p.ProtectedCut.DataVerified || p.ProtectedCut.Generation == 0 || p.JournalSeq != before.JournalSeq {
		t.Fatal("metadata cut receipt", p.ProtectedCut)
	}
	sameRoots := func(x *RecoveryPlan) bool {
		r := append([]RecoveryRoot(nil), x.Roots...)
		for i := range r {
			r[i].Covered = nil
		}
		return reflect.DeepEqual(r, before.Roots) && reflect.DeepEqual(x.Settings, before.Settings) && x.Store == before.Store && x.JournalSeq == before.JournalSeq
	}
	if !sameRoots(p) || len(p.Uncovered) != 0 {
		t.Fatal("metadata inventory mismatches source exact cut", p.Roots)
	}
	body, e := p.seal()
	must(e)
	q, qrep, e := makeProtectedRecoveryPlan(t.Context(), domains[:2], p.ProtectedCut.Set, dir, false)
	must(e)
	b, e := q.seal()
	must(e)
	if !bytes.Equal(body, b) || !sameRoots(q) {
		t.Fatal("degraded exact repeatable plan")
	}
	// Explicit verified mode reconstructs full source and deep verifies, same
	// logical inventory but a different proof receipt.
	verified, full, e := makeProtectedRecoveryPlan(t.Context(), domains[:2], p.ProtectedCut.Set, dir, true)
	must(e)
	if !sameRoots(verified) || !verified.ProtectedCut.DataVerified || verified.ProtectedCut.SHA256 != p.ProtectedCut.SHA256 || full.Bytes <= rep.Bytes*10 {
		t.Fatal("full proof vs inventory", full, rep)
	}
	t.Logf("actual absent-live-source metadata plan roots=%d owners=%d files=%d logical=%d degraded=%d vs verified full=%d exact cut=%s", len(p.Roots), len(p.Settings.Owners), rep.Files, rep.Bytes, qrep.Bytes, full.Bytes, p.ProtectedCut.SHA256)
	planfile := filepath.Join(dir, "source-cut.json")
	// Actual CLI creates the same sealed metadata plan from domains only.
	args := []string{"-test.run=^TestBacklogProtectedPlanCLIHelper2824$", "--", "plan-domains", "-out", planfile, "-set", p.ProtectedCut.Set}
	for _, d := range domains[:2] {
		args = append(args, "-domain", d)
	}
	c := exec.Command(os.Args[0], args...)
	c.Env = append(os.Environ(), "ZERO_PROTECTED_PLAN_2824=1")
	var stderr bytes.Buffer
	c.Stderr = &stderr
	output, e := c.Output()
	if e != nil {
		t.Fatalf("CLI protected plan: %v %s", e, stderr.String())
	}
	var receipt struct {
		Plan string                `json:"plan_sha256"`
		Cut  *RecoveryProtectedCut `json:"protected_cut"`
	}
	must(json.Unmarshal(output, &receipt))
	if receipt.Plan != p.Sum || receipt.Cut.SHA256 != p.ProtectedCut.SHA256 {
		t.Fatal("CLI plan identity", string(output))
	}
	fromDisk, e := readRecoveryPlan(planfile)
	must(e)
	if fromDisk.Sum != p.Sum || !sameRoots(fromDisk) {
		t.Fatal("sealed plan")
	}
	target := filepath.Join(dir, "recovered")
	result, e := runRecovery(planfile, target, recoveryOptions{Domains: domains[:2]})
	must(e)
	if !result.Same || len(result.Extra) > 0 {
		t.Fatal("exact protected plan run", result)
	}
	restored, e := OpenStoreShared(target)
	must(e)
	inventory, e := restored.recoveryState()
	must(e)
	if !sameRoots(inventory) {
		t.Fatal("restored exact source")
	}
	must(restored.Close())
	// Source advanced to another protected generation without a namespace change.
	must(os.Rename(unavailable, root))
	s, e = OpenStore(root)
	must(e)
	_ = writeTree(tr, raw[3<<20:(3<<20)+65536])
	_ = writeVol(vr, raw[4<<20:(4<<20)+65536])
	sync()
	later, _, e := makeProtectedRecoveryPlan(t.Context(), domains, p.ProtectedCut.Set, dir, false)
	must(e)
	if later.JournalSeq != p.JournalSeq || later.ProtectedCut.SHA256 == p.ProtectedCut.SHA256 {
		t.Fatal("distinct same-journal cut")
	}
	stale := filepath.Join(dir, "stale-recovery")
	if _, e = runRecovery(planfile, stale, recoveryOptions{Domains: domains}); e == nil {
		t.Fatal("substituted newer generation")
	}
	if _, e = os.Stat(stale); !os.IsNotExist(e) {
		t.Fatal("stale destination exists")
	}
	// Legacy ordinary plan wire remains readable and not constrained to exact cut.
	legacy := *before
	legacy.ProtectedCut = nil
	b, e = legacy.seal()
	must(e)
	path := filepath.Join(dir, "legacy.json")
	must(os.WriteFile(path, b, 0600))
	legacyRead, e := readRecoveryPlan(path)
	must(e)
	if legacyRead.ProtectedCut != nil {
		t.Fatal("legacy cut")
	}
}
func TestBacklogProtectedPlanCLIHelper2824(t *testing.T) {
	if os.Getenv("ZERO_PROTECTED_PLAN_2824") != "1" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runRecoveryCmd(os.Args[i+1:])
			os.Exit(0)
		}
	}
	os.Exit(97)
}
