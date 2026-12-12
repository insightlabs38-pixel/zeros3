package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ---- DF39: native convergence regressions --------------------------------------------------------------------------

// A request that hands its loose-chunk publication to a background flush (overlapFlush) must not unwind past the
// point that joins it, even when it fails (here: a simulated crash) before the manifest publication. DF38 saw
// TestP1B_CrashMatrix_ConcurrentGroups report leaked publication claims once: the crash fired at
// publication-prepared, before publishManifestJoined installed its join, so the request returned while its flush
// still held claims. The flush is held at cas-before-rename (claims taken) until it has waited a bounded time, so
// without the join the request returns first and the claims are observed, deterministically.
func TestDF39_PublishJoinsOverlappedFlushOnCrash(t *testing.T) {
	old, oldSeg := directPackMinBytes, segMaxObjectBytes
	directPackMinBytes, segMaxObjectBytes = defaultPackTargetBytes, 0 // loose publication
	t.Cleanup(func() { directPackMinBytes, segMaxObjectBytes = old, oldSeg })
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.CreateBucket("b")
	var renameSeen, flushDone atomic.Bool
	withTestHook(t, func(p string) {
		switch p {
		case hookCASBeforeRename:
			renameSeen.Store(true)
			time.Sleep(300 * time.Millisecond) // the flush holds its claims here
			flushDone.Store(true)
		case hookPublicationPrepared:
			for !renameSeen.Load() { // the flush has its claims before the request fails
				time.Sleep(time.Millisecond)
			}
			panic(simulatedCrash{point: p})
		}
	})
	func() {
		defer func() {
			if _, ok := recover().(simulatedCrash); !ok {
				t.Fatal("the request did not fail at publication-prepared")
			}
		}()
		s.PutObject("b", "k", genRandomBytes(3901, 600<<10), "", nil)
	}()
	testHook = nil
	if !flushDone.Load() || !claimsEmpty(&s.pub) || !claimsEmpty(&s.dirClaims) {
		t.Fatalf("request unwound before its chunk publication finished (flush done %v)", flushDone.Load())
	}
}

// ---- G1 hook: reachability-faithful retirement ----------------------------------------------------------------------

// g1ForTest installs the retire-everything hook for one test (it is already installed in the authority stage).
func g1ForTest(t *testing.T) {
	t.Helper()
	if authCommitHook != nil {
		return
	}
	old := retiredChunks.Load()
	g1Install()
	t.Cleanup(func() { authCommitHook, maintEpochHook = nil, nil; retiredChunks.Store(old) })
}

// g1RetiredSet lists the retired chunks of s.
func g1RetiredSet(s *Store) map[[32]byte]bool {
	out := map[[32]byte]bool{}
	if r := retiredChunks.Load(); r != nil {
		r.Range(func(k, _ any) bool {
			if rk := k.(retiredKey); rk.root == s.root {
				out[rk.sum] = true
			}
			return true
		})
	}
	return out
}

// g1OracleNeeded is an independent statement of what a reader needs, written from the authority contract and not
// from reachability: every live manifest (eachLiveManifest: current, history and snapshot roots) is served by the
// record of its content hash when one exists, and then needs that record's whole closure (the records and their
// pieces), otherwise its own CDC chunk list.
func g1OracleNeeded(t *testing.T, s *Store) map[[32]byte]string {
	t.Helper()
	need := map[[32]byte]string{}
	err := s.eachLiveManifest(nil, func(lm liveMan) error {
		sha, err := decodeHexSHA256(lm.man.ObjectSHA256)
		if err != nil {
			return err
		}
		rec, err := s.authLoad(sha)
		if err != nil {
			return err
		}
		chunks := lm.man.Chunks
		if rec != nil {
			recs, err := s.authClosureOrder(sha, func([32]byte) bool { return false })
			if err != nil {
				return err
			}
			chunks = nil
			for _, r := range recs {
				cs, err := s.authRecordChunks(r)
				if err != nil {
					return err
				}
				chunks = append(chunks, cs...)
			}
		}
		for _, c := range chunks {
			sum, _ := decodeHexSHA256(c.SHA256)
			need[sum] = lm.bucket + "/" + lm.key
		}
		return nil
	})
	if err != nil {
		t.Fatalf("oracle enumeration: %v", err)
	}
	return need
}

