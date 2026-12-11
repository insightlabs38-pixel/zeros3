package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand/v2"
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

// DF56: unified publication units (section 4e).

func df56Writer(t testing.TB, on bool) {
	old := txnPublicationForce
	txnPublicationForce = map[bool]string{true: "txn", false: "split"}[on]
	t.Cleanup(func() { txnPublicationForce = old })
}

func df56Body(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return b
}

// df56Image copies a store as a crash image would leave it: journalLen >= 0 cuts
// visibility.log there (its unsynced pages lost).
func df56Image(t *testing.T, src string, journalLen int64) string {
	t.Helper()
	dst := t.TempDir()
	copyTree(t, src, dst)
	if journalLen >= 0 {
		mustOK(t, os.Truncate(filepath.Join(dst, "journal", "visibility.log"), journalLen))
	}
	return dst
}

func df56JournalSize(t *testing.T, dir string) int64 {
	t.Helper()
	fi, err := os.Stat(filepath.Join(dir, "journal", "visibility.log"))
	mustOK(t, err)
	return fi.Size()
}

// df56Check reopens dir and requires exactly want (key -> body; nil = absent).
func df56Check(t *testing.T, dir string, want map[string][]byte) *Store {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	for k, body := range want {
		_, got, err := s.GetObject("b", k)
		if body == nil {
			if err == nil {
				t.Fatalf("%s: present, want absent", k)
			}
			continue
		}
		if err != nil || !bytes.Equal(got, body) {
			s.Close()
			t.Fatalf("%s: inexact after recovery (%v)", k, err)
		}
	}
	return s
}

func TestDF56UnitCodec(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	tag := txnStoreTag("store-a")
	u := txnUnit{off: 4096, first: 77, n: 2, tail: bytes.Repeat([]byte{1}, txnTailBytes), frames: []byte("frames-bytes")}
	b := encodeTxnUnit(key, tag, u)
	got, ok := decodeTxnUnit(key, tag, b)
	if !ok || got.off != u.off || got.first != u.first || got.n != u.n || !bytes.Equal(got.tail, u.tail) || !bytes.Equal(got.frames, u.frames) {
		t.Fatalf("round trip: %v %+v", ok, got)
	}
	if _, ok := decodeTxnUnit(bytes.Repeat([]byte{8}, 32), tag, b); ok {
		t.Fatal("accepted under another key")
	}
	if _, ok := decodeTxnUnit(key, txnStoreTag("store-b"), b); ok {
		t.Fatal("accepted for another store")
	}
	for i := range b {
		c := slices.Clone(b)
		c[i] ^= 0x40
		if _, ok := decodeTxnUnit(key, tag, c); ok {
			t.Fatalf("accepted with byte %d flipped", i)
		}
	}
	for n := range len(b) {
		if _, ok := decodeTxnUnit(key, tag, b[:n]); ok {
			t.Fatalf("accepted truncated to %d", n)
		}
	}
	// a short offset cannot claim a longer predecessor
	if _, ok := decodeTxnUnit(key, tag, encodeTxnUnit(key, tag, txnUnit{off: 3, first: 1, n: 1, tail: []byte("abcd"), frames: []byte("x")})); ok {
		t.Fatal("accepted a tail longer than its offset")
	}
}

// TestDF56OneBarrier: a small PUT, overwrite or delete costs one segment fsync
// and no journal fsync; the split writer pays both.
func TestDF56OneBarrier(t *testing.T) {
	for _, on := range []bool{false, true} {
		t.Run(fmt.Sprint("txn=", on), func(t *testing.T) {
			df56Writer(t, on)
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			r := rand.New(rand.NewPCG(1, 56))
			mustOK2(s.PutObject("b", "warm", df56Body(r, 100), "", nil)) // creates the segment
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
			const n = 30
			for i := range n {
				_, err := s.PutObject("b", fmt.Sprintf("k%02d", i%10), df56Body(r, 1024), "text/plain", map[string]string{"i": strconv.Itoa(i)})
				mustOK(t, err)
			}
			mustOK(t, s.DeleteObject("b", "k03"))
			ops := int64(n + 1)
			if on {
				if segSyncs.Load() != ops || jSyncs.Load() != 0 || s.txnUnits.Load() != ops+1 {
					t.Fatalf("txn: %d segment fsyncs, %d journal fsyncs, %d units for %d ops", segSyncs.Load(), jSyncs.Load(), s.txnUnits.Load(), ops)
				}
				if !slices.Contains(s.formatSnapshot().Features, txnPubFeature) {
					t.Fatal("no txnpub fence")
				}
			} else if segSyncs.Load() != n || jSyncs.Load() != ops {
				t.Fatalf("split: %d segment fsyncs, %d journal fsyncs for %d ops", segSyncs.Load(), jSyncs.Load(), ops)
			}
		})
	}
}

