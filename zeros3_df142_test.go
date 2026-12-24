package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math/rand/v2"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ---- unit 1: remote offload is fenced on the repository's registry (after F48) -------------------------

func df142Body(seed uint64, n int) []byte {
	rng := rand.New(rand.NewPCG(142, seed))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(rng.Uint32())
	}
	return b
}

func df142Read(s *Store, bucket, key string) ([]byte, error) {
	entry, sm, err := s.headServed(bucket, key)
	if err != nil || entry.size == 0 {
		return nil, err
	}
	rd := s.openServedReader(sm, byteRange{0, entry.size - 1})
	defer rd.close()
	var got []byte
	for {
		d, err := rd.next()
		if err == io.EOF {
			return got, nil
		}
		if err != nil {
			return got, err
		}
		got = append(got, d...)
	}
}

// df142LateWrite writes one key in dir and ages it into a cold pack.
func df142LateWrite(t *testing.T, dir, key string, body []byte) {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.PutObject("b", key, body, "application/octet-stream", nil); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if authCommitHook != nil && !g1Exempt.Load() { // retire-all: the live body is loose, pack it (as df38Store)
		if _, err := compactStore(dir, authCompactOpts()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
}

func df142Offload(t *testing.T, dir string) (RemoteOffloadReport, error) {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	return s.remoteOffload(opt)
}

func df142Expect(t *testing.T, dir, key string, body []byte) {
	t.Helper()
	closeRemoteStore(dir)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close(); closeRemoteStore(dir) }()
	if got, err := df142Read(s, "b", key); err != nil || !bytes.Equal(got, body) {
		t.Fatalf("%s on %s: read %d bytes, err %v", key, dir, len(got), err)
	}
}

// A superseded managed owner keeps its directory binding. It must not upload
// what the new owner would collect, and must keep its own pack.
func TestDF142SupersededOwnerOffload(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df142a", 6, 0)
	art := filepath.Join(t.TempDir(), "art")
	df38Backup(t, dir, art)
	owner := filepath.Join(t.TempDir(), "owner")
	if rep := df38Restore(t, art, owner, remoteRoleOwner); rep.OwnerEpoch != 2 {
		t.Fatalf("takeover: %+v", rep)
	}
	late := df142Body(1, 1_100_000)
	df142LateWrite(t, dir, "late", late)
	before := df38PayloadKeys(t, owner)
	if rep, err := df142Offload(t, dir); err == nil || !strings.Contains(err.Error(), "ownership moved") || rep.Packs != 0 {
		t.Fatalf("a superseded owner offloaded: %+v %v", rep, err)
	}
	if after := df38PayloadKeys(t, owner); len(after) != len(before) {
		t.Fatalf("the refused offload uploaded: %d -> %d objects", len(before), len(after))
	}
	if c, err := df38Collect(t, owner); err != nil || len(c.Deleted) != 0 {
		t.Fatalf("new owner collect: %+v %v", c, err)
	}
	df142Expect(t, dir, "late", late)
	df38Read(t, owner, bodies)
	// The new owner offloads as before: one registry read, and one per object.
	df142LateWrite(t, owner, "new", df142Body(2, 1_100_000))
	rep, err := df142Offload(t, owner)
	if err != nil || rep.Packs == 0 {
		t.Fatalf("new owner offload: %+v %v", rep, err)
	}
	t.Logf("%d objects: %d GETs, %d HEADs", rep.Objects, rep.Remote.Gets, rep.Remote.Heads)
}

// A takeover between the verified upload and the stubs: the pack stays local
// and the uploaded object is an orphan the new owner may collect.
func TestDF142TakeoverDuringOffload(t *testing.T) {
	df167OneObject(t) // one orphan; TestDF167FenceCoversTheBatch has several
	r := newDF22Remote(t)
	dir, _ := df38Setup(t, r, "df142b", 4, 0)
	art := filepath.Join(t.TempDir(), "art")
	df38Backup(t, dir, art)
	late := df142Body(3, 1_100_000)
	df142LateWrite(t, dir, "late", late)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	stubbed := s.remoteStatus().RemotePacks
	s.Close()
	owner := filepath.Join(t.TempDir(), "owner")
	took := false
	withTestHook(t, func(point string) {
		if point == hookRemoteVerified && !took {
			took = true
			df38Restore(t, art, owner, remoteRoleOwner)
		}
	})
	if rep, err := df142Offload(t, dir); !took || err == nil || !strings.Contains(err.Error(), "ownership moved") {
		t.Fatalf("offload across a takeover: took=%v %+v %v", took, rep, err)
	}
	withTestHook(t, nil)
	if c, err := df38Collect(t, owner); err != nil || len(c.Deleted) != 1 {
		t.Fatalf("new owner collect (the orphan upload): %+v %v", c, err)
	}
	df142Expect(t, dir, "late", late)
	if s, err = OpenStore(dir); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if st := s.remoteStatus(); st.RemotePacks != stubbed {
		t.Fatalf("a superseded pack was stubbed: %+v", st)
	}
}

// A plain copy made before its repository was managed has no managed state to
// check, but the registry shows that another directory collects there.
func TestDF142UnmanagedCopyOffload(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df142c", 4, 0)
	old := filepath.Join(t.TempDir(), "old")
	if _, err := captureStore(dir, old, io.Discard, nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(old, remoteManagedName)); err != nil {
		t.Fatal(err)
	}
	late := df142Body(4, 1_100_000)
	df142LateWrite(t, old, "late", late)
	if rep, err := df142Offload(t, old); err == nil || !strings.Contains(err.Error(), "another store directory manages") || rep.Packs != 0 {
		t.Fatalf("an unmanaged copy offloaded into a managed repository: %+v %v", rep, err)
	}
	if c, err := df38Collect(t, dir); err != nil || len(c.Deleted) != 0 {
		t.Fatalf("owner collect: %+v %v", c, err)
	}
	df142Expect(t, old, "late", late)
	df38Read(t, dir, bodies)
}

// TestDF142WriterChild is the second process of TestDF142OneWriterProcess.
func TestDF142WriterChild(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF142_CHILD")
	if dir == "" {
		return // only as a child process
	}
	s, err := OpenStore(dir)
	if errors.Is(err, errWriterOwned) {
		fmt.Println("refused")
		return
	} else if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.PutObject("b", "child", []byte("child"), "x/y", nil); err != nil {
		t.Fatal(err)
	}
	fmt.Println("wrote")
}

// Two writing processes would each append at their own idea of the journal's
// end and overwrite acknowledged frames: the second one is refused.
func TestDF142OneWriterProcess(t *testing.T) {
	dir := t.TempDir()
	child := func(want string) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestDF142WriterChild$", "-test.v")
		cmd.Env = append(os.Environ(), "ZEROS3_DF142_CHILD="+dir)
		if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), want) {
			t.Fatalf("child: want %q: %v\n%s", want, err, out)
		}
	}
	for _, segments := range []bool{true, false} {
		old := smallObjectSegments
		smallObjectSegments = segments
		s, err := OpenStore(dir)
		smallObjectSegments = old
		if err != nil {
			t.Fatal(err)
		}
		s.CreateBucket("b")
		for i := range 3 {
			child("refused")
			if _, err := s.PutObject("b", fmt.Sprint(i), []byte{byte(i)}, "x/y", nil); err != nil {
				t.Fatal(err)
			}
		}
		if ro, err := OpenStoreShared(dir); err != nil { // readers are not writers
			t.Fatal(err)
		} else {
			ro.Close()
		}
		s.Close()
		child("wrote") // a clean close ends the role; so does the end of a process
	}
	df142Expect(t, dir, "child", []byte("child"))
	df142Expect(t, dir, "2", []byte{2})
}

