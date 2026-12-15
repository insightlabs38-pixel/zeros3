package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// DF105: durable publication economics of authority imports and idempotent publications.
// An ordered (idempotent) publication commits as a one-member root group through the
// publication unit, and a closure's small components are segment records, not loose files.

// df105Looses counts loose chunk files below dir/chunks.
func df105Looses(t *testing.T, dir string) int {
	t.Helper()
	n := 0
	filepath.WalkDir(filepath.Join(dir, "chunks"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			n++
		}
		return nil
	})
	return n
}

// df105Cur is the expected current content of each key of df88AuthNamespace(chains) and every
// content the key may hold before the import completes (its chain's versions).
func df105Cur(chains int) (cur map[string][]byte, allowed map[string][][]byte) {
	cur, allowed = map[string][]byte{}, map[string][][]byte{}
	for c := range chains {
		h := authHistory(uint64(700+c), 3, 200_000)
		k := fmt.Sprintf("cur/c%02d", c)
		cur[k], allowed[k] = h[len(h)-1], h
	}
	cur["cur/c00same"], allowed["cur/c00same"] = cur["cur/c00"], allowed["cur/c00"]
	return
}

// df105Exactly1 fails unless b/key holds want as its current content and exactly one of its
// versions carries want's ETag (no duplicate version from a repeated import).
func df105Exactly1(t *testing.T, s *Store, key string, want []byte) {
	t.Helper()
	if _, got, err := s.GetObject("b", key); err != nil || string(got) != string(want) {
		t.Fatalf("%s: not exact (%v)", key, err)
	}
	sum := md5.Sum(want)
	etag := hex.EncodeToString(sum[:])
	hist, cur, err := s.ListVersions("b", key)
	mustOK(t, err)
	n := 0
	if cur != nil && strings.Trim(cur.etag, `"`) == etag {
		n++
	}
	for _, h := range hist {
		if strings.Trim(h.etag, `"`) == etag {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%s: %d versions carry the imported content", key, n)
	}
}

// df105Retired checks a run with every manifest retired (ZEROS3_G1_RETIRE_ALL), as df99AllReplicated
// does: no closure was used or imported, and every key replicated by chunks reads exactly, once.
func df105Retired(t *testing.T, res nsReplicateResult, attempts []string, s *Store, cur map[string][]byte) bool {
	t.Helper()
	if authCommitHook == nil {
		return false
	}
	if !res.OK() || res.Replicated != len(cur) || len(attempts) != 0 || res.Stats.AuthorityBytes != 0 {
		t.Fatalf("retired manifests: %+v, imports %v", res, attempts)
	}
	for k, v := range cur {
		df105Exactly1(t, s, k, v)
	}
	if vr, err := s.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
	}
	return true
}