// df56Populate writes a history-bearing workload in txn mode and returns the
// store, the journal length that was durable before the first unit, and the
// expected live state.
func df56Populate(t *testing.T, seed uint64) (string, int64, map[string][]byte, *Store) {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	durable := df56JournalSize(t, dir)
	r := rand.New(rand.NewPCG(seed, 56))
	want := map[string][]byte{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for w := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rr := rand.New(rand.NewPCG(seed, uint64(w)))
			for i := range 25 {
				k := fmt.Sprintf("w%d/%02d", w, i%7)
				if i%9 == 8 {
					if err := s.DeleteObject("b", k); err != nil && !errors.Is(err, errNoSuchKey) {
						t.Error(err)
					}
					mu.Lock()
					want[k] = nil
					mu.Unlock()
					continue
				}
				body := df56Body(rr, 1+rr.IntN(9000))
				if _, err := s.PutObject("b", k, body, "", nil); err != nil {
					t.Error(err)
				}
				mu.Lock()
				want[k] = body
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	big := df56Body(r, 3<<20) // a direct-pack object: its manifest still rides in a unit
	mustOK2(s.PutObject("b", "big", big, "", nil))
	want["big"] = big
	if s.txnUnits.Load() == 0 {
		t.Fatal("no units written")
	}
	return dir, durable, want, s
}

func df56Versions(t *testing.T, s *Store, keys []string) string {
	t.Helper()
	var b strings.Builder
	for _, k := range keys {
		vs, cur, err := s.ListVersions("b", k)
		if err != nil && !errors.Is(err, errNoSuchKey) {
			t.Fatal(err)
		}
		if cur != nil {
			fmt.Fprintf(&b, "%s cur %s %d %s\n", k, cur.manifestUUID, cur.seq, hex.EncodeToString(cur.manifestSHA256[:]))
		}
		for _, v := range vs {
			fmt.Fprintf(&b, "%s v %s %s %d %s\n", k, v.versionID, v.manifestUUID, v.seq, v.reason)
		}
	}
	return b.String()
}

// TestDF56RedoLostJournal: every journal page written after the last journal
// fsync is lost (or torn, or zero-extended, or written back out of order); the
// units restore exactly the acknowledged state, history included, idempotently.
func TestDF56RedoLostJournal(t *testing.T) {
	df56Writer(t, true)
	dir, durable, want, s := df56Populate(t, 1)
	keys := slices.Sorted(func(yield func(string) bool) {
		for k := range want {
			if !yield(k) {
				return
			}
		}
	})
	ref := df56Versions(t, s, keys)
	full := df56JournalSize(t, dir)
	img0 := df56Image(t, dir, -1) // before Close: the journal is unsynced
	mustOK(t, s.Close())
	jbytes, err := os.ReadFile(filepath.Join(img0, "journal", "visibility.log"))
	mustOK(t, err)
	cases := map[string]func(p string){
		"lost": func(p string) { mustOK(t, os.Truncate(p, durable)) },
		"torn": func(p string) { mustOK(t, os.Truncate(p, durable+(full-durable)/2+3)) },
		"zeros": func(p string) {
			mustOK(t, os.WriteFile(p, append(slices.Clone(jbytes[:durable]), make([]byte, full-durable+4096)...), 0o644))
		},
		"holes": func(p string) { // later pages written back, earlier ones not
			b := slices.Clone(jbytes)
			clear(b[durable : durable+(full-durable)/3])
			mustOK(t, os.WriteFile(p, b, 0o644))
		},
		"intact": func(string) {},
	}
	for name, cut := range cases {
		t.Run(name, func(t *testing.T) {
			img := df56Image(t, img0, -1)
			cut(filepath.Join(img, "journal", "visibility.log"))
			for round := range 2 {
				s := df56Check(t, img, want)
				if got := df56Versions(t, s, keys); got != ref {
					t.Fatalf("round %d: history differs\n got %s\nwant %s", round, got, ref)
				}
				if round == 0 && name != "intact" && s.txnRedone == 0 {
					t.Fatal("nothing redone")
				}
				if round == 1 && s.txnRedone != 0 {
					t.Fatalf("second open redid %d units", s.txnRedone)
				}
				if vr, err := s.Verify(true); err != nil || !vr.OK() {
					t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
				}
				mustOK(t, s.Close())
			}
		})
	}
}

// TestDF56TornInflightUnit: the last group's segment write is torn (never
// acknowledged) and the journal lost its unsynced pages: every acknowledged
// object is restored, the torn one is absent, and the store opens.
func TestDF56TornInflightUnit(t *testing.T) {
	df56Writer(t, true)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	durable := df56JournalSize(t, dir)
	r := rand.New(rand.NewPCG(3, 56))
	want := map[string][]byte{}
	for i := range 20 {
		k := fmt.Sprintf("k%02d", i)
		want[k] = df56Body(r, 2000)
		mustOK2(s.PutObject("b", k, want[k], "", nil))
	}
	segs := segGlob(dir)
	if len(segs) != 1 {
		t.Fatalf("segments: %v", segs)
	}
	fi, err := os.Stat(segs[0])
	mustOK(t, err)
	acked := fi.Size()
	// The lazy ack watermark as of the last acknowledgement (the in-flight PUT below is
	// modelled as never acknowledged, so its slot must not be on disk either).
	wm := df56Read(t, filepath.Join(dir, "journal", journalWatermarkName))
	mustOK2(s.PutObject("b", "inflight", df56Body(r, 2000), "", nil))
	fi, err = os.Stat(segs[0])
	mustOK(t, err)
	for _, cut := range []int64{acked + 1, acked + 44, (acked + fi.Size()) / 2, fi.Size() - 1} {
		img := df56Image(t, dir, durable)
		mustOK(t, os.Truncate(filepath.Join(img, segDirName, filepath.Base(segs[0])), cut))
		mustOK(t, os.WriteFile(filepath.Join(img, "journal", journalWatermarkName), wm, 0o644))
		want["inflight"] = nil
		s2 := df56Check(t, img, want)
		if s2.txnRedone != 20 {
			t.Fatalf("cut %d: redid %d units, want 20", cut, s2.txnRedone)
		}
		if vr, err := s2.Verify(true); err != nil || !vr.OK() {
			t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
		}
		mustOK(t, s2.Close())
	}
	s.Close()
}

// TestDF56RefusesInconsistentJournal: a unit that does not continue the journal
// it finds (a replaced or damaged predecessor) refuses the open; nothing is cut.
func TestDF56RefusesInconsistentJournal(t *testing.T) {
	df56Writer(t, true)
	dir, durable, _, s := df56Populate(t, 2)
	img := df56Image(t, dir, durable)
	s.Close()
	p := filepath.Join(img, "journal", "visibility.log")
	b, err := os.ReadFile(p)
	mustOK(t, err)
	b[len(b)-5] ^= 1 // inside the 32 bytes the first missing unit continues
	mustOK(t, os.WriteFile(p, b, 0o644))
	if s, err := OpenStore(img); err == nil {
		s.Close()
		t.Fatal("opened a journal the units do not continue")
	} else if !strings.Contains(err.Error(), "publication unit") {
		t.Fatalf("unexpected refusal: %v", err)
	}
	if got, _ := os.ReadFile(p); !bytes.Equal(got, b) {
		t.Fatal("the refused open changed the journal")
	}
}

// TestDF56ForgedUnitIgnored: object content that carries a unit's encoding
// (wrong key) is never applied by redo.
func TestDF56ForgedUnitIgnored(t *testing.T) {
	df56Writer(t, true)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	durable := df56JournalSize(t, dir)
	mustOK2(s.PutObject("b", "real", []byte("real"), "", nil))
	tail, err := s.journal.tailBefore(df56JournalSize(t, dir))
	mustOK(t, err)
	// a frame that would delete "real", encoded as a unit under a guessed key
	forged := encodeTxnUnit(make([]byte, 32), s.txnTag, txnUnit{off: df56JournalSize(t, dir), first: s.journal.nextSeq, n: 1, tail: tail, frames: []byte("ZSJ1-not-a-frame")})
	mustOK2(s.PutObject("b", "forged", forged, "", nil))
	img := df56Image(t, dir, durable)
	s.Close()
	s2 := df56Check(t, img, map[string][]byte{"real": []byte("real"), "forged": forged})
	if s2.txnRedone != 2 {
		t.Fatalf("redid %d units, want 2", s2.txnRedone)
	}
	s2.Close()
}

// TestDF56FenceAndMixedStore: a store written by the split writer (no feature)
// opens, takes the fence on its first txn owner open, keeps every old object,
// and later opens with the split writer still restore units.
func TestDF56FenceAndMixedStore(t *testing.T) {
	df56Writer(t, false)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{"old": []byte("split writer")}
	mustOK2(s.PutObject("b", "old", want["old"], "", nil))
	mustOK(t, s.Close())
	fmtBytes, _ := os.ReadFile(filepath.Join(dir, "FORMAT.json"))
	if strings.Contains(string(fmtBytes), txnPubFeature) {
		t.Fatal("split writer fenced the store")
	}
	txnPublicationForce = "txn"
	s = df56Check(t, dir, want)
	durable := df56JournalSize(t, dir)
	want["new"] = []byte("txn writer")
	mustOK2(s.PutObject("b", "new", want["new"], "", nil))
	img := df56Image(t, dir, durable)
	s.Close()
	fmtBytes, _ = os.ReadFile(filepath.Join(img, "FORMAT.json"))
	if !strings.Contains(string(fmtBytes), txnPubFeature) {
		t.Fatal("no fence")
	}
	txnPublicationForce = "split"
	s2 := df56Check(t, img, want)
	if s2.txnRedone != 1 || s2.txnKey != nil {
		t.Fatalf("split reopen: redone %d, writer key %v", s2.txnRedone, s2.txnKey != nil)
	}
	want["split-again"] = []byte("x")
	mustOK2(s2.PutObject("b", "split-again", want["split-again"], "", nil))
	mustOK(t, s2.Close())
	df56Check(t, img, want).Close()
}

// TestDF56SealBinding: sealing a segment that holds units first makes the
// journal durable, so a later loss of unsynced journal pages loses nothing.
func TestDF56SealBinding(t *testing.T) {
	df56Writer(t, true)
	dir, _, want, s := df56Populate(t, 4)
	var jSyncs atomic.Int64
	testJournalFault = func(point string, _ int) (int, error) {
		if point == faultJournalSync {
			jSyncs.Add(1)
		}
		return 0, nil
	}
	defer func() { testJournalFault = nil }()
	s.sealSegments()
	if jSyncs.Load() == 0 {
		t.Fatal("sealed without a journal fsync")
	}
	after := df56JournalSize(t, dir)
	img := df56Image(t, dir, after)
	s.Close()
	s2 := df56Check(t, img, want)
	if s2.txnRedone != 0 {
		t.Fatalf("redid %d units after the seal", s2.txnRedone)
	}
	s2.Close()
}

// ---- real SIGKILL (process kill; not power loss) ------------------------------

// TestDF56KillDuringPuts kills a writer process with SIGKILL at each publication
// transition while 16 goroutines put, overwrite and delete. Acknowledgements are
// recorded outside the engine (an O_APPEND file written after each call
// returns). After the kill the image is recovered as is, and again with every
// journal byte after the open's fsync dropped (the worst persistence subset of
// unsynced journal pages); each must hold every acknowledged state exactly,
// verify -deep clean, and reopen identically.
func TestDF56KillDuringPuts(t *testing.T) {
	if dir := os.Getenv("ZEROS3_DF56_CHILD"); dir != "" {
		df56Child(t, dir)
		return
	}
	if testing.Short() {
		t.Skip("subprocess kill lane")
	}
	cuts := []struct {
		point string
		at    int
	}{
		{hookSegBeforeWrite, 40}, {hookSegBeforeSync, 55}, {hookSegAfterSync, 70},
		{hookAfterJournalWriteBeforeSync, 33}, {hookAfterApplyBeforeResponse, 90},
		{hookSegSealSynced, 1}, {hookSegBeforeRename, 1},
	}
	for _, c := range cuts {
		t.Run(fmt.Sprintf("%s@%d", c.point, c.at), func(t *testing.T) {
			dir := t.TempDir()
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			defer cancel()
			child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDF56KillDuringPuts$")
			child.Env = append(os.Environ(), "ZEROS3_DF56_CHILD="+dir, "ZEROS3_DF56_CUT="+c.point, "ZEROS3_DF56_AT="+strconv.Itoa(c.at))
			out, err := child.CombinedOutput()
			var exit *exec.ExitError
			if ctx.Err() != nil || !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("expected a SIGKILL at %s: %v\n%s", c.point, err, out)
			}
			acked, inflight := df56Acks(t, filepath.Join(dir, "acks"))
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
					for k, st := range acked {
						_, got, gerr := s.GetObject("b", k)
						ok := df56Matches(got, gerr, st)
						if alt, has := inflight[k]; !ok && has {
							ok = df56Matches(got, gerr, alt)
						}
						if !ok {
							s.Close()
							t.Fatalf("cut journal %v: %s lost its acknowledged state (%v)", cutJournal, k, gerr)
						}
					}
					if vr, err := s.Verify(true); err != nil || !vr.OK() {
						t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
					}
					keys := slices.Sorted(func(yield func(string) bool) {
						for k := range acked {
							if !yield(k) {
								return
							}
						}
					})
					v := df56Versions(t, s, keys)
					if round == 0 {
						first = v
					} else if v != first {
						t.Fatal("the second recovery changed the namespace or history")
					}
					mustOK(t, s.Close())
				}
			}
		})
	}
}

