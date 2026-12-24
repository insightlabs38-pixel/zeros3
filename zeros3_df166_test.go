package main

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// DF166: remote bytes are freed only when an object may be deleted. Every test
// uses the in-process DF22 remote (disposable loopback endpoint).

const df166Week = 7 * 24 * time.Hour

// TestDF166CleanAfter checks the rule with a pin: at 0 it is DF118's, a pin
// costs the second copy of the live bytes and defers the gain, and one at or
// past the expected remaining life never pays.
func TestDF166CleanAfter(t *testing.T) {
	const mb4 = 4_000_000
	for _, c := range []struct {
		name string
		c    *remoteCleaning
		live float64
		age  time.Duration
		pin  time.Duration
		want bool
	}{
		{"fixed", nil, 0.4, 0, 0, true},
		{"fixed-over-threshold", nil, 0.5, 26 * df166Week, 0, false},
		{"fixed-pinned", nil, 0.4, 26 * df166Week, 4 * df166Week, true},                     // 0.6 for 22 weeks > 0.4 for 4
		{"fixed-pinned-long", nil, 0.4, 26 * df166Week, 16 * df166Week, false},              // 0.6 for 10 < 0.4 for 16
		{"fixed-pinned-forever", nil, 0.01, 26 * df166Week, math.MaxInt64, false},           //
		{"fixed-young-pinned", nil, 0.01, 0, df166Week, false},                              // one week earned, one owed
		{"standard-pinned", df118Standard, 0.4, 26 * df166Week, 4 * df166Week, true},        //
		{"standard-pinned-long", df118Standard, 0.4, 26 * df166Week, 16 * df166Week, false}, //
		{"archive-pinned", df118Archive, 0.07, 26 * df166Week, 4 * df166Week, false},        // pays only unpinned (TestDF118CleanRule)
		{"archive-dead-pinned", df118Archive, 0.001, 30 * df166Week, 5 * df166Week, true},
	} {
		if got := c.c.cleanAfter(mb4, int64(c.live*mb4), c.age, c.pin, 50); got != c.want {
			t.Errorf("%s: cleanAfter = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestDF166PinForecast(t *testing.T) {
	now := time.Now()
	key := "packs/" + strings.Repeat("ab", 32) + packFileSuffix
	e, _ := remoteEntryForKey(key)
	view := func(known bool, keep time.Duration, ages ...time.Duration) *remoteRootsView {
		v := &remoteRootsView{set: &remoteProtectedSet{}, known: known, keep: keep}
		v.set.ids[1] = []remoteProtID{{ID: e.ID}}
		if len(ages) > 0 {
			v.ends = map[string][2]time.Time{key: {now.Add(-slices.Max(ages)), now.Add(-slices.Min(ages))}}
		}
		return v
	}
	for _, c := range []struct {
		name string
		v    *remoteRootsView
		want time.Duration
	}{
		{"never released", view(false, 0, df166Week), math.MaxInt64},
		{"unknown root age", view(true, df166Week), math.MaxInt64},
		{"rolling", view(true, 4*df166Week, df166Week, 3*df166Week), 3 * df166Week},
		{"older than any released", view(true, 4*df166Week, df166Week, 20*df166Week), 20 * df166Week},
	} {
		if got := c.v.pin(key, now); got != c.want {
			t.Errorf("%s: pin %v, want %v", c.name, got, c.want)
		}
	}
	if got := view(false, 0).pin("packs/"+strings.Repeat("cd", 32)+packFileSuffix, now); got != 0 {
		t.Errorf("unnamed object: pin %v", got)
	}
}

// df166Quarter is a store whose offloaded objects are a quarter live, taken as
// offloaded 26 weeks ago. before runs on the closed store with every object
// whole, after the offload.
func df166Quarter(t *testing.T, r *df22Remote, prefix string, before func(dir string)) (string, map[string][]byte) {
	t.Helper()
	dir, bodies := df118PairStore(t, 4, 0.25)
	df22Init(t, dir, r, prefix)
	mustOK(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Tier: "cold"}, {Scope: "history", Bucket: "b", Tier: "cold"}}}))
	s, err := OpenStore(dir)
	mustOK(t, err)
	off := DefaultRemoteOffloadOptions()
	off.Apply = true
	orep, err := s.remoteOffload(off)
	s.Close()
	if err != nil || orep.Objects == 0 {
		t.Fatalf("offload: %+v %v", orep, err)
	}
	if before != nil {
		before(dir)
	}
	df118DeleteA(t, dir, bodies)
	df118Backdate(t, dir, time.Now().Add(-26*df166Week))
	return dir, bodies
}

