package main

import (
	"bytes"
	"cmp"
	"encoding/hex"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// df117Oracle is the exact tier assignment, computed slowly and independently of the reachability scan and the
// live graph: every root (current, retained history, snapshot entries, multipart parts) is resolved through the
// policy, and its full closure -- the manifest's chunks, or, when an authority record serves the object, that
// record's own chunks and every base's, recursively, plus the representation root's closure of its manifest UUID
// -- gets the root's requested tier. A chunk's tier is the hottest any root requests; mask is every request.
func df117Oracle(t *testing.T, s *Store) map[[32]byte]chunkWant {
	t.Helper()
	pol, err := loadTierPolicy(s.root)
	mustOK(t, err)
	rs := pol.resolver()
	out := map[[32]byte]chunkWant{}
	fold := func(tr tier, refs []chunkRef) {
		for _, c := range refs {
			sum, err := decodeHexSHA256(c.SHA256)
			mustOK(t, err)
			w, ok := out[sum]
			if !ok {
				w.t = tr
			}
			w.t, w.mask = min(w.t, tr), w.mask|1<<tr
			out[sum] = w
		}
	}
	var body func(tr tier, sha [32]byte, depth int)
	body = func(tr tier, sha [32]byte, depth int) {
		if depth > authHardDepth+1 {
			t.Fatalf("oracle: record %x too deep", sha[:6])
		}
		rec, err := s.authLoad(sha)
		mustOK(t, err)
		if rec == nil {
			t.Fatalf("oracle: record %x missing", sha[:6])
		}
		own, err := s.authOwnChunks(rec)
		mustOK(t, err)
		fold(tr, own)
		for _, b := range rec.Bases {
			body(tr, b.SHA, depth+1)
		}
	}
	root := func(sc rootScope, bucket, key, uuid string, msha [32]byte) {
		tr := rs.resolve(sc, bucket, key)
		data, err := s.loadManifestBytes(uuid, msha)
		mustOK(t, err)
		var m manifestV1
		mustOK(t, unmarshalManifest(data, &m))
		obj, err := decodeHexSHA256(m.ObjectSHA256)
		mustOK(t, err)
		if rec, err := s.authLoad(obj); err == nil && rec != nil {
			body(tr, obj, 1)
		} else {
			mustOK(t, err)
			fold(tr, m.Chunks)
		}
		if rr, err := s.loadRepRoot(uuid); err == nil {
			cl, err := s.repClosureOf(rr)
			mustOK(t, err)
			fold(tr, cl.chunks)
		}
	}
	cur, err := s.snapshotNamespace()
	mustOK(t, err)
	for _, o := range cur {
		root(scopeCurrent, o.bucket, o.key, o.entry.manifestUUID, o.entry.manifestSHA256)
	}
	hist, err := s.snapshotHistory()
	mustOK(t, err)
	for _, o := range hist {
		root(scopeHistory, o.bucket, o.key, o.entry.manifestUUID, o.entry.manifestSHA256)
	}
	snaps, issues := s.scanSnapshots()
	if len(issues) > 0 {
		t.Fatalf("oracle: snapshot issues %v", issues)
	}
	for _, sn := range snaps {
		for _, e := range sn.Entries {
			sum, err := decodeHexSHA256(e.ManifestSHA256)
			mustOK(t, err)
			root(scopeSnapshot, sn.SourceBucket, e.Key, e.ManifestUUID, sum)
		}
	}
	s.mu.Lock()
	ups := s.reachUploadsLocked()
	s.mu.Unlock()
	for _, up := range ups {
		for _, p := range up.parts {
			fold(rs.resolve(scopeMultipart, up.bucket, up.key), p.chunks)
		}
	}
	return out
}

// df117Observed is the incumbent full-scan observer's target map, keyed by digest.
func df117Observed(t *testing.T, s *Store) map[[32]byte]chunkWant {
	t.Helper()
	pol, err := loadTierPolicy(s.root)
	mustOK(t, err)
	tg := &tierTargets{want: map[string]chunkWant{}}
	_, err = s.computeReachabilityObserved(false, tg.observer(pol.resolver()))
	mustOK(t, err)
	out := make(map[[32]byte]chunkWant, len(tg.want))
	for hx, w := range tg.want {
		sum, err := decodeHexSHA256(hx)
		mustOK(t, err)
		out[sum] = w
	}
	return out
}

// df117Diff lists the chunks whose effective tier (and, with masks, requested set) differ.
func df117Diff(want, got map[[32]byte]chunkWant, masks bool) []string {
	var d []string
	for _, k := range slices.SortedFunc(maps.Keys(want), func(a, b [32]byte) int { return slices.Compare(a[:], b[:]) }) {
		w, g := want[k], got[k]
		if _, ok := got[k]; !ok || w.t != g.t || masks && w.mask != g.mask {
			d = append(d, fmt.Sprintf("%s want %v/%03b got %v/%03b", hex.EncodeToString(k[:4]), w.t, w.mask, g.t, g.mask))
		}
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			d = append(d, fmt.Sprintf("%s extra", hex.EncodeToString(k[:4])))
		}
	}
	return d
}

