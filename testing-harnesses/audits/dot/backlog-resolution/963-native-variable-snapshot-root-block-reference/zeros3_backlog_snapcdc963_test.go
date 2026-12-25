package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func token963(r graphSnapRoot) uint64 {
	return dwDcore_mix64(binary.LittleEndian.Uint64(r.sha[:8]) ^ binary.LittleEndian.Uint64(r.uuid[:8]) ^ uint64(r.t))
}
func split963(rows []graphSnapRoot, avg int, cdc bool) [][]graphSnapRoot {
	var out [][]graphSnapRoot
	for off := 0; off < len(rows); {
		end := min(off+avg, len(rows))
		if cdc {
			var h uint64
			end = off
			for end < min(off+avg*4, len(rows)) {
				h = h<<1 + token963(rows[end])
				end++
				if end-off >= avg/2 && h&uint64(avg-1) == 0 {
					break
				}
			}
		}
		out = append(out, rows[off:end])
		off = end
	}
	return out
}
func hash963(rows []graphSnapRoot) [32]byte {
	h := sha256.New()
	var x [8]byte
	for _, r := range rows {
		h.Write(r.sha[:])
		h.Write(r.uuid[:])
		binary.LittleEndian.PutUint64(x[:], uint64(len(r.odd)))
		h.Write(x[:])
		h.Write([]byte(r.odd))
		binary.LittleEndian.PutUint64(x[:], uint64(r.t))
		h.Write(x[:])
	}
	return [32]byte(h.Sum(nil))
}
func TestBacklogSnapCDC963(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_963_ROOT")
	raw, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if e = s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	key := func(id int) string { return fmt.Sprintf("family/%04d/obj-%05d", id/256, id) }
	body := func(id, ep int) []byte {
		off := ((id%1024)*353 + ep*7919) % (len(raw) - 256)
		return raw[off : off+256]
	}
	live := map[int]int{}
	put := func(id, ep int) {
		b := body(id, ep)
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key(id), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		live[id] = ep
	}
	for i := 0; i < 4096; i++ {
		put(2*i, 0)
	}
	for ep := 0; ep < 16; ep++ {
		if ep > 0 {
			ids := slices.Sorted(maps.Keys(live))
			for j := 0; j < 32; j++ {
				id := ids[(j*127+ep*31)%len(ids)]
				if _, ok := live[id]; !ok {
					continue
				}
				if e = s.DeleteObject("b", key(id)); e != nil {
					t.Fatal(e)
				}
				delete(live, id)
			}
			add := 48
			if ep%2 == 0 {
				add = 16
			}
			for j := 0; j < add; j++ {
				id := 2*((j*83+ep*79)%4096) + 1
				put(id, ep)
			}
			ids = slices.Sorted(maps.Keys(live))
			for j := 0; j < 32; j++ {
				put(ids[(j*109+ep*31)%len(ids)], ep)
			}
		}
		es, e := s.captureSnapshotEntries("b", "")
		if e != nil || len(es) != len(live) {
			t.Fatal("snapshot census", ep, len(es), len(live), e)
		}
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: es}
		if e = s.publishSnapshot(d); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	rr, _ := graph271Mark(t, s, true, false)
	full, e := s.reachabilityScan(false, nil)
	if e != nil || !full.OK() {
		t.Fatal("native scan", e, full.Issues)
	}
	c, m := graph271Sets(rr)
	fc, fm := graph271Sets(full)
	if !maps.Equal(c, fc) || !maps.Equal(m, fm) {
		t.Fatal("native graph exact")
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native deep", e, vr.Issues)
	}
	for j, id := range slices.Sorted(maps.Keys(live)) {
		if j%53 != 0 {
			continue
		}
		ent, sm, e := s.headServed("b", key(id))
		if e != nil {
			t.Fatal(e)
		}
		v, e := s.readServedRange(sm, 0, ent.size)
		if e != nil || sha256.Sum256(v) != sha256.Sum256(body(id, live[id])) {
			t.Fatal("original body", id, e)
		}
	}
	g := s.graph
	if g == nil {
		t.Fatal("graph")
	}
	ids := slices.Sorted(maps.Keys(g.snaps))
	var counts []int
	uniq := map[graphSnapRoot]bool{}
	for _, id := range ids {
		sn := g.snaps[id]
		if !sn.kept {
			t.Fatal("snapshot retained")
		}
		counts = append(counts, len(sn.roots))
		for _, r := range sn.roots {
			uniq[r] = true
		}
	}
	t.Logf("churn963 snapshots=%d rootcounts=%v roots=%d distincttuples=%d nativegraph=%d", len(ids), counts, g.sroots, len(uniq), g.bytes())
	for _, cfg := range []struct {
		avg int
		cdc bool
	}{{8, false}, {4, true}, {8, true}, {16, true}, {32, true}} {
		runtime.GC()
		var ma, mb runtime.MemStats
		runtime.ReadMemStats(&ma)
		at := time.Now()
		prev := map[[32]byte][][]graphSnapRoot{}
		all := map[string][][]graphSnapRoot{}
		unique := map[*graphSnapRoot]int{}
		var roots, blocks, shared int
		for _, id := range ids {
			sn := g.snaps[id]
			parts := split963(sn.roots, cfg.avg, cfg.cdc)
			next := map[[32]byte][][]graphSnapRoot{}
			v := make([][]graphSnapRoot, 0, len(parts))
			for i, part := range parts {
				sum := hash963(part)
				var b []graphSnapRoot
				if cfg.cdc {
					for _, old := range prev[sum] {
						if slices.Equal(part, old) {
							b = old
							break
						}
					}
				} else {
					// Fixed-alignment control only checks the preceding vector position
					// and same size, mirroring conservative native 960 admission geometry.
					if len(all) > 0 {
						prior := all[ids[len(all)-1]]
						if i < len(prior) && len(sn.roots) == g.snaps[ids[len(all)-1]].n && slices.Equal(part, prior[i]) {
							b = prior[i]
						}
					}
				}
				if b == nil {
					b = slices.Clone(part)
				} else {
					shared += len(part)
				}
				unique[&b[0]] = len(b)
				roots += len(b)
				blocks++
				v = append(v, b)
				next[sum] = append(next[sum], b)
			}
			all[id] = v
			prev = next
		}
		runtime.ReadMemStats(&mb)
		allocation := mb.TotalAlloc - ma.TotalAlloc
		build := time.Since(at)
		var retained int
		for _, n := range unique {
			retained += n
		}
		for _, id := range ids {
			sn := g.snaps[id]
			off := 0
			for _, b := range all[id] {
				if !slices.Equal(b, sn.roots[off:off+len(b)]) {
					t.Fatal("exact root block", id, off)
				}
				off += len(b)
			}
			if off != sn.n {
				t.Fatal("exact size", id)
			}
		}
		native := int64(roots) * 72
		structural := int64(retained)*72 + int64(blocks)*8 + int64(len(unique))*32
		t.Logf("split963 cdc=%t avg=%d roots=%d shared=%d blocks=%d unique=%d retained=%d native=%d structural=%d alloc=%d build=%s", cfg.cdc, cfg.avg, roots, shared, blocks, len(unique), retained, native, structural, allocation, build)
	}
}
