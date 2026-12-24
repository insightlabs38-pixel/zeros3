package main

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestConsolidationDueSignedLifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout")
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "ma5000/full", 8, 0)
	old := df38PayloadKeys(t, dir)
	at := time.Now().UTC()
	s, e := OpenStore(dir)
	mustOK(t, e)
	compare := func(want bool) {
		t.Helper()
		a, b := s.stockMA5000CollectDue(at), s.remoteCollectDue(at)
		if a != want || b != want {
			t.Fatalf("old=%v new=%v want=%v", a, b, want)
		}
	}
	compare(true)
	s.remoteCollected = at.Add(-remoteGrace)
	compare(false) // all sidecars still have their genuine stubs
	s.remoteCollected = at.Add(-remoteGrace + time.Nanosecond)
	compare(false) // grace short-circuits the scan
	mustOK(t, s.Close())
	df38Churn(t, dir, bodies, 3)
	s, e = OpenStore(dir)
	mustOK(t, e)
	s.remoteCollected = at.Add(-remoteGrace)
	compare(true) // real retirement marker
	cr, e := s.remoteCollect(0, true)
	mustOK(t, e)
	if len(cr.Deleted) == 0 {
		t.Fatalf("managed loopback collector removed nothing: %+v", cr)
	}
	after := df38PayloadKeys(t, dir)
	if len(after) >= len(old) || slices.Equal(after, old) {
		t.Fatalf("provider object roster did not shrink")
	}
	compare(false) // markers consumed with zero grace and registry confirmed
	mustOK(t, s.Close())
	df38Read(t, dir, bodies)
	b4Verify(t, dir, bodies)
	t.Logf("MA5000 due states exact; signed bodies=%d provider objects=%d to %d", len(bodies), len(old), len(after))
}

func TestConsolidationCoalesceIdenticalSignedRoots(t *testing.T) {
	g1CDCSpecific(t, "layout")
	r := newDF22Remote(t)
	old := b4FixturePackBytes
	b4FixturePackBytes = 48 << 10
	dir, want := func() (string, map[string][]byte) {
		defer func() { b4FixturePackBytes = old }()
		return b4Fixture(t, 72, 8<<10)
	}()
	acked := maps.Clone(want)
	_, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, err)
	df22Init(t, dir, r, "ma5002/roots")
	s, err := OpenStore(dir)
	mustOK(t, err)
	of := DefaultRemoteOffloadOptions()
	of.Apply, of.BundleBelow = true, 0
	off, err := s.remoteOffload(of)
	mustOK(t, err)
	if off.Packs < 8 || off.Objects != off.Packs || off.VerifyBytes != off.ObjectBytes {
		t.Fatalf("offload geometry: %+v", off)
	}
	pre := df38PayloadKeys(t, dir)
	byPack := map[int32][]string{}
	for _, k := range slices.Sorted(maps.Keys(want)) {
		sum := fb03Chunks(t, s, "b", k)
		if len(sum) != 1 {
			t.Fatalf("want one packed chunk for %s", k)
		}
		loc, ok := s.packLookup(sum[0])
		if !ok {
			t.Fatalf("unpacked %s", k)
		}
		byPack[loc.pack] = append(byPack[loc.pack], k)
	}
	if len(byPack) != off.Packs {
		t.Fatalf("mapped %d vs offload %d", len(byPack), off.Packs)
	}
	mustOK(t, s.Close())
	root := t.TempDir()
	for i := range 5 {
		report := df38Backup(t, dir, filepath.Join(root, fmt.Sprintf("quiet-%d", i)))
		if report.Objects != int64(off.Objects) || report.VerifiedBytes != off.ObjectBytes {
			t.Fatalf("quiet root changed: %+v", report)
		}
	}
	s, err = OpenStore(dir)
	mustOK(t, err)
	// Drop exactly one source's object bodies before the changed root.
	picked := slices.Min(slices.Collect(maps.Keys(byPack)))
	for _, key := range byPack[picked] {
		mustOK(t, s.DeleteObject("b", key))
		delete(want, key)
	}
	mustOK(t, s.Close())
	zero := 0
	_, err = pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &zero}, true)
	mustOK(t, err)
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	report := df38Backup(t, dir, filepath.Join(root, "changed"))
	if report.Objects != int64(off.Objects)-1 {
		t.Fatalf("changed root has unexpected roster: %+v", report)
	}
	s, err = OpenStore(dir)
	mustOK(t, err)
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	g, view, err := s.remoteRoots(context.Background(), rs)
	mustOK(t, err)
	protected := view.set
	var pb remoteProtectedBuilder
	for _, ref := range g.Roots {
		_, err := loadRootWith(context.Background(), rs, g, ref, pb.decode)
		mustOK(t, err)
	}
	retained := coalesceProtectedRuns(pb.runs[1])
	if len(pb.runs[1]) != 6 || len(retained) != 2 || protected.roots != 6 || !slices.Equal(protected.ids[1], mergeSortedIDs(pb.runs[1])) {
		t.Fatalf("genuine runs or first-root union differ: runs=%d kept=%d roots=%d", len(pb.runs[1]), len(retained), protected.roots)
	}
	cr, err := s.remoteCollect(0, true)
	mustOK(t, err)
	if cr.KeptProtected != 1 || len(cr.Deleted) != 0 || cr.ProtectedRoots != 6 {
		t.Fatalf("protected collect: %+v", cr)
	}
	if after := df38PayloadKeys(t, dir); !slices.Equal(pre, after) {
		t.Fatal("owner collection lost a registered backup's remote payload")
	}
	mustOK(t, s.Close())
	restore := filepath.Join(root, "reader")
	df38Restore(t, filepath.Join(root, "quiet-0"), restore, remoteRoleReader)
	df38Read(t, restore, acked)
	df38Read(t, dir, want)
	t.Logf("MA5002 roots=6 runs=%d distinct=%d protected_packs=%d owner_bodies=%d restored_bodies=%d", len(pb.runs[1]), len(retained), protected.objects(), len(want), len(acked))
}