// A delta base pin served by a current object that policy sends cold (bucket "a") is also the base of current
// objects in a hot bucket ("z"); the hot objects need its pieces hot.
func TestDF117SharedAuthorityBaseTier(t *testing.T) {
	s, dir := df48Store(t)
	defer func() { s.Close() }()
	mustOK(t, s.CreateBucket("a"))
	mustOK(t, s.CreateBucket("z"))
	mustOK(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "a", Tier: "cold"}}}))
	base := b4Body(117, 64<<10)
	put := func(b, k string, data []byte) {
		_, err := s.PutObject(b, k, data, "application/octet-stream", nil)
		mustOK(t, err)
	}
	put("a", "base", base)
	for i := range 3 {
		v := slices.Clone(base)
		v[200+i] ^= 0x33
		v = append(v, byte(i))
		put("z", fmt.Sprintf("v%d", i), v)
		df82Delta(t, s, base, v)
	}
	want := df117Oracle(t, s)
	if d := df117Diff(want, df117Observed(t, s), false); len(d) > 0 {
		t.Errorf("observer tiers differ from the oracle on %d chunks: %v", len(d), d[:min(len(d), 6)])
	}
}

// df117Mark is one placement pass's mark (as maintainPass runs it), with during run after T0 (transient roots).
func df117Mark(t *testing.T, s *Store, reuse bool, during func()) (*tierTargets, reachabilityResult, MaintReport) {
	t.Helper()
	s.maintMu.Lock()
	defer s.maintMu.Unlock()
	ep, err := s.maintBegin()
	mustOK(t, err)
	defer s.maintEnd(ep)
	if during != nil {
		during()
	}
	jEnd, _ := s.journalEnd()
	mans, parts, err := s.journalRoots(ep.jOff, jEnd, ep.jSeq)
	mustOK(t, err)
	opt := defaultMaintOptions()
	opt.reuse, opt.Placement = reuse, true
	rep := MaintReport{Placement: &PlacementReport{}}
	tg, _ := s.maintPlacementTargets(rep.Placement)
	if tg == nil {
		t.Fatalf("placement targets: %s", rep.Placement.PolicyError)
	}
	rr, err := s.markLive(ep, &maintMark{ep: ep, mans: mans, parts: parts, jEnd: jEnd}, opt, tg, &rep)
	mustOK(t, err)
	if rr.OK() {
		s.maintPackUsages(s.packSnap(), rr.liveSet())
	}
	return tg, rr, rep
}

// df117Targets lists every live chunk the targets name, at its effective tier.
func df117Targets(t *testing.T, tg *tierTargets) map[[32]byte]chunkWant {
	t.Helper()
	out := map[[32]byte]chunkWant{}
	if g := tg.g; g != nil {
		for i := range g.chunks.keys {
			if g.chunks.cnt[i] > 0 {
				out[g.chunks.keys[i]], _ = tg.of(g.chunks.keys[i])
			}
		}
		for sum := range tg.tr {
			out[sum], _ = tg.of(sum)
		}
		return out
	}
	for hx, w := range tg.want {
		sum, err := decodeHexSHA256(hx)
		mustOK(t, err)
		out[sum] = chunkWant{t: w.t}
	}
	return out
}