func df56Read(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	mustOK(t, err)
	return b
}

// df56State is an acknowledged state: a body digest, or "" for absent.
func df56Matches(got []byte, err error, want string) bool {
	if want == "" {
		return err != nil
	}
	if err != nil {
		return false
	}
	sum := sha256.Sum256(got)
	return hex.EncodeToString(sum[:]) == want
}

// df56Acks folds the child's records: "I key state" before a call, "A key state"
// after it returned success. A key's in-flight state is its last intent with no
// acknowledgement.
func df56Acks(t *testing.T, path string) (acked, inflight map[string]string) {
	f, err := os.Open(path)
	mustOK(t, err)
	defer f.Close()
	acked, inflight = map[string]string{}, map[string]string{}
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) < 2 {
			continue // a record torn by the kill
		}
		st := ""
		if len(fs) == 3 {
			st = fs[2]
		}
		switch fs[0] {
		case "I":
			inflight[fs[1]] = st
		case "A":
			acked[fs[1]] = st
			delete(inflight, fs[1])
			n++
		}
	}
	if n < 20 {
		t.Fatalf("only %d acknowledgements before the kill", n)
	}
	return
}

func df56Child(t *testing.T, dir string) {
	txnPublicationForce = "txn"
	segTargetBytes = 1 << 20 // roll and seal during the run
	store := filepath.Join(dir, "store")
	s, err := OpenStore(store)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	// The durable journal end: its size when each journal fsync starts (an
	// under-approximation that never cuts a byte a sealed unit stood for).
	size := func() int64 {
		fi, err := os.Stat(filepath.Join(store, "journal", "visibility.log"))
		if err != nil {
			panic(err)
		}
		return fi.Size()
	}
	record := func(n int64) {
		if err := os.WriteFile(filepath.Join(dir, "durable.tmp"), []byte(strconv.FormatInt(n, 10)), 0o644); err != nil {
			panic(err)
		}
		if err := os.Rename(filepath.Join(dir, "durable.tmp"), filepath.Join(dir, "durable")); err != nil {
			panic(err)
		}
	}
	record(size())
	// A seal's journal fsync: the size before it is durable once it returned.
	var dmu sync.Mutex
	var starts []int64 // sizes at the start of syncs in flight
	var best int64
	testJournalFault = func(point string, _ int) (int, error) {
		if point == faultJournalSync {
			dmu.Lock()
			starts = append(starts, size())
			dmu.Unlock()
		}
		return 0, nil
	}
	acks, err := os.OpenFile(filepath.Join(dir, "acks"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	mustOK(t, err)
	cut := os.Getenv("ZEROS3_DF56_CUT")
	var left atomic.Int64
	at, _ := strconv.Atoi(os.Getenv("ZEROS3_DF56_AT"))
	left.Store(int64(at))
	testHook = func(point string) {
		if point == hookTxnJournalSynced {
			// Some sync returned: credit only the smallest start in flight (never
			// more than what the returned sync covered).
			dmu.Lock()
			if len(starts) > 0 {
				i := slices.Index(starts, slices.Min(starts))
				if starts[i] > best {
					best = starts[i]
					record(best)
				}
				starts = slices.Delete(starts, i, i+1)
			}
			dmu.Unlock()
		}
		if point == cut && left.Add(-1) <= 0 {
			syscall.Kill(os.Getpid(), syscall.SIGKILL)
		}
	}
	var nAcks atomic.Int64
	rec := func(kind, key, st string) {
		if _, err := fmt.Fprintf(acks, "%s %s %s\n", kind, key, st); err != nil {
			panic(err)
		}
		if kind == "A" {
			nAcks.Add(1)
		}
	}
	var wg sync.WaitGroup
	for w := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := rand.New(rand.NewPCG(56, uint64(w)))
			for i := 0; ; i++ {
				k := fmt.Sprintf("w%02d/%d", w, i%11)
				if i%7 == 6 {
					rec("I", k, "")
					if err := s.DeleteObject("b", k); err == nil || errors.Is(err, errNoSuchKey) {
						rec("A", k, "")
					}
					continue
				}
				body := df56Body(r, 1+r.IntN(6000))
				sum := sha256.Sum256(body)
				st := hex.EncodeToString(sum[:])
				rec("I", k, st)
				if _, err := s.PutObject("b", k, body, "", nil); err == nil {
					rec("A", k, st)
				}
			}
		}()
	}
	go func() { // a seal now and then, as maintenance does, once acknowledged state exists
		for nAcks.Load() < 60 {
			time.Sleep(time.Millisecond)
		}
		for {
			time.Sleep(20 * time.Millisecond)
			s.sealSegments()
		}
	}()
	wg.Wait()
}

