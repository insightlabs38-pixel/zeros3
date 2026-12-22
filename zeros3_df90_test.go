package main

// DF90: bundle import staged into packs with the bundle's verified codings,
// and parallel export that carries verified stored DEFLATE records. These are
// the production-layout twins of the bundle tests pinned to the loose layout
// (their reasons name the twin) plus the export failure and reuse checks.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// df90PackCensus counts the live packs of every tier and their chunk records.
func df90PackCensus(t *testing.T, dir string) (packs, records int) {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	st := s.packSnap()
	for i, p := range st.packs {
		if !st.isGone(uint32(i)) {
			packs++
			records += p.records - p.dicts
		}
	}
	return
}

// df90PackedOnly fails unless every digest is held by a readable pack record
// and has no loose copy.
func df90PackedOnly(t *testing.T, dir string, sums [][32]byte) {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, sum := range sums {
		if _, ok := s.packLookup(sum); !ok {
			t.Fatalf("chunk %x is not packed", sum[:6])
		}
		h := hex.EncodeToString(sum[:])
		if _, err := os.Stat(filepath.Join(dir, "chunks", h[:2], h[2:4], h)); err == nil {
			t.Fatalf("chunk %x has a loose copy beside its pack record", sum[:6])
		}
		if _, err := s.casRead(sum); err != nil {
			t.Fatalf("chunk %x: %v", sum[:6], err)
		}
	}
}

func df90Sums(t *testing.T, dir, bucket, key string) [][32]byte {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	return manifestSums(t, s, bucket, key)
}

// df90SegmentLevelStore returns an empty store already at the segment format
// level, as any store that has taken small writes is: imports into it store
// small manifests as inline records.
func df90SegmentLevelStore(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.ensureSegFormat(); err != nil {
		t.Fatal(err)
	}
	return dir
}

// df90CompressedLevelStore is an empty store already at the compressed-pack
// format level, where an import may publish packs (it never raises the level).
func df90CompressedLevelStore(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.ensureStoreFormat(storeFormatVersionCompressed); err != nil {
		t.Fatal(err)
	}
	return dir
}

// ---- import ----------------------------------------------------------------

func TestDF90ImportPacksOnlyMissingContent(t *testing.T) {
	g1CDCSpecific(t, "revive")
	useProductionLayout(t)
	bodies := map[string][]byte{}
	for i := 0; i < 5; i++ {
		bodies[fmt.Sprintf("o%d", i)] = genRandomBytes(int64(300+i), 250_000)
	}
	src, snap := bundleFixture(t, bodies)
	path, ex := bundleExportT(t, src, snap, true)

	dst := t.TempDir()
	put := func(keys ...string) {
		s, err := OpenStore(dst)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		s.CreateBucket("pre")
		for _, k := range keys {
			if _, err := s.PutObject("pre", k, bodies[k], "x/y", nil); err != nil {
				t.Fatal(err)
			}
		}
	}
	put("o0")
	tierCompactTo(t, dst, tierWarm)
	put("o1")
	tierCompactTo(t, dst, tierCold)
	put("o2")
	tierCompactTo(t, dst, tierHot)
	put("o3")
	looseBefore := casLooseChunks(t, dst)
	packsBefore, recordsBefore := df90PackCensus(t, dst)
	missing := df90Sums(t, src, "b", "o4")

	res := bundleImportT(t, dst, path)
	want := int64(len(missing))
	if res.ChunksImported != want || res.ChunksReused != ex.UniqueChunks-want {
		t.Fatalf("imported %d reused %d, want imported %d of %d: %+v", res.ChunksImported, res.ChunksReused, want, ex.UniqueChunks, res)
	}
	if got := casLooseChunks(t, dst); !maps.Equal(got, looseBefore) {
		t.Fatalf("import changed the loose chunks: %d -> %d", len(looseBefore), len(got))
	}
	packs, records := df90PackCensus(t, dst)
	if packs != packsBefore+1 || int64(records) != int64(recordsBefore)+want {
		t.Fatalf("packs %d->%d records %d->%d, want one new pack of exactly the %d missing chunks", packsBefore, packs, recordsBefore, records, want)
	}
	df90PackedOnly(t, dst, missing)
	bundleRestoreCheck(t, dst, snap, bodies)
}

