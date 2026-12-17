package main

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
)

func TestMA4982PlacementExactDestination(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := b4FixturePackBytes
	b4FixturePackBytes = 64 << 10
	dir, want := func() (string, map[string][]byte) {
		defer func() { b4FixturePackBytes = old }()
		return b4Fixture(t, 75, 9000)
	}()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	for _, dst := range []tier{tierWarm, tierCold} {
		mustOK(t, s.prepareTier(dst))
	}
	var rules []tierPolicyRule
	for i := 0; i < 75; i++ {
		switch i % 3 {
		case 0:
			rules = append(rules, tierPolicyRule{Scope: "current", Bucket: "b", Prefix: fmt.Sprintf("k%03d", i), Tier: "warm"})
		case 1:
			rules = append(rules, tierPolicyRule{Scope: "current", Bucket: "b", Prefix: fmt.Sprintf("k%03d", i), Tier: "cold"})
		}
	}
	pol := tierPolicy{rules: rules}
	tg := &tierTargets{want: map[string]chunkWant{}, pol: pol}
	v, e := s.computeReachabilityObserved(false, tg.observer(pol.resolver()))
	mustOK(t, e)
	if !v.OK() {
		t.Fatalf("invalid actual live roots: %+v", v.Issues)
	}
	ep := &maintEpoch{packs0: map[[2]string]bool{}}
	for _, p := range s.packSnap().packs {
		if !p.open {
			ep.packs0[[2]string{p.tier.String(), p.id}] = true
		}
	}
	if len(ep.packs0) < 8 {
		t.Fatalf("expected actual pack boundaries: %d", len(ep.packs0))
	}
	opt := defaultMaintOptions()
	opt.Placement = true
	opt.MaxLivePercent, opt.MinMisplacedPercent = 0, 0
	opt.MaxSourcePacks = 0
	opt.MaxRewriteBytes = 0
	opt.Compress = false
	for _, mode := range []string{"room", "pressure"} {
		run := func(candidate bool) ([]packUsage, MaintReport, []string, error) {
			trace := []string{}
			s.space.floor = 4 << 20
			s.space.statfs = func(p string) (int64, int64, error) {
				trace = append(trace, p)
				if mode == "pressure" && len(trace)%5 == 3 {
					return 0, 0, syscall.EIO
				}
				if mode == "pressure" {
					return (1 << 20) + int64(len(trace)%11)*(20<<10), 1 << 32, nil
				}
				return 1 << 30, 1 << 32, nil
			}
			rep := MaintReport{Placement: &PlacementReport{}}
			fn := s.ma4982StockPlace
			if candidate {
				fn = s.maintSelectPlacement
			}
			sel, e := fn(ep, tg, nil, nil, opt, &rep)
			rep.Placement.ClassifyMicros = 0
			return sel, rep, trace, e
		}
		a, ar, ac, ae := run(false)
		b, br, bc, be := run(true)
		mustOK(t, ae)
		mustOK(t, be)
		if !slices.Equal(a, b) || !reflect.DeepEqual(ar, br) || !slices.Equal(ac, bc) {
			t.Fatalf("%s changed actual plan: %d/%d selected and %+v/%+v", mode, len(a), len(b), ar.Placement, br.Placement)
		}
		dests := map[string]bool{}
		for _, p := range bc {
			for _, tier := range []string{"cold", "warm"} {
				if strings.Contains(p, "/tiers/"+tier+"/packs") {
					dests[tier] = true
				}
			}
		}
		if len(dests) != 2 || len(bc) < 4 || mode == "room" && len(b) < 3 || mode == "pressure" && br.Placement.SpaceDeferred == 0 {
			t.Fatalf("missing %s placement coverage: %v %d %+v", mode, dests, len(bc), br.Placement)
		}
		t.Logf("MA4982 room=%s selected=%d deferred=%d destination_probes=%d", mode, len(b), br.Placement.SpaceDeferred, len(bc))
	}
	s.space.statfs = nil
	b4Check(t, s, want)
}
