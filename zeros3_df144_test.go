package main

// DF144: folded journal history (section 7e2). The oracle everywhere is a replay
// of every frame the store ever appended, which the test keeps itself.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// df144Load drives a store with every journaled mutation and keeps the whole
// original journal.
type df144Load struct {
	t    testing.TB
	s    *Store
	dir  string
	r    *rand.Rand
	log  []byte
	keys map[[2]string]bool
	ups  [][3]string
	size map[[2]string]int64
}

// df144Small makes folds happen at test sizes.
func df144Small(t testing.TB, pass int64) {
	save, lag, rows := foldMinSave, foldLag, foldPassRows
	foldMinSave, foldLag, foldPassRows = 1, 2<<10, pass
	t.Cleanup(func() { foldMinSave, foldLag, foldPassRows = save, lag, rows })
}

func newDF144Load(t testing.TB, seed uint64) *df144Load {
	l := &df144Load{t: t, dir: t.TempDir(), r: rand.New(rand.NewPCG(144, seed)), keys: map[[2]string]bool{}, size: map[[2]string]int64{}}
	l.open()
	l.must(l.s.CreateBucket("b"))
	return l
}

func (l *df144Load) must(err error) {
	l.t.Helper()
	if err != nil {
		l.t.Fatal(err)
	}
}

func (l *df144Load) open() {
	l.t.Helper()
	s, err := OpenStore(l.dir)
	l.must(err)
	l.s = s
}

// keep reads the frames appended since the last call, before anything seals.
func (l *df144Load) keep() {
	l.t.Helper()
	b := make([]byte, l.s.journal.writeOffset-int64(len(l.log)))
	if _, err := l.s.journal.log.ReadAt(b, int64(len(l.log))); err != nil {
		l.t.Fatal(err)
	}
	l.log = append(l.log, b...)
}

func (l *df144Load) key() string { return fmt.Sprintf("pkg%d/ü%02d", l.r.IntN(3), l.r.IntN(12)) }

func (l *df144Load) put(b, k string, body []byte) {
	l.t.Helper()
	ct := []string{"text/plain", "application/json", "x-odd/type"}[l.r.IntN(3)]
	_, err := l.s.PutObject(b, k, body, ct, nil)
	l.must(err)
	l.keys[[2]string{b, k}], l.size[[2]string{b, k}] = true, int64(len(body))
}

func (l *df144Load) step(i int) {
	l.t.Helper()
	b, k := "b", l.key()
	at := [2]string{b, k}
	cur, err := l.s.lookupObject(b, k)
	if err != nil {
		cur = nil
	}
	switch x := l.r.IntN(100); {
	case x < 30:
		l.put(b, k, fmt.Appendf(nil, "v%d", i))
	case x < 60: // an append, or the first write of the key
		if cur == nil {
			l.put(b, k, fmt.Appendf(nil, "a%d", i))
			return
		}
		body := fmt.Appendf(nil, "+%d", i)
		_, err := l.s.appendObject(appendRequest{bucket: b, key: k, off: cur.size, size: int64(len(body))}, bytes.NewReader(body))
		l.must(err)
	case x < 70:
		if err := l.s.DeleteObject(b, k); err != nil && !errors.Is(err, errNoSuchKey) {
			l.t.Fatal(err)
		}
	case x < 74:
		if cur != nil {
			dst := k + ".copy"
			_, _, err := l.s.CopyObject(CopyObjectRequest{SrcBucket: b, SrcKey: k, DstBucket: b, DstKey: dst})
			l.must(err)
			l.keys[[2]string{b, dst}] = true
		}
	case x < 78:
		if h, _, err := l.s.ListVersions(b, k); err == nil && len(h) > 0 {
			_, _, err := l.s.RestoreObjectVersion(b, k, h[l.r.IntN(len(h))].versionID)
			l.must(err)
		}
	case x < 81:
		l.s.maintPruneHistory(l.r.IntN(3))
	case x < 86:
		id, err := l.s.CreateMultipartUpload(b, k, "text/plain", map[string]string{"n": fmt.Sprint(i)})
		l.must(err)
		l.ups, l.keys[at] = append(l.ups, [3]string{b, k, id}), true
	case x < 93:
		if len(l.ups) > 0 {
			u := l.ups[l.r.IntN(len(l.ups))]
			_, err := l.s.UploadPart(u[0], u[1], u[2], 1+l.r.IntN(2), fmt.Appendf(nil, "part %d", i))
			l.must(err)
		}
	case x < 97:
		if n := len(l.ups); n > 0 {
			j := l.r.IntN(n)
			u := l.ups[j]
			l.ups = slices.Delete(l.ups, j, j+1)
			l.s.mu.Lock()
			p := l.s.uploads[u[2]].parts[1]
			l.s.mu.Unlock()
			if p == nil || l.r.IntN(3) == 0 {
				l.must(l.s.AbortMultipartUpload(u[0], u[1], u[2]))
				return
			}
			_, _, err := l.s.CompleteMultipartUpload(u[0], u[1], u[2], []completedPart{{PartNumber: 1, ETag: p.etag}})
			l.must(err)
		}
	default: // a bucket that comes and goes
		if err := l.s.CreateBucket("c"); err == nil {
			l.put("c", "x", fmt.Appendf(nil, "c%d", i))
			l.must(l.s.DeleteObject("c", "x"))
			if l.r.IntN(2) == 0 {
				l.must(l.s.DeleteBucket("c"))
			}
		} else {
			l.must(l.s.DeleteBucket("c"))
		}
	}
}

