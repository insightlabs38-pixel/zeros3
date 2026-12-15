package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// DF75: transactional publication (section 4e) — shared readers beside a live
// owner, failure containment, retirement and writer selection.

// TestDF75SharedOpenConfirmsInflightUnit: a shared open that reads the journal
// while a unit is durable in its segment but its frames are not yet written
// (the commit is in flight, unacknowledged). In the boot that wrote the
// watermark the journal prefix is consistent: the view is served at once,
// without the in-flight commit. Without that proof (here a modeled host
// restart) the opener waits for the frames and serves the journal to the
// later commit boundary: not degraded, and exact.
func TestDF75SharedOpenConfirmsInflightUnit(t *testing.T) {
	for _, restart := range []bool{false, true} {
		t.Run(map[bool]string{false: "same-boot", true: "unproven"}[restart], func(t *testing.T) {
			useProductionLayout(t)
			df56Writer(t, true)
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			mustOK2(s.PutObject("b", "a", []byte("before"), "", nil))

			held, release := make(chan struct{}), make(chan struct{})
			var once, relOnce sync.Once
			var waits atomic.Int32
			testHook = func(p string) {
				switch p {
				case hookTxnUnitDurable:
					once.Do(func() { close(held); <-release })
				case hookTxnSharedPending:
					if waits.Add(1) == 2 { // the reader saw the unit and the journal without its frames
						relOnce.Do(func() { close(release) })
					}
				}
			}
			defer func() { testHook = nil }()
			put := make(chan error, 1)
			go func() {
				_, err := s.PutObject("b", "x", []byte("in flight"), "", nil)
				put <- err
			}()
			<-held
			if restart {
				other := [16]byte{0xb0, 0x07}
				testBootID = &other
				defer func() { testBootID = nil }()
			}
			sh, err := OpenStoreShared(dir)
			relOnce.Do(func() { close(release) })
			mustOK(t, err)
			defer sh.Close()
			mustOK(t, <-put)
			if err := sh.Degraded(); err != nil {
				t.Fatalf("degraded: %v", err)
			}
			want := map[string]string{"a": "before", "x": "in flight"}
			if !restart {
				if waits.Load() != 0 {
					t.Fatalf("a proven prefix waited (%d checks)", waits.Load())
				}
				delete(want, "x")
				if _, _, err := sh.GetObject("b", "x"); !errors.Is(err, errNoSuchKey) {
					t.Fatalf("an in-flight commit is visible: %v", err)
				}
			} else if waits.Load() < 2 {
				t.Fatalf("the shared open did not wait for the in-flight unit (%d checks)", waits.Load())
			}
			for k, w := range want {
				if _, got, err := sh.GetObject("b", k); err != nil || string(got) != w {
					t.Fatalf("%s: %q %v", k, got, err)
				}
			}
		})
	}
}

// TestDF75SharedOpenUnconfirmedUnitDegraded: a unit whose frames never land
// (the owner failed to write them and is poisoned, still running) belongs to a
// commit that was reported failed, not acknowledged: in this boot the shared
// view is the consistent prefix without it, at once (no wait). After a host
// restart the journal may have lost acknowledged frames, so the same pending
// unit makes the view degraded after the bounded wait.
func TestDF75SharedOpenUnconfirmedUnitDegraded(t *testing.T) {
	useProductionLayout(t)
	df56Writer(t, true)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	testJournalFault = func(point string, _ int) (int, error) {
		if point == faultJournalWrite {
			return 0, syscall.EIO
		}
		return 0, nil
	}
	_, err = s.PutObject("b", "x", []byte("durable through its unit"), "", nil)
	testJournalFault = nil
	if err == nil {
		t.Fatal("acknowledged without its frames")
	}
	var waits atomic.Int32
	testHook = func(p string) {
		if p == hookTxnSharedPending {
			waits.Add(1)
		}
	}
	defer func() { testHook = nil }()
	sh, err := OpenStoreShared(dir)
	mustOK(t, err)
	if _, _, err := sh.GetObject("b", "x"); !errors.Is(err, errNoSuchKey) {
		t.Fatalf("prefix view: %v", err)
	}
	mustOK(t, sh.Close())
	if waits.Load() != 0 {
		t.Fatalf("a proven prefix waited %d times", waits.Load())
	}
	other := [16]byte{0xb0, 0x07}
	testBootID = &other
	defer func() { testBootID = nil }()
	t0 := time.Now()
	if sh, err := OpenStoreShared(dir); !errors.Is(err, errStoreDegraded) {
		if sh != nil {
			sh.Close()
		}
		t.Fatalf("want degraded after a host restart, got %v", err)
	}
	if d := time.Since(t0); d > 5*time.Second {
		t.Fatalf("the bounded wait took %v", d)
	}
}