// g1CheckState asserts the hook's invariant against the oracle and every model key's exact content.
func g1CheckState(t *testing.T, s *Store, model map[string][]byte, stage string) (retired int, violations []string) {
	t.Helper()
	ret := g1RetiredSet(s)
	for sum, who := range g1OracleNeeded(t, s) {
		if ret[sum] {
			violations = append(violations, fmt.Sprintf("%s: chunk %x needed by %s is retired", stage, sum[:6], who))
		}
	}
	for k, want := range model {
		_, got, err := s.GetObject("b", k)
		if err != nil || !bytes.Equal(got, want) {
			violations = append(violations, fmt.Sprintf("%s: %s unreadable or different (%v)", stage, k, err))
		}
	}
	return len(ret), violations
}

// DF34's case, reduced: an older version made CDC-authoritative again (materialized, then its record retired, as
// the optimizer and revert do) shares chunks with a newer version that gets a body. The hook must not retire the
// shared chunks. Run against the earlier rule (g1NoReach), the same sequence must break: the check is not vacuous.
func TestDF39_G1HookKeepsChunksOfCDCAuthoritativeVersions(t *testing.T) {
	g1ForTest(t)
	for _, mutant := range []bool{false, true} {
		t.Run(fmt.Sprintf("noReach=%v", mutant), func(t *testing.T) {
			g1NoReach.Store(mutant)
			defer g1NoReach.Store(false)
			s, err := OpenStore(t.TempDir())
			mustOK(t, err)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			v1 := genRandomBytes(3911, 300<<10)
			v2 := append(bytes.Clone(v1[:200<<10]), genRandomBytes(3912, 100<<10)...)
			_, err = s.PutObject("b", "old", v1, "", nil)
			mustOK(t, err)
			m1 := repManifestOfT(t, s, "old")
			sha1, _ := decodeHexSHA256(m1.ObjectSHA256)
			if rec, _ := s.authLoad(sha1); rec == nil || rec.Form != authFormDelta {
				t.Fatal("the hook gave the first version no body")
			}
			if n := len(g1RetiredSet(s)); n == 0 {
				t.Fatal("nothing retired: the hook is not exercising retirement")
			}
			// back to CDC: production materializes first, then retires the record
			mustOK(t, s.materializeCDC(m1))
			mustOK(t, s.authRetire(sha1))
			_, err = s.PutObject("b", "new", v2, "", nil)
			mustOK(t, err)
			model := map[string][]byte{"old": v1, "new": v2}
			n, bad := g1CheckState(t, s, model, "after new")
			res, verr := s.Verify(true)
			broken := len(bad) > 0 || verr != nil || !res.OK()
			switch {
			case !mutant && broken:
				t.Fatalf("retired %d; violations %v; verify %v %v", n, bad, verr, res.Issues)
			case mutant && !broken:
				t.Fatal("the earlier rule did not break the shared-chunk case: the regression is vacuous")
			}
			if !mutant && n == 0 {
				t.Fatal("nothing retired")
			}
		})
	}
}