// TestDF90ImportPublishesPacks: a bundle whose payload reaches the direct
// pack size stages its new chunks into packs, carrying each record's verified
// coding (no loose files, no recompression); a small one stays loose.
func TestDF90ImportPublishesPacks(t *testing.T) {
	useProductionLayout(t)
	t.Run("full", func(t *testing.T) {
		text := bytes.Repeat([]byte("zeros3 bundle pack import keeps the stored coding\n"), 200_000)
		bodies := map[string][]byte{"big": genRandomBytes(500, 12<<20), "text": text}
		src, snap := bundleFixture(t, bodies)
		path, ex := bundleExportT(t, src, snap, true)
		if ex.CompressedRecords == 0 || ex.UniqueChunks < 100 {
			t.Fatalf("fixture: %+v", ex)
		}
		dst := df90SegmentLevelStore(t)
		c := countCASHooks(t, nil)
		res := bundleImportT(t, dst, path)
		testHook = nil
		if res.ChunksImported != ex.UniqueChunks {
			t.Fatalf("import = %+v", res)
		}
		if n := c.count(hookCASAfterFlush); n != 0 {
			t.Fatalf("%d loose flushes", n)
		}
		if n := c.count(hookPackPublished); n == 0 || int64(n)*8 > ex.UniqueChunks {
			t.Fatalf("%d chunks were published in %d packs", ex.UniqueChunks, n)
		}
		if got := casLooseChunks(t, dst); len(got) != 0 {
			t.Fatalf("%d loose chunks", len(got))
		}
		_, records := df90PackCensus(t, dst)
		if int64(records) != ex.UniqueChunks {
			t.Fatalf("pack records %d, want %d", records, ex.UniqueChunks)
		}
		// The packs hold the bundle's codings: their payload is the bundle's
		// stored payload, well below the logical size of the compressible text.
		var packBytes int64
		for _, tr := range []tier{tierHot, tierWarm, tierCold} {
			ents, _ := os.ReadDir(tierPackDir(dst, tr))
			for _, e := range ents {
				if isPackFileName(e.Name()) {
					fi, _ := e.Info()
					packBytes += fi.Size()
				}
			}
		}
		if ents, _ := os.ReadDir(filepath.Join(dst, "manifests")); len(ents) != 0 || res.ManifestsImported != ex.Manifests {
			t.Fatalf("manifests: %d files, %d imported of %d (want inline records)", len(ents), res.ManifestsImported, ex.Manifests)
		}
		if packBytes > ex.StoredPayloadBytes+ex.UniqueChunks*64+64<<10 {
			t.Fatalf("packs hold %d bytes for %d stored payload bytes (%d logical)", packBytes, ex.StoredPayloadBytes, ex.UniqueLogicalBytes)
		}
		bundleRestoreCheck(t, dst, snap, bodies)
		// An exported store re-exports the same artifact.
		again, _ := bundleExportT(t, dst, snap, true)
		if !bytes.Equal(fileBytes(t, path), fileBytes(t, again)) {
			t.Fatal("re-export of the imported snapshot differs")
		}
	})
	t.Run("delta", func(t *testing.T) {
		v1 := map[string][]byte{"s": genRandomBytes(970, 50_000)}
		v2 := map[string][]byte{"s": v1["s"], "big": genRandomBytes(971, 12<<20)}
		src, snaps := deltaChain(t, v1, v2)
		path, ex := deltaExportT(t, src, snaps[0], snaps[1], true)
		dst := df90SegmentLevelStore(t)
		bundleImportT(t, dst, mustBundle(t, src, snaps[0]))
		looseBefore := casLooseChunks(t, dst)
		c := countCASHooks(t, nil)
		res := bundleImportT(t, dst, path)
		testHook = nil
		if res.ChunksImported != ex.PayloadChunks || ex.PayloadChunks < 100 || res.BaseRefChunks == 0 {
			t.Fatalf("fixture: %+v %+v", res, ex)
		}
		if c.count(hookCASAfterFlush) != 0 || c.count(hookPackPublished) == 0 {
			t.Fatalf("flushes %d packs %d", c.count(hookCASAfterFlush), c.count(hookPackPublished))
		}
		if got := casLooseChunks(t, dst); !maps.Equal(got, looseBefore) {
			t.Fatal("delta import wrote loose chunks")
		}
		df90PackedOnly(t, dst, df90Sums(t, src, "b", "big"))
		bundleRestoreCheckTo(t, dst, snaps[1], "r2", v2)
	})
	t.Run("small stays loose", func(t *testing.T) {
		bodies := map[string][]byte{"s": genRandomBytes(501, 100_000)}
		src, snap := bundleFixture(t, bodies)
		path, ex := bundleExportT(t, src, snap, true)
		dst := t.TempDir()
		c := countCASHooks(t, nil)
		res := bundleImportT(t, dst, path)
		testHook = nil
		if c.count(hookPackPublished) != 0 || int64(len(casLooseChunks(t, dst))) != res.ChunksImported || res.ChunksImported != ex.UniqueChunks {
			t.Fatalf("small bundle: packs %d loose %d %+v", c.count(hookPackPublished), len(casLooseChunks(t, dst)), res)
		}
		bundleRestoreCheck(t, dst, snap, bodies)
	})
}