// TestDF166CleanOnlyReclaimable: rewriting a remote object frees nothing while
// the old one may not be deleted. An unmanaged store, and one whose backup
// never expires, upload nothing; once the retention seen is short, or the
// backup is released, the same objects are cleaned. Backups stay exact.
func TestDF166CleanOnlyReclaimable(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts which remote objects are rewritten
	r := newDF22Remote(t)
	oldGrace := remoteGrace
	remoteGrace = 0
	t.Cleanup(func() { remoteGrace = oldGrace })
	pass := func(t *testing.T, dir string) (pinned int, blocked string, puts, added, removed int) {
		t.Helper()
		before := df38PayloadKeys(t, dir)
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		defer s.Close()
		rs, err := remoteStoreFor(dir)
		mustOK(t, err)
		p0 := rs.snapshot().Puts
		opt := defaultMaintOptions()
		opt.Placement, opt.Wait = true, time.Minute
		for _, rep := range df31Converge(t, s, opt, 10) {
			pinned, blocked = max(pinned, rep.RemoteCleanPinned), rep.RemoteCleanBlocked+blocked
		}
		after := df38PayloadKeys(t, dir)
		for _, k := range after {
			if !slices.Contains(before, k) {
				added++
			}
		}
		return pinned, blocked, int(rs.snapshot().Puts - p0), added, len(before) + added - len(after)
	}
	t.Run("unmanaged", func(t *testing.T) {
		dir, bodies := df166Quarter(t, r, "df166/unmanaged", nil)
		mustRename(t, filepath.Join(dir, remoteManagedName), filepath.Join(t.TempDir(), "saved"))
		if _, blocked, puts, added, removed := pass(t, dir); blocked == "" || puts+added+removed != 0 {
			t.Fatalf("blocked %q, %d puts, %d added, %d removed; want nothing uploaded", blocked, puts, added, removed)
		}
		df38Read(t, dir, bodies)
	})
	t.Run("backup", func(t *testing.T) {
		art := filepath.Join(t.TempDir(), "kept")
		var kept string
		dir, bodies := df166Quarter(t, r, "df166/kept", func(dir string) { kept = df38Backup(t, dir, art).Backup })
		if pinned, blocked, puts, added, removed := pass(t, dir); pinned == 0 || blocked != "" || puts+added+removed != 0 {
			t.Fatalf("never released: pinned %d blocked %q, %d puts, %d added, %d removed; want nothing uploaded", pinned, blocked, puts, added, removed)
		}
		// Inventory: the dead bytes are pinned, no object is the backup's alone but the wholly dead ones.
		s, err := OpenStoreShared(dir)
		mustOK(t, err)
		inv, err := s.remoteInventory(context.Background())
		s.Close()
		if err != nil || inv.DeadBytes == 0 || inv.DeadPinnedBytes != inv.DeadBytes || inv.UnreferencedObjects != 0 || len(inv.Missing) != 0 ||
			inv.LiveBytes+inv.DeadBytes+inv.BackupOnlyBytes != inv.Bytes || len(inv.Roots) != 1 || inv.Roots[0].AloneFrees != inv.BackupOnlyBytes || inv.Roots[0].ThroughFrees != inv.BackupOnlyBytes {
			t.Fatalf("inventory: %+v %v", inv, err)
		}
		// A backup made and released at once: the retention seen is now short.
		tmp := df38Backup(t, dir, filepath.Join(t.TempDir(), "brief"))
		_, err = RemoteBackupRelease(dir, tmp.Backup, true)
		mustOK(t, err)
		df118Backdate(t, dir, time.Now().Add(-26*df166Week))
		if _, blocked, _, added, removed := pass(t, dir); blocked != "" || added == 0 || removed != 0 {
			t.Fatalf("short retention: blocked %q, %d added, %d removed; want the live quarters moved and the backup's objects kept", blocked, added, removed)
		}
		df38Read(t, dir, bodies)
		reader := filepath.Join(t.TempDir(), "reader")
		df38Restore(t, art, reader, remoteRoleReader)
		s, err = OpenStoreShared(reader)
		mustOK(t, err)
		if res, err := s.Verify(true); err != nil || !res.OK() {
			t.Fatalf("restored backup: %v %+v", err, res.Issues)
		}
		s.Close()
		closeRemoteStore(reader)
		_, err = RemoteBackupRelease(dir, kept, true)
		mustOK(t, err)
		if _, _, _, _, removed := pass(t, dir); removed == 0 {
			t.Fatal("nothing was collected after the release")
		}
		df38Read(t, dir, bodies)
	})
}

// df166Proxy forwards to the remote; before may answer a request itself
// (true). It records every request.
type df166Proxy struct {
	mu     sync.Mutex
	reqs   []string
	before func(w http.ResponseWriter, q *http.Request) bool
}

func (p *df166Proxy) count(sub string) (n int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, r := range p.reqs {
		if strings.Contains(r, sub) {
			n++
		}
	}
	return n
}

