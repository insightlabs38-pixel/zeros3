package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func cpu959() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogSnapBlocks959(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_959_ROOT")
	raw, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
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
	const keys = 4096
	key := func(i int) string { return fmt.Sprintf("family/%04d/item-%05d", i/128, i) }
	body := func(i, ep int) []byte { off := ((i%1024)*353 + ep*7919) % (len(raw) - 256); return raw[off : off+256] }
	versions := make([]int, keys)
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
		versions[i] = ep
	}
	for i := range keys {
		put(i, 0)
	}
	snaps := 0
	for _, target := range []int{4, 16} {
		for snaps < target {
			for j := 0; j < 64; j++ {
				put((j*127+snaps*59)%keys, snaps+1)
			}
			entries, e := s.captureSnapshotEntries("b", "")
			if e != nil || len(entries) != keys {
				t.Fatal("snapshot", len(entries), e)
			}
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
			if e = s.publishSnapshot(d); e != nil {
				t.Fatal(e)
			}
			snaps++
		}
		if e = s.nsConsolidate(true); e != nil {
			t.Fatal(e)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		rr, rep := graph271Mark(t, s, true, false)
		if s.graph == nil {
			t.Fatal("graph", rep.GraphMark)
		}
		full, e := s.reachabilityScan(false, nil)
		if e != nil || !full.OK() {
			t.Fatal("full native", e, full.Issues)
		}
		c, m := graph271Sets(rr)
		fc, fm := graph271Sets(full)
		if !maps.Equal(c, fc) || !maps.Equal(m, fm) {
			t.Fatal("native membership")
		}
		g := s.graph
		ids := slices.Sorted(maps.Keys(g.snaps))
		for _, blockSize := range []int{4, 8, 16, 32, 64, 128} {
			runtime.GC()
			var ma, mb runtime.MemStats
			runtime.ReadMemStats(&ma)
			at, cp := time.Now(), cpu959()
			var prev [][]graphSnapRoot
			snapshots := map[string][][]graphSnapRoot{}
			unique := map[*graphSnapRoot]int{}
			var roots, shared, blocks int
			for _, id := range ids {
				sn := g.snaps[id]
				if !sn.kept {
					t.Fatal("snapshot roots not kept")
				}
				rows := sn.roots
				v := make([][]graphSnapRoot, 0, (len(rows)+blockSize-1)/blockSize)
				for off := 0; off < len(rows); off += blockSize {
					end := min(off+blockSize, len(rows))
					part := rows[off:end]
					i := len(v)
					var b []graphSnapRoot
					if i < len(prev) && slices.Equal(prev[i], part) {
						b = prev[i]
						shared += len(part)
					} else {
						b = slices.Clone(part)
					}
					v = append(v, b)
					unique[&b[0]] = len(b)
					roots += len(b)
					blocks++
				}
				snapshots[id] = v
				prev = v
			}
			runtime.ReadMemStats(&mb)
			allocation := mb.TotalAlloc - ma.TotalAlloc
			retained := 0
			for _, n := range unique {
				retained += n
			}
			var exact int
			for _, id := range ids {
				sn := g.snaps[id]
				offset := 0
				for _, b := range snapshots[id] {
					if !slices.Equal(b, sn.roots[offset:offset+len(b)]) {
						t.Fatal("exact root tuple", id, offset)
					}
					offset += len(b)
				}
				if offset != sn.n {
					t.Fatal("root count")
				}
				exact += offset
			}
			if exact != roots {
				t.Fatal("exact total")
			}
			// Removing older container references must never invalidate a later
			// immutable shared block; GC owns its lifetime.
			for i, id := range ids {
				if i%2 == 0 {
					delete(snapshots, id)
				}
			}
			runtime.GC()
			for id, bs := range snapshots {
				off := 0
				for _, b := range bs {
					if !slices.Equal(b, g.snaps[id].roots[off:off+len(b)]) {
						t.Fatal("retained after drop", id)
					}
					off += len(b)
				}
			}
			bytes := int64(retained)*int64(unsafe.Sizeof(graphSnapRoot{})) + int64(blocks)*int64(unsafe.Sizeof([]graphSnapRoot{}))
			native := int64(roots) * int64(unsafe.Sizeof(graphSnapRoot{}))
			t.Logf("blocks959 snapshots=%d size=%d roots=%d matched=%d blocks=%d unique=%d retained=%d graph=%d nativebytes=%d blockbytes=%d alloc=%d wall=%s cpu=%s", target, blockSize, roots, shared, blocks, len(unique), retained, rep.GraphBytes, native, bytes, allocation, time.Since(at), cpu959()-cp)
		}

		for i := 0; i < keys; i += 137 {
			ent, m, e := s.headServed("b", key(i))
			if e != nil {
				t.Fatal(e)
			}
			got, e := s.readServedRange(m, 0, ent.size)
			if e != nil || sha256.Sum256(got) != sha256.Sum256(body(i, versions[i])) {
				t.Fatal("original body", i, e)
			}
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("full deep", e, v.Issues)
		}
	}
}
