package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
	"unsafe"
)

func epochStats870(t *testing.T, s *Store, i int) {
	st := s.packSnap()
	gone := 0
	var gonePathBytes, livePathBytes int64
	for j, p := range st.packs {
		if st.isGone(uint32(j)) {
			gone++
			gonePathBytes += int64(len(p.path) + len(p.id))
		} else {
			livePathBytes += int64(len(p.path) + len(p.id))
		}
	}
	pc, rc, pb := s.packTotals()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	t.Logf("epoch870 step=%d slots=%d cap=%d gone=%d gone_strings=%d live_strings=%d nominal_slot_bytes=%d live_sealed=%d live_records=%d live_pack_bytes=%d locator_levels=%d bitmap_bytes=%d heap=%d", i, len(st.packs), cap(st.packs), gone, gonePathBytes, livePathBytes, cap(st.packs)*int(unsafe.Sizeof(packInfo{})), pc, rc, pb, len(st.levels), len(st.gone)*8, m.HeapAlloc)
}
func TestBacklogPackEpochs870(t *testing.T) {
	work := os.Getenv("ZEROS3_BACKLOG_870_ROOT")
	source, e := os.ReadFile(filepath.Join(work, "elf116-corpus", "rg-14.1.1.elf"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := openStoreWith(dir, true, true, true)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	must(s.CreateBucket("b"))
	put := func(k string, b []byte) {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		must(e)
	}
	anchor := source[:32<<10]
	put("anchor", anchor)
	s.sealSegments()
	prev := map[string][]byte{}
	var retired int
	var gross int64
	for i := 0; i < 128; i++ {
		current := map[string][]byte{}
		for j := 0; j < 8; j++ {
			k := fmt.Sprintf("epoch-%03d-%d", i, j)
			at := (i*104729 + j*7919) % (len(source) - 8192)
			b := source[at : at+8192]
			put(k, b)
			current[k] = b
		}
		s.sealSegments()
		for k := range prev {
			must(s.DeleteObject("b", k))
		}
		zero := 0
		pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
		must(e)
		must(s.ApplyHistoryPrune(&pr))
		o := defaultMaintOptions()
		o.Repack = false
		o.RecompressRaw = false
		o.MaxSourcePacks = 0
		o.Wait = 3 * time.Second
		r, e := s.maintainOnline(context.Background(), o)
		must(e)
		retired += r.PacksRetired
		gross += r.PackBytesReclaimed
		prev = current
		if i == 0 || i == 31 || i == 63 || i == 127 {
			epochStats870(t, s, i+1)
			t.Logf("retirement870 step=%d retired=%d gross=%d", i+1, retired, gross)
		}
	}
	if retired < 32 {
		t.Fatal("insufficient actual retirement epochs", retired)
	}
	prev["anchor"] = anchor
	verify := func() {
		for k, w := range prev {
			_, sm, e := s.headServed("b", k)
			must(e)
			b, e := s.readServedRange(sm, 0, int64(len(w)))
			if e != nil || !bytes.Equal(b, w) {
				t.Fatal("exact current source", k, e)
			}
		}
		deep, e := s.Verify(true)
		if e != nil || !deep.OK() {
			t.Fatal("native deep", e, deep.Issues)
		}
	}
	// Ordinary reloadPacks seals active segment before rebuilding. Quiesce and seal
	// before capturing the comparison baseline so both see the same physical set.
	s.sealSegments()
	verify()
	old := s.packSnap()
	oldSlots := len(old.packs)
	gone := 0
	for i := range old.packs {
		if old.isGone(uint32(i)) {
			gone++
		}
	}
	if gone < 32 {
		t.Fatal("insufficient retained gone slots", oldSlots, gone)
	}
	pc, rc, pb := s.packTotals()
	rr, e := s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal("native current reachability", rr.Issues)
	}
	sums := append(slices.Clone(rr.tbl.keys), rr.manTbl.keys...)
	locationSet := func(st *packState, sum [32]byte) []string {
		var out []string
		for _, loc := range st.appendLocs(nil, sum) {
			p := st.packs[loc.pack]
			out = append(out, fmt.Sprintf("%s/%d/%d/%d/%d", p.path, loc.off, loc.stored, loc.logical, loc.codec))
		}
		slices.Sort(out)
		return out
	}
	prior := make([][]string, len(sums))
	for i, sum := range sums {
		prior[i] = locationSet(old, sum)
	}
	// All these current digests are tracked separately from stale pack ids; compare logical physical totals.
	start := time.Now()
	must(s.reloadPacks())
	elapsed := time.Since(start)
	nPC, nRC, nPB := s.packTotals()
	if pc != nPC || rc != nRC || pb != nPB {
		t.Fatal("physical totals changed", pc, nPC, rc, nRC, pb, nPB)
	}
	t.Logf("reload870 elapsed=%s old_slots=%d new_slots=%d old_gone=%d current_digests=%d", elapsed, oldSlots, len(s.packSnap().packs), gone, len(sums))
	for i, sum := range sums {
		if !slices.Equal(prior[i], locationSet(s.packSnap(), sum)) {
			t.Fatal("exact native live location set", i)
		}
	}
	for i := range old.packs {
		_ = old.isGone(uint32(i))
	}
	runtime.KeepAlive(old)
	old = nil
	epochStats870(t, s, 129)
	verify()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	verify()
}