func (l *df144Load) seal() SealReport {
	l.t.Helper()
	l.keep()
	rep, err := l.s.maintainJournalSeal(1)
	l.must(err)
	if rep.Fold != nil && rep.Fold.Error != "" {
		l.t.Fatalf("fold: %s", rep.Fold.Error)
	}
	return rep
}

// df144Dump is the whole journaled state: buckets, roots, retained versions in
// order, uploads and parts, with the sequence of everything that has one.
func df144Dump(t testing.TB, s *Store, keys map[[2]string]bool, seqs bool) map[string]string {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	seq := func(n uint64) uint64 {
		if seqs {
			return n
		}
		return 0
	}
	out := map[string]string{}
	for n, b := range s.buckets {
		out["bucket "+n] = fmt.Sprint(b.count, b.createdAt.UnixNano())
	}
	for k := range keys {
		ck := nsKey(k[0], k[1])
		e, err := s.objFindCK(ck)
		if err != nil {
			t.Fatal(err)
		}
		if e != nil {
			out["object "+ck] = fmt.Sprintf("%s %x %d %s %s %d", e.manifestUUID, e.manifestSHA256, e.size, e.etag, e.contentType, seq(e.seq))
		}
		h, err := s.histFindCK(ck)
		if err != nil {
			t.Fatal(err)
		}
		for i, v := range h {
			out[fmt.Sprintf("version %s %d", ck, i)] = fmt.Sprintf("%s %s %x %d %s %s %d %s %d", v.versionID, v.manifestUUID, v.manifestSHA256,
				v.size, v.etag, v.contentType, v.archivedAt.UnixNano(), v.reason, seq(v.seq))
		}
	}
	for id, u := range s.uploads {
		out["upload "+id] = fmt.Sprint(u.bucket, u.key, u.contentType, u.metadata, u.createdAt.UnixNano())
		for n, p := range u.parts {
			out[fmt.Sprintf("part %s %d", id, n)] = fmt.Sprint(p.size, p.etag, len(p.chunks), p.uploadedAt.UnixNano())
		}
	}
	return out
}

// oracle replays the kept journal, up to n bytes of it, into a bare store.
func (l *df144Load) oracle(n int) map[string]string {
	l.t.Helper()
	o := &Store{root: l.dir, format: l.s.formatSnapshot(), buckets: map[string]*bucketEntry{}, uploads: map[string]*multipartUpload{},
		replayIn: &strIntern{m: map[string]string{}}}
	o.ns.init()
	sc, applyErr, err := scanJournalFrames(bytes.NewReader(l.log[:n]), 0, int64(n), 0, false, o.applyRecord)
	if err != nil || applyErr != nil || sc.Damage != nil {
		l.t.Fatal(err, applyErr, sc.Damage)
	}
	return df144Dump(l.t, o, l.keys, true)
}

func df144Same(t testing.TB, what string, got, want map[string]string) {
	t.Helper()
	if maps.Equal(got, want) {
		return
	}
	n := 0
	for _, k := range slices.Sorted(maps.Keys(want)) {
		if got[k] != want[k] && n < 6 {
			t.Logf("%q: %q, want %q", k, got[k], want[k])
			n++
		}
	}
	for k := range got {
		if _, ok := want[k]; !ok && n < 12 {
			t.Logf("%q: %q, want nothing", k, got[k])
			n++
		}
	}
	t.Fatalf("%s: the state differs from the original journal's", what)
}

// check reopens the store with and without its checkpoint and compares it with
// the oracle; the last open is left as l.s.
func (l *df144Load) check(what string) {
	l.t.Helper()
	l.keep()
	want := l.oracle(len(l.log))
	df144Same(l.t, what+" (live)", df144Dump(l.t, l.s, l.keys, true), want)
	l.must(l.s.Close())
	for _, mode := range []string{"off", ""} {
		os.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", mode)
		l.open()
		df144Same(l.t, fmt.Sprintf("%s (checkpoint %q)", what, mode), df144Dump(l.t, l.s, l.keys, true), want)
		if got := l.s.journal; got.writeOffset != int64(len(l.log)) {
			l.t.Fatalf("%s: the journal ends at %d, want %d", what, got.writeOffset, len(l.log))
		}
		if mode == "off" {
			l.must(l.s.Close())
		}
	}
}

func df144Runs(s *Store) (runs, segs int) {
	for _, r := range s.journal.log.st.Load().segsOrNil() {
		segs++
		if r.meta.Run {
			runs++
		}
	}
	return runs, segs
}