// A seeded sequence of the operations that create and remove references (puts sharing chunks, overwrites kept in
// history, deletes, copies, multipart completion, snapshots, restore of an old version, the optimizer, revert-all)
// under the hook. After every step no chunk the independent oracle needs is retired, every model key reads exactly,
// and at the end deep verify passes and retirement has actually happened.
func TestDF39_G1HookOracleSequence(t *testing.T) {
	g1ForTest(t)
	for _, seed := range []uint64{1, 2, 3} {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			s, err := openStoreWith(t.TempDir(), true, true, true)
			mustOK(t, err)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			rnd := rand.New(rand.NewPCG(seed, 39))
			fam := [3][]byte{b5Text(seed*10+1, 96<<10), b5Text(seed*10+2, 96<<10), genRandomBytes(int64(seed*10+3), 160<<10)}
			model := map[string][]byte{}
			maxRetired, optimized := 0, 0
			pol := defaultServeOptimizePolicy()
			pol.WorkBudget = 8 << 20
			for step := range 40 {
				f := rnd.IntN(3)
				key := fmt.Sprintf("f%d/k%d", f, rnd.IntN(2))
				op := rnd.IntN(12)
				switch {
				case op < 5: // put (an overwrite keeps the previous version in history)
					fam[f] = b5Mutate(fam[f], uint64(step), 4)
					_, err = s.PutObject("b", key, fam[f], "", nil)
					mustOK(t, err)
					model[key] = bytes.Clone(fam[f])
				case op == 5:
					if _, ok := model[key]; ok {
						mustOK(t, s.DeleteObject("b", key))
						delete(model, key)
					}
				case op == 6:
					if src, ok := model[key]; ok {
						dst := fmt.Sprintf("copy%d", step)
						_, _, err := s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: key, DstBucket: "b", DstKey: dst})
						mustOK(t, err)
						model[dst] = src
					}
				case op == 7:
					body := b5Mutate(fam[f], uint64(1000+step), 3)
					id, err := s.CreateMultipartUpload("b", key, "", nil)
					mustOK(t, err)
					e1, err := s.UploadPart("b", key, id, 1, body)
					mustOK(t, err)
					_, _, err = s.CompleteMultipartUpload("b", key, id, []completedPart{{1, e1}})
					mustOK(t, err)
					model[key] = body
				case op == 8:
					entries, err := s.captureSnapshotEntries("b", "")
					mustOK(t, err)
					mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
				case op == 9:
					if vs, _, err := s.ListVersions("b", key); err == nil && len(vs) > 1 {
						v := vs[len(vs)-1]
						if _, _, err := s.RestoreObjectVersion("b", key, v.versionID); err == nil {
							_, got, err := s.GetObject("b", key)
							mustOK(t, err)
							model[key] = got
						}
					}
				case op == 10:
					_, err := s.AuthorityOptimize(t.Context(), pol)
					mustOK(t, err)
					optimized++
				default:
					if rnd.IntN(3) == 0 {
						_, err := s.AuthorityRevertAll()
						mustOK(t, err)
					}
				}
				n, bad := g1CheckState(t, s, model, fmt.Sprintf("step %d op %d %s", step, op, key))
				if len(bad) > 0 {
					t.Fatal(strings.Join(bad, "\n"))
				}
				maxRetired = max(maxRetired, n)
			}
			res, err := s.Verify(true)
			if err != nil || !res.OK() {
				t.Fatalf("deep verify: %v %v", err, res.Issues)
			}
			if maxRetired == 0 || optimized == 0 {
				t.Fatalf("the sequence did not exercise authority: retired %d, optimizer runs %d", maxRetired, optimized)
			}
			t.Logf("max retired chunks %d, optimizer runs %d, model keys %d", maxRetired, optimized, len(model))
		})
	}
	g1Cover(t, "optimizer-exact-on-retired-content")
}