// ---- unit 2: planned handoff ------------------------------------------------------------------------------

type df142Fix struct {
	dir     string
	bodies  map[string][]byte
	snap    string
	upload  string
	history int
}

// df142Store builds a store with current objects, an overwritten and a deleted
// key, a snapshot, an unfinished multipart upload, a hot and a cold pack and
// loose or segment records.
func df142Store(t *testing.T) *df142Fix {
	t.Helper()
	x := &df142Fix{dir: filepath.Join(t.TempDir(), "S"), bodies: map[string][]byte{}}
	open := func() *Store {
		s, err := OpenStore(x.dir)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	put := func(s *Store, k string, b []byte) {
		if _, err := s.PutObject("b", k, b, "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
		x.bodies[k] = b
	}
	s := open()
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	for i := range 4 {
		put(s, fmt.Sprintf("k%d", i), df142Body(uint64(10+i), 50_000+i*170_000))
	}
	put(s, "text", bytes.Repeat([]byte("a planned handoff moves the whole store. "), 9000))
	s.Close()
	if _, err := compactStore(x.dir, authCompactOpts()); err != nil {
		t.Fatal(err)
	}
	if _, err := tierMove(x.dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	s = open()
	put(s, "k0", append(bytes.Clone(x.bodies["k0"][:20_000]), df142Body(30, 40_000)...))
	entries, err := s.captureSnapshotEntries("b", "")
	if err != nil {
		t.Fatal(err)
	}
	snap := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
	if err := s.publishSnapshot(snap); err != nil {
		t.Fatal(err)
	}
	x.snap = snap.SnapshotID
	if err := s.DeleteObject("b", "k3"); err != nil {
		t.Fatal(err)
	}
	delete(x.bodies, "k3")
	put(s, "big", df142Body(40, 900_000))
	put(s, "tiny", []byte("t"))
	if x.upload, err = s.CreateMultipartUpload("b", "mp", "text/plain", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UploadPart("b", "mp", x.upload, 1, df142Body(50, 300_000)); err != nil {
		t.Fatal(err)
	}
	h, err := s.snapshotHistory()
	if err != nil {
		t.Fatal(err)
	}
	x.history = len(h)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	return x
}

// check reads everything the fixture put in the store from dir.
func (x *df142Fix) check(t *testing.T, dir string) {
	t.Helper()
	s, err := OpenStoreShared(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for k, want := range x.bodies {
		if got, err := df142Read(s, "b", k); err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s on %s: %d bytes, %v", k, dir, len(got), err)
		}
	}
	if _, err := df142Read(s, "b", "k3"); err == nil {
		t.Fatalf("deleted key visible on %s", dir)
	}
	if h, err := s.snapshotHistory(); err != nil || len(h) != x.history {
		t.Fatalf("%s: %d history versions, want %d (%v)", dir, len(h), x.history, err)
	}
	if d, err := s.readSnapshot(x.snap); err != nil || len(d.Entries) != 5 {
		t.Fatalf("%s: snapshot %v", dir, err)
	}
	if p, err := s.ListParts("b", "mp", x.upload); err != nil || len(p) != 1 {
		t.Fatalf("%s: upload parts %v %v", dir, p, err)
	}
	if rr, err := s.reachabilityScan(true, nil); err != nil || !rr.OK() {
		t.Fatalf("%s deep: %+v %v", dir, rr, err)
	}
}

// df142Tree maps every path of a store to its content ("dir" for a directory).
func df142Tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	m := map[string]string{}
	var walk func(rel string)
	walk = func(rel string) {
		ents, err := os.ReadDir(filepath.Join(dir, rel))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ents {
			r := filepath.Join(rel, e.Name())
			fi, err := os.Stat(filepath.Join(dir, r))
			if err != nil {
				t.Fatal(err)
			}
			if fi.IsDir() {
				m[r] = "dir"
				walk(r)
				continue
			}
			b, err := os.ReadFile(filepath.Join(dir, r))
			if err != nil {
				t.Fatal(err)
			}
			m[r] = fi.ModTime().String() + "\x00" + string(b)
		}
	}
	walk("")
	delete(m, "LOCK")
	return m
}

func df142Same(t *testing.T, what string, a, b map[string]string, except ...string) {
	t.Helper()
	for _, m := range []map[string]string{a, b} {
		for k := range m {
			if a[k] != b[k] && !slices.Contains(except, k) {
				t.Errorf("%s: %s differs", what, k)
			}
		}
	}
}

// df142Refuses requires every kind of writer to be refused on dir.
func df142Refuses(t *testing.T, dir string) {
	t.Helper()
	zero := 0
	for name, fn := range map[string]func() error{
		"open": func() error {
			s, err := OpenStore(dir)
			if err == nil {
				s.Close()
			}
			return err
		},
		"maintain": func() error {
			s, err := openStoreWith(dir, true, true, true)
			if err == nil {
				s.Close()
			}
			return err
		},
		"gc":      func() error { _, err := gcCollect(dir, true); return err },
		"compact": func() error { _, err := compactStore(dir, defaultCompactOptions()); return err },
		"repack": func() error {
			_, err := repackStore(dir, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 50})
			return err
		},
		"prune": func() error {
			_, err := pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &zero}, true)
			return err
		},
		"tier move": func() error {
			_, err := tierMove(dir, tierMoveOptions{From: tierCold, To: tierHot, All: true, Apply: true})
			return err
		},
		"tier init": func() error { _, err := tierInit(dir, tierWarm); return err },
		"tier policy": func() error {
			_, err := tierPolicyAdmin(dir, func(*tierPolicy) (string, error) { return "", nil })
			return err
		},
		"seal":    func() error { _, err := sealJournalStore(dir, false, 1); return err },
		"unseal":  func() error { _, err := unsealJournalStore(dir); return err },
		"salvage": func() error { _, err := salvageJournal(dir, 0, true); return err },
		"pages":   func() error { _, err := sweepSnapshotPages(dir, true); return err },
		"remote":  func() error { return RemoteInit(dir, remoteConfig{Endpoint: "http://127.0.0.1:1", Bucket: "xyz"}) },
	} {
		// A stage that has only its record is not a store yet.
		if err := fn(); !errors.Is(err, errHandedOff) && !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: %s returned %v", dir, name, err)
		}
	}
}