// TestDF144FoldEquivalence: whatever mix of mutations, seals, checkpoints and
// reopens led there, a store with folded history replays to exactly the state
// that every original frame gives, and its history files hold no more of it.
func TestDF144FoldEquivalence(t *testing.T) {
	for seed := range uint64(8) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "")
			t.Setenv("ZEROS3_JOURNAL_COMPACT", []string{"", "off", "put", ""}[seed%4]) // the payload forms of older stores
			df144Small(t, []int64{2 << 20, 37, 200}[seed%3])
			l := newDF144Load(t, seed)
			runs := 0
			for i := range 900 {
				l.step(i)
				switch l.r.IntN(120) {
				case 0, 1, 2:
					if rep := l.seal(); rep.Fold != nil {
						runs += rep.Fold.Runs
					}
				case 3: // half of them with seals while the checkpoint is built
					l.keep()
					if i%2 == 0 {
						testHook = func(p string) {
							if p != hookNamespaceFrozen {
								return
							}
							testHook = nil
							for j := range 90 {
								l.step(10000 + i*100 + j)
								if j%40 == 39 {
									l.seal()
								}
							}
						}
					}
					l.must(l.s.nsConsolidate(true))
					testHook = nil
					l.seal()
					m, st := l.s.foldBarrier(), l.s.journal.log.st.Load()
					for _, g := range st.segs[:len(st.segs)-1] {
						if g.meta.Start < m && m < g.meta.End && (g.meta.Run || m-g.meta.Start > 20<<10) {
							t.Fatalf("the checkpoint at %d lies inside %s", m, g.meta.name())
						}
					}
				case 4:
					l.check(fmt.Sprintf("step %d", i))
				}
			}
			l.seal()
			l.check("end")
			if runs == 0 {
				t.Fatal("nothing was folded")
			}
			v, err := l.s.Verify(true)
			l.must(err)
			if !v.OK() {
				t.Fatalf("deep verify: %+v", v.Issues)
			}
			r, n := df144Runs(l.s)
			t.Logf("%d folds; %d runs of %d segments; %d original bytes", runs, r, n, len(l.log))
			l.must(l.s.Close())
			rep, err := inspectJournal(l.dir)
			l.must(err)
			if rep.SealedStatus != "ok" || rep.Damage != nil || rep.ValidEnd != int64(len(l.log)) || rep.FoldedRuns != r {
				t.Fatalf("inspect: %+v", rep)
			}
			// Every file in history/ is named by the descriptor.
			ents, _ := os.ReadDir(filepath.Join(l.dir, "journal", journalHistoryDir))
			if len(ents) != n {
				t.Fatalf("%d history files for %d segments", len(ents), n)
			}
			// The way back: a plain journal of the same net effect.
			want := l.oracle(len(l.log))
			u, err := unsealJournalStore(l.dir)
			l.must(err)
			if !u.Rewritten || u.Bytes >= int64(len(l.log)) {
				t.Fatalf("unseal: %+v", u)
			}
			f, err := readStoreFormat(l.dir)
			l.must(err)
			if f.sealEligible() || f.foldEligible() || slices.Contains(f.Features, journalFoldFeature) {
				t.Fatalf("still fenced: %+v", f)
			}
			l.open()
			strip := func(m map[string]string) map[string]string {
				out := map[string]string{}
				for k, v := range m {
					if strings.HasPrefix(k, "object ") || strings.HasPrefix(k, "version ") {
						v = v[:strings.LastIndexByte(v, ' ')]
					}
					out[k] = v
				}
				return out
			}
			df144Same(t, "unsealed", strip(df144Dump(t, l.s, l.keys, true)), strip(want))
			l.must(l.s.Close())
		})
	}
}

// df144Appends folds a store of a few objects that are appended to all the time.
func df144Appends(l *df144Load, n int) {
	l.t.Helper()
	for i := range n {
		k := fmt.Sprintf("log/%02d", i%7)
		body := fmt.Appendf(nil, "line %d\n", i)
		at := [2]string{"b", k}
		if l.size[at] == 0 {
			l.put("b", k, body)
			continue
		}
		_, err := l.s.appendObject(appendRequest{bucket: "b", key: k, off: l.size[at], size: int64(len(body))}, bytes.NewReader(body))
		l.must(err)
		l.size[at] += int64(len(body))
	}
}

