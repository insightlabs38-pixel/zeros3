package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

var ma26desc snapshotDescriptorV1
var ma26legacy []byte
var ma26journal *journalReport

func ma26Store(t testing.TB) *Store {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
func ma26Descriptor(n int, dense bool) snapshotDescriptorV1 {
	v := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: "01900000-0000-7000-8000-000000008831", CreatedAt: time.Unix(1800011502, 0).UTC(), SourceBucket: "official", SourcePrefix: "capture"}
	v.Entries = make([]snapshotEntryV1, n)
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("capture/path-%02d/shape/entry-%08d-η&\u2028", i%93, i)
		if dense {
			key += fmt.Sprintf("/%x", sha256.Sum256([]byte("extra:"+key)))
		}
		s := sha256.Sum256([]byte(key))
		e := snapshotEntryV1{Key: key, ManifestUUID: fmt.Sprintf("01900000-0000-7000-8000-%012x", i+1), ManifestSHA256: fmt.Sprintf("%x", s), Size: int64(i) * 8, ContentType: "data/record-catalog", ETag: fmt.Sprintf("%x", s[:16])}
		if i%18 == 0 {
			e.ETag += ";multipart-2"
		}
		v.Entries[i] = e
	}
	slices.SortFunc(v.Entries, func(a, b snapshotEntryV1) int { return strings.Compare(a.Key, b.Key) })
	return v
}
func ma26WriteSnapshots(t testing.TB, n, copies int, paged, dense bool) (*Store, []snapshotDescriptorV1) {
	s := ma26Store(t)
	if paged {
		if e := s.enableSnapshotPages(); e != nil {
			t.Fatal(e)
		}
	}
	docs := make([]snapshotDescriptorV1, copies)
	for i := range docs {
		d := ma26Descriptor(n, dense)
		d.SnapshotID = fmt.Sprintf("01900000-0000-7000-9000-%012x", i+1)
		if i > 0 && len(d.Entries) > 0 {
			d.Entries[n/2].Size += int64(i)
		}
		if e := s.publishSnapshot(d); e != nil {
			t.Fatal(e)
		}
		docs[i] = d
	}
	return s, docs
}

func TestMA26SnapshotExact(t *testing.T) {
	for _, paged := range []bool{false, true} {
		for _, n := range []int{0, 1, 64, 512, 4096} {
			t.Run(fmt.Sprintf("%t/%d", paged, n), func(t *testing.T) {
				s, docs := ma26WriteSnapshots(t, n, 2, paged, n%2 == 0)
				for _, d := range docs {
					expect, e := encodeSnapshotDescriptor(d)
					if e != nil {
						t.Fatal(e)
					}
					got, meta, e := s.readSnapshotStat(d.SnapshotID)
					if e != nil || meta == nil || !reflect.DeepEqual(got, d) {
						t.Fatal("descriptor-only/stat mismatch", e)
					}
					claimed, frame, e := s.readSnapshotFrame(d.SnapshotID)
					if e != nil || !bytes.Equal(frame, expect) || !reflect.DeepEqual(claimed, d) {
						t.Fatal("portable frame mismatch", e)
					}
					summarized, e := s.readSnapshot(d.SnapshotID)
					if e != nil || !reflect.DeepEqual(summarized, d) {
						t.Fatal("read snapshot mismatch", e)
					}
					t.Logf("IDENTITY,%t,%d,%d,%x", paged, n, len(frame), sha256.Sum256(frame))
				}
				touched := map[[32]byte]bool{}
				got, issues := s.scanSnapshotsWithPages(func(x [32]byte) { touched[x] = true })
				if len(issues) != 0 || !reflect.DeepEqual(got, docs) || paged && len(touched) == 0 || !paged && len(touched) != 0 {
					t.Fatal("catalog mismatch", issues, len(got), len(touched))
				}
			})
		}
	}
}

