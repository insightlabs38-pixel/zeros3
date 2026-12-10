package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA766ReadOutputs(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged_%t", paged), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range 960 {
				_, e := s.PutObject("b", fmt.Sprintf("tree/zone%03d/item%05d.bin", i/32, i), p1cBody(i, 153), "application/x-test", nil)
				mustOK(t, e)
			}
			mustOK(t, s.Close())
			k := sha256.Sum256([]byte("MA766 bounded test metadata"))
			mustOK(t, os.WriteFile(filepath.Join(root, "journal", "metadata-page-key"), k[:], 0600))
			s, e = openStoreWithFeatures(root, true, true, false, false, false, storeResearch{snapshotPages: paged})
			mustOK(t, e)
			defer s.Close()
			es, e := s.captureSnapshotEntries("b", "")
			mustOK(t, e)
			var ids []string
			for n := range 3 {
				id := fmt.Sprintf("0190a000-0000-7000-8000-%012d", 7660+n)
				original := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, SourceBucket: "b", CreatedAt: time.Unix(1810000000+int64(n), 0).UTC(), Entries: es}
				mustOK(t, s.publishSnapshot(original))
				ids = append(ids, id)
				_, want, fi, e := s.readSnapshotFrameStat(id)
				mustOK(t, e)
				canon, e := encodeSnapshotDescriptor(original)
				mustOK(t, e)
				if !bytes.Equal(want, canon) {
					t.Fatal("noncanonical control")
				}
				for _, m := range []struct{ p, f bool }{{false, false}, {false, true}, {true, false}, {true, true}} {
					got, frame, info, e := s.readSnapshotMode(id, m.p, m.f)
					mustOK(t, e)
					if !reflect.DeepEqual(got, original) || (m.p && !bytes.Equal(want, frame)) || (paged && !m.p && frame != nil) {
						t.Fatal("descriptor/frame selection")
					}
					if m.f && (info == nil || !os.SameFile(fi, info) || fi.Size() != info.Size() || !fi.ModTime().Equal(info.ModTime())) || !m.f && info != nil {
						t.Fatal("file metadata selection")
					}
				}
			}
			for _, m := range []struct{ p, f bool }{{false, false}, {false, true}, {true, false}, {true, true}} {
				_, _, _, e := s.readSnapshotMode("0190a000-0000-7000-8000-000000000000", m.p, m.f)
				if !errors.Is(e, errNoSuchSnapshot) {
					t.Fatal("missing snapshot parity")
				}
			}
			lanes := []struct {
				name string
				p, f bool
			}{{"both", true, true}, {"hash_only", false, true}, {"descriptor", false, false}, {"frame", true, false}}
			for r := range 9 {
				for slot := range 8 {
					j := (slot + r) % 8
					m := lanes[j/2]
					fast := j%2 == 1
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0, c0 := time.Now(), ma766CPU()
					n := 0
					for i := range 24 {
						id := ids[i%len(ids)]
						var d snapshotDescriptorV1
						if fast {
							d, _, _, e = s.readSnapshotMode(id, m.p, m.f)
						} else {
							d, _, _, e = s.readSnapshotFrameStat(id)
						}
						mustOK(t, e)
						n += len(d.Entries)
					}
					dur, dc := time.Since(t0), ma766CPU()-c0
					runtime.ReadMemStats(&b)
					if n != 24*len(es) {
						t.Fatal(n)
					}
					t.Logf("MA766 paged=%t lane=%s r=%d fast=%t cpu=%d wall=%d B=%d N=%d", paged, m.name, r, fast, dc, dur.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
			// Verify every mode rejects an ordinary truncated fixture and calls the hook only on success.
			damaged := s.snapshotPath(ids[0])
			buf, e := os.ReadFile(damaged)
			mustOK(t, e)
			mustOK(t, os.WriteFile(damaged, buf[:len(buf)-1], 0600))
			_, _, _, wantErr := s.readSnapshotFrameStat(ids[0])
			if wantErr == nil {
				t.Fatal("invalid fixture")
			}
			for _, m := range lanes {
				_, _, _, e := s.readSnapshotMode(ids[0], m.p, m.f)
				if e == nil || e.Error() != wantErr.Error() {
					t.Fatalf("different validation error: %v != %v", e, wantErr)
				}
			}
		})
	}
}

func ma766CPU() int64 {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		panic(err)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1000000 + r.Utime.Usec + r.Stime.Usec
}
