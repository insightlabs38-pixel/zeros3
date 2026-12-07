package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA371PartialOverlap(t *testing.T) {
	all := map[string][]byte{}
	slight := map[string][]byte{}
	half := map[string][]byte{}
	disjoint := map[string][]byte{}
	for i := range 128 {
		key := fmt.Sprintf("object-%03d", i)
		all[key] = genRandomBytes(int64(371+i), 16<<10)
		slight[key] = all[key]
		if i < 64 {
			half[key] = all[key]
		} else {
			half[key] = genRandomBytes(int64(1371+i), 16<<10)
		}
		disjoint[fmt.Sprintf("alternate-%03d", i)] = genRandomBytes(int64(2371+i), 16<<10)
	}
	delete(slight, "object-000")
	slight["new"] = genRandomBytes(3371, 24<<10)
	source, snaps := deltaChain(t, all, slight, half, disjoint)
	// Twelve distinct manifests referencing a single physical chunk; omit one.
	dense, denseID := ma370Dense(t)
	ds, err := OpenStore(dense)
	if err != nil {
		t.Fatal(err)
	}
	dd, _, err := ds.readSnapshotFrame(denseID)
	if err != nil {
		t.Fatal(err)
	}
	dd.SnapshotID = newUUIDv7()
	dd.Entries = dd.Entries[:len(dd.Entries)-1]
	if err = ds.publishSnapshot(dd); err != nil {
		t.Fatal(err)
	}
	if err = ds.Close(); err != nil {
		t.Fatal(err)
	}
	for _, caseData := range []struct {
		name, source, base, target string
		reads                      int
	}{
		{"slight", source, snaps[0], snaps[1], 127},
		{"half", source, snaps[0], snaps[2], 63},
		{"disjoint", source, snaps[0], snaps[3], 0},
		{"dense-delete-only", dense, denseID, dd.SnapshotID, 11},
	} {
		t.Run(caseData.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "sample.zs3d")
			exported, err := exportDeltaFileMode(caseData.source, caseData.base, caseData.target, path, false, true)
			if err != nil {
				t.Fatal(err)
			}
			wire := fileBytes(t, path)
			store, err := OpenStore(caseData.source)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			scratch := packDataScratch165{limit: cdcMaxChunkSize}
			handles := packHandles{data165: &scratch}
			defer handles.close()
			var want BundleStats
			for i, fused := range []bool{false, true, true, false, false, true, true, false, false, true} {
				resolver := store.resolveDeltaBase
				if fused {
					resolver = store.resolveDeltaBaseDeferred371
				}
				reads, reused, novel := 0, 0, 0
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				got, e := readDeltaBundleWithBase(bytes.NewReader(wire), resolver, deltaSink{
					baseManifest: func(r bundleManifestRef) ([]byte, manifestV1, error) {
						reads++
						return store.readBundleManifest(r)
					},
					baseRef: func(sum [32]byte, n uint32) error {
						reused++
						return store.checkBaseRefH172(sum, n, &handles)
					},
					chunk: func([32]byte, []byte) error { novel++; return nil },
				})
				elapsed := time.Since(start).Microseconds()
				runtime.ReadMemStats(&b)
				if i == 0 {
					want = got
				}
				if e != nil || got != want || int64(novel) != exported.PayloadChunks || int64(reused) != exported.BaseReusedChunks || !fused && reads != caseData.reads || fused && reads != 0 {
					t.Fatal(fused, e, got, want, reads, reused, novel)
				}
				t.Logf("MA371 case %s i %d fused %t rereads %d proofs %d incoming %d elapsed_us %d allocated_B %d", caseData.name, i, fused, reads, reused, novel, elapsed, b.TotalAlloc-a.TotalAlloc)
			}
		})
	}
}
