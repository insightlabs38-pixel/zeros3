package main

// DF144 to DF147 together: grouped appends, operation receipts, paged chunk lists and folded journal history on
// the same objects.

import (
	"bytes"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// df147Fold folds the history of l's store: other objects grow until all that happened so far is in runs.
func df147Fold(l *df146Lab) {
	l.t.Helper()
	s := l.srv.store
	df144Small(l.t, 1<<20)
	end := s.journal.end.Load()
	for i := range 4 {
		for j := range 60 {
			l.must(http.MethodPut, "filler", []byte("line of filler\n"), map[string]string{appendOffsetHeader: strconv.Itoa((i*60 + j) * 15)})
		}
		rep, err := s.maintainJournalSeal(1)
		if err != nil || rep.Fold != nil && rep.Fold.Error != "" {
			l.t.Fatalf("seal: %+v %v", rep, err)
		}
	}
	if m := s.journal.log.st.Load().lastRun(); m == nil || m.End < end {
		l.t.Fatalf("the runs end before %d: %+v", end, m)
	}
	l.must(http.MethodDelete, "filler", nil, nil)
}

// df147Rows lists the manifest UUIDs of the PUT rows that the runs hold.
func df147Rows(t *testing.T, s *Store) (ids []string) {
	t.Helper()
	st := s.journal.log.st.Load()
	for _, seg := range st.segsOrNil() {
		if !seg.meta.Run {
			continue
		}
		_, fnErr, err := s.journal.log.scanRun(st, seg, false, func(rec journalRecord) error {
			if rec.recType != recordTypePutObjectRootV2 {
				return nil
			}
			var p journalPutPayloadV2
			_, err := decodeJournalBinPut(rec.payload, &p)
			ids = append(ids, p.ManifestUUID)
			return err
		})
		if fnErr != nil || err != nil {
			t.Fatal(fnErr, err)
		}
	}
	return ids
}

// A fold keeps a superseded root exactly while its receipt can be asked for, and never lets a deleted object
// come back with one.
func TestDF147FoldKeepsReceipts(t *testing.T) {
	l := newDF146Lab(t)
	s := l.srv.store
	root := func(key string, age time.Duration, size int64, body string) string { // a root with a receipt of that age
		var tail [8]byte
		copy(tail[:], key)
		tail[0] = tail[0]&0x3f | 0x80
		ing, err := s.ingestStream(strings.NewReader(body), true, ingestOptions{size: int64(len(body))})
		if err != nil {
			t.Fatal(err)
		}
		man := buildManifestV1FromRefs(ing.chunks, ing.size, ing.objSHA256, fmt.Sprintf("%x", ing.etagMD5), "x/y", nil)
		man.ManifestUUID = operationUUID(tail, operationRoot, time.Now().Add(-age).UnixMilli())
		man.VersionID = man.ManifestUUID
		if _, _, err := s.publish(publicationIntent{bucket: "b", key: key, man: man, ingested: &ing}); err != nil {
			t.Fatal(err)
		}
		return man.ManifestUUID
	}
	grow := func(key string, n int) {
		for range n {
			l.must(http.MethodPut, key, []byte("+"), map[string]string{appendOffsetHeader: strconv.Itoa(l.size(key))})
		}
	}
	young, old := root("young", time.Hour, 0, "young"), root("old", operationRetention+time.Hour, 0, "old")
	grow("young", 3)
	grow("old", 3)
	gone := root("gone", time.Hour, 0, "gone")
	grow("gone", 2)
	l.must(http.MethodDelete, "gone", nil, nil)
	// A prune that ran while the clock was ahead: the deleted version goes, and its DELETE has nothing left to say.
	s.mu.Lock()
	hist, err := s.histFind("b", "gone")
	s.mu.Unlock()
	if err != nil || len(hist) != 1 {
		t.Fatalf("history of the deleted object: %v %v", hist, err)
	}
	if err := s.ApplyHistoryPrune(&HistoryPruneResult{Versions: []historyPruneVersion{{Bucket: "b", Key: "gone", VersionID: hist[0].versionID, manSHA: hist[0].manifestSHA256}}}); err != nil {
		t.Fatal(err)
	}
	df147Fold(l)
	rows := df147Rows(t, s)
	if !slices.Contains(rows, young) || !slices.Contains(rows, gone) || slices.Contains(rows, old) {
		t.Fatalf("rows %v: want %s and %s, not %s", rows, young, gone, old)
	}
	// What a replay makes of the runs, without a checkpoint.
	l.ts.Close()
	s.Close()
	os.Remove(filepath.Join(l.dir, "journal", nsGenName))
	if s, err = OpenStore(l.dir); err != nil {
		t.Fatal(err)
	}
	l.df143Lab = newDF143Lab(t, s)
	if got := string(l.get("young")); got != "young+++" {
		t.Fatalf("young: %q", got)
	}
	if code, _, _ := l.do(http.MethodGet, "gone", nil, nil); code != http.StatusNotFound {
		t.Fatalf("the deleted object is back: %d", code)
	}
	u, _ := nsParseUUID(young)
	if r, _ := s.superseded.find([8]byte(u[8:]), 0); r == nil {
		t.Fatal("the replay did not find young")
	}
	// A lookup that begins inside a run reads all of that run.
	oldBytes := supersededScanBytes
	defer func() { supersededScanBytes = oldBytes }()
	run := s.journal.log.st.Load().segs[0].meta
	if !run.Run {
		t.Fatalf("the history does not begin with a run: %+v", run)
	}
	for _, from := range []int64{run.Start + 1, run.End - 1, run.End, run.End + 1} {
		off, seq, ok := s.journal.log.frameFrom(from, s.journal.end.Load())
		if want := from < run.End; !ok || (off == run.Start && seq == run.FirstSeq) != want || !want && off < from {
			t.Fatalf("from %d (run %d to %d): %d %d %v", from, run.Start, run.End, off, seq, ok)
		}
	}
	supersededScanBytes = s.journal.end.Load() - run.End + 1
	s.superseded = supersededRoots{}
	s.superseded.floor = time.Now().UnixMilli()
	if r, known := s.scanSuperseded([8]byte(u[8:]), 0); r == nil || !known {
		t.Fatalf("young is not found through the run: %v", known)
	}
}

// An operation is the last append of its root: one that follows it waits for the next root, and names it there.
func TestDF147OperationEndsRun(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	op, err := s.newOperation("b", "k", "", newUUIDv7())
	if err != nil {
		t.Fatal(err)
	}
	a := &appendMember{req: appendRequest{bucket: "b", key: "k", op: op}, data: []byte("op"), wake: make(chan struct{}, 1)}
	b := &appendMember{req: appendRequest{bucket: "b", key: "k", off: 2, id: "b", afterID: "x", afterOp: op.tail}, data: []byte("b"), wake: make(chan struct{}, 1)}
	l := &appendLane{q: []*appendMember{b, a}}
	if run := l.next(nil); len(run) != 1 || run[0] != a || len(l.q) != 1 || b.done {
		t.Fatalf("run %d, queue %d, follower %v", len(run), len(l.q), b.err)
	}
	if run := l.next(&objectEntry{size: 2, manifestUUID: op.uuid(operationRoot)}); len(run) != 1 || run[0] != b {
		t.Fatalf("the follower did not start: %v", b.err)
	}
}

// One producer's day in small: a long log grown by windows of appends that share commits and by operations, a
// table overwritten and deleted by operations, pruned, folded, collected and restarted. Then every operation is
// sent again: to the store, to a copy of it with a plain journal and to the machine it moves to. A snapshot taken on the way
// restores by itself. Once with today's formats and once in a store of the formats before them.
func TestDF147Group(t *testing.T) {
	for _, format := range []string{"new", "before"} {
		t.Run(format, func(t *testing.T) {
			isNew := format == "new"
			if !isNew {
				t.Setenv("ZEROS3_JOURNAL_FOLD", "off")
				t.Setenv("ZEROS3_MANIFEST_PAGES", "off")
			}
			df144Small(t, 1<<20)
			l := newDF146Lab(t)
			s := l.srv.store
			skipUnlessUnits(t, s)
			r := rand.New(rand.NewSource(147))
			log := []byte{}
			type sent struct {
				id, method, key string
				body            []byte
				hdr             map[string]string
				first           df146Reply
			}
			var ops []sent
			op := func(method, key string, body []byte, hdr map[string]string) sent {
				x := sent{id: newUUIDv7(), method: method, key: key, body: body, hdr: hdr}
				x.first = l.op(x.id, method, key, body, hdr)
				if x.first.code/100 != 2 || x.first.outcome != operationApplied {
					t.Fatalf("%s %s: %+v", method, key, x.first)
				}
				ops = append(ops, x)
				return x
			}
			appendOp := func(body []byte) *df147Part {
				off := int64(len(log))
				x := op(http.MethodPut, "log", body, map[string]string{appendOffsetHeader: strconv.FormatInt(off, 10)})
				log = append(log, body...)
				if x.first.h.Get("Etag") != df147ETag(log) {
					t.Fatalf("append at %d: ETag %s", off, x.first.h.Get("Etag"))
				}
				return &df147Part{off: off, id: x.id}
			}
			last := appendOp(df143Bytes(r, 9<<20, false))
			var snap string
			var snapLog []byte
			for round := range 4 {
				// A window behind an operation: the first part names it.
				bodies := make([][]byte, 16)
				for i := range bodies {
					bodies[i] = df143Bytes(r, 100+r.Intn(3000), i%2 == 0)
				}
				parts := df147Chain(int64(len(log)), last, fmt.Sprintf("w%d", round), bodies...)
				log = append(log, bytes.Join(bodies, nil)...)
				var wg sync.WaitGroup
				for _, i := range r.Perm(len(parts)) {
					p := parts[i]
					wg.Go(func() {
						code, msg, h := l.appendAt("log", p.off, p.body, p.hdr)
						if end := p.off + int64(len(p.body)); code != 200 || h.Get("Etag") != df147ETag(log[:end]) {
							t.Errorf("part at %d: %d %s", p.off, code, msg)
						}
					})
				}
				wg.Wait()
				if t.Failed() {
					return
				}
				last = appendOp(df143Bytes(r, 2000, true))
				op(http.MethodPut, "table", df143Bytes(r, 5000, true), map[string]string{"Content-Type": "x/t"})
				if round%2 == 1 {
					op(http.MethodDelete, "table", nil, nil)
				}
				if round == 1 {
					snap, snapLog = df140Snap(t, s, "b"), bytes.Clone(log)
				}
				for i := range 40 {
					l.must(http.MethodPut, "other", []byte("line of filler\n"), map[string]string{appendOffsetHeader: strconv.Itoa((round*40 + i) * 15)})
				}
				s.maintPruneHistory(0)
				if rep, err := s.maintainJournalSeal(1); err != nil || rep.Fold != nil && rep.Fold.Error != "" {
					t.Fatalf("seal: %+v %v", rep, err)
				}
			}
			if n := s.lanes.joined.Load(); n < 10 {
				t.Fatalf("%d appends shared a commit", n)
			}
			if got := s.journal.log.folded(); got != isNew {
				t.Fatalf("history folded: %v", got)
			}
			if got := df145Paged(t, s, "b", "log"); got != isNew {
				t.Fatalf("list paged: %v", got)
			}
			features := s.formatSnapshot().Features
			if slices.Contains(features, journalFoldFeature) != isNew || slices.Contains(features, manifestPagesFeature) != isNew {
				t.Fatalf("features %v", features)
			}
			again := func(what string, l *df146Lab) {
				t.Helper()
				for _, x := range ops {
					before := l.state(x.key)
					if got := l.op(x.id, x.method, x.key, x.body, x.hdr); got.code != x.first.code || got.outcome != operationReplayed || got.h.Get("Etag") != x.first.h.Get("Etag") {
						t.Fatalf("%s: %s %s again: %+v, first %+v", what, x.method, x.key, got, x.first)
					}
					if after := l.state(x.key); after != before {
						t.Fatalf("%s: a retry changed %s: %s, was %s", what, x.key, after, before)
					}
				}
				if got := l.get("log"); !bytes.Equal(got, log) {
					t.Fatalf("%s: the log has %d bytes, want %d", what, len(got), len(log))
				}
				df145Verify(t, l.srv.store)
			}
			again("same process", l)
			l.reopen()
			again("reopened", l)
			l.checkpointed()
			again("from a checkpoint", l)

			// Work goes on after the restart: the state of the paged list, the last receipt and the lane fit together.
			next := df147Chain(int64(len(log)), last, "next", []byte("one\n"), []byte("two\n"))
			for _, p := range next {
				if code, msg, _ := l.appendAt("log", p.off, p.body, p.hdr); code != 200 {
					t.Fatalf("after the restart: %d %s", code, msg)
				}
				log = append(log, p.body...)
			}
			var bundle bytes.Buffer
			if _, err := l.srv.store.exportBundle(snap, &bundle, true); err != nil {
				t.Fatal(err)
			}
			l.ts.Close()
			if err := l.srv.store.Close(); err != nil {
				t.Fatal(err)
			}
			if _, err := gcCollect(l.dir, true); err != nil {
				t.Fatal(err)
			}
			open := func(dir string) *df146Lab {
				s, err := OpenStore(dir)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { s.Close() })
				return &df146Lab{newDF143Lab(t, s), dir}
			}
			plain, moved := filepath.Join(t.TempDir(), "plain"), filepath.Join(t.TempDir(), "moved")
			if out, err := exec.Command("cp", "-a", l.dir, plain).CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, out)
			}
			if _, err := unsealJournalStore(plain); err != nil {
				t.Fatal(err)
			}
			again("a copy with a plain journal", open(plain))
			df142Move(t, l.dir, moved)
			again("handed off", open(moved))
			d := OpenStoreT(t, t.TempDir())
			if _, err := d.importBundle(bytes.NewReader(bundle.Bytes())); err != nil {
				t.Fatal(err)
			}
			if got := df143ReadSnapshot(t, d, snap, "log"); !bytes.Equal(got, snapLog) {
				t.Fatalf("the restored snapshot has %d bytes, want %d", len(got), len(snapLog))
			}
			df145Verify(t, d)
		})
	}
}
