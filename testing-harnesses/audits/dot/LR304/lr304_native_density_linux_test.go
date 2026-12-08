package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func lr304OneArchive(t *testing.T, s *Store, file string, previous map[string][32]byte) (map[string][32]byte, int) {
	t.Helper()
	f, e := os.Open(file)
	mustOK(t, e)
	defer f.Close()
	g, e := gzip.NewReader(f)
	mustOK(t, e)
	defer g.Close()
	r := tar.NewReader(g)
	result := map[string][32]byte{}
	written := 0
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		if h.Typeflag != tar.TypeReg {
			continue
		}
		_, name, ok := strings.Cut(h.Name, "/")
		name = path.Clean(name)
		if !ok || name == "." || name == ".." || strings.HasPrefix(name, "../") || strings.HasPrefix(name, "/") {
			continue
		}
		if h.Size < 0 || h.Size > 16<<20 {
			t.Fatalf("unpriced real regular file %s has %d bytes", name, h.Size)
		}
		body, e := io.ReadAll(r)
		mustOK(t, e)
		if int64(len(body)) != h.Size {
			t.Fatalf("short archive file: %s", name)
		}
		sum := sha256.Sum256(body)
		if _, ok := result[name]; ok {
			t.Fatalf("duplicate archive path %s", name)
		}
		result[name] = sum
		if before, ok := previous[name]; ok && before == sum {
			continue
		}
		mustPutObject(t, s, "source", name, body, "application/octet-stream", nil)
		written++
	}
	for _, k := range slices.Sorted(maps.Keys(previous)) {
		if _, ok := result[k]; !ok {
			mustOK(t, s.DeleteObject("source", k))
		}
	}
	if len(result) == 0 || written == 0 {
		t.Fatal("real versions not exercised")
	}
	return result, written
}