func TestConsolidationKeptSingletonLeavesNoRetirement(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, case_ := range []struct {
		stage     int64
		layout    packLayout
		wantWrite bool
	}{{0, layoutLocality, false}, {1 << 20, layoutLocality, true}, {0, layoutDigest, true}} {
		t.Run(fmt.Sprintf("%s-stage-%d", case_.layout, case_.stage), func(t *testing.T) {
			dir, want := buildMA5004(t)
			for epoch := range 3 {
				s := b4OpenMaint(t, dir)
				before, oldBytes := inventoryMA5004(t, s)
				opt := df72TestOpts()
				opt.MaxSourcePacks, opt.MaxStageBytes, opt.Layout = 1, case_.stage, case_.layout
				rep := df85Pass(t, s, opt)
				after, actualBytes := inventoryMA5004(t, s)
				if rep.SmallMerged != smallMergeFanIn || rep.PacksRetired != 0 || !slices.Equal(before, after) || oldBytes != actualBytes {
					t.Fatalf("cap scope or pack identity changed: %+v", rep)
				}
				if wrote := rep.PacksWritten != 0 || rep.BytesWritten != 0; wrote != case_.wantWrite {
					t.Fatalf("staging behavior %v != %v: %+v", wrote, case_.wantWrite, rep)
				}
				if pending, b := s.retire.pending(); pending != 0 || b != 0 {
					t.Fatalf("a kept/re-published source remained queued for retirement: %d %d", pending, b)
				}
				t.Logf("MA5016 epoch=%d layout=%s stage_cap=%d packs=%d bytes_written=%d pending_retire=0", epoch, case_.layout, case_.stage, len(after), rep.BytesWritten)
				mustOK(t, s.Close())
			}
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			server, signer := newTestServerAndSignerFor(t, s)
			ts := httptest.NewServer(server)
			defer ts.Close()
			for _, k := range slices.Sorted(maps.Keys(want)) {
				resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/"+k, nil, nil)
				got, e := io.ReadAll(resp.Body)
				resp.Body.Close()
				mustOK(t, e)
				if resp.StatusCode != http.StatusOK || !bytes.Equal(got, want[k]) {
					t.Fatalf("signed reopened %s changed", k)
				}
			}
			check, e := s.Verify(true)
			mustOK(t, e)
			if !check.OK() {
				t.Fatalf("deep verification failed: %+v", check.Issues)
			}
		})
	}
}

func buildWideMA5032(t *testing.T) (string, map[string][]byte) {
	t.Helper()
	dir := t.TempDir()
	saved := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = saved }()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	for i := range 4160 {
		k := fmt.Sprintf("wide/%04d", i)
		b := b4Body(17300+i, 2<<10)
		_, err := s.PutObject("b", k, b, "application/octet-stream", nil)
		mustOK(t, err)
		want[k] = b
	}
	mustOK(t, s.Close())
	opt := defaultCompactOptions()
	opt.TargetBytes, opt.MinBytes, opt.Compress = 1024, 1, false
	_, err = compactStore(dir, opt)
	mustOK(t, err)
	return dir, want
}

