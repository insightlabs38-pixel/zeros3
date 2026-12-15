package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// DF92: the physical inventory of loose chunk files (looseInv) against the walk it replaces.

// df92Walk is the pre-DF92 GC enumeration of loose chunks: every digest-named non-directory under chunks/ that
// live does not hold and that was modified before t0.
func df92Walk(t testing.TB, s *Store, live *liveSet, t0 time.Time) map[string]bool {
	out := map[string]bool{}
	err := filepath.WalkDir(filepath.Join(s.root, "chunks"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		sum, ok := hexDigest(d.Name())
		if !ok || live.has(sum) {
			return nil
		}
		if fi, err := d.Info(); err == nil && fi.ModTime().Before(t0) {
			out[path] = true
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return out
}

type df92Pass struct {
	scheduled bool
	got, want map[string]bool
}

// df92Audit records, for every pass, the inventory's candidates and the walk's at the same live set and T0.
// The walk runs inside the pass, before anything is unlinked.
func df92Audit(t testing.TB) (passes func() []df92Pass) {
	var mu sync.Mutex
	var ps []df92Pass
	looseDeadAudit = func(s *Store, scheduled bool, live *liveSet, t0 time.Time, got []doomedFile) {
		p := df92Pass{scheduled: scheduled, got: map[string]bool{}, want: df92Walk(t, s, live, t0)}
		for _, f := range got {
			if f.kind != fileChunk {
				t.Errorf("loose candidate of kind %d", f.kind)
			}
			if p.got[f.path] {
				t.Errorf("loose candidate %s offered twice", f.path)
			}
			p.got[f.path] = true
		}
		mu.Lock()
		ps = append(ps, p)
		mu.Unlock()
	}
	manifestDeadAudit = func(s *Store, scheduled bool, rr *reachabilityResult, t0 time.Time, got []doomedFile) {
		mu.Lock()
		defer mu.Unlock()
		if len(ps) == 0 {
			t.Error("manifest audit before the loose audit")
			return
		}
		p := &ps[len(ps)-1] // the same pass: maintDeadFiles runs the loose part first
		err := filepath.WalkDir(filepath.Join(s.root, "manifests"), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			uuid, ok := strings.CutSuffix(d.Name(), ".json")
			if !ok || rr.refManifest(uuid) {
				return nil
			}
			if fi, err := d.Info(); err == nil && fi.ModTime().Before(t0) {
				p.want[path] = true
			}
			return nil
		})
		if err != nil {
			t.Error(err)
		}
		for _, f := range got {
			if f.kind != fileManifest || p.got[f.path] {
				t.Errorf("manifest candidate %s (kind %d) offered twice or of the wrong kind", f.path, f.kind)
			}
			p.got[f.path] = true
		}
	}
	t.Cleanup(func() { looseDeadAudit, manifestDeadAudit = nil, nil })
	return func() []df92Pass {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(ps)
	}
}

// df92Check: the inventory never offers a file the walk would not (safety), and offers every file the walk
// would except the listed untracked ones (completeness).
func df92Check(t *testing.T, p df92Pass, untracked map[string]bool) {
	t.Helper()
	for path := range p.got {
		if !p.want[path] {
			t.Fatalf("inventory offered %s, which the walk does not", path)
		}
	}
	for path := range p.want {
		if !p.got[path] && !untracked[path] {
			t.Fatalf("inventory missed %s (scheduled=%v)", path, p.scheduled)
		}
	}
}

func df92Pass1(t *testing.T, s *Store, scheduled bool) MaintReport {
	t.Helper()
	opt := defaultMaintOptions()
	opt.reuse = scheduled
	rep, err := s.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	return rep
}

func df92Prune(t *testing.T, s *Store, bucket string) {
	t.Helper()
	zero := 0
	res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: bucket, KeepLast: &zero})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&res))
}

