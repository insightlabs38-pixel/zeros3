package main

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// DF118: remote physical lifecycle. Every test uses the in-process DF22
// remote (disposable loopback endpoint) and its test credentials.

// df118Backdate sets the mtime of every cold-tier sidecar and stub to t, as if
// the offload had happened then.
func df118Backdate(t *testing.T, dir string, at time.Time) {
	t.Helper()
	ents, err := os.ReadDir(tierPackDir(dir, tierCold))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		if err := os.Chtimes(filepath.Join(tierPackDir(dir, tierCold), e.Name()), at, at); err != nil {
			t.Fatal(err)
		}
	}
}

// TestDF118RetireGraceFromRetirement: a stub retired now keeps its object for
// the grace measured from the retirement, however long ago the object was
// offloaded. The rename that retires a sidecar keeps the offload's mtime, so
// collect would otherwise read an old retirement and delete the object of a
// stub that readers opened moments ago.
func TestDF118RetireGraceFromRetirement(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df118/grace", 6, 0)
	before := df38PayloadKeys(t, dir)
	const grace = 1500 * time.Millisecond
	time.Sleep(2 * grace) // every object's LastModified is older than grace
	df118Backdate(t, dir, time.Now().Add(-time.Hour))
	df38Churn(t, dir, bodies, 2)
	retired, _ := filepath.Glob(filepath.Join(tierPackDir(dir, tierCold), "*"+remoteRetiredSuffix))
	if len(retired) == 0 {
		t.Fatal("churn retired no sidecar")
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := s.remoteCollect(grace, true)
	s.Close()
	if err != nil || len(rep.Deleted) != 0 || rep.Kept != len(retired) {
		t.Fatalf("collect right after retirement: deleted %v kept %d (retired %d) err %v; want everything kept for the grace", rep.Deleted, rep.Kept, len(retired), err)
	}
	time.Sleep(2 * grace)
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	rep, err = s.remoteCollect(grace, true)
	s.Close()
	if err != nil || len(rep.Deleted) != len(retired) {
		t.Fatalf("collect after the grace: deleted %v err %v; want %d", rep.Deleted, err, len(retired))
	}
	if after := df38PayloadKeys(t, dir); len(after) != len(before)-len(retired) {
		t.Fatalf("objects %d -> %d, retired %d", len(before), len(after), len(retired))
	}
	df38Read(t, dir, bodies)
}

// df118Prices are illustrative list-price shapes (F36's scenarios), not
// provider claims: in-region standard storage (reads free) and an
// instant-retrieval archive class with internet-free retrieval.
var (
	df118Standard = &remoteCleaning{StorageGBMonth: 0.023, GetPer1000: 0.0004, PutPer1000: 0.005}
	df118Archive  = &remoteCleaning{StorageGBMonth: 0.004, ReadGB: 0.03, GetPer1000: 0.01, PutPer1000: 0.02, MinStorageDays: 90}
)

// TestDF118CleanRule checks the cost rule against F36's derived break-even
// live fractions (4 MB object, 26 weeks old): about 0.08 on the archive
// class, near 1 where reads are free; and the minimum duration and the
// request term for young and small objects.
func TestDF118CleanRule(t *testing.T) {
	const mb4 = 4_000_000
	w26 := 26 * 7 * 24 * time.Hour
	for _, c := range []struct {
		name string
		c    *remoteCleaning
		size int64
		live float64
		age  time.Duration
		want bool
	}{
		{"archive-0.07", df118Archive, mb4, 0.07, w26, true},
		{"archive-0.09", df118Archive, mb4, 0.09, w26, false},
		{"archive-young", df118Archive, mb4, 0.01, 7 * 24 * time.Hour, false}, // forfeits 11.9 weeks of minimum duration
		{"archive-small", df118Archive, 100_000, 0, w26, false},               // requests cost more than 0.1 MB for 26 weeks
		{"standard-0.95", df118Standard, mb4, 0.95, w26, true},
		{"standard-0.999", df118Standard, mb4, 0.999, w26, false},
		{"standard-unknown-age", df118Standard, mb4, 0.3, 0, true}, // one week earned
		{"standard-unknown-age-half", df118Standard, mb4, 0.5, 0, false},
		{"live", df118Standard, mb4, 1, w26, false},
		{"none", nil, mb4, 0, w26, false},
	} {
		if got := c.c.clean(c.size, int64(c.live*float64(c.size)), c.age); got != c.want {
			t.Errorf("%s: clean = %v, want %v", c.name, got, c.want)
		}
	}
	for _, bad := range []remoteCleaning{{}, {StorageGBMonth: -1}, {StorageGBMonth: 1, ReadGB: math.NaN()}, {StorageGBMonth: 1, MinStorageDays: 4000}} {
		if bad.validate() == nil {
			t.Errorf("%+v validated", bad)
		}
	}
}

// df118PairStore writes pairs of 1.2 MB keys: a%02d first, then b%02d sharing
// its leading share fraction, and moves every pack cold. Deleting the a keys
// (df118DeleteA) leaves each a pack about share live.
func df118PairStore(t *testing.T, pairs int, share float64) (string, map[string][]byte) {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(118, uint64(share*100)))
	bodies := map[string][]byte{}
	const size = 1_200_000
	for i := range pairs {
		a, b := make([]byte, size), make([]byte, size)
		for k := range a {
			a[k], b[k] = byte(rng.IntN(256)), byte(rng.IntN(256))
		}
		copy(b, a[:int(share*size)])
		for _, kv := range []struct {
			k string
			v []byte
		}{{fmt.Sprintf("a%02d", i), a}, {fmt.Sprintf("b%02d", i), b}} {
			if _, err := s.PutObject("b", kv.k, kv.v, "application/octet-stream", nil); err != nil {
				t.Fatal(err)
			}
			bodies[kv.k] = kv.v
		}
	}
	mustOK(t, s.Close())
	if authCommitHook != nil && !g1Exempt.Load() {
		if _, err := compactStore(dir, authCompactOpts()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	return dir, bodies
}

// df118DeleteA deletes every a key, prunes old versions and collects locally.
func df118DeleteA(t *testing.T, dir string, bodies map[string][]byte) {
	t.Helper()
	s, err := OpenStore(dir)
	mustOK(t, err)
	for key := range bodies {
		if strings.HasPrefix(key, "a") {
			mustOK(t, s.DeleteObject("b", key))
			delete(bodies, key)
		}
	}
	s.Close()
	zero := 0
	if _, err := pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &zero}, true); err != nil {
		t.Fatal(err)
	}
	if _, err := gcCollect(dir, true); err != nil {
		t.Fatal(err)
	}
}