// The native wire chooser decided on one wall-clock probe (Q1 L-20: a preempted probe turned records raw under
// suite load), and no test held its time-budget term (Q1 L-15: mutant M2 survived). With the probe measurement
// injected, every term is checked deterministically, including the second sample taken only when the time term
// alone refused.
func TestDF39_NativeWireChooserBudget(t *testing.T) {
	text := bytes.Repeat([]byte("func (s *Store) chooseNativeWireCodec(compressor, logical, linkMbit) // budget\n"), 1024)
	entropy := genRandomBytes(3921, 64<<10)
	old := nativeWireProbe
	t.Cleanup(func() { nativeWireProbe = old })
	run := func(data []byte, link int, probes ...time.Duration) (byte, int) {
		calls := 0
		nativeWireProbe = func(f func()) time.Duration {
			f()
			d := probes[min(calls, len(probes)-1)]
			calls++
			return d
		}
		wire, codec := chooseNativeWireCodec(newBlockCompressor(true, 0), data, link)
		if codec == packCodecRaw && !bytes.Equal(wire, data) {
			t.Fatal("raw selection changed the record")
		}
		if codec != packCodecRaw && len(wire) >= len(data) {
			t.Fatal("compressed selection did not shrink the record")
		}
		return codec, calls
	}
	if c, n := run(text, 10, time.Microsecond); c != packCodecDeflate || n != 1 {
		t.Fatalf("cheap probe on a slow link: codec %d after %d probes, want deflate after 1", c, n)
	}
	if c, n := run(text, 10, time.Second); c != packCodecRaw || n != 2 {
		t.Fatalf("probe costing more than the transfer saves: codec %d after %d probes, want raw after 2", c, n)
	}
	if c, n := run(text, 10, time.Second, time.Microsecond); c != packCodecDeflate || n != 2 {
		t.Fatalf("one preempted sample: codec %d after %d probes, want deflate after 2", c, n)
	}
	if c, n := run(text, 100000, time.Millisecond); c != packCodecRaw || n != 2 {
		t.Fatalf("fast link: codec %d after %d probes, want raw after 2", c, n)
	}
	if c, n := run(entropy, 10, time.Nanosecond); c != packCodecRaw || n != 1 {
		t.Fatalf("incompressible record: codec %d after %d probes, want raw after 1", c, n)
	}
	// The decision function itself, at its boundaries: 4096-byte sample, 64 KiB record (fraction 16).
	saved := func(enc, link int) float64 { return float64(4096-enc) * 16 * 8000 / float64(link) }
	for _, c := range []struct {
		enc   int
		codec byte
		probe float64
		want  bool
	}{
		{3584, packCodecDeflate, 0, true},                          // exactly 7/8
		{3585, packCodecDeflate, 0, false},                         // just above 7/8
		{1000, packCodecRaw, 0, false},                             // probe did not choose deflate
		{1000, packCodecDeflate, saved(1000, 10) / 32, true},       // saved == 2 * probe * fraction
		{1000, packCodecDeflate, saved(1000, 10)/32 + 1000, false}, // just over the budget
	} {
		if got := nativeWireWorth(4096, c.enc, c.codec, c.probe, 64<<10, 10); got != c.want {
			t.Fatalf("nativeWireWorth(enc %d codec %d probe %.0f) = %v", c.enc, c.codec, c.probe, got)
		}
	}
}

// liveRemoteStub returns the pack id of the first offloaded pack (sidecar order) that holds a chunk production
// reachability references: the lost-stub gates (F14-001) must lose live data. Every offloaded pack is live in the
// default layout, so this is sides[0] there; under the retire-everything hook some packs hold only CDC chunks
// that authority made dead, and collecting those is correct.
func liveRemoteStub(t *testing.T, dir string, sides []string) string {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rr, err := s.computeReachability(false)
	if err != nil {
		t.Fatal(err)
	}
	st := s.packSnap()
	live := map[string]bool{}
	for hx := range rr.ReferencedChunks {
		sum, _ := decodeHexSHA256(hx)
		for _, loc := range st.appendLocs(nil, sum) {
			live[filepath.Base(st.packs[loc.pack].path)] = true
		}
	}
	for _, side := range sides {
		id := strings.TrimSuffix(filepath.Base(side), remoteSidecarSuffix)
		if live[id+packFileSuffix] {
			return id
		}
	}
	t.Fatalf("no offloaded pack holds live data: %v", sides)
	return ""
}

