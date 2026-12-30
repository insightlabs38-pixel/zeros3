package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestBacklogNativeRecoveryQuiescent4227(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(source)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	for _, bk := range []string{"audit-a", "audit-b"} {
		must(s.CreateBucket(bk))
		must(s.KeepVersions(bk))
		for i := 0; i < 16; i++ {
			for j := 0; j < 2; j++ {
				off := (i*8192 + j*1024)
				_, e = s.PutObject(bk, fmt.Sprintf("object-%d", i), source[off:off+8192], "application/octet-stream", nil)
				must(e)
			}
		}
	}
	snap, e := s.publishSnapshotRetry(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "audit-a"})
	must(e)
	_ = snap
	w, e := s.fileTreeNew()
	must(e)
	op := FileTreeOp{Op: "put", Path: "/source", Data: source[:8192]}
	must(w.Apply(&op))
	tree, e := w.Commit()
	must(e)
	must(w.Close())
	vol, e := s.VolumeCreate(65536, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	vw, e := s.VolumeOpenWriter(vol.Volume, vol.Gen)
	must(e)
	n, e := vw.WriteAt(source[8192:12288], 0)
	must(e)
	if n != 4096 {
		t.Fatal("volume write")
	}
	vol, e = vw.Commit()
	must(e)
	must(vw.Close())
	expected, e := s.recoveryState()
	must(e)
	if p, e := makeRecoveryPlanMode(dir, nil, nil, true); e == nil || p != nil {
		t.Fatal("active writer allowed")
	}
	unlock, e := acquireStoreLockAny(dir, true)
	must(e)
	unlock.release()
	live, e := makeRecoveryPlan(dir, nil, nil)
	must(e)
	if len(live.Roots) != len(expected.Roots) {
		t.Fatal("ordinary live plan")
	}
	must(s.Close())
	lock, e := acquireStoreLockAny(dir, false)
	must(e)
	if p, e := makeRecoveryPlanMode(dir, nil, nil, true); e == nil || p != nil {
		t.Fatal("CLI lease allowed")
	}
	lock.release()
	release, e := acquireRecoveryPlanQuiescent(dir)
	must(e)
	if ss, e := OpenStore(dir); e == nil {
		ss.Close()
		t.Fatal("owner opened under quiescent lease")
	}
	if _, e := tierPolicyAdmin(dir, func(p *tierPolicy) (string, error) { return "not-found", nil }); e == nil {
		t.Fatal("admin lock allowed while lease held")
	}
	release()
	release()
	missing := filepath.Join(t.TempDir(), "missing")
	if p, e := makeRecoveryPlanMode(missing, nil, nil, true); e == nil || p != nil {
		t.Fatal("missing plan")
	}
	if _, e := os.Stat(missing); !os.IsNotExist(e) {
		t.Fatal("created missing store")
	}
	format, e := os.ReadFile(filepath.Join(dir, "FORMAT.json"))
	must(e)
	a, e := makeRecoveryPlan(dir, nil, nil)
	must(e)
	b, e := makeRecoveryPlanMode(dir, nil, nil, true)
	must(e)
	equal := func(x, y *RecoveryPlan) bool {
		return x.Store == y.Store && x.JournalSeq == y.JournalSeq && reflect.DeepEqual(x.Roots, y.Roots) && reflect.DeepEqual(x.Settings, y.Settings) && reflect.DeepEqual(x.Uncovered, y.Uncovered)
	}
	if !equal(a, b) {
		t.Fatalf("quiescent roots/settings diverge %d %d", len(a.Roots), len(b.Roots))
	}
	data, e := b.seal()
	must(e)
	path := filepath.Join(t.TempDir(), "plan.json")
	must(os.WriteFile(path, data, 0600))
	read, e := readRecoveryPlan(path)
	must(e)
	if read.Sum != b.Sum || !equal(b, read) {
		t.Fatal("existing wire")
	}
	after, e := os.ReadFile(filepath.Join(dir, "FORMAT.json"))
	must(e)
	if !bytes.Equal(format, after) {
		t.Fatal("format changed")
	}
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	now, e := s.recoveryState()
	must(e)
	if now.JournalSeq != expected.JournalSeq || len(now.Roots) != len(expected.Roots) {
		t.Fatal("namespace/root count changed")
	}
	got, e := s.FileTreeOpenReader(tree.Tree, tree.Gen)
	must(e)
	f, e := got.Open("/source")
	must(e)
	body := make([]byte, 8192)
	n, e = f.ReadAt(body, 0)
	must(e)
	if n != len(body) || !bytes.Equal(body, source[:8192]) {
		t.Fatal("tree body")
	}
	must(got.Close())
	vr, e := s.VolumeOpenReader(vol.Volume, vol.Gen)
	must(e)
	body = make([]byte, 4096)
	n, e = vr.ReadAt(body, 0)
	must(e)
	if n != len(body) || !bytes.Equal(body, source[8192:12288]) {
		t.Fatal("volume body")
	}
	must(vr.Close())
	for _, bk := range []string{"audit-a", "audit-b"} {
		for i := 0; i < 16; i++ {
			_, raw, e := s.GetObject(bk, fmt.Sprintf("object-%d", i))
			must(e)
			off := i*8192 + 1024
			if !bytes.Equal(raw, source[off:off+8192]) {
				t.Fatal("object body")
			}
		}
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("actual roots=%d journal=%d original and quiescent plan equal, writer/admin/refusal and lease release exact", len(b.Roots), b.JournalSeq)
}
