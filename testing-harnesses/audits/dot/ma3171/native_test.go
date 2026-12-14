package main

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
)

func TestMA3171SignedSnapshotSessions(t *testing.T) {
	for _, pages := range []bool{false, true} {
		t.Run(fmt.Sprint("pages-", pages), func(t *testing.T) {
			srv, _, cfg, closeFn := newSnapshotTestServer(t, "b")
			defer closeFn()
			if pages {
				mustOK(t, srv.store.enableSnapshotPages())
			}
			keys := []string{"src/a", "src/a/long/leaf", "src/x%q", "src/[ü]", "src/zz"}
			for i, k := range keys {
				_, err := srv.store.PutObject("b", k, genRandomBytes(int64(7101+i), 1500+i*21), "application/octet-stream", map[string]string{"test": fmt.Sprint(i)})
				mustOK(t, err)
			}
			snap, err := createSnapshotRemote(cfg, "b", "src")
			mustOK(t, err)
			for _, k := range keys {
				_, err := srv.store.PutObject("b", k, []byte(k), "text/plain", nil)
				mustOK(t, err)
			}
			ma3171Compact.Store(false)
			defer ma3171Compact.Store(false)
			sc, so := fb02OpenSession(t, cfg, snap.SnapshotID)
			ma3171Compact.Store(true)
			cc, co := fb02OpenSession(t, cfg, snap.SnapshotID)
			if sc != 200 || cc != 200 || so.Entries != len(keys) || co.Entries != len(keys) {
				t.Fatal("open", sc, cc, so.Entries, co.Entries)
			}
			a, err := srv.snapSessions.lookup(srv.store, so.Session, snap.SnapshotID)
			mustOK(t, err)
			b, err := srv.snapSessions.lookup(srv.store, co.Session, snap.SnapshotID)
			mustOK(t, err)
			if a == nil || b == nil || a.cost-b.cost != 48*int64(len(keys)) {
				t.Fatal("packing not exercised")
			}
			keys = append(keys, "src/absent", "src/zz0")
			for i, k := range keys {
				status, want := fb02SnapshotGet(t, cfg, snap.SnapshotID, k, "")
				if (i < len(keys)-2 && status != 200) || (i >= len(keys)-2 && status != 404) {
					t.Fatal("signed fixture did not exercise requested row", k, status)
				}
				for _, token := range []string{so.Session, co.Session} {
					c, got := fb02SnapshotGet(t, cfg, snap.SnapshotID, k, token)
					if status != c || !bytes.Equal(want, got) {
						t.Fatal("signed bytes differ", k, c, status)
					}
				}
			}
			closeSnapshotSession(cfg, co.Session)
			w, wb := fb02SnapshotGet(t, cfg, snap.SnapshotID, keys[0], "")
			g, gb := fb02SnapshotGet(t, cfg, snap.SnapshotID, keys[0], co.Session)
			if w != 200 || g != w || !bytes.Equal(wb, gb) {
				t.Fatal("closed token fallback changed")
			}
			t.Logf("MA3171 signed exact profiles=%d rows=%d stock_charge=%d compact_charge=%d", len(keys)*2+1, len(keys)-2, a.cost, b.cost)
		})
	}
}

var ma3171IDSink string

func TestMA3171WideIndexRetention(t *testing.T) {
	srv, _, _, closeFn := newSnapshotTestServer(t, "b")
	defer closeFn()
	id, _ := fb02SyntheticSnapshot(t, srv.store, 32768)
	d, err := srv.store.readSnapshot(id)
	mustOK(t, err)
	empty := d
	empty.Entries = nil
	for _, compact := range []bool{false, true} {
		ma3171Compact.Store(compact)
		ix, err := newSnapshotIndex(id, empty, nil)
		mustOK(t, err)
		if n, found := ix.find("x"); n != 0 || found || ix.cost != 0 {
			t.Fatal("empty index changed")
		}
	}
	defer ma3171Compact.Store(false)
	const pairs = 6
	for i := 0; i < pairs; i++ {
		for j := 0; j < 2; j++ {
			arm := (i + j) % 2
			// Index-only allocation: descriptor already decoded. The cost
			// also charges referenced UUIDs, separately from this allocation.
			ma3171Compact.Store(arm == 1)
			runtime.GC()
			var start, end runtime.MemStats
			runtime.ReadMemStats(&start)
			ix, err := newSnapshotIndex(id, d, nil)
			mustOK(t, err)
			runtime.ReadMemStats(&end)
			if n, found := ix.find(d.Entries[i].Key); !found || n != i || ix.manifestID(n) != d.Entries[n].ManifestUUID {
				t.Fatal("wide lookup mismatch")
			}
			lookup := testing.AllocsPerRun(1000, func() { ma3171IDSink = ix.manifestID((12347 + i) % len(d.Entries)) })
			t.Logf("MA3171 wide arm=%d round=%d entries=%d session_charge=%d build_alloc=%d id_lookup_allocs=%.2f", arm, i, len(d.Entries), ix.cost, end.TotalAlloc-start.TotalAlloc, lookup)
		}
	}
}
