package main

import (
	"bytes"
	"context"
	"io"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestMA5018TwoRealCohortsShadow(t *testing.T) {
	g1CDCSpecific(t, "layout")
	r := newDF22Remote(t)
	old := b4FixturePackBytes
	b4FixturePackBytes = 56 << 10
	dir, want := func() (string, map[string][]byte) {
		defer func() { b4FixturePackBytes = old }()
		return b4Fixture(t, 56, 8<<10)
	}()
	_, e := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, e)
	df22Init(t, dir, r, "ma5018/two")
	conf, e := readRemoteConfig(dir)
	mustOK(t, e)
	conf.Cleaning = &remoteCleaning{StorageGBMonth: 1}
	mustOK(t, RemoteInit(dir, conf))
	s, e := OpenStore(dir)
	mustOK(t, e)
	before := s.packSnap()
	var ids [2][]string
	var sizes [2]int64
	for i, p := range before.packs {
		if p.tier != tierCold || p.open || before.isGone(uint32(i)) {
			t.Fatal("unexpected cold pack inventory")
		}
		ids[i%2] = append(ids[i%2], p.id)
	}
	if len(ids[0]) < 3 || len(ids[0]) != len(ids[1]) {
		t.Fatalf("need two equal authentic cohorts: %v, %v", len(ids[0]), len(ids[1]))
	}
	remoteKeys := map[string]bool{}
	for i := range ids {
		of := DefaultRemoteOffloadOptions()
		of.Apply, of.ignoreCohorts, of.IDs = true, true, ids[i]
		of.BundleBelow, of.BundleTarget = 512<<10, 1<<20
		rep, e := s.remoteOffload(of)
		mustOK(t, e)
		if rep.Objects != 1 || rep.Packs != len(ids[i]) || rep.ObjectBytes != rep.VerifyBytes {
			t.Fatalf("unexpected signed bundle arm %d: %+v", i, rep)
		}
		sizes[i] = rep.ObjectBytes
	}
	for _, k := range df38PayloadKeys(t, dir) {
		remoteKeys[k] = true
	}
	if len(remoteKeys) != 2 {
		t.Fatalf("expected two actual provider keys: %v", remoteKeys)
	}
	bodies := map[int32][]string{}
	for _, key := range slices.Sorted(maps.Keys(want)) {
		sums := fb03Chunks(t, s, "b", key)
		if len(sums) != 1 {
			t.Fatalf("not a one-record body: %s", key)
		}
		loc, ok := s.packLookup(sums[0])
		if !ok {
			t.Fatalf("unpacked %s", key)
		}
		bodies[loc.pack] = append(bodies[loc.pack], key)
	}
	for _, i := range slices.Sorted(maps.Keys(bodies)) {
		for _, k := range bodies[i][1:] {
			mustOK(t, s.DeleteObject("b", k))
			delete(want, k)
		}
	}
	b4Prune(t, s)
	mustOK(t, s.Close())
	df118Backdate(t, dir, time.Now().Add(-28*24*time.Hour))
	s = b4OpenMaint(t, dir)
	live, e := s.computeReachabilityObserved(false, nil)
	mustOK(t, e)
	st := s.packSnap()
	ep := &maintEpoch{packs0: map[[2]string]bool{}}
	key := map[int32]string{}
	byObj := map[string]int{}
	geom := map[string]int64{}
	for i, p := range st.packs {
		ep.packs0[[2]string{p.tier.String(), p.id}] = true
		if body := remoteBodyAt(p.path); body != nil && !st.isGone(uint32(i)) {
			key[int32(i)] = body.side.Key
			byObj[body.side.Key]++
			geom[body.side.Key] = body.side.ObjectSize
		}
	}
	if len(byObj) != 2 || len(bodies) != len(ids[0])+len(ids[1]) {
		t.Fatalf("only one remote object at apply boundary: %v", byObj)
	}
	base := b4Opts()
	base.Repack, base.GC, base.RecompressRaw, base.Placement = true, true, false, false
	cfg := base
	cfg.MaxSourcePacks = 0
	var wide MaintReport
	all := s.maintSelectPacks(ep, live.liveSet(), nil, cfg, &wide)
	group := map[string][]packUsage{}
	for _, u := range all {
		if k := key[u.idx]; k != "" {
			group[k] = append(group[k], u)
		}
	}
	if len(group) != 2 || wide.RemoteCleanObjects != 2 {
		t.Fatalf("both genuine cohorts must qualify: %+v", wide)
	}
	needs := len(ids[0])
	for _, limit := range []int{1, needs} {
		opt := base
		opt.MaxSourcePacks = limit
		var rep MaintReport
		ranked := s.maintSelectPacks(ep, live.liveSet(), nil, opt, &rep)
		have := map[string]int{}
		for _, u := range ranked {
			have[key[u.idx]]++
		}
		if len(ranked) != limit || rep.SpaceDeferred != 0 {
			t.Fatalf("count-control was confounded by a different budget: %+v", rep)
		}
		stockRelease, whole := int64(0), int64(0)
		for name, n := range byObj {
			if have[name] == n {
				stockRelease += geom[name]
			}
			if len(group[name]) == n && n <= limit {
				var space MaintReport
				if len(s.maintFitSpace(slices.Clone(group[name]), &space)) == n {
					whole = max(whole, geom[name])
				}
			}
		}
		t.Logf("MA5018 limit=%d stock_members=%v stock_release_bound=%d complete_group_bound=%d source_sizes=%v", limit, have, stockRelease, whole, sizes)
		if limit == 1 && whole != 0 {
			t.Fatal("tiny guard would not exercise member-progress fallback")
		}
	}
	var biggestGroup int64
	lowestMember := int64(math.MaxInt64)
	sourcePrice := map[string]int64{}
	for name, members := range group {
		for _, m := range members {
			if m.fullyDead() || m.Size <= 0 {
				t.Fatalf("byte budget needs real positive-cost survivors: %+v", m)
			}
			sourcePrice[name] += m.Size // exact price used by selectMaintRewriteBytes
			lowestMember = min(lowestMember, m.Size)
		}
		biggestGroup = max(biggestGroup, sourcePrice[name])
	}
	for _, budget := range []int64{lowestMember, biggestGroup} {
		opt := base
		opt.MaxSourcePacks, opt.MaxRewriteBytes = 0, budget
		var rep MaintReport
		ranked := s.maintSelectPacks(ep, live.liveSet(), nil, opt, &rep)
		have := map[string]int{}
		for _, u := range ranked {
			have[key[u.idx]]++
		}
		if len(ranked) == 0 || rep.SpaceDeferred != 0 || rep.RewriteSourceBytes > budget {
			t.Fatalf("byte-budget comparison violated existing guards: %+v", rep)
		}
		var stockRelease, whole int64
		for name, n := range byObj {
			if have[name] == n {
				stockRelease += geom[name]
			}
			if len(group[name]) == n && sourcePrice[name] <= budget {
				var space MaintReport
				if len(s.maintFitSpace(slices.Clone(group[name]), &space)) == n {
					whole = max(whole, geom[name])
				}
			}
		}
		if budget == lowestMember && whole != 0 {
			t.Fatal("byte budget must have a member-only progress control")
		}
		t.Logf("MA5018 byte_budget=%d stock_members=%v actual_source_price=%d stock_release_bound=%d complete_group_bound=%d", budget, have, rep.RewriteSourceBytes, stockRelease, whole)
	}
	base.MaxSourcePacks = needs
	mr, e := s.maintainOnline(context.Background(), base)
	mustOK(t, e)
	cr, e := s.remoteCollect(0, true)
	mustOK(t, e)
	remaining := df38PayloadKeys(t, dir)
	removed := 0
	for key := range remoteKeys {
		if !slices.Contains(remaining, key) {
			removed++
		}
	}
	if mr.PacksRetired != needs || removed > 1 {
		t.Fatalf("unexpected actual collection: retired=%d removed=%d", mr.PacksRetired, removed)
	}
	t.Logf("MA5018 stock apply retired=%d writer_bytes=%d original_objects_deleted=%d reported_deleted=%d provider_remaining=%d", mr.PacksRetired, mr.BytesWritten, removed, len(cr.Deleted), len(remaining))
	mustOK(t, s.Close())
	closeRemoteStore(dir)
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	server, signer := newTestServerAndSignerFor(t, s)
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	for _, k := range slices.Sorted(maps.Keys(want)) {
		resp := doSignedRequest(t, httpServer.Client(), httpServer.URL, signer, http.MethodGet, "/b/"+k, nil, nil)
		got, e := io.ReadAll(resp.Body)
		resp.Body.Close()
		mustOK(t, e)
		if resp.StatusCode != http.StatusOK || !bytes.Equal(got, want[k]) {
			t.Fatalf("reopened signed body differs: %s", k)
		}
	}
	t.Logf("MA5018 exact signed bodies=%d", len(want))
}
