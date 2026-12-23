package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func coded218Pack(path string) bool {
	return isPackFileName(filepath.Base(path)) && strings.Contains("/"+filepath.ToSlash(path), "/packs/")
}
func coded218Size(root string) (n int64, e error) {
	e = filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() {
			n += allocatedBytes(p)
		}
		return nil
	})
	return
}

// Exact frozen full-image reference only. Native packs use actual DF141
// domain ownership initialization and full pack proof. Nonpack bytes and
// inventory use an independently bound metadata envelope; never used as
// live backup publication, native ownership transfer, or remote repair.
func TestBacklogCoded218FullCapture(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_LZRC131_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	gz, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_LZRC131_ROOT"), "ext94/exact-image-cache/a3.ext4.gz"))
	if e != nil {
		t.Fatal(e)
	}
	for _, family := range []string{"segment", "loose"} {
		t.Run(family, func(t *testing.T) {
			old := smallObjectSegments
			smallObjectSegments = family == "segment"
			defer func() { smallObjectSegments = old }()
			dir := t.TempDir()
			source := filepath.Join(dir, "source")
			s, e := OpenStore(source)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			bodies := map[string][]byte{"large/text": raw[:8<<20], "large/gzip": gz[:8<<20]}
			smalls := 1024
			if family == "loose" {
				smalls = 2048
			}
			for i := 0; i < smalls; i++ {
				bodies[fmt.Sprintf("small/%06d", i)] = []byte(fmt.Sprintf("metadata fixture %09d", i))
			}
			for key, b := range bodies {
				if _, e = seal199Put(s, "b", key, b, "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
			}
			if r, e := s.maintainJournalSeal(1); e != nil || r.NewSegments == 0 {
				t.Fatal(e, r)
			}
			entries, e := s.captureSnapshotEntries("b", "")
			if e != nil {
				t.Fatal(e)
			}
			snap := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
			if e = s.publishSnapshot(snap); e != nil {
				t.Fatal(e)
			}
			s.sealSegments()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			artifact := filepath.Join(dir, "artifact")
			if e = os.MkdirAll(artifact, 0755); e != nil {
				t.Fatal(e)
			}
			img := filepath.Join(artifact, backupImageDir)
			var inv bytes.Buffer
			inv.WriteString(backupInventoryHeader)
			st, e := captureStore(source, img, &inv, nil, nil)
			if e != nil {
				t.Fatal(e)
			}
			isha := sha256.Sum256(inv.Bytes())
			if e = os.WriteFile(filepath.Join(artifact, backupInventoryName), inv.Bytes(), 0644); e != nil {
				t.Fatal(e)
			}
			if e = checkBackupImage(artifact, hex.EncodeToString(isha[:]), int64(inv.Len()), nil); e != nil {
				t.Fatal(e)
			}
			var rows []backupInventoryLine
			if _, _, e = readBackupInventory(filepath.Join(artifact, backupInventoryName), func(l backupInventoryLine) error { rows = append(rows, l); return nil }); e != nil {
				t.Fatal(e)
			}
			// Inventory supplies exact path, order, expected size and digest. No duplicate
			// per-file directory is needed inside the frozen metadata envelope.
			meta := binary.AppendUvarint(nil, uint64(inv.Len()))
			meta = append(meta, inv.Bytes()...)
			var metaRaw, metaAlloc, packAlloc int64
			var nPacks int
			for _, l := range rows {
				if l.dir {
					continue
				}
				p := filepath.Join(img, filepath.FromSlash(l.path))
				a := allocatedBytes(p)
				if coded218Pack(l.path) {
					packAlloc += a
					nPacks++
					continue
				}
				b, e := os.ReadFile(p)
				if e != nil || int64(len(b)) != l.size || sha256.Sum256(b) != l.sum {
					t.Fatal("capture metadata bytes", e, l.path)
				}
				meta = append(meta, b...)
				metaRaw += l.size
				metaAlloc += a
			}
			if nPacks == 0 {
				t.Fatal("no native packs")
			}
			var zipped bytes.Buffer
			w, e := flate.NewWriter(&zipped, 6)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = w.Write(meta); e != nil {
				t.Fatal(e)
			}
			if e = w.Close(); e != nil {
				t.Fatal(e)
			}
			payload := zipped.Bytes()
			metaSHA := sha256.Sum256(meta)
			payloadSHA := sha256.Sum256(payload)
			const k, m = 4, 2
			colLen := ((len(payload) + k*4096 - 1) / (k * 4096)) * 4096
			var cols [k + m][]byte
			var sums [k + m][32]byte
			domains := make([]string, k+m)
			for j := range cols {
				cols[j] = make([]byte, colLen)
				domains[j] = filepath.Join(dir, fmt.Sprintf("domain-%d", j))
				if e = os.MkdirAll(domains[j], 0755); e != nil {
					t.Fatal(e)
				}
			}
			for j := range k {
				a := min(j*colLen, len(payload))
				b := min((j+1)*colLen, len(payload))
				copy(cols[j], payload[a:b])
			}
			started := time.Now()
			for j := range m {
				for i := range k {
					protMulAdd(cols[k+j], cols[i], protCoef(k, k+j, i))
				}
			}
			for j, c := range cols {
				sums[j] = sha256.Sum256(c)
				if e = os.WriteFile(filepath.Join(domains[j], "metadata.col"), c, 0600); e != nil {
					t.Fatal(e)
				}
			}
			descriptor := append([]byte(nil), []byte("ZS3META218")...)
			descriptor = append(descriptor, metaSHA[:]...)
			descriptor = append(descriptor, payloadSHA[:]...)
			descriptor = append(descriptor, isha[:]...)
			descriptor = binary.LittleEndian.AppendUint64(descriptor, uint64(len(meta)))
			descriptor = binary.LittleEndian.AppendUint64(descriptor, uint64(len(payload)))
			descriptor = binary.LittleEndian.AppendUint64(descriptor, uint64(colLen))
			descriptor = binary.LittleEndian.AppendUint64(descriptor, uint64(inv.Len()))
			for _, h := range sums {
				descriptor = append(descriptor, h[:]...)
			}
			descriptorSHA := sha256.Sum256(descriptor)
			for i := 0; i < 3; i++ {
				if e = os.WriteFile(filepath.Join(domains[i], "metadata.desc"), descriptor, 0600); e != nil {
					t.Fatal(e)
				}
			}
			// Use ordinary native initialization under the exclusive lock of the owned
			// captured image, after the original frozen inventory was fully verified.
			lock, e := acquireStoreLock(img, true)
			if e != nil {
				t.Fatal(e)
			}
			if e = protectInit(img, protInitOptions{K: k, M: m, Domains: domains, SharedDevice: true}); e != nil {
				lock.release()
				t.Fatal(e)
			}
			cfg, e := readProtectConfig(img)
			if e != nil {
				lock.release()
				t.Fatal(e)
			}
			places, e := openProtPlaces(img, cfg, true)
			if e != nil {
				lock.release()
				t.Fatal(e)
			}
			var enc protEncodeStats
			touched := map[int]bool{}
			for _, l := range rows {
				if l.dir || !coded218Pack(l.path) {
					continue
				}
				id := strings.TrimSuffix(filepath.Base(l.path), packFileSuffix)
				p := filepath.Join(img, filepath.FromSlash(l.path))
				g := cfg.geom(l.size)
				if e = protEncodePack(p, id, g, false, places, &protSet{id: id, k: g.k, m: g.m, slice: g.slice}, nil, &enc, touched); e != nil {
					places.close()
					lock.release()
					t.Fatal(e)
				}
			}
			for place := range touched {
				if e = syncDir(places.all[place].dir); e != nil {
					places.close()
					lock.release()
					t.Fatal(e)
				}
			}
			places.close()
			lock.release()
			var codedAlloc, metaCoded int64
			for _, domain := range domains {
				n, e := coded218Size(domain)
				if e != nil {
					t.Fatal(e)
				}
				codedAlloc += n
				metaCoded += allocatedBytes(filepath.Join(domain, "metadata.col"))
				if _, e = os.Stat(filepath.Join(domain, "metadata.desc")); e == nil {
					metaCoded += allocatedBytes(filepath.Join(domain, "metadata.desc"))
				}
			}
			t.Logf("family=%s source_files=%d logical=%d native_packs=%d pack_alloc=%d metadata_raw=%d metadata_alloc=%d envelope=%d compressed=%d coded_total_alloc=%d coded_meta_alloc=%d three_original_alloc=%d encode_wall=%s", family, st.Files, st.Bytes, nPacks, packAlloc, metaRaw, metaAlloc, len(meta), len(payload), codedAlloc, metaCoded, 3*(packAlloc+metaAlloc+allocatedBytes(filepath.Join(artifact, backupInventoryName))), time.Since(started))
			// Every missing-domain pair is reconstructed using only surviving
			// column files and a surviving replicated descriptor; no source pack
			// or source metadata is read to construct the recovered image.
			for a := 0; a < k+m; a++ {
				for b := a + 1; b < k+m; b++ {
					t.Run(fmt.Sprintf("%d-%d", a, b), func(t *testing.T) {
						for _, i := range []int{a, b} {
							if e = os.Rename(domains[i], domains[i]+".absent"); e != nil {
								t.Fatal(e)
							}
							defer os.Rename(domains[i]+".absent", domains[i])
						}
						var use []int
						var desc []byte
						var live [k + m][]byte
						for j := range k + m {
							if j == a || j == b {
								continue
							}
							use = append(use, j)
							if desc == nil && j < 3 {
								desc, e = os.ReadFile(filepath.Join(domains[j], "metadata.desc"))
								if e != nil {
									t.Fatal(e)
								}
							}
							live[j], e = os.ReadFile(filepath.Join(domains[j], "metadata.col"))
							if e != nil {
								t.Fatal(e)
							}
						}
						if sha256.Sum256(desc) != descriptorSHA || !bytes.HasPrefix(desc, []byte("ZS3META218")) {
							t.Fatal("descriptor")
						}
						off := len("ZS3META218")
						var wantMeta, wantPayload, wantInv [32]byte
						copy(wantMeta[:], desc[off:off+32])
						off += 32
						copy(wantPayload[:], desc[off:off+32])
						off += 32
						copy(wantInv[:], desc[off:off+32])
						off += 32
						metaN := int(binary.LittleEndian.Uint64(desc[off:]))
						off += 8
						payloadN := int(binary.LittleEndian.Uint64(desc[off:]))
						off += 8
						colN := int(binary.LittleEndian.Uint64(desc[off:]))
						off += 8
						invN := int64(binary.LittleEndian.Uint64(desc[off:]))
						off += 8
						for _, j := range use {
							if len(live[j]) != colN || sha256.Sum256(live[j]) != [32]byte(desc[off+j*32:off+(j+1)*32]) {
								t.Fatal("column", j)
							}
						}
						invMatrix, e := protDecoder(k, use)
						if e != nil {
							t.Fatal(e)
						}
						recovered := make([]byte, k*colN)
						for j := range k {
							for u, c := range use {
								protMulAdd(recovered[j*colN:(j+1)*colN], live[c], invMatrix[j][u])
							}
						}
						recovered = recovered[:payloadN]
						if sha256.Sum256(recovered) != wantPayload {
							t.Fatal("payload hash")
						}
						z := flate.NewReader(bytes.NewReader(recovered))
						plain, e := io.ReadAll(io.LimitReader(z, int64(metaN)+1))
						z.Close()
						if e != nil || len(plain) != metaN || sha256.Sum256(plain) != wantMeta {
							t.Fatal("metadata hash", e)
						}
						n, h := binary.Uvarint(plain)
						if h <= 0 || int64(n) != invN {
							t.Fatal("inventory size")
						}
						plain = plain[h:]
						if sha256.Sum256(plain[:n]) != wantInv {
							t.Fatal("inventory hash")
						}
						dest := filepath.Join(dir, "restored")
						if e = os.MkdirAll(filepath.Join(dest, backupImageDir), 0755); e != nil {
							t.Fatal(e)
						}
						if e = os.WriteFile(filepath.Join(dest, backupInventoryName), plain[:n], 0644); e != nil {
							t.Fatal(e)
						}
						plain = plain[n:]
						readPlaces, e := openProtPlaces(img, cfg, false)
						if e != nil {
							t.Fatal(e)
						}
						defer readPlaces.close()
						sets, e := scanProtSets(readPlaces)
						if e != nil {
							t.Fatal(e)
						}
						at := time.Now()
						_, _, e = readBackupInventory(filepath.Join(dest, backupInventoryName), func(l backupInventoryLine) error {
							p := filepath.Join(dest, backupImageDir, filepath.FromSlash(l.path))
							if l.dir {
								return os.MkdirAll(p, 0755)
							}
							if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
								return e
							}
							if !coded218Pack(l.path) {
								if l.size > int64(len(plain)) {
									return io.ErrUnexpectedEOF
								}
								b := plain[:l.size]
								plain = plain[l.size:]
								if sha256.Sum256(b) != l.sum {
									return fmt.Errorf("file identity")
								}
								return os.WriteFile(p, b, 0644)
							}
							id := strings.TrimSuffix(filepath.Base(l.path), packFileSuffix)
							ss := sets[id]
							if len(ss) != 1 {
								return fmt.Errorf("pack set missing")
							}
							rr, e := openProtSet(ss[0], readPlaces, "")
							if e != nil {
								return e
							}
							defer rr.close()
							f, e := os.Create(p)
							if e != nil {
								return e
							}
							n, e := io.Copy(f, io.NewSectionReader(rr, 0, l.size))
							ce := f.Close()
							if e != nil {
								return e
							}
							if ce != nil {
								return ce
							}
							if n != l.size {
								return io.ErrUnexpectedEOF
							}
							info, _, e := verifyPackFile(p)
							if e != nil {
								return e
							}
							if info.id != id {
								return fmt.Errorf("pack id differs")
							}
							return nil
						})
						if e != nil || len(plain) != 0 {
							t.Fatal(e, len(plain))
						}
						if e = checkBackupImage(dest, hex.EncodeToString(wantInv[:]), invN, nil); e != nil {
							t.Fatal(e)
						}
						rs, e := OpenStore(filepath.Join(dest, backupImageDir))
						if e != nil {
							t.Fatal(e)
						}
						p, e := rs.Verify(true)
						if e != nil || !p.OK() {
							t.Fatal(e, p.Issues)
						}
						for _, key := range []string{"large/text", "large/gzip", "small/000000"} {
							want := bodies[key]
							_, sm, e := rs.headServed("b", key)
							if e != nil {
								t.Fatal(e)
							}
							got, e := rs.readServedRange(sm, 0, int64(len(want)))
							if e != nil || !bytes.Equal(got, want) {
								t.Fatal(key, e)
							}
						}
						rd, e := rs.SnapshotOpenFile(snap.SnapshotID, "large/text")
						if e != nil {
							t.Fatal(e)
						}
						buf := make([]byte, 4096)
						nr, e2 := rd.ReadAt(buf, 0)
						if e2 != nil || nr != len(buf) || !bytes.Equal(buf, raw[:4096]) {
							t.Fatal(nr, e2)
						}
						if e = rs.Close(); e != nil {
							t.Fatal(e)
						}
						t.Logf("family=%s omitted=%d,%d native_packs=%d full_inventory_and_deep=true restore_wall=%s", family, a, b, nPacks, time.Since(at))
						if e = os.RemoveAll(dest); e != nil {
							t.Fatal(e)
						}
					})
				}
			}
		})
	}
}
