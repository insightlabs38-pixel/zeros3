package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// df100RandString draws from alphabets that exercise every branch of json's string encoding.
func df100RandString(rng *rand.Rand) string {
	alphabets := []string{
		"abcdefghijklmnopqrstuvwxyz0123456789-/._",
		"abc<>&\"\\'/ \t\n\r\x00\x1f\x7f",
		"abc\u00e9\u2028\u2029\U0001F600\ufffd",
		"ab\xff\xfe\xc3",
	}
	a := alphabets[rng.Intn(len(alphabets))]
	if rng.Intn(3) > 0 {
		a = alphabets[0]
	}
	n := rng.Intn(24)
	b := make([]byte, 0, n)
	for i := 0; i < n; i++ {
		b = append(b, a[rng.Intn(len(a))])
	}
	return string(b)
}

func df100RandDescriptor(rng *rand.Rand) snapshotDescriptorV1 {
	d := snapshotDescriptorV1{
		SnapshotFormatVersion: []int{snapshotFormatVersion, 0, -1, 7, 1 << 40}[rng.Intn(5)],
		SnapshotID:            newUUIDv7(),
		CreatedAt:             time.Unix(rng.Int63n(1<<34)-1<<33, rng.Int63n(1e9)).In([]*time.Location{time.UTC, time.FixedZone("x", 3600*rng.Intn(10)), time.Local}[rng.Intn(3)]),
		SourceBucket:          df100RandString(rng),
		SourcePrefix:          df100RandString(rng),
	}
	if rng.Intn(4) == 0 {
		d.SnapshotID = df100RandString(rng)
	}
	switch rng.Intn(6) {
	case 0: // nil entries
	case 1:
		d.Entries = []snapshotEntryV1{}
	default:
		for i := rng.Intn(20); i > 0; i-- {
			d.Entries = append(d.Entries, snapshotEntryV1{Key: df100RandString(rng), ManifestUUID: newUUIDv7(),
				ManifestSHA256: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", Size: rng.Int63() - 1<<62,
				ETag: df100RandString(rng), ContentType: df100RandString(rng)})
		}
	}
	return d
}

// TestDF100SnapshotCodecMatchesJSON: the descriptor codec writes json.Marshal's exact bytes, and reads
// exactly what json.Unmarshal reads, for random descriptors and for single-byte damage to them.
func TestDF100SnapshotCodecMatchesJSON(t *testing.T) {
	rng := rand.New(rand.NewSource(100))
	fast := 0
	for i := 0; i < 4000; i++ {
		d := df100RandDescriptor(rng)
		want, werr := json.Marshal(d)
		got, gerr := appendSnapshotJSON(nil, d)
		if (werr == nil) != (gerr == nil) || !bytes.Equal(got, want) {
			t.Fatalf("encode %d: got %q (%v), want %q (%v)", i, got, gerr, want, werr)
		}
		if werr != nil {
			continue
		}
		inputs := [][]byte{want}
		for k := 0; k < 4 && len(want) > 0; k++ {
			m := bytes.Clone(want)
			const alphabet = "\"\\{}[],:0-9ax \n\xff"
			m[rng.Intn(len(m))] = alphabet[rng.Intn(len(alphabet))]
			inputs = append(inputs, m, m[:rng.Intn(len(m))])
		}
		for _, in := range inputs {
			if p, ok := parseSnapshotJSON(in); ok {
				fast++
				var j snapshotDescriptorV1
				if err := json.Unmarshal(in, &j); err != nil || !reflect.DeepEqual(p, j) {
					t.Fatalf("decode %q: fast %+v, json %+v (%v)", in, p, j, err)
				}
			}
		}
	}
	if fast < 1000 {
		t.Fatalf("fast path taken only %d times", fast)
	}
}

// FuzzDF100SnapshotCodec: whatever the canonical parser accepts, json.Unmarshal decodes identically
// (a time may still re-encode differently, as it does through json).
func FuzzDF100SnapshotCodec(f *testing.F) {
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 16; i++ {
		if b, err := json.Marshal(df100RandDescriptor(rng)); err == nil {
			f.Add(b)
		}
	}
	f.Fuzz(func(t *testing.T, in []byte) {
		p, ok := parseSnapshotJSON(in)
		if !ok {
			return
		}
		var j snapshotDescriptorV1
		if err := json.Unmarshal(in, &j); err != nil || !reflect.DeepEqual(p, j) {
			t.Fatalf("decode %q: fast %+v, json %+v (%v)", in, p, j, err)
		}
	})
}