// TestDF56SegmentFaults: an out-of-space segment write is durably undone and
// transient (the next PUT succeeds without a reopen). DF75: so is a failed
// segment fsync whose cut back is itself synced: the batch is durably absent,
// only its members fail, and later commits proceed. A failed fsync whose cut
// cannot be made durable leaves the unit's durability unknown, so the journal
// is poisoned and the next open resolves it either way, consistently.
func TestDF56SegmentFaults(t *testing.T) {
	df56Writer(t, true)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	mustOK2(s.PutObject("b", "a", []byte("first"), "", nil))
	oldW, oldS := segWriteAt, segSync
	defer func() { segWriteAt, segSync = oldW, oldS }()
	segWriteAt = func(f *os.File, b []byte, off int64) (int, error) {
		n, _ := f.WriteAt(b[:len(b)/2], off)
		return n, syscall.ENOSPC
	}
	if _, err := s.PutObject("b", "full", []byte("no space"), "", nil); !errors.Is(err, syscall.ENOSPC) {
		t.Fatalf("want ENOSPC, got %v", err)
	}
	segWriteAt = oldW
	mustOK2(s.PutObject("b", "after", []byte("space again"), "", nil))
	fails := 1
	segSync = func(f *os.File) error {
		if fails > 0 {
			fails--
			return syscall.EIO
		}
		return f.Sync()
	}
	if _, err := s.PutObject("b", "eio-cut", []byte("durably cut"), "", nil); err == nil {
		t.Fatal("a failed fsync acknowledged")
	} else if strings.Contains(err.Error(), "poisoned") {
		t.Fatalf("a durably cut batch poisoned the journal: %v", err)
	}
	mustOK2(s.PutObject("b", "after-cut", []byte("contained"), "", nil))
	segSync = func(f *os.File) error { return syscall.EIO }
	if _, err := s.PutObject("b", "eio", []byte("unknown"), "", nil); err == nil {
		t.Fatal("a failed fsync acknowledged")
	}
	segSync = oldS
	if _, err := s.PutObject("b", "later", []byte("x"), "", nil); err == nil || !strings.Contains(err.Error(), "poisoned") {
		t.Fatalf("journal not poisoned after an uncertain unit: %v", err)
	}
	mustOK(t, s.Close())
	for range 2 {
		s := df56Check(t, dir, map[string][]byte{"a": []byte("first"), "after": []byte("space again"), "full": nil, "later": nil,
			"eio-cut": nil, "after-cut": []byte("contained")})
		if vr, err := s.Verify(true); err != nil || !vr.OK() {
			t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
		}
		mustOK2(s.PutObject("b", "reopened", []byte("ok"), "", nil))
		mustOK(t, s.Close())
	}
}