func TestDF90ImportCrashMatrix(t *testing.T) {
	useProductionLayout(t)
	oldTarget, oldBatch := directPackTarget, bundleManifestBatchBytes
	directPackTarget = 256 << 10 // several packs per import
	bundleManifestBatchBytes = 1 // one inline manifest batch per manifest
	t.Cleanup(func() { directPackTarget, bundleManifestBatchBytes = oldTarget, oldBatch })

	bodies := map[string][]byte{}
	for i := 0; i < 6; i++ {
		bodies[fmt.Sprintf("k%d", i)] = genRandomBytes(int64(400+i), 180_000)
	}
	src, snap := bundleFixture(t, bodies)
	full, _ := bundleExportT(t, src, snap, true)

	v1 := map[string][]byte{"base": genRandomBytes(950, 120_000)}
	v2 := maps.Clone(v1)
	for i := 0; i < 6; i++ {
		v2[fmt.Sprintf("n%d", i)] = genRandomBytes(int64(960+i), 180_000)
	}
	dsrc, snaps := deltaChain(t, v1, v2)
	delta, dex := deltaExportT(t, dsrc, snaps[0], snaps[1], true)
	base := mustBundle(t, dsrc, snaps[0])
	if dex.PayloadChunks < 8 || dex.BaseReusedChunks == 0 {
		t.Fatalf("fixture too small: %+v", dex)
	}

	points := []struct {
		point   string
		nth     int
		visible bool
	}{
		{hookBundleChunk, 2, false},
		{hookPackRecordWritten, 3, false},
		{hookPackAfterSync, 1, false},
		{hookPackAfterRename, 1, false},
		{hookPackPublished, 2, false},
		{hookBundleChunksDone, 1, false},
		{hookBundleManifestPublished, 2, false},
		{hookBundleManifestsDone, 1, false},
		{hookBundleBeforeSnapshot, 1, false},
		{hookBundleSnapshotWritten, 1, true},
		{hookBundleSnapshotPublished, 1, true},
	}
	for _, kind := range []string{"full", "delta", "full-inline", "delta-inline"} {
		for _, pt := range points {
			t.Run(kind+"/"+pt.point, func(t *testing.T) {
				dst := df90CompressedLevelStore(t) // packs, manifest files
				if strings.HasSuffix(kind, "-inline") {
					dst = df90SegmentLevelStore(t)
				}
				path, roots := full, 0
				if strings.HasPrefix(kind, "delta") {
					bundleImportT(t, dst, base)
					path, roots = delta, 1
				}
				f, _ := os.Open(path)
				defer f.Close()
				s, err := OpenStore(dst)
				if err != nil {
					t.Fatal(err)
				}
				c := countCASHooks(t, func(p string, nth int) {
					if p == pt.point && nth == pt.nth {
						panic(simulatedCrash{point: p})
					}
				})
				runExpectingSimulatedCrash(t, func() {
					if strings.HasPrefix(kind, "delta") {
						s.importDeltaBundle(f)
					} else {
						s.importBundle(f)
					}
				})
				testHook = nil
				s.Close()
				if c.count(hookPackPublished) == 0 && pt.point != hookBundleChunk && pt.point != hookPackRecordWritten &&
					pt.point != hookPackAfterSync && pt.point != hookPackAfterRename && pt.point != hookBundleManifestPublished {
					t.Fatal("the import did not stage packs")
				}

				want := roots
				if pt.visible {
					want++
				}
				if got := bundleSnapshotFiles(t, dst); len(got) != want {
					t.Fatalf("snapshot files after crash at %s: %v, want %d", pt.point, got, want)
				}
				bundleVerifyOK(t, dst)
				if res, err := gcCollect(dst, false); err != nil || !res.LiveSetOK {
					t.Fatalf("gc after crash: %v %+v", err, res)
				}
				res := bundleImportT(t, dst, path)
				if res.SnapshotReused != pt.visible {
					t.Fatalf("SnapshotReused = %v after crash at %s", res.SnapshotReused, pt.point)
				}
				if strings.HasPrefix(kind, "delta") {
					bundleRestoreCheckTo(t, dst, snaps[0], "r1", v1)
					bundleRestoreCheckTo(t, dst, snaps[1], "r2", v2)
				} else {
					bundleRestoreCheck(t, dst, snap, bodies)
				}
				if got := bundleSnapshotFiles(t, dst); len(got) != roots+1 {
					t.Fatalf("roots after retry: %v", got)
				}
			})
		}
	}
}

func TestDF90RealProcessKillDuringPackedImport(t *testing.T) {
	useProductionLayout(t)
	bodies := map[string][]byte{"big": genRandomBytes(800, 192<<20)}
	src, snap := bundleFixture(t, bodies)
	path, _ := bundleExportT(t, src, snap, false)
	bin := buildZeros3Binary(t)
	dst := df90CompressedLevelStore(t)
	cmd := exec.Command(bin, "bundle", "import", "-store", dst, "-in", path)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	published := func() bool {
		ents, _ := os.ReadDir(tierPackDir(dst, tierHot))
		for _, e := range ents {
			if isPackFileName(e.Name()) {
				return true
			}
		}
		return false
	}
	deadline := time.Now().Add(60 * time.Second)
	for !published() {
		select {
		case <-done:
			t.Skip("import finished before it could be killed")
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("import never published a pack")
		}
		time.Sleep(time.Millisecond)
	}
	cmd.Process.Kill()
	<-done
	if len(bundleSnapshotFiles(t, dst)) != 0 {
		t.Skip("import finished before it could be killed")
	}
	s, err := OpenStore(dst)
	if err != nil {
		t.Fatal(err)
	}
	if list, err := s.listSnapshots(); err != nil || len(list) != 0 {
		t.Fatalf("interrupted import exposed a snapshot: %v %v", list, err)
	}
	s.Close()
	if res, err := gcCollect(dst, false); err != nil || !res.LiveSetOK {
		t.Fatalf("store after kill: %v %+v", err, res)
	}
	bundleVerifyOK(t, dst)
	res := bundleImportT(t, dst, path)
	if res.ChunksReused == 0 {
		t.Fatalf("retry did not reuse the packed chunks the killed import published: %+v", res)
	}
	bundleRestoreCheck(t, dst, snap, bodies)
}