func TestConsolidationWideReaderAndRetire(t *testing.T) {
	g1CDCSpecific(t, "layout")
	dir, want := buildWideMA5032(t)
	s := b4OpenMaint(t, dir)
	defer s.Close()
	if pending, _ := s.retire.pending(); pending != 0 {
		t.Fatalf("fixture started with pending retirements: %d", pending)
	}
	old := s.packSnap()
	if len(old.packs) < 4096 {
		t.Fatalf("genuine pack inventory below wide threshold: %d", len(old.packs))
	}
	rootKey := "wide/0000"
	oldData := want[rootKey]
	_, man, err := s.HeadObject("b", rootKey)
	mustOK(t, err)
	done := s.beginRead()
	ended := false
	defer func() {
		if !ended {
			done()
		}
	}()
	retire := map[string]packInfo{}
	for i := range 64 {
		key := fmt.Sprintf("wide/%04d", i)
		sums := fb03Chunks(t, s, "b", key)
		if len(sums) != 1 {
			t.Fatalf("wide holdout wants a one-record package for %q", key)
		}
		loc, ok := s.packLookup(sums[0])
		if !ok {
			t.Fatalf("no packed chunk for %s", key)
		}
		p := old.packs[loc.pack]
		retire[p.id] = p
		mustOK(t, s.DeleteObject("b", key))
		delete(want, key)
	}
	if len(retire) != 64 {
		t.Fatalf("expected 64 independent retirements: %d", len(retire))
	}
	b4Prune(t, s)
	opt := b4Opts()
	opt.RecompressRaw = false
	opt.Wait = 300 * time.Millisecond
	rep, err := s.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	if rep.Deferred == "" || rep.PendingPacks < 64 || s.packSnap() == old || rep.PacksWritten != 0 {
		t.Fatalf("wide physical removal should wait for the old reader after logical swap: %+v", rep)
	}
	body, err := s.readManifestRangeWith(old, man)
	mustOK(t, err)
	if !bytes.Equal(body, oldData) {
		t.Fatal("old locator lost its real retired body")
	}
	for _, p := range retire {
		if _, err := os.Stat(p.path); err != nil {
			t.Fatalf("old reader's file vanished: %v", err)
		}
	}
	done()
	ended = true
	rep, err = s.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	if rep.PendingPacks != 0 || rep.PacksRetired < 64 || rep.PacksWritten != 0 {
		t.Fatalf("deferred retirement did not converge exactly: %+v", rep)
	}
	for _, p := range retire {
		if _, err := os.Stat(p.path); !os.IsNotExist(err) {
			t.Fatalf("retired path remained: %v", err)
		}
	}
	mustOK(t, s.Close())
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	verify, err := s.Verify(true)
	mustOK(t, err)
	if !verify.OK() {
		t.Fatalf("wide deep check: %+v", verify.Issues)
	}
	server, signer := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(server)
	defer ts.Close()
	n := 0
	for i, k := range slices.Sorted(maps.Keys(want)) {
		if i%17 != 0 {
			continue
		}
		resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/"+k, nil, nil)
		b, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		mustOK(t, err)
		if resp.StatusCode != http.StatusOK || !bytes.Equal(b, want[k]) {
			t.Fatalf("signed surviving body failed: %s", k)
		}
		n++
	}
	dead := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/"+rootKey, nil, nil)
	dead.Body.Close()
	if dead.StatusCode != http.StatusNotFound {
		t.Fatalf("signed deletion was not respected: %d", dead.StatusCode)
	}
	t.Logf("MA5032 packs=%d retired=%d dead_files_absent=%d signed_survivors=%d all_live_deep_verified=%d", len(old.packs), rep.PacksRetired, len(retire), n, len(want))
}