// df100PruneSeed is a store with 60 keys of five versions each (240 retained historical versions) and a
// keep-last-1 prune that retires 180 of them, above the publication floor the tests set.
func df100PruneSeed(t *testing.T) string {
	t.Helper()
	keys := make([]string, 60)
	for i := range keys {
		keys[i] = fmt.Sprintf("k/%03d", i)
	}
	dir, s := pruneFixture(t, keys, 4)
	mustOK(t, s.Close())
	return dir
}

func df100LowFloor(t *testing.T) {
	old := nsPublishFloor
	nsPublishFloor = 32
	t.Cleanup(func() { nsPublishFloor = old })
}

// df100PruneOracle applies the same prune to a copy of dir with checkpoints off (every open a full
// journal replay) and returns that store's namespace dump: an independent answer at the same capture point.
func df100PruneOracle(t *testing.T, dir string) string {
	t.Helper()
	cp := t.TempDir()
	copyTreeT(t, dir, cp)
	s, err := openStore(cp, true, false)
	mustOK(t, err)
	res := mustPrunePlan(t, s, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)})
	mustOK(t, s.ApplyHistoryPrune(&res))
	mustOK(t, s.Close())
	o := checkpointTestOpen(t, cp, false)
	return nsDump(t, o)
}

// df100CheckPrunedState: a full replay and a checkpoint open of dir agree with each other and with the
// oracle, keep one version per key, and verify deeply; covered reports whether a published checkpoint
// covers the whole journal (nothing left to replay).
func df100CheckPrunedState(t *testing.T, dir, oracle string) (covered bool) {
	t.Helper()
	assertCheckpointState(t, dir)
	s := checkpointTestOpen(t, dir, true)
	if got := nsDump(t, s); got != oracle {
		t.Fatalf("pruned state differs from the oracle:\n%s\nwant\n%s", got, oracle)
	}
	if _, hist := nsCounts(t, s); hist != 60 {
		t.Fatalf("%d historical versions survive, want 60", hist)
	}
	if res := mustPrunePlan(t, s, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)}); len(res.Versions) != 0 {
		t.Fatalf("a second plan selects %d versions", len(res.Versions))
	}
	v, err := s.Verify(true)
	if err != nil || !v.OK() {
		t.Fatalf("verify: %v %+v", err, v.Issues)
	}
	g := s.ns.gen
	return g != nil && g.meta.Published && g.meta.Offset == s.journal.writeOffset
}