func TestDF90DeltaCorruptPackedBaseReference(t *testing.T) {
	useProductionLayout(t)
	v1, v2 := deltaV1V2()
	src, snaps := deltaChain(t, v1, v2)
	path, ex := deltaExportT(t, src, snaps[0], snaps[1], true)
	full1 := mustBundle(t, src, snaps[0])
	dst := df90CompressedLevelStore(t)
	bundleImportT(t, dst, full1)

	victim := df90Sums(t, src, "b", "a")[0]
	df90PackedOnly(t, dst, [][32]byte{victim}) // the base import packed it
	s, _ := OpenStore(dst)
	corruptPackedChunk(t, s, hex.EncodeToString(victim[:]))
	s.Close()

	deltaImportFails(t, dst, path, snaps[1], "unreadable")
	if _, err := verifyDeltaFile(path, dst); err == nil {
		t.Fatal("verify accepted a base whose referenced packed chunk is corrupt")
	}
	if res := bundleImportT(t, dst, full1); res.ChunksRepaired != 1 {
		t.Fatalf("base repair = %+v", res)
	}
	res := bundleImportT(t, dst, path)
	if res.ChunksImported != ex.PayloadChunks {
		t.Fatalf("converged import = %+v", res)
	}
	bundleRestoreCheckTo(t, dst, snaps[1], "r2", v2)
}

// TestDF90DeltaCorruptInlineBaseManifest: a delta never trusts a damaged
// inline base manifest record; re-importing the full base repairs it (as a
// manifest file, which readers use when the record is unreadable) and the
// same delta then converges.
func TestDF90DeltaCorruptInlineBaseManifest(t *testing.T) {
	useProductionLayout(t)
	v1, v2 := deltaV1V2()
	src, snaps := deltaChain(t, v1, v2)
	path, _ := deltaExportT(t, src, snaps[0], snaps[1], true)
	full1 := mustBundle(t, src, snaps[0])
	dst := df90SegmentLevelStore(t)
	if res := bundleImportT(t, dst, full1); res.ManifestsImported != 3 {
		t.Fatalf("base import = %+v", res)
	}
	if ents, _ := os.ReadDir(filepath.Join(dst, "manifests")); len(ents) != 0 {
		t.Fatalf("base manifests were written as %d files", len(ents))
	}
	s, _ := OpenStore(dst)
	d, err := s.readSnapshot(snaps[0])
	if err != nil {
		t.Fatal(err)
	}
	sum, _ := decodeHexSHA256(d.Entries[0].ManifestSHA256)
	corruptChunkAnyLayout(t, s, sum)
	s.Close()

	deltaImportFails(t, dst, path, snaps[1], "")
	if res := bundleImportT(t, dst, full1); !res.SnapshotReused || res.ManifestsImported != 1 {
		t.Fatalf("base repair = %+v", res)
	}
	bundleImportT(t, dst, path)
	bundleRestoreCheckTo(t, dst, snaps[0], "r1", v1)
	bundleRestoreCheckTo(t, dst, snaps[1], "r2", v2)
}

// TestDF90ImportedInlineManifestsSurviveGC: inline manifest records that only
// an imported snapshot references stay live through gc, and the snapshot
// still exports the identical artifact.
func TestDF90ImportedInlineManifestsSurviveGC(t *testing.T) {
	useProductionLayout(t)
	src, snap := bundleFixture(t, bundleFixtureBodies())
	path, _ := bundleExportT(t, src, snap, true)
	dst := df90SegmentLevelStore(t)
	bundleImportT(t, dst, path)
	if res, err := gcCollect(dst, true); err != nil || !res.LiveSetOK {
		t.Fatalf("gc: %v %+v", err, res)
	}
	bundleVerifyOK(t, dst)
	again, _ := bundleExportT(t, dst, snap, true)
	if !bytes.Equal(fileBytes(t, path), fileBytes(t, again)) {
		t.Fatal("re-export after gc differs")
	}
	bundleRestoreCheck(t, dst, snap, bundleFixtureBodies())
}