// FuzzDF56Unit: decoding never panics, accepts only canonical encodings under
// the right key and store, and a flipped byte of a valid unit is refused.
func FuzzDF56Unit(f *testing.F) {
	key := bytes.Repeat([]byte{3}, 32)
	tag := txnStoreTag("fuzz")
	f.Add(encodeTxnUnit(key, tag, txnUnit{off: 100, first: 9, n: 1, tail: []byte("0123456789abcdef0123456789abcdef"), frames: []byte("frame")}), uint16(5))
	f.Add(encodeTxnUnit(key, tag, txnUnit{off: 0, first: 1, n: 3, frames: bytes.Repeat([]byte{0}, 300)}), uint16(0))
	f.Add([]byte("ZTXN"), uint16(1))
	f.Fuzz(func(t *testing.T, b []byte, flip uint16) {
		u, ok := decodeTxnUnit(key, tag, b)
		if !ok {
			return
		}
		if !bytes.Equal(encodeTxnUnit(key, tag, u), b) {
			t.Fatal("accepted a non-canonical unit")
		}
		c := slices.Clone(b)
		c[int(flip)%len(c)] ^= 1
		if _, ok := decodeTxnUnit(key, tag, c); ok {
			t.Fatal("accepted a damaged unit")
		}
	})
}

