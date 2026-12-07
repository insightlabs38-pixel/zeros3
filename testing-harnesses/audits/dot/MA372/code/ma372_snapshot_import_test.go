package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA372NativeSnapshotReuse(t *testing.T) {

	src, id := bundleFixture(t, map[string][]byte{"piece": genRandomBytes(372, 32<<10)})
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
	rows := 32768
	if testing.Short() {
		rows = 4096
	}
	d.Entries = make([]snapshotEntryV1, rows)
	for i := range d.Entries {
		x := row
		x.Key = fmt.Sprintf("assets/part-%08d", i)
		d.Entries[i] = x
	}
	if e = s.publishSnapshot(d); e != nil {
		t.Fatal(e)
	}
	collision := d
	collision.SourcePrefix = "different"
	// A second store will carry the valid, differently scoped descriptor.
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	path, _ := bundleExportT(t, src, d.SnapshotID, false)
	for _, pages := range []bool{false, true} {
		t.Run(fmt.Sprint(pages), func(t *testing.T) {
			dst := t.TempDir()

			first, err := importBundleFileWithPages(dst, path, repModeOff, pages)
			if err != nil || first.SnapshotReused || first.Objects != len(d.Entries) {
				t.Fatal(first, err)
			}
			tree := bundleTreeHash(t, dst)
			for i := range 3 {
				m := 2
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				res, err := importBundleFileWithPages(dst, path, repModeOff, pages)
				elapsed := time.Since(start).Microseconds()
				runtime.ReadMemStats(&b)
				if err != nil || !res.SnapshotReused || res.Objects != len(d.Entries) || bundleTreeHash(t, dst) != tree {
					t.Fatal(m, pages, res, err)
				}
				t.Logf("MA372 pages %t mode %d round %d rows %d elapsed_us %d allocated_B %d", pages, m, i, res.Objects, elapsed, b.TotalAlloc-a.TotalAlloc)
			}
			// Keep the previous collision diagnostics on the full validation path.
			r, err := OpenStore(dst)
			if err != nil {
				t.Fatal(err)
			}
			if err = r.deleteSnapshot(d.SnapshotID); err != nil {
				t.Fatal(err)
			}
			if err = r.publishSnapshot(collision); err != nil {
				t.Fatal(err)
			}
			if err = r.Close(); err != nil {
				t.Fatal(err)
			}
			_, err = importBundleFileWithPages(dst, path, repModeOff, pages)
			if err == nil || !strings.Contains(err.Error(), "already exists with a different descriptor") {
				t.Fatal(err)
			}
			if !pages {
				rs, err := OpenStore(dst)
				if err != nil {
					t.Fatal(err)
				}
				name := rs.snapshotPath(d.SnapshotID)
				if err := rs.Close(); err != nil {
					t.Fatal(err)
				}
				onDisk := fileBytes(t, name)
				onDisk[len(onDisk)-1] ^= 1
				if err := os.WriteFile(name, onDisk, 0600); err != nil {
					t.Fatal(err)
				}
				_, err = importBundleFileWithPages(dst, path, repModeOff, pages)
				if err == nil || !strings.Contains(err.Error(), "CRC32C mismatch") {
					t.Fatal("corrupt flat descriptor unexpectedly accepted", err)
				}
			}
		})
	}
}