// Over a chronological history with authority records (fan-in on a shared base pin, chains, replacement,
// retirement, orphans), representation roots, snapshots, multipart, deletes, prune, overwrites that move versions
// from current to history, transient roots written after T0, a policy change and a reopen, every placement mark's
// tier targets equal the slow oracle's; scheduled marks advance the graph by delta, explicit marks audit it.
func TestDF117GraphTiersMatchOracle(t *testing.T) {
	df49Verify(t)
	df117VerifyClasses(t)
	s, dir := df48Store(t)
	defer func() { s.Close() }()
	s.setRepMode(repModeShadow)
	for _, b := range []string{"a", "z"} {
		mustOK(t, s.CreateBucket(b))
	}
	policy := func(rules ...tierPolicyRule) { mustOK(t, saveTierPolicy(dir, tierPolicy{rules: rules})) }
	policy(tierPolicyRule{Scope: "current", Bucket: "a", Tier: "cold"}, tierPolicyRule{Scope: "history", Bucket: "b", Prefix: "fam1", Tier: "hot"},
		tierPolicyRule{Scope: "multipart", Bucket: "c", Tier: "warm"}, tierPolicyRule{Scope: "current", Bucket: "c", Prefix: "s0", Tier: "warm"})
	put := func(b, k string, data []byte) {
		_, err := s.PutObject(b, k, data, "application/octet-stream", nil)
		mustOK(t, err)
	}
	for f := range 3 {
		for v := range 3 {
			put("b", fmt.Sprintf("fam%d", f), df82Version(f, v))
		}
	}
	for i := range 8 {
		put("c", fmt.Sprintf("s%03d", i), b4Body(i, 300+37*i))
	}
	base := b4Body(4242, 6000)
	variant := func(i int) []byte {
		b := slices.Clone(base)
		b[100+i] ^= 0x5a
		return append(b, byte(i))
	}
	var snaps []string
	snap := func(bucket string) {
		entries, err := s.captureSnapshotEntries(bucket, "")
		mustOK(t, err)
		id := newUUIDv7()
		mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
			CreatedAt: time.Now().UTC(), SourceBucket: bucket, Entries: entries}))
		snaps = append(snaps, id)
	}
	head := func(b, k string) manifestV1 {
		e, _, err := s.HeadObject(b, k)
		mustOK(t, err)
		m, _, err := s.readManifestSHA(e.manifestUUID, e.manifestSHA256)
		mustOK(t, err)
		return m
	}
	var upload string
	var during func()
	steps := []struct {
		name    string
		do      func()
		rebuild bool
	}{
		{"none", func() {}, true},
		{"migrate", func() {
			_, err := s.AuthorityMigrate(AuthPolicy{MinSaving: 0.01, MaxDepth: 2, Apply: true, AllowRep: true, AllowDelta: true, Order: "oldest"})
			mustOK(t, err)
		}, false},
		{"shared-base", func() { // the base pin serves a cold current object in "a" and hot dependents in "z"
			put("a", "base", base)
			for i := range 4 {
				put("z", fmt.Sprintf("v%02d", i), variant(i))
				df82Delta(t, s, base, variant(i))
			}
		}, false},
		{"chain", func() {
			df82Delta(t, s, variant(3), variant(4))
			df82Delta(t, s, variant(4), variant(5))
			put("a", "v04", variant(4))
			put("c", "v05", variant(5))
		}, false},
		{"reps", func() {
			for i := range 3 {
				put("b", fmt.Sprintf("db%d", i), repTestSQLite(40+i, 4096, int64(i)))
			}
		}, false},
		{"overwrite", func() { // current -> history: hot -> cold (fam1: hot history); a rep root moves too
			for f := range 3 {
				put("b", fmt.Sprintf("fam%d", f), df82Version(f, 5))
			}
			put("b", "db0", repTestSQLiteUpdate(repTestSQLite(40, 4096, 0), 4096, []int{2, 5}, 99))
			put("z", "v00", variant(20))
		}, false},
		{"snapshot", func() { snap("z"); snap("b") }, false},
		{"delete-served", func() { // the snapshot keeps them warm
			for i := 1; i < 3; i++ {
				mustOK(t, s.DeleteObject("z", fmt.Sprintf("v%02d", i)))
			}
		}, false},
		{"retire-root", func() { mustOK(t, s.retireRepRoot(head("b", "db1").ManifestUUID)) }, false},
		{"replace", func() { mustOK(t, s.AuthorityRevert(sha256Sum(variant(4)))) }, false},
		{"multipart-part", func() {
			id, err := s.CreateMultipartUpload("c", "mp", "application/octet-stream", nil)
			mustOK(t, err)
			upload = id
			_, err = s.UploadPart("c", "mp", id, 1, b4Body(77, 6<<20))
			mustOK(t, err)
		}, false},
		{"multipart-complete", func() {
			_, err := s.UploadPart("c", "mp", upload, 2, b4Body(78, 1<<20))
			mustOK(t, err)
			parts := []completedPart{}
			for _, p := range s.uploads[upload].parts {
				parts = append(parts, completedPart{PartNumber: p.partNumber, ETag: p.etag})
			}
			slices.SortFunc(parts, func(a, b completedPart) int { return cmp.Compare(a.PartNumber, b.PartNumber) })
			_, _, err = s.CompleteMultipartUpload("c", "mp", upload, parts)
			mustOK(t, err)
		}, false},
		{"transient", func() { // written after T0: the mark's transient roots, hot
			during = func() {
				put("a", "late-cold", b4Body(901, 5000))
				put("z", "late", variant(3)) // a body the graph counts, reached again by a transient root
				put("c", "s0-late", b4Body(902, 400))
				put("b", "db-late", repTestSQLite(60, 4096, 9)) // a representation root of a transient root
			}
		}, false},
		{"snapshot-drop", func() { mustOK(t, s.deleteSnapshot(snaps[0])); snaps = snaps[1:] }, false},
		{"prune", func() {
			one := 1
			res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &one})
			mustOK(t, err)
			mustOK(t, s.ApplyHistoryPrune(&res))
		}, false},
		{"policy", func() {
			policy(tierPolicyRule{Scope: "history", Tier: "warm"}, tierPolicyRule{Scope: "current", Bucket: "z", Tier: "cold"},
				tierPolicyRule{Scope: "snapshot", Bucket: "b", Tier: "hot"})
		}, true},
		{"overwrite2", func() {
			put("z", "v03", variant(30))
			put("b", "fam0", df82Version(0, 7))
		}, false},
		{"reopen", func() {
			mustOK(t, s.Close())
			var err error
			s, err = openStoreWith(dir, true, true, true)
			mustOK(t, err)
			s.setRepMode(repModeShadow)
		}, true},
		{"after-reopen", func() { put("a", "base", variant(50)) }, false},
	}
	deltas, sharedHot := 0, false
	for _, st := range steps {
		during = nil
		st.do()
		for k := range 2 {
			tg, rr, rep := df117Mark(t, s, true, during)
			during = nil
			if !rr.OK() {
				t.Fatalf("%s: mark has issues: %+v", st.name, rr.Issues)
			}
			expect := "delta"
			if k == 0 && st.rebuild {
				expect = "rebuild"
			}
			if !strings.HasPrefix(rep.GraphMark, expect) {
				t.Fatalf("%s mark %d: graph %q, want %s", st.name, k, rep.GraphMark, expect)
			}
			if rep.GraphMark == "delta" {
				deltas++
				if tg.g == nil {
					t.Fatalf("%s: a delta mark did not serve the targets", st.name)
				}
			}
			want := df117Oracle(t, s)
			if d := df117Diff(want, df117Targets(t, tg), false); len(d) > 0 {
				t.Fatalf("%s mark %d (%s): %d chunks differ from the oracle: %v", st.name, k, rep.GraphMark, len(d), d[:min(len(d), 6)])
			}
			if st.name == "shared-base" {
				for _, r := range func() []authPiece { rec, _ := s.authLoad(sha256Sum(base)); return rec.Pieces }() {
					sharedHot = sharedHot || want[r.SHA].t == tierHot
				}
			}
		}
		tg, _, rep := df117Mark(t, s, false, nil)
		if rep.GraphMark != "audit" {
			t.Fatalf("%s: explicit mark %q", st.name, rep.GraphMark)
		}
		if d := df117Diff(df117Oracle(t, s), df117Targets(t, tg), false); len(d) > 0 {
			t.Fatalf("%s explicit: %d chunks differ from the oracle: %v", st.name, len(d), d[:min(len(d), 6)])
		}
	}
	// With every commit retired onto its own body (the authority lane), the fixture's objects never depend on the
	// shared base, so that premise is checked natively only; the oracle comparisons above hold in both.
	if deltas == 0 || !sharedHot && authCommitHook == nil || len(s.graph.reps) == 0 || len(s.graph.bodies) == 0 || s.graph.tiers == nil {
		t.Fatalf("not exercised: %d delta marks, shared base hot %v, %d reps, %d bodies", deltas, sharedHot, len(s.graph.reps), len(s.graph.bodies))
	}
	t.Logf("%d delta marks agreed with the oracle; %d live records, %d representation roots", deltas, len(s.graph.bodies), len(s.graph.reps))
}