// TestDF75WriterSelection: the publication writer belongs to the store. New
// J1 stores are created for units (FORMAT.json "publication": "txn") and are
// fenced at their first owner open; existing split stores stay split unless
// ZEROS3_PUBLICATION=txn moves them; =split writes split on any store; a store
// that cannot use units (J2, segments off) says so at open (F27 P2) and
// publishes split.
func TestDF75WriterSelection(t *testing.T) {
	t.Setenv("ZEROS3_PUBLICATION", "") // each case sets the mode itself
	read := func(t *testing.T, dir string) storeFormat {
		t.Helper()
		f, err := loadOrInitFormat(dir, filepath.Join(dir, "FORMAT.json"))
		mustOK(t, err)
		return f
	}
	open := func(t *testing.T, dir, mode string) (*Store, string) {
		t.Helper()
		old := txnPublicationForce
		txnPublicationForce = mode
		defer func() { txnPublicationForce = old }()
		var buf bytes.Buffer
		ow, of := log.Writer(), log.Flags()
		log.SetOutput(&buf)
		log.SetFlags(0)
		defer func() { log.SetOutput(ow); log.SetFlags(of) }()
		s, err := OpenStore(dir)
		mustOK(t, err)
		return s, buf.String()
	}
	put := func(t *testing.T, s *Store, k string) {
		t.Helper()
		if _, ok := s.buckets["b"]; !ok {
			mustOK(t, s.CreateBucket("b"))
		}
		mustOK2(s.PutObject("b", k, []byte("body of "+k), "", nil))
	}
	t.Run("new-store-units", func(t *testing.T) {
		useProductionLayout(t)
		setSmallObjectPolicyForTest(t, true)
		dir := t.TempDir()
		s, _ := open(t, dir, "")
		put(t, s, "a")
		if !s.txnOn() {
			t.Fatal("a new store does not publish with units")
		}
		mustOK(t, s.Close())
		f := read(t, dir)
		if f.Publication != txnPublicationUnits || !slices.Contains(f.Features, txnPubFeature) {
			t.Fatalf("format %+v", f)
		}
		s, _ = open(t, dir, "split") // an explicit override still writes split; redo stays on
		put(t, s, "b")
		if s.txnOn() {
			t.Fatal("ZEROS3_PUBLICATION=split ignored")
		}
		mustOK(t, s.Close())
		s, _ = open(t, dir, "")
		defer s.Close()
		if !s.txnOn() {
			t.Fatal("the store's own writer was not resumed")
		}
	})
	t.Run("split-store-stays-split", func(t *testing.T) {
		useProductionLayout(t)
		setSmallObjectPolicyForTest(t, true)
		dir := t.TempDir()
		s, _ := open(t, dir, "split")
		put(t, s, "a")
		mustOK(t, s.Close())
		if f := read(t, dir); f.Publication != "" || slices.Contains(f.Features, txnPubFeature) {
			t.Fatalf("a split store was marked: %+v", f)
		}
		s, _ = open(t, dir, "")
		put(t, s, "b")
		if s.txnOn() {
			t.Fatal("an existing split store was moved to units without a request")
		}
		mustOK(t, s.Close())
		if f := read(t, dir); slices.Contains(f.Features, txnPubFeature) {
			t.Fatal("fenced without a request")
		}
		s, _ = open(t, dir, "txn")
		put(t, s, "c")
		if !s.txnOn() {
			t.Fatal("ZEROS3_PUBLICATION=txn ignored")
		}
		mustOK(t, s.Close())
		if f := read(t, dir); !slices.Contains(f.Features, txnPubFeature) {
			t.Fatal("units written without the fence")
		}
		s, _ = open(t, dir, "")
		defer s.Close()
		if !s.txnOn() {
			t.Fatal("a fenced store did not keep its writer")
		}
	})
	for _, c := range []struct{ name, want string }{{"j2", "grouped (J2)"}, {"loose", "segments are off"}} {
		t.Run("inapplicable-"+c.name, func(t *testing.T) {
			if c.name == "j2" {
				useProductionLayout(t)
				setSmallObjectPolicyForTest(t, true)
				t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
			} else {
				useLooseLayout(t, "DF75: units need segments")
			}
			for _, mode := range []string{"txn", ""} {
				dir := t.TempDir()
				s, msg := open(t, dir, mode)
				put(t, s, "k")
				if s.txnOn() {
					t.Fatalf("%s: units on a store that cannot use them", mode)
				}
				mustOK(t, s.Close())
				if mode == "txn" && !strings.Contains(msg, c.want) {
					t.Fatalf("the ignored request was not reported (want %q): %q", c.want, msg)
				}
				if f := read(t, dir); slices.Contains(f.Features, txnPubFeature) {
					t.Fatalf("%s: fenced a store that cannot use units", mode)
				}
			}
		})
	}
}