// TestDF144Bounds: appends to a few objects leave history of the size of the
// objects, not of the number of appends; new objects alone never fold and are
// never read again to find out; a mixed store keeps what it retains.
func TestDF144Bounds(t *testing.T) {
	t.Run("appends", func(t *testing.T) {
		df144Small(t, 1<<20)
		l := newDF144Load(t, 1)
		var sizes []int64
		for range 6 {
			df144Appends(l, 400)
			rep := l.seal()
			sizes = append(sizes, rep.HistoryStored)
			if rep.Fold == nil && len(sizes) > 1 {
				t.Fatalf("no fold: %+v", rep)
			}
		}
		if last := sizes[len(sizes)-1]; last > sizes[0]*2 || last > 8<<10 {
			t.Fatalf("history grows with the appends: %v", sizes)
		}
		if _, n := df144Runs(l.s); n > 4 {
			t.Fatalf("%d segments", n)
		}
		l.check("appends")
		l.must(l.s.Close())
	})
	t.Run("new objects", func(t *testing.T) {
		df144Small(t, 1<<20)
		l := newDF144Load(t, 2)
		for round := range 5 {
			for i := range 200 {
				l.put("b", fmt.Sprintf("new/%d/%03d", round, i), []byte("x"))
			}
			before := sealBlocksInflated.Load()
			rep := l.seal()
			if rep.Fold != nil || slices.Contains(l.s.formatSnapshot().Features, journalFoldFeature) {
				t.Fatalf("folded: %+v", rep.Fold)
			}
			if n := sealBlocksInflated.Load() - before; n > 4 {
				t.Fatalf("a seal read %d sealed blocks", n)
			}
		}
		l.must(l.s.Close())
	})
	t.Run("retained versions", func(t *testing.T) {
		df144Small(t, 1<<20)
		l := newDF144Load(t, 3)
		for i := range 900 {
			l.put("b", fmt.Sprintf("doc%02d", i%30), fmt.Appendf(nil, "v%d", i))
			if i%300 == 299 {
				l.seal()
			}
		}
		h, _, err := l.s.ListVersions("b", "doc07")
		l.must(err)
		if len(h) != 29 {
			t.Fatalf("%d versions", len(h))
		}
		l.check("versions")
		for _, v := range h {
			if _, _, err := l.s.headReplicaVersion("b", "doc07", v.versionID); err != nil {
				t.Fatal(err)
			}
		}
		// Retiring them is what lets their rows go.
		before := l.s.journal.log.st.Load().storedBytes()
		l.s.maintPruneHistory(0)
		for i := range 60 {
			l.put("b", fmt.Sprintf("later%03d", i), nil)
		}
		l.seal()
		for i := range 60 {
			l.put("b", fmt.Sprintf("last%03d", i), nil)
		}
		l.seal()
		if after := l.s.journal.log.st.Load().storedBytes(); after > before/2 {
			t.Fatalf("history holds %d bytes after the prune, %d before", after, before)
		}
		l.check("pruned")
		l.must(l.s.Close())
	})
}

func (st *sealState) storedBytes() (n int64) {
	for _, s := range st.segsOrNil() {
		n += s.meta.Size
	}
	return n
}

// TestDF144Kill: a process killed at every boundary of a fold and of the way
// back leaves a store that opens to the same state (or, once an unseal is
// decided, refuses until it is finished), and the next run converges.
func TestDF144Kill(t *testing.T) {
	df144Small(t, 1<<20)
	if cut := os.Getenv("ZEROS3_DF144_KILL"); cut != "" {
		testHook = func(p string) {
			if p == cut {
				os.WriteFile(os.Getenv("ZEROS3_DF144_STORE")+".reached", []byte(cut), 0o644)
				syscall.Kill(os.Getpid(), syscall.SIGKILL)
			}
		}
		var err error
		if strings.HasPrefix(cut, "unfold") {
			_, err = unsealJournalStore(os.Getenv("ZEROS3_DF144_STORE"))
		} else {
			_, err = sealJournalStore(os.Getenv("ZEROS3_DF144_STORE"), false, 1)
		}
		t.Fatalf("missed the cut: %v", err)
	}
	for _, cut := range []string{hookFoldFenced, hookFoldRunStaged, hookFoldBeforeDescriptor, hookFoldDescriptorPublished, hookSealBeforePunch,
		hookUnfoldStaged, hookUnfoldDecided, hookUnfoldMovedAside} {
		t.Run(cut, func(t *testing.T) {
			l := newDF144Load(t, uint64(len(cut)))
			for i := range 500 {
				l.step(i)
				if i == 250 {
					l.seal()
				}
			}
			unfold := strings.HasPrefix(cut, "unfold")
			if unfold {
				l.seal()
				df144Appends(l, 300)
				l.seal()
				if r, _ := df144Runs(l.s); r == 0 {
					t.Fatal("nothing folded")
				}
			} else {
				df144Appends(l, 300)
			}
			l.keep()
			want := l.oracle(len(l.log))
			l.must(l.s.Close())
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDF144Kill$")
			child.Env = append(os.Environ(), "ZEROS3_DF144_KILL="+cut, "ZEROS3_DF144_STORE="+l.dir)
			out, err := child.CombinedOutput()
			var exit *exec.ExitError
			if ctx.Err() != nil || !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("expected a SIGKILL: %v\n%s", err, out)
			}
			if b, _ := os.ReadFile(l.dir + ".reached"); string(b) != cut {
				t.Fatalf("reached %q", b)
			}
			if unfold {
				s, err := OpenStore(l.dir)
				if cut == hookUnfoldStaged {
					l.must(err)
					df144Same(t, "before the decision", df144Dump(t, s, l.keys, true), want)
					l.must(s.Close())
				} else if err == nil || !errors.Is(err, errSealedHistory) || !strings.Contains(err.Error(), "unseal") {
					t.Fatalf("a decided unseal opened: %v", err)
				}
				u, err := unsealJournalStore(l.dir)
				l.must(err)
				if !u.Rewritten || u.Frames == 0 {
					t.Fatalf("%+v", u)
				}
				l.open()
				got := df144Dump(t, l.s, l.keys, false)
				if len(got) != len(want) {
					t.Fatalf("%d rows, want %d", len(got), len(want))
				}
				for k, v := range got { // the sequences are new ones
					w := want[k]
					if strings.HasPrefix(k, "object ") || strings.HasPrefix(k, "version ") {
						v, w = v[:strings.LastIndexByte(v, ' ')], w[:strings.LastIndexByte(w, ' ')]
					}
					if v != w {
						t.Fatalf("%q: %q, want %q", k, v, w)
					}
				}
				l.must(l.s.Close())
				return
			}
			l.open()
			l.check("after the cut")
			l.must(l.s.Close())
			rep, err := sealJournalStore(l.dir, false, 1)
			l.must(err)
			l.open()
			if r, _ := df144Runs(l.s); r == 0 {
				t.Fatalf("the rerun folded nothing: %+v", rep.Seal)
			}
			l.check("rerun")
			l.must(l.s.Close())
			ents, _ := os.ReadDir(filepath.Join(l.dir, "journal", journalHistoryDir))
			if len(ents) != rep.Seal.Segments {
				t.Fatalf("debris: %d files, %d segments", len(ents), rep.Seal.Segments)
			}
		})
	}
}

