package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestBacklogOfflineExactPlan2525(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if x := os.Getenv("ZS_ATOMIC_PLAN_2525"); x != "" {
		var args []string
		must(json.Unmarshal([]byte(x), &args))
		runRecoveryCmd(args)
		return
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source pin")
	}
	home := t.TempDir()
	root := filepath.Join(home, "store")
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("actual"))
	_, e = s.PutObject("actual", "body", raw[:65536], "", nil)
	must(e)
	o, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "exact-owner"})
	must(e)
	_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: o.ID, Roots: []string{"bucket:actual"}})
	must(e)
	id := newUUIDv7()
	_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "actual"}, s.publishSnapshotData)
	must(e)
	tr, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(tr.Tree, tr.Gen)
	must(e)
	f, e := w.OpenFile("/body", os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	_, e = f.WriteAt(raw[65536:131072], 0)
	must(e)
	must(f.Close())
	tr, e = w.Commit()
	must(e)
	must(w.Close())
	vol, e := s.VolumeCreate(1<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	vw, e := s.VolumeOpenWriter(vol.Volume, vol.Gen)
	must(e)
	_, e = vw.WriteAt(raw[131072:196608], 0)
	must(e)
	vol, e = vw.Commit()
	must(e)
	must(vw.Close())
	if _, e = makeRecoveryPlanCut(root, nil, nil, true); e == nil {
		t.Fatal("exact plan accepted live writer")
	}
	live, e := makeRecoveryPlan(root, nil, nil)
	must(e)
	if live.SourceCut != "" {
		t.Fatal("ordinary plan claims lease")
	}
	must(s.Close())
	files := func() map[string][32]byte {
		m := map[string][32]byte{}
		must(filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.Type().IsRegular() {
				return nil
			}
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			r, e := filepath.Rel(root, p)
			if e != nil {
				return e
			}
			m[r] = sha256.Sum256(b)
			return nil
		}))
		return m
	}
	before := files()
	entered := 0
	testHook = func(point string) {
		if point != "recovery-plan-exclusive" {
			return
		}
		entered++
		z, e := OpenStore(root)
		if e == nil {
			z.Close()
			t.Fatal("writer opened during exact offline lease")
		}
	}
	exact, e := makeRecoveryPlanCut(root, nil, nil, true)
	testHook = nil
	must(e)
	if entered != 1 || exact.SourceCut != "exclusive-writer-lease" {
		t.Fatal("exact provenance")
	}
	after := files()
	if !reflect.DeepEqual(before, after) {
		t.Fatal("read-only exact plan modified source files", len(before), len(after))
	}
	ordinary, e := makeRecoveryPlan(root, nil, nil)
	must(e)
	if !reflect.DeepEqual(exact.Roots, ordinary.Roots) || !reflect.DeepEqual(exact.Settings, ordinary.Settings) || exact.JournalSeq != ordinary.JournalSeq {
		t.Fatal("common-source exact read")
	}
	if len(exact.Settings.Owners) != 1 || exact.Settings.Owners[0].ID != o.ID {
		t.Fatal("exact owner")
	}
	path := filepath.Join(home, "exact.plan")
	args, e := json.Marshal([]string{"plan", "-store", root, "-atomic", "-out", path})
	must(e)
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogOfflineExactPlan2525$")
	cmd.Env = append(os.Environ(), "ZS_ATOMIC_PLAN_2525="+string(args))
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatal("actual CLI exact plan", e, string(out))
	}
	p, e := readRecoveryPlan(path)
	must(e)
	if p.SourceCut != "exclusive-writer-lease" || !reflect.DeepEqual(p.Roots, exact.Roots) {
		t.Fatal("exact CLI provenance")
	}
	wrong := *p
	wrong.SourceCut = "not-an-exact-cut"
	b, e := wrong.seal()
	must(e)
	wrongPath := filepath.Join(home, "wrong.plan")
	must(writeFileSync(wrongPath, b))
	if _, e = readRecoveryPlan(wrongPath); e == nil {
		t.Fatal("unknown cut promise")
	}
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	_, e = s.PutObject("actual", "body", raw[196608:262144], "", nil)
	must(e)
	_, got, e := s.GetObject("actual", "body")
	must(e)
	if !bytes.Equal(got, raw[196608:262144]) {
		t.Fatal("later writer")
	}
	changed, e := s.recoveryState()
	must(e)
	if exact.compare(changed).Same {
		t.Fatal("later mutation not distinguished")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual exact read-only files=%d roots=%d journal=%d writer exclusion and subsequent reopen verified", len(before), len(p.Roots), p.JournalSeq)
}