// df75UnitRecords counts the publication units among the records of dir's
// packs (dead records an owner wrote with units; DF75 test accounting).
func df75UnitRecords(t *testing.T, dir string) int {
	t.Helper()
	format, err := loadOrInitFormat(dir, filepath.Join(dir, "FORMAT.json"))
	mustOK(t, err)
	key, err := loadTxnKey(dir)
	if err != nil {
		return 0 // never wrote a unit
	}
	tag := txnStoreTag(format.StoreID)
	files, err := listPackInventory(dir, format.StoreFormatVersion)
	mustOK(t, err)
	n := 0
	for _, f := range files {
		_, entries, err := loadPackFile(f.path)
		mustOK(t, err)
		every := make([]int32, len(entries)) // every record: decoding rejects all but units
		for i := range every {
			every[i] = int32(i)
		}
		units, err := readTxnUnits(f.path, entries, every, key, tag)
		mustOK(t, err)
		n += len(units)
	}
	return n
}

// TestDF75SealSyncFailureBlocksRetirement: the journal fsync before a seal
// fails once. A later fsync may succeed without the failed pages ever having
// reached the device, so no later seal of this process retires units, later
// commits fail (poisoned), and the next open is exact (units redo the frames).
func TestDF75SealSyncFailureBlocksRetirement(t *testing.T) {
	useProductionLayout(t)
	df56Writer(t, true)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	for i := range 6 {
		k := "k" + string(rune('0'+i))
		want[k] = []byte("acknowledged " + k)
		mustOK2(s.PutObject("b", k, want[k], "", nil))
	}
	failed := 0
	testJournalFault = func(point string, _ int) (int, error) {
		if point == faultJournalSync && failed == 0 {
			failed++
			return 0, syscall.EIO
		}
		return 0, nil
	}
	defer func() { testJournalFault = nil }()
	s.sealSegments()
	if failed != 1 {
		t.Fatalf("the seal did not sync the journal (%d)", failed)
	}
	open := func() int {
		ents, _ := os.ReadDir(filepath.Join(dir, segDirName))
		n := 0
		for _, e := range ents {
			if _, _, ok := parseSegName(e.Name()); ok {
				n++
			}
		}
		return n
	}
	if open() == 0 {
		t.Fatal("a segment holding units was sealed after the journal fsync failed")
	}
	s.sealSegments() // the fsync would succeed now: still no retirement
	if open() == 0 {
		t.Fatal("a later seal retired units after a failed journal fsync")
	}
	if _, err := s.PutObject("b", "later", []byte("x"), "", nil); err == nil || !strings.Contains(err.Error(), "poisoned") {
		t.Fatalf("commit after a failed journal fsync: %v", err)
	}
	s.Close()
	testJournalFault = nil
	want["later"] = nil
	s2 := df56Check(t, dir, want)
	if vr, err := s2.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
	}
	mustOK(t, s2.Close())
}