func (p *df166Proxy) reset() { p.mu.Lock(); p.reqs = nil; p.mu.Unlock() }

func df166Serve(t *testing.T, r *df22Remote, dir string) *df166Proxy {
	t.Helper()
	p := &df166Proxy{}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		p.mu.Lock()
		p.reqs = append(p.reqs, q.Method+" "+q.URL.RequestURI())
		f := p.before
		p.mu.Unlock()
		if f != nil && f(w, q) {
			return
		}
		df38Forward(w, q, r.url)
	}))
	t.Cleanup(ts.Close)
	df38Repoint(t, dir, ts.URL)
	return p
}

// TestDF166CollectRefusedDelete: an object the endpoint will not delete (a
// retention policy) does not stop the others, is reported, is not asked for
// again before the next audit, and goes once it may.
func TestDF166CollectRefusedDelete(t *testing.T) {
	g1CDCSpecific(t, "accounting")
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df166/refused", 9, 0)
	df38Churn(t, dir, bodies, 4)
	p := df166Serve(t, r, dir)
	var held string // the first object asked for
	p.before = func(w http.ResponseWriter, q *http.Request) bool {
		if q.Method != http.MethodDelete || !strings.Contains(q.URL.Path, "/packs/") {
			return false
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		if held == "" {
			held = q.URL.Path
		}
		if q.URL.Path != held {
			w.Header().Set("X-Amz-Delete-Marker", "true")
			return false
		}
		http.Error(w, "AccessDenied: retention", http.StatusForbidden)
		return true
	}
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer func() { s.Close() }()
	before := len(df38PayloadKeys(t, dir))
	rep, err := s.remoteCollectWith(0, true, true)
	if !errors.As(err, new(remoteRefused)) || rep.Refused != 1 || rep.RefusedBytes == 0 || len(rep.Deleted) != 3 || rep.RetiredSidecars != 3 {
		t.Fatalf("collect with one held object: %+v %v; want 3 deleted, 1 refused", rep, err)
	}
	if rep.DeletedBytes == 0 || rep.DeleteMarkerBytes != rep.DeletedBytes {
		t.Fatalf("deleted %d bytes, %d behind delete markers; want all", rep.DeletedBytes, rep.DeleteMarkerBytes)
	}
	if n := len(df38PayloadKeys(t, dir)); n != before-3 {
		t.Fatalf("objects %d -> %d", before, n)
	}
	s.remoteAudited, s.remoteCollected = time.Now(), time.Now().Add(-time.Hour)
	if s.remoteCollectDue(time.Now()) {
		t.Fatal("a refused object alone makes a collection due before the next audit")
	}
	p.reset()
	if rep, err := s.remoteCollectWith(0, true, false); err != nil || len(rep.Deleted) != 0 || p.count("DELETE") != 0 {
		t.Fatalf("incremental collect asked again: %+v %v", rep, err)
	}
	if !s.remoteCollectDue(time.Now().Add(remoteAuditEvery + time.Minute)) {
		t.Fatal("the audit that retries a refused object is not due")
	}
	p.mu.Lock()
	p.before = nil
	p.mu.Unlock()
	if rep, err := s.remoteCollectWith(0, true, true); err != nil || len(rep.Deleted) != 1 || rep.RetiredSidecars != 1 || rep.DeleteMarkerBytes != 0 {
		t.Fatalf("collect after the hold: %+v %v", rep, err)
	}
	s.Close()
	df38Read(t, dir, bodies)
}

// TestDF166RefusesAll: credentials that may not delete cost a bounded number
// of requests, and any other failure still ends the collection.
func TestDF166RefusesAll(t *testing.T) {
	r := newDF22Remote(t)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, df166Config(dir, r, s))
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	doomed := make([]remoteListing, 500)
	for i := range doomed {
		doomed[i] = remoteListing{Key: "packs/" + strings.Repeat("0", 61) + string([]byte{'0' + byte(i/100), '0' + byte(i/10%10), '0' + byte(i%10)}) + packFileSuffix, Size: 1}
	}
	var code, asked int
	var mu sync.Mutex
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		mu.Lock()
		asked++
		mu.Unlock()
		w.WriteHeader(code)
	}))
	defer ts.Close()
	rs.cfg.Endpoint = ts.URL
	code = http.StatusForbidden
	var rep RemoteCollectReport
	refusal, err := s.remoteDelete(context.Background(), rs, doomed, true, &rep, map[string]bool{})
	if err != nil || refusal == nil || rep.Refused != len(doomed) || asked < remoteRefusedStop || asked > remoteRefusedStop+remoteFanout {
		t.Fatalf("all refused: %d asked, refused %d, %v %v", asked, rep.Refused, refusal, err)
	}
	code, asked, rep = http.StatusBadRequest, 0, RemoteCollectReport{}
	if _, err := s.remoteDelete(context.Background(), rs, doomed, true, &rep, map[string]bool{}); err == nil || rep.Refused+len(rep.Deleted) != 0 || asked > remoteFanout {
		t.Fatalf("a failure went on: %d asked, %+v %v", asked, rep, err)
	}
	closeRemoteStore(dir)
}