// df117VerifyClasses makes every incremental pack class be compared with a fresh classification for the test.
func df117VerifyClasses(t *testing.T) {
	placeClassVerify = true
	placeClassMismatch.Store(0)
	placeClassDeltas.Store(0)
	t.Cleanup(func() {
		t.Logf("pack classes: %d incremental passes, verified against fresh classes", placeClassDeltas.Load())
		placeClassVerify = false
		if n := placeClassMismatch.Load(); n != 0 {
			t.Errorf("%d incremental pack classes differed from fresh ones", n)
		}
	})
}

// df117Placed lists the live chunks (oracle) that have no copy in their target tier; a hot target may be served
// by a loose chunk file.
func df117Placed(t *testing.T, s *Store, want map[[32]byte]chunkWant) (misplaced []string) {
	t.Helper()
	st := s.packSnap()
	var locs [8]packLoc
	for sum, w := range want {
		ok := false
		for _, loc := range st.appendLocs(locs[:0], sum) {
			ok = ok || loc.tier == w.t
		}
		if !ok && w.t == tierHot {
			_, err := os.Stat(s.chunkPath(sum))
			ok = err == nil
		}
		if !ok {
			var at []string
			for _, loc := range st.appendLocs(locs[:0], sum) {
				at = append(at, fmt.Sprintf("%v/%s/open=%v", loc.tier, st.packs[loc.pack].id[:6], st.packs[loc.pack].open))
			}
			if _, err := os.Stat(s.chunkPath(sum)); err == nil {
				at = append(at, "loose")
			}
			misplaced = append(misplaced, fmt.Sprintf("%x->%v at %v", sum[:4], w.t, at))
		}
	}
	return misplaced
}