// TestDF100PruneCheckpoint: a prune that retires at least the publication floor publishes a checkpoint
// covering its last frame, so the next open replays nothing; a smaller prune, or an open that does not
// publish checkpoints, leaves the journal to replay as before. Every state equals the oracle.
func TestDF100PruneCheckpoint(t *testing.T) {
	t.Run("large", func(t *testing.T) {
		df100LowFloor(t)
		dir := df100PruneSeed(t)
		oracle := df100PruneOracle(t, dir)
		s, err := OpenStore(dir)
		mustOK(t, err)
		res := mustPrunePlan(t, s, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)})
		mustOK(t, s.applyHistoryPrune(&res, pruneTestFrameTarget))
		if res.JournalFrames < 4 || res.VersionsPruned != 180 {
			t.Fatalf("frames %d pruned %d", res.JournalFrames, res.VersionsPruned)
		}
		if g := s.ns.gen; g == nil || !g.meta.Published || g.meta.Offset != s.journal.writeOffset {
			t.Fatal("no checkpoint covers the prune")
		}
		mustOK(t, s.Close())
		if !df100CheckPrunedState(t, dir, oracle) {
			t.Fatal("the reopened store still has a journal tail to replay")
		}
	})
	t.Run("below floor", func(t *testing.T) {
		dir := df100PruneSeed(t) // default floor: 180 versions are below it
		oracle := df100PruneOracle(t, dir)
		_, err := pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)}, true)
		mustOK(t, err)
		if df100CheckPrunedState(t, dir, oracle) {
			t.Fatal("a small prune published a checkpoint")
		}
	})
	t.Run("checkpoints off", func(t *testing.T) {
		df100LowFloor(t)
		dir := df100PruneSeed(t)
		oracle := df100PruneOracle(t, dir)
		s, err := openStore(dir, true, false)
		mustOK(t, err)
		res := mustPrunePlan(t, s, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)})
		mustOK(t, s.ApplyHistoryPrune(&res))
		mustOK(t, s.Close())
		if df100CheckPrunedState(t, dir, oracle) {
			t.Fatal("an open without checkpoint publication published one")
		}
	})
	t.Run("concurrent writes", func(t *testing.T) {
		// Online maintenance prunes while the store takes writes: archive records land before, inside
		// and after the checkpoint's freeze. The checkpoint plus its tail must equal a full replay.
		df100LowFloor(t)
		dir := df100PruneSeed(t)
		s, err := OpenStore(dir)
		mustOK(t, err)
		res := mustPrunePlan(t, s, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)})
		stop := make(chan struct{})
		done := make(chan error)
		go func() {
			for i := 0; ; i++ {
				select {
				case <-stop:
					done <- nil
					return
				default:
				}
				if _, err := s.PutObject("b", fmt.Sprintf("w/%d", i%7), []byte(fmt.Sprint(i)), "text/plain", nil); err != nil {
					done <- err
					return
				}
			}
		}()
		mustOK(t, s.applyHistoryPrune(&res, pruneTestFrameTarget))
		close(stop)
		mustOK(t, <-done)
		want := nsDump(t, s)
		mustOK(t, s.Close())
		assertCheckpointState(t, dir)
		if got := nsDump(t, checkpointTestOpen(t, dir, true)); got != want {
			t.Fatal("reopened state differs from the live one")
		}
	})
	t.Run("damaged checkpoint", func(t *testing.T) {
		df100LowFloor(t)
		dir := df100PruneSeed(t)
		oracle := df100PruneOracle(t, dir)
		_, err := pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)}, true)
		mustOK(t, err)
		ck := filepath.Join(dir, "journal", nsGenName)
		intact, err := os.ReadFile(ck)
		mustOK(t, err)
		for _, damage := range []func([]byte) []byte{
			func(b []byte) []byte { return b[:len(b)/2] },
			func(b []byte) []byte { b = bytes.Clone(b); b[len(b)/3] ^= 0x40; return b },
		} {
			mustOK(t, os.WriteFile(ck, damage(intact), 0o600))
			// Either the open refuses, or it serves exactly the oracle; never another namespace.
			if s, err := openStore(dir, false, true); err == nil {
				got := nsDump(t, s)
				s.Close()
				if got != oracle {
					t.Fatal("a damaged checkpoint served a different namespace")
				}
				t.Logf("damaged checkpoint: served the oracle")
			} else {
				t.Logf("damaged checkpoint: refused: %v", err)
			}
			s, err := openStore(dir, false, false)
			mustOK(t, err)
			if got := nsDump(t, s); got != oracle {
				t.Fatal("full replay beside a damaged checkpoint differs from the oracle")
			}
			s.Close()
		}
	})
}

// TestDF100PruneCheckpointCuts: a process killed after the prune's frames and anywhere in the
// checkpoint's publication reopens to the oracle, from the checkpoint and from a full replay alike.
func TestDF100PruneCheckpointCuts(t *testing.T) {
	if dir := os.Getenv("ZEROS3_TEST_DF100_PRUNE_CHILD"); dir != "" {
		nsPublishFloor = 32
		cut := os.Getenv("ZEROS3_TEST_DF100_PRUNE_CUT")
		testHook = func(point string) {
			if point == cut {
				os.Exit(93)
			}
		}
		pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)}, true)
		os.Exit(94)
	}
	for _, cut := range []string{hookPruneBeforeCheckpoint, hookNamespaceBeforeFreeze, hookNamespaceFrozen, hookNamespaceCheckpointSynced,
		hookNamespaceCheckpointRenamed, hookNamespaceBeforeSwap, hookNamespaceSwapped} {
		t.Run(cut, func(t *testing.T) {
			dir := df100PruneSeed(t)
			oracle := df100PruneOracle(t, dir)
			cmd := exec.Command(os.Args[0], "-test.run=^TestDF100PruneCheckpointCuts$")
			cmd.Env = append(os.Environ(), "ZEROS3_TEST_DF100_PRUNE_CHILD="+dir, "ZEROS3_TEST_DF100_PRUNE_CUT="+cut)
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 93 {
				t.Fatalf("did not reach cut %s: %v %s", cut, err, out)
			}
			covered := df100CheckPrunedState(t, dir, oracle)
			renamed := cut == hookNamespaceCheckpointRenamed || cut == hookNamespaceBeforeSwap || cut == hookNamespaceSwapped
			if covered != renamed {
				t.Fatalf("cut %s: checkpoint covers the prune = %v", cut, covered)
			}
		})
	}
}