func BenchmarkMA26SnapshotRead(b *testing.B) {
	for _, n := range []int{64, 1024, 8192} {
		for _, paged := range []bool{false, true} {
			s, d := ma26WriteSnapshots(b, n, 1, paged, false)
			name := d[0].SnapshotID
			for _, portable := range []bool{false, true} {
				b.Run(fmt.Sprintf("%d/%t/%t", n, paged, portable), func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						var e error
						if portable {
							ma26desc, ma26legacy, e = s.readSnapshotFrame(name)
						} else {
							ma26desc, e = s.readSnapshot(name)
						}
						if e != nil || len(ma26desc.Entries) != n {
							b.Fatal(e)
						}
					}
				})
			}
		}
	}
}
func BenchmarkMA26Catalog(b *testing.B) {
	for _, n := range []int{32, 128, 1024} {
		s, _ := ma26WriteSnapshots(b, n, 8, true, false)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				r, e := s.listSnapshots()
				if e != nil || len(r) != 8 {
					b.Fatal(e)
				}
			}
		})
	}
}

func ma26JournalSetup(t testing.TB, n int, grouped bool) string {
	t.Helper()
	if grouped {
		t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	} else {
		t.Setenv("ZEROS3_JOURNAL_FORMAT", "")
	}
	s := ma26Store(t)
	for i := 0; i < n; i++ {
		if e := s.CreateBucket(fmt.Sprintf("fixture-bucket-%06d", i)); e != nil {
			t.Fatal(e)
		}
	}
	if e := s.Close(); e != nil {
		t.Fatal(e)
	}
	return s.root
}
func TestMA26JournalExact(t *testing.T) {
	for _, n := range []int{0, 128, 1024, 4096} {
		for _, grouped := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/%t", n, grouped), func(t *testing.T) {
				path := ma26JournalSetup(t, n, grouped)
				a, e := inspectJournal(path)
				b, er := ma26Stock_inspectJournal(path)
				if e != nil || er != nil || !reflect.DeepEqual(a, b) {
					t.Fatalf("healthy journal result differed: %v/%v\n%+v\n%+v", e, er, a, b)
				}
				raw, e := os.ReadFile(filepath.Join(path, "journal", "visibility.log"))
				if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != a.SHA256 || int64(len(raw)) != a.Bytes || a.Damage != nil {
					t.Fatal(e, "independent journal SHA or count")
				}
				t.Logf("JOURNAL,%t,%d,%d,%d,%d,%s", grouped, n, a.ValidFrames, a.Bytes, a.ValidEnd, a.SHA256)
			})
		}
	}
}
func BenchmarkMA26JournalInspect(b *testing.B) {
	for _, n := range []int{64, 1024, 8192} {
		for _, grouped := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/%t", n, grouped), func(b *testing.B) {
				path := ma26JournalSetup(b, n, grouped)
				b.ReportAllocs()
				for b.Loop() {
					var e error
					ma26journal, e = inspectJournal(path)
					if e != nil || ma26journal.Damage != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}

func TestMA26PersistJournals(t *testing.T) {
	root := os.Getenv("MA26_JOURNALS")
	if root == "" {
		t.Skip("persistent synthetic fixture not requested")
	}
	if e := os.MkdirAll(root, 0700); e != nil {
		t.Fatal(e)
	}
	for _, n := range []int{64, 1024, 8192} {
		for _, grouped := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/%t", n, grouped), func(t *testing.T) {
				dst := filepath.Join(root, fmt.Sprintf("%d-%t", n, grouped))
				if _, e := os.Stat(dst); !os.IsNotExist(e) {
					t.Fatalf("refusing to replace fixture %s (%v)", dst, e)
				}
				if grouped {
					t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
				} else {
					t.Setenv("ZEROS3_JOURNAL_FORMAT", "")
				}
				s, e := OpenStore(dst)
				if e != nil {
					t.Fatal(e)
				}
				for i := 0; i < n; i++ {
					if e := s.CreateBucket(fmt.Sprintf("fixture-bucket-%06d", i)); e != nil {
						t.Fatal(e)
					}
				}
				if e := s.Close(); e != nil {
					t.Fatal(e)
				}
				r, e := ma26Stock_inspectJournal(dst)
				if e != nil || r.Damage != nil {
					t.Fatal(e)
				}
				t.Logf("FIXTURE,%d,%t,%d,%d,%s", n, grouped, r.Bytes, r.ValidFrames, r.SHA256)
			})
		}
	}
}
