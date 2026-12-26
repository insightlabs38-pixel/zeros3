package main

import (
	"bytes"
	"testing"
)

func TestBacklogNativeTypedGraphInventory1844(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, collision := range []bool{false, true} {
		s, e := OpenStore(t.TempDir())
		ok(e)
		id := newUUIDv7()
		tree := newUUIDv7()
		if collision {
			tree = id
		}
		payload := bytes.Repeat([]byte{0x92, 0x81, 0x17, 0x54}, 4096)
		_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Volume: id, Create: true, Size: 1 << 20, Write: []TransactionWrite{{Offset: 0, Ranges: []RootRange{{Data: payload}}}}}}})
		ok(e)
		txt := "native tree payload independently named"
		_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: tree, Create: true, Do: []FileTreeOp{{Op: "put", Path: "body", Text: &txt}}}}})
		ok(e)
		full := s.captureVolumes(nil)
		if len(full.issues) != 0 || len(full.roots) != 2 {
			t.Fatal(full.issues, len(full.roots))
		}
		nv, nt := full.rootCounts()
		if nv != 1 || nt != 1 {
			t.Fatal(nv, nt)
		}
		g := &liveGraph{vroots: map[string]volRootRefs{}, vnodes: map[[32]byte]volCount{}}
		counts := map[[32]byte]int64{}
		d, why := s.graphVolumes(g, full, func(sum [32]byte, n, sign int64, t tier) bool { counts[sum] += sign; return true }, func(snapManifest, int64) {})
		if why != "" || d == nil {
			t.Fatal("native graph reference", why)
		}
		d.apply(g) // local ephemeral graph only; never installed in the store
		actualAudit := s.graphAuditVolumes(g, full)
		again := s.captureVolumes(g.vroots)
		nv2, nt2 := again.rootCounts()
		old := 0
		for _, r := range full.roots {
			if r.old {
				old++
			}
		}
		t.Logf("collision=%t full=%d graph=%d unique chunks=%d old=%d known volume/tree=%d/%d audit=%q", collision, len(full.roots), len(g.vroots), len(counts), old, nv2, nt2, actualAudit)
		if collision {
			if len(g.vroots) != 1 || actualAudit == "" || nv2 == 1 && nt2 == 1 || old == 0 {
				t.Fatal("no expected inventory collapse")
			}
		} else if len(g.vroots) != 2 || actualAudit != "" || nv2 != 1 || nt2 != 1 || old != 0 {
			t.Fatal("distinct control mismatch")
		}
		// Native full verification is independently exercised, with no delta graph
		// assigned to Store or subsequent destructive operations.
		verify, e := s.Verify(true)
		ok(e)
		if !verify.OK() {
			t.Fatal(verify.Issues)
		}
		ok(s.Close())
	}
}