// df100PageFiles is the set of files in the snapshot page store.
func df100PageFiles(t *testing.T, dir string) map[string]bool {
	t.Helper()
	ents, err := os.ReadDir(filepath.Join(dir, snapshotPagesDir))
	mustOK(t, err)
	out := map[string]bool{}
	for _, e := range ents {
		out[e.Name()] = true
	}
	return out
}

// TestDF100PagedPublishWriters: pages written by concurrent writers form exactly the published tree
// (no extra or missing files), the stored snapshot keeps its portable legacy identity, and a damaged
// shared page fails the publication without a descriptor.
func TestDF100PagedPublishWriters(t *testing.T) {
	s, dir := df89Store(t, true)
	df89Put(t, s, 3000, "a")
	ids := []string{df89Snap(t, s, "b", "p")}
	df89Put(t, s, 40, "b") // a clustered change: most pages are shared
	ids = append(ids, df89Snap(t, s, "b", "p"))
	live := map[string]bool{}
	for _, id := range ids {
		d, frame, err := s.readSnapshotFrame(id)
		mustOK(t, err)
		want, err := encodeSnapshotDescriptor(d)
		mustOK(t, err)
		if !bytes.Equal(frame, want) {
			t.Fatal("stored snapshot lost its portable identity")
		}
		raw, err := os.ReadFile(s.snapshotPath(id))
		mustOK(t, err)
		_, _, err = s.decodeStoredSnapshot(raw, func(sum [32]byte) { live[fmt.Sprintf("%x", sum)] = true })
		mustOK(t, err)
	}
	files := df100PageFiles(t, dir)
	if len(live) < 20 || len(files) != len(live) {
		t.Fatalf("%d page files for %d tree pages", len(files), len(live))
	}
	for name := range files {
		if !live[name] {
			t.Fatalf("page %s is in no tree", name)
		}
	}
	// Damage one shared page; an identical third snapshot must refuse to reuse it.
	for name := range files {
		mustOK(t, os.WriteFile(filepath.Join(dir, snapshotPagesDir, name), []byte("damaged"), 0o600))
		break
	}
	entries, err := s.captureSnapshotEntries("b", "p")
	mustOK(t, err)
	id := newUUIDv7()
	err = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
		CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "p", Entries: entries})
	if !errors.Is(err, errSnapshotCorrupt) {
		t.Fatalf("publication over a damaged shared page: %v", err)
	}
	if _, err := os.Stat(s.snapshotPath(id)); !os.IsNotExist(err) {
		t.Fatalf("a failed publication left a descriptor: %v", err)
	}
}

// TestDF100PagedPublishCut: a process killed while page writers run leaves no snapshot, only orphan
// pages that the page sweep removes; the store verifies clean and an earlier snapshot is intact.
func TestDF100PagedPublishCut(t *testing.T) {
	if dir := os.Getenv("ZEROS3_TEST_DF100_PAGE_CHILD"); dir != "" {
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		mustOK(t, s.enableSnapshotPages())
		df89Put(t, s, 3000, "c") // every leaf changes
		n := 0
		testHook = func(point string) {
			if point == hookSnapshotPageWrite {
				if n++; n == 9 {
					os.Exit(93)
				}
			}
		}
		df89Snap(t, s, "b", "p")
		os.Exit(94)
	}
	s, dir := df89Store(t, true)
	df89Put(t, s, 3000, "a")
	first := df89Snap(t, s, "b", "p")
	before := df100PageFiles(t, dir)
	mustOK(t, s.Close())
	cmd := exec.Command(os.Args[0], "-test.run=^TestDF100PagedPublishCut$")
	cmd.Env = append(os.Environ(), "ZEROS3_TEST_DF100_PAGE_CHILD="+dir)
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 93 {
		t.Fatalf("did not reach the cut: %v %s", err, out)
	}
	if len(df100PageFiles(t, dir)) <= len(before) {
		t.Fatal("the cut wrote no page")
	}
	r, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	snaps, err := r.listSnapshots()
	mustOK(t, err)
	if len(snaps) != 1 || snaps[0].SnapshotID != first {
		t.Fatalf("snapshots after the cut: %d", len(snaps))
	}
	mustOK(t, r.Close())
	report, err := sweepSnapshotPages(dir, true)
	mustOK(t, err)
	if report.Removed == 0 || len(df100PageFiles(t, dir)) != len(before) {
		t.Fatalf("sweep %+v left %d pages, want %d", report, len(df100PageFiles(t, dir)), len(before))
	}
	r, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer r.Close()
	if _, err := r.readSnapshot(first); err != nil {
		t.Fatal(err)
	}
	if v, err := r.Verify(true); err != nil || !v.OK() {
		t.Fatalf("verify: %v %+v", err, v.Issues)
	}
}

