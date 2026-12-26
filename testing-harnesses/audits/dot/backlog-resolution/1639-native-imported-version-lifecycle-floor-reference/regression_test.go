package main

import (
	"bytes"
	"context"
	"testing"
	"time"
)

// Characterization of documented internal histories crossing version enable.
// No production policy changes; only disposable native store.
func TestBacklogLifecycleImportedVersionFloor1639(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("source"))
	ok(s.KeepVersions("source"))
	a, e := s.PutObject("source", "key", []byte("visible-old"), "", nil)
	ok(e)
	_, e = s.PutObject("source", "key", []byte("source-current"), "", nil)
	ok(e)
	x, e := s.scopeNow("source", "")
	ok(e)
	o, e := s.HistoryImport(context.Background(), x.in("dest"), false)
	ok(e)
	if o.Scope == nil || !o.Scope.Exact {
		t.Fatal("actual scope identity", o)
	}
	if s.keepsVersions("dest") {
		t.Fatal("import should not carry the bucket setting")
	}
	_, e = s.PutObject("dest", "key", []byte("new-current"), "", nil)
	ok(e)
	ok(s.KeepVersions("dest"))
	rows, cur, e := s.ListVersions("dest", "key")
	ok(e)
	if cur == nil {
		t.Fatal("current absent")
	}
	var visible, hidden int
	for _, r := range rows {
		if versionShown(r) {
			visible++
		} else {
			hidden++
		}
	}
	if visible != 1 || hidden != 1 || rows[0].versionID != a.manifestUUID || !versionShown(rows[0]) || versionShown(rows[1]) {
		t.Fatalf("native mixed historical visibility visible=%d hidden=%d", visible, hidden)
	}
	days, keep := 1, 1
	prefix := ""
	l, e := newLifecycle(lifecycleConfig{Rules: []lifecycleSpec{{ID: "retention", Status: "Enabled", Prefix: &prefix, Noncurrent: &lifecycleNoncurrent{Days: &days, Newer: &keep}}}})
	ok(e)
	ok(s.SetLifecycle("dest", l))
	now := time.Now().UTC().AddDate(0, 0, 10)
	plan, e := s.runLifecycle(t.Context(), "dest", l, now, true, nil)
	ok(e)
	rep, e := s.runLifecycle(t.Context(), "dest", l, now, false, nil)
	ok(e)
	rows, cur, e = s.ListVersions("dest", "key")
	ok(e)
	visible, hidden = 0, 0
	for _, r := range rows {
		if versionShown(r) {
			visible++
		} else {
			hidden++
		}
	}
	_, body, e := s.GetObject("dest", "key")
	ok(e)
	if !bytes.Equal(body, []byte("new-current")) {
		t.Fatal("current changed")
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("floor1639 actual native imported visible history + newer hidden row; planned=%d removed=%d remaining_visible=%d remaining_hidden=%d current_exact=true", plan.Rules[0].Versions, rep.Rules[0].Versions, visible, hidden)
	// Current documented store-wide content-count floor, not a claim that
	// this meets S3-visible semantics. Future compatibility policy needs
	// explicit behavior for mixed imported/internal histories.
	if plan.Rules[0].Versions != rep.Rules[0].Versions || visible+hidden != 1 {
		t.Fatal("unexpected native floor")
	}
}
