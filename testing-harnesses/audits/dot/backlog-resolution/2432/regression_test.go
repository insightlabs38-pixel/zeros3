package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBacklogRealScopedProtectionSets2432(t *testing.T) {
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
	// Price actual native local parity files and prove the actual promised recovery lanes;
	// this is not an installed class configuration and cannot change production pack state.
	var written [3]int64
	var allocated [3]int64
	var recoveries [3]int
	var wholeRecoveries int
	for arm := range 3 {
		dir := t.TempDir()
		places := &protPlaces{all: []protPlace{{dir: dir, local: true}}}
		must(os.MkdirAll(filepath.Join(dir, "tmp"), 0700))
		for _, pi := range s.packSnap().packs {
			n, ok := p2[pi.id]
			if !ok {
				continue
			}
			if arm == 0 {
				n = cfg.base()
			} else if arm == 2 {
				n = need(3)
			}
			g := cfg.geomFor(pi.size, n)
			if !n.meets(g, true) {
				t.Fatal("native chosen geometry violates required class", n, g)
			}
			var st protEncodeStats
			must(protEncodePack(pi.path, pi.id, g, true, places, nil, nil, &st, map[int]bool{}))
			written[arm] += st.Written
		}
		sets, e := scanProtSets(places)
		must(e)
		for _, pi := range s.packSnap().packs {
			n, ok := p2[pi.id]
			if !ok {
				continue
			}
			if arm == 0 {
				n = cfg.base()
			} else if arm == 2 {
				n = need(3)
			}
			if len(sets[pi.id]) != 1 {
				t.Fatal("native physical set", pi.id)
			}
			ps := sets[pi.id][0]
			for _, f := range ps.files {
				allocated[arm] += allocatedBytes(filepath.Join(places.all[f.place].dir, f.name))
			}
			expect, e := os.ReadFile(pi.path)
			must(e)
			check := func(whole bool) {
				source := pi.path
				if whole {
					source = ""
				}
				r, e := openProtSet(ps, places, source)
				must(e)
				if !whole {
					r.src[0] = nil
				} // privately remove one data source column; real parity file is unchanged.
				actual := false
				_, e = protWritePack(r, filepath.Join(dir, "tmp"), nil, func(staged string, _ packInfo, _ []packEntry) error {
					b, e := os.ReadFile(staged)
					if e != nil {
						return e
					}
					if !bytes.Equal(b, expect) {
						return fmt.Errorf("native reconstructed bytes differ")
					}
					if _, _, e = verifyPackFile(staged); e != nil {
						return e
					}
					actual = true
					return nil
				})
				must(e)
				r.close()
				if !actual {
					t.Fatal("no complete native pack proof")
				}
				recoveries[arm]++
				if whole {
					wholeRecoveries++
				}
			}
			check(false)
			if n.whole {
				check(true)
			}
		}
		t.Logf("arm=%d actual_written=%d allocated_file_bytes=%d complete_native_pack_rebuilds=%d", arm, written[arm], allocated[arm], recoveries[arm])
	}
	if written[1] < written[0] || written[1] > written[2] || wholeRecoveries == 0 {
		t.Fatal("actual physical geometry", written, wholeRecoveries)
	}
	t.Logf("actual_scoped_vs_blanket_written=%d/%d actual_allocated=%d/%d fully_missing_whole_recoveries=%d", written[1], written[2], allocated[1], allocated[2], wholeRecoveries)
	_, body, e := s.GetObject("control", "also-shared")
	must(e)
	if !bytes.Equal(body, raw[:65536]) {
		t.Fatal("shared current body")
	}
}