// df39OrphanBodyFixture is b4's dead fixture with a real delta body record for
// the dead object's content (base: a separate pinned record), all packed.
func df39OrphanBodyFixture(t *testing.T) (string, map[string][]byte, []byte) {
	t.Helper()
	dir := t.TempDir()
	old := smallObjectSegments
	smallObjectSegments = false
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	for i := range 16 {
		k := fmt.Sprintf("k%03d", i)
		want[k] = b4Body(i, 90<<10)
		_, err := s.PutObject("b", k, want[k], "application/octet-stream", nil)
		mustOK(t, err)
	}
	smallObjectSegments = old
	dead := want["k003"]
	sha := sha256.Sum256(dead)
	if rec, err := s.authLoad(sha); err != nil || rec == nil {
		base := append([]byte(nil), dead[1:4097]...)
		bsha, err := g1Pin(s, base)
		mustOK(t, err)
		blob, refs, err := xdEncode([]xdSrc{{bsha, base}}, dead, 0)
		mustOK(t, err)
		rec := &authRecord{SHA: sha, Size: int64(len(dead)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs}
		rec.Pieces, err = s.authWritePieces(context.Background(), blob)
		mustOK(t, err)
		mustOK(t, s.authPublish(rec))
	}
	mustOK(t, s.Close())
	opt := defaultCompactOptions()
	opt.TargetBytes, opt.MinBytes = b4FixturePackBytes, 1
	_, err = compactStore(dir, opt)
	mustOK(t, err)
	s, err = OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.DeleteObject("b", "k003"))
	delete(want, "k003")
	b4Prune(t, s)
	mustOK(t, s.Close())
	return dir, want, dead
}

// A PUT whose content has an orphan body record pins that record during an
// online pass. Pinned before the swap, the record and its packed closure are
// carried and keep serving; pinned after it, the components are already gone,
// the writer falls back to its CDC chunks and the pass removes the record
// instead of keeping a body that cannot be served (deep verify: missing).
func TestDF39OrphanBodyReusedDuringPass(t *testing.T) {
	for _, tc := range []struct {
		point  string
		broken bool
	}{
		{hookMaintReconciled, false},
		{hookMaintCondemned, false},
		{hookMaintSwapped, true},
	} {
		t.Run(tc.point, func(t *testing.T) {
			dir, want, dead := df39OrphanBodyFixture(t)
			sha := sha256.Sum256(dead)
			s := b4OpenMaint(t, dir)
			defer s.Close()
			var once sync.Once
			testHook = func(p string) {
				if p == tc.point {
					once.Do(func() {
						_, err := s.PutObject("b", "reborn", dead, "application/octet-stream", nil)
						mustOK(t, err)
					})
				}
			}
			defer func() { testHook = nil }()
			rep, err := s.maintainOnline(context.Background(), b4Opts())
			testHook = nil
			mustOK(t, err)
			if rep.PacksRetired == 0 || (rep.BrokenRevived > 0) != tc.broken {
				t.Fatalf("pass did not exercise the case: %+v", rep)
			}
			want["reborn"] = dead
			b4Check(t, s, want)
			rec, err := s.authLoad(sha)
			mustOK(t, err)
			if (rec == nil) != tc.broken {
				t.Fatalf("record present=%v, want %v", rec != nil, !tc.broken)
			}
			if rec != nil && !s.authClosureHeld(sha, nil) {
				t.Fatal("a kept record lost part of its closure")
			}
			mustOK(t, s.Close())
			b4Verify(t, dir, want)
			s2 := b4OpenMaint(t, dir) // a later pass keeps everything
			_, err = s2.maintainOnline(context.Background(), b4Opts())
			mustOK(t, err)
			b4Check(t, s2, want)
			mustOK(t, s2.Close())
			b4Verify(t, dir, want)
		})
	}
}