// TestDF105ImportOneBarrier: per-object and batched authority imports publish each object with one
// segment commit for its closure's components and one publication unit for its manifest and root
// frame: no journal fsync, no loose file, no shard directory. The imported objects read exactly,
// proofs re-verify (deep verify), a rerun neither imports nor writes, and with units off (split) the
// same imports publish as before.
func TestDF105ImportOneBarrier(t *testing.T) {
	src, cur, newDest := df99Chains(t, 6)
	for _, txn := range []bool{true, false} {
		for _, la := range []int{1, 32} {
			t.Run(fmt.Sprintf("txn=%v/la=%d", txn, la), func(t *testing.T) {
				df56Writer(t, txn)
				dst := newDest(true)
				mustOK2(dst.s.PutObject("b", "warm", []byte("segment"), "", nil)) // the active segment exists
				loose0 := df105Looses(t, dst.dir)
				units0 := dst.s.txnUnits.Load()
				var segSyncs, jSyncs atomic.Int64
				oldSync := segSync
				segSync = func(f *os.File) error { segSyncs.Add(1); return oldSync(f) }
				defer func() { segSync = oldSync }()
				testJournalFault = func(point string, _ int) (int, error) {
					if point == faultJournalSync {
						jSyncs.Add(1)
					}
					return 0, nil
				}
				defer func() { testJournalFault = nil }()
				res, _, attempts := df99Replicate(t, src, dst, la, nil, nil)
				if df105Retired(t, res, attempts, dst.s, cur) {
					return
				}
				if !res.OK() || len(attempts) == 0 {
					t.Fatalf("%+v %v", res, attempts)
				}
				imports := int64(len(attempts))
				// The one object whose closure the destination declines goes by chunks (one more unit).
				if txn {
					units := dst.s.txnUnits.Load() - units0
					if units < imports || units > imports+1 || jSyncs.Load() != 0 {
						t.Fatalf("%d imports: %d units, %d journal fsyncs", imports, units, jSyncs.Load())
					}
					if segSyncs.Load() > 2*units+1 { // components + unit per import; +1 for a segment roll
						t.Fatalf("%d imports: %d segment fsyncs", imports, segSyncs.Load())
					}
					// No import writes a loose file: the only new loose files are chunks of an object that
					// went by chunks (not imported).
					native := map[string]bool{}
					for k := range cur {
						if !slices.Contains(attempts, k) {
							for _, c := range repManifestOfT(t, dst.s, k).Chunks {
								native[c.SHA256] = true
							}
						}
					}
					n := 0
					filepath.WalkDir(filepath.Join(dst.dir, "chunks"), func(p string, d fs.DirEntry, err error) error {
						if err == nil && d.Type().IsRegular() && !native[filepath.Base(p)] {
							n++
						}
						return nil
					})
					if n != loose0 {
						t.Fatalf("imports wrote %d loose files", n-loose0)
					}
				}
				for k, v := range cur {
					df105Exactly1(t, dst.s, k, v)
				}
				if vr, err := dst.s.Verify(true); err != nil || !vr.OK() {
					t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
				}
				units1 := dst.s.txnUnits.Load()
				again, _, attempts := df99Replicate(t, src, dst, la, nil, nil)
				if !again.OK() || len(attempts) != 0 || dst.s.txnUnits.Load() != units1 {
					t.Fatalf("rerun: %+v, imports %v", again, attempts)
				}
				dst.close()
				dst.open()
				for k, v := range cur {
					df105Exactly1(t, dst.s, k, v)
				}
			})
		}
	}
}

// TestDF105OrderedPublication: an idempotent publication (the path of authority imports and
// IfUnchanged sync commits) commits through one unit, answers a repeat as unchanged without writing,
// evaluates its precondition at the commit point (a failed one publishes nothing), keeps history, and
// interleaves with ordinary PUTs in queue order.
func TestDF105OrderedPublication(t *testing.T) {
	df56Writer(t, true)
	l := newAuthLab(t)
	s := l.s
	l.put("k", []byte("first version"))
	body := []byte("second version, published idempotently")
	l.put("other", body) // its chunks are durable; k gets a manifest of its own over them
	om := repManifestOfT(t, s, "other")
	osha, err := decodeHexSHA256(om.ObjectSHA256)
	mustOK(t, err)
	man := buildManifestV1FromRefs(om.Chunks, om.TotalLength, osha, om.ETag, "text/plain", nil)
	units := s.txnUnits.Load()
	var jSyncs atomic.Int64
	testJournalFault = func(point string, _ int) (int, error) {
		if point == faultJournalSync {
			jSyncs.Add(1)
		}
		return 0, nil
	}
	defer func() { testJournalFault = nil }()
	fail := errors.New("precondition")
	_, _, err = s.publish(publicationIntent{bucket: "b", key: "k", man: man, idempotent: true, check: func(*objectEntry, bool) error { return fail }})
	if !errors.Is(err, fail) || s.txnUnits.Load() != units {
		t.Fatalf("failed precondition: %v, %d units", err, s.txnUnits.Load()-units)
	}
	var wg sync.WaitGroup
	for i := range 8 { // ordinary PUTs queue around the ordered publication
		wg.Add(1)
		go func() {
			defer wg.Done()
			mustOK2(s.PutObject("b", fmt.Sprintf("p%d", i), []byte(strconv.Itoa(i)), "", nil))
		}()
	}
	e, unchanged, err := s.publish(publicationIntent{bucket: "b", key: "k", man: man, idempotent: true})
	wg.Wait()
	mustOK(t, err)
	if unchanged || e == nil || jSyncs.Load() != 0 || s.txnUnits.Load() < units+2 { // the PUTs may share units
		t.Fatalf("publish: unchanged %v, %d journal fsyncs, %d units", unchanged, jSyncs.Load(), s.txnUnits.Load()-units)
	}
	units = s.txnUnits.Load()
	e2, unchanged, err := s.publish(publicationIntent{bucket: "b", key: "k", man: man, idempotent: true})
	if err != nil || !unchanged || e2.manifestUUID != e.manifestUUID || s.txnUnits.Load() != units {
		t.Fatalf("repeat: %v unchanged=%v", err, unchanged)
	}
	if df88Versions(s, "k") != 2 {
		t.Fatalf("%d versions", df88Versions(s, "k"))
	}
	l.close()
	l.open()
	if _, got, err := l.s.GetObject("b", "k"); err != nil || string(got) != string(body) {
		t.Fatalf("after reopen: %v", err)
	}
	if df88Versions(l.s, "k") != 2 {
		t.Fatalf("%d versions after reopen", df88Versions(l.s, "k"))
	}
}

