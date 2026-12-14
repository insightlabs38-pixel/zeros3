package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA3003MapHandoff(t *testing.T) {
	p := ma3003PlanRows{index: make(map[[32]byte]uint32)}
	var all []bundleChunkDesc
	add := func(n uint32) {
		var d bundleChunkDesc
		binary.LittleEndian.PutUint32(d.sha[:4], n)
		d.length = 4096
		all = append(all, d)
		p.add(d)
	}
	for i := range 65538 {
		add(uint32(i))
		add(uint32(i))
		add(uint32(i / 16))
	}
	if p.index != nil {
		t.Fatal("bounded map not retired")
	}
	a, e := planBundleChunks(all)
	mustOK(t, e)
	b, e := planBundleChunks(p.rows)
	mustOK(t, e)
	if !slices.Equal(a, b) {
		t.Fatal("force handoff changed canonical rows")
	}
	bounded := ma3003PlanRows{occurrences: maxBundleChunkOccurrences}
	if e := bounded.appendManifest(manifestV1{Chunks: []chunkRef{{Length: 1}}}); e == nil {
		t.Fatal("occurrence limit did not reject extra row")
	}
	t.Log("MA3003 map handoff exact=65538 and occurrence limit preserved")
}

func TestMA3003BundleReplay(t *testing.T) {
	defer ma3003UseCompact.Store(false)
	archive := make([][]byte, 3)
	for i := range archive {
		var e error
		archive[i], e = os.ReadFile(filepath.Join(os.Getenv("MA2777_ARCHIVES"), fmt.Sprintf("libarchive-3.8.%d.tar.gz", 7+i)))
		mustOK(t, e)
	}
	var exact, exports int
	for _, lane := range []string{"small", "unique", "shared"} {
		t.Run(lane, func(t *testing.T) {
			n := 64
			if lane == "unique" {
				n = 9216
			}
			if lane == "shared" {
				n = 144
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			key := func(i int) string { return fmt.Sprintf("k/%06d", i) }
			for i := range n {
				payload := genRandomBytes(int64(3003100+i), 420)
				if lane == "shared" {
					payload = archive[i%3]
				}
				mustPutObject(t, s, "b", key(i), payload, "", nil)
				if i%128 == 127 {
					s.sealSegments()
				}
			}
			base := df89Snap(t, s, "b", "")
			for i := range 12 {
				payload := genRandomBytes(int64(3017100+i), 435)
				if lane == "shared" {
					payload = archive[(i+1)%3]
				}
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
			if lane == "shared" && !(want.occurrences > 8192 && len(want.plan)*8 < int(want.occurrences)) {
				t.Fatal("insufficient dense fixture", want.occurrences, len(want.plan))
			}
			if lane == "unique" && !(want.occurrences >= 8192 && int(want.occurrences) == len(want.plan)) {
				t.Fatal("insufficient unique fixture", want.occurrences, len(want.plan))
			}
			for p := range 6 {
				for o := range 3 {
					arm := (p + o) % 3
					ma3003UseCompact.Store(arm == 1)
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
					if (selected == 1) != (arm == 1 && lane == "shared") {
						t.Fatal("wrong sample choice", lane, arm, selected)
					}
					exact++
					t.Logf("MA3003 lane=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d occ=%d unique=%d selected=%d", lane, p, arm, ct.Nanoseconds(), elapsed.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, got.occurrences, len(got.plan), selected)
				}
			}
			for _, kind := range []string{"full", "delta", "changes"} {
				var before [32]byte
				var oldStat BundleStats
				for _, candidate := range []bool{false, true} {
					ma3003UseCompact.Store(candidate)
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
	t.Logf("MA3003 complete plans=%d exports=%d", exact, exports)
}

func TestMA3003CandidateOracle(t *testing.T) {
	ma3003UseCompact.Store(true)
	defer ma3003UseCompact.Store(false)
	t.Run("round_trip", TestDF90ExportCanonicalAcrossStoreHistories)
	t.Run("writer_failure", TestDF90ExportWriterFailureStopsWorkers)
}
