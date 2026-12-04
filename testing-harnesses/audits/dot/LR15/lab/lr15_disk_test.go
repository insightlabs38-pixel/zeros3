package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func lr15Stat(t testing.TB, name string) (int, int) {
	t.Helper()
	f, e := os.Stat(name)
	if e != nil {
		t.Fatal(e)
	}
	x, ok := f.Sys().(*syscall.Stat_t)
	if !ok {
		t.Fatal("this receipt requires Linux file block counts")
	}
	return int(f.Size()), int(x.Blocks) * 512
}

func lr15Ingest(s *Store, bucket, key string, data []byte) (*objectEntry, error) {
	defer s.beginOp()()
	i, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
	if e != nil {
		return nil, e
	}
	return s.commitIngested(bucket, key, i, "application/octet-stream", nil, putCondition{})
}

func TestLR15Disk(t *testing.T) {
	sizes := []int{64}
	if os.Getenv("LR15_PHASE") == "holdout" {
		sizes = []int{64, 512, 2048}
	}
	for _, n := range sizes {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e := s.enableSnapshotPages(); e != nil {
				t.Fatal(e)
			}
			for _, bucket := range []string{"namespace", "restored"} {
				if e := s.CreateBucket(bucket); e != nil {
					t.Fatal(e)
				}
			}
			expectedBody := make(map[string][32]byte, n)
			for i := 0; i < n; i++ {
				key := fmt.Sprintf("captured/package-%02d/object-%08d-å.txt", i%16, i)
				data := []byte(fmt.Sprintf("physical snapshot for record %d\n", i))
				expectedBody[key] = sha256.Sum256(data)
				if _, e := lr15Ingest(s, "namespace", key, data); e != nil {
					t.Fatal(e)
				}
			}
			rows, e := s.captureSnapshotEntries("namespace", "captured")
			if e != nil || len(rows) != n {
				t.Fatal(len(rows), e)
			}
			d := lr15Desc(rows)
			d.SourceBucket, d.SourcePrefix = "namespace", "captured"
			if e := s.publishSnapshot(d); e != nil {
				t.Fatal(e)
			}
			_, exact, e := s.readSnapshotFrame(d.SnapshotID)
			if e != nil {
				t.Fatal(e)
			}
			path := s.snapshotPath(d.SnapshotID)
			index, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			ix, e := decodeSnapshotPageIndex(index)
			if e != nil {
				t.Fatal(e)
			}
			official := lr15Pages{}
			all, e := lr15Full(index, func(h lr15Digest) ([]byte, error) {
				data, e := os.ReadFile(filepath.Join(s.root, snapshotPagesDir, hex.EncodeToString(h[:])))
				if e == nil {
					official[h] = bytes.Clone(data)
				}
				return data, e
			})
			if e != nil || !bytes.Equal(all, exact) {
				t.Fatal("official physical snapshot differs", e)
			}
			nativeLogical, nativePhys := lr15Stat(t, path)
			for h := range official {
				a, b := lr15Stat(t, filepath.Join(s.root, snapshotPagesDir, hex.EncodeToString(h[:])))
				nativeLogical += a
				nativePhys += b
			}

			temp := t.TempDir()
			gz := lr15WrapPages(official, gzip.BestCompression)
			gzipLogical, gzipPhys := lr15Stat(t, path)
			for h, b := range gz {
				dst := filepath.Join(temp, hex.EncodeToString(h[:]))
				if e := os.WriteFile(dst, b, 0600); e != nil {
					t.Fatal(e)
				}
				a, z := lr15Stat(t, dst)
				gzipLogical += a
				gzipPhys += z
			}
			warmPack := func(name string, pageLayout lr15Packed) (lr15Read, *lr15Tally, int, int) {
				packpath := filepath.Join(temp, name)
				prefix := append(bytes.Clone(index), pageLayout.root[:]...)
				prefix = append(prefix, pageLayout.directory...)
				if e := os.WriteFile(packpath, append(prefix, pageLayout.body...), 0600); e != nil {
					t.Fatal(e)
				}
				logical, physical := lr15Stat(t, packpath)
				at := time.Now()
				linked, e := os.Open(packpath)
				if e != nil {
					t.Fatal(e)
				}
				t.Cleanup(func() { linked.Close() })
				opened := make([]byte, len(prefix))
				if _, e := linked.ReadAt(opened, 0); e != nil || !bytes.Equal(opened[:len(index)], index) {
					t.Fatal("packed root bytes", e)
				}
				var anchored lr15Digest
				copy(anchored[:], opened[len(index):len(index)+32])
				if anchored != pageLayout.root {
					t.Fatal("packed directory root differs")
				}
				tally := &lr15Tally{}
				read, e := lr15OpenIndex(opened[len(index)+32:], pageLayout.root, io.NewSectionReader(linked, int64(len(prefix)), int64(len(pageLayout.body))), len(pageLayout.body), tally)
				if e != nil {
					t.Fatal(e)
				}
				t.Logf("OPEN,%d,%s,%d,%d", n, name, len(opened), time.Since(at).Nanoseconds())
				return read, tally, logical, physical
			}
			rawPack, rawTally, rawLogical, rawPhys := warmPack("packed-native", lr15Join(official, false))
			packed, packTally, packLogical, packPhys := warmPack("packed-gzip", lr15Join(gz, true))

			fromPacked, e := lr15Full(index, packed)
			if e != nil || !bytes.Equal(fromPacked, exact) {
				t.Fatal("physical packed native descriptor mismatch", e)
			}

			fileReader := func(path string, zipped bool, t *lr15Tally) lr15Read {
				return func(h lr15Digest) ([]byte, error) {
					b, e := os.ReadFile(filepath.Join(path, hex.EncodeToString(h[:])))
					if e != nil {
						return nil, e
					}
					t.bytes += len(b)
					t.reads++
					if zipped {
						return lr15Unwrap(b)
					}
					return b, nil
				}
			}
			nt, gt := &lr15Tally{}, &lr15Tally{}
			arms := []struct {
				name              string
				r                 lr15Read
				t                 *lr15Tally
				logical, physical int
			}{
				{"native", fileReader(filepath.Join(s.root, snapshotPagesDir), false, nt), nt, nativeLogical, nativePhys},
				{"gzip-files", fileReader(temp, true, gt), gt, gzipLogical, gzipPhys},
				{"packed-native", rawPack, rawTally, rawLogical, rawPhys},
				{"packed-gzip", packed, packTally, packLogical, packPhys},
			}
			keys := lr15Points(rows, 129)
			for rep := 0; rep < 5; rep++ {
				for i := range arms {
					if rep%2 == 1 {
						i = len(arms) - 1 - i
					}
					a := arms[i]
					*a.t = lr15Tally{}
					start := time.Now()
					for _, k := range keys {
						got, ok, e := lr15Point(ix.root, []byte(k), a.r)
						want, exp, _ := lr15BSearch(rows, k)
						if e != nil || ok != exp || got != want {
							t.Fatal("verified local disk lookup", a.name, k, e)
						}
					}
					ns := time.Since(start).Nanoseconds()
					t.Logf("DISK,%d,%s,%d,%d,%d,%d,%d,%d", n, a.name, rep, a.logical, a.physical, a.t.bytes, a.t.reads, ns)
				}
			}

			// Replay the reconstructed portable descriptor through the native
			// restore path under a distinct test snapshot identifier.
			clinical, e := decodeSnapshotDescriptor(fromPacked)
			if e != nil {
				t.Fatal(e)
			}
			clinical.SnapshotID = "01900000-0000-7000-8000-000000006631"
			copyOf, e := encodeSnapshotDescriptor(clinical)
			if e != nil {
				t.Fatal(e)
			}
			if e := s.publishSnapshotFrame(clinical.SnapshotID, copyOf); e != nil {
				t.Fatal(e)
			}
			if n <= 512 {
				creds := Credentials{AccessKeyID: "lr15-own-fixture", SecretAccessKey: "lr15-local-key"}
				srv := httptest.NewServer(NewServer(s, creds, defaultRegion))
				defer srv.Close()
				src := syncClientConfig{Endpoint: srv.URL, Bucket: "namespace", Creds: creds, Region: defaultRegion, HTTPClient: srv.Client()}
				dst := src
				dst.Bucket = "restored"
				got, e := restoreNamespace(restoreNamespaceConfig{Snapshot: src, SnapshotID: clinical.SnapshotID, Dest: dst, DestPrefix: "copy"})
				if e != nil || !got.OK() || got.Replicated != n {
					t.Fatalf("normal native restore from roundtripped descriptor: %+v %v", got, e)
				}
				for i, row := range rows {
					dst.Key = "copy/" + strings.TrimPrefix(row.Key, "captured/")
					ok, etag, id, e := describeSyncDestination(dst)
					if e != nil || !ok || etag != row.ETag || id.size != row.Size || !id.known || id.sha != expectedBody[row.Key] {
						t.Fatalf("native restore row %d %s %v", i, row.Key, e)
					}
				}
				t.Logf("RESTORE,%d,%d,%x", n, got.Replicated, sha256.Sum256(fromPacked))
			}
		})
	}
}
func TestLR15EpochReuse(t *testing.T) {
	families := []string{"dev"}
	if os.Getenv("LR15_PHASE") == "holdout" {
		families = []string{"go", "kube", "python"}
	}
	for _, fam := range families {
		base := lr15Corpus(t, fam)
		n := min(16384, len(base))
		for _, geometry := range []string{"front-insert", "sparse-rewrites"} {
			t.Run(fam+"/"+geometry, func(t *testing.T) {
				p := lr15Desc(base[:n])
				q := p
				q.Entries = slices.Clone(p.Entries)
				q.SnapshotID = "01900000-0000-7000-8000-000000004919"
				if geometry == "front-insert" {
					row := q.Entries[0]
					row.Key = "!first-valid-record"
					q.Entries = append([]snapshotEntryV1{row}, q.Entries...)
				} else {
					for i := 17; i < len(q.Entries); i += 311 {
						q.Entries[i].Size++
						q.Entries[i].ETag = "updated-" + q.Entries[i].ETag
					}
				}
				a, e := lr15Build(p)
				if e != nil {
					t.Fatal(e)
				}
				b, e := lr15Build(q)
				if e != nil {
					t.Fatal(e)
				}
				gza, gzb := lr15WrapPages(a.pages, gzip.BestCompression), lr15WrapPages(b.pages, gzip.BestCompression)
				union, uZip := make(lr15Pages), make(lr15Pages)
				for k, v := range a.pages {
					union[k] = v
					uZip[k] = gza[k]
				}
				for k, v := range b.pages {
					if prior, ok := union[k]; ok && !bytes.Equal(v, prior) {
						t.Fatal("native duplicate address lost exact bytes")
					}
					union[k] = v
					uZip[k] = gzb[k]
				}
				var count int
				for k := range b.pages {
					if _, ok := a.pages[k]; ok {
						count++
					}
				}
				raw, rawPhys := lr15Sizes(union)
				zip, zipPhys := lr15Sizes(uZip)
				pack := lr15Join(uZip, true)
				headers := len(a.index) + len(b.index)
				combined := headers + len(pack.body) + len(pack.directory) + 32
				physicalHeaders := lr15Round(len(a.index)) + lr15Round(len(b.index))
				t.Logf("EPOCH,%s,%s,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d", fam, geometry, n, len(a.pages), len(b.pages), count, len(union), raw+headers, rawPhys+physicalHeaders, zip+headers, zipPhys+physicalHeaders, combined, lr15Round(combined))
			})
		}
	}
}
