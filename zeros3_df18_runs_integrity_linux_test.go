//go:build linux

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// df18SmallFixture is a store of n records in packs of per, with duplicate
// copies, opened canonically as the reference.
func df18SmallFixture(t *testing.T, n, per int) (string, *Store) {
	t.Helper()
	dir := t.TempDir()
	df18Fixture(t, dir, df18Spec{Records: n, PackRecords: per, DupPermille: 50, Seed: 9})
	return dir, df14Open(t, dir, "canonical")
}

// df18SameLoc checks that the run index and the native locator agree on
// whether sum is present and, when strict, name the same physical copy (pack
// file and payload offset). Otherwise the run's copy must verify on read:
// after a purge the delta can hold an older copy than the runs.
func df18SameLoc(t *testing.T, ix *df18RunIndex, s *Store, sum [32]byte, strict bool) bool {
	t.Helper()
	got, ok, err := ix.lookup(sum)
	mustOK(t, err)
	want, found := s.packLookup(sum)
	if ok != found {
		t.Fatalf("%x: run index says %v, native %v", sum[:8], ok, found)
	}
	if ok && strict && (ix.st.packs[got.pack].path != s.packSnap().packs[want.pack].path || got.off != want.off) {
		t.Fatalf("%x: run index names a different primary copy", sum[:8])
	}
	if ok && !strict {
		_, err := ix.st.readPacked(sum, got)
		mustOK(t, err)
	}
	return ok
}

