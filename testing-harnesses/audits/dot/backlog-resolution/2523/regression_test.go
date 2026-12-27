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
	"testing"
)

type planEnvelope2523 struct {
	Version    int
	Generation protGeneration
	BodySHA    string
	Sum        string
}

func planBody2523(p *RecoveryPlan) ([]byte, error) { q := *p; q.ProtectedOrigin = nil; return q.seal() }
func publishEnvelope2523(root string, g *protGeneration, body []byte, cut bool) error {
	d := filepath.Join(root, fmt.Sprintf("generation-%d", g.Seq))
	if e := os.MkdirAll(d, 0755); e != nil {
		return e
	}
	env := planEnvelope2523{Version: 1, Generation: *g, BodySHA: fmt.Sprintf("%x", sha256.Sum256(body))}
	wire, e := sealJSON(&env, &env.Sum)
	if e != nil {
		return e
	}
	if e = writeFileDurable(d, filepath.Join(d, "body.json"), body); e != nil {
		return e
	}
	if e = syncDir(d); e != nil {
		return e
	}
	if cut {
		os.Exit(79)
	}
	if e = writeFileDurable(d, filepath.Join(d, "descriptor.json"), wire); e != nil {
		return e
	}
	return syncDir(d)
}
func readEnvelope2523(roots []string, g *protGeneration) (*RecoveryPlan, int64, error) {
	var valid *RecoveryPlan
	var sum string
	var read int64
	for _, root := range roots {
		d := filepath.Join(root, fmt.Sprintf("generation-%d", g.Seq))
		b, e := os.ReadFile(filepath.Join(d, "descriptor.json"))
		if e != nil {
			continue
		}
		read += int64(len(b))
		var env planEnvelope2523
		if e = json.Unmarshal(b, &env); e != nil || env.Version != 1 {
			continue
		}
		want := env.Sum
		_, e = sealJSON(&env, &env.Sum)
		if e != nil || want != env.Sum || env.Generation.Sum != g.Sum || env.Generation.Set != g.Set || env.Generation.Seq != g.Seq || env.Generation.StoreID != g.StoreID {
			continue
		}
		payload, e := os.ReadFile(filepath.Join(d, "body.json"))
		if e != nil {
			continue
		}
		read += int64(len(payload))
		if fmt.Sprintf("%x", sha256.Sum256(payload)) != env.BodySHA {
			continue
		}
		p, e := readRecoveryPlan(filepath.Join(d, "body.json"))
		if e != nil || p.ProtectedOrigin != nil || p.Store != g.StoreID || p.JournalSeq != g.JournalSeq {
			continue
		}
		p.ProtectedOrigin = &RecoveryProtectedOrigin{Set: g.Set, Store: g.StoreID, Generation: g.Seq, GenerationSHA: g.Sum, JournalEnd: g.JournalEnd, JournalSeq: g.JournalSeq, MetadataOnly: true}
		p.finish()
		if e = p.checkProtectedOrigin(); e != nil {
			continue
		}
		_, e = p.seal()
		if e != nil {
			continue
		}
		if valid != nil && sum != env.BodySHA {
			return nil, read, fmt.Errorf("disagreeing exact generation plan bodies")
		}
		valid, sum = p, env.BodySHA
	}
	if valid == nil {
		return nil, read, fmt.Errorf("no independently bound plan")
	}
	return valid, read, nil
}
func TestBacklogGenerationPlanEnvelope2523(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if root := os.Getenv("ZS_GENPLAN_CUT_2523"); root != "" {
		b, e := os.ReadFile(os.Getenv("ZS_GENPLAN_DESC_2523"))
		must(e)
		var g protGeneration
		must(json.Unmarshal(b, &g))
		body, e := os.ReadFile(os.Getenv("ZS_GENPLAN_BODY_2523"))
		must(e)
		must(publishEnvelope2523(root, &g, body, true))
		t.Fatal("expected cut")
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source")
	}
	home := t.TempDir()
	store := filepath.Join(home, "source")
	s, e := OpenStore(store)
	must(e)
	must(s.Close())
	var ds, ps []string
	for i := 0; i < 3; i++ {
		d := filepath.Join(home, fmt.Sprintf("d-%d", i))
		p := filepath.Join(home, fmt.Sprintf("p-%d", i))
		must(os.Mkdir(d, 0700))
		must(os.Mkdir(p, 0700))
		ds = append(ds, d)
		ps = append(ps, p)
	}
	must(protectInit(store, protInitOptions{K: 2, M: 1, Domains: ds, SharedDevice: true}))
	s, e = OpenStore(store)
	must(e)
	defer s.Close()
	for i := 0; i < 16; i++ {
		b := fmt.Sprintf("bucket-%d", i)
		must(s.CreateBucket(b))
		_, e = s.PutObject(b, "body", raw[i*65536:(i+1)*65536], "", nil)
		must(e)
		o, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: fmt.Sprintf("owner-%d", i)})
		must(e)
		_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: o.ID, Roots: []string{"bucket:" + b}})
		must(e)
	}
	cap := func() (*protGeneration, *RecoveryPlan, []byte) {
		s.sealSegments()
		r, e := s.protectSync(context.Background(), 0, func() (*liveSet, error) {
			rr, e := s.reachabilityScan(false, nil)
			if e != nil {
				return nil, e
			}
			if !rr.OK() {
				return nil, fmt.Errorf("closure")
			}
			return rr.liveSet(), nil
		}, nil)
		must(e)
		if r.Meta == nil || !r.Meta.Published {
			t.Fatal("actual capture")
		}
		pl, set, e := protRestorePlaces(ds[1:], "")
		must(e)
		defer pl.close()
		mp, e := protMetaPlaces(pl, false)
		must(e)
		gens, e := scanProtGens(mp)
		must(e)
		g := gens.newest
		p, e := makeProtectedRecoveryPlan(context.Background(), ds[1:], set)
		must(e)
		_, e = p.seal()
		must(e)
		if len(p.Settings.Owners) != 16 || p.ProtectedOrigin.GenerationSHA != g.Sum {
			t.Fatal("exact captured metadata")
		}
		b, e := planBody2523(p)
		must(e)
		return g, p, b
	}
	g0, p0, b0 := cap()
	for _, p := range ps {
		must(publishEnvelope2523(p, g0, b0, false))
	}
	old, read0, e := readEnvelope2523(ps[1:], g0)
	must(e)
	if old.Sum != p0.Sum {
		t.Fatal("actual old exact plan")
	}
	_, e = s.PutObject("bucket-0", "body", raw[4<<20:(4<<20)+65536], "", nil)
	must(e)
	g1, p1, b1 := cap()
	if g1.Seq <= g0.Seq || p1.Sum == p0.Sum {
		t.Fatal("new capture")
	}
	gp, bp := filepath.Join(home, "g.json"), filepath.Join(home, "b.json")
	data, e := json.Marshal(g1)
	must(e)
	must(writeFileSync(gp, data))
	must(writeFileSync(bp, b1))
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogGenerationPlanEnvelope2523$")
	cmd.Env = append(os.Environ(), "ZS_GENPLAN_CUT_2523="+ps[0], "ZS_GENPLAN_DESC_2523="+gp, "ZS_GENPLAN_BODY_2523="+bp)
	if e = cmd.Run(); e == nil || cmd.ProcessState.ExitCode() != 79 {
		t.Fatal("actual plan publication cut", e)
	}
	if _, _, e = readEnvelope2523(ps, g1); e == nil {
		t.Fatal("unpublished current plan accepted")
	}
	still, _, e := readEnvelope2523(ps[1:], g0)
	must(e)
	if still.Sum != p0.Sum {
		t.Fatal("old descriptor changed")
	}
	for _, p := range ps {
		must(publishEnvelope2523(p, g1, b1, false))
	}
	latest, read1, e := readEnvelope2523(ps[1:], g1)
	must(e)
	if latest.Sum != p1.Sum {
		t.Fatal("latest exact canonical plan")
	}
	// Individually damaged ordinary body with valid own seal is still refused by independently committed body SHA.
	altered := *p1
	altered.ProtectedOrigin = nil
	altered.Settings.Buckets = append([]RecoveryBucket(nil), p1.Settings.Buckets...)
	altered.Settings.Buckets[0].Versioning = !altered.Settings.Buckets[0].Versioning
	wrong, e := altered.seal()
	must(e)
	must(writeFileSync(filepath.Join(ps[0], fmt.Sprintf("generation-%d", g1.Seq), "body.json"), wrong))
	if _, _, e = readEnvelope2523(ps[:1], g1); e == nil {
		t.Fatal("wrong body accepted")
	}
	latest, _, e = readEnvelope2523(ps[:2], g1)
	must(e)
	if latest.Sum != p1.Sum {
		t.Fatal("valid other copy")
	}
	// Use exact recovered declaration in ordinary native run, not a newly read live state.
	planPath := filepath.Join(home, "plan.json")
	wire, e := latest.seal()
	must(e)
	must(writeFileSync(planPath, wire))
	dest := filepath.Join(home, "dest")
	ck, e := runRecovery(planPath, dest, recoveryOptions{Domains: ds[1:]})
	must(e)
	if !ck.Same {
		t.Fatal(ck)
	}
	x, e := OpenStoreShared(dest)
	must(e)
	defer x.Close()
	_, got, e := x.GetObject("bucket-0", "body")
	must(e)
	if !bytes.Equal(got, raw[4<<20:(4<<20)+65536]) {
		t.Fatal("exact target")
	}
	vr, e := x.Verify(true)
	must(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	t.Logf("actual protected generation=%d/%d canonical body=%d/%d envelope+body read across two copies=%d/%d exact owner count=16 full native restore", g0.Seq, g1.Seq, len(b0), len(b1), read0, read1)
}
