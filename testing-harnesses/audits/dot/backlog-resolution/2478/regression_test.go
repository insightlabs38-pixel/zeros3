package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type generationPlanReceipt2478 struct {
	Set           string `json:"set"`
	Generation    uint64 `json:"generation"`
	GenerationSHA string `json:"generation_sha256"`
	JournalSeq    uint64 `json:"journal_seq"`
	PlanSHA       string `json:"plan_sha256"`
}

func TestBacklogNativeProtectedPlan2478(t *testing.T) {
	if os.Getenv("ZS_PROTECTED_PLAN_CHILD_2478") != "" {
		var args []string
		if err := json.Unmarshal([]byte(os.Getenv("ZS_PROTECTED_PLAN_CHILD_2478")), &args); err != nil {
			t.Fatal(err)
		}
		runRecoveryCmd(args)
		os.Exit(0)
	}
	var oldOrigin *RecoveryProtectedOrigin
	var oldPlanPath, newPlanPath string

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
	must(saveTierPolicy(root, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "alpha", Tier: "hot"}, {Scope: "history", Bucket: "alpha", Tier: "cold"}}}))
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
	addPack := func(label string, start int) {
		b, e := s.newPackBuilder(tierHot, nil, 8)
		must(e)
		var payloads [][]byte
		for i := 0; i < 8; i++ {
			at := start + i*(64<<10)
			p := raw[at : at+(64<<10)]
			sum := sha256.Sum256(p)
			b.Add(sum, p)
			payloads = append(payloads, p)
		}
		path, es, e := b.Finish()
		must(e)
		info, e := s.publishPack(tierHot, path, es)
		must(e)
		t.Logf("actual native data pack %s records=%d", info.id, len(es))
		for i, p := range payloads {
			sum := sha256.Sum256(p)
			md := md5.Sum(p)
			m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(p))}}, int64(len(p)), sum, hex.EncodeToString(md[:]), "application/octet-stream", nil)
			_, _, e = s.publish(publicationIntent{bucket: "alpha", key: fmt.Sprintf("packed/%s/%d", label, i), man: m})
			must(e)
		}
	}
	addPack("old", 5<<20)
	old, oldGen := syncGen()
	// Advance the live state before deriving any recovery plan from the old protection generation.
	_, e = s.PutObject("alpha", "body/0", raw[7<<20:7<<20+65536], "application/octet-stream", nil)
	must(e)
	must(s.CreateBucket("gamma"))
	_, e = s.PutObject("gamma", "new", raw[8<<20:8<<20+65536], "application/octet-stream", nil)
	must(e)
	lifecycle(s, "changed", 90)
	must(saveTierPolicy(root, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "alpha", Tier: "warm"}, {Scope: "history", Bucket: "alpha", Tier: "cold"}}}))
	newSnap := snapshot(s, "beta")
	_ = newSnap
	writeTyped(s, 9<<20)
	addPack("new", 6<<20)
	live, e := s.recoveryState()
	must(e)
	_, e = live.seal()
	must(e)
	if old.compare(live).Same {
		t.Fatal("real live changes not detected")
	}
	extract := func(label string, expected *RecoveryPlan, expectedGen string, ds []string) (generationPlanReceipt2478, []byte) {
		pl, set, e := protRestorePlaces(ds, "")
		must(e)
		m, e := openMendSource(pl)
		must(e)
		g := m.g
		if fmt.Sprint(g.Seq) != expectedGen || g.JournalSeq != expected.JournalSeq || g.StoreID != expected.Store {
			t.Fatal("actual pinned generation", g.Seq, g.JournalSeq)
		}
		r := generationPlanReceipt2478{Set: set, Generation: g.Seq, GenerationSHA: g.Sum, JournalSeq: g.JournalSeq}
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
		native, e := makeProtectedRecoveryPlan(context.Background(), ds, set)
		must(e)
		if native.ProtectedOrigin == nil || !native.ProtectedOrigin.MetadataOnly || native.ProtectedOrigin.Generation != r.Generation || native.ProtectedOrigin.GenerationSHA != r.GenerationSHA || native.ProtectedOrigin.JournalSeq != r.JournalSeq || len(native.Uncovered) != len(native.Roots) || len(native.Sources) != 0 {
			t.Fatal("explicit generation metadata proof", native)
		}
		bare := *native
		bare.ProtectedOrigin = nil
		bare.Uncovered = nil
		bare.FromPlan = nil
		bare.Taken = p.Taken
		actual, e := bare.seal()
		must(e)
		if !bytes.Equal(actual, doc) {
			t.Fatal("actual native selective plan differs from full ordinary restore")
		}
		wire, e := native.seal()
		must(e)
		pf := filepath.Join(dir, "native-plan-"+label+".json")
		must(os.WriteFile(pf, wire, 0600))
		decoded, e := readRecoveryPlan(pf)
		must(e)
		if decoded.ProtectedOrigin.GenerationSHA != r.GenerationSHA {
			t.Fatal("sealed generation receipt")
		}
		exe, e := os.Executable()
		must(e)
		cliPath := filepath.Join(dir, "cli-plan-"+label+".json")
		args := []string{"plan-protected", "-set", set, "-out", cliPath}
		for _, d := range ds {
			args = append(args, "-domain", d)
		}
		js, e := json.Marshal(args)
		must(e)
		cmd := exec.Command(exe, "-test.run", "^TestBacklogNativeProtectedPlan2478$")
		cmd.Env = append(os.Environ(), "ZS_PROTECTED_PLAN_CHILD_2478="+string(js))
		output, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatal("actual CLI", e, string(output))
		}
		cli, e := os.ReadFile(cliPath)
		must(e)
		if !bytes.Equal(bytes.TrimSpace(cli), wire) {
			t.Fatal("native actual CLI plan differs")
		}
		for _, mut := range []func(*RecoveryProtectedOrigin){func(o *RecoveryProtectedOrigin) { o.MetadataOnly = false }, func(o *RecoveryProtectedOrigin) { o.Generation = 0 }, func(o *RecoveryProtectedOrigin) { o.GenerationSHA = "bad" }, func(o *RecoveryProtectedOrigin) { o.JournalSeq++ }, func(o *RecoveryProtectedOrigin) { o.Store = "other" }} {
			bad := *native
			origin := *bad.ProtectedOrigin
			bad.ProtectedOrigin = &origin
			mut(&origin)
			w, e := bad.seal()
			must(e)
			bp := filepath.Join(dir, "bad-plan.json")
			must(os.WriteFile(bp, w, 0600))
			if _, e = readRecoveryPlan(bp); e == nil {
				t.Fatal("invalid sealed origin accepted")
			}
		}
		if label == "old-degraded" {
			oldOrigin = native.ProtectedOrigin
			oldPlanPath = pf
		} else {
			newPlanPath = pf
		}
		t.Logf("actual native protected planner stage=%s generation=%d roots=%d bodySourcesUncovered=%d sealedBytes=%d", label, r.Generation, len(native.Roots), len(native.Uncovered), len(wire))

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
	staleDest := filepath.Join(dir, "stale-destination")
	if _, _, e = protectRestoreExpected(context.Background(), domains, a.Set, staleDest, oldOrigin); e == nil {
		t.Fatal("stale exact generation accepted")
	}
	if _, e = os.Stat(staleDest); !os.IsNotExist(e) {
		t.Fatal("stale generation published destination")
	}
	if _, e = runRecovery(oldPlanPath, staleDest, recoveryOptions{Domains: domains}); e == nil {
		t.Fatal("actual run accepted stale generation")
	}
	if _, e = os.Stat(staleDest); !os.IsNotExist(e) {
		t.Fatal("stale run published destination")
	}
	archiveDest := filepath.Join(dir, "archive-bypass")
	if _, e = runRecovery(newPlanPath, archiveDest, recoveryOptions{Archives: []string{filepath.Join(dir, "unused.archive")}}); e == nil || !strings.Contains(e.Error(), "requires its source domains") {
		t.Fatal("generation-bound plan did not require exact source domains", e)
	}
	if _, e = os.Stat(archiveDest + recoveryStageExt); !os.IsNotExist(e) {
		t.Fatal("unsupported source created staging destination")
	}
	goodDest := filepath.Join(dir, "fresh-run")
	checked, e := runRecovery(newPlanPath, goodDest, recoveryOptions{Domains: domains})
	must(e)
	if !checked.Same {
		t.Fatal("exact generation native run", checked)
	}
	restored, e := OpenStoreShared(goodDest)
	must(e)
	v, e := restored.Verify(true)
	must(e)
	must(restored.Close())
	if !v.OK() {
		t.Fatal("actual deep recovery", v.Issues)
	}
	owner, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "actual-owner"})
	must(e)
	_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: owner.ID, Roots: []string{"bucket:alpha"}})
	must(e)
	owned, ownedGen := syncGen()
	if len(owned.Settings.Owners) != 1 || len(owned.Settings.Owners[0].Buckets) != 1 {
		t.Fatal("actual owner fixture", owned.Settings.Owners)
	}
	ownerPlan, e := makeProtectedRecoveryPlan(context.Background(), domains, a.Set)
	if e != nil {
		if !strings.Contains(e.Error(), "owner records") && !strings.Contains(e.Error(), "cannot open independently") {
			t.Fatal("unexpected owner plan failure", e)
		}
		t.Logf("explicit unsupported captured owner metadata generation=%s: %v", ownedGen, e)
	} else {
		ownerPlan.ProtectedOrigin = nil
		ownerPlan.Uncovered = nil
		ownerPlan.FromPlan = nil
		ownerPlan.Taken = owned.Taken
		x, e := ownerPlan.seal()
		must(e)
		y, e := owned.seal()
		must(e)
		if !bytes.Equal(x, y) {
			t.Fatal("selective plan silently omitted captured owner records")
		}
	}
	t.Logf("old_generation=%d old_roots=%d fresh_generation=%d fresh_roots=%d live_changes=%v", a.Generation, len(old.Roots), b.Generation, len(fresh.Roots), old.compare(live).Different)
}