// TestDF56SealWaitsForFrames: a seal that starts while a durable unit's frames
// are still unwritten waits for them, so the journal fsync it makes covers the
// unit before the unit stops being an open-segment record.
func TestDF56SealWaitsForFrames(t *testing.T) {
	df56Writer(t, true)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	mustOK2(s.PutObject("b", "warm", []byte("warm"), "", nil))
	reached, proceed := make(chan struct{}), make(chan struct{})
	var once sync.Once
	testHook = func(point string) {
		if point == hookTxnUnitDurable {
			once.Do(func() { close(reached); <-proceed })
		}
	}
	defer func() { testHook = nil }()
	var mu sync.Mutex
	var synced []int64
	testJournalFault = func(point string, _ int) (int, error) {
		if point == faultJournalSync {
			mu.Lock()
			synced = append(synced, df56JournalSize(t, dir))
			mu.Unlock()
		}
		return 0, nil
	}
	defer func() { testJournalFault = nil }()
	putDone := make(chan error, 1)
	go func() { _, err := s.PutObject("b", "x", []byte("acknowledged"), "", nil); putDone <- err }()
	<-reached
	sealDone := make(chan struct{})
	go func() { s.sealSegments(); close(sealDone) }()
	select {
	case <-sealDone:
	case <-time.After(200 * time.Millisecond):
	}
	close(proceed)
	mustOK(t, <-putDone)
	<-sealDone
	mu.Lock()
	if len(synced) == 0 {
		t.Fatal("no journal fsync before the seal")
	}
	cut := synced[0]
	mu.Unlock()
	img := df56Image(t, dir, cut)
	s.Close()
	df56Check(t, img, map[string][]byte{"warm": []byte("warm"), "x": []byte("acknowledged")}).Close()
}

