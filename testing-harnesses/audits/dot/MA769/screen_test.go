package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma769CPU() int64 {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		panic(err)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1000000 + r.Utime.Usec + r.Stime.Usec
}

func TestMA769NativePages(t *testing.T) {
	namesBody, e := os.ReadFile(os.Getenv("MA769_NAMES"))
	mustOK(t, e)
	names := strings.Split(strings.TrimSpace(string(namesBody)), "\n")
	if len(names) != 2880 {
		t.Fatal("real name corpus")
	}
	for _, paged := range []bool{true, false} {
		t.Run(fmt.Sprintf("paged_%t", paged), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range 960 {
				_, e := s.PutObject("b", names[i*3], p1cBody(i, 1078), "application/x-test", nil)
				mustOK(t, e)
			}
			mustOK(t, s.Close())
			k := sha256.Sum256([]byte("MA769 page fixture"))
			mustOK(t, os.WriteFile(filepath.Join(root, "journal", "metadata-page-key"), k[:], 0600))
			s, e = openStoreWithFeatures(root, true, true, false, false, false, storeResearch{snapshotPages: paged})
			mustOK(t, e)
			defer s.Close()
			es, e := s.captureSnapshotEntries("b", "")
			mustOK(t, e)
			var wanted []snapshotDescriptorV1
			for i := range 3 {
				id := fmt.Sprintf("0190a000-0000-7000-8000-%012d", 769000+i)
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, SourceBucket: "b", CreatedAt: time.Unix(1810000000+int64(i), 0).UTC(), Entries: es}
				mustOK(t, s.publishSnapshot(d))
				wanted = append(wanted, d)
			}
			if paged {
				dir := filepath.Join(root, snapshotPagesDir)
				ff, e := os.ReadDir(dir)
				mustOK(t, e)
				leaves := 0
				for _, f := range ff {
					raw, e := os.ReadFile(filepath.Join(dir, f.Name()))
					mustOK(t, e)
					ma769Slab = false
					level, w, e := decodeMetadataPage(bytes.Clone(raw))
					mustOK(t, e)
					ma769Slab = true
					lv, x, e := decodeMetadataPage(raw)
					mustOK(t, e)
					clear(raw)
					if lv != level || !reflect.DeepEqual(w, x) {
						t.Fatal("page ownership/parity")
					}
					if lv == 0 && len(x) > 1 {
						leaves++
						first, second := x[0].object, x[1].object
						left, right := *first, *second
						first.size++
						if first == second || *second != right || *w[0].object != left {
							t.Fatal("row identities alias")
						}
					}
				}
				if leaves == 0 {
					t.Fatal("no leaf fixture")
				}
			}
			s.writeMetadataPages = true
			mustOK(t, s.nsConsolidate(true))
			ma769Slab, ma769StackCompare = false, false
			exactArchive, e := s.verifyMetadataPages()
			mustOK(t, e)
			if exactArchive.Rows != 960 {
				t.Fatal("archive row count")
			}
			for _, lane := range []string{"scan", "archive"} {
				if lane == "archive" && !paged {
					continue
				}
				for r := range 9 {
					maxMode := 2
					if lane == "archive" {
						maxMode = 4
					}
					for slot := range maxMode {
						m := (slot + r) % maxMode
						ma769Slab, ma769StackCompare = m&1 != 0, m&2 != 0
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						w, c := time.Now(), ma769CPU()
						var out []snapshotDescriptorV1
						for range 9 {
							if lane == "archive" {
								got, e := s.verifyMetadataPages()
								mustOK(t, e)
								if got != exactArchive {
									t.Fatal("archive parity")
								}
							} else {
								var issues []VerifyIssue
								out, issues = s.scanSnapshots()
								if len(issues) != 0 || len(out) != 3 {
									t.Fatal("scanner result")
								}
							}
						}
						wall, cpu := time.Since(w), ma769CPU()-c
						runtime.ReadMemStats(&b)
						if lane == "scan" && !reflect.DeepEqual(out, wanted) {
							t.Fatal("descriptor parity")
						}
						t.Logf("MA769 paged=%t lane=%s r=%d mode=%d cpu=%d wall=%d B=%d N=%d", paged, lane, r, m, cpu, wall.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					}
				}
			}
			ma769Slab, ma769StackCompare = false, false
		})
	}
}
