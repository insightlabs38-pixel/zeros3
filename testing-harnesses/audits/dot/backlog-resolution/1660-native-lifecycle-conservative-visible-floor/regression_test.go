package main

import (
	"bytes"
	"context"
	"math/rand"
	"testing"
	"time"
)

// Preserve visible noncurrent floor across genuine imported/internal rows.
func TestBacklogLifecycleImportedVersionFloor1660(t *testing.T) {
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
	t.Logf("floor1660 actual native imported visible history + newer hidden row; planned=%d removed=%d remaining_visible=%d remaining_hidden=%d current_exact=true", plan.Rules[0].Versions, rep.Rules[0].Versions, visible, hidden)
	// Both retained floors remain satisfied; no previously protected row is removed.
	if plan.Rules[0].Versions != 0 || rep.Rules[0].Versions != 0 || visible != 1 || hidden != 1 {
		t.Fatal("unexpected native floor")
	}
}

func TestBacklogLifecycleOrdinaryFloor1660(t *testing.T) {
	for _, versioned := range []bool{false, true} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("ordinary"); e != nil {
			t.Fatal(e)
		}
		if versioned {
			if e = s.KeepVersions("ordinary"); e != nil {
				t.Fatal(e)
			}
		}
		for i := 0; i < 5; i++ {
			if _, e = s.PutObject("ordinary", "key", []byte{byte(i), 1}, "", nil); e != nil {
				t.Fatal(e)
			}
		}
		days, keep := 1, 2
		prefix := ""
		l, e := newLifecycle(lifecycleConfig{Rules: []lifecycleSpec{{ID: "retention", Status: "Enabled", Prefix: &prefix, Noncurrent: &lifecycleNoncurrent{Days: &days, Newer: &keep}}}})
		if e != nil {
			t.Fatal(e)
		}
		if e = s.SetLifecycle("ordinary", l); e != nil {
			t.Fatal(e)
		}
		now := time.Now().UTC().AddDate(0, 0, 10)
		a, e := s.runLifecycle(t.Context(), "ordinary", l, now, true, nil)
		if e != nil {
			t.Fatal(e)
		}
		b, e := s.runLifecycle(t.Context(), "ordinary", l, now, false, nil)
		if e != nil {
			t.Fatal(e)
		}
		rows, _, e := s.ListVersions("ordinary", "key")
		if e != nil {
			t.Fatal(e)
		}
		if len(rows) != 2 || a.Rules[0].Versions != 2 || b.Rules[0].Versions != 2 {
			t.Fatalf("ordinary versioned=%v rows=%d plan=%+v actual=%+v", versioned, len(rows), a, b)
		}
		for _, r := range rows {
			if versionShown(r) != versioned {
				t.Fatal("ordinary visible/hidden contract")
			}
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal(e, v.Issues)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		t.Logf("ordinary versioned=%v exact two retained", versioned)
	}
}

func TestBacklogLifecycleConservativeFloor1660(t *testing.T) {
	now := time.Now().UTC().AddDate(0, 0, 60)
	row := func(shown bool, size int64) *historyVersionEntry {
		man, ver := newUUIDv7(), newUUIDv7()
		if shown {
			ver = man
		}
		return &historyVersionEntry{manifestUUID: man, versionID: ver, size: size, archivedAt: now.AddDate(0, 0, -30)}
	}
	// Older hidden large row and next visible small row have different
	// size-filtered retention floors. The newly retained visible row must
	// not increase the original count enough to prune the older hidden row.
	older, visible, newer := row(false, 20), row(true, 10), row(false, 10)
	rules := []*lifecycleRule{{id: "small", more: -1, less: 15, oldDays: 1, newer: 1}, {id: "large", more: 15, less: -1, oldDays: 1, newer: 2}}
	c, d, firstClock := lifecycleClock{now: now}, lifecycleClock{now: now}, lifecycleClock{now: now}
	stock := lifecycleRowsStock1660(rules, "key", []*historyVersionEntry{older, visible, newer}, nil, &c)
	first := lifecycleRowsFirst1648(rules, "key", []*historyVersionEntry{older, visible, newer}, nil, &firstClock)
	got := lifecycleRows(rules, "key", []*historyVersionEntry{older, visible, newer}, nil, &d)
	if len(stock) != 1 || stock[0].e != visible || len(first) != 1 || first[0].e != older || len(got) != 0 {
		t.Fatal("mixed multi-rule conservative holdout", stock, first, got)
	}
	rng := rand.New(rand.NewSource(6031660))
	for k := 0; k < 512; k++ {
		var rr []*historyVersionEntry
		var rs []*lifecycleRule
		for i := 0; i < 2+rng.Intn(32); i++ {
			shown := rng.Intn(2) == 0
			if k%3 == 0 {
				shown = true
			}
			if k%3 == 1 {
				shown = false
			}
			x := row(shown, int64(1+rng.Intn(100)))
			x.archivedAt = now.AddDate(0, 0, -rng.Intn(40))
			rr = append(rr, x)
		}
		for i := 0; i < 1+rng.Intn(6); i++ {
			more, less := int64(-1), int64(-1)
			if rng.Intn(2) == 0 {
				more = int64(rng.Intn(50))
			}
			if rng.Intn(2) == 0 {
				less = 50 + int64(rng.Intn(50))
			}
			rs = append(rs, &lifecycleRule{id: "rule", more: more, less: less, oldDays: 1 + rng.Intn(20), newer: rng.Intn(6)})
		}
		a, b := lifecycleClock{now: now}, lifecycleClock{now: now}
		old, new := lifecycleRowsStock1660(rs, "key", rr, nil, &a), lifecycleRows(rs, "key", rr, nil, &b)
		orig := map[*historyVersionEntry]bool{}
		for _, x := range old {
			orig[x.e] = true
		}
		for _, x := range new {
			if !orig[x.e] {
				t.Fatal("newly authorized deletion", k)
			}
		}
		if k%3 != 2 && len(new) != len(old) {
			t.Fatal("homogeneous history changed", k)
		}
	}
	t.Log("conservative1660 mixed size-rule holdout +512 randomized homogeneous/mixed native decisions exact subset")
}
