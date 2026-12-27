package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type generationPlanReceipt2428 struct {
	Set           string `json:"set"`
	Generation    uint64 `json:"generation"`
	GenerationSHA string `json:"generation_sha256"`
	JournalSeq    uint64 `json:"journal_seq"`
	PlanSHA       string `json:"plan_sha256"`
}

func TestBacklogProtectedGenerationPlan2428(t *testing.T) {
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
	for i, b := range []string{"alpha", "beta"} {
		must(s.CreateBucket(b))
		must(s.KeepVersions(b))
		for j := range 8 {
			for k := range 2 {
				at := (i*50 + j*2 + k) * 65536
				_, e = s.PutObject(b, fmt.Sprintf("body/%d", j), raw[at:at+65536], "application/octet-stream", nil)
				must(e)
			}
		}
	}
	lifecycle := func(s *Store, msg string, days int) {
		prefix := ""
		l := &lifecycleConfig{Rules: []lifecycleSpec{{ID: msg, Status: "Enabled", Prefix: &prefix, Expiration: &lifecycleExpiration{Days: &days}}}}
		b, e := json.Marshal(l)
		must(e)
		rules, e := parseLifecycleJSON(b)
		must(e)
		must(s.SetLifecycle("alpha", rules))
	}
	lifecycle(s, "original", 30)
	snapshot := func(s *Store, b string) string {
		id := newUUIDv7()
		_, e := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: b}, s.publishSnapshotData)
		must(e)
		return id
	}
	oldSnap := snapshot(s, "alpha")
	_ = oldSnap
	tr, e := s.FileTreeCreate()
	must(e)
	vr, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	writeTyped := func(s *Store, at int) {
		w, e := s.FileTreeOpen(tr.Tree, tr.Gen)
		must(e)
		f, e := w.OpenFile("/data", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
		must(e)
		body := raw[at : at+65536]
		n, e := f.WriteAt(body, 0)
		must(e)
		if n != len(body) {
			t.Fatal("tree")
		}
		must(f.Close())
		tr, e = w.Commit()
		must(e)
		must(w.Close())
		v, e := s.VolumeOpenWriter(vr.Volume, vr.Gen)
		must(e)
		n, e = v.WriteAt(body, 8192)
		must(e)
		if n != len(body) {
			t.Fatal("volume")
		}
		vr, e = v.Commit()
		must(e)
		must(v.Close())
	}
	writeTyped(s, 3<<20)
	must(s.Close())
	var domains []string
	for i := range 3 {
		p := filepath.Join(dir, fmt.Sprintf("domain%d", i))
		must(os.Mkdir(p, 0700))
		domains = append(domains, p)
	}
	must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	mark := func() (*liveSet, error) {
		r, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		if !r.OK() {
			return nil, fmt.Errorf("closure")
		}
		return r.liveSet(), nil
	}
	syncGen := func() (*RecoveryPlan, string) {
		before, e := s.recoveryState()
		must(e)
		_, e = before.seal()
		must(e)
		r, e := s.protectSync(context.Background(), 0, mark, nil)
		must(e)
		if r.Meta == nil || !r.Meta.Published || r.Uncovered != 0 {
			t.Fatal("native generation", r)
		}
		return before, fmt.Sprint(r.Meta.Seq)
	}
	old, oldGen := syncGen()
	// Advance the live state before deriving any recovery plan from the old protection generation.
	_, e = s.PutObject("alpha", "body/0", raw[7<<20:7<<20+65536], "application/octet-stream", nil)
	must(e)
	must(s.CreateBucket("gamma"))
	_, e = s.PutObject("gamma", "new", raw[8<<20:8<<20+65536], "application/octet-stream", nil)
	must(e)
	lifecycle(s, "changed", 90)
	newSnap := snapshot(s, "beta")
	_ = newSnap
	writeTyped(s, 9<<20)
	live, e := s.recoveryState()
	must(e)
	_, e = live.seal()
	must(e)
	if old.compare(live).Same {
		t.Fatal("real live changes not detected")
	}
	extract := func(label string, expected *RecoveryPlan, expectedGen string, ds []string) (generationPlanReceipt2428, []byte) {
		pl, set, e := protRestorePlaces(ds, "")
		must(e)
		m, e := openMendSource(pl)
		must(e)
		g := m.g
		if fmt.Sprint(g.Seq) != expectedGen || g.JournalSeq != expected.JournalSeq || g.StoreID != expected.Store {
			t.Fatal("actual pinned generation", g.Seq, g.JournalSeq)
		}
		r := generationPlanReceipt2428{Set: set, Generation: g.Seq, GenerationSHA: g.Sum, JournalSeq: g.JournalSeq}
		m.r.close()
		pl.close()
		path := filepath.Join(dir, "restored-"+label)
		rep, vr, e := protectRestore(context.Background(), ds, set, path)
		must(e)
		if !vr.OK() || rep.Seq != r.Generation || rep.JournalSeq != r.JournalSeq {
			t.Fatal("restored actual captured cut", rep, vr.Issues)
		}
		x, e := OpenStoreShared(path)
		must(e)
		p, e := x.recoveryState()
		must(e)
		must(x.Close())
		if p.Store != expected.Store || p.JournalSeq != expected.JournalSeq {
			t.Fatal("source cut identity")
		}
		cmp := expected.compare(p)
		if !cmp.Same || len(cmp.Extra) != 0 {
			t.Fatal("exact captured complete plan", cmp)
		}
		// Protection is an original configuration declaration, not proof of a newly protected destination.
		p.Taken = expected.Taken
		doc, e := p.seal()
		must(e)
		ref, e := expected.seal()
		must(e)
		if !bytes.Equal(doc, ref) {
			t.Fatal("full canonical generation plan differs despite ordinary compare")
		}
		r.PlanSHA = p.Sum
		t.Logf("stage=%s generation=%d journal=%d roots=%d buckets=%d source_domains=%d restored_bytes=%d helper_bytes=%d plan_bytes=%d", label, r.Generation, r.JournalSeq, len(p.Roots), len(p.Settings.Buckets), len(ds), rep.Bytes, rep.HelperBytes, len(doc))
		return r, doc
	}
	a, oldDoc := extract("old-degraded", old, oldGen, domains[:2])
	// A later sync supersedes the generation; old proof bytes remain a durable historical declaration.
	fresh, freshGen := syncGen()
	b, freshDoc := extract("fresh", fresh, freshGen, domains)
	if a.Generation >= b.Generation || a.GenerationSHA == b.GenerationSHA || a.PlanSHA == b.PlanSHA || bytes.Equal(oldDoc, freshDoc) {
		t.Fatal("generation identity not bound")
	}
	t.Logf("old_generation=%d old_roots=%d fresh_generation=%d fresh_roots=%d live_changes=%v", a.Generation, len(old.Roots), b.Generation, len(fresh.Roots), old.compare(live).Different)
}