// df92Stray writes an out-of-band digest-named file at path, older than any later T0.
func df92Stray(t *testing.T, path string, data []byte) {
	t.Helper()
	mustOK(t, os.MkdirAll(filepath.Dir(path), 0o755))
	mustOK(t, os.WriteFile(path, data, 0o644))
	old := time.Now().Add(-time.Hour)
	mustOK(t, os.Chtimes(path, old, old))
}

func TestDF92LooseInventoryMatchesWalk(t *testing.T) {
	smallObjectSegments = false // every object's chunks are loose files
	defer func() { smallObjectSegments = true }()
	passes := df92Audit(t)
	s, dir := df48Store(t)
	defer func() { s.Close() }()
	put := func(k string, seed int) {
		_, err := s.PutObject("b", k, b4Body(seed, 3000+seed%977), "application/octet-stream", nil)
		mustOK(t, err)
	}
	for i := range 60 {
		put(fmt.Sprintf("k%03d", i), i)
	}
	none := map[string]bool{}
	last := func() df92Pass { ps := passes(); return ps[len(ps)-1] }

	rep := df92Pass1(t, s, true)
	if rep.InventoryMode != "full" {
		t.Fatalf("first scheduled pass: inventory %q, want full", rep.InventoryMode)
	}
	df92Check(t, last(), none)
	rep = df92Pass1(t, s, true)
	if rep.InventoryMode != "delta" || rep.InventoryDirs >= 60 {
		t.Fatalf("second scheduled pass: inventory %q listing %d directories", rep.InventoryMode, rep.InventoryDirs)
	}
	df92Check(t, last(), none)

	// Overwrites and deletes whose old versions are pruned: their chunks die, the inventory offers them.
	for i := range 10 {
		put(fmt.Sprintf("k%03d", i), 1000+i)
	}
	for i := 10; i < 15; i++ {
		mustOK(t, s.DeleteObject("b", fmt.Sprintf("k%03d", i)))
	}
	df92Prune(t, s, "b")
	// A chunk published and never committed (an abandoned write).
	orphan, err := s.casWrite(b4Body(5000, 2222))
	mustOK(t, err)
	time.Sleep(10 * time.Millisecond) // the orphan predates the next T0
	rep = df92Pass1(t, s, true)
	p := last()
	df92Check(t, p, none)
	if !p.got[s.chunkPath(orphan)] || rep.ChunksDeleted < 15 {
		t.Fatalf("scheduled pass: orphan offered %v, %d chunks deleted", p.got[s.chunkPath(orphan)], rep.ChunksDeleted)
	}
	if fileExists(s.chunkPath(orphan)) {
		t.Fatal("orphan chunk not reclaimed")
	}

	// Out-of-band files: at a chunk path, in the wrong shard, under a non-shard directory and in chunks/ itself.
	// The inventory does not know them: each is found when its shard is listed, within markMemoRotation passes.
	var strays []string
	for i := range 4 {
		data := b4Body(7000+i, 500)
		sum := sha256.Sum256(data)
		path := s.chunkPath(sum)
		switch i {
		case 1:
			wrong := sum
			wrong[1] ^= 0x5a
			path = filepath.Join(filepath.Dir(s.chunkPath(wrong)), filepath.Base(path))
		case 2:
			path = filepath.Join(dir, "chunks", "zz", filepath.Base(path))
		case 3:
			path = filepath.Join(dir, "chunks", filepath.Base(path))
		}
		df92Stray(t, path, data)
		strays = append(strays, path)
	}
	manStray := filepath.Join(dir, "manifests", "00000000-0000-4000-8000-00000000df92.json")
	df92Stray(t, manStray, []byte("{}"))
	strays = append(strays, manStray)
	untracked := map[string]bool{}
	for _, p := range strays {
		untracked[p] = true
	}
	for n := 0; ; n++ {
		if n > markMemoRotation {
			t.Fatalf("strays left after %d scheduled passes: %v", n, untracked)
		}
		df92Pass1(t, s, true)
		p := last()
		df92Check(t, p, untracked)
		for path := range p.got {
			delete(untracked, path)
		}
		gone := 0
		for _, path := range strays {
			if !fileExists(path) {
				gone++
			}
		}
		if gone == len(strays) {
			break
		}
	}
	if len(untracked) != 0 {
		t.Fatalf("strays reclaimed but never offered: %v", untracked)
	}

	// An explicit pass lists everything and reports what the inventory lacked.
	data := b4Body(8000, 400)
	stray := s.chunkPath(sha256.Sum256(data))
	df92Stray(t, stray, data)
	rep = df92Pass1(t, s, false)
	if rep.InventoryMode != "full" || rep.InventoryUntracked != 1 || fileExists(stray) {
		t.Fatalf("explicit pass: inventory %q untracked %d, stray present %v", rep.InventoryMode, rep.InventoryUntracked, fileExists(stray))
	}
	df92Check(t, last(), none)

	// A dead file removed by someone else is dropped by its lstat; nothing fails.
	for i := 20; i < 25; i++ {
		mustOK(t, s.DeleteObject("b", fmt.Sprintf("k%03d", i)))
	}
	df92Prune(t, s, "b")
	// An entry for a file that is gone (removed by someone else) is dropped by its lstat; nothing fails.
	phantom := sha256.Sum256([]byte("df92 phantom"))
	if s.linv.files[phantom[0]] == nil {
		s.linv.files[phantom[0]] = map[[32]byte]struct{}{}
	}
	s.linv.files[phantom[0]][phantom] = struct{}{}
	df92Pass1(t, s, true)
	df92Check(t, last(), none)
	if _, ok := s.linv.files[phantom[0]][phantom]; ok {
		t.Fatal("an entry whose file is gone stays in the inventory")
	}

	// A record backlog beyond its bound makes the next scheduled pass list everything.
	defer func(c int) { looseInvPendingCap = c }(looseInvPendingCap)
	looseInvPendingCap = 2
	for i := range 4 {
		_, err := s.casWrite(b4Body(9100+i, 900))
		mustOK(t, err)
	}
	time.Sleep(10 * time.Millisecond)
	if rep = df92Pass1(t, s, true); rep.InventoryMode != "full" {
		t.Fatalf("after overflow: inventory %q, want full", rep.InventoryMode)
	}
	df92Check(t, last(), none)
	looseInvPendingCap = 1 << 18

	// A restart starts without an inventory.
	mustOK(t, s.Close())
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	if rep = df92Pass1(t, s, true); rep.InventoryMode != "full" {
		t.Fatalf("after restart: inventory %q, want full", rep.InventoryMode)
	}
	df92Check(t, last(), none)
	if rep = df92Pass1(t, s, false); rep.InventoryUntracked != 0 {
		t.Fatalf("explicit pass after restart: %d untracked", rep.InventoryUntracked)
	}
	var chunks, mans int
	for _, p := range passes() {
		for path := range p.got {
			if !p.scheduled {
				continue
			}
			if strings.HasSuffix(path, ".json") {
				mans++
			} else {
				chunks++
			}
		}
	}
	if chunks == 0 || mans == 0 {
		t.Fatalf("scheduled passes offered %d loose chunks and %d manifest files", chunks, mans)
	}
}

