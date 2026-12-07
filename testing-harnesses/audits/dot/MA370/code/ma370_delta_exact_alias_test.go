package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func ma370Dense(t *testing.T) (string, string) {
	t.Helper()
	chunk := genRandomBytes(370, 4096)
	h := sha256.Sum256(chunk)
	b := &testBundle{magic: bundleMagic, version: bundleFormatVersion, chunks: []tbChunk{{sha: h, logical: uint32(len(chunk)), stored: chunk, codec: bundleCodecRaw}}}
	desc := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: "00000000-0000-7000-8000-000000000370", CreatedAt: time.Unix(7, 0).UTC(), SourceBucket: "b"}
	for i := range 12 {
		uuid := fmt.Sprintf("00000000-0000-7000-8000-%012x", i+1)
		b.manifests = append(b.manifests, tbManifestOf(t, uuid, [][]byte{chunk}))
		b.editManifest(t, i, func(m *manifestV1) {
			r := m.Chunks[0]
			m.Chunks = make([]chunkRef, 6000)
			for j := range m.Chunks {
				m.Chunks[j] = r
			}
			m.TotalLength = int64(len(chunk)) * int64(len(m.Chunks))
		})
		sum := sha256.Sum256(b.manifests[i].data)
		desc.Entries = append(desc.Entries, snapshotEntryV1{Key: fmt.Sprintf("dense-%04d", i), ManifestUUID: uuid, ManifestSHA256: hex.EncodeToString(sum[:]), Size: int64(len(chunk)) * 6000})
	}
	var err error
	b.frameOverride, err = encodeSnapshotDescriptor(desc)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "base.zs3b")
	if err = os.WriteFile(file, b.bytes(t), 0600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	bundleImportT(t, dir, file)
	return dir, desc.SnapshotID
}

func TestMA370DeltaExactAlias(t *testing.T) {
	body := map[string][]byte{"a": genRandomBytes(370, 64<<10), "b": genRandomBytes(371, 64<<10)}
	revised := map[string][]byte{"b": body["b"], "c": genRandomBytes(372, 96<<10)}
	dir, ids := deltaChain(t, body, body, revised)
	dense, denseID := ma370Dense(t)
	for _, tc := range []struct {
		label, dir, base, target string
		exact, changes           bool
	}{
		{"metadata-only", dir, ids[0], ids[1], true, true},
		{"mixed", dir, ids[0], ids[2], false, true},
		{"v1", dir, ids[0], ids[1], false, false},
		{"dense", dense, denseID, denseID, true, true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "fixture.zs3d")
			exported, err := exportDeltaFileMode(tc.dir, tc.base, tc.target, out, false, tc.changes)
			if err != nil {
				t.Fatal(err)
			}
			wire := fileBytes(t, out)
			store, err := OpenStore(tc.dir)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if store != nil {
					_ = store.Close()
				}
			}()
			var expect BundleStats
			for i, keep := range []bool{false, true, true, false, false, true, true, false} {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				refs, reads, novel := 0, 0, 0
				start := time.Now()
				stats, err := readDeltaBundleWithBase(bytes.NewReader(wire),
					func(h deltaHeader) (bundleSnapshotPlan, error) {
						bp, e := store.resolveDeltaBase(h)
						if !keep {
							bp.baseInventoryVerified = false
						}
						return bp, e
					}, deltaSink{
						baseManifest: func(r bundleManifestRef) ([]byte, manifestV1, error) {
							reads++
							return store.readBundleManifest(r)
						},
						baseRef: func(sum [32]byte, length uint32) error {
							refs++
							return store.checkBaseRef(sum, length)
						},
						manifest: func(string, []byte) error { novel++; return nil },
					})
				elapsed := time.Since(start).Microseconds()
				runtime.ReadMemStats(&b)
				if err != nil || refs == 0 || int64(refs) != exported.BaseReusedChunks {
					t.Fatal(err, refs, exported)
				}
				if i == 0 {
					expect = stats
				}
				if stats != expect {
					t.Fatal("stats differ", stats, expect)
				}
				if keep && tc.exact && reads != 0 || !keep && tc.exact && reads != stats.Manifests || tc.label == "mixed" && (reads != 1 || novel != 1) || tc.label == "v1" && (reads != 0 || novel != stats.Manifests) {
					t.Fatal(keep, reads, novel, stats)
				}
				t.Logf("case %s iter %d plan_alias %t elapsed_us %d alloc_B %d duplicated_manifests %d base_proofs %d", tc.label, i, keep, elapsed, b.TotalAlloc-a.TotalAlloc, reads, refs)
			}
			var reject error
			_, reject = readDeltaBundleWithBase(bytes.NewReader(wire), store.resolveDeltaBase, deltaSink{
				baseManifest: store.readBundleManifest,
				baseRef:      func([32]byte, uint32) error { return os.ErrNotExist },
			})
			if reject != os.ErrNotExist {
				t.Fatal("base proof failure not propagated", reject)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			store = nil
			full, _ := bundleExportT(t, tc.dir, tc.base, true)
			dest := t.TempDir()
			bundleImportT(t, dest, full)
			got, err := verifyDeltaFile(out, dest)
			if err != nil || got != expect {
				t.Fatal("verified file stats differ", err, got, expect)
			}
			imported, err := importBundleFile(dest, out)
			if err != nil || imported.SnapshotID != tc.target || imported.BaseRefChunks != exported.BaseReusedChunks {
				t.Fatal("file import differs", err, imported)
			}
			tree := bundleTreeHash(t, dest)
			again, err := importBundleFile(dest, out)
			if err != nil || !again.SnapshotReused || bundleTreeHash(t, dest) != tree {
				t.Fatal("repeat import differs", err, again)
			}
		})
	}
}
