package main

import (
	"bytes"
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
// (the commit is in flight, unacknowledged) waits for the frames, then serves
// the journal prefix at the later commit boundary: not degraded, and exact.
func TestDF75SharedOpenConfirmsInflightUnit(t *testing.T) {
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
	sh, err := OpenStoreShared(dir)
	relOnce.Do(func() { close(release) })
	mustOK(t, err)
	defer sh.Close()
	mustOK(t, <-put)
	if waits.Load() < 2 {
		t.Fatalf("the shared open did not wait for the in-flight unit (%d checks)", waits.Load())
	}
	if err := sh.Degraded(); err != nil {
		t.Fatalf("degraded: %v", err)
	}
	for k, want := range map[string]string{"a": "before", "x": "in flight"} {
		if _, got, err := sh.GetObject("b", k); err != nil || string(got) != want {
			t.Fatalf("%s: %q %v", k, got, err)
		}
	}
}

// TestDF75SharedOpenUnconfirmedUnitDegraded: a unit whose frames never land
// (the owner failed to write them and is poisoned, still running) keeps the
// view degraded after the bounded wait; the prefix view lacks the object.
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
	mustOK(t, err)
	t0 := time.Now()
	if sh, err := OpenStoreShared(dir); !errors.Is(err, errStoreDegraded) {
		if sh != nil {
			sh.Close()
		}
		t.Fatalf("want degraded, got %v", err)
	}
	if d := time.Since(t0); d > 5*time.Second {
		t.Fatalf("the bounded wait took %v", d)
	}
	sh, err := OpenStoreSharedPrefix(dir)
	mustOK(t, err)
	defer sh.Close()
	if _, _, err := sh.GetObject("b", "x"); !errors.Is(err, errNoSuchKey) {
		t.Fatalf("prefix view: %v", err)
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
		units, err := readTxnUnits(f.path, entries, key, tag)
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
