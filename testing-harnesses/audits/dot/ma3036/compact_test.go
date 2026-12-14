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

func TestMA3036VerifyReplay(t *testing.T) {
	defer ma3031Early.Store(false)
	defer ma3034Mode.Store(0)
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
				n = 3072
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
			var baseBundle, full, delta bytes.Buffer
			_, e = s.exportBundle(base, &baseBundle, false)
			mustOK(t, e)
			_, e = s.exportBundle(target, &full, false)
			mustOK(t, e)
			_, e = s.exportDeltaMode(base, target, &delta, false, true)
			mustOK(t, e)
			dst, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer dst.Close()
			mustOK(t, dst.ensureSegFormat())
			ma3034Mode.Store(0)
			_, e = dst.importBundle(bytes.NewReader(baseBundle.Bytes()))
			mustOK(t, e)
			_, e = dst.importBundle(bytes.NewReader(full.Bytes()))
			mustOK(t, e)
			repeat := func(kind string) (BundleImportResult, error) {
				if kind == "full" {
					return dst.importBundle(bytes.NewReader(full.Bytes()))
				}
				return dst.importDeltaBundle(bytes.NewReader(delta.Bytes()))
			}
			for _, kind := range []string{"full", "delta"} {
				ma3034Mode.Store(0)
				want, e := repeat(kind)
				mustOK(t, e)
				for p := range 6 {
					for o := range 5 {
						arm := (p + o) % 5
						mode := arm
						if arm == 4 {
							mode = 0
						}
						ma3034Mode.Store(int32(mode))
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						w, c := time.Now(), df72CPU()
						g, e := repeat(kind)
						wall, cpu := time.Since(w), df72CPU()-c
						runtime.ReadMemStats(&after)
						mustOK(t, e)
						if g != want {
							t.Fatal("verified bundle report changed", lane, kind, p, arm)
						}
						exact++
						t.Logf("MA3036 lane=%s kind=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d imported=%d reused=%d bytes=%d", lane, kind, p, arm, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, g.ChunksImported, g.ChunksReused, g.PayloadBytesRead)
					}
				}
			}
		})
	}
	t.Logf("MA3036 exact repeat import reports=%d", exact)
}
func TestMA3036RestoreOracles(t *testing.T) {
	ma3031Early.Store(true)
	ma3034Mode.Store(3)
	defer ma3031Early.Store(false)
	defer ma3034Mode.Store(0)
	ma3031Early.Store(true)
	t.Run("lifecycle", TestDF89DF90SnapshotBundleRestoreLifecycle)
	t.Run("delta_restore", TestBundleDelta_ExportImportRestoresTargetOverBase)
	t.Run("import_fmt", TestDF90ImportFormatEffects)
}