func TestDF18RunsIntegrity(t *testing.T) {
	const n, per = 8192, 512
	dir, s := df18SmallFixture(t, n, per)
	defer s.Close()
	runDir := filepath.Join(t.TempDir(), "runs")
	mustOK(t, os.MkdirAll(runDir, 0755))
	df18BuildRuns(t, dir, runDir)
	format := fb06Format(t, dir).StoreFormatVersion
	exactAll := func(ix *df18RunIndex, strict bool) {
		for i := range n {
			if !df18SameLoc(t, ix, s, df18Digest(i), strict) {
				t.Fatalf("record %d absent", i)
			}
			df18SameLoc(t, ix, s, df18Digest(n+i), strict)
			near := df18Digest(i)
			near[31] ^= 1
			df18SameLoc(t, ix, s, near, strict)
		}
	}

	t.Run("exact-equivalence", func(t *testing.T) {
		ix, err := df18OpenIndex(dir, runDir, format)
		mustOK(t, err)
		defer ix.close()
		if len(ix.runs) != 1 || len(ix.delta.recs) != 0 {
			t.Fatalf("want one covering run, got %d runs and %d delta records", len(ix.runs), len(ix.delta.recs))
		}
		exactAll(ix, true)
		df18RunExact(t, ix, "integrity", []int{0, 1, n / 2, n - 1})
	})

	t.Run("readers-during-merge-and-swap", func(t *testing.T) {
		ix, err := df18OpenIndex(dir, runDir, format)
		mustOK(t, err)
		defer ix.close()
		var group sync.WaitGroup
		stop := make(chan struct{})
		for r := range 4 {
			group.Go(func() {
				for i := r; ; i = (i + 7) % n {
					select {
					case <-stop:
						return
					default:
					}
					if _, ok, err := ix.lookup(df18Digest(i)); err != nil || !ok {
						panic("acknowledged record undiscoverable during merge")
					}
				}
			})
		}
		// A merge of the published run into a new one while readers use it,
		// then publication of the new manifest; the old snapshot stays valid.
		w, err := df18Merge(filepath.Join(runDir, "again.run"), ix.runs, nil, true)
		mustOK(t, err)
		mustOK(t, df18WriteManifest(runDir, df18Manifest{Generation: 2, Runs: []string{"again.run"}}))
		close(stop)
		group.Wait()
		if w.count != ix.runs[0].count {
			t.Fatalf("merge of one run changed its row count")
		}
		nx, err := df18OpenIndex(dir, runDir, format)
		mustOK(t, err)
		defer nx.close()
		exactAll(nx, true)
	})

	t.Run("crash-before-publish", func(t *testing.T) {
		before, err := df18ReadManifest(runDir)
		mustOK(t, err)
		ix, err := df18OpenIndex(dir, runDir, format)
		mustOK(t, err)
		_, err = df18Merge(filepath.Join(runDir, "never.run"), ix.runs, nil, false)
		mustOK(t, err)
		ix.close()
		if _, err := os.Stat(filepath.Join(runDir, "never.run")); !os.IsNotExist(err) {
			t.Fatal("an unpublished merge left its target name")
		}
		after, err := df18ReadManifest(runDir)
		mustOK(t, err)
		if after.Generation != before.Generation {
			t.Fatal("an unpublished merge changed the manifest")
		}
		nx, err := df18OpenIndex(dir, runDir, format)
		mustOK(t, err)
		defer nx.close()
		exactAll(nx, true)
	})

	m, err := df18ReadManifest(runDir)
	mustOK(t, err)
	runPath := filepath.Join(runDir, m.Runs[0])
	pristine, err := os.ReadFile(runPath)
	mustOK(t, err)
	restore := func() { mustOK(t, os.WriteFile(runPath, pristine, 0644)) }

	t.Run("damaged-row-fails-closed", func(t *testing.T) {
		defer restore()
		ix, err := df18OpenIndex(dir, runDir, format)
		mustOK(t, err)
		defer ix.close()
		// Damage the row of record 5 on disk after the open: the lookup that
		// reads it must report the damage, never a location.
		target := df18Digest(5)
		r := ix.runs[0]
		b, fp := df18Bucket(&target, r.nb)
		row := -1
		for i := r.tbl[b]; i < r.tbl[b+1]; i++ {
			if r.fps[i] == fp {
				row = int(i)
				break
			}
		}
		if row < 0 {
			t.Fatal("record 5 has no fingerprint")
		}
		data := append([]byte(nil), pristine...)
		data[df18RunHeader+row*df18RowSize+40] ^= 0x40
		mustOK(t, os.WriteFile(runPath, data, 0644))
		if _, _, err := ix.lookup(target); err == nil {
			t.Fatal("a damaged row was accepted")
		}
	})

	t.Run("damaged-resident-section-falls-back", func(t *testing.T) {
		defer restore()
		data := append([]byte(nil), pristine...)
		count := int(binary.LittleEndian.Uint64(data[8:]))
		data[df18RunHeader+count*df18RowSize+9] ^= 1
		mustOK(t, os.WriteFile(runPath, data, 0644))
		ix, err := df18OpenIndex(dir, runDir, format)
		mustOK(t, err)
		defer ix.close()
		if len(ix.runs) != 0 || len(ix.delta.recs) != n {
			t.Fatalf("damaged run not replaced by the delta: %d runs, %d delta", len(ix.runs), len(ix.delta.recs))
		}
		exactAll(ix, true)
	})

	t.Run("stale-run-after-pack-removal", func(t *testing.T) {
		// A copy of the store whose first pack is gone (as after GC): the run
		// names a missing pack, so it is dropped and the delta serves.
		ix0, err := df18OpenIndex(dir, runDir, format)
		mustOK(t, err)
		victim := ix0.st.packs[0].path
		ix0.close()
		held, err := os.ReadFile(victim)
		mustOK(t, err)
		mustOK(t, os.Remove(victim))
		defer func() { mustOK(t, os.WriteFile(victim, held, 0644)) }()
		ix, err := df18OpenIndex(dir, runDir, format)
		mustOK(t, err)
		defer ix.close()
		if len(ix.runs) != 0 {
			t.Fatal("stale run was used")
		}
		info, entries, err := verifyPackFileBytes(held)
		mustOK(t, err)
		_ = info
		inVictim := map[[32]byte]bool{}
		for _, e := range entries {
			inVictim[e.sha] = true
		}
		for i := range n {
			_, ok, err := ix.lookup(df18Digest(i))
			mustOK(t, err)
			if !ok && !inVictim[df18Digest(i)] {
				t.Fatalf("record %d lost with an unrelated pack", i)
			}
		}
	})

	t.Run("purge-merge", func(t *testing.T) {
		ix, err := df18OpenIndex(dir, runDir, format)
		mustOK(t, err)
		defer ix.close()
		drop := ix.runs[0].packs[1]
		w, err := df18Merge(filepath.Join(runDir, "purged.run"), ix.runs, func(p df18PackName) bool { return p != drop }, true)
		mustOK(t, err)
		mustOK(t, df18WriteManifest(runDir, df18Manifest{Generation: 9, Runs: []string{"purged.run"}}))
		nx, err := df18OpenIndex(dir, runDir, format)
		mustOK(t, err)
		defer nx.close()
		if w.count >= ix.runs[0].count {
			t.Fatal("purge kept every row")
		}
		// The purged pack is still on disk but no longer covered by a run, so
		// the open indexes it into the delta: nothing is lost.
		if len(nx.delta.recs) == 0 {
			t.Fatal("uncovered pack not loaded into the delta")
		}
		exactAll(nx, false)
		mustOK(t, df18WriteManifest(runDir, m))
	})
}

