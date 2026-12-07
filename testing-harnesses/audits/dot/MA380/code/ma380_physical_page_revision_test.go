package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

type ma380Charge struct{ data, disk int64 }

func ma380Inventory(t *testing.T, dir string) map[string]ma380Charge {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := map[string]ma380Charge{}
	for _, e := range ents {
		fi, err := e.Info()
		if err != nil {
			t.Fatal(err)
		}
		r[e.Name()] = ma380Charge{fi.Size(), fi.Sys().(*syscall.Stat_t).Blocks * 512}
	}
	return r
}

func TestMA380PhysicalRevisions(t *testing.T) {
	defer func() { lr202Cut = 0 }()
	for _, shape := range []int{0, 1} {
		rows := lr202Rows(shape)
		rows = rows[:8192]
		for _, mode := range []int{0, 1, 6, 7, 10} {
			t.Run(fmt.Sprintf("%d/%d", shape, mode), func(t *testing.T) {
				path := t.TempDir()
				st, e := openStoreWithFeatures(path, true, true, false, false, false, storeResearch{snapshotPages: true})
				if e != nil {
					t.Fatal(e)
				}
				defer st.Close()
				seed := sha256.Sum256([]byte("physical page revisions, fixed two-shape study"))
				if e = os.WriteFile(filepath.Join(path, "journal", "metadata-page-key"), seed[:], 0600); e != nil {
					t.Fatal(e)
				}
				var last map[string]ma380Charge
				full := slices.Clone(rows)
				for j := 0; j <= 4; j++ {
					lr202Cut = mode
					if mode == 10 {
						if j == 0 {
							lr202Cut = 0
						} else {
							lr202Cut = 1
						}
					}
					if j == 1 {
						full = lr202Edit(full, 0)
					}
					if j == 2 {
						full = lr202Edit(full, 1)
					}
					if j == 3 {
						full = slices.Clone(full)
						for k := 2048; k < 2130; k++ {
							full[k].value.etag = "clustered-edit"
						}
					}
					if j == 4 {
						full = lr202Edit(full, 3)
					}
					ns := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), SourceBucket: "b", CreatedAt: time.Unix(int64(j+3780), 0).UTC()}
					for _, r := range full {
						v := r.value
						ns.Entries = append(ns.Entries, snapshotEntryV1{Key: r.key, ManifestUUID: v.manifestUUID, ManifestSHA256: hex.EncodeToString(v.manifestSHA256[:]), Size: v.size, ETag: v.etag, ContentType: v.contentType})
					}
					w := time.Now()
					err := st.publishSnapshot(ns)
					writeUs := time.Since(w).Microseconds()
					if err != nil {
						t.Fatal(err)
					}
					p := ma380Inventory(t, filepath.Join(path, snapshotPagesDir))
					var extraB, extraDisk, totalDisk int64
					missing := 0
					for n, v := range p {
						totalDisk += v.disk
						if _, ok := last[n]; !ok {
							missing++
							extraB += v.data
							extraDisk += v.disk
						}
					}
					raw, e := os.ReadFile(st.snapshotPath(ns.SnapshotID))
					if e != nil || !bytes.HasPrefix(raw, []byte(snapshotPagesMagic)) {
						t.Fatal(e)
					}
					ix, e := decodeSnapshotPageIndex(raw)
					if e != nil || ix.rows != uint64(len(full)) {
						t.Fatal(e)
					}
					opens, visited := 0, 0
					start := time.Now()
					n, _, e := walkMetadataTree(ix.root, func(h [32]byte) ([]byte, error) {
						opens++
						return readBoundedFile(filepath.Join(path, snapshotPagesDir, hex.EncodeToString(h[:])), metaPageLimit)
					}, func(key []byte, v *objectEntry) error {
						if visited >= len(full) || string(key) != full[visited].key || *v != full[visited].value {
							return fmt.Errorf("wrong visited row %d", visited)
						}
						visited++
						return nil
					})
					scanUs := time.Since(start).Microseconds()
					if e != nil || n != uint64(len(full)) {
						t.Fatal(e, n)
					}
					got, portable, e := st.readSnapshotFrame(ns.SnapshotID)
					want, e2 := encodeSnapshotDescriptor(ns)
					if e != nil || e2 != nil || !bytes.Equal(portable, want) || !slices.Equal(got.Entries, ns.Entries) {
						t.Fatal(e, e2)
					}
					t.Logf("MA380 shape %d policy %d rev %d rows %d pages %d new_pages %d added_B %d added_disk %d total_disk %d write_us %d raw_read_us %d page_opens %d", shape, mode, j, len(full), len(p), missing, extraB, extraDisk, totalDisk, writeUs, scanUs, opens)
					last = p
				}
			})
		}
	}
}
