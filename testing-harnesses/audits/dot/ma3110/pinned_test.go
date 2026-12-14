package main

import (
	"bytes"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestMA3110PinnedHistoryGeneration(t *testing.T) {
	t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB", "0")
	s, _ := df48Store(t)
	defer s.Close()
	d := []byte("persisted version lives in a pinned generation")
	_, e := s.PutObject("b", "key", d, "text/plain", nil)
	mustOK(t, e)
	_, e = s.PutObject("b", "key", []byte("other current root"), "text/plain", nil)
	mustOK(t, e)
	mustOK(t, s.nsConsolidate(true))
	entries, _, e := s.ListVersions("b", "key")
	mustOK(t, e)
	if len(entries) != 1 {
		t.Fatal("fixture expects one archived root")
	}
	expected := entries[0]
	pinned := make(chan *nsTable, 1)
	resume := make(chan struct{})
	var once sync.Once
	defer once.Do(func() { close(resume) })
	ma3110BeforeBaseRead = func(table *nsTable) { pinned <- table; <-resume }
	ma3110Pinned.Store(true)
	defer ma3110Pinned.Store(false)
	type result struct {
		e   *historyVersionEntry
		err error
	}
	done := make(chan result, 1)
	go func() {
		e, err := s.findHistoryVersion("b", "key", expected.versionID)
		done <- result{e, err}
	}()
	var t0 *nsTable
	select {
	case t0 = <-pinned:
	case <-time.After(10 * time.Second):
		t.Fatal("did not pin old generation")
	}
	writer := make(chan error, 1)
	go func() {
		_, e := s.PutObject("b", "unrelated", []byte("commits during old read"), "text/plain", nil)
		if e == nil {
			e = s.nsConsolidate(true)
		}
		writer <- e
	}()
	select {
	case e := <-writer:
		mustOK(t, e)
	case <-time.After(10 * time.Second):
		t.Fatal("namespace writer was blocked by old read")
	}
	s.mu.Lock()
	active := s.ns.hist
	s.mu.Unlock()
	if t0 == nil || active == nil || t0 == active || t0.g.id == active.g.id || t0.g.refs.Load() < 1 {
		t.Fatal("did not retain an independently replaced generation")
	}
	beforeReads := t0.g.reads.Load()
	once.Do(func() { close(resume) })
	select {
	case got := <-done:
		mustOK(t, got.err)
		if got.e == nil || got.e.seq != expected.seq || got.e.versionID != expected.versionID || got.e.manifestSHA256 != expected.manifestSHA256 {
			t.Fatal("lookup changed on generation replacement")
		}
		m, e := s.readVerifiedManifest(got.e.manifestUUID, got.e.manifestSHA256)
		mustOK(t, e)
		body, e := s.readManifestRange(m, byteRange{start: 0, end: got.e.size - 1})
		mustOK(t, e)
		if !bytes.Equal(body, d) {
			t.Fatal("pinned archive returned wrong body")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("old lookup did not finish")
	}
	if t0.g.reads.Load() != beforeReads+1 {
		t.Fatal("pinned lookup did not read a checked page from the old file")
	}
	ma3110BeforeBaseRead = nil
	if !errors.Is(s.ma3110OldError(t0, errNSCorrupt), errNSCorrupt) {
		t.Fatal("lost the defensive error")
	}
	_, live, e := s.GetObject("b", "unrelated")
	mustOK(t, e)
	if !bytes.Equal(live, []byte("commits during old read")) {
		t.Fatal("the live generation was affected")
	}
	t.Log("MA3110 exact retained archive and successor after concurrent generation swap")
}
