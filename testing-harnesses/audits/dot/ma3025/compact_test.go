package main

import (
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA3025MixedCatalog(t *testing.T) {
	defer ma3025WholeCatalog.Store(false)
	exact, signed := 0, 0
	for _, lane := range []string{"legacy-short", "legacy-wide", "paged", "mixed-large-first", "mixed-small-first", "large-catalog"} {
		t.Run(lane, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			n := 4096
			if lane == "legacy-short" || lane == "large-catalog" {
				n = 128
			}
			if lane == "legacy-wide" {
				n = 8192
			}
			if lane == "paged" || lane == "mixed-small-first" {
				mustOK(t, s.enableSnapshotPages())
			}
			for i := range n {
				mustPutObject(t, s, "b", fmt.Sprintf("k/%07d", i), genRandomBytes(int64(30230001+i), 420), "", nil)
			}
			var ids []string
			count := 12
			if lane == "large-catalog" {
				count = 72
			}
			for i := range count {
				if i == 6 && lane == "mixed-large-first" {
					mustOK(t, s.enableSnapshotPages())
				}
				if i == 6 && lane == "mixed-small-first" {
					s.writeSnapshotPages = false
				}
				for j := range 5 {
					x := (i*19 + j*13 + 97) % n
					mustPutObject(t, s, "b", fmt.Sprintf("k/%07d", x), genRandomBytes(int64(30250001+x+i*98), 431), "", nil)
				}
				ids = append(ids, df89Snap(t, s, "b", ""))
			}
			s.sealSegments()
			mustOK(t, s.Close())
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			ma3025WholeCatalog.Store(false)
			valid, issues := s.scanSnapshotRoots()
			if len(issues) > 0 || len(valid) != count {
				t.Fatal(issues, len(valid))
			}
			small, large := 0, 0
			for _, id := range ids {
				m := s.snapMemoGet(id)
				if m == nil || m.frameBytes < 1 {
					t.Fatal("missing measured memo", id)
				}
				if m.frameBytes <= metaPageLimit {
					small++
				} else {
					large++
				}
			}
			t.Logf("MA3025 census lane=%s small=%d large=%d", lane, small, large)
			if (lane == "legacy-short" || lane == "paged" || lane == "large-catalog") && small != count {
				t.Fatal("not short", lane, small)
			}
			if lane == "legacy-wide" && large != count {
				t.Fatal("not wide", large)
			}
			if (lane == "mixed-large-first" || lane == "mixed-small-first") && (small != 6 || large != 6) {
				t.Fatal("not mixed", small, large)
			}
			for p := range 6 {
				for o := range 3 {
					arm := (p + o) % 3
					ma3025WholeCatalog.Store(arm == 1)
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					w, c := time.Now(), df72CPU()
					g, z := s.scanSnapshotRoots()
					wall, cpu := time.Since(w), df72CPU()-c
					runtime.ReadMemStats(&after)
					if !reflect.DeepEqual(g, valid) || len(z) > 0 {
						t.Fatal("changed catalog", lane, z)
					}
					exact++
					t.Logf("MA3025 lane=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d", lane, p, arm, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc)
				}
			}
			f := df93Server(t, s)
			const key = "k/0000000"
			want := df93OracleRows(t, s, "b", key)
			for _, candidate := range []bool{false, true} {
				ma3025WholeCatalog.Store(candidate)
				x, e := fetchReachability(f("b", key))
				mustOK(t, e)
				if !slices.Equal(want, x.Chunks) {
					t.Fatal("signed mismatch", lane)
				}
				signed++
			}
		})
	}
	t.Logf("MA3025 scans=%d signed=%d", exact, signed)
}
func TestMA3025DamageAndReplacement(t *testing.T) {
	ma3025WholeCatalog.Store(true)
	defer ma3025WholeCatalog.Store(false)
	t.Run("header_same_id_changed", TestDF93SnapshotRootMemo)
	t.Run("page_corruption", TestDF89SnapshotMemoRereadsPages)
}