// TestDF39IntegratedProfile drives one integrated workload through the public engine API and reports each phase's
// wall time and the store's bytes: versioned PUTs of text-like and binary families, whole and range GETs,
// overwrites, the serving optimizer, an online maintenance pass and a cold reopen with deep verify. It is a lab
// lane (ZEROS3_DF39_PROFILE=seed[,scale]); CPU profiles come from -test.cpuprofile.
func TestDF39IntegratedProfile(t *testing.T) {
	spec := os.Getenv("ZEROS3_DF39_PROFILE")
	if spec == "" {
		t.Skip("set ZEROS3_DF39_PROFILE=seed[,scale] for the integrated profile")
	}
	var seed, scale uint64 = 1, 1
	fmt.Sscanf(spec, "%d,%d", &seed, &scale)
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	rnd := rand.New(rand.NewPCG(seed, 3939))
	fams := int(24 * scale)
	cur := map[string][]byte{}
	var logical int64
	phase := func(name string, f func()) {
		t0 := time.Now()
		f()
		t.Logf("DF39P phase=%s wall_ms=%.1f store_bytes=%d logical=%d", name, float64(time.Since(t0).Microseconds())/1000, dirBytes(t, dir), logical)
	}
	body := func(i int) []byte {
		n := 4<<10 + rnd.IntN(3<<20)
		if i%3 == 2 {
			return genRandomBytes(int64(seed)*1000+int64(i), n)
		}
		return b5Text(seed*1000+uint64(i), n)
	}
	phase("put", func() {
		for i := range fams {
			k := fmt.Sprintf("f%03d", i)
			cur[k] = body(i)
			logical += int64(len(cur[k]))
			_, err := s.PutObject("b", k, cur[k], "application/octet-stream", nil)
			mustOK(t, err)
		}
	})
	phase("overwrite", func() {
		for v := range 4 {
			for i := range fams {
				if i%3 == 2 && v%2 == 1 {
					continue
				}
				k := fmt.Sprintf("f%03d", i)
				cur[k] = b5Mutate(cur[k], seed*100+uint64(v*fams+i), 6)
				logical += int64(len(cur[k]))
				_, err := s.PutObject("b", k, cur[k], "application/octet-stream", nil)
				mustOK(t, err)
			}
		}
	})
	read := func() {
		for k, want := range cur {
			_, got, err := s.GetObject("b", k)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("%s: %v", k, err)
			}
		}
	}
	phase("get", read)
	phase("range", func() {
		for k, want := range cur {
			for range 8 {
				off := rnd.IntN(len(want))
				n := min(len(want)-off, 1+rnd.IntN(64<<10))
				_, _, got, err := s.GetObjectRange("b", k, byteRange{int64(off), int64(off + n - 1)})
				if err != nil || !bytes.Equal(got, want[off:off+n]) {
					t.Fatalf("%s range: %v", k, err)
				}
			}
		}
	})
	var opt OptimizeReport
	phase("optimize", func() {
		opt, err = s.AuthorityOptimize(t.Context(), defaultServeOptimizePolicy())
		mustOK(t, err)
	})
	t.Logf("DF39P optimize report=%+v", opt)
	if st, err := os.ReadFile("/proc/self/status"); err == nil { // peak RSS so far (Linux; absent elsewhere)
		for _, l := range strings.Split(string(st), "\n") {
			if strings.HasPrefix(l, "VmHWM:") {
				t.Logf("DF39P peak_rss=%s", strings.Join(strings.Fields(l)[1:], ""))
			}
		}
	}
	t.Logf("DF39P outcome=%s", df39Outcome(t, s))
	phase("maintain", func() {
		_, err := s.maintainOnline(context.Background(), defaultMaintOptions())
		mustOK(t, err)
	})
	phase("get-after", read)
	mustOK(t, s.Close())
	phase("reopen-verify", func() {
		s2, err := OpenStore(dir)
		mustOK(t, err)
		defer s2.Close()
		res, err := s2.Verify(true)
		if err != nil || !res.OK() {
			t.Fatalf("deep verify: %v %v", err, res.Issues)
		}
	})
}