// TestDF144Damage: a flipped byte anywhere in a run, a missing run or a
// descriptor that disagrees refuses the store; nothing falls back.
func TestDF144Damage(t *testing.T) {
	df144Small(t, 1<<20)
	l := newDF144Load(t, 9)
	for range 3 {
		df144Appends(l, 300)
		l.seal()
	}
	l.must(l.s.Close())
	runs, _ := filepath.Glob(filepath.Join(l.dir, "journal", journalHistoryDir, "run-*.zjr"))
	if len(runs) != 1 {
		t.Fatalf("%v", runs)
	}
	refused := func(what string) {
		t.Helper()
		s, err := OpenStore(l.dir)
		if err == nil {
			s.Close()
			t.Fatalf("%s: opened", what)
		}
		if !errors.Is(err, errSealedHistory) || !errors.Is(err, errJournalRefused) {
			t.Fatalf("%s: %v", what, err)
		}
	}
	for _, p := range []string{runs[0], filepath.Join(l.dir, "journal", journalSealDesc)} {
		b, err := os.ReadFile(p)
		l.must(err)
		for _, i := range []int{0, 5, len(b) / 3, len(b) / 2, len(b) - 40, len(b) - 1} {
			bad := bytes.Clone(b)
			bad[i] ^= 0x10
			l.must(os.WriteFile(p, bad, 0o644))
			refused(fmt.Sprintf("%s byte %d", filepath.Base(p), i))
		}
		l.must(os.Remove(p))
		refused(filepath.Base(p) + " missing")
		l.must(os.WriteFile(p, b, 0o644))
	}
	l.open()
	l.check("restored")
	l.must(l.s.Close())
}

// TestDF144CursorsCheckpointsSalvage: what is bound to the journal keeps its
// meaning, or says plainly that it cannot be checked any more.
func TestDF144CursorsCheckpointsSalvage(t *testing.T) {
	df144Small(t, 1<<20)
	l := newDF144Load(t, 10)
	cursor := func(prev *journalCursor) (journalCursor, error) {
		l.t.Helper()
		return readJournalCursorJ1(l.s, prev)
	}
	df144Appends(l, 200)
	inside, err := cursor(nil)
	l.must(err)
	df144Appends(l, 200)
	l.must(l.s.nsConsolidate(true))
	at, err := cursor(nil) // at the checkpoint, which folds do not cross
	l.must(err)
	old, err := os.ReadFile(filepath.Join(l.dir, "journal", nsGenName))
	l.must(err)
	df144Appends(l, 400)
	l.seal()
	df144Appends(l, 400)
	l.seal()
	r, _ := df144Runs(l.s)
	if r != 2 {
		t.Fatalf("%d runs, want one on each side of the checkpoint", r)
	}
	now, err := cursor(&at)
	l.must(err)
	if now.Epoch != at.Epoch || now.StoreID != at.StoreID {
		t.Fatalf("the lineage changed: %+v %+v", at, now)
	}
	if _, err := cursor(&inside); !errors.Is(err, errJournalFolded) {
		t.Fatalf("a cursor inside a run: %v", err)
	}
	forged := at
	forged.Digest = strings.Repeat("0", 64)
	if _, err := cursor(&forged); err == nil || errors.Is(err, errJournalFolded) {
		t.Fatalf("a wrong digest at the boundary: %v", err)
	}
	if _, err := l.s.journal.log.ReadAt(make([]byte, 8), 100); !errors.Is(err, errJournalFolded) {
		t.Fatalf("a read inside a run: %v", err)
	}
	// The next checkpoint frees the boundary: one run remains.
	l.keep()
	l.must(l.s.nsConsolidate(true))
	df144Appends(l, 400)
	l.seal()
	df144Appends(l, 100)
	l.seal()
	if _, err := cursor(&at); !errors.Is(err, errJournalFolded) {
		t.Fatalf("a cursor at a former boundary: %v", err)
	}
	l.check("checkpoints")
	l.must(l.s.Close())
	// An old checkpoint put back binds bytes that are gone: replayed, not refused.
	cur, err := os.ReadFile(filepath.Join(l.dir, "journal", nsGenName))
	l.must(err)
	l.must(os.WriteFile(filepath.Join(l.dir, "journal", nsGenName), old, 0o644))
	rep, err := inspectJournal(l.dir)
	l.must(err)
	if len(rep.Checkpoints) != 1 || rep.Checkpoints[0].Status != checkpointSuperseded || strings.HasPrefix(rep.Verdict, "refused") {
		t.Fatalf("inspect: %+v %s", rep.Checkpoints, rep.Verdict)
	}
	l.open()
	l.check("superseded checkpoint")
	l.must(l.s.Close())
	l.must(os.WriteFile(filepath.Join(l.dir, "journal", nsGenName), cur, 0o644))
	// Salvage: a cut at a frame past the sealed end; below it, the way is unseal.
	l.open()
	end := int64(len(l.log))
	sealed := l.s.journal.log.sealedEnd()
	df144Appends(l, 20)
	l.keep()
	l.must(l.s.Close())
	if _, err := salvageJournal(l.dir, sealed-1, true); err == nil || !strings.Contains(err.Error(), "journal unseal") {
		t.Fatalf("a cut into folded history: %v", err)
	}
	rec, err := salvageJournal(l.dir, end, true)
	l.must(err)
	q, err := os.Open(filepath.Join(rec.Quarantine, "visibility.log"))
	l.must(err)
	defer q.Close()
	ql, err := newJournalLog(q, rec.Quarantine, rec.StoreID)
	l.must(err)
	kept := &Store{root: l.dir, format: l.s.formatSnapshot(), buckets: map[string]*bucketEntry{}, uploads: map[string]*multipartUpload{}, replayIn: &strIntern{m: map[string]string{}}}
	kept.ns.init()
	if _, aerr, err := scanJournalRange(ql, 0, int64(len(l.log)), 0, false, kept.applyRecord); err != nil || aerr != nil {
		t.Fatal(err, aerr)
	}
	df144Same(t, "the preserved original", df144Dump(t, kept, l.keys, true), l.oracle(len(l.log)))
	l.log = l.log[:end]
	l.open()
	l.check("salvaged")
	l.must(l.s.Close())
}

