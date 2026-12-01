//go:build linux

package main

import (
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// df21LocatorRow logs the integrated locator's shape and the disk it uses.
func df21LocatorRow(t *testing.T, s *Store, stage string, extra map[string]any) {
	t.Helper()
	var runBytes, runFiles int64
	filepath.WalkDir(filepath.Join(s.root, locRunDirName), func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if info, err := d.Info(); err == nil {
				runBytes += info.Size()
				runFiles++
			}
		}
		return nil
	})
	row := map[string]any{"stage": stage, "locator": s.LocatorStats(), "locator_dir_bytes": runBytes, "locator_dir_files": runFiles,
		"resident_threshold": locResidentRecords, "records": df18Records(s.packSnap()), "status": df18Status()}
	for k, v := range extra {
		row[k] = v
	}
	df0Log(t, "DF21_LOCATOR", row)
}

// TestDF21Scale is the native scale panel of the integrated locator on a
// DF18 fixture: the first open (which derives runs from the packs), cold and
// warm opens that bind them, lookups (first touch, then repeated), ingest
// through publishPack with concurrent readers, retirement and purge, and a
// reopen. ZEROS3_LOCATOR_RESIDENT=0 runs the same panel on the pre-DF21
// all-resident locator.
func TestDF21Scale(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF21_DIR")
	if dir == "" {
		t.Skip("set ZEROS3_DF21_DIR (outside Git) and ZEROS3_DF18_RECORDS for the native scale panel")
	}
	spec := df18Spec{Records: df18Env("ZEROS3_DF18_RECORDS", 1<<20), PackRecords: df18Env("ZEROS3_DF18_PACK_RECORDS", 16384),
		DupPermille: df18Env("ZEROS3_DF18_DUP_PERMILLE", 10), Seed: 18}
	lookups := df18Env("ZEROS3_DF18_LOOKUPS", 200000)
	inventory := df18Fixture(t, dir, spec)
	df0Log(t, "DF21_RUN", map[string]any{"spec": spec, "inventory": inventory, "gomaxprocs": runtime.GOMAXPROCS(0),
		"resident_threshold": locResidentRecords, "status": df18Status()})
	profiles := strings.Split(os.Getenv("ZEROS3_DF21_PROFILES"), ",")
	if profiles[0] == "" {
		profiles = []string{"build", "open", "ingest"}
	}
	random := rand.New(rand.NewPCG(5, 18))
	sample := make([]int, 20000)
	for i := range sample {
		sample[i] = random.IntN(spec.Records)
	}
	for _, profile := range profiles {
		switch profile {
		case "fixture": // only prepare the fixture
		case "build":
			// The first open of a store without runs: an upgrade, or after
			// the derived state was lost.
			mustOK(t, os.RemoveAll(filepath.Join(dir, locRunDirName)))
			io0 := satCounterFile("/proc/self/io")
			s := df18Open(t, dir, "canonical", "cold")
			s.locMergeWait()
			df21LocatorRow(t, s, "build", map[string]any{"io": satDiff(io0, satCounterFile("/proc/self/io"))})
			df18Exact(t, s, "build", sample)
			mustOK(t, s.Close())
		case "open":
			for _, temp := range []string{"cold", "warm"} {
				s := df18Open(t, dir, "canonical", temp)
				df21LocatorRow(t, s, "open-"+temp, nil)
				if temp == "warm" {
					df18Lookups(t, s, "integrated", "warm", spec.Records, lookups)
					df18Lookups(t, s, "integrated", "repeat", spec.Records, lookups)
					df18Exact(t, s, "open", sample)
					df21LocatorRow(t, s, "after-lookups", nil)
				}
				mustOK(t, s.Close())
			}
		case "merged":
			// Open, let the background merge the runs an open built, then
			// look up: the steady state a long-running store reaches.
			s := df18Open(t, dir, "canonical", "warm")
			before := s.LocatorStats()
			t0 := time.Now()
			s.locMergeWait()
			after := s.LocatorStats()
			df21LocatorRow(t, s, "merged", map[string]any{"settle_ns": time.Since(t0).Nanoseconds(),
				"run_bytes_written": after.BytesWritten - before.BytesWritten, "run_rows_written": after.RowsWritten - before.RowsWritten})
			df18Lookups(t, s, "integrated", "warm", spec.Records, lookups)
			df18Lookups(t, s, "integrated", "repeat", spec.Records, lookups)
			df18Exact(t, s, "merged", sample)
			mustOK(t, s.Close())
		case "cold-lookups":
			s := df18Open(t, dir, "canonical", "warm")
			df18Lookups(t, s, "integrated", "cold", spec.Records, min(lookups, 20000))
			df21LocatorRow(t, s, "after-cold-lookups", nil)
			mustOK(t, s.Close())
		case "ingest":
			// Mutates the fixture: run it last.
			s := df18Open(t, dir, "canonical", "warm")
			added := df18Env("ZEROS3_DF18_INGEST", min(spec.Records/4, 4<<20))
			before := s.LocatorStats()
			io0 := satCounterFile("/proc/self/io")
			t0 := time.Now()
			total := df18Ingest(t, s, spec.Records, added, spec.PackRecords, 0.5)
			after := s.LocatorStats()
			df21LocatorRow(t, s, "after-ingest", map[string]any{"io": satDiff(io0, satCounterFile("/proc/self/io")),
				"elapsed_ns": time.Since(t0).Nanoseconds(), "added": added,
				"run_rows_written": after.RowsWritten - before.RowsWritten, "run_bytes_written": after.BytesWritten - before.BytesWritten,
				"run_rows_written_per_added": float64(after.RowsWritten-before.RowsWritten) / float64(added)})
			fresh := make([]int, 20000)
			for i := range fresh {
				fresh[i] = spec.Records + random.IntN(total-spec.Records)
			}
			df18Exact(t, s, "after-ingest", slices.Concat(sample, fresh))
			before = s.LocatorStats()
			df18Retire(t, s, spec)
			after = s.LocatorStats()
			df21LocatorRow(t, s, "after-retire", map[string]any{"run_bytes_written": after.BytesWritten - before.BytesWritten,
				"purges": after.Purges - before.Purges})
			mustOK(t, s.Close())
			s = df18Open(t, dir, "canonical", "cold")
			df21LocatorRow(t, s, "reopen", nil)
			df18Exact(t, s, "reopen-after-ingest", slices.Concat(sample, fresh))
			mustOK(t, s.Close())
		default:
			t.Fatalf("unknown profile %q", profile)
		}
	}
}
