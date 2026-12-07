package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func ma383Seal(t *testing.T, b *packBuilder, dir string, pst *packState, loc map[[32]byte]packLoc) (int64, []packEntry) {
	t.Helper()
	if b.Records() == 0 {
		b.Abort()
		return 0, nil
	}
	src, _, err := b.Finish()
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(dir, hex.EncodeToString(b.sum[:])+".pack")
	if err := os.Rename(src, name); err != nil {
		t.Fatal(err)
	}
	pi, rows, err := loadPackFile(name)
	if err != nil {
		t.Fatal(err)
	}
	id := int32(len(pst.packs))
	pi.path = name
	pst.packs = append(pst.packs, pi)
	for _, r := range rows {
		loc[r.sha] = packLoc{off: r.off, stored: r.stored, logical: r.logical, codec: r.codec, pack: id}
	}
	_, billed, err := lr203Charge(name)
	if err != nil {
		t.Fatal(err)
	}
	return billed, rows
}

func TestMA383SelectiveNativeRepack(t *testing.T) {
	defer func() { lr202Cut = 0 }()
	lr202Cut = 7
	for _, shape := range []int{0, 1} {
		for _, scattered := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/%t", shape, scattered), func(t *testing.T) {
				dir := t.TempDir()
				st, e := openStoreWithFeatures(dir, true, true, false, false, false, storeResearch{snapshotPages: true})
				if e != nil {
					t.Fatal(e)
				}
				defer st.Close()
				seed := sha256.Sum256([]byte("native metadata selective repack fixture"))
				if e = os.WriteFile(filepath.Join(dir, "journal", "metadata-page-key"), seed[:], 0600); e != nil {
					t.Fatal(e)
				}
				folder := filepath.Join(dir, "metadata-repack-witness")
				if e = os.Mkdir(folder, 0700); e != nil {
					t.Fatal(e)
				}
				rows := slices.Clone(lr202Rows(shape)[:8192])
				pst := &packState{}
				loc := map[[32]byte]packLoc{}
				rng := rand.New(rand.NewSource(383))
				type root struct {
					index    snapshotPageIndex
					expected []lr202Row
				}
				var roots []root
				var disks []int64
				var records [][]packEntry
				for rev := range 24 {
					if rev > 0 {
						if scattered {
							for j := 0; j < 192; j++ {
								r := rng.Intn(len(rows))
								rows[r].value.size++
							}
						} else {
							start := 2048 + (rev%5)*16
							for j := start; j < start+192; j++ {
								rows[j].value.size++
							}
						}
					}
					d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), SourceBucket: "b", CreatedAt: time.Unix(int64(rev+3830), 0).UTC()}
					for _, r := range rows {
						v := r.value
						d.Entries = append(d.Entries, snapshotEntryV1{Key: r.key, ManifestUUID: v.manifestUUID, ManifestSHA256: hex.EncodeToString(v.manifestSHA256[:]), Size: v.size, ETag: v.etag, ContentType: v.contentType})
					}
					if e = st.publishSnapshot(d); e != nil {
						t.Fatal(e)
					}
					idx, e := decodeSnapshotPageIndex(fileBytes203(t, st.snapshotPath(d.SnapshotID)))
					if e != nil {
						t.Fatal(e)
					}
					pdir := filepath.Join(dir, snapshotPagesDir)
					list, e := os.ReadDir(pdir)
					if e != nil {
						t.Fatal(e)
					}
					builder, e := st.newPackBuilder(tierHot, nil, len(list))
					if e != nil {
						t.Fatal(e)
					}
					for _, f := range list {
						h, e := decodeHexSHA256(f.Name())
						if e != nil {
							t.Fatal(e)
						}
						if _, ok := loc[h]; ok {
							continue
						}
						body := fileBytes203(t, filepath.Join(pdir, f.Name()))
						if sha256.Sum256(body) != h {
							t.Fatal("source page proof")
						}
						builder.addEncoded(h, len(body), body, packCodecRaw)
					}
					billed, rs := ma383Seal(t, builder, folder, pst, loc)
					if len(rs) == 0 {
						t.Fatal("fixture did not add pages")
					}
					disks = append(disks, billed)
					records = append(records, rs)
					if rev >= 20 {
						roots = append(roots, root{idx, slices.Clone(rows)})
					}
				}
				readAll := func(ls map[[32]byte]packLoc) map[[32]byte]bool {
					needed := map[[32]byte]bool{}
					hs := make([]packHandles, len(pst.packs))
					defer func() {
						for i := range hs {
							hs[i].close()
						}
					}()
					for _, r := range roots {
						i := 0
						n, _, e := walkMetadataTree(r.index.root, func(h [32]byte) ([]byte, error) {
							l, ok := ls[h]
							if !ok {
								return nil, os.ErrNotExist
							}
							needed[h] = true
							return pst.readPackedH(h, l, &hs[l.pack])
						}, func(k []byte, v *objectEntry) error {
							if i >= len(r.expected) || !bytes.Equal(k, []byte(r.expected[i].key)) || *v != r.expected[i].value {
								return fmt.Errorf("retained row differs")
							}
							i++
							return nil
						})
						if e != nil || n != r.index.rows || i != len(r.expected) {
							t.Fatal(n, e)
						}
					}
					return needed
				}
				live := readAll(loc)
				var pinnedBefore, deleted, rewriteProofs int64
				oldActiveIDs := 0
				builder, e := st.newPackBuilder(tierHot, nil, len(live))
				if e != nil {
					t.Fatal(e)
				}
				newLoc := make(map[[32]byte]packLoc, len(live))
				var fixed, eligible int
				var handles packHandles
				start := time.Now()
				for i, rs := range records {
					bytesLive, total := 0, 0
					for _, r := range rs {
						n := int(r.stored) + packRecordBytes
						total += n
						if live[r.sha] {
							bytesLive += n
						}
					}
					if bytesLive == 0 {
						fixed++
						continue
					}
					oldActiveIDs++
					pinnedBefore += disks[i]
					cond := (total-bytesLive)*10 >= total*4 && disks[i] > int64((bytesLive+packFixedBytes+4095)/4096*4096)*2
					if cond {
						eligible++
						deleted += disks[i]
					}
					for _, r := range rs {
						if !live[r.sha] {
							continue
						}
						l := loc[r.sha]
						if !cond {
							newLoc[r.sha] = l
							continue
						}
						p, e := pst.readPackedH(r.sha, l, &handles)
						if e != nil {
							t.Fatal(e)
						}
						builder.addEncoded(r.sha, len(p), p, packCodecRaw)
						rewriteProofs++
					}
				}
				handles.close()
				after, kept := ma383Seal(t, builder, folder, pst, newLoc)
				us := time.Since(start).Microseconds()
				if int64(len(kept)) != rewriteProofs {
					t.Fatal("unproved rewritten outputs")
				}
				live2 := readAll(newLoc)
				if len(live2) != len(live) {
					t.Fatal("retained reachability changed")
				}
				for h := range live {
					if !live2[h] {
						t.Fatal("lost retained page")
					}
				}
				t.Logf("MA383 shape %d scattered %t roots %d live %d old_active %d whole_dead %d eligible %d before_disk %d replacement_disk %d reclaimed_disk %d rewrote_pages %d rewrite_us %d", shape, scattered, len(roots), len(live), oldActiveIDs, fixed, eligible, pinnedBefore, after, deleted-after, rewriteProofs, us)
			})
		}
	}
}