// Writers publish loose chunks (and make garbage) while scheduled passes run: no pass offers a file the walk
// would not, and a final explicit pass finds nothing the inventory lacked (no publication went unrecorded).
//
// DF103: the passes are synchronized with the writers instead of racing them. Before each scheduled pass at least
// one new unreferenced loose chunk has been published (an eligible dead chunk, checked independently by the walk
// at the pass's own live set and T0, and then required gone); inside each pass a writer publication completes
// between the mark and the inventory drain (the window the inventory's records must cover). Before, the twelve
// passes (a few milliseconds each) could all finish before the writer goroutines ran on a loaded host, leaving no
// dead chunk older than any T0: "no loose chunk reclaimed by the scheduled passes".
func TestDF92LooseInventoryConcurrentPublish(t *testing.T) {
	smallObjectSegments = false
	defer func() { smallObjectSegments = true }()
	passes := df92Audit(t)
	s, _ := df48Store(t)
	defer s.Close()

	var (
		mu       sync.Mutex
		dead     []string              // unreferenced loose chunk files the writers published, in completion order
		pubs     int                   // publications completed
		bodies   = map[string][]byte{} // last acknowledged body per key
		progress = make(chan struct{}, 1)
		quit     = make(chan struct{})
		exited   = make(chan struct{}) // closed when every writer has returned
	)
	signal := func() {
		select {
		case progress <- struct{}{}:
		default:
		}
	}
	// waitFor blocks until cond holds; writers that all stopped, or none progressing for a minute, fail the test.
	waitFor := func(what string, cond func() bool) bool {
		guard := time.NewTimer(time.Minute)
		defer guard.Stop()
		for {
			mu.Lock()
			ok := cond()
			mu.Unlock()
			if ok {
				return true
			}
			select {
			case <-progress:
			case <-exited:
				mu.Lock()
				ok = cond()
				mu.Unlock()
				if !ok {
					t.Errorf("writers stopped before %s", what)
				}
				return ok
			case <-quit:
				return false
			case <-guard.C:
				t.Errorf("no writer progress for a minute waiting for %s", what)
				return false
			}
		}
	}
	// Inside a scheduled pass, after its mark: wait for a publication that completes after the mark.
	var inPass atomic.Bool
	var markWaits atomic.Int64
	withTestHook(t, func(point string) {
		if point != hookMaintMarked || !inPass.Load() {
			return
		}
		mu.Lock()
		at := pubs
		mu.Unlock()
		if waitFor("a publication inside a pass", func() bool { return pubs > at }) {
			markWaits.Add(1)
		}
	})

	var stop atomic.Bool
	var wg sync.WaitGroup
	for w := range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; !stop.Load(); i++ {
				k := fmt.Sprintf("w%d-%03d", w, i%40)
				body := b4Body(w*100000+i, 2000+i%1500)
				if _, err := s.PutObject("b", k, body, "application/octet-stream", nil); err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				pubs++
				bodies[k] = body
				mu.Unlock()
				signal()
				if i%7 == 0 {
					sum, err := s.casWrite(b4Body(w*100000+i+50000, 700))
					if err != nil {
						t.Error(err)
						return
					}
					mu.Lock()
					pubs++
					dead = append(dead, s.chunkPath(sum))
					mu.Unlock()
					signal()
				}
			}
		}()
	}
	go func() { wg.Wait(); close(exited) }()
	shutdown := sync.OnceFunc(func() {
		stop.Store(true)
		close(quit)
		wg.Wait()
	})
	defer shutdown() // every failure path stops the writers before the store closes

	deleted, seen := 0, 0
	for n := range 12 {
		if n%3 == 2 {
			df92Prune(t, s, "b")
		}
		// The fixture: unreferenced chunk files published since the previous pass and still present (an earlier
		// pass reclaims those that completed before its own mark). They complete before this pass's mark.
		var fresh []string
		for len(fresh) == 0 {
			if !waitFor("a dead loose chunk before a pass", func() bool { return len(dead) > seen }) {
				t.FailNow()
			}
			mu.Lock()
			for _, path := range dead[seen:] {
				if fileExists(path) {
					fresh = append(fresh, path)
				}
			}
			seen = len(dead)
			mu.Unlock()
		}
		inPass.Store(true)
		rep := df92Pass1(t, s, true)
		inPass.Store(false)
		if t.Failed() {
			t.FailNow()
		}
		ps := passes()
		p := ps[len(ps)-1]
		for _, path := range fresh {
			if !p.want[path] {
				t.Fatalf("pass %d: dead chunk %s published before the mark is not a walk candidate", n, path)
			}
			if fileExists(path) {
				t.Fatalf("pass %d: eligible dead chunk %s survived (offered %v, deleted %d)", n, path, p.got[path], rep.ChunksDeleted)
			}
		}
		deleted += rep.ChunksDeleted
	}
	shutdown()
	if got := markWaits.Load(); got != 12 {
		t.Fatalf("%d of 12 scheduled passes saw a publication after their mark", got)
	}
	for _, p := range passes() {
		for path := range p.got {
			if !p.want[path] {
				// The walk ran after the inventory's candidates were chosen: a file may have gone meanwhile only by
				// maintenance, which has not run yet, so the walk must still list it.
				t.Fatalf("inventory offered %s, which the walk does not", path)
			}
		}
	}
	rep := df92Pass1(t, s, false)
	if rep.InventoryUntracked != 0 {
		t.Fatalf("explicit pass: %d loose files the inventory lacked", rep.InventoryUntracked)
	}
	if deleted == 0 {
		t.Fatal("no loose chunk reclaimed by the scheduled passes")
	}
	// Nothing reachable was reclaimed: every key reads back its last acknowledged body.
	for k, want := range bodies {
		_, got, err := s.GetObject("b", k)
		mustOK(t, err)
		if !bytes.Equal(got, want) {
			t.Fatalf("%s: read back %d bytes, not its last acknowledged body", k, len(got))
		}
	}
}

