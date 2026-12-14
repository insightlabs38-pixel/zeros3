package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA3035VerifyReplay(t *testing.T) {
	defer ma3031Early.Store(false)
	defer ma3035BaseRows.Store(false)
	ma3031Early.Store(true)
	src := make([][]byte, 3)
	for i := range src {
		var e error
		src[i], e = os.ReadFile(filepath.Join(os.Getenv("MA2777_ARCHIVES"), fmt.Sprintf("libarchive-3.8.%d.tar.gz", 7+i)))
		mustOK(t, e)
	}
	exact := 0
	for _, lane := range []string{"shared", "unique"} {
		t.Run(lane, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			n := 144
			if lane == "unique" {
				n = 9216
			}
			write := func(i, v int) {
				var p []byte
				if lane == "shared" {
					p = src[(i+v)%3]
				} else {
					p = genRandomBytes(int64(303100002+i+v*n), 420)
				}
				mustPutObject(t, s, "b", fmt.Sprintf("k/%07d", i), p, "", nil)
			}
			for i := range n {
				write(i, 0)
			}
			base := df89Snap(t, s, "b", "")
			for i := range 16 {
				write(i*7, 1)
			}
			target := df89Snap(t, s, "b", "")
			s.sealSegments()
			var full, delta bytes.Buffer
			_, e = s.exportBundle(target, &full, false)
			mustOK(t, e)
			_, e = s.exportDeltaMode(base, target, &delta, false, true)
			mustOK(t, e)
			verify := func(kind string) (BundleStats, error) {
				if kind == "full" {
					return readBundle(bytes.NewReader(full.Bytes()), bundleSink{})
				}
				var h = packHandles{scratch: true}
				defer h.close()
				return readDeltaBundleWithBase(bytes.NewReader(delta.Bytes()), s.resolveDeltaBase, deltaSink{baseRef: s.checkBaseRef, baseManifest: s.readBundleManifest,
					basePlan: func(r bundleManifestRef, p *bundlePlanRows) error { return s.readBundlePlanRows(r, &h, p) }})
			}
			for _, kind := range []string{"full", "delta"} {
				ma3035BaseRows.Store(false)
				want, e := verify(kind)
				mustOK(t, e)
				if want.ChunkOccurrences < 8192 {
					t.Fatal("fixture did not exercise threshold", lane, want.ChunkOccurrences)
				}
				for p := range 6 {
					for o := range 3 {
						arm := (p + o) % 3
						ma3035BaseRows.Store(arm == 1)
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						w, c := time.Now(), df72CPU()
						g, e := verify(kind)
						wall, cpu := time.Since(w), df72CPU()-c
						runtime.ReadMemStats(&after)
						mustOK(t, e)
						if g != want {
							t.Fatal("verified bundle report changed", lane, kind, p, arm)
						}
						exact++
						t.Logf("MA3035 lane=%s kind=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d occ=%d unique=%d bytes=%d", lane, kind, p, arm, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, g.ChunkOccurrences, g.UniqueChunks, g.BundleBytes)
					}
				}
			}
		})
	}
	t.Logf("MA3035 exact verifier reports=%d", exact)
}
func TestMA3035RestoreOracles(t *testing.T) {
	ma3031Early.Store(true)
	ma3035BaseRows.Store(true)
	defer ma3031Early.Store(false)
	defer ma3035BaseRows.Store(false)
	ma3031Early.Store(true)
	t.Run("lifecycle", TestDF89DF90SnapshotBundleRestoreLifecycle)
	t.Run("delta_restore", TestBundleDelta_ExportImportRestoresTargetOverBase)
	t.Run("import_fmt", TestDF90ImportFormatEffects)
}
