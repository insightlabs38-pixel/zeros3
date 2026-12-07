package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestLR204NativePageCodec(t *testing.T) {
	// Keep the exact source geometry/retention runs identical to LR203.
	compressed := os.Getenv("LR204_DEFLATE") == "1"
	t.Logf("LR204 compressed %t", compressed)
	var compressor *packCompressor
	if compressed {
		compressor = newPackCompressor()
	}

	defer func() { lr202Cut = 0 }()
	for _, shape := range []int{0, 1} {
		for _, mode := range []int{0, 7} {
			lr202Cut = mode
			t.Run(fmt.Sprintf("%d/%d", shape, mode), func(t *testing.T) {
				dir := t.TempDir()
				st, e := openStoreWithFeatures(dir, true, true, false, false, false, storeResearch{snapshotPages: true})
				if e != nil {
					t.Fatal(e)
				}
				defer st.Close()
				seed := sha256.Sum256([]byte("LR204 local packing fixture"))
				if e = os.WriteFile(filepath.Join(dir, "journal", "metadata-page-key"), seed[:], 0600); e != nil {
					t.Fatal(e)
				}
				rows := lr202Rows(shape)[:8192]
				rows = slices.Clone(rows)
				pageDir := filepath.Join(dir, snapshotPagesDir)
				pst := &packState{}
				locs := map[[32]byte]packLoc{}
				var packedBytes, packedDisk int64
				var perPack []int64
				var retained []map[[32]byte]bool
				mirror := filepath.Join(dir, "paired-native-packs")
				if e := os.Mkdir(mirror, 0700); e != nil {
					t.Fatal(e)
				}
				for rev := 0; rev < 5; rev++ {
					if rev == 1 {
						rows = lr202Edit(rows, 0)
					}
					if rev == 2 {
						rows = lr202Edit(rows, 1)
					}
					if rev == 3 {
						for i := 2048; i < 2130; i++ {
							rows[i].value.etag = "clustered-edit"
						}
					}
					if rev == 4 {
						rows = lr202Edit(rows, 3)
					}
					ns := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), SourceBucket: "b", CreatedAt: time.Unix(int64(2030+rev), 0).UTC()}
					for _, r := range rows {
						v := r.value
						ns.Entries = append(ns.Entries, snapshotEntryV1{Key: r.key, ManifestUUID: v.manifestUUID, ManifestSHA256: hex.EncodeToString(v.manifestSHA256[:]), Size: v.size, ETag: v.etag, ContentType: v.contentType})
					}
					if e := st.publishSnapshot(ns); e != nil {
						t.Fatal(e)
					}
					root, e := decodeSnapshotPageIndex(fileBytes203(t, st.snapshotPath(ns.SnapshotID)))
					if e != nil {
						t.Fatal(e)
					}
					entries, e := os.ReadDir(pageDir)
					if e != nil {
						t.Fatal(e)
					}
					var looseBytes, looseDisk int64
					builder, e := st.newPackBuilder(tierHot, nil, len(entries))
					if e != nil {
						t.Fatal(e)
					}
					for _, entry := range entries {
						name := filepath.Join(pageDir, entry.Name())
						n, allocated, e := lr203Charge(name)
						if e != nil {
							t.Fatal(e)
						}
						looseBytes += n
						looseDisk += allocated
						id, e := decodeHexSHA256(entry.Name())
						if e != nil {
							t.Fatal(e)
						}
						if _, ok := locs[id]; ok {
							continue
						}
						v := fileBytes203(t, name)
						if sha256.Sum256(v) != id {
							t.Fatal("page identity differs from filename")
						}
						payload, codec := compressor.encode(v)
						builder.addEncoded(id, len(v), payload, codec)
					}
					if builder.Records() == 0 {
						builder.Abort()
					} else {
						path, _, e := builder.Finish()
						if e != nil {
							t.Fatal(e)
						}
						wantPath := filepath.Join(mirror, hex.EncodeToString(builder.sum[:])+".pack")
						if e := os.Rename(path, wantPath); e != nil {
							t.Fatal(e)
						}
						path = wantPath
						pi, records, e := loadPackFile(path)
						if e != nil {
							t.Fatal(e)
						}
						id := int32(len(pst.packs))
						pi.path = path
						pst.packs = append(pst.packs, pi)
						for _, r := range records {
							locs[r.sha] = packLoc{off: r.off, stored: r.stored, logical: r.logical, codec: r.codec, pack: id}
						}
						n, allocated, e := lr203Charge(path)
						if e != nil {
							t.Fatal(e)
						}
						packedBytes += n
						packedDisk += allocated
						perPack = append(perPack, allocated)
					}
					t.Logf("LR204 disk %d %d %d loose_files %d packs %d loose_B %d loose_disk %d pack_B %d pack_disk %d", shape, mode, rev, len(entries), len(pst.packs), looseBytes, looseDisk, packedBytes, packedDisk)
					goal := make(map[[32]byte]bool)
					for i, arm := range []int{0, 1, 2, 2, 1, 0, 1, 0, 2} {
						runtime.GC()
						opened, visited := 0, 0
						h := &packHandles{}
						hs := make([]packHandles, len(pst.packs))
						start := time.Now()
						n, _, e := walkMetadataTree(root.root, func(hh [32]byte) ([]byte, error) {
							if arm == 0 {
								if i == 0 {
									goal[hh] = true
								}
								opened++
								return readBoundedFile(filepath.Join(pageDir, hex.EncodeToString(hh[:])), metaPageLimit)
							}
							l, ok := locs[hh]
							if !ok {
								return nil, os.ErrNotExist
							}
							handle := h
							if arm == 2 {
								handle = &hs[l.pack]
							}
							if handle.f == nil || handle.pack != l.pack {
								opened++
							}
							return pst.readPackedH(hh, l, handle)
						}, func(k []byte, v *objectEntry) error {
							if visited >= len(rows) || !bytes.Equal(k, []byte(rows[visited].key)) || *v != rows[visited].value {
								return fmt.Errorf("row %d differs", visited)
							}
							visited++
							return nil
						})
						h.close()
						for i := range hs {
							hs[i].close()
						}
						us := time.Since(start).Microseconds()
						if e != nil || visited != len(rows) || n != root.rows {
							t.Fatal(n, visited, e)
						}
						t.Logf("LR204 walk %d %d %d arm %d repeat %d opens %d us %d", shape, mode, rev, arm, i, opened, us)
					}

					retained = append(retained, goal)
				}
				for _, window := range []int{1, 2, 3, 5} {
					need := map[[32]byte]bool{}
					keep := make([]bool, len(perPack))
					for _, root := range retained[len(retained)-window:] {
						for id := range root {
							need[id] = true
							keep[locs[id].pack] = true
						}
					}
					var pinned, deadRecords, liveRecords int64
					releasable := 0
					for i, disk := range perPack {
						if keep[i] {
							pinned += disk
						} else {
							releasable++
						}
					}
					for id, l := range locs {
						occupied := int64(l.stored) + packRecordBytes
						if need[id] {
							liveRecords += occupied
						} else if keep[l.pack] {
							deadRecords += occupied
						}
					}
					t.Logf("LR204 retained %d %d roots %d live_pages %d pinned_disk %d live_record_B %d dead_record_B %d free_whole_packs %d", shape, mode, window, len(need), pinned, liveRecords, deadRecords, releasable)
				}
			})
		}
	}
}

func fileBytes203(t *testing.T, name string) []byte {
	t.Helper()
	v, e := os.ReadFile(name)
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func lr203Charge(path string) (int64, int64, error) {
	st, e := os.Stat(path)
	if e != nil {
		return 0, 0, e
	}
	return st.Size(), st.Sys().(*syscall.Stat_t).Blocks * 512, nil
}
