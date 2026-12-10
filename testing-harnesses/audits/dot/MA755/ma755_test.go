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
	"testing"
	"time"
)

func TestMA755DecodeEntries(t *testing.T) {
	p := os.Getenv("MA755_NAMES")
	if p == "" {
		t.Skip("set MA755_NAMES")
	}
	raw, e := os.ReadFile(p)
	mustOK(t, e)
	names := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(names) != 2880 {
		t.Fatal("key corpus")
	}
	defer func() { ma755Cap = 0 }()
	for _, fixture := range []struct {
		n     int
		paged bool
	}{{960, false}, {0, true}, {32, true}, {960, true}, {6144, true}} {
		t.Run(fmt.Sprintf("%d-%t", fixture.n, fixture.paged), func(t *testing.T) {
			root := t.TempDir()
			w, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, w.CreateBucket("b"))
			for i := range fixture.n {
				k := fmt.Sprintf("prefix/%02d/", i/len(names)) + names[i%len(names)]
				_, e = w.PutObject("b", k, p1cBody(i, 111), "x/object", nil)
				mustOK(t, e)
			}
			if fixture.paged {
				mustOK(t, w.Close())
				k := sha256.Sum256([]byte("paged MA755 fixture metadata key"))
				mustOK(t, os.WriteFile(filepath.Join(root, "journal", "metadata-page-key"), k[:], 0600))
				w, e = openStoreWithFeatures(root, true, true, false, false, false, storeResearch{snapshotPages: true})
				mustOK(t, e)
			}
			defer w.Close()
			entries, e := w.captureSnapshotEntries("b", "")
			mustOK(t, e)
			if len(entries) != fixture.n {
				t.Fatal("incorrect source count")
			}
			var expected []snapshotDescriptorV1
			for i := range 2 {
				id := fmt.Sprintf("0190a000-0000-7000-8000-%012d", 7550+i)
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, SourceBucket: "b", CreatedAt: time.Unix(1810000000+int64(i), 0).UTC(), Entries: entries}
				mustOK(t, w.publishSnapshot(d))
				expected = append(expected, d)
				raw, e := os.ReadFile(w.snapshotPath(id))
				mustOK(t, e)
				if bytes.HasPrefix(raw, []byte(snapshotPagesMagic)) != fixture.paged {
					t.Fatal("wrong physical representation")
				}
			}
			ma755Cap = 0
			for _, capacity := range []int{0, 256, 2048, 4096} {
				ma755Cap = capacity
				for _, d := range expected {
					got, portable, e := w.readSnapshotFrame(d.SnapshotID)
					mustOK(t, e)
					want, e := encodeSnapshotDescriptor(d)
					mustOK(t, e)
					if !reflect.DeepEqual(got, d) || !bytes.Equal(want, portable) {
						t.Fatal("direct byte identity")
					}
				}
			}
			for round := range 9 {
				for slot := range 4 {
					ma755Cap = []int{0, 256, 2048, 4096}[(round+slot)%4]
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0, c0 := time.Now(), df61CPU()
					reps := 12
					if fixture.n > 4096 {
						reps = 4
					}
					if fixture.n < 100 {
						reps = 96
					}
					for range reps {
						q, issues := w.scanSnapshots()
						if len(issues) > 0 || len(q) != len(expected) {
							t.Fatal("scan outputs")
						}
						if len(q[0].Entries) != fixture.n || len(q[1].Entries) != fixture.n {
							t.Fatal("entry counts")
						}
					}
					wall, cpu := time.Since(t0), df61CPU()-c0
					runtime.ReadMemStats(&b)
					q, issues := w.scanSnapshots()
					if len(issues) > 0 || !reflect.DeepEqual(q, expected) {
						t.Fatal("exact snapshot evidence")
					}
					t.Logf("MA755 paged=%t rows=%d round=%d slot=%d size=%d reps=%d cpu_us=%d wall_us=%d alloc_B=%d", fixture.paged, fixture.n, round, slot, ma755Cap, reps, cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