// TestDF144Upgrade: a store without the marker never folds; `journal seal
// -fold` adopts folding on it, reaching history that was sealed long ago, and
// new stores can opt out.
func TestDF144Upgrade(t *testing.T) {
	df144Small(t, 1<<20)
	t.Setenv("ZEROS3_JOURNAL_FOLD", "off")
	l := newDF144Load(t, 11)
	df144Appends(l, 500)
	l.seal()
	df144Appends(l, 500)
	l.seal()
	if r, n := df144Runs(l.s); r != 0 || n != 2 {
		t.Fatalf("%d runs of %d", r, n)
	}
	if b, err := os.ReadFile(filepath.Join(l.dir, "journal", journalSealDesc)); err != nil || b[5] != sealVersion {
		t.Fatalf("an unfolded store changed its descriptor: %v", err)
	}
	l.keep()
	l.must(l.s.Close())
	rep, err := sealJournalStoreFold(l.dir, false, true, 1)
	l.must(err)
	if f := rep.Seal.Fold; f == nil || f.Runs != 1 || f.RowsKept > 30 || rep.Seal.HistoryStored > 8<<10 {
		t.Fatalf("%+v %+v", rep.Seal, rep.Seal.Fold)
	}
	l.open()
	l.check("upgraded")
	l.must(l.s.Close())
}

// TestDF144Concurrent: folds run beside appends, reads, scans of the whole
// journal and a shared opener, whose files stay until it closes.
func TestDF144Concurrent(t *testing.T) {
	df144Small(t, 1<<20)
	l := newDF144Load(t, 12)
	df144Appends(l, 200)
	l.seal()
	df144Appends(l, 200)
	l.seal()
	shared, err := OpenStoreShared(l.dir)
	l.must(err)
	named := shared.journal.log.st.Load().segs
	stop := make(chan struct{})
	var wg, writers sync.WaitGroup
	final := make([]string, 4)
	for w := range final {
		writers.Go(func() {
			k := fmt.Sprintf("w%d", w)
			var body []byte
			for i := range 200 {
				line := fmt.Appendf(nil, "%d ", i)
				if i == 0 {
					_, err := l.s.PutObject("b", k, line, "text/plain", nil)
					if err != nil {
						t.Error(err)
					}
				} else if _, err := l.s.appendObject(appendRequest{bucket: "b", key: k, off: int64(len(body)), size: int64(len(line))}, bytes.NewReader(line)); err != nil {
					t.Error(err)
				}
				body = append(body, line...)
			}
			final[w] = string(body)
		})
	}
	wg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			end, seq := l.s.journalEnd()
			if _, last, _, aerr, err := replayJournalRange(l.s.journal.log, 0, end, 0, false, func(journalRecord) error { return nil }); err != nil || aerr != nil || last != seq {
				t.Errorf("scan: %v %v, seq %d want %d", err, aerr, last, seq)
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	})
	folds := 0
	for range 12 {
		rep, err := l.s.maintainJournalSeal(1)
		l.must(err)
		if rep.Fold != nil {
			folds += rep.Fold.Runs
			if rep.Fold.Error != "" {
				t.Error(rep.Fold.Error)
			}
		}
		l.must(l.s.nsConsolidate(true))
	}
	writers.Wait()
	close(stop)
	wg.Wait()
	if folds == 0 {
		t.Fatal("no fold")
	}
	// The shared opener still replays its own view from the files it named.
	for _, s := range named {
		if err := s.verify(make([]byte, 1<<16)); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, _, aerr, err := replayJournalRange(shared.journal.log, 0, shared.journal.writeOffset, 0, false, nil); err != nil || aerr != nil {
		t.Fatal(err, aerr)
	}
	l.must(shared.Close())
	if _, err := l.s.maintainJournalSeal(1); err != nil {
		t.Fatal(err)
	}
	for _, s := range named {
		if _, err := os.Stat(s.path); err == nil && !slices.ContainsFunc(l.s.journal.log.st.Load().segs, func(x *sealSegRef) bool { return x.path == s.path }) {
			t.Fatalf("%s was replaced but stays", filepath.Base(s.path))
		}
	}
	want := df144Dump(t, l.s, map[[2]string]bool{{"b", "w0"}: true, {"b", "w1"}: true, {"b", "w2"}: true, {"b", "w3"}: true, {"b", "log/03"}: true}, true)
	l.must(l.s.Close())
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "off")
	l.open()
	df144Same(t, "reopened", df144Dump(t, l.s, map[[2]string]bool{{"b", "w0"}: true, {"b", "w1"}: true, {"b", "w2"}: true, {"b", "w3"}: true, {"b", "log/03"}: true}, true), want)
	for w, body := range final {
		if _, got, err := l.s.GetObject("b", fmt.Sprintf("w%d", w)); err != nil || string(got) != body {
			t.Fatalf("writer %d: %v", w, err)
		}
	}
	l.must(l.s.Close())
}

