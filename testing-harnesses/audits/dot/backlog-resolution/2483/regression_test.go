package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeScopedProtection2483(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner identity")
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	must(s.CreateBucket("data"))
	must(s.CreateBucket("control"))
	write := func(b, key string, at, n int) {
		_, e := s.PutObject(b, key, raw[at:at+n], "application/octet-stream", nil)
		must(e)
	}
	for i := range 45 {
		write("data", fmt.Sprintf("ordinary/%02d", i), i*65536, 65536)
	}
	for i := range 8 {
		write("data", fmt.Sprintf("gold/%02d", i), (i+48)*65536, 65536)
	}
	write("data", "gold/shared", 0, 65536)
	write("control", "also-shared", 0, 65536)
	for i := range 12 {
		write("control", fmt.Sprintf("weak/%02d", i), (i+60)*65536, 65536)
	}
	snap := newUUIDv7()
	_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Now().UTC(), SourceBucket: "data"}, s.publishSnapshotData)
	must(e)
	for i := range 8 {
		write("data", fmt.Sprintf("ordinary/%02d", i), (i+75)*65536, 65536)
	}
	other := newUUIDv7()
	_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: other, CreatedAt: time.Now().UTC(), SourceBucket: "data"}, s.publishSnapshotData)
	must(e)
	for i := range 8 {
		write("data", fmt.Sprintf("ordinary/current-%02d", i), (i+84)*65536, 65536)
	}
	for i := range 4 {
		write("data", fmt.Sprintf("gold/current-%02d", i), (i+96)*65536, 65536)
	}
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	r, e := s.repack(&rr, repackOptions{TargetBytes: 256 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
	must(e)
	if r.PacksWritten < 2 {
		t.Fatal("need multiple physical packs", r)
	}
	cfg := &protectConfig{K: 4, M: 1, Slice: protDefaultSlice, Column: 128 << 10}
	need := func(m uint8) protNeed {
		n := cfg.base()
		if m&1 != 0 {
			n = n.join(protNeed{2, false})
		}
		if m&2 != 0 {
			n = n.join(protNeed{3, true})
		}
		return n
	}
	mask := func(r UsageRoot) uint8 {
		var m uint8
		if r.Bucket == "data" && strings.HasPrefix(r.Key, "gold/") {
			m |= 1
		}
		if r.Kind == "snapshot" && r.ID == snap {
			m |= 2
		}
		return m
	}
	scan := func(selector uint8) (map[[32]byte]uint8, error) {
		u := &ownerMarks{inline: func(h [32]byte) bool { _, ok := s.packLookup(h); return ok }, name: func(r UsageRoot) string {
			m := mask(r) & selector
			// Distinguish all snapshots on the empty-key catalog grouping boundary,
			// even when their class matches. Keep labels consistent for the same row.
			label := fmt.Sprintf("%d", m)
			if r.Kind == "snapshot" {
				label += ":" + r.ID
			}
			return label
		}}
		rr, e := s.reachabilityScanOpts(reachOpts{owners: u})
		if e != nil {
			return nil, e
		}
		if !rr.OK() || u.sets.over {
			return nil, fmt.Errorf("incomplete owner closure")
		}
		u.recs.settle(u.sets)
		u.manSets.settle(u.sets)
		out := map[[32]byte]uint8{}
		visit := func(h [32]byte, set uint32) {
			loc, ok := s.packLookup(h)
			if !ok {
				return
			}
			st := s.packSnap()
			if int(loc.pack) >= len(st.packs) || st.packs[loc.pack].open {
				return
			}
			var bits uint8
			for n := set; n != 0; n = u.sets.nodes[n].parent {
				label := u.owners[u.sets.nodes[n].owner]
				bits |= label[0] - '0'
			}
			out[h] |= bits
		}
		for i := range rr.tbl.len() {
			var set uint32
			if i < len(u.recs.at) {
				set = u.recs.at[i]
			}
			visit(rr.tbl.keys[i], set)
		}
		for i := range u.mans.len() {
			var set uint32
			if i < len(u.manSets.at) {
				set = u.manSets.at[i]
			}
			visit(u.mans.keys[i], set)
		}
		return out, nil
	}
	check := func() (map[string]protNeed, map[[32]byte]uint8) {
		a, e := scan(3)
		must(e)
		b, e := scan(1)
		must(e)
		c, e := scan(2)
		must(e)
		if len(a) == 0 || len(a) != len(b) || len(a) != len(c) {
			t.Fatal("exact record domain")
		}
		byMask := map[uint8]int{}
		packNeed := map[string]protNeed{}
		st := s.packSnap()
		for h, m := range a {
			bm, bok := b[h]
			cm, cok := c[h]
			if !bok || !cok || m != (bm|cm) {
				t.Fatal("independent union", h, m, bm, cm)
			}
			byMask[m]++
			p, ok := st.lookup(h)
			if !ok {
				t.Fatal("pack lookup")
			}
			id := st.packs[p.pack].id
			if prev, ok := packNeed[id]; ok {
				packNeed[id] = prev.join(need(m))
			} else {
				packNeed[id] = need(m)
			}
		}
		if byMask[0] == 0 || byMask[1] == 0 || byMask[2] == 0 || byMask[3] == 0 {
			t.Fatal("all four actual ownership classes", byMask)
		}
		var original, scoped, whole int64
		counts := map[protNeed]int{}
		for _, p := range st.packs {
			n, ok := packNeed[p.id]
			if !ok {
				continue
			}
			counts[n]++
			original += cfg.geomFor(p.size, cfg.base()).allocated(true)
			scoped += cfg.geomFor(p.size, n).allocated(true)
			whole += cfg.geomFor(p.size, need(3)).allocated(true)
		}
		if scoped < original || scoped > whole {
			t.Fatal("monotonic geometry", original, scoped, whole)
		}
		stock, e := s.protClassify(cfg)
		must(e)
		if !stock.complete || len(stock.packs) != 0 {
			t.Fatal("old default class changed")
		}
		t.Logf("records=%d distinct_masks=%v actual_packs=%d assigned=%v geometry_base=%d scoped=%d blanket=%d", len(a), byMask, len(packNeed), counts, original, scoped, whole)
		return packNeed, a
	}
	p, a := check()
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	p2, a2 := check()
	if !maps.Equal(a, a2) || !maps.Equal(p, p2) {
		t.Fatal("reopen exact assignment")
	}
	must(s.Close())
	must(protectInit(root, protInitOptions{K: 4, M: 1, SegmentCopies: true}))
	prefix := "prefix:data/gold/"
	snapshot := "snapshot:" + snap
	for _, invalid := range []string{"prefix:data/", "prefix:/gold/", "snapshot:bad", "prefix:data"} {
		if _, e := protectSetClass(root, protClass{Root: invalid, M: 2}, false); e == nil {
			t.Fatal("invalid scope accepted", invalid)
		}
	}
	_, e = protectSetClass(root, protClass{Root: prefix, M: 2}, false)
	must(e)
	_, e = protectSetClass(root, protClass{Root: snapshot, M: 3, Whole: true}, false)
	must(e)
	// Ordinary bucket class is unchanged and may be weaker; matching scopes
	// join the explicit requirement and must not replace each other.
	actualCfg, e := readProtectConfig(root)
	must(e)
	if len(actualCfg.Classes) != 2 {
		t.Fatal("scope persistence")
	}
	s, e = OpenStore(root)
	must(e)
	cl, e := s.protClassify(actualCfg)
	must(e)
	if !cl.complete {
		t.Fatal("native scope closure incomplete", cl.why)
	}
	wantBy := map[string]map[protNeed]int64{}
	wantPrefix := map[string]int64{}
	wantSnap := map[string]int64{}
	st := s.packSnap()
	for h, m := range a2 {
		loc, ok := st.lookup(h)
		if !ok {
			t.Fatal("expected record missing")
		}
		id := st.packs[loc.pack].id
		if wantBy[id] == nil {
			wantBy[id] = map[protNeed]int64{}
		}
		wantBy[id][need(m)] += int64(loc.stored)
		if m&1 != 0 {
			wantPrefix[id] += int64(loc.stored)
		}
		if m&2 != 0 {
			wantSnap[id] += int64(loc.stored)
		}
	}
	for id, n := range p2 {
		if cl.need(actualCfg, id) != n || !maps.Equal(wantBy[id], cl.byNeed[id]) {
			t.Fatal("actual scoped pack requirement", id, n, cl.need(actualCfg, id), wantBy[id], cl.byNeed[id])
		}
	}
	if len(cl.byNeed) != len(wantBy) || !maps.Equal(cl.roots[prefix].packs, wantPrefix) || !maps.Equal(cl.roots[snapshot].packs, wantSnap) {
		t.Fatal("scope receipt per-record coverage")
	}
	rep, e := s.protectSync(context.Background(), 0, nil, nil)
	must(e)
	if rep.Classes == nil || !rep.Classes.Complete || rep.Uncovered != 0 || rep.Degraded != 0 {
		t.Fatal("actual scoped protection sync", rep)
	}
	receipt, e := s.protectCommitments(context.Background(), true)
	must(e)
	if !receipt.Complete || len(receipt.Roots) != 2 {
		t.Fatal("actual deep scoped receipt", receipt)
	}
	for _, r := range receipt.Roots {
		if !r.Present || !r.Met || r.Packs == 0 || r.Verified != r.Packs {
			t.Fatal("scope not deeply met", r)
		}
		t.Logf("actual scope=%s coveredPacks=%d verified=%d stored=%d shared=%d geometry=%v", r.Root, r.Packs, r.Verified, r.PackBytes, r.Shared, r.Geometry)
	}
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	reopened, e := s.protectCommitments(context.Background(), true)
	must(e)
	for _, r := range reopened.Roots {
		if !r.Met || r.Verified != r.Packs {
			t.Fatal("reopen scoped receipt", r)
		}
	}
	// Exact bucket semantics survive independent scope removal.
	_, e = protectSetClass(root, protClass{Root: prefix}, true)
	must(e)
	remaining, e := readProtectConfig(root)
	must(e)
	cl, e = s.protClassify(remaining)
	must(e)
	if len(cl.roots) != 1 || !maps.Equal(cl.roots[snapshot].packs, wantSnap) {
		t.Fatal("independent selector removal")
	}
	for id := range p2 {
		want := actualCfg.base()
		if wantSnap[id] > 0 {
			want = want.join(protNeed{3, true})
		}
		if cl.need(remaining, id) != want {
			t.Fatal("wrong remaining scope requirement", id)
		}
	}
	v, e = s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("native scoped physical sync covered=%d encodedBytes=%d two independent complete scope receipts, reopen/removal exact", rep.Covered, rep.Encoded.Written)
}