// Online placement passes over a changing history converge every live chunk into its oracle tier, keep every
// current and retained version exact, and classify incrementally (each incremental class equals a fresh one).
func TestDF117PlacementLifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts the physical tier of every live CDC chunk (record pieces written loose stay loose)
	df49Verify(t)
	df117VerifyClasses(t)
	oldRot := segRotateMinBytes
	segRotateMinBytes = 1 // small history is rotated out of the active segment
	t.Cleanup(func() { segRotateMinBytes = oldRot })
	s, dir := df48Store(t)
	defer func() { s.Close() }()
	mustOK(t, s.CreateBucket("a"))
	mustOK(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "a", Tier: "cold"},
		{Scope: "history", Bucket: "b", Prefix: "k1", Tier: "warm"}}}))
	vers := map[string][][]byte{}
	put := func(b, k string, data []byte) {
		_, err := s.PutObject(b, k, data, "application/octet-stream", nil)
		mustOK(t, err)
		vers[b+"/"+k] = append(vers[b+"/"+k], data)
	}
	opt := defaultMaintOptions()
	opt.reuse, opt.Placement = true, true
	opt.MinMisplacedPercent = 0 // exact convergence is asserted (the share rule's deferral: TestDF117MisplacedShareDefers)
	passes, moved := 0, 0
	converge := func(name string) {
		for range 12 {
			rep, err := s.maintainOnline(t.Context(), opt)
			mustOK(t, err)
			passes++
			moved += rep.Placement.Packs
			if rep.Placement.MisplacedPacks == 0 && rep.Placement.PendingPacks == 0 && rep.Placement.SpaceDeferred == 0 {
				break
			}
		}
		// The quiet segment rotation needs a pass that saw the segment unchanged; close it to place the rest.
		if d := df117Placed(t, s, df117Oracle(t, s)); len(d) > 0 {
			s.sealSegments()
			for range 6 {
				rep, err := s.maintainOnline(t.Context(), opt)
				mustOK(t, err)
				passes++
				moved += rep.Placement.Packs
			}
		}
		if d := df117Placed(t, s, df117Oracle(t, s)); len(d) > 0 {
			t.Fatalf("%s: %d live chunks are not in their target tier: %v", name, len(d), d[:min(len(d), 6)])
		}
	}
	for round := range 4 {
		for i := range 12 {
			put("b", fmt.Sprintf("k%d", i%4), b4Body(1000*round+i, 20<<10+i*997))
			put("a", fmt.Sprintf("c%d", i%3), b4Body(5000+1000*round+i, 9<<10))
		}
		converge(fmt.Sprintf("round %d", round))
		for range 3 { // quiet passes: classes come from the cache
			_, err := s.maintainOnline(t.Context(), opt)
			mustOK(t, err)
		}
	}
	base := b4Body(4242, 64<<10)
	put("a", "base", base)
	for i := range 3 {
		v := slices.Clone(base)
		v[300+i] ^= 1
		put("b", fmt.Sprintf("v%d", i), v)
		df82Delta(t, s, base, v)
	}
	converge("shared base")
	entries, err := s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(),
		CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
	mustOK(t, s.DeleteObject("b", "k2"))
	zero := 0
	res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&res))
	converge("snapshot, delete, prune")
	mustOK(t, s.Close())
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	for k, vs := range vers {
		b, key, _ := strings.Cut(k, "/")
		_, got, err := s.GetObject(b, key)
		if b == "b" && key == "k2" {
			if err == nil {
				t.Fatalf("%s: deleted object readable", k)
			}
			continue
		}
		mustOK(t, err)
		if !bytes.Equal(got, vs[len(vs)-1]) {
			t.Fatalf("%s: current version differs", k)
		}
	}
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() {
		t.Fatalf("verify -deep: %+v", v.Issues)
	}
	if moved == 0 || placeClassDeltas.Load() == 0 {
		t.Fatalf("not exercised: %d packs placed, %d incremental classifications", moved, placeClassDeltas.Load())
	}
	t.Logf("%d passes placed %d packs", passes, moved)
}