// verifyPackFileBytes validates a pack held in memory (a removed file).
func verifyPackFileBytes(data []byte) (packInfo, []packEntry, error) {
	f, err := os.CreateTemp("", "df18-pack-*")
	if err != nil {
		return packInfo{}, nil, err
	}
	defer os.Remove(f.Name())
	f.Write(data)
	f.Close()
	return verifyPackFile(f.Name())
}

// TestDF18RunsHostilePrefixes builds a run whose digests share their leading
// 64 bits (every fingerprint equal, one crowded bucket): lookups stay exact
// and a member's near-miss reads candidate rows but is rejected by the full
// comparison.
func TestDF18RunsHostilePrefixes(t *testing.T) {
	dir := t.TempDir()
	const n = 512
	recs := make([]locRec, n)
	for i := range recs {
		recs[i].sum = sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(i)))
		copy(recs[i].sum[:8], "HOSTILE!")
		recs[i].offLo = uint32(i)
		recs[i].lc = 8
	}
	recs = append(recs, locRec{sum: [32]byte{0xff}, lc: 8})
	ix := buildLocIndex(recs, func(*locRec, *locRec) { t.Fatal("clash") })
	w, err := df18NewRunWriter(filepath.Join(dir, "h.run"), len(ix.recs))
	mustOK(t, err)
	for i := range ix.recs {
		mustOK(t, w.add(&ix.recs[i]))
	}
	mustOK(t, w.finish([]df18PackName{{tierHot, "x.pack"}}, true))
	r, err := df18OpenRun(filepath.Join(dir, "h.run"))
	mustOK(t, err)
	defer r.f.Close()
	r.bind = []uint32{0}
	for i := range ix.recs {
		got, err := r.find(&ix.recs[i].sum, nil)
		mustOK(t, err)
		if len(got) != 1 || got[0].off() != ix.recs[i].off() {
			t.Fatalf("hostile record %d not found exactly", i)
		}
		near := ix.recs[i].sum
		near[31] ^= 1
		if got, _ := r.find(&near, nil); len(got) != 0 {
			t.Fatal("near-miss accepted")
		}
	}
	// Every fingerprint is equal, so each hostile query reads all n rows: the
	// cost a crafted bucket imposes is bounded and visible, never a wrong answer.
	if per := r.rowsRead.Load() / int64(2*len(ix.recs)); per < n/2 {
		t.Fatalf("expected crowded-bucket reads, got %d per lookup", per)
	}
}