// TestDF118EconomicCleaner: remote objects whose packs are partially live
// (F33's case: no member pack ever wholly dies). The fixed threshold cleans a
// quarter-live object (and, through the DF72 raw screen, the incompressible
// three-quarter-live one); the cost rule leaves it under archive prices (reading
// the live bytes back costs more than storing the dead ones) and cleans it,
// and also a three-quarter-live one the threshold leaves, where reads are free.
// Every case reads back exactly and verifies deep.
func TestDF118EconomicCleaner(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts which remote objects are rewritten
	r := newDF22Remote(t)
	oldGrace := remoteGrace
	remoteGrace = 0
	t.Cleanup(func() { remoteGrace = oldGrace })
	for _, c := range []struct {
		name    string
		prices  *remoteCleaning
		share   float64 // live share of the a packs after the deletes
		cleaned bool
	}{
		{"fixed-quarter", nil, 0.25, true},
		{"fixed-threequarter", nil, 0.75, true}, // the DF72 raw screen rewrites it: its gain counts the dead quarter
		{"archive-quarter", df118Archive, 0.25, false},
		{"standard-quarter", df118Standard, 0.25, true},
		{"standard-threequarter", df118Standard, 0.75, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, bodies := df118PairStore(t, 4, c.share)
			df22Init(t, dir, r, "df118/econ/"+c.name)
			if c.prices != nil {
				cfg, err := readRemoteConfig(dir)
				mustOK(t, err)
				cfg.Cleaning = c.prices
				mustOK(t, RemoteInit(dir, cfg))
			}
			mustOK(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Tier: "cold"}, {Scope: "history", Bucket: "b", Tier: "cold"}}}))
			s, err := OpenStore(dir)
			mustOK(t, err)
			off := DefaultRemoteOffloadOptions()
			off.Apply = true
			orep, err := s.remoteOffload(off)
			s.Close()
			if err != nil || orep.Objects == 0 {
				t.Fatalf("offload: %+v %v", orep, err)
			}
			before := df38PayloadKeys(t, dir)
			df118DeleteA(t, dir, bodies)
			// The objects are taken as offloaded 26 weeks ago: a young object
			// earns a week, less than a rewrite's requests (TestDF118CleanRule).
			df118Backdate(t, dir, time.Now().Add(-26*7*24*time.Hour))
			s, err = openStoreWith(dir, true, true, true)
			mustOK(t, err)
			if os.Getenv("DF118_DEBUG") != "" {
				st := s.packSnap()
				rr, _ := s.computeReachabilityObserved(false, nil)
				for _, u := range s.packUsages(rr.live()) {
					t.Logf("pack %s %s stub=%v size %d live %d/%d recs util %.2f", u.Tier, u.ID[:8], remoteBodyAt(st.packs[u.idx].path) != nil, u.Size, u.LiveRecords, u.Records, u.Utilization)
				}
			}
			opt := defaultMaintOptions()
			opt.Placement, opt.Wait = true, time.Minute
			reps := df31Converge(t, s, opt, 10)
			chosen := 0
			for _, rep := range reps {
				if os.Getenv("DF118_DEBUG") != "" {
					t.Logf("pass: cand %d written %d raw %d declined %d placement %+v offload %+v collect %+v", rep.CandidatePacks, rep.PacksWritten, rep.RawCandidateBytes, rep.RawDeclined, *rep.Placement, rep.Placement.Offload, rep.Placement.Collect)
				}
				chosen += rep.RemoteCleanObjects
			}
			s.Close()
			after := df38PayloadKeys(t, dir)
			changed := !slices.Equal(before, after)
			t.Logf("objects %d -> %d (changed %v); cost rule chose %d", len(before), len(after), changed, chosen)
			if changed != c.cleaned || c.prices == nil && chosen != 0 || c.prices != nil && (chosen > 0) != c.cleaned {
				t.Fatalf("cleaned %v (chosen %d), want %v", changed, chosen, c.cleaned)
			}
			df38Read(t, dir, bodies)
			s, err = OpenStore(dir)
			mustOK(t, err)
			defer s.Close()
			if res, err := s.Verify(true); err != nil || !res.OK() {
				t.Fatalf("deep verify: %v %+v", err, res.Issues)
			}
		})
	}
}