// A placement pass over a tracked graph whose live chunk vanished abandons the graph, finds the damage by the full
// scan and places nothing; once the chunk is back the next pass rebuilds the graph with tiers and places again.
func TestDF117PlacementDamageFailsClosed(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // loose CDC chunks
	s, _ := df49LooseStore(t)
	defer s.Close()
	for i := range 10 {
		_, err := s.PutObject("c", fmt.Sprintf("l%02d", i%5), b4Body(i, 70<<10+i), "application/octet-stream", nil)
		mustOK(t, err)
	}
	opt := defaultMaintOptions()
	opt.reuse, opt.Placement = true, true
	for range 2 {
		_, err := s.maintainOnline(t.Context(), opt)
		mustOK(t, err)
	}
	g := s.graph
	if g == nil || g.tiers == nil || len(g.loose) == 0 {
		t.Fatal("fixture: no tracked graph with loose chunks")
	}
	sum := g.loose[0]
	data, err := os.ReadFile(s.chunkPath(sum))
	mustOK(t, err)
	mustOK(t, os.Remove(s.chunkPath(sum)))
	rep, err := s.maintainOnline(t.Context(), opt)
	mustOK(t, err)
	if rep.LiveSetOK || rep.Placement.Skipped == "" || rep.Placement.Packs != 0 || s.graph != nil && s.graph.tiers != nil && rep.GraphMark == "delta" {
		t.Fatalf("damaged pass: ok %v, placement %+v, graph %q", rep.LiveSetOK, rep.Placement, rep.GraphMark)
	}
	mustOK(t, os.WriteFile(s.chunkPath(sum), data, 0o644))
	for range 2 {
		rep, err = s.maintainOnline(t.Context(), opt)
		mustOK(t, err)
	}
	if !rep.LiveSetOK || rep.GraphMark != "delta" || s.graph.tiers == nil {
		t.Fatalf("after repair: ok %v, graph %q", rep.LiveSetOK, rep.GraphMark)
	}
	if d := df117Diff(df117Oracle(t, s), df117Targets(t, &tierTargets{g: s.graph}), false); len(d) > 0 {
		t.Fatalf("after repair: %d chunks differ from the oracle", len(d))
	}
}