// TestDF100ReplayDebtCheckpoint: an owner whose few keys are overwritten many times (each overwrite also
// archives a version) publishes a checkpoint once the updates since the last one reach four times the
// namespace's rows, so a reopen replays only the suffix; below the floor nothing changes.
func TestDF100ReplayDebtCheckpoint(t *testing.T) {
	overwrite := func(t *testing.T, s *Store, rounds int) {
		t.Helper()
		for r := 0; r < rounds; r++ {
			for k := 0; k < 20; k++ {
				_, err := s.PutObject("b", fmt.Sprintf("k%02d", k), []byte(fmt.Sprintf("%d/%d", k, r)), "text/plain", nil)
				mustOK(t, err)
			}
		}
	}
	t.Run("published", func(t *testing.T) {
		old := nsDebtFloor
		nsDebtFloor = 400
		t.Cleanup(func() { nsDebtFloor = old })
		dir, s := mustCreateLocalStore(t)
		mustOK(t, s.CreateBucket("b"))
		overwrite(t, s, 60) // 2400 updates over 40 rows
		deadline := time.Now().Add(30 * time.Second)
		for {
			s.mu.Lock()
			g, busy := s.ns.gen, s.ns.busy
			s.mu.Unlock()
			if g != nil && g.meta.Published && !busy {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("no checkpoint was published for the replay debt")
			}
			time.Sleep(10 * time.Millisecond)
		}
		want := nsDump(t, s)
		end := s.journal.writeOffset
		mustOK(t, s.Close())
		assertCheckpointState(t, dir)
		r := checkpointTestOpen(t, dir, true)
		if nsDump(t, r) != want {
			t.Fatal("reopened namespace differs")
		}
		if g := r.ns.gen; g == nil || end-g.meta.Offset > end/2 {
			t.Fatalf("the reopen still replays most of the journal (%d of %d bytes)", end-r.ns.gen.meta.Offset, end)
		}
	})
	t.Run("below floor", func(t *testing.T) {
		_, s := mustCreateLocalStore(t)
		mustOK(t, s.CreateBucket("b"))
		overwrite(t, s, 60)
		s.mu.Lock()
		g := s.ns.gen
		s.mu.Unlock()
		if g != nil {
			t.Fatal("a small store published a checkpoint")
		}
	})
}

// df100CountRT counts requests by path, and commits that carry a snapshot witness.
type df100CountRT struct {
	base      http.RoundTripper
	mu        sync.Mutex
	paths     map[string]int
	witnessed int
}

func (c *df100CountRT) RoundTrip(r *http.Request) (*http.Response, error) {
	c.mu.Lock()
	c.paths[r.URL.Path]++
	if r.URL.Path == zeros3SyncCommitPath && r.GetBody != nil {
		if b, err := r.GetBody(); err == nil {
			body, _ := io.ReadAll(b)
			if bytes.Contains(body, []byte(`"witness_snapshot"`)) {
				c.witnessed++
			}
		}
	}
	c.mu.Unlock()
	return c.base.RoundTrip(r)
}