func df142Move(t *testing.T, src, dst string) HandoffReport {
	t.Helper()
	rep, err := HandoffMove(src, dst, false)
	if err != nil {
		t.Fatalf("move %s to %s: %v", src, dst, err)
	}
	if rep.State != handoffOwner {
		t.Fatalf("move: %+v", rep)
	}
	return rep
}

func TestDF142MoveExact(t *testing.T) {
	x := df142Store(t)
	// A tier root on another mount: its packs move, the link does not.
	mount := filepath.Join(t.TempDir(), "cold")
	if err := os.Rename(filepath.Join(x.dir, "tiers", "cold"), mount); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(mount, filepath.Join(x.dir, "tiers", "cold")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(x.dir, "tmp", "leftover"), []byte("staging"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(x.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(x.dir, "manifests"), 0o750); err != nil {
		t.Fatal(err)
	}
	x.check(t, x.dir)
	before := df142Tree(t, x.dir)
	dst := filepath.Join(t.TempDir(), "new", "D")
	rep := df142Move(t, x.dir, dst)
	if rep.Epoch != 1 || !slices.Equal(rep.TierLinks, []string{"tiers/cold"}) || rep.CopiedBytes < rep.Bytes || rep.VerifiedBytes < rep.Bytes {
		t.Fatalf("report %+v", rep)
	}
	for d, mode := range map[string]fs.FileMode{"": 0o700, "manifests": 0o750} {
		if fi, err := os.Stat(filepath.Join(dst, d)); err != nil || fi.Mode().Perm() != mode {
			t.Errorf("mode of destination %q: %v, want %v (%v)", d, fi.Mode().Perm(), mode, err)
		}
	}
	after := df142Tree(t, dst)
	df142Same(t, "destination", before, after, handoffName, "tmp/leftover", "FORMAT.json")
	if body := func(s string) string { _, b, _ := strings.Cut(s, "\x00"); return b }; body(before["FORMAT.json"]) != body(after["FORMAT.json"]) {
		t.Error("the destination's FORMAT.json differs from the unsealed source's")
	}
	if _, err := os.Lstat(dst + handoffStageSuffix); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("staging directory left behind: %v", err)
	}
	x.check(t, dst)

	// The source: reads only, and reading it changes nothing.
	sealed := df142Tree(t, x.dir)
	df142Same(t, "source", before, sealed, handoffName, "FORMAT.json")
	df142Refuses(t, x.dir)
	x.check(t, x.dir)
	s, err := OpenStoreShared(x.dir)
	if err != nil {
		t.Fatal(err)
	}
	srv, signer := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(srv)
	for _, c := range []struct {
		method, path string
		status       int
	}{{"GET", "/b/k1", 200}, {"GET", "/b?list-type=2", 200}, {"PUT", "/b/new", 403}, {"DELETE", "/b/k1", 403}, {"POST", "/b/mp2?uploads", 403}, {"POST", maintenancePathForTest, 403}} {
		resp := doSignedRequest(t, ts.Client(), ts.URL, signer, c.method, c.path, nil, nil)
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != c.status {
			t.Errorf("%s %s on the source: %d, want %d", c.method, c.path, resp.StatusCode, c.status)
		}
	}
	ts.Close()
	s.Close()
	df142Same(t, "served source", sealed, df142Tree(t, x.dir))

	// Final: no cancel, no second destination, and the same move is a no-op.
	if _, err := HandoffCancel(x.dir, true); err == nil || !strings.Contains(err.Error(), "handed off to") {
		t.Errorf("cancel after the commit: %v", err)
	}
	other := filepath.Join(t.TempDir(), "E")
	if _, err := HandoffMove(x.dir, other, false); err == nil || !strings.Contains(err.Error(), "handed off to") {
		t.Errorf("second destination: %v", err)
	}
	if rep, err := HandoffMove(x.dir, dst, false); err != nil || !rep.AlreadyDone {
		t.Errorf("rerun: %+v %v", rep, err)
	}

	// The destination is an ordinary store, and can be handed off in turn.
	s, err = OpenStore(dst)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.PutObject("b", "after", []byte("after"), "text/plain", nil); err != nil {
		t.Fatal(err)
	}
	s.Close()
	x.bodies["after"] = []byte("after")
	if rep, err := HandoffSeal(dst); err != nil || rep.State != handoffSealed || rep.Epoch != 1 {
		t.Fatalf("seal: %+v %v", rep, err)
	}
	df142Refuses(t, dst)
	if _, err := HandoffCancel(dst, false); err != nil {
		t.Fatal(err)
	}
	if h, err := readHandoff(dst); err != nil || h.State != handoffOwner || h.Epoch != 1 || h.TreeSHA256 != rep.TreeSHA256 {
		t.Fatalf("a cancelled seal must bring back the earlier record: %+v %v", h, err)
	}
	if rep := df142Move(t, dst, other); rep.Epoch != 2 {
		t.Fatalf("second handoff: %+v", rep)
	}
	df142Refuses(t, dst)
	x.check(t, other)
}

const maintenancePathForTest = "/_zeros3/v1/maintenance"

// A crash at any step leaves exactly one directory that can become the
// writer: the source before the commit, the destination after it.
func TestDF142MoveCrash(t *testing.T) {
	for _, point := range []string{hookHandoffRecorded, hookHandoffSealed, hookHandoffCopied, hookHandoffVerified, hookHandoffCommitted, hookHandoffUnfenced, hookHandoffActivated} {
		t.Run(point, func(t *testing.T) {
			x := df142Store(t)
			orig := df142Tree(t, x.dir)
			dst := filepath.Join(t.TempDir(), "D")
			crash := func() {
				fired := false
				withTestHook(t, func(p string) {
					if p == point && !fired {
						fired = true
						panic(simulatedCrash{})
					}
				})
				runExpectingSimulatedCrash(t, func() { HandoffMove(x.dir, dst, false) })
				withTestHook(t, nil)
			}
			crash()
			committed := point == hookHandoffCommitted || point == hookHandoffUnfenced || point == hookHandoffActivated
			df142Refuses(t, x.dir)
			if _, err := os.Lstat(dst); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("the crash published a destination: %v", err)
			}
			stage := dst + handoffStageSuffix
			if point != hookHandoffActivated { // the activated copy is the owner already, only unnamed
				df142Refuses(t, stage)
				if s, err := OpenStoreShared(stage); !errors.Is(err, errHandedOff) {
					if err == nil {
						s.Close()
					}
					t.Fatalf("a staged copy opened: %v", err)
				}
			}
			// Builds that do not know the record see at most one writer too: the
			// source is fenced, and so is the staged copy until the commit.
			fenced := func(dir string) bool {
				f, err := readStoreFormat(dir)
				return errors.Is(err, fs.ErrNotExist) || err == nil && slices.Contains(f.Features, handoffFeature)
			}
			if point != hookHandoffRecorded && !fenced(x.dir) || !committed && !fenced(stage) {
				t.Fatal("an older build could open the store for writing")
			}
			x.check(t, x.dir)
			_, err := HandoffCancel(x.dir, false)
			if committed != (err != nil) {
				t.Fatalf("cancel (committed %v): %v", committed, err)
			}
			if !committed {
				// Exactly the store as it was, writable, and another crash away.
				now := df142Tree(t, x.dir)
				df142Same(t, "cancelled source", orig, now, "FORMAT.json")
				if a, b := orig["FORMAT.json"], now["FORMAT.json"]; a[strings.IndexByte(a, 0):] != b[strings.IndexByte(b, 0):] {
					t.Error("cancel left another FORMAT.json")
				}
				s, err := OpenStore(x.dir)
				if err != nil {
					t.Fatal(err)
				}
				x.bodies["tiny"] = []byte("written after the cancelled handoff")
				if _, err := s.PutObject("b", "tiny", x.bodies["tiny"], "text/plain", nil); err != nil {
					t.Fatal(err)
				}
				x.history++
				s.Close()
				crash()
			}
			rep := df142Move(t, x.dir, dst)
			if point == hookHandoffCopied && rep.ReusedBytes == 0 {
				t.Errorf("the rerun copied everything again: %+v", rep)
			}
			x.check(t, dst)
			df142Refuses(t, x.dir)
		})
	}
}