func TestConsolidationRealUnlinkFailurePrefix(t *testing.T) {
	d := t.TempDir()
	var cache packFDCache
	r := retireSet{m: map[[2]string]*retireEnt{}}
	entry := func(group, id string, size int64, ready bool) string {
		path := filepath.Join(d, group+"-"+id)
		r.m[[2]string{group, id}] = &retireEnt{path: path, size: size, swapped: ready}
		return path
	}
	defer cache.close()
	// Deliberately create records in a different order from the original
	// concatenation order. Use a nonempty temporary directory as the
	// second ready path so the real remove fails on any supported host.
	last := entry("warm", "pack", 13, true)
	earliest := entry("cold", "pack", 7, true)
	nonready := entry("cold", "after", 9, false)
	fault := entry("hot", "pack", 11, true)
	for _, x := range []string{last, earliest, nonready} {
		mustOK(t, os.WriteFile(x, []byte(x), 0600))
	}
	mustOK(t, os.Mkdir(fault, 0700))
	mustOK(t, os.WriteFile(filepath.Join(fault, "witness"), []byte("failure fixture"), 0600))
	var one MaintReport
	err := r.unlinkSwapped(&one, &cache)
	if err == nil || !strings.Contains(err.Error(), "removing pack pack") {
		t.Fatalf("first real unlink failure was not reported: %v", err)
	}
	if one.PacksRetired != 1 || one.BytesReclaimed != 7 || one.PackBytesReclaimed != 7 || len(r.m) != 3 {
		t.Fatalf("first-error accounting changed: %+v, pending=%v", one, r.m)
	}
	if _, e := os.Stat(earliest); !os.IsNotExist(e) {
		t.Fatalf("first sorted file still present: %v", e)
	}
	for _, x := range []string{last, nonready, fault} {
		if _, e := os.Stat(x); e != nil {
			t.Fatalf("later or unswapped path lost: %v", e)
		}
	}
	mustOK(t, os.Rename(fault, filepath.Join(d, "original-failure-witness")))
	mustOK(t, os.WriteFile(fault, []byte("ready"), 0600))
	var two MaintReport
	mustOK(t, r.unlinkSwapped(&two, &cache))
	if two.PacksRetired != 2 || two.BytesReclaimed != 24 || two.PackBytesReclaimed != 24 || len(r.m) != 1 {
		t.Fatalf("retry accounting changed: %+v, pending=%v", two, r.m)
	}
	for _, x := range []string{last, fault} {
		if _, e := os.Stat(x); !os.IsNotExist(e) {
			t.Fatalf("retry left a ready path: %v", e)
		}
	}
	if _, e := os.Stat(nonready); e != nil {
		t.Fatalf("unswapped path should remain: %v", e)
	}
	// These names need not exist as tiers today. Preserve generic exactness
	// for prefix-related pairs as well as the normal prefix-free names.
	keys := [][2]string{
		{"", "a"}, {"c", "z"}, {"co", "ld"}, {"cold", ""}, {"cold", "α"}, {"h", "z"}, {"hot", "a"},
		{"hot", "z"}, {"hot", "A"}, {"warm", ""}, {strings.Repeat("c", 75), "later"},
	}
	for _, x := range keys {
		for _, y := range keys {
			if got, want := compareRetirePathKeys(x, y), cmp.Compare(x[0]+x[1], y[0]+y[1]); got != want {
				t.Fatalf("generic key comparison changed for %v and %v: %d != %d", x, y, got, want)
			}
		}
	}
	t.Logf("MA5038 ordered real failure 1 unlink/7 bytes; retry 2/24; nonready untouched; %d exact generic key pairs", len(keys)*len(keys))
}

func buildMA5004(t *testing.T) (string, map[string][]byte) {
	t.Helper()
	dir := t.TempDir()
	was := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = was }()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	for i := range 96 {
		k := fmt.Sprintf("merge-%04d", i)
		buf := df72Text(i+23500, 12<<10)
		_, e = s.PutObject("b", k, buf, "application/octet-stream", nil)
		mustOK(t, e)
		want[k] = buf
	}
	mustOK(t, s.Close())
	opt := defaultCompactOptions()
	opt.TargetBytes, opt.MinBytes, opt.Compress = 2<<10, 1, true
	_, e = compactStore(dir, opt)
	mustOK(t, e)
	return dir, want
}

func inventoryMA5004(t *testing.T, s *Store) ([]string, int64) {
	t.Helper()
	var ids []string
	var disk int64
	st := s.packSnap()
	for i, p := range st.packs {
		if p.open || st.isGone(uint32(i)) {
			continue
		}
		fi, e := os.Stat(p.path)
		mustOK(t, e)
		st, ok := fi.Sys().(*syscall.Stat_t)
		if !ok {
			t.Fatal("missing ext4 allocation receipt")
		}
		disk += st.Blocks * 512
		ids = append(ids, p.id)
	}
	slices.Sort(ids)
	return ids, disk
}

func (s *Store) stockMA5000CollectDue(now time.Time) bool {
	if s.remoteCollected.IsZero() {
		return true
	}
	if now.Sub(s.remoteCollected) < remoteGrace {
		return false
	}
	if s.remoteRecheck {
		return true
	}
	ents, _ := os.ReadDir(tierPackDir(s.root, tierCold))
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), remoteRetiredSuffix) {
			return true
		}
		if id, ok := strings.CutSuffix(e.Name(), remoteSidecarSuffix); ok && !isRemoteStub(filepath.Join(tierPackDir(s.root, tierCold), id+packFileSuffix)) {
			return true
		}
	}
	return false
}

func TestConsolidationReleaseRetainsAcknowledgement(t *testing.T) {
	// Same timestamp also covers a clock that has not advanced.
	for _, n := range []int{4097, 4100} {
		r := make([]remoteReleased, n)
		for i := range r {
			r[i] = remoteReleased{ID: fmt.Sprintf("id-%05d", i), Released: "2026-12-17T00:00:00Z"}
		}
		got := trimReleased(r, 4096, r[0].ID)
		if len(got) != 4096 || got[0].ID != "id-00000" || got[1].ID != fmt.Sprintf("id-%05d", n-4096+1) ||
			!slices.IsSortedFunc(got, func(a, b remoteReleased) int { return cmp.Compare(a.ID, b.ID) }) {
			t.Fatal("the acknowledged release or canonical ID order was lost")
		}
	}
}
