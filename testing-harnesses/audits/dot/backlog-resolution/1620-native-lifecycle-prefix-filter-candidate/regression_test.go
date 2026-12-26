package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func lcp1620OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func lcp1620Rules(t *testing.T, n int, objects bool) *lifecycle {
	t.Helper()
	c := lifecycleConfig{}
	for i := range n {
		prefix := fmt.Sprintf("group-%04d/", i)
		if i == 0 {
			prefix = ""
		}
		days := 1 + i%40
		newer := 1 + i%5
		spec := lifecycleSpec{ID: fmt.Sprint(i), Status: "Enabled", Prefix: &prefix, Noncurrent: &lifecycleNoncurrent{Days: &days, Newer: &newer}}
		if objects {
			spec.Expiration = &lifecycleExpiration{Days: &days}
		}
		c.Rules = append(c.Rules, spec)
	}
	l, e := newLifecycle(c)
	lcp1620OK(t, e)
	return l
}
func TestBacklogLifecyclePrefix1620(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	lcp1620OK(t, e)
	defer s.Close()
	lcp1620OK(t, s.CreateBucket("b"))
	lcp1620OK(t, s.KeepVersions("b"))
	src, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	lcp1620OK(t, e)
	// Native retained versions on a hot single key and many independent
	// real source-derived keys. No artificial direct history injection.
	keys := []string{"group-0001/hot"}
	for i := range 192 {
		keys = append(keys, fmt.Sprintf("group-%04d/file", 1+i))
	}
	for i, k := range keys {
		count := 4
		if i == 0 {
			count = 512
		}
		for j := range count {
			start := (i*1709 + j*521) % (len(src) - 1024)
			_, e = s.PutObject("b", k, src[start:start+1024], "application/octet-stream", nil)
			lcp1620OK(t, e)
		}
	}
	l := lcp1620Rules(t, 1000, false)
	lcp1620OK(t, s.SetLifecycle("b", l))
	scopes := l.scopes((*lifecycleRule).endsVersions)
	if len(scopes) != 1 || len(scopes[0].rules) != 1000 {
		t.Fatal("root scope")
	}
	rules := scopes[0].rules
	now := time.Now().UTC().AddDate(0, 0, 60)
	var expected int64
	var wantBy = map[string][]string{}
	var hot []*historyVersionEntry
	var hotCur *objectEntry
	for i, k := range keys {
		rows, cur, e := s.ListVersions("b", k)
		lcp1620OK(t, e)
		a, b := lifecycleClock{now: now}, lifecycleClock{now: now}
		stock := stockLifecycleRows1620(rules, k, rows, cur, &a)
		got := lifecycleRows(rules, k, rows, cur, &b)
		if !reflect.DeepEqual(stock, got) || !a.next.Equal(b.next) {
			t.Fatal("exact picks and next", k)
		}
		expected += int64(len(stock))
		for _, pick := range stock {
			wantBy[k] = append(wantBy[k], pick.e.versionID)
		}
		if i == 0 {
			hot, hotCur = rows, cur
		}
	}
	for _, stock := range []bool{true, false, false, true} {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		t0 := time.Now()
		var n int
		for range 32 {
			c := lifecycleClock{now: now}
			var p []lifecyclePick
			if stock {
				p = stockLifecycleRows1620(rules, keys[0], hot, hotCur, &c)
			} else {
				p = lifecycleRows(rules, keys[0], hot, hotCur, &c)
			}
			n += len(p)
		}
		runtime.ReadMemStats(&b)
		t.Logf("lcp1620 native hot rows=%d rules=%d stock=%v picks=%d ns=%d alloc=%d", len(hot), len(rules), stock, n, time.Since(t0).Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
	}
	// Actual native dry plan and actual committed pruning, no special
	// test hook; independently predicted exact IDs disappear.
	dry, e := s.runLifecycle(t.Context(), "b", l, now, true, nil)
	lcp1620OK(t, e)
	var dryCount int64
	for _, r := range dry.Rules {
		dryCount += r.Versions
	}
	if dryCount != expected {
		t.Fatal("dry count", dryCount, expected)
	}
	got, e := s.runLifecycle(t.Context(), "b", l, now, false, nil)
	lcp1620OK(t, e)
	var applied int64
	for _, r := range got.Rules {
		applied += r.Versions
	}
	if applied != expected {
		t.Fatal("native applied count", applied, expected)
	}
	for _, k := range keys {
		rows, _, e := s.ListVersions("b", k)
		lcp1620OK(t, e)
		for _, r := range rows {
			if slices.Contains(wantBy[k], r.versionID) {
				t.Fatal("expired version retained", k)
			}
		}
	}
	rep, e := s.Verify(true)
	lcp1620OK(t, e)
	if !rep.OK() {
		t.Fatal(rep.Issues)
	}
	t.Logf("lcp1620 native plan and committed prune keys=%d expired=%d deep=true", len(keys), expected)
}

func TestBacklogLifecyclePrefixOracle1620(t *testing.T) {
	// Exact independent stock comparison for dense overlapping, arbitrary
	// order/tie, Unicode, size filters, marker paths and future timestamps.
	rng := rand.New(rand.NewPCG(1620, 3))
	now := time.Now().UTC()
	for trial := range 512 {
		var rules []*lifecycleRule
		for i := range 1 + rng.IntN(40) {
			r := &lifecycleRule{id: fmt.Sprint(i), prefix: []string{"", "a", "a/", "a/β", "b", "z"}[rng.IntN(6)], more: -1, less: -1, oldDays: rng.IntN(50), newer: rng.IntN(5), days: rng.IntN(60), markers: rng.IntN(4) == 0}
			if rng.IntN(3) == 0 {
				r.more = int64(rng.IntN(50))
				r.less = 100
			}
			rules = append(rules, r)
		}
		key := []string{"a", "a/β/x", "b/x", "z/", "unrelated"}[rng.IntN(5)]
		var rows []*historyVersionEntry
		for i := range rng.IntN(80) {
			id := newUUIDv7()
			typ := "application/octet-stream"
			sz := int64(rng.IntN(120))
			if rng.IntN(5) == 0 {
				typ = versionMarkerType
				sz = 0
			}
			version := id
			if rng.IntN(4) == 0 {
				version = newUUIDv7()
			}
			rows = append(rows, &historyVersionEntry{manifestUUID: id, versionID: version, archivedAt: now.AddDate(0, 0, -rng.IntN(100)), contentType: typ, size: sz, seq: uint64(i + 1)})
		}
		var cur *objectEntry
		if rng.IntN(2) == 0 {
			cur = &objectEntry{manifestUUID: newUUIDv7()}
		}
		a, b := lifecycleClock{now: now}, lifecycleClock{now: now}
		want := stockLifecycleRows1620(rules, key, rows, cur, &a)
		got := lifecycleRows(rules, key, rows, cur, &b)
		if !reflect.DeepEqual(want, got) || !a.next.Equal(b.next) {
			t.Fatalf("trial %d exact rows/next", trial)
		}
		sz := int64(rng.IntN(120))
		born := now.AddDate(0, 0, -rng.IntN(100))
		x, xr := stockLifecycleObjectDue1620(rules, key, sz, born)
		y, yr := lifecycleObjectDue(rules, key, sz, born)
		if !x.Equal(y) || xr != yr {
			t.Fatal("object tie or result")
		}
	}
}