// df100RestoreRun is df89RestoreRun with the snapshot and the destination on one server (the CLI's
// same-store restore), so the commit can carry the witness: four rounds over an empty, resumed, partial
// and conflicting destination, the last with the snapshot deleted mid-run.
func df100RestoreRun(t *testing.T, width int, paged, commitWitness bool) ([]df89RestoreRound, *df100CountRT) {
	t.Helper()
	oldW, oldC := restoreLookahead, restoreCommitWitness
	restoreLookahead, restoreCommitWitness = width, commitWitness
	defer func() { restoreLookahead, restoreCommitWitness = oldW, oldC }()
	srv, _, cfg, closeFn := newSnapshotTestServer(t, "b", "d")
	defer closeFn()
	if paged {
		mustOK(t, srv.store.enableSnapshotPages())
	}
	const n = 30
	for i := range n {
		body := genRandomBytes(int64(8900+i%5), 3000+(i%5)*40000)
		_, err := srv.store.PutObject("b", fmt.Sprintf("src/k%03d", i), body, "text/x-df89", map[string]string{"i": fmt.Sprint(i)})
		mustOK(t, err)
	}
	snap, err := createSnapshotRemote(cfg, "b", "src")
	mustOK(t, err)
	counter := &df100CountRT{base: cfg.HTTPClient.Transport, paths: map[string]int{}}
	src := cfg
	src.HTTPClient = &http.Client{Transport: counter}
	dst := src
	dst.Bucket = "d"
	dkey := func(i int) string { return fmt.Sprintf("out/k%03d", i) }
	var rounds []df89RestoreRound
	for round := range 4 {
		switch round {
		case 2, 3:
			for i := round - 2; i < n; i += 3 {
				mustOK(t, srv.store.DeleteObject("d", dkey(i)))
			}
			if round == 2 {
				_, err := srv.store.PutObject("d", dkey(4), []byte("other"), "text/plain", nil)
				mustOK(t, err)
			}
		}
		var acks int
		withTestHook(t, func(point string) {
			if round == 3 && point == hookAfterAck {
				if acks++; acks == 10 {
					mustOK(t, srv.store.deleteSnapshot(snap.SnapshotID))
				}
			}
		})
		var before uint64
		for i := range n {
			if e, err := srv.store.lookupObject("d", dkey(i)); err == nil && e != nil {
				before = max(before, e.seq)
			}
		}
		res, err := restoreNamespace(restoreNamespaceConfig{Snapshot: src, SnapshotID: snap.SnapshotID, Dest: dst, DestPrefix: "out"})
		mustOK(t, err)
		withTestHook(t, nil)
		r := df89RestoreRound{result: fmt.Sprintf("discovered=%d replicated=%d failed=%d stats=%+v", res.Discovered, res.Replicated, res.Failed, res.Stats)}
		for _, f := range res.Failures {
			r.fails = append(r.fails, f.Key+": "+strings.ReplaceAll(f.Err.Error(), cfg.Endpoint, "EP"))
		}
		var lastSeq uint64
		for i := range n {
			e, m, err := srv.store.HeadObject("d", dkey(i))
			if err != nil {
				r.objects = append(r.objects, dkey(i)+" absent")
				continue
			}
			vs, _, err := srv.store.ListVersions("d", dkey(i))
			mustOK(t, err)
			published := e.seq > before
			if published {
				if e.seq <= lastSeq {
					t.Fatalf("width %d round %d: %s published out of snapshot order", width, round, dkey(i))
				}
				lastSeq = e.seq
			}
			r.objects = append(r.objects, fmt.Sprintf("%s etag=%s size=%d type=%s meta=%v history=%d published=%v",
				dkey(i), e.etag, e.size, e.contentType, m.Metadata, len(vs), published))
		}
		rounds = append(rounds, r)
	}
	return rounds, counter
}

// TestDF100RestoreCommitWitness: a same-store pipelined restore that sends its snapshot witness inside
// the commit is observably the sequential restore (outcomes, errors, statistics, bytes, metadata,
// history, publication order), including the snapshot deleted mid-run, and replaces the separate
// witness reads with witnessed commits.
func TestDF100RestoreCommitWitness(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			seq, _ := df100RestoreRun(t, 1, paged, false)
			if len(seq[3].fails) == 0 || len(seq[2].fails) == 0 || !strings.Contains(seq[2].fails[0], "conflict") {
				t.Fatalf("fixture does not exercise conflict and deletion: %+v / %+v", seq[2].fails, seq[3].fails)
			}
			for _, width := range []int{2, 8, 64} {
				for _, commitWitness := range []bool{false, true} {
					got, c := df100RestoreRun(t, width, paged, commitWitness)
					for r := range seq {
						if got[r].result != seq[r].result || !slices.Equal(got[r].fails, seq[r].fails) || !slices.Equal(got[r].objects, seq[r].objects) {
							t.Fatalf("width %d witness %v round %d differs from the sequential restore:\nseq  %s\n     %q\n     %q\ngot  %s\n     %q\n     %q",
								width, commitWitness, r, seq[r].result, seq[r].fails, seq[r].objects, got[r].result, got[r].fails, got[r].objects)
						}
					}
					if commitWitness != (c.witnessed > 0) {
						t.Fatalf("width %d witness %v: %d witnessed commits", width, commitWitness, c.witnessed)
					}
				}
			}
		})
	}
}