// TestDF105ImportFaults: a closure whose component segment commit runs out of space or whose fsync
// fails is not imported (no authority record names missing data) and imports afterwards; an ordered
// publication whose unit fsync fails is not acknowledged; the store recovers exactly and verifies.
func TestDF105ImportFaults(t *testing.T) {
	df56Writer(t, true)
	src, cur, newDest := df99Chains(t, 3)
	dst := newDest(false)
	mustOK2(dst.s.PutObject("b", "warm", []byte("segment"), "", nil))
	oldW, oldS := segWriteAt, segSync
	defer func() { segWriteAt, segSync = oldW, oldS }()
	key := "cur/c01"
	sha := sha256.Sum256(cur[key])
	frame := func() *bytes.Buffer {
		var b bytes.Buffer
		mustOK(t, src.s.ExportAuthorityClosure(sha, &b))
		return &b
	}
	absent := func(when string) {
		if rec, err := dst.s.authLoad(sha); err != nil || rec != nil {
			t.Fatalf("%s: record %v (%v)", when, rec != nil, err)
		}
		if vr, err := dst.s.Verify(true); err != nil || !vr.OK() {
			t.Fatalf("%s: verify -deep: %v %+v", when, err, vr.Issues)
		}
	}
	segWriteAt = func(f *os.File, b []byte, off int64) (int, error) {
		n, _ := f.WriteAt(b[:len(b)/2], off)
		return n, syscall.ENOSPC
	}
	if err := dst.s.ImportAuthorityClosure(frame()); !errors.Is(err, syscall.ENOSPC) {
		t.Fatalf("want ENOSPC, got %v", err)
	}
	segWriteAt = oldW
	absent("ENOSPC")
	fails := 1
	segSync = func(f *os.File) error {
		if fails > 0 {
			fails--
			return syscall.EIO
		}
		return f.Sync()
	}
	if err := dst.s.ImportAuthorityClosure(frame()); err == nil {
		t.Fatal("a closure with a failed fsync was imported")
	}
	segSync = oldS
	absent("EIO")
	mustOK(t, dst.s.ImportAuthorityClosure(frame()))
	if rec, err := dst.s.authLoad(sha); err != nil || rec == nil {
		t.Fatalf("record after retry: %v", err)
	}
	// The ordered publication of the imported object: a failed unit fsync is not acknowledged.
	m := repManifestOfT(t, src.s, key)
	osha, err := decodeHexSHA256(m.ObjectSHA256)
	mustOK(t, err)
	man := buildManifestV1FromRefs(m.Chunks, m.TotalLength, osha, m.ETag, m.ContentType, nil)
	segSync = func(f *os.File) error { return syscall.EIO }
	if _, _, err := dst.s.publish(publicationIntent{bucket: "b", key: key, man: man, idempotent: true}); err == nil {
		t.Fatal("a publication whose unit fsync failed was acknowledged")
	}
	segSync = oldS
	if _, _, err := dst.s.GetObject("b", key); err == nil {
		t.Fatal("an unacknowledged publication is visible")
	}
	dst.close()
	for range 2 {
		dst.open()
		if _, _, err := dst.s.GetObject("b", key); err == nil {
			t.Fatal("an unacknowledged publication became visible at reopen")
		}
		if vr, err := dst.s.Verify(true); err != nil || !vr.OK() {
			t.Fatalf("verify -deep after reopen: %v %+v", err, vr.Issues)
		}
		_, unchanged, err := dst.s.publish(publicationIntent{bucket: "b", key: key + "/again", man: man, idempotent: true})
		if err != nil || unchanged {
			t.Fatalf("publication after reopen: %v %v", err, unchanged)
		}
		if _, got, err := dst.s.GetObject("b", key+"/again"); err != nil || string(got) != string(cur[key]) {
			t.Fatalf("published object: %v", err)
		}
		dst.close()
		break
	}
}

