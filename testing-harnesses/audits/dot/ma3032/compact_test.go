package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA3032VerifyReplay(t *testing.T) {
	defer ma3032Lazy.Store(false)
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
				return readDeltaBundleWithBase(bytes.NewReader(delta.Bytes()), s.resolveDeltaBase, deltaSink{baseRef: s.checkBaseRef, baseManifest: s.readBundleManifest})
			}
			for _, kind := range []string{"full", "delta"} {
				ma3032Lazy.Store(false)
				want, e := verify(kind)
				mustOK(t, e)
				if want.ChunkOccurrences < 8192 {
					t.Fatal("fixture did not exercise threshold", lane, want.ChunkOccurrences)
				}
				for p := range 6 {
					for o := range 3 {
						arm := (p + o) % 3
						ma3032Lazy.Store(arm == 1)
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
						t.Logf("MA3032 lane=%s kind=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d occ=%d unique=%d bytes=%d", lane, kind, p, arm, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, g.ChunkOccurrences, g.UniqueChunks, g.BundleBytes)
					}
				}
			}
		})
	}
	t.Logf("MA3032 exact verifier reports=%d", exact)
}
func TestMA3032RestoreOracles(t *testing.T) {
	ma3032Lazy.Store(true)
	defer ma3032Lazy.Store(false)
	t.Run("lifecycle", TestDF89DF90SnapshotBundleRestoreLifecycle)
	t.Run("delta_restore", TestBundleDelta_ExportImportRestoresTargetOverBase)
	t.Run("import_fmt", TestDF90ImportFormatEffects)
}

func TestMA3032PayloadErrors(t *testing.T) {
	defer ma3032Lazy.Store(false)
	sum := [32]byte{1, 2, 3, 4}
	for i := range 5 {
		input := bytes.Repeat([]byte{21}, i)
		ma3032Lazy.Store(false)
		old := ma3032ReadPayload(bytes.NewReader(input), make([]byte, 3), sum)
		ma3032Lazy.Store(true)
		got := ma3032ReadPayload(bytes.NewReader(input), make([]byte, 3), sum)
		if fmt.Sprint(old) != fmt.Sprint(got) {
			t.Fatal(i, old, got)
		}
	}
	for _, enable := range []bool{false, true} {
		ma3032Lazy.Store(enable)
		e := ma3032ReadPayload(testMA3032Closed{}, make([]byte, 3), sum)
		if e != io.ErrClosedPipe || strings.Contains(e.Error(), "truncated") {
			t.Fatal(e)
		}
	}
	t.Log("MA3032 exact payload error controls=7")
}

type testMA3032Closed struct{}

func (testMA3032Closed) Read(p []byte) (int, error) { return 0, io.ErrClosedPipe }