// FuzzDF144Decode: the descriptor and the rows of a run decode or are refused,
// and what decodes encodes to the same bytes.
func FuzzDF144Decode(f *testing.F) {
	d := &sealDesc{Generation: 3, End: 300, LastSeq: 9, LastCRC: 7, HashBlock: 128, Blocks: make([][32]byte, 2), Tail: []byte("tail"),
		Segs: []sealSegMeta{{Start: 0, End: 200, FirstSeq: 1, LastSeq: 6, Size: 200, Run: true, LastCRC: 5, State: []byte("state")},
			{Start: 200, End: 300, FirstSeq: 7, LastSeq: 9, Size: 200}}}
	f.Add(d.encode()[:len(d.encode())-32], true)
	f.Add(encodeArchivedRow("b", "k", &journalArchivedVersionPayload{VersionID: newUUIDv7(), ManifestUUID: newUUIDv7(),
		ManifestSHA256: strings.Repeat("ab", 32), ETag: strings.Repeat("cd", 16), ContentType: "x/y", ArchivedAt: time.Unix(5, 6).UTC(), Reason: historyReasonOverwritten}), false)
	f.Fuzz(func(t *testing.T, b []byte, desc bool) {
		if desc {
			sum := sha256.Sum256(b)
			full := append(bytes.Clone(b), sum[:]...)
			if d, err := decodeSealDesc(full); err == nil && !bytes.Equal(d.encode(), full) {
				t.Fatal("a descriptor decodes but is not canonical")
			}
			return
		}
		var p journalDeleteObjectPayloadV2
		if sum, err := decodeArchivedRow(b, &p, nil, nil); err == nil {
			p.Archived.ManifestSHA256 = fmt.Sprintf("%x", sum)
			if got := encodeArchivedRow(p.Bucket, p.Key, &p.Archived); !bytes.Equal(got, b) {
				t.Fatal("an archive row decodes but is not canonical")
			}
		}
		scanRunBlock(b, 0, 1<<20, func(journalRecord) error { return nil })
		var row foldRow
		h := newFoldHasher()
		for _, typ := range []byte{recordTypePutObjectRootV2, recordTypeDeleteObjectRootV2, recordTypeArchivedRow, recordTypePruneHistory} {
			h.readFoldRow(journalRecord{seq: 1, recType: typ, payload: b}, &row)
		}
	})
}