// TestDF90ImportStagedPackCorruptionFailsClosed: a staged pack whose bytes
// change between write and publication is refused, whether its records are
// proven by re-hashing the body (encoded bundle records) or record by record
// (raw), and nothing of the snapshot becomes visible; a retry converges.
func TestDF90ImportStagedPackCorruptionFailsClosed(t *testing.T) {
	useProductionLayout(t)
	text := bytes.Repeat([]byte("staged pack corruption must fail closed\n"), 60_000)
	bodies := map[string][]byte{"text": text, "rand": genRandomBytes(520, 1<<20)}
	src, snap := bundleFixture(t, bodies)
	for _, compress := range []bool{true, false} {
		t.Run(fmt.Sprintf("compress=%v", compress), func(t *testing.T) {
			path, ex := bundleExportT(t, src, snap, compress)
			if compress != (ex.CompressedRecords > 0) {
				t.Fatalf("fixture: %+v", ex)
			}
			dst := df90SegmentLevelStore(t)
			flipped := false
			countCASHooks(t, func(p string, nth int) {
				if p != hookPackAfterSync || nth != 1 {
					return
				}
				ents, _ := os.ReadDir(tierTmpDir(dst, tierHot))
				for _, e := range ents {
					if !strings.HasPrefix(e.Name(), "pack-") {
						continue
					}
					f, err := os.OpenFile(filepath.Join(tierTmpDir(dst, tierHot), e.Name()), os.O_RDWR, 0)
					if err != nil {
						continue
					}
					var b [1]byte
					f.ReadAt(b[:], 4096)
					b[0] ^= 0x40
					f.WriteAt(b[:], 4096)
					f.Close()
					flipped = true
				}
			})
			_, err := importBundleFile(dst, path)
			testHook = nil
			if !flipped {
				t.Fatal("no staged pack to corrupt")
			}
			if err == nil || !strings.Contains(err.Error(), "staged pack failed validation") {
				t.Fatalf("import over a corrupted staged pack: %v", err)
			}
			if len(bundleSnapshotFiles(t, dst)) != 0 {
				t.Fatal("snapshot published over a corrupted staged pack")
			}
			bundleVerifyOK(t, dst)
			bundleImportT(t, dst, path)
			bundleRestoreCheck(t, dst, snap, bodies)
		})
	}
}

// TestDF90ImportFormatEffects: an import never raises the store format level
// and records no feature beyond the manifest encodings' own (as in the
// baseline). A fresh store keeps its level and takes loose chunks and manifest
// files; a store already at the compressed-pack level takes packs; a store at
// the segment level also takes inline manifest records. Full and delta.
func TestDF90ImportFormatEffects(t *testing.T) {
	useProductionLayout(t)
	oldBatch := bundleManifestBatchBytes
	bundleManifestBatchBytes = 1 // commit (or spill) inline manifests one by one, mid-stream
	t.Cleanup(func() { bundleManifestBatchBytes = oldBatch })
	text := bytes.Repeat([]byte("format effects of a packed import\n"), 40_000)
	v1 := map[string][]byte{"text": text, "rand": genRandomBytes(530, 1<<20)}
	v2 := maps.Clone(v1)
	v2["more"] = genRandomBytes(531, 1<<20)
	src, snaps := deltaChain(t, v1, v2)
	path, ex := bundleExportT(t, src, snaps[0], true)
	if ex.CompressedRecords == 0 {
		t.Fatalf("fixture: %+v", ex)
	}
	dpath, _ := deltaExportT(t, src, snaps[0], snaps[1], true)
	format := func(dir string) storeFormat {
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		return s.formatSnapshot()
	}
	added := func(before, after storeFormat) []string {
		return slices.DeleteFunc(slices.Clone(after.Features), func(f string) bool {
			return slices.Contains(before.Features, f) || f == manifestBinFeature || f == manifestCompactFeature || f == multipartAdoptFeature
		})
	}
	level := func(v int) func() string {
		return func() string {
			dir := t.TempDir()
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err := s.ensureStoreFormat(v); err != nil {
				t.Fatal(err)
			}
			return dir
		}
	}
	withFeatures := func() string {
		dir := df90SegmentLevelStore(t)
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		for _, f := range []string{manifestBinFeature, manifestCompactFeature, multipartAdoptFeature} {
			if err := s.ensureFeature(f); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	for _, c := range []struct {
		name          string
		dir           func() string
		batch         int
		packs, inline bool
	}{
		{"fresh", func() string { return t.TempDir() }, 1, false, false},
		{"packed", level(storeFormatVersionPacked), 1, false, false},
		{"compressed", level(storeFormatVersionCompressed), 1, true, false},
		// Features absent: whole-stream batches commit after verification.
		{"segment", func() string { return df90SegmentLevelStore(t) }, oldBatch, true, true},
		// Features absent, batches forced mid-stream: spilled to manifest files.
		{"segment-spill", func() string { return df90SegmentLevelStore(t) }, 1, true, false},
		// Features present: batches commit mid-stream as records.
		{"segment-features", withFeatures, 1, true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := c.dir()
			before := format(dir)
			// Rejected imports (truncated, or damaged after every manifest) change
			// no FORMAT.json, even with inline manifest batches committed mid-stream.
			for _, p := range []string{path, dpath} {
				whole := fileBytes(t, p)
				bad := bytes.Clone(whole)
				bad[len(bad)-200] ^= 0x40
				for _, b := range [][]byte{whole[:len(whole)-100], bad} {
					s, err := OpenStore(dir)
					if err != nil {
						t.Fatal(err)
					}
					if p == path {
						_, err = s.importBundle(bytes.NewReader(b))
					} else {
						_, err = s.importDeltaBundle(bytes.NewReader(b))
					}
					s.Close()
					if err == nil {
						t.Fatal("a damaged bundle was accepted")
					}
					if after := format(dir); after.StoreFormatVersion != before.StoreFormatVersion || !slices.Equal(after.Features, before.Features) {
						t.Fatalf("rejected import: store format %d %v -> %d %v", before.StoreFormatVersion, before.Features, after.StoreFormatVersion, after.Features)
					}
				}
			}
			bundleManifestBatchBytes = c.batch
			bundleImportT(t, dir, path)
			bundleImportT(t, dir, dpath)
			bundleManifestBatchBytes = 1
			after := format(dir)
			if after.StoreFormatVersion != before.StoreFormatVersion || len(added(before, after)) != 0 {
				t.Fatalf("store format %d %v -> %d %v", before.StoreFormatVersion, before.Features, after.StoreFormatVersion, after.Features)
			}
			if packs, _ := df90PackCensus(t, dir); (packs > 0) != c.packs {
				t.Fatalf("%d packs, want packs %v", packs, c.packs)
			}
			ents, _ := os.ReadDir(filepath.Join(dir, "manifests"))
			if (len(ents) == 0) != c.inline {
				t.Fatalf("%d manifest files, want inline records %v", len(ents), c.inline)
			}
			bundleRestoreCheck(t, dir, snaps[0], v1)
			bundleRestoreCheckTo(t, dir, snaps[1], "r2", v2)
			bundleVerifyOK(t, dir)
		})
	}
}

// TestDF90ImportProofsRepairAndFailClosed: existing-copy checks and base
// proofs run on the proof workers. Several rotted existing copies are all
// repaired from the verified records; several rotted base references fail the
// delta closed; the workers settle either way.
func TestDF90ImportProofsRepairAndFailClosed(t *testing.T) {
	g1CDCSpecific(t, "corruption")
	useProductionLayout(t)
	v1, v2 := deltaV1V2()
	src, snaps := deltaChain(t, v1, v2)
	full1, full2 := mustBundle(t, src, snaps[0]), mustBundle(t, src, snaps[1])
	delta, _ := deltaExportT(t, src, snaps[0], snaps[1], true)
	victims := df90Sums(t, src, "b", "a")[:4]
	rot := func(dir string) {
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		for _, v := range victims {
			corruptChunkAnyLayout(t, s, v)
		}
	}
	settle := func(base int) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for runtime.NumGoroutine() > base {
			if time.Now().After(deadline) {
				t.Fatalf("goroutines %d > %d after import", runtime.NumGoroutine(), base)
			}
			time.Sleep(time.Millisecond)
		}
	}

	t.Run("repair", func(t *testing.T) {
		dst := df90CompressedLevelStore(t)
		bundleImportT(t, dst, full1)
		rot(dst)
		base := runtime.NumGoroutine()
		res := bundleImportT(t, dst, full2)
		settle(base)
		if res.ChunksRepaired != int64(len(victims)) || res.ChunksReused == 0 {
			t.Fatalf("import = %+v", res)
		}
		bundleRestoreCheckTo(t, dst, snaps[0], "r1", v1)
		bundleRestoreCheckTo(t, dst, snaps[1], "r2", v2)
	})
	t.Run("base fails closed", func(t *testing.T) {
		dst := df90CompressedLevelStore(t)
		bundleImportT(t, dst, full1)
		rot(dst)
		base := runtime.NumGoroutine()
		deltaImportFails(t, dst, delta, snaps[1], "unreadable")
		settle(base)
		if res := bundleImportT(t, dst, full1); res.ChunksRepaired != int64(len(victims)) {
			t.Fatalf("base repair = %+v", res)
		}
		bundleImportT(t, dst, delta)
		bundleRestoreCheckTo(t, dst, snaps[1], "r2", v2)
	})
}