// Empty shard directories are removed by maintenance, and a removal never races a publication into the same
// directory: the publication holds shardMu shared from its readiness check to its rename.
func TestDF92ShardDirRemoval(t *testing.T) {
	smallObjectSegments = false
	defer func() { smallObjectSegments = true }()
	s, dir := df48Store(t)
	defer s.Close()
	body := b4Body(42, 1800)
	_, err := s.PutObject("b", "x", body, "application/octet-stream", nil)
	mustOK(t, err)
	sum := sha256.Sum256(body)
	leaf := filepath.Dir(s.chunkPath(sum))
	df92Pass1(t, s, true)
	mustOK(t, s.DeleteObject("b", "x"))
	df92Prune(t, s, "b")
	rep := df92Pass1(t, s, true)
	if rep.ChunksDeleted == 0 || !fileExists(leaf) {
		t.Fatalf("after reclaiming the only chunk: deleted %d, leaf present %v (kept until a listing sees it empty)", rep.ChunksDeleted, fileExists(leaf))
	}
	nRemoved := 0
	for n := 0; fileExists(leaf); n++ {
		if n > markMemoRotation {
			t.Fatal("emptied shard directory not removed within a rotation")
		}
		nRemoved += df92Pass1(t, s, true).ShardDirsRemoved
	}
	if nRemoved == 0 {
		t.Fatal("no shard directory removal reported")
	}
	// Directories left empty before (an older build, a crash) are removed when a listing sees them.
	stale := filepath.Join(dir, "chunks", "ab", "cd")
	mustOK(t, os.MkdirAll(stale, 0o755))
	if rep = df92Pass1(t, s, false); fileExists(stale) || fileExists(filepath.Dir(stale)) {
		t.Fatalf("explicit pass left empty shard directories (removed %d)", rep.ShardDirsRemoved)
	}
	// The same digest published again recreates the directories.
	_, err = s.PutObject("b", "x", body, "application/octet-stream", nil)
	mustOK(t, err)
	_, got, err := s.GetObject("b", "x")
	mustOK(t, err)
	if string(got) != string(body) || !fileExists(s.chunkPath(sum)) {
		t.Fatal("republished chunk not readable at its path")
	}

	// Interleaving: a publication whose readiness check found the (empty) directory ready pauses before its
	// rename; maintenance asks to remove that directory meanwhile. The removal waits, then finds it not empty.
	other := b4Body(43, 1700)
	osum, err := s.casWrite(other)
	mustOK(t, err)
	mustOK(t, os.Remove(s.chunkPath(osum))) // empty directory, readiness bit still set
	odir := filepath.Dir(s.chunkPath(osum))
	paused, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	withTestHook(t, func(point string) {
		if point == hookCASBeforeRename {
			once.Do(func() {
				close(paused)
				<-release
			})
		}
	})
	pubErr := make(chan error, 1)
	go func() {
		_, err := s.casWrite(other)
		pubErr <- err
	}()
	<-paused
	removed := make(chan MaintReport, 1)
	go func() {
		var r MaintReport
		s.linv.rmdirs = []string{odir}
		s.looseRemoveDirs(&r)
		removed <- r
	}()
	select {
	case <-removed:
		t.Fatal("directory removal did not wait for a publication past its readiness check")
	case <-time.After(50 * time.Millisecond):
	}
	if !fileExists(odir) {
		t.Fatal("directory removed under a paused publication")
	}
	close(release)
	mustOK(t, <-pubErr)
	if r := <-removed; r.ShardDirsRemoved != 0 {
		t.Fatalf("removed %d directories holding a published chunk", r.ShardDirsRemoved)
	}
	data, err := os.ReadFile(s.chunkPath(osum))
	mustOK(t, err)
	if sha256.Sum256(data) != osum {
		t.Fatal("published chunk damaged")
	}
}

