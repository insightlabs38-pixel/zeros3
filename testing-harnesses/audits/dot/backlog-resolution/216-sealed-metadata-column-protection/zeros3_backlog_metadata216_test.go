package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type meta216Record struct {
	path   string
	off, n int
	sum    [32]byte
}

// Immutable reference envelope from an owned closed snapshot of selected
// metadata. This is not a native protection set, live capture or authority.
func TestBacklogMetadata216Columns(t *testing.T) {
	for _, count := range []int{1024, 4096} {
		for _, family := range []string{"segment", "loose"} {
			t.Run(fmt.Sprintf("%d/%s", count, family), func(t *testing.T) {
				old := smallObjectSegments
				if family == "loose" {
					smallObjectSegments = false
				}
				defer func() { smallObjectSegments = old }()
				dir := t.TempDir()
				srcDir := filepath.Join(dir, "src")
				s, e := OpenStore(srcDir)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				var ids []string
				for i := 0; i < count; i++ {
					body := []byte(fmt.Sprintf("immutable metadata fixture body %d group %d", i, i%37))
					if _, e = seal199Put(s, "b", fmt.Sprintf("obj/%06d", i), body, "text/plain", nil); e != nil {
						t.Fatal(e)
					}
					if i+1 == count/2 || i+1 == count {
						rep, e := s.maintainJournalSeal(1)
						if e != nil || rep.NewSegments == 0 {
							t.Fatal(e, rep)
						}
						entries, e := s.captureSnapshotEntries("b", "")
						if e != nil {
							t.Fatal(e)
						}
						d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
						if e = s.publishSnapshot(d); e != nil {
							t.Fatal(e)
						}
						ids = append(ids, d.SnapshotID)
					}
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				files, dirs, _, e := handoffList(srcDir, false)
				if e != nil {
					t.Fatal(e)
				}
				var selected []handoffFile
				var rawBytes, oldOne int64
				for _, f := range files {
					if strings.HasPrefix(f.rel, "journal/"+journalHistoryDir+"/") || f.rel == "journal/"+journalSealDesc || strings.HasPrefix(f.rel, "snapshots/") || strings.HasPrefix(f.rel, "manifests/") {
						selected = append(selected, f)
						rawBytes += f.size
						oldOne += allocatedBytes(filepath.Join(srcDir, f.rel))
					}
				}
				if len(selected) < 4 {
					t.Fatal("native metadata fixture lacked roots", len(selected))
				}
				envelope := append([]byte(nil), []byte("ZS3METAEX1")...)
				envelope = binary.AppendUvarint(envelope, uint64(len(selected)))
				var records []meta216Record
				for _, f := range selected {
					b, e := os.ReadFile(filepath.Join(srcDir, f.rel))
					if e != nil {
						t.Fatal(e)
					}
					sum := sha256.Sum256(b)
					envelope = binary.AppendUvarint(envelope, uint64(len(f.rel)))
					envelope = append(envelope, f.rel...)
					envelope = binary.AppendUvarint(envelope, uint64(len(b)))
					envelope = append(envelope, sum[:]...)
					records = append(records, meta216Record{f.rel, len(envelope), len(b), sum})
					envelope = append(envelope, b...)
				}
				root := sha256.Sum256(envelope)
				const k, m = 4, 2
				colLen := ((len(envelope) + k*4096 - 1) / (k * 4096)) * 4096
				columns := make([][]byte, k+m)
				for j := range columns {
					columns[j] = make([]byte, colLen)
				}
				for j := range k {
					a := min(j*colLen, len(envelope))
					b := min((j+1)*colLen, len(envelope))
					copy(columns[j], envelope[a:b])
				}
				at := time.Now()
				for j := range m {
					for i := range k {
						protMulAdd(columns[k+j], columns[i], protCoef(k, k+j, i))
					}
				}
				encodeWall := time.Since(at)
				var sums [k + m][32]byte
				var codedAllocated int64
				for i, c := range columns {
					sums[i] = sha256.Sum256(c)
					p := filepath.Join(dir, fmt.Sprintf("column-%d", i))
					if e = os.WriteFile(p, c, 0600); e != nil {
						t.Fatal(e)
					}
					codedAllocated += allocatedBytes(p)
				}
				// Independent replicated root/geometry/column hash descriptor.
				descriptor := append([]byte(nil), root[:]...)
				descriptor = binary.AppendUvarint(descriptor, uint64(len(envelope)))
				descriptor = binary.AppendUvarint(descriptor, uint64(colLen))
				descriptor = append(descriptor, k, m)
				for _, h := range sums {
					descriptor = append(descriptor, h[:]...)
				}
				var copiesAllocated int64
				for i := 0; i < 3; i++ {
					p := filepath.Join(dir, fmt.Sprintf("descriptor-%d", i))
					if e = os.WriteFile(p, descriptor, 0600); e != nil {
						t.Fatal(e)
					}
					codedAllocated += allocatedBytes(p)
					p = filepath.Join(dir, fmt.Sprintf("full-copy-%d", i))
					if e = os.WriteFile(p, envelope, 0600); e != nil {
						t.Fatal(e)
					}
					copiesAllocated += allocatedBytes(p)
				}
				t.Logf("family=%s count=%d metadata_files=%d metadata_raw=%d envelope=%d old_three_file_alloc=%d packed_three_alloc=%d coded_alloc=%d encode=%s", family, count, len(selected), rawBytes, len(envelope), 3*oldOne, copiesAllocated, codedAllocated, encodeWall)
				omitted := 0
				var selectedSet = map[string]bool{}
				for _, r := range records {
					selectedSet[r.path] = true
				}
				for a := 0; a < k+m; a++ {
					for b := a + 1; b < k+m; b++ {
						at := time.Now()
						var use []int
						for j := range k + m {
							if j != a && j != b {
								if sha256.Sum256(columns[j]) != sums[j] {
									t.Fatal("column digest mismatch")
								}
								use = append(use, j)
							}
						}
						inv, e := protDecoder(k, use)
						if e != nil {
							t.Fatal(e)
						}
						got := make([]byte, k*colLen)
						for j := range k {
							for u, c := range use {
								protMulAdd(got[j*colLen:(j+1)*colLen], columns[c], inv[j][u])
							}
						}
						got = got[:len(envelope)]
						if sha256.Sum256(got) != root || !bytes.Equal(got, envelope) {
							t.Fatal(a, b, "exact envelope reconstruction")
						}
						for _, r := range records {
							if sha256.Sum256(got[r.off:r.off+r.n]) != r.sum {
								t.Fatal("file digest", r.path)
							}
						}
						t.Logf("family=%s count=%d omitted=%d,%d exact=true decode=%s", family, count, a, b, time.Since(at))
						// Reopen a recovered complete owned store for the three representative
						// two-domain patterns; all remaining data/files are copied unchanged.
						if (a == 0 && b == 1) || (a == 0 && b == 4) || (a == 4 && b == 5) {
							dest := filepath.Join(dir, "restored")
							for _, d := range dirs {
								if e = os.MkdirAll(filepath.Join(dest, d), 0755); e != nil {
									t.Fatal(e)
								}
							}
							if e = os.MkdirAll(dest, 0755); e != nil {
								t.Fatal(e)
							}
							for _, f := range files {
								if selectedSet[f.rel] {
									continue
								}
								b, e := os.ReadFile(filepath.Join(srcDir, f.rel))
								if e != nil {
									t.Fatal(e)
								}
								p := filepath.Join(dest, f.rel)
								if e = os.MkdirAll(filepath.Dir(p), 0755); e != nil {
									t.Fatal(e)
								}
								if e = os.WriteFile(p, b, f.mode); e != nil {
									t.Fatal(e)
								}
							}
							for _, r := range records {
								p := filepath.Join(dest, r.path)
								if e = os.MkdirAll(filepath.Dir(p), 0755); e != nil {
									t.Fatal(e)
								}
								if e = os.WriteFile(p, got[r.off:r.off+r.n], 0600); e != nil {
									t.Fatal(e)
								}
							}
							restored, e := OpenStore(dest)
							if e != nil {
								t.Fatal(e)
							}
							proof, e := restored.Verify(true)
							if e != nil || !proof.OK() {
								t.Fatal(e, proof.Issues)
							}
							for i, id := range ids {
								d, e := restored.readSnapshot(id)
								if e != nil || len(d.Entries) != (i+1)*count/2 {
									t.Fatal(id, e)
								}
								for j := 0; j < 16; j++ {
									idx := j * len(d.Entries) / 16
									key := fmt.Sprintf("obj/%06d", idx)
									want := []byte(fmt.Sprintf("immutable metadata fixture body %d group %d", idx, idx%37))
									rd, e := restored.SnapshotOpenFile(id, key)
									if e != nil {
										t.Fatal(e)
									}
									buf := make([]byte, len(want))
									n, e := rd.ReadAt(buf, 0)
									if e != nil || n != len(buf) || !bytes.Equal(buf, want) {
										t.Fatal(idx, n, e)
									}
								}
							}
							if e = restored.Close(); e != nil {
								t.Fatal(e)
							}
							if e = os.RemoveAll(dest); e != nil {
								t.Fatal(e)
							}
							t.Logf("family=%s count=%d omitted=%d,%d full_native_reopen_deep=true", family, count, a, b)
						}
						omitted++
					}
				}
				if omitted != 15 {
					t.Fatal(omitted)
				}
			})
		}
	}
}