// df56AddUnitSegment writes an extra open segment holding one authenticated unit.
func df56AddUnitSegment(t *testing.T, dir string, s *Store, u txnUnit, seq uint64) {
	t.Helper()
	data := encodeTxnUnit(s.txnKey, s.txnTag, u)
	b := make([]byte, packHeaderSize+packRecordHeaderSize)
	putPackHeader(b)
	putPackRecordHeader(b[packHeaderSize:], packEntry{sha: sha256.Sum256(data), logical: uint32(len(data)), stored: uint32(len(data)), codec: packCodecRaw})
	mustOK(t, os.WriteFile(segPath(dir, seq, false), append(b, data...), 0o644))
}

// TestDF56RedoRefusesGap: units that do not form one contiguous chain from the
// first missing one (an acknowledged unit lost) refuse the open before the
// journal is touched.
func TestDF56RedoRefusesGap(t *testing.T) {
	df56Writer(t, true)
	dir, durable, _, s := df56Populate(t, 6)
	img := df56Image(t, dir, durable)
	// a unit far past the chain: the units between are missing
	end := df56JournalSize(t, dir)
	tail, err := s.journal.tailBefore(end)
	mustOK(t, err)
	df56AddUnitSegment(t, img, s, txnUnit{off: end + 4096, first: s.journal.nextSeq + 5, n: 1, tail: tail, frames: []byte("ZSJ1 later frame")}, 1<<40)
	s.Close()
	before := df56Read(t, filepath.Join(img, "journal", "visibility.log"))
	if s2, err := OpenStore(img); err == nil {
		s2.Close()
		t.Fatal("opened with a gap in the units")
	} else if !strings.Contains(err.Error(), "missing") {
		t.Fatalf("unexpected refusal: %v", err)
	}
	if !bytes.Equal(df56Read(t, filepath.Join(img, "journal", "visibility.log")), before) {
		t.Fatal("the refused open changed the journal")
	}
}

// TestDF56SplitReopenSealSyncs: a txnpub store reopened with the split writer
// still makes the journal durable before it seals a segment that holds units.
func TestDF56SplitReopenSealSyncs(t *testing.T) {
	df56Writer(t, true)
	dir, _, want, s := df56Populate(t, 7)
	img := df56Image(t, dir, -1) // a kill: unsynced journal pages survive
	s.Close()
	txnPublicationForce = "split"
	s2 := df56Check(t, img, want)
	defer s2.Close()
	var syncs atomic.Int64
	testJournalFault = func(point string, _ int) (int, error) {
		if point == faultJournalSync {
			syncs.Add(1)
		}
		return 0, nil
	}
	defer func() { testJournalFault = nil }()
	s2.sealSegments()
	if syncs.Load() == 0 {
		t.Fatal("sealed units without a journal fsync")
	}
}

