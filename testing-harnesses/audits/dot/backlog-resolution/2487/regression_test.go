package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"strings"
	"testing"
	"time"
)

func TestBacklogScopeHistoryPending2487(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	must(s.CreateBucket("data"))
	must(s.CreateBucket("control"))
	must(s.KeepVersions("data"))
	put := func(b, key string, i int) {
		_, e := s.PutObject(b, key, raw[i*65536:(i+1)*65536], "application/octet-stream", nil)
		must(e)
	}
	for i := range 48 {
		p := "other/"
		if i%3 == 0 {
			p = "gold/"
		}
		if i%6 == 0 {
			p = "gold/hot/"
		}
		put("data", fmt.Sprintf("%s%02d", p, i), i)
	}
	put("control", "shared", 0)
	catalog := func() string {
		id := newUUIDv7()
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "data"}
		d.Entries, e = s.captureSnapshotEntries("data", "")
		must(e)
		legacy, e := encodeSnapshotDescriptor(d)
		must(e)
		s.writeSnapshotPages = false
		b, _, e := s.snapshotForm(d, legacy)
		must(e)
		if !isSnapCatalog(b) {
			t.Fatal("actual typed snapshot catalog")
		}
		must(s.publishSnapshotData(id, b))
		return id
	}
	snapA, snapB := catalog(), catalog()
	for i := range 16 {
		p := "other/"
		if i%3 == 0 {
			p = "gold/"
		}
		if i%6 == 0 {
			p = "gold/hot/"
		}
		put("data", fmt.Sprintf("%s%02d", p, i), i+60)
	}
	must(s.DeleteObject("data", "gold/hot/00"))
	pending := map[[32]byte]protNeed{}
	for i, key := range []string{"gold/hot/pending", "gold/pending", "other/pending"} {
		id, e := s.CreateMultipartUpload("data", key, "", nil)
		must(e)
		body := raw[(100+i)*65536 : (101+i)*65536]
		ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body))})
		must(e)
		_, e = s.commitPart("data", key, id, 1, ing)
		must(e)
		need := protNeed{m: 0}
		if i == 0 {
			need = protNeed{3, true}
		} else if i == 1 {
			need = protNeed{2, false}
		}
		for _, r := range ing.chunks {
			h, e := decodeHexSHA256(r.SHA256)
			must(e)
			pending[h] = need
		}
	}
	s.sealSegments()
	r, e := s.reachabilityScan(false, nil)
	must(e)
	if !r.OK() {
		t.Fatal(r.Issues)
	}
	rep, e := s.repack(&r, repackOptions{TargetBytes: 256 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
	must(e)
	if rep.PacksWritten < 2 {
		t.Fatal("actual physical geometry")
	}
	must(s.Close())
	must(protectInit(root, protInitOptions{K: 4, M: 1, SegmentCopies: true}))
	roots := []protClass{{Root: "bucket:data", M: 0}, {Root: "prefix:data/gold/", M: 2}, {Root: "prefix:data/gold/hot/", M: 3, Whole: true}, {Root: "snapshot:" + snapA, M: 4, Whole: true}, {Root: "snapshot:" + snapB, M: 2}}
	for _, c := range roots {
		_, e = protectSetClass(root, c, false)
		must(e)
	}
	s, e = OpenStore(root)
	must(e)
	cfg, e := readProtectConfig(root)
	must(e)
	mask := func(r UsageRoot) uint32 {
		var m uint32
		if r.Bucket == "data" {
			m |= 1
		} else {
			m |= 2
		}
		if r.Bucket == "data" && strings.HasPrefix(r.Key, "gold/") {
			m |= 4
		}
		if r.Bucket == "data" && strings.HasPrefix(r.Key, "gold/hot/") {
			m |= 8
		}
		if r.Kind == "snapshot" && r.ID == snapA {
			m |= 16
		}
		if r.Kind == "snapshot" && r.ID == snapB {
			m |= 32
		}
		return m
	}
	need := func(m uint32) protNeed {
		n := protNeed{m: 0}
		if m == 0 || m&2 != 0 {
			n = cfg.base()
		}
		if m&4 != 0 {
			n = n.join(protNeed{2, false})
		}
		if m&8 != 0 {
			n = n.join(protNeed{3, true})
		}
		if m&16 != 0 {
			n = n.join(protNeed{4, true})
		}
		if m&32 != 0 {
			n = n.join(protNeed{2, false})
		}
		return n
	}
	// Independent composite-name attribution, not native overlapping ownerSet.
	u := &ownerMarks{inline: func(h [32]byte) bool { _, ok := s.packLookup(h); return ok }, name: func(r UsageRoot) string {
		name := fmt.Sprintf("%02x", mask(r))
		if r.Kind == "snapshot" {
			name += ":" + r.ID
		}
		return name
	}}
	rr, e := s.reachabilityScanOpts(reachOpts{owners: u})
	must(e)
	if !rr.OK() || u.sets.over {
		t.Fatal("independent closure")
	}
	u.recs.settle(u.sets)
	u.manSets.settle(u.sets)
	st := s.packSnap()
	by := map[string]map[protNeed]int64{}
	covers := map[string]map[string]int64{}
	for _, c := range roots {
		covers[c.Root] = map[string]int64{}
	}
	records := map[[32]byte]uint32{}
	visit := func(h [32]byte, set uint32) {
		var m uint32
		for n := set; n != 0; n = u.sets.nodes[n].parent {
			var x uint32
			_, e := fmt.Sscanf(u.owners[u.sets.nodes[n].owner][:2], "%x", &x)
			must(e)
			m |= x
		}
		records[h] |= m
		loc, ok := st.lookup(h)
		if !ok || int(loc.pack) >= len(st.packs) || st.packs[loc.pack].open {
			return
		}
		id := st.packs[loc.pack].id
		if by[id] == nil {
			by[id] = map[protNeed]int64{}
		}
		by[id][need(m)] += int64(loc.stored)
		bits := []uint32{1, 4, 8, 16, 32}
		for i, b := range bits {
			if m&b != 0 {
				covers[roots[i].Root][id] += int64(loc.stored)
			}
		}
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
	for h, want := range pending {
		m, ok := records[h]
		if !ok || need(m) != want {
			t.Fatal("actual pending part class", h, m, need(m), want)
		}
	}
	cl, e := s.protClassify(cfg)
	must(e)
	if !cl.complete || len(cl.byNeed) != len(by) {
		t.Fatal("native scoped complete physical closure")
	}
	for id, want := range by {
		if !maps.Equal(cl.byNeed[id], want) {
			t.Fatal("native exact byNeed mismatch", id, cl.byNeed[id], want)
		}
		var n protNeed
		first := true
		for g := range want {
			if first {
				n = g
				first = false
			} else {
				n = n.join(g)
			}
		}
		if cl.need(cfg, id) != n {
			t.Fatal("native aggregate pack class", id)
		}
	}
	for _, c := range roots {
		if !maps.Equal(cl.roots[c.Root].packs, covers[c.Root]) {
			t.Fatal("actual scope coverage mismatch", c.Root, cl.roots[c.Root].packs, covers[c.Root])
		}
	}
	rep2, e := s.protectSync(context.Background(), 0, nil, nil)
	must(e)
	if rep2.Classes == nil || !rep2.Classes.Complete || rep2.Uncovered != 0 {
		t.Fatal("real native physical classes", rep2)
	}
	rec, e := s.protectCommitments(context.Background(), true)
	must(e)
	if !rec.Complete || len(rec.Roots) != len(roots) {
		t.Fatal("actual scope receipt")
	}
	for _, c := range rec.Roots {
		if !c.Present || !c.Met {
			t.Fatal("scope incomplete", c)
		}
		t.Logf("scope=%s parity=%d whole=%v packs=%d verified=%d loose=%d", c.Root, c.M, c.Whole, c.Packs, c.Verified, c.Loose)
	}
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual records=%d packs=%d pendingChunks=%d real same-content snapshot catalogs=2 nested prefixes=2 explicit weak root preserved", len(records), len(by), len(pending))
}
