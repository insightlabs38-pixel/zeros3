package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeTypedHistoryPlacement671(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_668_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	// Sparse and dense version populations. Use genuine source bytes, including shared body chunks.
	for i := 0; i < 2048; i++ {
		at := (i * 2017) % (len(raw) - 4096)
		put668(t, s, "b", fmt.Sprintf("scope/%02d", i%32), raw[at:at+4096])
	}
	id := newUUIDv7()
	summary, e := s.createHistoryCarrier("b", "scope/", id)
	if e != nil || summary.Rows != 2048 {
		t.Fatal(summary, e)
	}
	root, e := s.readSnapshot(id)
	if e != nil {
		t.Fatal(e)
	}
	m, e := s.historyCarrierManifest(root.Entries[0])
	if e != nil {
		t.Fatal(e)
	}
	keys := map[[32]byte]bool{}
	for _, c := range m.Chunks {
		sum, e := decodeHexSHA256(c.SHA256)
		if e != nil {
			t.Fatal(e)
		}
		keys[sum] = true
	}
	dir := t.TempDir()
	makeArchive := func(name string, bases *Store, id string) (string, ArchiveStats) {
		t.Helper()
		p := filepath.Join(dir, name+".tar")
		f, e := os.Create(p)
		if e != nil {
			t.Fatal(e)
		}
		st, e := writeArchive(s, bases, []archiveRoot{{Kind: "snapshot", ID: id}}, f, archiveOptions{codec: archGzip, workers: 2})
		if e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
		return p, st
	}
	path, st := makeArchive("typed", nil, id)
	v, e := verifyArchives([]string{path})
	if e != nil || len(v) != 1 || v[0].ID != st.ID {
		t.Fatal("full proof", e)
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	a, e := openArchive(f, st.ArchiveBytes, path)
	if e != nil {
		t.Fatal(e)
	}
	seen := map[int]bool{}
	var isolatedPhysical int64
	for sum := range keys {
		n, ok := a.find(&sum)
		if !ok {
			t.Fatal("missing typed metadata chunk")
		}
		b := a.blockOf(n)
		if seen[b] {
			continue
		}
		seen[b] = true
		row := a.blocks[b]
		isolatedPhysical += row.stored
		for i := int(row.first); i < int(row.first)+int(row.count); i++ {
			if i >= a.content || !keys[[32]byte(a.rec(i)[:32])] {
				t.Fatal("mixed typed metadata and body record", b, i)
			}
		}
	}
	if len(seen) == 0 || isolatedPhysical <= 0 {
		t.Fatal("missing typed metadata blocks")
	}
	// Canonical record digest is exactly the independent native verifier's plan.
	hold, baseHold := newArchivePinned(), newArchivePinned()
	defer hold.close()
	defer baseHold.close()
	p, e := planArchive(s, nil, []archiveRoot{{Kind: "snapshot", ID: id}}, false, archDiscard, 1, hold, baseHold, nil)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(p.recordList(), a.recs) {
		t.Fatal("canonical records changed")
	}
	// Reproduce the old writer's actual encoded data-block geometry over the same
	// canonical source records. This does not alter the candidate or its verifier.
	var stockSelected, stockTotal, candidateTotal int64
	var stockBlocks int
	var stockRaw []byte
	hasIndex := false
	flush := func() {
		if len(stockRaw) == 0 {
			return
		}
		block := encodeArchiveBlock(stockRaw, archGzip)
		stockTotal += block.stored
		if hasIndex {
			stockSelected += block.stored
			stockBlocks++
		}
		stockRaw = stockRaw[:0]
		hasIndex = false
	}
	var handles packHandles
	defer handles.close()
	for _, rec := range p.data {
		if len(stockRaw) > 0 && len(stockRaw)+int(rec.n) > archiveBlockBytes {
			flush()
		}
		done := s.beginRead()
		data, _, err := s.casReadOrVirtualH(rec.sum, &handles)
		stockRaw = append(stockRaw, data...)
		done()
		if err != nil || len(data) != int(rec.n) {
			t.Fatal("stock geometry native source", err)
		}
		hasIndex = hasIndex || keys[rec.sum]
	}
	flush()
	for _, b := range a.blocks {
		if int(b.first) >= a.content {
			break
		}
		candidateTotal += b.stored
	}
	if stockSelected < isolatedPhysical {
		t.Fatal("index placement increased selected-block bytes", stockSelected, isolatedPhysical)
	}
	t.Logf("native_actual_encoded_block_cost stock_selected=%d candidate_selected=%d stock_blocks=%d candidate_blocks=%d stock_content=%d candidate_content=%d", stockSelected, isolatedPhysical, stockBlocks, len(seen), stockTotal, candidateTotal)
	// Exact native carrier queries and complete original proofs on actual standalone archive.
	view, e := openBundles([]string{path}, false)
	if e != nil {
		t.Fatal(e)
	}
	defer view.Close()
	r, e := view.openHistoryCarrier(id)
	if e != nil {
		t.Fatal(e)
	}
	count := 0
	e = r.list(func(v historyCarrierRow) error { count++; return r.copyVersion(v, io.Discard) })
	r.close()
	if e != nil || count != summary.Rows {
		t.Fatal("exact original bodies", count, e)
	}
	// Ordinary snapshot with no typed root must retain the standard max-size geometry.
	ordinary := root
	ordinary.SnapshotID = newUUIDv7()
	ordinary.SourcePrefix = ""
	ordinary.Entries = ordinary.Entries[1:]
	if e = s.publishSnapshot(ordinary); e != nil {
		t.Fatal(e)
	}
	ordinaryPath, ordinaryStats := makeArchive("ordinary", nil, ordinary.SnapshotID)
	if _, e = verifyArchives([]string{ordinaryPath}); e != nil {
		t.Fatal(e)
	}
	of, e := os.Open(ordinaryPath)
	if e != nil {
		t.Fatal(e)
	}
	defer of.Close()
	oa, e := openArchive(of, ordinaryStats.ArchiveBytes, ordinaryPath)
	if e != nil {
		t.Fatal(e)
	}
	for i, b := range oa.blocks {
		if int(b.first) >= oa.content {
			break
		}
		next := int(b.first) + int(b.count)
		if next < oa.content && b.raw+int64(oa.recLen(next)) <= archiveBlockBytes {
			t.Fatal("ordinary block cut changed", i)
		}
	}
	// A subsequent typed capture with a base archive must remain a valid incremental archive.
	put668(t, s, "b", "scope/new", raw[:4096])
	next := newUUIDv7()
	if _, e = s.createHistoryCarrier("b", "scope/", next); e != nil {
		t.Fatal(e)
	}
	inc, incSt := makeArchive("incremental", view, next)
	if _, e = verifyArchives([]string{path, inc}); e != nil {
		t.Fatal("incremental native archive proof", e)
	}
	combined, e := openBundles([]string{path, inc}, false)
	if e != nil {
		t.Fatal(e)
	}
	defer combined.Close()
	rr, e := combined.openHistoryCarrier(next)
	if e != nil {
		t.Fatal(e)
	}
	defer rr.close()
	row, e := rr.find("scope/new", "")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = rr.copyVersion(row, &out); e != nil || !bytes.Equal(out.Bytes(), raw[:4096]) {
		t.Fatal("incremental exact original", e)
	}
	t.Logf("native_history_blocks rows=%d index_bytes=%d index_chunks=%d isolated_blocks=%d isolated_stored=%d full_archive=%d ordinary_archive=%d increment=%d", summary.Rows, m.TotalLength, len(keys), len(seen), isolatedPhysical, st.ArchiveBytes, ordinaryStats.ArchiveBytes, incSt.ArchiveBytes)
}