func df166Config(dir string, r *df22Remote, s *Store) error {
	cfg := remoteConfig{FormatVersion: remoteConfigVersion, StoreID: s.formatSnapshot().StoreID, Endpoint: r.url, Bucket: r.bucket, Prefix: "df166/all", Region: "us-east-1"}
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return writeFileDurable(filepath.Join(dir, "tmp"), filepath.Join(dir, remoteConfigName), data)
}

// TestDF166IncrementalCollect: between audits a collection lists nothing and
// reads no root manifest, deletes exactly the unprotected retired objects, and
// still refuses when the registry moved. An audit notices a changed or lost
// manifest although its content is already known.
func TestDF166IncrementalCollect(t *testing.T) {
	g1CDCSpecific(t, "accounting")
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df166/incr", 9, 0)
	df38Churn(t, dir, bodies, 2) // retired before the backup: it does not name them
	art := filepath.Join(t.TempDir(), "b")
	b := df38Backup(t, dir, art)
	acked := maps.Clone(bodies)
	df38Churn(t, dir, bodies, 4) // the backup's
	p := df166Serve(t, r, dir)
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer func() { s.Close() }()
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	_, _, err = s.remoteRoots(context.Background(), rs)
	mustOK(t, err)
	p.reset()
	if rep, err := s.remoteCollectWith(time.Hour, true, false); err != nil || rep.Kept != 2 || len(rep.Deleted) != 0 || rep.strays {
		t.Fatalf("incremental within the grace: %+v %v", rep, err)
	}
	p.reset()
	before := df38PayloadKeys(t, dir)
	p.reset()
	rep, err := s.remoteCollectWith(0, true, false)
	// The first call dropped the protected objects' sidecars: a backup keeps them now.
	if err != nil || !rep.Incremental || len(rep.Deleted) != 2 || rep.ProtectedRoots != 1 {
		t.Fatalf("incremental: %+v %v; want the two objects the backup does not name", rep, err)
	}
	if l, m, g := p.count("list-type"), p.count(remoteRootPrefix), p.count("GET"); l != 0 || m != 0 || g != 1 {
		t.Fatalf("incremental collect: %d lists, %d manifest requests, %d GETs; want only the registry", l, m, g)
	}
	if after := df38PayloadKeys(t, dir); len(after) != len(before)-2 {
		t.Fatalf("objects %d -> %d", len(before), len(after))
	}
	// An audit with a known view reads no manifest, unless the listing disagrees.
	_, err = s.remoteCollectWith(0, true, true)
	mustOK(t, err)
	p.reset()
	_, err = s.remoteCollectWith(0, true, true)
	mustOK(t, err)
	if m, l := p.count("GET /"+r.bucket+"/df166/incr"), p.count("list-type"); l != 1 || p.count(b.Backup) != 0 {
		t.Fatalf("repeated audit: %d lists, %d object GETs, %d of the manifest", l, m, p.count(b.Backup))
	}
	mkey := remoteRootPrefix + b.Backup + remoteRootSuffix
	good := df38GetMeta(t, dir, mkey)
	bad := slices.Clone(good)
	bad[len(bad)-40] ^= 1
	for _, damaged := range [][]byte{bad, nil} {
		df38PutMeta(t, r, dir, mkey, damaged)
		if rep, err := s.remoteCollectWith(0, true, true); err == nil || len(rep.Deleted) != 0 {
			t.Fatalf("audit accepted a damaged or lost manifest: %+v", rep)
		}
		df38PutMeta(t, r, dir, mkey, good)
		_, err = s.remoteCollectWith(0, true, true)
		mustOK(t, err)
	}
	// The registry is read every time: ownership moving stops an incremental one.
	reg := df38GetMeta(t, dir, remoteRegistryKey)
	g, err := decodeRemoteRegistry(reg)
	mustOK(t, err)
	g.OwnerEpoch, g.Instance = g.OwnerEpoch+1, randomHex(16)
	moved, err := g.encode()
	mustOK(t, err)
	df38PutMeta(t, r, dir, remoteRegistryKey, moved)
	if _, err := s.remoteCollectWith(0, true, false); err == nil || !strings.Contains(err.Error(), "ownership moved") {
		t.Fatalf("incremental collect after ownership moved: %v", err)
	}
	df38PutMeta(t, r, dir, remoteRegistryKey, reg)
	s.Close()
	df38Read(t, dir, bodies)
	reader := filepath.Join(t.TempDir(), "reader")
	df38Restore(t, art, reader, remoteRoleReader)
	df38Read(t, reader, acked)
}