// TestDF105KillDuringImports: a real process imports authority closures (per object, or in one batch)
// and is killed with SIGKILL at a changed boundary: after a closure's segment commit, after its records
// are published, after the manifest is prepared, inside the unit's segment commit, after the unit's
// fsync and after apply. The parent reopens the store as the kill left it and with visibility.log cut to
// its durable prefix: every acknowledged import reads exactly, every other key holds one of its chain's
// versions, deep verify passes, a second open changes nothing, and a rerun converges with exactly one
// imported version per key.
func TestDF105KillDuringImports(t *testing.T) {
	if dir := os.Getenv("ZEROS3_DF105_CHILD"); dir != "" {
		df105Child(t, dir)
		return
	}
	if authCommitHook != nil {
		// Every manifest retired (ZEROS3_G1_RETIRE_ALL): no closure is used, so there is no import to cut.
		src, cur, newDest := df99Chains(t, 6)
		dst := newDest(true)
		res, _, attempts := df99Replicate(t, src, dst, 32, nil, nil)
		if !df105Retired(t, res, attempts, dst.s, cur) {
			t.Fatal("retired manifests, yet not the retired path")
		}
		return
	}
	chains := 8
	cur, allowed := df105Cur(chains)
	cuts := []struct {
		la    int // 1: per-object imports, each acknowledged; 32: one batch, killed before its reply
		point string
		at    int
	}{
		{1, hookAuthImportChunks, 3}, {1, hookAuthImportRecord, 4}, {1, hookAfterManifestPublished, 5},
		{1, hookSegBeforeSync, 9}, {1, hookSegAfterSync, 10}, {1, hookSegAfterSync, 13}, {1, hookAfterApplyBeforeResponse, 6},
		{32, hookAuthImportChunks, 4}, {32, hookSegAfterSync, 7}, {32, hookAfterManifestPublished, 4}, {32, hookAfterApplyBeforeResponse, 5},
	}
	for _, c := range cuts {
		t.Run(fmt.Sprintf("la=%d/%s@%d", c.la, c.point, c.at), func(t *testing.T) {
			dir := t.TempDir()
			ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
			defer cancel()
			child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDF105KillDuringImports$")
			child.Env = append(os.Environ(), "ZEROS3_DF105_CHILD="+dir, "ZEROS3_DF105_CUT="+c.point, "ZEROS3_DF105_AT="+strconv.Itoa(c.at),
				"ZEROS3_DF105_CHAINS="+strconv.Itoa(chains), "ZEROS3_DF105_LA="+strconv.Itoa(c.la))
			out, err := child.CombinedOutput()
			var exit *exec.ExitError
			if ctx.Err() != nil || !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("expected a SIGKILL at %s: %v\n%s", c.point, err, out)
			}
			acked, tried := map[string]bool{}, 0
			if f, err := os.Open(filepath.Join(dir, "acks")); err == nil {
				sc := bufio.NewScanner(f)
				for sc.Scan() {
					if k, ok := strings.CutPrefix(sc.Text(), "A "); ok {
						acked[k] = true
					} else if strings.HasPrefix(sc.Text(), "I ") {
						tried++
					}
				}
				f.Close()
			}
			// Premise: per object, imports were acknowledged before the cut; batched (the client sends
			// its first import alone), a batch had begun importing and its reply was lost.
			if c.la == 1 && len(acked) < 2 || c.la > 1 && tried < len(acked)+2 {
				t.Fatalf("%d acknowledged and %d attempted imports before the kill", len(acked), tried)
			}
			t.Logf("%d acknowledged, %d attempted imports before the kill", len(acked), tried)
			durable, err := strconv.ParseInt(strings.TrimSpace(string(df56Read(t, filepath.Join(dir, "durable")))), 10, 64)
			mustOK(t, err)
			store := filepath.Join(dir, "store")
			for _, cutJournal := range []bool{false, true} {
				img := df56Image(t, store, -1)
				if cutJournal {
					mustOK(t, os.Truncate(filepath.Join(img, "journal", "visibility.log"), durable))
				}
				var first string
				for round := range 2 {
					s, err := OpenStore(img)
					if err != nil {
						t.Fatalf("cut journal %v round %d: %v", cutJournal, round, err)
					}
					for k, want := range cur {
						_, got, gerr := s.GetObject("b", k)
						if acked[k] {
							if gerr != nil || string(got) != string(want) {
								s.Close()
								t.Fatalf("cut journal %v: acknowledged import %s lost (%v)", cutJournal, k, gerr)
							}
							continue
						}
						if gerr == nil && !slices.ContainsFunc(allowed[k], func(v []byte) bool { return string(v) == string(got) }) {
							s.Close()
							t.Fatalf("cut journal %v: %s holds content outside its chain", cutJournal, k)
						}
					}
					if vr, err := s.Verify(true); err != nil || !vr.OK() {
						t.Fatalf("cut journal %v: verify -deep: %v %+v", cutJournal, err, vr.Issues)
					}
					v := df56Versions(t, s, slices.Sorted(func(yield func(string) bool) {
						for k := range cur {
							if !yield(k) {
								return
							}
						}
					}))
					if round == 0 {
						first = v
					} else if v != first {
						t.Fatal("the second recovery changed the namespace or history")
					}
					mustOK(t, s.Close())
				}
				// Converge: the source replicates again into the recovered image.
				src, _, _ := df88AuthNamespace(t, chains)
				dst := &authLab{t: t, dir: img, want: map[string][]byte{}}
				dst.open()
				res, _, _ := df99Replicate(t, src, dst, 32, nil, nil)
				if !res.OK() {
					t.Fatalf("cut journal %v: rerun %+v", cutJournal, res)
				}
				for k, want := range cur {
					df105Exactly1(t, dst.s, k, want)
				}
				dst.close()
			}
		})
	}
}

