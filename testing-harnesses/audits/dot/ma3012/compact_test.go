package main

import (
	"crypto/sha256"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA3012DeltaReuse(t *testing.T) {
	defer ma3011Omit.Store(false)
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	const n = 8192
	write := func(k, ver int) {
		mustPutObject(t, s, "b", fmt.Sprintf("k/%07d", k), genRandomBytes(int64(301100002+ver*n+k), 401), "", nil)
	}
	for k := range n {
		write(k, 0)
	}
	base := df89Snap(t, s, "b", "")
	for k := range 32 {
		write(k*151%n, 1)
	}
	sparse := df89Snap(t, s, "b", "")
	for k := range n * 3 / 4 {
		write(k, 2)
	}
	dense := df89Snap(t, s, "b", "")
	s.sealSegments()
	mustOK(t, s.Close())
	s, e = OpenStore(root)
	mustOK(t, e)
	defer s.Close()
	bp, e := s.planBundleSnapshot(base)
	mustOK(t, e)
	var exact int
	for _, lane := range []struct{ name, id string }{{"unchanged", base}, {"sparse", sparse}, {"dense", dense}} {
		t.Run(lane.name, func(t *testing.T) {
			tp, e := s.planBundleSnapshot(lane.id)
			mustOK(t, e)
			wantN, wantS, e := deltaManifestDiff(tp.refs, bp.refs, true)
			mustOK(t, e)
			a, b, e := deltaManifestDiff(tp.refs, bp.refs, false)
			mustOK(t, e)
			if !slices.Equal(a, wantN) || len(b) != 0 || len(wantN)+len(wantS) != len(tp.refs) {
				t.Fatal("manifest merge changed")
			}
			export := func() ([32]byte, BundleStats, error) {
				h := sha256.New()
				st, e := s.exportDeltaMode(base, lane.id, h, false, true)
				return [32]byte(h.Sum(nil)), st, e
			}
			ma3011Omit.Store(false)
			want, wantStat, e := export()
			mustOK(t, e)
			for p := range 6 {
				for o := range 3 {
					arm := (p + o) % 3
					ma3011Omit.Store(arm == 1)
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					w, c := time.Now(), df72CPU()
					g, st, e := export()
					wall, cpu := time.Since(w), df72CPU()-c
					runtime.ReadMemStats(&after)
					mustOK(t, e)
					if g != want || st != wantStat {
						t.Fatal("changes-only export changed", lane.name, arm)
					}
					exact++
					t.Logf("MA3012 lane=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d shared=%d novel=%d bytes=%d", lane.name, p, arm, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, len(wantS), len(wantN), st.BundleBytes)
				}
			}
		})
	}
	t.Logf("MA3012 exact exports=%d", exact)
}

func TestMA3012Roundtrip(t *testing.T) {
	ma3011Omit.Store(true)
	defer ma3011Omit.Store(false)
	t.Run("lifecycle", TestDF89DF90SnapshotBundleRestoreLifecycle)
	t.Run("restore_delta", TestBundleDelta_ExportImportRestoresTargetOverBase)
}

func TestMA3012Threshold(t *testing.T) {
	for _, v := range []struct {
		e, r int
		want bool
	}{{0, 0, false}, {0, 1, true}, {1, 7, false}, {1, 8, true}, {1024, 8192, true}, {1025, 8192, false}} {
		if ma3012SparseEdits(v.e, v.r) != v.want {
			t.Fatal(v)
		}
	}
	t.Log("MA3012 threshold controls exact=6")
}