// TestDF56FrameWriteFailure: when the frames of a durable unit cannot be
// written to visibility.log, the PUT is acknowledged (it is durable), the
// journal is poisoned, the unit's segment is never sealed in this process, and
// the next open restores the frames from the unit.
func TestDF56FrameWriteFailure(t *testing.T) {
	df56Writer(t, true)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	mustOK2(s.PutObject("b", "a", []byte("before"), "", nil))
	testJournalFault = func(point string, _ int) (int, error) {
		if point == faultJournalWrite {
			return 0, syscall.EIO
		}
		return 0, nil
	}
	_, err = s.PutObject("b", "x", []byte("durable through its unit"), "", nil)
	testJournalFault = nil
	if err == nil { // DF75: no acknowledgement without the frames in visibility.log
		t.Fatal("a commit whose frames were not written was acknowledged")
	}
	if _, err := s.PutObject("b", "y", []byte("no"), "", nil); err == nil {
		t.Fatal("journal not poisoned")
	}
	s.sealSegments()
	img := df56Image(t, dir, -1)
	s.Close()
	for range 2 {
		s2 := df56Check(t, img, map[string][]byte{"a": []byte("before"), "x": []byte("durable through its unit"), "y": nil})
		if vr, err := s2.Verify(true); err != nil || !vr.OK() {
			t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
		}
		mustOK(t, s2.Close())
	}
}

// TestDF56PanicReleasesSegment: a panic (a simulated crash) after a unit was
// placed and before its frames were written leaves the segment sealable by
// recovery only, never pinned: a seal and Close return and the next open is exact.
func TestDF56PanicReleasesSegment(t *testing.T) {
	df56Writer(t, true)
	for _, point := range []string{hookSegBeforeSync, hookSegAfterSync, hookTxnUnitDurable} {
		t.Run(point, func(t *testing.T) {
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			mustOK(t, s.CreateBucket("b"))
			mustOK2(s.PutObject("b", "a", []byte("acknowledged"), "", nil))
			testHook = func(p string) {
				if p == point {
					panic("simulated crash at " + p)
				}
			}
			func() {
				defer func() { recover() }()
				s.PutObject("b", "x", []byte("in flight"), "", nil)
			}()
			testHook = nil
			closed := make(chan struct{})
			go func() { s.sealSegments(); s.Close(); close(closed) }()
			select {
			case <-closed:
			case <-time.After(20 * time.Second):
				t.Fatal("seal or Close hangs on a pinned segment")
			}
			s2 := df56Check(t, dir, map[string][]byte{"a": []byte("acknowledged")})
			if vr, err := s2.Verify(true); err != nil || !vr.OK() {
				t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
			}
			mustOK(t, s2.Close())
		})
	}
}

// TestDF56SharedViewDegraded: a read-only view cannot restore units. A unit
// whose frames were never written (the frame write failed) belongs to a commit
// that was not acknowledged (DF75), so in the boot that wrote the watermark the
// view is the consistent journal prefix without it; after a host restart (the
// journal may then have lost acknowledged frames) the view is refused as
// degraded. An owner open restores the unit's frames either way.
func TestDF56SharedViewDegraded(t *testing.T) {
	df56Writer(t, true)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{"a": []byte("before"), "x": []byte("durable through its unit")}
	mustOK2(s.PutObject("b", "a", want["a"], "", nil))
	testJournalFault = func(point string, _ int) (int, error) {
		if point == faultJournalWrite {
			return 0, syscall.EIO
		}
		return 0, nil
	}
	_, err = s.PutObject("b", "x", want["x"], "", nil)
	testJournalFault = nil
	if err == nil {
		t.Fatal("acknowledged without its frames")
	}
	img := df56Image(t, dir, -1)
	s.Close()
	sh, err := OpenStoreShared(img) // same boot: the prefix is consistent
	mustOK(t, err)
	if _, _, err := sh.GetObject("b", "x"); !errors.Is(err, errNoSuchKey) {
		t.Fatalf("x before the owner open: %v", err)
	}
	mustOK(t, sh.Close())
	other := [16]byte{0xb0, 0x07}
	testBootID = &other // a host restart
	if sh, err := OpenStoreShared(img); err == nil || !errors.Is(err, errStoreDegraded) {
		if sh != nil {
			sh.Close()
		}
		testBootID = nil
		t.Fatalf("after a host restart a pending unit must degrade the view: %v", err)
	}
	testBootID = nil
	df56Check(t, img, want).Close() // owner open restores
	sh, err = OpenStoreShared(img)
	mustOK(t, err)
	defer sh.Close()
	if err := sh.Degraded(); err != nil {
		t.Fatalf("degraded after the owner restored the units: %v", err)
	}
	for k, body := range want {
		if _, got, err := sh.GetObject("b", k); err != nil || !bytes.Equal(got, body) {
			t.Fatalf("%s: shared view inexact (%v)", k, err)
		}
	}
}
