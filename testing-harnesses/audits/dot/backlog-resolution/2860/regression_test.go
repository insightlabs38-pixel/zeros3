package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func readJournalCursorStock2860(root string, previous *journalCursor) (journalCursor, error) {
	var out journalCursor
	if _, err := os.Stat(filepath.Join(root, "FORMAT.json")); err != nil {
		return out, err
	}
	s, err := OpenStoreShared(root)
	if err != nil {
		return out, err
	}
	defer s.Close()
	if s.journal.group == nil {
		return readJournalCursorJ1(s, previous)
	}
	id, epoch, err := journalGroupHeader(s.journal.f)
	if err != nil {
		return out, err
	}
	end := *s.journal.group // this is a read-only store view
	out = journalCursor{StoreID: id, Epoch: hex.EncodeToString(epoch.digest[:]), Offset: end.end,
		Group: end.number, Sequence: end.sequence, Digest: hex.EncodeToString(end.digest[:])}
	if previous == nil || *previous == out {
		return out, nil
	}
	if previous.StoreID != id || previous.Epoch != out.Epoch || previous.Offset < epoch.end ||
		previous.Offset > end.end || previous.Group > end.number || previous.Sequence > end.sequence {
		return out, errors.New("previous journal cursor belongs to another lineage or is ahead of this journal")
	}
	scan, verified, _, err := scanJournalGroups(s.journal.f, 0, previous.Offset, 0, false, nil)
	if err != nil {
		return out, err
	}
	if scan.Damage != nil || verified.end != previous.Offset || verified.number != previous.Group ||
		verified.sequence != previous.Sequence || hex.EncodeToString(verified.digest[:]) != previous.Digest {
		return out, errors.New("previous journal cursor does not identify a verified group boundary")
	}
	return out, nil
}

func TestBacklogNativeGroupedCursorBoundary2860(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "off")
	t.Setenv("ZEROS3_PUBLICATION", "split")
	home := t.TempDir()
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	var old []journalCursor
	for batch := 0; batch < 4; batch++ {
		s, e := OpenStore(home)
		must(e)
		if batch == 0 {
			must(s.CreateBucket("fixture"))
		}
		for i := 0; i < 512; i++ {
			j := batch*512 + i
			off := j * 319 % (len(raw) - 1024)
			_, e = s.PutObject("fixture", fmt.Sprintf("%05d", j), raw[off:off+1024], "", nil)
			must(e)
		}
		must(s.Close())
		c, e := readJournalCursor(home, nil)
		must(e)
		old = append(old, c)
	}
	compare := func(p *journalCursor) {
		t.Helper()
		want, we := readJournalCursorStock2860(home, p)
		got, ae := readJournalCursor(home, p)
		if want != got || (we == nil) != (ae == nil) || we != nil && we.Error() != ae.Error() {
			t.Fatal("exact prior/current result mismatch", p, want, we, got, ae)
		}
	}
	for i := range old {
		p := old[i]
		probe := &journalBoundaryProbe{offset: p.Offset}
		s, e := openStoreSharedBoundary(home, probe)
		must(e)
		if !probe.found || probe.pos.end != p.Offset || probe.pos.number != p.Group || probe.pos.sequence != p.Sequence || hex.EncodeToString(probe.pos.digest[:]) != p.Digest {
			t.Fatal("request-local full shared open did not bind exact boundary", i)
		}
		must(s.Close())
		compare(&p)
		// Different group/sequence/digest and ordinary interior offset must retain
		// the exact previous-cursor refusal behavior.
		for _, change := range []func(*journalCursor){func(c *journalCursor) { c.Offset++ }, func(c *journalCursor) { c.Group++ }, func(c *journalCursor) { c.Sequence++ }, func(c *journalCursor) { c.Digest = fmt.Sprintf("%064x", 1) }} {
			q := p
			change(&q)
			compare(&q)
		}
	}
	compare(nil)
	for rep := 0; rep < 3; rep++ {
		for arm := 0; arm < 2; arm++ {
			p := old[2]
			at := time.Now()
			var c journalCursor
			if (rep+arm)%2 == 0 {
				c, e = readJournalCursorStock2860(home, &p)
			} else {
				c, e = readJournalCursor(home, &p)
			}
			must(e)
			if c != old[3] {
				t.Fatal("actual older cursor")
			}
			t.Logf("actual native grouped cursor rep=%d observed=%v elapsed=%s", rep, (rep+arm)%2 == 1, time.Since(at))
		}
	}
	// Publish a real native namespace checkpoint, then prove request-local
	// observation is not eligible when the shared scanner does not start at 0.
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "on")
	s, e := OpenStore(home)
	must(e)
	must(s.nsConsolidate(true))
	s.mu.Lock()
	g := s.ns.gen
	published := g != nil && g.meta.Published && g.meta.Offset > old[0].Offset
	s.mu.Unlock()
	must(s.Close())
	if !published {
		t.Fatal("real checkpoint not established")
	}
	probe := &journalBoundaryProbe{offset: old[0].Offset}
	s, e = openStoreSharedBoundary(home, probe)
	must(e)
	if probe.found {
		t.Fatal("checkpoint start incorrectly observed old boundary")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	must(s.Close())
	compare(&old[0])
	compare(&old[2])
	compare(&old[3])
	// Independent J1 compatibility: exact ordinary proof remains unchanged.
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j1")
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "off")
	home2 := t.TempDir()
	s, e = OpenStore(home2)
	must(e)
	must(s.CreateBucket("fixture"))
	_, e = s.PutObject("fixture", "one", raw[:1024], "", nil)
	must(e)
	must(s.Close())
	p, e := readJournalCursor(home2, nil)
	must(e)
	s, e = OpenStore(home2)
	must(e)
	_, e = s.PutObject("fixture", "two", raw[1024:2048], "", nil)
	must(e)
	must(s.Close())
	want, we := readJournalCursorStock2860(home2, &p)
	got, ae := readJournalCursor(home2, &p)
	must(we)
	must(ae)
	if want != got || got.Format != "j1" {
		t.Fatal("exact J1 compatibility")
	}
}