func TestDF142CancelCrash(t *testing.T) {
	x := df142Store(t)
	if _, err := HandoffSeal(x.dir); err != nil {
		t.Fatal(err)
	}
	withTestHook(t, func(p string) {
		if p == hookHandoffUnfenced {
			panic(simulatedCrash{})
		}
	})
	runExpectingSimulatedCrash(t, func() { HandoffCancel(x.dir, false) })
	withTestHook(t, nil)
	df142Refuses(t, x.dir) // the record still seals it
	if _, err := HandoffCancel(x.dir, false); err != nil {
		t.Fatal(err)
	}
	x.check(t, x.dir)
	df142Expect(t, x.dir, "tiny", x.bodies["tiny"])
}

// The authority is the sealed directory itself, with an intact record.
func TestDF142RefusedSources(t *testing.T) {
	x := df142Store(t)
	dst := filepath.Join(t.TempDir(), "D")
	if _, err := HandoffMove(x.dir, filepath.Join(x.dir, "inside"), false); err == nil {
		t.Error("a destination inside the source was accepted")
	}
	// State this build's handoff does not know (a later feature's file), and a
	// protection configuration it cannot read, refuse before anything changes.
	for _, name := range []string{"LATER.json", protConfigName} {
		alien := filepath.Join(x.dir, name)
		if err := os.WriteFile(alien, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, prepare := range []bool{true, false} {
			if _, err := HandoffMove(x.dir, dst, prepare); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("unknown state %s (prepare %v): %v", name, prepare, err)
			}
		}
		if _, err := HandoffSeal(x.dir); err == nil {
			t.Errorf("a store with unknown state %s was sealed", name)
		}
		os.Remove(alien)
	}
	s, err := OpenStore(x.dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := HandoffSeal(x.dir); err == nil {
		t.Error("an open store was sealed")
	}
	if h, err := readHandoff(x.dir); h != nil || err != nil {
		t.Errorf("a refused seal left a record: %+v %v", h, err)
	}
	s.Close()
	if _, err := HandoffSeal(x.dir); err != nil {
		t.Fatal(err)
	}
	cp := filepath.Join(t.TempDir(), "copy")
	if err := os.CopyFS(cp, os.DirFS(x.dir)); err != nil {
		t.Fatal(err)
	}
	for name, fn := range map[string]func() error{
		"move":   func() error { _, err := HandoffMove(cp, dst, false); return err },
		"seal":   func() error { _, err := HandoffSeal(cp); return err },
		"cancel": func() error { _, err := HandoffCancel(cp, false); return err },
	} {
		if err := fn(); err == nil || !strings.Contains(err.Error(), "copy of the sealed store") {
			t.Errorf("%s of a copied sealed store: %v", name, err)
		}
	}
	df142Refuses(t, cp)
	// The operator's word can lift a seal whose directory changed identity.
	cp2 := filepath.Join(t.TempDir(), "copy2")
	if err := os.CopyFS(cp2, os.DirFS(x.dir)); err != nil {
		t.Fatal(err)
	}
	if rep, err := HandoffCancel(cp2, true); err != nil || rep.State != "cancelled" {
		t.Errorf("confirmed cancel: %+v %v", rep, err)
	}
	x.check(t, cp2)
	// A lost record leaves the fence; a damaged one refuses both kinds of open.
	os.Remove(filepath.Join(cp, handoffName))
	df142Refuses(t, cp)
	if _, err := HandoffCancel(cp, false); err == nil {
		t.Error("cancel without a record")
	}
	x.check(t, cp)
	rec, _ := os.ReadFile(filepath.Join(x.dir, handoffName))
	os.WriteFile(filepath.Join(cp, handoffName), bytes.Replace(rec, []byte(`"epoch":0`), []byte(`"epoch":1`), 1), 0o644)
	df142Refuses(t, cp)
	if _, err := OpenStoreShared(cp); !errors.Is(err, errHandedOff) {
		t.Errorf("open beside a damaged record: %v", err)
	}
	// Someone else's staging or destination directory is never touched.
	os.MkdirAll(dst+handoffStageSuffix, 0o755)
	os.WriteFile(filepath.Join(dst+handoffStageSuffix, "mine"), nil, 0o644)
	if _, err := HandoffMove(x.dir, dst, false); err == nil || !strings.Contains(err.Error(), "not a staged handoff") {
		t.Errorf("foreign staging directory: %v", err)
	}
	os.RemoveAll(dst + handoffStageSuffix)
	os.MkdirAll(dst, 0o755)
	if _, err := HandoffMove(x.dir, dst, false); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("existing destination: %v", err)
	}
	os.Remove(dst)
	df142Move(t, x.dir, dst)
	x.check(t, dst)
}

