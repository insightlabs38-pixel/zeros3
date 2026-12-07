package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA373DescriptorAlias(t *testing.T) {
	defer func() { ma373Mode = 0 }()
	src, id := bundleFixture(t, map[string][]byte{"piece": genRandomBytes(373, 48<<10)})
	s, e := OpenStore(src)
	if e != nil {
		t.Fatal(e)
	}
	d, _, e := s.readSnapshotFrame(id)
	if e != nil {
		t.Fatal(e)
	}
	row := d.Entries[0]
	d.SnapshotID = newUUIDv7()
	d.Entries = make([]snapshotEntryV1, 32768)
	for i := range d.Entries {
		x := row
		x.Key = fmt.Sprintf("alias/<part-%08d>/\u2028", i)
		d.Entries[i] = x
	}
	if e = s.publishSnapshot(d); e != nil {
		t.Fatal(e)
	}
	next := d
	next.SnapshotID = newUUIDv7()
	next.CreatedAt = next.CreatedAt.Add(time.Second)
	if e = s.publishSnapshot(next); e != nil {
		t.Fatal(e)
	}
	edited := next
	edited.SnapshotID = newUUIDv7()
	edited.Entries = append([]snapshotEntryV1(nil), next.Entries...)
	edited.Entries[len(edited.Entries)-1].ETag = "renamed-record-metadata"
	if e = s.publishSnapshot(edited); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		name, id string
		changes  bool
	}{{"no-edits", next.SnapshotID, true}, {"one-edit", edited.SnapshotID, true}, {"legacy", next.SnapshotID, false}} {
		t.Run(tc.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "fixture.zs3d")
			want, err := exportDeltaFileMode(src, d.SnapshotID, tc.id, out, false, tc.changes)
			if err != nil {
				t.Fatal(err)
			}
			wire := fileBytes(t, out)
			st, err := OpenStore(src)
			if err != nil {
				t.Fatal(err)
			}
			defer st.Close()
			_, wantFrame, err := st.readSnapshotFrame(tc.id)
			if err != nil {
				t.Fatal(err)
			}
			var expected BundleStats
			for i, m := range []int{0, 1, 2, 2, 1, 0, 1, 0, 2} {
				ma373Mode = m
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				n := 0
				now := time.Now()
				got, err := readDeltaBundleWithBase(bytes.NewReader(wire), st.resolveDeltaBase, deltaSink{
					baseManifest: st.readBundleManifest,
					baseRef:      func(sum [32]byte, length uint32) error { n++; return st.checkBaseRef(sum, length) },
					descriptor: func(x snapshotDescriptorV1, f []byte) error {
						if len(x.Entries) != len(d.Entries) || !bytes.Equal(f, wantFrame) {
							t.Fatal("different descriptor")
						}
						return nil
					},
				})
				elapsed := time.Since(now).Microseconds()
				runtime.ReadMemStats(&b)
				if i == 0 {
					expected = got
				}
				if err != nil || got != expected || int64(n) != want.BaseReusedChunks {
					t.Fatal(m, got, err, n)
				}
				t.Logf("MA373 %s mode %d rounds %d elapsed_us %d allocated_B %d", tc.name, m, i, elapsed, b.TotalAlloc-a.TotalAlloc)
			}
		})
	}
}
