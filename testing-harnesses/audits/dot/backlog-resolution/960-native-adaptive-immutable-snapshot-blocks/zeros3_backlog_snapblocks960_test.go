package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func checkBlocks960(t *testing.T, g *liveGraph) {
	t.Helper()
	refs := map[*graphSnapBlock]int{}
	var rootN int
	var estimate int64
	for _, gs := range g.snaps {
		if !gs.kept {
			if gs.rootCount() != 0 {
				t.Fatal("unkept count")
			}
			continue
		}
		rootN += gs.rootCount()
		if gs.blocks == nil {
			if len(gs.roots) != gs.n {
				t.Fatal("flat count")
			}
			estimate += int64(cap(gs.roots)) * graphSnapTupleBytes
		} else {
			if gs.roots != nil {
				t.Fatal("compact snapshot retains old array")
			}
			estimate += int64(cap(gs.blocks)) * 8
			var count int
			for _, b := range gs.blocks {
				refs[b]++
				count += len(b.rows)
			}
			if count != gs.n {
				t.Fatal("block count")
			}
		}
	}
	for b, n := range refs {
		if n != b.refs {
			t.Fatal("native immutable block membership", n, b.refs)
		}
		estimate += int64(cap(b.rows))*graphSnapTupleBytes + 32
	}
	if rootN != g.sroots || estimate != g.snapRootBytes || estimate < 0 {
		t.Fatal("accounting", rootN, g.sroots, estimate, g.snapRootBytes)
	}
}
func TestBacklogGraphSnapBlock960State(t *testing.T) {
	g := newLiveGraph(0)
	defer g.release()
	var original []graphSnapRoot
	for i := range 128 {
		var r graphSnapRoot
		r.sha = sha256.Sum256([]byte(fmt.Sprint(i)))
		r.odd = fmt.Sprintf("odd-root-%d", i)
		r.t = tierWarm
		original = append(original, r)
	}
	mk := func(rows []graphSnapRoot) graphSnap {
		return graphSnap{n: len(rows), kept: true, roots: slices.Clone(rows)}
	}
	g.installSnap("a", mk(original))
	if g.snaps["a"].blocks != nil {
		t.Fatal("one snapshot should stay flat")
	}
	edited := slices.Clone(original)
	edited[5].t = tierHot
	edited[16].odd = "other"
	g.installSnap("b", mk(edited))
	checkBlocks960(t, g)
	if g.snaps["a"].blocks == nil || g.snaps["b"].blocks == nil || g.snaps["a"].blocks[0] == g.snaps["b"].blocks[0] || g.snaps["a"].blocks[1] != g.snaps["b"].blocks[1] || g.snaps["a"].blocks[2] == g.snaps["b"].blocks[2] {
		t.Fatal("exact tier/UUID sharing")
	}
	g.dropSnap("a")
	checkBlocks960(t, g)
	var got []graphSnapRoot
	gs := g.snaps["b"]
	gs.eachRoot(func(r *graphSnapRoot) { got = append(got, *r) })
	if !slices.Equal(got, edited) {
		t.Fatal("deleted anchor retained tuple")
	}
	var dense []graphSnapRoot
	for i := range 128 {
		dense = append(dense, graphSnapRoot{sha: sha256.Sum256([]byte(fmt.Sprintf("unrelated%d", i))), odd: fmt.Sprintf("new-%d", i)})
	}
	g.installSnap("c", mk(dense))
	if g.snaps["c"].blocks != nil {
		t.Fatal("unrelated arrays should stay flat")
	}
	checkBlocks960(t, g)
	g.dropSnap("c")
	g.dropSnap("b")
	checkBlocks960(t, g)
	if g.snapRootBytes != 0 || g.sroots != 0 {
		t.Fatal("all released")
	}
}
func TestBacklogGraphSnapBlock960(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_960_ROOT")
	raw, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	for _, dense := range []bool{false, true} {
		t.Run(fmt.Sprint(dense), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			s.setRepMode(repModeOff)
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			if e = s.enableSnapshotPages(); e != nil {
				t.Fatal(e)
			}
			keys, iterations := 4096, 12
			if dense {
				keys, iterations = 1024, 4
			}
			if os.Getenv("ZEROS3_960_RACE_SMALL") != "" {
				keys, iterations = 1024, 6
				if dense {
					keys, iterations = 256, 3
				}
			}
			key := func(i int) string { return fmt.Sprintf("family/%04d/item-%05d", i/128, i) }
			body := func(i, ep int) []byte { off := ((i%1024)*353 + ep*7919) % (len(raw) - 256); return raw[off : off+256] }
			version := make([]int, keys)
			put := func(i, ep int) {
				b := body(i, ep)
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				version[i] = ep
			}
			for i := 0; i < keys; i++ {
				put(i, 0)
			}
			var ids []string
			snap := func() {
				es, e := s.captureSnapshotEntries("b", "")
				if e != nil || len(es) != keys {
					t.Fatal(e, len(es))
				}
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: es}
				if e = s.publishSnapshot(d); e != nil {
					t.Fatal(e)
				}
				ids = append(ids, d.SnapshotID)
			}
			check := func(mode string, reuse bool) {
				at := time.Now()
				rr, rep := graph271Mark(t, s, reuse, false)
				elapsed := time.Since(at)
				if s.graph == nil {
					t.Fatal("native graph", rep.GraphMark)
				}
				g := s.graph
				checkBlocks960(t, g)
				full, e := s.reachabilityScan(false, nil)
				if e != nil || !full.OK() {
					t.Fatal(e, full.Issues)
				}
				c, m := graph271Sets(rr)
				fc, fm := graph271Sets(full)
				if !maps.Equal(c, fc) || !maps.Equal(m, fm) {
					t.Fatal("exact graph set")
				}
				ss, issues := s.scanSnapshots()
				if len(issues) > 0 {
					t.Fatal(issues)
				}
				for _, sn := range ss {
					gs, ok := g.snaps[sn.SnapshotID]
					if !ok || !gs.kept {
						t.Fatal("snapshot missing")
					}
					var n int
					gs.eachRoot(func(r *graphSnapRoot) {
						row := sn.Entries[n]
						sum, e := decodeHexSHA256(row.ManifestSHA256)
						if e != nil || sum != r.sha || row.ManifestUUID != r.id() {
							t.Fatal("exact graph root tuple", sn.SnapshotID, n, e)
						}
						n++
					})
					if n != len(sn.Entries) {
						t.Fatal("complete roots")
					}
				}
				var compact int
				for _, gs := range g.snaps {
					if gs.blocks != nil {
						compact++
					}
				}
				t.Logf("native960 dense=%t stage=%s mark=%q snapshots=%d compact=%d roots=%d estimate=%d flatbytes=%d graph=%d wall=%s", dense, mode, rep.GraphMark, len(g.snaps), compact, g.sroots, g.snapRootBytes, int64(g.sroots)*graphSnapTupleBytes, rep.GraphBytes, elapsed)
				if dense && compact != 0 {
					t.Fatal("dense control should stay flat")
				}
			}
			for ep := 0; ep < iterations; ep++ {
				if ep > 0 {
					if dense {
						for i := 0; i < keys; i++ {
							put(i, ep)
						}
					} else {
						for j := 0; j < 64; j++ {
							put((j*127+ep*59)%keys, ep)
						}
					}
				}
				snap()
				if ep == 0 || ep == iterations-1 {
					if e = s.nsConsolidate(true); e != nil {
						t.Fatal(e)
					}
					check(fmt.Sprintf("snap%d", ep+1), true)
				}
			}
			// Rebuild from a fresh store, then remove both shared anchors and newer
			// snapshots, add another snapshot and compare a fresh full audit.
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			check("reopen", true)
			if !dense && s.graph.snapRootBytes >= int64(s.graph.sroots)*graphSnapTupleBytes*3/4 {
				t.Fatal("substantial native memory expected")
			}
			for _, index := range []int{0, len(ids) / 2, len(ids) - 1} {
				if e = s.deleteSnapshot(ids[index]); e != nil {
					t.Fatal(e)
				}
				check("drop", true)
			}
			snap()
			check("add", true)
			check("full-audit", false)
			for i := 0; i < keys; i += 73 {
				ent, m, e := s.headServed("b", key(i))
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, ent.size)
				if e != nil || sha256.Sum256(got) != sha256.Sum256(body(i, version[i])) {
					t.Fatal("original body", i, e)
				}
			}
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("native deep", e, vr.Issues)
			}
		})
	}
}
