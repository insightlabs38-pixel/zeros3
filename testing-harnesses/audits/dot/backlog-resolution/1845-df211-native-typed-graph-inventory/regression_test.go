package main

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

func TestBacklogNativeTypedGraphInventory1845(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, collision := range []bool{false, true} {
		s, e := OpenStore(t.TempDir())
		ok(e)
		id, tree, snap := newUUIDv7(), newUUIDv7(), newUUIDv7()
		if collision {
			tree, snap = id, id
		}
		payload := bytes.Repeat([]byte{0x92, 0x81, 0x17, 0x54}, 4096)
		_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Volume: id, Create: true, Size: 1 << 20, Write: []TransactionWrite{{Offset: 0, Ranges: []RootRange{{Data: payload}}}}}}})
		ok(e)
		txt := "native tree payload independently named"
		_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: tree, Create: true, Do: []FileTreeOp{{Op: "put", Path: "body", Text: &txt}}}}})
		ok(e)
		s.writeSnapCatalogs = true
		ok(s.CreateBucket("snapshots"))
		for i := range 40 {
			_, e = s.PutObject("snapshots", fmt.Sprintf("row-%03d", i), []byte(fmt.Sprintf("native snapshot row %d", i)), "text/plain", nil)
			ok(e)
		}
		rows, e := s.captureSnapshotEntries("snapshots", "")
		ok(e)
		ok(s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Now().UTC(), SourceBucket: "snapshots", Entries: rows}))
		catalog, e := s.snapCatalogAt(snap)
		ok(e)
		if catalog == nil {
			t.Fatal("actual snapshot not catalog")
		}
		roots := func(c *volCapture, wantN, wantOld int) {
			t.Helper()
			if len(c.issues) != 0 || len(c.roots) != wantN {
				t.Fatal(c.issues, len(c.roots), wantN)
			}
			seen := map[volInventoryKey]bool{}
			old := 0
			ns := 0
			for _, r := range c.roots {
				key := r.inventoryKey()
				if seen[key] {
					t.Fatal("typed inventory duplicate", key)
				}
				seen[key] = true
				if r.old {
					old++
				}
				if key.kind == inventorySnapshot {
					ns++
					if r.old {
						t.Fatal("catalog history")
					}
				}
			}
			if old != wantOld || ns != 1 {
				t.Fatal("history/catalog", old, ns, wantOld)
			}
		}
		g := &liveGraph{vroots: map[volInventoryKey]volRootRefs{}, vnodes: map[[32]byte]volCount{}, leaves: true}
		counts := map[[32]byte]int64{}
		manCounts := map[[32]byte]int64{}
		delta := func(c *volCapture) {
			t.Helper()
			d, why := s.graphVolumes(g, c, func(sum [32]byte, n, sign int64, t tier) bool { counts[sum] += sign; return counts[sum] >= 0 }, func(m snapManifest, sign int64) { manCounts[m.sha] += sign })
			if why != "" || d == nil {
				t.Fatal("native graph", why)
			}
			d.apply(g)
			if why := s.graphAuditVolumes(g, s.captureVolumes(nil)); why != "" {
				t.Fatal("full graph audit", why)
			}
			if len(g.vroots) != len(c.roots) {
				t.Fatal("typed graph roots")
			}
		}
		full := s.captureVolumes(nil)
		roots(full, 3, 0)
		delta(full)
		known := s.captureVolumes(g.vroots)
		roots(known, 3, 0)
		delta(known)
		v, e := s.VolumeRootAt(id, 0)
		ok(e)
		tr, e := s.FileTreeRootAt(tree, 0)
		ok(e)
		payload2 := bytes.Repeat([]byte{0x13}, 4096)
		_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Volume: id, Expect: v.Gen, Write: []TransactionWrite{{Offset: 4096, Ranges: []RootRange{{Data: payload2}}}}}}})
		ok(e)
		txt2 := "new native tree body"
		_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: tree, Expect: tr.Gen, Do: []FileTreeOp{{Op: "put", Path: "body", Text: &txt2}}}}})
		ok(e)
		next := s.captureVolumes(g.vroots)
		roots(next, 5, 2)
		delta(next)
		// Ordinary native removal of only one retained tree generation in this
		// newly created scratch store. Independent volume and catalog remain.
		ok(s.removeRoots(fileTreeKind, tree, []uint64{tr.Gen}, false))
		next = s.captureVolumes(g.vroots)
		roots(next, 4, 1)
		delta(next)
		_, e = s.VolumeRootAt(id, v.Gen)
		ok(e)
		cat, e := s.snapCatalogAt(snap)
		ok(e)
		if cat == nil {
			t.Fatal("catalog changed")
		}
		for sha, n := range manCounts {
			if n != 1 {
				t.Fatal("catalog manifest count", sha, n)
			}
		}
		verify, e := s.Verify(true)
		ok(e)
		if !verify.OK() {
			t.Fatal(verify.Issues)
		}
		t.Logf("collision=%t exact 3→5→4 graph roots and typed known/removed/history; native deep", collision)
		ok(s.Close())
	}
}
