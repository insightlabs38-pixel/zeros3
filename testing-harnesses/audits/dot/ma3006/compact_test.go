package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA3006BundleReplay(t *testing.T) {
	defer ma3003UseCompact.Store(false)
	defer ma3006Binary.Store(false)
	defer ma3005BitSample.Store(false)
	archive := make([][]byte, 3)
	for i := range archive {
		var e error
		archive[i], e = os.ReadFile(filepath.Join(os.Getenv("MA2777_ARCHIVES"), fmt.Sprintf("libarchive-3.8.%d.tar.gz", 7+i)))
		mustOK(t, e)
	}
	var exact, exports int
	for _, enc := range []string{"zmf2", "zmf4", "off"} {
		for _, layout := range []string{"loose", "production"} {
			lane := enc + "-" + layout
			t.Run(lane, func(t *testing.T) {
				t.Setenv("ZEROS3_MANIFEST_BINARY", enc)
				if layout == "loose" {
					useLooseLayout(t, "portable export loose manifest control")
				}
				n := 100
				dir := t.TempDir()
				s, e := OpenStore(dir)
				mustOK(t, e)
				mustOK(t, s.CreateBucket("b"))
				key := func(i int) string { return fmt.Sprintf("k/%06d", i) }
				for i := range n {
					payload := archive[i%3]
					mustPutObject(t, s, "b", key(i), payload, "", nil)
					if i%128 == 127 {
						s.sealSegments()
					}
				}
				for x := range 32 {
					mustPutObject(t, s, "b", fmt.Sprintf("small/%04d", x), genRandomBytes(int64(3009001+x), 480), "", nil)
				}
				base := df89Snap(t, s, "b", "")
				for i := range 12 {
					payload := archive[(i+1)%3]
					mustPutObject(t, s, "b", key(i*3), payload, "", nil)
				}
				target := df89Snap(t, s, "b", "")
				s.sealSegments()
				mustOK(t, s.Close())
				s, e = OpenStore(dir)
				mustOK(t, e)
				defer s.Close()
				ma3003UseCompact.Store(false)
				want, e := s.planBundleSnapshot(target)
				mustOK(t, e)
				packed := 0
				for _, ref := range want.refs {
					if _, ok := s.packLookup(ref.sha); ok {
						packed++
					}
				}
				t.Logf("MA3006 manifest census mode=%s count=%d packed=%d", lane, len(want.refs), packed)
				if (layout == "loose" && packed != 0) || (layout == "production" && packed == 0) {
					t.Fatal("did not exercise requested manifest storage", lane, packed)
				}

				if !(want.occurrences > 8192 && len(want.plan)*8 < int(want.occurrences)) {
					t.Fatal("insufficient dense fixture", want.occurrences, len(want.plan))
				}
				for p := range 6 {
					for o := range 3 {
						arm := (p + o) % 3
						ma3003UseCompact.Store(true)
						ma3005BitSample.Store(true)
						ma3006Binary.Store(arm == 1)
						ma3003Chosen.Store(0)
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						w, cpu := time.Now(), df72CPU()
						got, e := s.planBundleSnapshot(target)
						elapsed, ct := time.Since(w), df72CPU()-cpu
						runtime.ReadMemStats(&after)
						mustOK(t, e)
						if !reflect.DeepEqual(got, want) {
							t.Fatal("planner changed", lane, p, arm)
						}
						selected := ma3003Chosen.Load()
						if (selected == 1) != true {
							t.Fatal("wrong sample choice", lane, arm, selected)
						}
						exact++
						t.Logf("MA3006 lane=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d occ=%d unique=%d selected=%d", lane, p, arm, ct.Nanoseconds(), elapsed.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, got.occurrences, len(got.plan), selected)
					}
				}
				for _, kind := range []string{"full", "delta", "changes"} {
					var before [32]byte
					var oldStat BundleStats
					for _, candidate := range []bool{false, true} {
						ma3003UseCompact.Store(true)
						ma3005BitSample.Store(true)
						ma3006Binary.Store(candidate)
						h := sha256.New()
						var st BundleStats
						if kind == "full" {
							st, e = s.exportBundle(target, h, false)
						} else {
							st, e = s.exportDeltaMode(base, target, h, false, kind == "changes")
						}
						mustOK(t, e)
						sum := [32]byte(h.Sum(nil))
						if !candidate {
							before, oldStat = sum, st
						} else if sum != before || st != oldStat {
							t.Fatal("export bytes or report changed", kind, lane)
						}
						exports++
					}
				}
			})
		}
	}
	t.Logf("MA3006 complete plans=%d exports=%d", exact, exports)
}

func TestMA3006CandidateOracle(t *testing.T) {
	ma3003UseCompact.Store(true)
	ma3005BitSample.Store(true)
	ma3006Binary.Store(true)
	defer ma3003UseCompact.Store(false)
	defer ma3006Binary.Store(false)
	defer ma3005BitSample.Store(false)
	t.Run("round_trip", TestDF90ExportCanonicalAcrossStoreHistories)
	t.Run("writer_failure", TestDF90ExportWriterFailureStopsWorkers)
}