// TestDF75SharedViewPartialGroup: a shared opener whose journal ends inside a
// unit's group (one of its two frames landed) never serves that partial group
// as a complete view: refused (degraded) while the rest is missing, and served
// whole, at the unit's end, once the rest lands.
func TestDF75SharedViewPartialGroup(t *testing.T) {
	useProductionLayout(t)
	df56Writer(t, true)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	for _, k := range []string{"a", "x", "y"} {
		mustOK2(s.PutObject("b", k, []byte("body "+k), "", nil))
	}
	before := df56JournalSize(t, dir)
	testJournalFault = func(point string, _ int) (int, error) {
		if point == faultJournalWrite {
			return 0, syscall.EIO
		}
		return 0, nil
	}
	reqs := []*rootCommitReq{{bucket: "b", key: "x", deleteRoot: true}, {bucket: "b", key: "y", deleteRoot: true}}
	s.submitRootCommits(reqs) // one group, one unit, two frames; the frame write fails
	testJournalFault = nil
	for _, r := range reqs {
		if r.err == nil {
			t.Fatal("acknowledged without its frames")
		}
	}
	img := df56Image(t, dir, -1)
	s.Close()
	if got := df56JournalSize(t, img); got != before {
		t.Fatalf("frames reached the journal: %d -> %d", before, got)
	}
	format, err := loadOrInitFormat(img, filepath.Join(img, "FORMAT.json"))
	mustOK(t, err)
	units, err := txnUnitsOf(img, format, false, nil)
	mustOK(t, err)
	u := units[len(units)-1]
	if u.off != before || u.n != 2 {
		t.Fatalf("unit at %d with %d frames, want %d with 2", u.off, u.n, before)
	}
	first := journalHeaderSize + int(binary.BigEndian.Uint32(u.frames[16:20])) + 4
	f, err := os.OpenFile(filepath.Join(img, "journal", "visibility.log"), os.O_WRONLY|os.O_APPEND, 0)
	mustOK(t, err)
	_, err = f.Write(u.frames[:first])
	mustOK(t, err)
	if sh, err := OpenStoreShared(img); !errors.Is(err, errStoreDegraded) {
		if sh != nil {
			sh.Close()
		}
		t.Fatalf("a view ending inside a group was served: %v", err)
	}
	_, err = f.Write(u.frames[first:])
	mustOK(t, err)
	mustOK(t, f.Close())
	sh, err := OpenStoreShared(img)
	mustOK(t, err)
	defer sh.Close()
	for k, gone := range map[string]bool{"a": false, "x": true, "y": true} {
		if _, _, err := sh.GetObject("b", k); errors.Is(err, errNoSuchKey) != gone {
			t.Fatalf("%s: %v", k, err)
		}
	}
}

// TestDF75RootGroupCut: a unit group takes whole submissions up to
// txnGroupMaxBytes of records (always at least the first submission), never
// splits a submission, and takes everything when units are off.
func TestDF75RootGroupCut(t *testing.T) {
	useProductionLayout(t)
	df56Writer(t, true)
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	mustOK2(s.PutObject("b", "k", []byte("enable units"), "", nil))
	if !s.txnOn() {
		t.Fatal("units off")
	}
	req := func(lead bool, n int) *rootCommitReq {
		r := &rootCommitReq{seg: []segRecord{{data: make([]byte, n)}}}
		if lead {
			r.lead = make(chan struct{}, 1)
		}
		return r
	}
	old := txnGroupMaxBytes
	defer func() { txnGroupMaxBytes = old }()
	txnGroupMaxBytes = 100
	for _, c := range []struct {
		q    []*rootCommitReq
		want int
	}{
		{[]*rootCommitReq{req(true, 300)}, 1},                                       // one large submission: whole
		{[]*rootCommitReq{req(true, 60), req(true, 30), req(true, 20)}, 2},          // 90 fits, 110 does not
		{[]*rootCommitReq{req(true, 60), req(false, 60), req(true, 1)}, 2},          // a submission is never split
		{[]*rootCommitReq{req(true, 10), req(true, 60), req(false, 60)}, 1},         // the next submission is 120 bytes
		{[]*rootCommitReq{{serial: func() error { return nil }}, req(true, 99)}, 2}, // serial requests carry no records
	} {
		if got := s.rootGroupCut(c.q); got != c.want {
			t.Fatalf("cut %d, want %d", got, c.want)
		}
	}
	txnGroupMaxBytes = 0
	if got := s.rootGroupCut([]*rootCommitReq{req(true, 600), req(true, 600)}); got != 2 {
		t.Fatalf("unbounded cut %d", got)
	}
}

// splitJournalWriter pins the split (two-barrier) writer, in this process and
// in helper processes it starts, for tests whose subject is the split writer:
// the journal's own barrier (journal fsync counts, journal write/sync failures
// and rollback, the FB-01/FB-01R torn-tail proofs) or a layout without unit
// records (each call names why). With publication units the journal is
// fsynced only at seals and those damages are repaired from units by redo
// (TestDF56*, TestDF75*).
func splitJournalWriter(t *testing.T) {
	t.Helper()
	t.Setenv("ZEROS3_PUBLICATION", "split")
	df56Writer(t, false)
}