// TestDF144SnapshotBackupHandoff: what copies a store or holds on to its past
// does not notice folds: a snapshot restores versions whose commits are gone
// from the journal, a backup and a prepared handoff taken between folds are
// exact, and the owner's lineage goes on.
func TestDF144SnapshotBackupHandoff(t *testing.T) {
	df144Small(t, 1<<20)
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df144", 3, 0)
	l := newDF144Load(t, 13)
	l.must(l.s.Close())
	l.dir = dir
	l.open()
	l.log = nil
	l.keep()
	for k := range bodies {
		l.keys[[2]string{"b", k}] = true
	}
	churn := func() {
		df144Appends(l, 300)
		if rep := l.seal(); rep.Fold == nil && rep.Segments > 2 {
			t.Fatalf("no fold: %+v", rep)
		}
	}
	churn()
	snapped := map[string][]byte{}
	for i := range 7 {
		k := fmt.Sprintf("log/%02d", i)
		_, b, err := l.s.GetObject("b", k)
		l.must(err)
		snapped[k] = b
	}
	entries, err := l.s.captureSnapshotEntries("b", "")
	l.must(err)
	snap := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
	l.must(l.s.publishSnapshot(snap))
	churn()
	churn()
	l.keep()
	atBackup := df144Dump(t, l.s, l.keys, true)
	l.must(l.s.Close())

	art := filepath.Join(t.TempDir(), "backup")
	df38Backup(t, l.dir, art)
	if _, err := RemoteBackupVerify(art, true); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "D")
	if _, err := HandoffMove(l.dir, dst, true); err != nil {
		t.Logf("prepare: %v", err) // a remote store does not move (DF142)
	}
	l.open()
	churn()
	churn()
	l.check("source")
	v, err := l.s.Verify(true)
	l.must(err)
	if !v.OK() {
		t.Fatalf("%+v", v.Issues)
	}
	for _, e := range entries { // every body the snapshot names is still there
		if want, ok := snapped[e.Key]; ok {
			sha, err := decodeHexSHA256(e.ManifestSHA256)
			l.must(err)
			m, _, err := l.s.readManifestSHA(e.ManifestUUID, sha)
			l.must(err)
			got, err := l.s.readManifestRange(m, byteRange{0, e.Size - 1})
			l.must(err)
			if !bytes.Equal(got, want) {
				t.Fatalf("snapshot %s: %d bytes, want %d", e.Key, len(got), len(want))
			}
		}
	}
	l.must(l.s.Close())
	for _, mode := range []string{remoteRoleReader, "local"} {
		dest := filepath.Join(t.TempDir(), mode)
		df38Restore(t, art, dest, mode)
		open := OpenStore
		if mode == remoteRoleReader {
			open = OpenStoreShared
		}
		s, err := open(dest)
		l.must(err)
		df144Same(t, mode+" restore", df144Dump(t, s, l.keys, true), atBackup)
		if runs, _ := df144Runs(s); runs == 0 {
			t.Fatal("the restored history is not folded")
		}
		l.must(s.Close())
	}
}

// TestDF144Handoff: a store prepared between folds moves exactly.
func TestDF144Handoff(t *testing.T) {
	df144Small(t, 1<<20)
	x := df142Store(t)
	l := &df144Load{t: t, dir: x.dir, keys: map[[2]string]bool{}, size: map[[2]string]int64{}}
	l.r = rand.New(rand.NewPCG(144, 14))
	l.open()
	l.keep()
	for _, k := range []string{"k0", "k1", "k2", "k3", "text", "big", "tiny"} {
		l.keys[[2]string{"b", k}] = true
	}
	dst := filepath.Join(t.TempDir(), "D")
	for range 4 {
		df144Appends(l, 300)
		l.seal()
		if _, err := HandoffMove(l.dir, dst, true); err != nil {
			t.Fatal(err)
		}
	}
	if r, _ := df144Runs(l.s); r == 0 {
		t.Fatal("no run")
	}
	l.check("source")
	want := df144Dump(t, l.s, l.keys, true)
	l.must(l.s.Close())
	df142Move(t, l.dir, dst)
	src := l.dir
	if _, err := OpenStore(src); !errors.Is(err, errHandedOff) {
		t.Fatalf("the source still opens: %v", err)
	}
	l.dir = dst
	l.open()
	df144Same(t, "moved", df144Dump(t, l.s, l.keys, true), want)
	df144Appends(l, 300)
	l.seal()
	l.check("moved and folded again")
	ents, _ := os.ReadDir(filepath.Join(dst, "journal", journalHistoryDir))
	if _, n := df144Runs(l.s); len(ents) != n {
		t.Fatalf("%d history files, %d segments: stale prepared files", len(ents), n)
	}
	l.must(l.s.Close())
	x.check(t, dst)
}

// TestDF144ForkFolded: a fork reads its source over HTTP while the source folds.
func TestDF144ForkFolded(t *testing.T) {
	df144Small(t, 1<<20)
	srv, dir, cfgFor, closeFn := newForkTestServer(t, "b", "dst")
	defer closeFn()
	l := newDF144Load(t, 15)
	l.must(l.s.Close())
	l.s, l.dir = srv.store, dir
	l.log = nil
	l.keep()
	for range 3 {
		df144Appends(l, 300)
		l.seal()
	}
	res, err := replicateNamespace(namespaceReplicateConfig{Source: cfgFor("b"), Dest: cfgFor("dst"), DestMustBeAbsent: true})
	l.must(err)
	if !res.OK() || res.Replicated != 7 {
		t.Fatalf("%+v", res)
	}
	for i := range 7 {
		k := fmt.Sprintf("log/%02d", i)
		_, a, err := l.s.GetObject("b", k)
		l.must(err)
		_, b, err := l.s.GetObject("dst", k)
		l.must(err)
		if !bytes.Equal(a, b) || int64(len(a)) != l.size[[2]string{"b", k}] {
			t.Fatalf("%s: %d and %d bytes, want %d", k, len(a), len(b), l.size[[2]string{"b", k}])
		}
		l.keys[[2]string{"dst", k}] = true
	}
	df144Appends(l, 300)
	l.seal()
	l.keep()
	df144Same(t, "forked", df144Dump(t, l.s, l.keys, true), l.oracle(len(l.log)))
}
