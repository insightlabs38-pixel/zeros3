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

func TestBacklogAutomaticProtectedRecovery2519(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if mode := os.Getenv("ZS_AUTO_RECOVERY_2519"); mode != "" {
		var args []string
		must(json.Unmarshal([]byte(os.Getenv("ZS_AUTO_RECOVERY_ARGS_2519")), &args))
		testHook = func(p string) {
			switch mode {
			case "before":
				if p == "recovery-auto-before-publish" {
					os.Exit(71)
				}
			case "published":
				if p == "recovery-auto-published" {
					os.Exit(72)
				}
			case "restored":
				if p == hookRecoveryStage {
					os.Exit(73)
				}
			}
		}
		runRecoveryCmd(args)
		return
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source")
	}
	home := t.TempDir()
	root := filepath.Join(home, "source")
	s, e := OpenStore(root)
	must(e)
	must(s.Close())
	var ds []string
	for i := 0; i < 3; i++ {
		p := filepath.Join(home, fmt.Sprintf("domain-%d", i))
		must(os.Mkdir(p, 0700))
		ds = append(ds, p)
	}
	must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: ds, SharedDevice: true}))
	cfg, e := readProtectConfig(root)
	must(e)
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	must(s.CreateBucket("actual"))
	owner, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "capture-owner"})
	must(e)
	_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: owner.ID, Roots: []string{"bucket:actual"}})
	must(e)
	a := raw[:2<<20]
	b := raw[3<<20 : 5<<20]
	put := func(b []byte) { _, e := s.PutObject("actual", "body", b, "", nil); must(e) }
	put(a)
	cap := func() *RecoveryPlan {
		s.sealSegments()
		r, e := s.protectSync(context.Background(), 0, func() (*liveSet, error) {
			rr, e := s.reachabilityScan(false, nil)
			if e != nil {
				return nil, e
			}
			if !rr.OK() {
				return nil, fmt.Errorf("actual source closure")
			}
			return rr.liveSet(), nil
		}, nil)
		must(e)
		if r.Meta == nil || !r.Meta.Published {
			t.Fatal("capture")
		}
		p, e := makeProtectedRecoveryPlan(context.Background(), ds[1:], cfg.Set)
		must(e)
		if len(p.Settings.Owners) != 1 || p.Settings.Owners[0].ID != owner.ID {
			t.Fatal("exact captured owner")
		}
		_, e = p.seal()
		must(e)
		return p
	}
	p0 := cap()
	run := func(dest string) (RecoveryCheck, error) {
		return runProtectedRecovery(context.Background(), dest, cfg.Set, recoveryOptions{Domains: ds[1:]})
	}
	cli := func(dest, mode string, code int) {
		args := []string{"run", "-store", dest, "-set", cfg.Set, "-domain", ds[1], "-domain", ds[2]}
		b, e := json.Marshal(args)
		must(e)
		cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogAutomaticProtectedRecovery2519$")
		cmd.Env = append(os.Environ(), "ZS_AUTO_RECOVERY_2519="+mode, "ZS_AUTO_RECOVERY_ARGS_2519="+string(b))
		out, e := cmd.CombinedOutput()
		if e == nil || cmd.ProcessState.ExitCode() != code {
			t.Fatal("actual process cut", mode, e, string(out))
		}
	}
	planAt := func(dest string, want *RecoveryPlan) {
		p, e := readRecoveryPlan(filepath.Join(dest+recoveryStageExt, recoveryAutoPlan))
		must(e)
		if p.Sum != want.Sum || p.ProtectedOrigin.GenerationSHA != want.ProtectedOrigin.GenerationSHA {
			t.Fatal("exact automatic staged plan")
		}
		marker, e := os.ReadFile(filepath.Join(dest+recoveryStageExt, recoveryMarker))
		must(e)
		var m recoveryMark
		must(json.Unmarshal(marker, &m))
		if m.Plan != p.Sum {
			t.Fatal("plan marker")
		}
	}
	check := func(dest string, want []byte, p *RecoveryPlan) {
		x, e := OpenStoreShared(dest)
		must(e)
		defer x.Close()
		_, got, e := x.GetObject("actual", "body")
		must(e)
		if !bytes.Equal(got, want) {
			t.Fatal("actual recovered body")
		}
		vr, e := x.Verify(true)
		must(e)
		if !vr.OK() {
			t.Fatal(vr.Issues)
		}
		q, e := x.recoveryState()
		must(e)
		if !p.compare(q).Same {
			t.Fatal("exact recovery comparison", p.compare(q))
		}
	}
	before := filepath.Join(home, "before")
	cli(before, "before", 71)
	if _, e = os.Lstat(before + recoveryStageExt); !os.IsNotExist(e) {
		t.Fatal("unpublished auto stage visible")
	}
	ck, e := run(before)
	must(e)
	if !ck.Same {
		t.Fatal(ck)
	}
	check(before, a, p0)
	staged := filepath.Join(home, "staged")
	cli(staged, "published", 72)
	planAt(staged, p0)
	restored := filepath.Join(home, "restored")
	cli(restored, "restored", 73)
	planAt(restored, p0)
	if _, e = os.Stat(filepath.Join(restored+recoveryStageExt, "store")); e != nil {
		t.Fatal("actual staged restored store", e)
	}
	other := filepath.Join(home, "other")
	must(os.Mkdir(other+recoveryStageExt, 0700))
	sentinel := filepath.Join(other+recoveryStageExt, "keep")
	must(os.WriteFile(sentinel, []byte("keep"), 0600))
	if _, e = run(other); e == nil {
		t.Fatal("unrelated stage accepted")
	}
	got, e := os.ReadFile(sentinel)
	must(e)
	if string(got) != "keep" {
		t.Fatal("unrelated stage changed")
	}
	if _, e = runProtectedRecovery(context.Background(), staged, "different", recoveryOptions{Domains: ds[1:]}); e == nil {
		t.Fatal("wrong declared set")
	}
	planAt(staged, p0)
	put(b)
	p1 := cap()
	if p1.Sum == p0.Sum || p1.ProtectedOrigin.Generation <= p0.ProtectedOrigin.Generation {
		t.Fatal("actual generation advance")
	}
	if _, e = run(staged); e == nil {
		t.Fatal("pinned stale un-restored stage silently changed generation")
	}
	if _, e = os.Stat(staged); !os.IsNotExist(e) {
		t.Fatal("stale dest published")
	}
	planAt(staged, p0)
	ck, e = run(restored)
	must(e)
	if !ck.Same {
		t.Fatal(ck)
	}
	check(restored, a, p0)
	fresh := filepath.Join(home, "fresh")
	ck, e = run(fresh)
	must(e)
	if !ck.Same {
		t.Fatal(ck)
	}
	check(fresh, b, p1)
	explicit := filepath.Join(home, "manual.plan")
	wire, e := p1.seal()
	must(e)
	must(writeFileSync(explicit, wire))
	manual := filepath.Join(home, "manual")
	ck, e = runRecovery(explicit, manual, recoveryOptions{Domains: ds[1:]})
	must(e)
	if !ck.Same {
		t.Fatal(ck)
	}
	check(manual, b, p1)
	t.Logf("actual old generation=%d plan=%s new generation=%d plan=%s atomic publication and staged resume verified", p0.ProtectedOrigin.Generation, p0.Sum, p1.ProtectedOrigin.Generation, p1.Sum)
}