// TestDF90ReaderPipelineOrderAndErrorPrecedence: records decoded on the
// reader's workers reach the sink in stream order with their verified bytes,
// and a damaged record is reported ahead of a later stream error (here a
// truncated footer), exactly as a serial reader reports it.
func TestDF90ReaderPipelineOrderAndErrorPrecedence(t *testing.T) {
	bodies := map[string][]byte{"text": bytes.Repeat([]byte("pipeline order\n"), 300_000), "rand": genRandomBytes(540, 4<<20)}
	src, snap := bundleFixture(t, bodies)
	path, ex := bundleExportT(t, src, snap, true)
	good := fileBytes(t, path)
	read := func(b []byte) (sums [][32]byte, err error) {
		_, err = readBundle(bytes.NewReader(b), bundleSink{chunk: func(sum [32]byte, data []byte) error {
			if sha256.Sum256(data) != sum {
				t.Fatalf("chunk %x delivered with other bytes", sum[:6])
			}
			sums = append(sums, sum)
			return nil
		}})
		return
	}
	sums, err := read(good)
	if err != nil || int64(len(sums)) != ex.UniqueChunks || ex.UniqueChunks < 64 {
		t.Fatalf("read %d of %d: %v", len(sums), ex.UniqueChunks, err)
	}
	if !slices.IsSortedFunc(sums, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) }) {
		t.Fatal("records delivered out of stream order")
	}
	// Damage a payload byte well inside the chunk section, then cut the footer.
	bad := slices.Clone(good[:len(good)-40])
	bad[len(good)*3/4] ^= 0x5a
	got, err := read(bad)
	if err == nil || strings.Contains(err.Error(), "footer") || strings.Contains(err.Error(), "EOF") || strings.Contains(err.Error(), "truncated") {
		t.Fatalf("damaged record not reported first: %v", err)
	}
	if len(got) == 0 || len(got) >= len(sums) || !slices.Equal(got, sums[:len(got)]) {
		t.Fatalf("delivered %d records before the damaged one, not a prefix of the stream", len(got))
	}
	// A sink error stops delivery at that record.
	n := 0
	stop := errors.New("df90: sink stop")
	_, err = readBundle(bytes.NewReader(good), bundleSink{chunk: func([32]byte, []byte) error {
		if n++; n == 10 {
			return stop
		}
		return nil
	}})
	if !errors.Is(err, stop) || n != 10 {
		t.Fatalf("sink error: %v after %d", err, n)
	}
}