func TestLR304NativePackIndexBudget(t *testing.T) {
	corpus := os.Getenv("LR304_CORPUS")
	if corpus == "" {
		t.Skip("explicit pinned release corpus required")
	}
	useProductionLayout(t)
	for _, row := range []struct{ family, old, new string }{
		{"curl", "curl-8.22.0.tar.gz", "curl-8.23.0.tar.gz"},
		{"nginx", "nginx-1.26.2.tar.gz", "nginx-1.26.3.tar.gz"},
		{"jq", "jq-1.8.1.tar.gz", "jq-1.8.2.tar.gz"},
	} {
		t.Run(row.family, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("source"))
			old, n0 := lr304OneArchive(t, s, filepath.Join(corpus, row.old), nil)
			tierPublishSnapshot(t, s, "source")
			newest, n1 := lr304OneArchive(t, s, filepath.Join(corpus, row.new), old)
			s.sealSegments()
			q, e := s.Verify(true)
			mustOK(t, e)
			if !q.OK() {
				t.Fatalf("native fixture invalid: %v", q.Issues)
			}
			for k, d := range newest {
				_, b, e := s.GetObject("source", k)
				mustOK(t, e)
				if sha256.Sum256(b) != d {
					t.Fatalf("native current object changed %s", k)
				}
			}
			roots, e := s.computeReachability(false)
			mustOK(t, e)
			if !roots.OK() {
				t.Fatalf("closed native liveness not exact: %v", roots.Issues)
			}
			live := roots.liveSet()
			format := s.formatSnapshot().StoreFormatVersion
			mustOK(t, s.Close())
			files, e := listPackInventory(dir, format)
			mustOK(t, e)
			var packB, storeB, indexB, directB, physicalHeaders, payloadB, records, wide, small, manifestBytes int64
			var checkB [3]int64
			var manifestExport *os.File
			var exportedManifestRows int64
			if out := os.Getenv("LR304_EXPORT"); out != "" {
				mustOK(t, os.MkdirAll(out, 0755))
				var e error
				manifestExport, e = os.Create(filepath.Join(out, row.family+".rows"))
				mustOK(t, e)
				defer manifestExport.Close()
			}
			var codecs [256]int64
			var sizeBins [6]int64
			var inlineRows, inlineStored int64
			ends := [5]uint32{128, 512, 2048, 8192, 65536}
			caps := [3]int{16, 32, 64}
			for _, f := range files {
				info, rows, e := loadPackFile(f.path)
				mustOK(t, e)
				n := int64(len(rows))
				if n == 0 {
					continue
				}
				packB += info.size
				indexB += n * packIndexEntrySize
				physicalHeaders += n * packRecordHeaderSize
				records += n
				rowBytes := int64(45)
				if rows[len(rows)-1].off > math.MaxUint32 {
					rowBytes = 49
					wide++
				}
				directB += rowBytes*n + 16
				for i, k := range caps {
					checkB[i] += 41*n + int64((len(rows)+k-1)/k)*8 + 16
				}
				var input *os.File
				if manifestExport != nil {
					input, e = os.Open(f.path)
					mustOK(t, e)
				}
				for i, r := range rows {
					payloadB += int64(r.stored)
					codecs[r.codec]++
					if live.hasManifest(r.sha) {
						inlineRows++
						inlineStored += int64(r.stored)
						if manifestExport != nil && r.codec == packCodecRaw {
							v := make([]byte, r.stored)
							n, e := input.ReadAt(v, int64(r.off))
							mustOK(t, e)
							if n != len(v) || sha256.Sum256(v) != r.sha {
								t.Fatal("wrong exact inline manifest bytes in research export")
							}
							var head [36]byte
							binary.LittleEndian.PutUint32(head[:4], r.stored)
							copy(head[4:], r.sha[:])
							_, e = manifestExport.Write(head[:])
							mustOK(t, e)
							_, e = manifestExport.Write(v)
							mustOK(t, e)
							exportedManifestRows++
						}
					}
					j := 0
					for j < len(ends) && r.stored > ends[j] {
						j++
					}
					sizeBins[j]++
					if r.stored <= 512 {
						small++
					}
					if physical, ok := func() (uint64, bool) {
						if rowBytes == 49 {
							return r.off, true
						}
						return uint64(uint32(r.off)), r.off <= math.MaxUint32
					}(); !ok || physical != r.off {
						t.Fatalf("narrow direct proof lost offset pack=%s row=%d", f.name, i)
					}
					for _, k := range caps {
						j := i / k * k
						at := rows[j].off
						for p := j; p < i; p++ {
							at += uint64(rows[p].stored) + packRecordHeaderSize
						}
						if at != r.off {
							t.Fatalf("checkpoint proof pack=%s row=%d step=%d got=%d want=%d", f.name, i, k, at, r.off)
						}
					}
				}
				if input != nil {
					mustOK(t, input.Close())
				}
			}
			if manifestExport != nil {
				mustOK(t, manifestExport.Sync())
			}
			e = filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
				if e != nil || d.IsDir() {
					return e
				}
				f, e := d.Info()
				if e != nil {
					return e
				}
				if !f.Mode().IsRegular() {
					return nil
				}
				storeB += f.Size()
				if strings.Contains(filepath.ToSlash(p), "/manifests/") {
					manifestBytes += f.Size()
				}
				return nil
			})
			mustOK(t, e)
			if records < 100 || len(files) == 0 || packB == 0 || storeB < packB || small < 10 {
				t.Fatalf("native sealed population unexpectedly rare: records=%d small=%d packs=%d", records, small, len(files))
			}
			var codecParts []string
			for k, v := range codecs {
				if v != 0 {
					codecParts = append(codecParts, fmt.Sprintf("%d:%d", k, v))
				}
			}
			t.Logf("LR304 nativeRows family=%s codecs=%s inclusiveSizeBins128_512_2K_8K_64K_big=%v inlineManifestRows=%d inlineManifestStored=%d exportedManifestRows=%d", row.family, strings.Join(codecParts, ","), sizeBins, inlineRows, inlineStored, exportedManifestRows)
			t.Logf("LR304 family=%s first=%d latest=%d writes=%d/%d packs=%d wide=%d records=%d storedLE512=%d packB=%d storeB=%d payloadB=%d headerB=%d separateManifestB=%d indexB=%d directB=%d checkpoint16B=%d checkpoint32B=%d checkpoint64B=%d offsets=exact", row.family, len(old), len(newest), n0, n1, len(files), wide, records, small, packB, storeB, payloadB, physicalHeaders, manifestBytes, indexB, directB, checkB[0], checkB[1], checkB[2])
		})
	}
}