// A mixed lifecycle (segmented and loose objects, history, snapshots, copies, multipart, authority bodies,
// prune, snapshot deletion): every pass's inventory candidates equal the walk's at the same capture; afterwards
// every object reads back exactly, also after a reopen and a deep verify. Then the inventory is made wrong on
// purpose: lost records only delay reclamation (an explicit pass reports and reclaims them), and damage is still
// reported by the mark and by verify.
func TestDF92LifecycleAudit(t *testing.T) {
	passes := df92Audit(t)
	defer func() { smallObjectSegments = true }()
	s, dir := df48Store(t)
	defer func() { s.Close() }()
	want := map[[2]string][]byte{}
	put := func(b, k string, seed, n int) {
		body := b4Body(seed, n)
		_, err := s.PutObject(b, k, body, "application/octet-stream", nil)
		mustOK(t, err)
		want[[2]string{b, k}] = body
	}
	check := func(label string) {
		t.Helper()
		p := passes()
		df92Check(t, p[len(p)-1], map[string]bool{})
		for k, body := range want {
			_, got, err := s.GetObject(k[0], k[1])
			if err != nil || string(got) != string(body) {
				t.Fatalf("%s: %s/%s reads %d bytes, %v", label, k[0], k[1], len(got), err)
			}
		}
	}
	snapshot := func(bucket string) string {
		entries, err := s.captureSnapshotEntries(bucket, "")
		mustOK(t, err)
		id := newUUIDv7()
		mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
			CreatedAt: time.Now().UTC(), SourceBucket: bucket, Entries: entries}))
		return id
	}
	for i := range 30 {
		smallObjectSegments = i%2 == 0
		put("b", fmt.Sprintf("o%02d", i), 100+i, 900+113*i)
	}
	smallObjectSegments = false
	df92Pass1(t, s, true)
	check("initial")
	snap := snapshot("b")
	for i := range 10 { // overwrite: old versions held by history and the snapshot
		put("b", fmt.Sprintf("o%02d", i), 500+i, 1200+57*i)
	}
	_, _, err := s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: "o20", DstBucket: "c", DstKey: "copy"})
	mustOK(t, err)
	want[[2]string{"c", "copy"}] = want[[2]string{"b", "o20"}]
	up, err := s.CreateMultipartUpload("c", "mp", "application/octet-stream", nil)
	mustOK(t, err)
	p1, p2 := b4Body(900, 5<<20), b4Body(901, 3000)
	e1, err := s.UploadPart("c", "mp", up, 1, p1)
	mustOK(t, err)
	df92Pass1(t, s, true) // an open upload's parts are roots
	check("multipart open")
	e2, err := s.UploadPart("c", "mp", up, 2, p2)
	mustOK(t, err)
	_, _, err = s.CompleteMultipartUpload("c", "mp", up, []completedPart{{1, e1}, {2, e2}})
	mustOK(t, err)
	want[[2]string{"c", "mp"}] = append(append([]byte(nil), p1...), p2...)
	for i := 20; i < 24; i++ {
		_, err := g1Pin(s, want[[2]string{"b", fmt.Sprintf("o%02d", i)}]) // an authority body for a live object
		mustOK(t, err)
	}
	orphan, err := s.casWrite(b4Body(950, 1700)) // a write that never committed
	mustOK(t, err)
	time.Sleep(10 * time.Millisecond)
	df92Pass1(t, s, true)
	check("copies, multipart, bodies")
	if fileExists(s.chunkPath(orphan)) {
		t.Fatal("uncommitted chunk not reclaimed")
	}
	for i := 25; i < 30; i++ {
		mustOK(t, s.DeleteObject("b", fmt.Sprintf("o%02d", i)))
		delete(want, [2]string{"b", fmt.Sprintf("o%02d", i)})
	}
	df92Prune(t, s, "b")
	df92Pass1(t, s, true)
	check("prune under a snapshot")
	mustOK(t, s.deleteSnapshot(snap))
	var deleted int
	for range markMemoRotation {
		deleted += df92Pass1(t, s, true).ChunksDeleted
		check("snapshot deleted")
	}
	if deleted == 0 {
		t.Fatal("deleting the snapshot reclaimed no loose chunk")
	}
	if rep := df92Pass1(t, s, false); rep.InventoryUntracked != 0 {
		t.Fatalf("explicit pass: %d untracked", rep.InventoryUntracked)
	}
	check("explicit")
	mustOK(t, s.Close())
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.ok() {
		t.Fatalf("deep verify after reopen: %+v", v.Issues)
	}
	df92Pass1(t, s, true)
	check("reopened")

	// Lost records: the inventory forgets everything it knew. Scheduled passes never offer more than the walk
	// (df92Check's safety half) and pick files up again as their shards are listed; an explicit pass reports.
	for i := 0; i < 6; i++ {
		put("c", fmt.Sprintf("late%d", i), 1300+i, 2100)
	}
	mustOK(t, s.DeleteObject("c", "late0"))
	delete(want, [2]string{"c", "late0"})
	df92Prune(t, s, "c")
	s.linv.files = [256]map[[32]byte]struct{}{}
	s.linv.take()
	time.Sleep(10 * time.Millisecond)
	rep := df92Pass1(t, s, true)
	p := passes()
	for path := range p[len(p)-1].got {
		if !p[len(p)-1].want[path] {
			t.Fatalf("emptied inventory offered %s", path)
		}
	}
	check2 := func() {
		for k, body := range want {
			_, got, err := s.GetObject(k[0], k[1])
			if err != nil || string(got) != string(body) {
				t.Fatalf("after lost records: %s/%s: %v", k[0], k[1], err)
			}
		}
	}
	check2()
	if rep = df92Pass1(t, s, false); rep.InventoryUntracked == 0 {
		t.Fatal("explicit pass after lost records reported nothing untracked")
	}
	check("explicit after lost records")

	// Damage: a live loose chunk removed by someone else. The scheduled mark and deep verify report it.
	var victim [32]byte
	for i := range 256 {
		for sum := range s.linv.files[i] {
			if _, packed := s.packLookup(sum); !packed {
				victim = sum
			}
		}
	}
	if victim == ([32]byte{}) {
		t.Fatal("no live loose chunk to damage")
	}
	mustOK(t, os.Remove(s.chunkPath(victim)))
	rep, err = s.maintainOnline(context.Background(), func() MaintOptions { o := defaultMaintOptions(); o.reuse = true; return o }())
	if err == nil && rep.Damage == "" {
		t.Fatal("scheduled pass did not report a missing live loose chunk")
	}
	v, err = s.Verify(true)
	mustOK(t, err)
	if v.ok() || v.Missing == 0 {
		t.Fatalf("deep verify did not report the missing chunk: %+v", v.issueTracker)
	}
}