// A placement store that writes less than DF37's rotation threshold: the DF85 quiet rule seals its active segment
// once a pass sees it unchanged, and the next pass places the history it held (before DF117 the segment kept the
// history hot, and its dead bytes, until it rolled).
func TestDF117QuietSegmentPlaced(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts the physical tier of every live CDC chunk (record pieces written loose stay loose)
	oldRot, oldMin := segRotateMinBytes, segMinSealBytes
	segRotateMinBytes, segMinSealBytes = math.MaxInt64, 256<<10 // DF37 never fires; a small segment counts as sealable
	t.Cleanup(func() { segRotateMinBytes, segMinSealBytes = oldRot, oldMin })
	s, _ := df48Store(t)
	defer s.Close()
	for v := range 4 {
		for k := range 6 {
			_, err := s.PutObject("b", fmt.Sprintf("k%d", k), b4Body(100*v+k, 40<<10), "application/octet-stream", nil)
			mustOK(t, err)
		}
	}
	opt := defaultMaintOptions()
	opt.reuse, opt.Placement = true, true
	opt.MinMisplacedPercent = 0 // exact convergence is asserted (the share rule's deferral: TestDF117MisplacedShareDefers)
	var rotated int64
	placed := 0
	for range 6 {
		rep, err := s.maintainOnline(t.Context(), opt)
		mustOK(t, err)
		rotated += rep.RotatedBytes
		placed += rep.Placement.Packs
		if rep.Placement.RotatedBytes != 0 {
			t.Fatalf("DF37 rotation fired below its threshold: %+v", rep.Placement)
		}
	}
	if rotated == 0 || placed == 0 {
		t.Fatalf("quiet segment: rotated %d bytes, placed %d packs", rotated, placed)
	}
	if d := df117Placed(t, s, df117Oracle(t, s)); len(d) > 0 {
		t.Fatalf("%d live chunks are not in their target tier: %v", len(d), d[:min(len(d), 6)])
	}
}

// The online misplaced share: a sealed pack whose misplaced live bytes are below MinMisplacedPercent of its live
// bytes is left (and reported) by a placement pass; at zero the same pack is placed.
func TestDF117MisplacedShareDefers(t *testing.T) {
	g1CDCSpecific(t, "layout") // sizes the misplaced share of a pack from its CDC records
	oldRot := segRotateMinBytes
	segRotateMinBytes = math.MaxInt64
	t.Cleanup(func() { segRotateMinBytes = oldRot })
	s, _ := df48Store(t)
	defer s.Close()
	for k := range 8 { // eight current objects, then one of them replaced: one eighth of the pack becomes history
		_, err := s.PutObject("b", fmt.Sprintf("k%d", k), b4Body(k, 32<<10), "application/octet-stream", nil)
		mustOK(t, err)
	}
	s.sealSegments()
	_, err := s.PutObject("b", "k0", b4Body(99, 32<<10), "application/octet-stream", nil)
	mustOK(t, err)
	opt := defaultMaintOptions()
	opt.reuse, opt.Placement = true, true
	if opt.MinMisplacedPercent != placeMinMisplacedPercent || placeMinMisplacedPercent != 25 {
		t.Fatalf("default share %d", opt.MinMisplacedPercent)
	}
	var below int
	var belowBytes int64
	for range 3 {
		rep, err := s.maintainOnline(t.Context(), opt)
		mustOK(t, err)
		if rep.Placement.Packs != 0 {
			t.Fatalf("a pack an eighth misplaced was placed under a 25%% share: %+v", rep.Placement)
		}
		below, belowBytes = rep.Placement.BelowMisplacedShare, rep.Placement.BelowMisplacedLogicalBytes
	}
	if below == 0 || belowBytes == 0 {
		t.Fatalf("deferral not reported: %d packs, %d bytes", below, belowBytes)
	}
	opt.MinMisplacedPercent = 0
	rep, err := s.maintainOnline(t.Context(), opt)
	mustOK(t, err)
	if rep.Placement.Packs == 0 {
		t.Fatalf("exact convergence placed nothing: %+v", rep.Placement)
	}
}
