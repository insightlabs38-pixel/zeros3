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

func ma767CPU() int64 {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		panic(err)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1000000 + r.Utime.Usec + r.Stime.Usec
}

func TestMA767PublishFrameSource(t *testing.T) {
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	for i := range 960 {
		_, e := s.PutObject("b", fmt.Sprintf("tree/g%03d/path%05d", i/32, i), p1cBody(i, 153), "application/x-test", nil)
		mustOK(t, e)
	}
	mustOK(t, s.Close())
	k := sha256.Sum256([]byte("MA767 native fixture"))
	mustOK(t, os.WriteFile(filepath.Join(root, "journal", "metadata-page-key"), k[:], 0600))
	r1 := t.TempDir()
	mustOK(t, os.CopyFS(r1, os.DirFS(root)))
	other, e := openStoreWithFeatures(r1, true, true, false, false, false, storeResearch{snapshotPages: true})
	mustOK(t, e)
	defer other.Close()
	s, e = openStoreWithFeatures(root, true, true, false, false, false, storeResearch{snapshotPages: true})
	mustOK(t, e)
	defer s.Close()
	es, e := s.captureSnapshotEntries("b", "")
	mustOK(t, e)
	makeD := func(id int, entries []snapshotEntryV1) snapshotDescriptorV1 {
		return snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: fmt.Sprintf("0190a000-0000-7000-8000-%012d", id), SourceBucket: "b", CreatedAt: time.Unix(1810000000, 0).UTC(), Entries: entries}
	}
	for _, sh := range []string{"repeat", "fresh", "legacy", "fallback", "empty"} {
		t.Run(sh, func(t *testing.T) {
			s.writeSnapshotPages = sh != "legacy"
			other.writeSnapshotPages = sh != "legacy"
			entries := es
			if sh == "fallback" {
				entries = append([]snapshotEntryV1(nil), es[:1]...)
				entries[0].ContentType = strings.Repeat("x", metaPageLimit)
			}
			if sh == "empty" {
				entries = entries[:0]
			}
			d := makeD(766000, entries)
			hook := fb02SnapshotDecodes(t)
			if sh == "repeat" || sh == "fresh" {
				mustOK(t, other.publishSnapshot(d))
			}
			mustOK(t, s.publishSnapshot(d))
			want, e := os.ReadFile(s.snapshotPath(d.SnapshotID))
			mustOK(t, e)
			mustOK(t, s.publishSnapshotDeferred(d))
			got, e := os.ReadFile(s.snapshotPath(d.SnapshotID))
			mustOK(t, e)
			if !bytes.Equal(got, want) {
				t.Fatal("stored bytes differ")
			}
			if (sh == "repeat" || sh == "fresh") && !bytes.HasPrefix(got, []byte(snapshotPagesMagic)) {
				t.Fatal("missing native pages")
			}
			if (sh == "fallback" || sh == "legacy") && !bytes.HasPrefix(got, []byte(snapshotMagic)) {
				t.Fatal("missing portable path")
			}
			desc, frame, e := s.readSnapshotFrame(d.SnapshotID)
			mustOK(t, e)
			canon, e := encodeSnapshotDescriptor(d)
			mustOK(t, e)
			if !reflect.DeepEqual(desc, d) || !bytes.Equal(frame, canon) || hook.Load() != 1 {
				t.Fatal("roundtrip differs")
			}
			if sh == "fallback" || sh == "empty" {
				return
			}
			for r := range 9 {
				var next [4][2]snapshotDescriptorV1
				for i := range next {
					for j := range 2 {
						ed := entries
						if sh == "fresh" {
							ed = append([]snapshotEntryV1(nil), entries...)
							for idx := range ed {
								ed[idx].Key = fmt.Sprintf("r%02d/i%d/l%d/%s", r, i, 0, ed[idx].Key)
							}
						}
						next[i][j] = makeD(7670000+r*100+i, ed)
					}
				}
				for slot := range 2 {
					j := (slot + r) % 2
					fast := j == 1
					use := s
					if slot == 1 {
						use = other
					}
					runtime.GC()
					runtime.GC() // clear prior sync.Pool generations first
					// Warm the same serializer with the same input in both lanes.
					// This setup allocates but doesn't touch either native store.
					maxD := next[len(next)-1][j]
					_, err := snapshotDescriptorPayload(maxD)
					mustOK(t, err)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					w, cpu := time.Now(), ma767CPU()
					for i := range next {
						if fast {
							e = use.publishSnapshotDeferred(next[i][j])
						} else {
							e = use.publishSnapshot(next[i][j])
						}
						mustOK(t, e)
					}
					dur, dc := time.Since(w), ma767CPU()-cpu
					runtime.ReadMemStats(&b)
					t.Logf("MA767 shape=%s r=%d fast=%t cpu=%d wall=%d B=%d N=%d", sh, r, fast, dc, dur.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
				for _, pair := range next {
					a, e := os.ReadFile(s.snapshotPath(pair[0].SnapshotID))
					mustOK(t, e)
					b, e := os.ReadFile(other.snapshotPath(pair[1].SnapshotID))
					mustOK(t, e)
					if !bytes.Equal(a, b) {
						t.Fatal("paired publication bytes differ")
					}
				}
			}
		})
	}
}
