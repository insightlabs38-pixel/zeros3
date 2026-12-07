package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA378PagedSnapshotProof(t *testing.T) {
	src, id := bundleFixture(t, map[string][]byte{"piece": genRandomBytes(378, 8192)})
	s, e := OpenStore(src)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	d, _, e := s.readSnapshotFrame(id)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	row := d.Entries[0]
	d.SnapshotID = newUUIDv7()
	rows := 32768
	if testing.Short() {
		rows = 4096
	}
	d.Entries = make([]snapshotEntryV1, rows)
	for i := range d.Entries {
		x := row
		x.Key = fmt.Sprintf("name/%08d", i)
		d.Entries[i] = x
	}
	want, e := encodeSnapshotDescriptor(d)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.publishSnapshot(d); e != nil {
		t.Fatal(e)
	}
	raw := fileBytes(t, s.snapshotPath(d.SnapshotID))
	if !bytes.HasPrefix(raw, []byte(snapshotPagesMagic)) {
		t.Fatal("fixture not paged")
	}
	var notes [][32]byte
	for _, scan := range []bool{false, true} {
		for i, force := range []bool{false, false, false} {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			if scan {
				var observed [][32]byte
				got, issues := s.scanSnapshotsWithPages(func(d [32]byte) { observed = append(observed, d) })
				if len(issues) != 0 || len(got) != 2 || !slices.Equal(got[1].Entries, d.Entries) {
					t.Fatal(issues, len(got))
				}
				if i == 0 {
					notes = observed
				} else if !slices.Equal(notes, observed) {
					t.Fatal("different page coverage")
				}
			} else {
				got, fi, err := s.readSnapshotStat(d.SnapshotID)
				if err != nil || fi.Size() != int64(len(raw)) || !slices.Equal(got.Entries, d.Entries) {
					t.Fatal(err)
				}
			}
			us := time.Since(at).Microseconds()
			runtime.ReadMemStats(&b)
			t.Logf("MA378 scan %t frame %t sample %d rows %d elapsed_us %d alloc_B %d", scan, force, i, rows, us, b.TotalAlloc-a.TotalAlloc)
		}
	}
	_, wire, e := s.readSnapshotFrame(d.SnapshotID)
	if e != nil || !bytes.Equal(wire, want) {
		t.Fatal("portable frame changed", e)
	}
	idx, e := decodeSnapshotPageIndex(raw)
	if e != nil {
		t.Fatal(e)
	}
	idx.legacy[0] ^= 1
	if e = os.WriteFile(s.snapshotPath(d.SnapshotID), encodeSnapshotPageIndex(idx), 0600); e != nil {
		t.Fatal(e)
	}
	_, e = s.readSnapshot(d.SnapshotID)
	if e == nil {
		t.Fatal("identity mismatch accepted")
	}
	_, issues := s.scanSnapshots()
	if len(issues) != 1 {
		t.Fatal("identity mismatch not reported", issues)
	}
}