// df105Child builds the source and a destination holding the bases at dir/store, then replicates
// cur/ per object and batched, logging each acknowledged import, until the armed hook kills it.
func df105Child(t *testing.T, dir string) {
	txnPublicationForce = "txn"
	chains, _ := strconv.Atoi(os.Getenv("ZEROS3_DF105_CHAINS"))
	src, cur, _ := df88AuthNamespace(t, chains)
	store := filepath.Join(dir, "store")
	dst := &authLab{t: t, dir: store, want: map[string][]byte{}}
	dst.open()
	mustOK(t, dst.s.CreateBucket("b"))
	for key, v := range cur { // the bases, as df88AuthNamespace's destination holds them
		target := mustLoad(t, src.s, sha256.Sum256(v))
		if len(target.Bases) == 0 {
			continue
		}
		for _, b := range src.want {
			if sha256.Sum256(b) == target.Bases[0].SHA {
				buf := new(bytes.Buffer)
				mustOK(t, src.s.ExportAuthorityClosure(target.Bases[0].SHA, buf))
				mustOK(t, dst.s.ImportAuthorityClosure(buf))
				dst.put(key, b)
				break
			}
		}
	}
	size := func() int64 {
		fi, err := os.Stat(filepath.Join(store, "journal", "visibility.log"))
		if err != nil {
			panic(err)
		}
		return fi.Size()
	}
	record := func(n int64) {
		mustOK(t, os.WriteFile(filepath.Join(dir, "durable.tmp"), []byte(strconv.FormatInt(n, 10)), 0o644))
		mustOK(t, os.Rename(filepath.Join(dir, "durable.tmp"), filepath.Join(dir, "durable")))
	}
	mustOK(t, dst.s.journal.syncFile())
	record(size())
	acks, err := os.OpenFile(filepath.Join(dir, "acks"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	mustOK(t, err)
	cut := os.Getenv("ZEROS3_DF105_CUT")
	at, _ := strconv.Atoi(os.Getenv("ZEROS3_DF105_AT"))
	var hits atomic.Int64
	testHook = func(p string) {
		if p == cut && hits.Add(1) == int64(at) {
			syscall.Kill(os.Getpid(), syscall.SIGKILL)
			select {}
		}
	}
	testJournalFault = func(point string, _ int) (int, error) {
		if point == faultJournalSync {
			record(size())
		}
		return 0, nil
	}
	front := func(w http.ResponseWriter, r *http.Request, inner http.Handler) bool {
		if r.URL.Path == zeros3AuthImportBatchPath {
			rec := httptest.NewRecorder()
			inner.ServeHTTP(rec, r)
			var resp authImportBatchResponse
			if rec.Code == http.StatusOK && json.Unmarshal(rec.Body.Bytes(), &resp) == nil {
				for _, it := range resp.Items {
					if it.Status == http.StatusOK && it.Commit != nil {
						fmt.Fprintf(acks, "A %s\n", it.Commit.Key)
					}
				}
			}
			for k, v := range rec.Header() {
				w.Header()[k] = v
			}
			w.WriteHeader(rec.Code)
			w.Write(rec.Body.Bytes())
			return true
		}
		if r.URL.Path != zeros3AuthImportPath {
			return false
		}
		rec := httptest.NewRecorder()
		inner.ServeHTTP(rec, r)
		if rec.Code == http.StatusOK {
			var resp syncCommitResponse
			if json.Unmarshal(rec.Body.Bytes(), &resp) == nil && resp.Key != "" {
				fmt.Fprintf(acks, "A %s\n", resp.Key)
			}
		}
		for k, v := range rec.Header() {
			w.Header()[k] = v
		}
		w.WriteHeader(rec.Code)
		w.Write(rec.Body.Bytes())
		return true
	}
	la, _ := strconv.Atoi(os.Getenv("ZEROS3_DF105_LA"))
	df99Replicate(t, src, dst, la, func(k string) error { fmt.Fprintf(acks, "I %s\n", k); return nil }, front)
	t.Fatal("the armed cut never fired")
}

// TestDF105ShardDirBacklogDrains: a backlog of empty shard directories larger than one pass's slice
// (looseRmdirPass) is not idle and is continued, a slice per continuation, instead of a pass then
// idle-skipped ticks (one slice a day on an idle store); the drained store settles idle again.
func TestDF105ShardDirBacklogDrains(t *testing.T) {
	old := maintContinueMinGap
	maintContinueMinGap = 10 * time.Millisecond
	t.Cleanup(func() { maintContinueMinGap = old })
	s, dir := df48Store(t)
	defer s.Close()
	const want = 3 * looseRmdirPass
	n := 0
	for a := 0; a < 256 && n < want; a++ {
		for b := 0; b < 256 && n < want; b += 7 {
			mustOK(t, os.MkdirAll(filepath.Join(dir, "chunks", fmt.Sprintf("%02x", a), fmt.Sprintf("%02x", b)), 0o755))
			n++
		}
	}
	dirs := func() int {
		m, err := filepath.Glob(filepath.Join(dir, "chunks", "*", "*"))
		mustOK(t, err)
		return len(m)
	}
	// One pass takes one slice and leaves the rest pending: not idle, continued.
	rep := df92Pass1(t, s, true)
	if rep.ShardDirsRemoved == 0 || rep.ShardDirsPending == 0 || rep.foundNothing() || !rep.continuation() || s.maintIdle() {
		t.Fatalf("first slice: removed %d pending %d nothing %v cont %v idle %v", rep.ShardDirsRemoved, rep.ShardDirsPending, rep.foundNothing(), rep.continuation(), s.maintIdle())
	}
	left := dirs()
	if left == 0 || left > want-looseRmdirPass {
		t.Fatalf("after one slice %d of %d directories left", left, want)
	}
	// The runner (an hour's interval) drains the rest by continuations.
	opt := defaultMaintOptions()
	mustOK(t, s.startMaintenance(opt, time.Hour, -1))
	defer s.stopMaintenance()
	s.triggerMaintenance()
	deadline := time.Now().Add(60 * time.Second)
	var st MaintStatus
	for {
		st = s.maintenanceStatus()
		if l := st.Last; l != nil && !st.Running && st.ContinueAt == nil && l.ShardDirsPending == 0 && st.Passes > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("backlog not drained: %+v", st)
		}
		time.Sleep(10 * time.Millisecond)
	}
	s.stopMaintenance()
	if d := dirs(); d != 0 || st.Continued == 0 {
		t.Fatalf("%d directories left after %d passes, %d continuations", d, st.Passes, st.Continued)
	}
	t.Logf("%d directories: %d left after one slice, drained in %d passes (%d continuations)", want, left, st.Passes, st.Continued)
	// Nothing left: the next pass finds nothing and the store is idle.
	if rep := df92Pass1(t, s, true); !rep.foundNothing() || rep.continuation() || !s.maintIdle() {
		t.Fatalf("drained store: nothing %v cont %v idle %v %+v", rep.foundNothing(), rep.continuation(), s.maintIdle(), rep)
	}
	// A body published into a removed directory's place still lands and reads back.
	body := b4Body(105, 1900)
	_, err := s.PutObject("b", "after", body, "application/octet-stream", nil)
	mustOK(t, err)
	_, got, err := s.GetObject("b", "after")
	mustOK(t, err)
	if !bytes.Equal(got, body) {
		t.Fatal("object written after the drain does not read back")
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %+v", err, res.Issues)
	}
}