// ---- export ----------------------------------------------------------------

// df90Maintain compresses a store's packed and loose chunks the way
// `compact -compression auto` and `repack -compression auto -recompress` do.
func df90Maintain(t *testing.T, dir string) {
	t.Helper()
	opt := packTestOpt
	opt.Compress = true
	if _, err := compactStore(dir, opt); err != nil {
		t.Fatal(err)
	}
	if _, err := repackStore(dir, repackOptions{TargetBytes: 256 << 10, MaxLivePercent: 100, Compress: true, Recompress: true}); err != nil {
		t.Fatal(err)
	}
}

// TestDF90ExportCanonicalAcrossStoreHistories: export codes every chunk with
// the exporter's own encoder, so `-compression auto` (and off) artifacts are
// byte-identical whichever encoder wrote the store's DEFLATE records: the
// ordinary packed source, the same store after maintenance compressed it with
// the pre-DF44 compress/flate small-record encoder, and stores that imported
// (as packs carrying the bundle's coding) the canonical bundles or bundles of
// that other encoder.
func TestDF90ExportCanonicalAcrossStoreHistories(t *testing.T) {
	g1CDCSpecific(t, "reuse")
	site := func(v int) map[string][]byte {
		b := bundleSiteBodies(1)
		for i := range 12 { // small records (at most 4 KiB), where the encoders differ
			b[fmt.Sprintf("small/%02d.json", i)] = []byte(strings.Repeat(fmt.Sprintf(`{"k":%d,"v":"small record body"},`, i*v), 60+i*5))
		}
		if v == 2 {
			b["js/app.js"] = append(bytes.Repeat([]byte("export const g=(x)=>x+1;\n"), 4000), b["js/app.js"]...)
			delete(b, "css/main.css")
		}
		return b
	}
	src, snaps := deltaChain(t, site(1), site(2))
	type art struct{ full, thin, changes []byte }
	exportAll := func(dir string, compress bool) art {
		t.Helper()
		var a art
		p, _ := bundleExportT(t, dir, snaps[1], compress)
		a.full = fileBytes(t, p)
		p, _ = deltaExportT(t, dir, snaps[0], snaps[1], compress)
		a.thin = fileBytes(t, p)
		out := filepath.Join(t.TempDir(), "c.zs3d")
		if _, err := exportDeltaFileMode(dir, snaps[0], snaps[1], out, compress, true); err != nil {
			t.Fatal(err)
		}
		a.changes = fileBytes(t, out)
		return a
	}
	same := func(stage string, got, want art) {
		t.Helper()
		if !bytes.Equal(got.full, want.full) || !bytes.Equal(got.thin, want.thin) || !bytes.Equal(got.changes, want.changes) {
			t.Fatalf("%s: artifacts differ from the canonical export", stage)
		}
	}
	ref := map[bool]art{true: exportAll(src, true), false: exportAll(src, false)}
	base0, _ := bundleExportT(t, src, snaps[0], true)
	imported := func(stage string, full0, delta []byte) {
		t.Helper()
		dst := t.TempDir()
		bundleImportT(t, dst, writeTemp(t, full0))
		bundleImportT(t, dst, writeTemp(t, delta))
		for _, c := range []bool{true, false} {
			same(fmt.Sprintf("%s (compression %v)", stage, c), exportAll(dst, c), ref[c])
		}
	}
	imported("imported canonical bundles", fileBytes(t, base0), ref[true].thin)

	// A different encoder: small records coded by compress/flate.
	pdSmallRecords = false
	t.Cleanup(func() { pdSmallRecords = true })
	other0, _ := bundleExportT(t, src, snaps[0], true)
	otherThin, _ := deltaExportT(t, src, snaps[0], snaps[1], true)
	if bytes.Equal(fileBytes(t, otherThin), ref[true].thin) {
		t.Fatal("fixture: the other encoder codes the artifact identically")
	}
	df90Maintain(t, src)
	pdSmallRecords = true

	// The maintained store now holds DEFLATE records this build would code differently.
	s, err := OpenStore(src)
	if err != nil {
		t.Fatal(err)
	}
	foreign := 0
	comp := newCompressor(true)
	for _, key := range slices.Sorted(maps.Keys(site(2))) {
		for _, sum := range manifestSums(t, s, "b", key) {
			loc, ok := s.packLookup(sum)
			if !ok || loc.codec != packCodecDeflate {
				continue
			}
			data, payload, err := s.packSnap().readPackedRecordP(sum, loc, nil, nil, false)
			if err != nil {
				t.Fatal(err)
			}
			if p, codec := comp.encode(data); codec != packCodecDeflate || !bytes.Equal(p, payload) {
				foreign++
			}
		}
	}
	s.Close()
	if foreign == 0 {
		t.Fatal("fixture: maintenance wrote no record the current encoder codes differently")
	}
	for _, c := range []bool{true, false} {
		same(fmt.Sprintf("maintained by another encoder (compression %v)", c), exportAll(src, c), ref[c])
	}
	imported("imported bundles of another encoder", fileBytes(t, other0), fileBytes(t, otherThin))

	// The artifacts import and restore on their own.
	dst := t.TempDir()
	bundleImportT(t, dst, writeTemp(t, ref[true].full))
	bundleRestoreCheckTo(t, dst, snaps[1], "r2", site(2))
}