// df39Outcome digests every body record (content, form, bases, pieces): two runs that admit the same bodies with
// the same encodings have the same outcome.
func df39Outcome(t *testing.T, s *Store) string {
	t.Helper()
	files, err := s.authFiles()
	mustOK(t, err)
	slices.SortFunc(files, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	h := sha256.New()
	for _, f := range files {
		r, err := s.authLoad(f)
		mustOK(t, err)
		if r == nil {
			continue
		}
		fmt.Fprintf(h, "%x %d %d %d|", r.SHA, r.Form, r.Size, r.Depth)
		for _, b := range r.Bases {
			fmt.Fprintf(h, "b%x;", b.SHA)
		}
		for _, p := range r.Pieces {
			fmt.Fprintf(h, "p%x:%d;", p.SHA, p.Len)
		}
	}
	return fmt.Sprintf("records=%d sha=%x", len(files), h.Sum(nil)[:8])
}

// df39SerialIndex builds an index the way DF38 did, one anchor inserted as it is found: the oracle for the batched
// build, which must produce the same table.
func df39SerialIndex(bases [][]byte, p dwDcoreParams) *dwDcoreIndex {
	sizes := make([]int64, len(bases))
	for i, b := range bases {
		sizes[i] = int64(len(b))
	}
	starts, total, _ := dwDcore_layout(sizes)
	x := &dwDcoreIndex{p: p, bases: bases, starts: starts, total: total}
	for x.nbits = uint(p.MinSampleBits); x.total>>x.nbits > int64(p.MaxAnchors); x.nbits++ {
	}
	est := int(x.total>>x.nbits) + len(bases) + 64
	tbits := uint(4)
	for 1<<tbits < 2*est {
		tbits++
	}
	x.table = make([]uint64, 1<<tbits)
	x.tmask, x.tshift = 1<<tbits-1, 64-tbits
	for bi, b := range bases {
		w := p.Window
		if len(b) < w {
			continue
		}
		h := dwDcore_rollInit(b[:w])
		for i := 0; ; i++ {
			if x.sampled(h) {
				x.insert(h, starts[bi]+int64(i))
			}
			if i+w >= len(b) {
				break
			}
			h = dwDcore_rollNext(h, b[i], b[i+w], w)
		}
	}
	return x
}

// The batched anchor insertion builds exactly the serial table (same anchors, same slots, same drops), for full
// and sampled indexes, several bases, repetitive content that fills slots and probes, and tiny inputs.
func TestDF39BatchedIndexEqualsSerial(t *testing.T) {
	rep := bytes.Repeat([]byte("abcdefghijklmnopq"), 20000)
	cases := []struct {
		name  string
		bases [][]byte
		p     func(*dwDcoreParams)
	}{
		{"text", [][]byte{b5Text(7, 300<<10)}, nil},
		{"random-sampled", [][]byte{genRandomBytes(8, 3<<20)}, nil},
		{"multi", [][]byte{b5Text(9, 70<<10), genRandomBytes(10, 5), b5Text(11, 130<<10), nil, genRandomBytes(12, 63)}, nil},
		{"repetitive", [][]byte{rep}, nil},
		{"tight", [][]byte{b5Text(13, 200<<10), rep}, func(p *dwDcoreParams) { p.MaxAnchors, p.Slots, p.MaxProbe, p.Window = 4096, 2, 3, 5 }},
		{"min-sample", [][]byte{b5Text(14, 90<<10)}, func(p *dwDcoreParams) { p.MinSampleBits = 3 }},
		{"exact-batch", [][]byte{genRandomBytes(15, 64+15)}, nil},
	}
	for _, tc := range cases {
		p := dwDcoreDefaultParams()
		if tc.p != nil {
			tc.p(&p)
		}
		want := df39SerialIndex(tc.bases, p)
		got, err := dwDcoreBuildIndex(tc.bases, p)
		mustOK(t, err)
		if !slices.Equal(got.table, want.table) || got.Anchors != want.Anchors || got.Dropped != want.Dropped {
			t.Fatalf("%s: batched index differs (anchors %d/%d dropped %d/%d)", tc.name, got.Anchors, want.Anchors, got.Dropped, want.Dropped)
		}
		if tc.name == "tight" && want.Dropped == 0 {
			t.Fatal("tight case dropped nothing: probes and slots not exercised")
		}
	}
}