func TestDF142RemoteStoreRefused(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df142d", 3, 0)
	dst := filepath.Join(t.TempDir(), "D")
	try := func(what string) {
		t.Helper()
		if _, err := HandoffMove(dir, dst, false); err == nil || !strings.Contains(err.Error(), "remote") {
			t.Errorf("%s: %v", what, err)
		}
		if _, err := HandoffSeal(dir); err == nil {
			t.Errorf("%s was sealed", what)
		}
		if _, err := os.Lstat(dst + handoffStageSuffix); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s was staged: %v", what, err)
		}
	}
	try("a managed owner")
	df38Read(t, dir, bodies)
	os.Remove(filepath.Join(dir, remoteManagedName))
	try("a store with a remote")
	os.Remove(filepath.Join(dir, remoteConfigName))
	try("a store with offloaded packs")
}

// The staged copy is trusted for nothing: rot in a prepared pack is copied
// again, foreign files go, and a damaged source pack refuses the move.
func TestDF142PreparedCopyIsProven(t *testing.T) {
	x := df142Store(t)
	dst := filepath.Join(t.TempDir(), "D")
	stage := dst + handoffStageSuffix
	if rep, err := HandoffMove(x.dir, dst, true); err != nil || rep.State != handoffStaged || rep.CopiedBytes == 0 {
		t.Fatalf("prepare: %+v %v", rep, err)
	}
	df142Refuses(t, stage)
	packs, _ := filepath.Glob(filepath.Join(stage, "tiers", "cold", "packs", "*.pack"))
	if len(packs) == 0 {
		t.Fatal("no staged pack")
	}
	flip := func(p string) {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		f, err := os.OpenFile(p, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		var b [1]byte
		f.ReadAt(b[:], fi.Size()/2)
		b[0] ^= 1
		f.WriteAt(b[:], fi.Size()/2)
		os.Chtimes(p, fi.ModTime(), fi.ModTime())
	}
	flip(packs[0])
	os.WriteFile(filepath.Join(stage, "packs", strings.Repeat("ab", 32)+".pack"), []byte("foreign"), 0o644)
	os.MkdirAll(filepath.Join(stage, "chunks", "zz", "deep"), 0o755)

	src := filepath.Join(x.dir, "tiers", "cold", "packs", filepath.Base(packs[0]))
	flip(src)
	if _, err := HandoffMove(x.dir, dst, false); err == nil || !strings.Contains(err.Error(), "source's pack is damaged") {
		t.Fatalf("a damaged source pack: %v", err)
	}
	if h, _ := readHandoff(x.dir); h == nil || h.State != handoffSealed {
		t.Fatalf("source after the refusal: %+v", h)
	}
	flip(src) // repaired
	rep := df142Move(t, x.dir, dst)
	if rep.CopiedBytes == 0 || rep.CopiedBytes >= rep.Bytes {
		t.Errorf("only the damaged pack and the small files are copied again: %+v", rep)
	}
	if rep.SourceReadBytes >= rep.Bytes {
		t.Errorf("prepared packs were read from the sealed source: %+v", rep)
	}
	df142Same(t, "destination", df142Tree(t, x.dir), df142Tree(t, dst), handoffName, "FORMAT.json")
	x.check(t, dst)
}

// Prepare runs beside a writer and its maintenance; writers then race the seal.
// Every acknowledged write is in the destination, and none is accepted after.
func TestDF142PrepareAndSealUnderWrites(t *testing.T) {
	x := df142Store(t)
	dst := filepath.Join(t.TempDir(), "D")
	s, err := openStoreWith(x.dir, true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	var mu sync.Mutex
	var wg sync.WaitGroup
	acked := maps.Clone(x.bodies)
	wg.Go(func() {
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			k, b := fmt.Sprintf("w%d", i%7), df142Body(uint64(1000+i), 30_000+i%5*90_000)
			if _, err := s.PutObject("b", k, b, "x/y", nil); err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			acked[k] = b
			mu.Unlock()
			if i%10 == 9 {
				opt := defaultMaintOptions()
				opt.Wait = time.Minute
				s.sealSegments()
				if _, err := s.maintainOnline(t.Context(), opt); err != nil {
					t.Error(err)
				}
			}
		}
	})
	for range 5 {
		if rep, err := HandoffMove(x.dir, dst, true); err != nil {
			t.Fatalf("prepare beside a writer: %+v %v", rep, err)
		}
		if _, err := HandoffMove(x.dir, dst, false); err == nil {
			t.Fatal("moved a store that is open for writing")
		}
	}
	close(stop)
	wg.Wait()
	s.Close()

	// Short-lived writers race the seal; those that get in are acknowledged.
	refused := false
	wg.Go(func() {
		for i := 0; ; i++ {
			time.Sleep(time.Duration(rand.IntN(3)) * time.Millisecond) // the locks are try-locks: leave gaps
			s, err := OpenStore(x.dir)
			if errors.Is(err, errHandedOff) {
				refused = true
				return
			}
			if errors.Is(err, errMaintOwned) {
				continue // the seal holds the writer lock
			}
			if err != nil {
				t.Error(err)
				return
			}
			k, b := fmt.Sprintf("r%d", i), df142Body(uint64(5000+i), 2000)
			if _, err := s.PutObject("b", k, b, "x/y", nil); err != nil {
				t.Error(err)
			} else {
				acked[k] = b
			}
			s.Close()
		}
	})
	time.Sleep(20 * time.Millisecond)
	for start := time.Now(); ; {
		if _, err := HandoffMove(x.dir, dst, false); err == nil {
			break
		} else if h, _ := readHandoff(x.dir); h != nil {
			t.Fatalf("sealed but not moved: %v", err)
		} else if time.Since(start) > 5*time.Second {
			t.Fatalf("never moved: %v", err)
		}
	}
	wg.Wait()
	if !refused {
		t.Fatal("the writer was not refused")
	}
	d, err := OpenStore(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for k, want := range acked {
		if got, err := df142Read(d, "b", k); err != nil || !bytes.Equal(got, want) {
			t.Fatalf("acknowledged %s: %d bytes, %v", k, len(got), err)
		}
	}
	t.Logf("%d acknowledged keys", len(acked))
}

// Two moves of one store: one destination.
func TestDF142ConcurrentMoves(t *testing.T) {
	x := df142Store(t)
	base := t.TempDir()
	var wg sync.WaitGroup
	var won atomic.Int32
	for i := range 4 {
		wg.Go(func() {
			for start := time.Now(); ; {
				_, err := HandoffMove(x.dir, filepath.Join(base, fmt.Sprint(i)), false)
				if err == nil {
					won.Add(1)
				} else if time.Since(start) > 5*time.Second {
					t.Errorf("never moved: %v", err)
				} else if !strings.Contains(err.Error(), "handed off to") {
					continue
				}
				return
			}
		})
	}
	wg.Wait()
	writers := 0
	for i := range 4 {
		d := filepath.Join(base, fmt.Sprint(i))
		if _, err := os.Lstat(d); err == nil {
			writers++
			x.check(t, d)
		} else if _, err := os.Lstat(d + handoffStageSuffix); err == nil {
			df142Refuses(t, d+handoffStageSuffix)
		}
	}
	if won.Load() != 1 || writers != 1 {
		t.Fatalf("%d moves succeeded, %d destinations", won.Load(), writers)
	}
}

// The seam a prepared copy rests on: a pack file that hashes to its name and
// ends in the source's footer is the source's file. Every single-byte change
// of both identity forms, and a truncation, must fail.
func TestDF142PackProofCoversEveryByte(t *testing.T) {
	g1CDCSpecific(t, "hook") // the packs' raw and compressed records are the fixture
	for _, form := range []string{"rooted", "body"} {
		dir := filepath.Join(t.TempDir(), "S")
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		s.CreateBucket("b")
		for i := range 3 {
			body := df142Body(uint64(700+i), 1500)
			if form == "body" {
				body = nil // compressed records keep the body digest
				for _, c := range df142Body(uint64(800+i), 3000) {
					body = append(body, "abcdefgh"[c%8], ' ')
				}
			}
			if _, err := s.PutObject("b", fmt.Sprint(i), body, "x/y", nil); err != nil {
				t.Fatal(err)
			}
		}
		s.Close()
		if _, err := compactStore(dir, authCompactOpts()); err != nil {
			t.Fatal(err)
		}
		if form == "body" {
			if _, err := repackStore(dir, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 50, Compress: true, Recompress: true}); err != nil {
				t.Fatal(err)
			}
		}
		packs, _ := filepath.Glob(filepath.Join(dir, "packs", "*.pack"))
		if len(packs) == 0 {
			t.Fatal("no pack")
		}
		for _, p := range packs {
			id := handoffPackID("packs/" + filepath.Base(p))
			data, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			size := int64(len(data))
			foot, err := packFooterBytes(p, size)
			if err != nil {
				t.Fatal(err)
			}
			f, err := os.OpenFile(p, os.O_RDWR, 0)
			if err != nil {
				t.Fatal(err)
			}
			ident, err := readPackIndexIdentity(f, size)
			if err != nil {
				t.Fatal(err)
			}
			buf := make([]byte, 1<<16)
			exact := func() bool {
				got, err := packFooterBytes(p, size)
				return err == nil && got == foot && proveHandoffPack(p, id, size, buf) == nil
			}
			if !exact() {
				t.Fatalf("%s: a good pack %s does not prove: %v", form, p, proveHandoffPack(p, id, size, buf))
			}
			for off := range size {
				f.WriteAt([]byte{data[off] ^ 0x10}, off)
				if exact() {
					t.Fatalf("%s pack (rooted %v): a change at byte %d of %d passes", form, ident.rooted, off, size)
				}
				f.WriteAt(data[off:off+1], off)
			}
			f.Truncate(size - 1)
			if exact() {
				t.Fatal("a truncated pack passes")
			}
			f.Close()
			if ident.rooted != (form == "rooted") {
				t.Fatalf("%s fixture: rooted %v", form, ident.rooted)
			}
		}
	}
}