func writeTemp(t *testing.T, b []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "a.zs3b")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestDF90ExportCorruptStoredRecordFailsClosed: a stored DEFLATE record that
// does not decode to its digest is never carried; with no other copy the
// export fails and leaves no artifact.
func TestDF90ExportCorruptStoredRecordFailsClosed(t *testing.T) {
	dfPackDeflate(t)
	g1CDCSpecific(t, "corruption")
	src, snap := bundleFixture(t, bundleSiteBodies(1))
	df90Maintain(t, src)
	s, _ := OpenStore(src)
	var victim string
	for _, sum := range manifestSums(t, s, "b", "index.html") {
		if loc, ok := s.packLookup(sum); ok && loc.codec == packCodecDeflate {
			victim = hex.EncodeToString(sum[:])
			break
		}
	}
	if victim == "" {
		s.Close()
		t.Fatal("no stored DEFLATE record to corrupt")
	}
	corruptPackedChunk(t, s, victim)
	s.Close()
	out := filepath.Join(t.TempDir(), "x.zs3b")
	_, err := exportBundleFile(src, snap, out, true)
	if err == nil || !strings.Contains(err.Error(), victim) {
		t.Fatalf("export of a corrupt record: %v", err)
	}
	if _, serr := os.Stat(out); !os.IsNotExist(serr) {
		t.Fatal("failed export left an artifact")
	}
	ents, _ := os.ReadDir(filepath.Dir(out))
	if len(ents) != 0 {
		t.Fatalf("failed export left files: %v", ents)
	}
}

type df90FailWriter struct {
	n, after int
}

var errDF90Write = errors.New("df90: writer failed")

func (w *df90FailWriter) Write(p []byte) (int, error) {
	if w.n+len(p) > w.after {
		k := max(w.after-w.n, 0)
		w.n += k
		return k, errDF90Write
	}
	w.n += len(p)
	return len(p), nil
}

// TestDF90ExportWriterFailureStopsWorkers: a writer failing at any point ends
// the export with its error and every coding worker settles.
func TestDF90ExportWriterFailureStopsWorkers(t *testing.T) {
	bodies := map[string][]byte{"big": genRandomBytes(990, 6<<20), "text": bytes.Repeat([]byte("worker stop "), 300_000)}
	v2 := maps.Clone(bodies)
	v2["more"] = genRandomBytes(991, 3<<20)
	src, snaps := deltaChain(t, bodies, v2)
	p, _ := bundleExportT(t, src, snaps[1], true)
	s, err := OpenStore(src)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	settle := func(base int) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for runtime.NumGoroutine() > base {
			if time.Now().After(deadline) {
				buf := make([]byte, 1<<20)
				t.Fatalf("goroutines %d > %d after a failed export:\n%s", runtime.NumGoroutine(), base, buf[:runtime.Stack(buf, true)])
			}
			time.Sleep(time.Millisecond)
		}
	}
	exports := map[string]func(w io.Writer, compress bool) error{
		"full": func(w io.Writer, compress bool) error { _, err := s.exportBundle(snaps[1], w, compress); return err },
		"thin": func(w io.Writer, compress bool) error {
			_, err := s.exportDeltaMode(snaps[0], snaps[1], w, compress, false)
			return err
		},
		"changes": func(w io.Writer, compress bool) error {
			_, err := s.exportDeltaMode(snaps[0], snaps[1], w, compress, true)
			return err
		},
	}
	for name, export := range exports {
		for _, compress := range []bool{false, true} {
			var whole bytes.Buffer
			if err := export(&whole, compress); err != nil {
				t.Fatal(err)
			}
			n := whole.Len()
			for _, after := range []int{0, 40, 4096, n / 3, n / 2, n - 70, n - 1} {
				base := runtime.NumGoroutine()
				if err := export(&df90FailWriter{after: after}, compress); !errors.Is(err, errDF90Write) {
					t.Fatalf("%s export (compress %v, %d bytes) failing at %d: %v", name, compress, n, after, err)
				}
				settle(base)
			}
		}
	}
	// Success after failures: the same store still exports the same bytes.
	again, _ := bundleExportT(t, src, snaps[1], true)
	if !bytes.Equal(fileBytes(t, p), fileBytes(t, again)) {
		t.Fatal("export differs after failed exports")
	}
}