// df118Age moves every cold-tier file's time back by d (packs, stubs,
// sidecars): the offload hold and the cost rule read ages from them.
func df118Age(t *testing.T, dir string, d time.Duration) {
	t.Helper()
	ents, err := os.ReadDir(tierPackDir(dir, tierCold))
	mustOK(t, err)
	for _, e := range ents {
		fi, err := e.Info()
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		at := fi.ModTime().Add(-d)
		mustOK(t, os.Chtimes(filepath.Join(tierPackDir(dir, tierCold), e.Name()), at, at))
	}
}

// TestDF118OnlineBundleHold: small cold packs that online passes seal one at
// a time stay local while they gather, the idle runner is woken when the
// oldest falls due, and then one bundle carries them all. Every body reads
// back exactly from the bundle and deep verify is clean.
func TestDF118OnlineBundleHold(t *testing.T) {
	g1CDCSpecific(t, "layout") // counts the packs each pass seals and offloads
	r := newDF22Remote(t)
	if remoteBundleHold != 24*time.Hour {
		t.Fatalf("remoteBundleHold %v", remoteBundleHold)
	}
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.Close())
	df22Init(t, dir, r, "df118/hold")
	mustOK(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Tier: "cold"}, {Scope: "history", Bucket: "b", Tier: "cold"}}}))
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer func() { s.Close() }()
	opt := defaultMaintOptions()
	opt.Placement, opt.Wait = true, time.Minute
	rng := rand.New(rand.NewPCG(118, 7))
	bodies := map[string][]byte{}
	const passes = 6
	for p := range passes {
		for k := range 3 {
			body := make([]byte, 40_000)
			for i := range body {
				body[i] = byte(rng.IntN(256))
			}
			key := fmt.Sprintf("p%d-%d", p, k)
			_, err := s.PutObject("b", key, body, "application/octet-stream", nil)
			mustOK(t, err)
			bodies[key] = body
		}
		s.sealSegments()
		for range 2 { // the first places the sealed pack cold, the second would offload it
			rep, err := s.maintainOnline(context.Background(), opt)
			mustOK(t, err)
			if o := rep.Placement.Offload; o != nil && o.Objects > 0 {
				t.Fatalf("pass %d offloaded %d objects of small packs before the hold", p, o.Objects)
			}
		}
		df118Age(t, dir, time.Hour)
	}
	if keys := df38PayloadKeys(t, dir); len(keys) != 0 {
		t.Fatalf("remote objects while held: %v", keys)
	}
	_, cold, _ := df31Census(s)
	if cold < passes {
		t.Fatalf("%d local cold packs, want at least %d held", cold, passes)
	}
	// A quiet pass records when the oldest held pack falls due.
	rep, err := s.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	if !rep.foundNothing() {
		t.Fatalf("quiet pass found work: %+v", rep)
	}
	_, wake := s.offloadCandidates()
	if k := s.maintIdleAt.Load(); k == nil || k.due.IsZero() || !k.due.Equal(wake) {
		t.Fatalf("idle key %+v, want due %v", k, wake)
	}
	if d := time.Until(wake); d <= 0 || d > remoteBundleHold-time.Duration(passes-1)*time.Hour {
		t.Fatalf("wake in %v", d)
	}
	df118Age(t, dir, remoteBundleHold)
	rep, err = s.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	o := rep.Placement.Offload
	if o == nil || o.Objects != 1 || o.Bundles != 1 || o.Packs < passes || o.HeldPacks != 0 {
		t.Fatalf("offload after the hold: %+v", o)
	}
	if keys := df38PayloadKeys(t, dir); len(keys) != 1 || !strings.HasPrefix(keys[0], "bundles/") {
		t.Fatalf("remote objects: %v", keys)
	}
	s.Close()
	df38Read(t, dir, bodies)
	s, err = OpenStore(dir)
	mustOK(t, err)
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %+v", err, res.Issues)
	}
}

