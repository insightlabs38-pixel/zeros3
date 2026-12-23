package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"testing"
	"time"
)

type ord138Usage struct{ records, stored, logical, manRecords, manLogical int64 }

func ord138Mark(t *testing.T, s *Store, phase string) {
	t.Helper()
	at, cpu := time.Now(), heat93CPU()
	rr, e := s.reachabilityScan(false, nil)
	if e != nil || !rr.OK() || rr.tbl == nil || rr.manTbl == nil {
		t.Fatalf("native healthy mark %v", e)
	}
	markCPU := heat93CPU() - cpu
	markWall := time.Since(at)
	st := s.packSnap()
	live := rr.liveSet()
	at, cpu = time.Now(), heat93CPU()
	chunks, manifests := ord130SlotNew(st), ord130SlotNew(st)
	for i, id := range rr.tbl.keys {
		chunks.put(id, rr.tbl.lens[i])
	}
	for i, id := range rr.manTbl.keys {
		manifests.put(id, rr.manTbl.lens[i])
	}
	slotCPU := heat93CPU() - cpu
	slotWall := time.Since(at)
	has := func(id [32]byte) bool { return chunks.has(id) || manifests.has(id) }
	for _, id := range rr.tbl.keys {
		if !chunks.has(id) || !has(id) {
			t.Fatal("native live chunk false negative")
		}
	}
	for _, id := range rr.manTbl.keys {
		if !manifests.has(id) || !has(id) {
			t.Fatal("native live manifest false negative")
		}
	}
	for i := 0; i < 4096; i++ {
		id := sha256.Sum256(binary.LittleEndian.AppendUint64([]byte("native mark independent miss"), uint64(i)))
		if has(id) != live.has(id) || manifests.has(id) != live.hasManifest(id) {
			t.Fatal("native negative mismatch")
		}
	}
	at, cpu = time.Now(), heat93CPU()
	stock := make([]ord138Usage, len(st.packs))
	for sum, loc := range st.primaries() {
		if st.packs[loc.pack].open || isPackDict(loc.codec) {
			continue
		}
		if live.has(*sum) {
			u := &stock[loc.pack]
			u.records++
			u.stored += int64(loc.stored)
			u.logical += int64(loc.logical)
			if live.hasManifest(*sum) {
				u.manRecords++
				u.manLogical += int64(loc.logical)
			}
		}
	}
	stockSweep := heat93CPU() - cpu
	at, cpu = time.Now(), heat93CPU()
	alt := make([]ord138Usage, len(st.packs))
	var dead int
	for sum, loc := range st.primaries() {
		if st.packs[loc.pack].open || isPackDict(loc.codec) {
			continue
		}
		if has(*sum) {
			u := &alt[loc.pack]
			u.records++
			u.stored += int64(loc.stored)
			u.logical += int64(loc.logical)
			if manifests.has(*sum) {
				u.manRecords++
				u.manLogical += int64(loc.logical)
			}
		} else {
			dead++
		}
	}
	altSweep := heat93CPU() - cpu
	native := s.packUsagesLive(live)
	for i, u := range alt {
		if u != stock[i] {
			t.Fatal("exact native per-pack counts differ")
		}
	}
	for _, u := range native {
		z := alt[u.idx]
		if !st.packs[u.idx].open && (z.records != int64(u.LiveRecords) || z.stored != u.LiveBytes || z.logical != u.LiveLogicalBytes || z.manRecords != int64(u.LiveManifestRecords) || z.manLogical != u.LiveManifestLogicalBytes) {
			t.Fatal("counts differ from native usage report")
		}
	}
	t.Logf("phase=%s current=%d history=%d snapshot=%d chunk_keys=%d manifest_keys=%d packs=%d dead_primary=%d native_mark_bytes=%d slot_bytes=%d chunk_fallback=%d manifest_fallback=%d native_mark_CPU=%s mark_wall=%s alternate_build_CPU=%s alt_wall=%s stock_sweep_CPU=%s slot_sweep_CPU=%s", phase, rr.CurrentRootCount, rr.HistoricalRootCount, rr.SnapshotRootCount, len(rr.tbl.keys), len(rr.manTbl.keys), len(st.packs), dead, ord130DigestBytes(rr.tbl)+ord130DigestBytes(rr.manTbl), chunks.bytes()+manifests.bytes(), chunks.fallback.len(), manifests.fallback.len(), markCPU, markWall, slotCPU, slotWall, stockSweep, altSweep)
}
func TestBacklogOrdinal138(t *testing.T) {
	b, e := os.ReadFile(os.Getenv("ZEROS3_HISTORY125_BASE"))
	if e != nil || len(b) < 24<<20 {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	put := func(key string, q []byte) {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(q), true, ingestOptions{size: int64(len(q)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key, ing, "application/json", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	key := func(i int) string {
		p := "free"
		if i%3 == 0 {
			p = "snap"
		}
		return fmt.Sprintf("%s/%05d.json", p, i)
	}
	for i := 0; i < 7000; i++ {
		off := i * 2048
		n := 768 + int(b[off])
		put(key(i), b[off:off+n])
	}
	s.sealSegments()
	entries, e := s.captureSnapshotEntries("b", "snap")
	if e != nil || len(entries) < 2000 {
		t.Fatalf("snapshot rows=%d error=%v", len(entries), e)
	}
	if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "snap", Entries: entries}); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 7000; i++ {
		k := key(i)
		if i%4 == 0 {
			off := (20 << 20) + i*1024
			n := 768 + int(b[off])
			put(k, b[off:off+n])
		}
		if i%9 == 0 {
			if e = s.DeleteObject("b", k); e != nil {
				t.Fatal(e)
			}
		}
	}
	zero := 0
	plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Prefix: "free/", KeepLast: &zero})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.ApplyHistoryPrune(&plan); e != nil {
		t.Fatal(e)
	}
	s.sealSegments()
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	ord138Mark(t, s, "after-native-prune")
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	heat93Verify(t, s)
	ord138Mark(t, s, "reopen")
}