// TestDF118HoldSmallGroups: only the last group, still gathering, is held,
// and only while it is small, below the target and young.
func TestDF118HoldSmallGroups(t *testing.T) {
	s := &Store{root: t.TempDir()}
	opt := DefaultRemoteOffloadOptions()
	now := time.Now()
	m := func(size int64, age time.Duration) offloadMember {
		return offloadMember{info: packInfo{size: size}, mod: now.Add(-age)}
	}
	full := []offloadMember{m(4<<20, 3*time.Hour), m(3<<20, 2*time.Hour)}
	for _, c := range []struct {
		name   string
		groups [][]offloadMember
		held   int
	}{
		{"open", [][]offloadMember{full, {m(100_000, time.Hour), m(200_000, 0)}}, 2},
		{"old", [][]offloadMember{{m(100_000, 25*time.Hour), m(200_000, 0)}}, 0},
		{"large-member", [][]offloadMember{{m(100_000, time.Hour), m(2<<20, 0)}}, 0},
		{"full", [][]offloadMember{{m(5<<20, time.Hour), m(3<<20, 0)}}, 0},
		{"closed-only", [][]offloadMember{full}, 0},
	} {
		var rep RemoteOffloadReport
		n := len(c.groups)
		got := s.holdSmallGroups(slices.Clone(c.groups), opt, now, &rep)
		if rep.HeldPacks != c.held || len(got) != n-btoi(c.held > 0) {
			t.Errorf("%s: held %d packs, %d of %d groups left; want %d held", c.name, rep.HeldPacks, len(got), n, c.held)
		}
	}
}
