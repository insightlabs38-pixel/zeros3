package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA3007WholeBundle(t *testing.T) {
	defer ma3003UseCompact.Store(false)
	defer ma3005BitSample.Store(false)
	defer ma3006Binary.Store(false)
	ma3005BitSample.Store(true)
	ma3006Binary.Store(true)
	src := make([][]byte, 3)
	for i := range src {
		var err error
		src[i], err = os.ReadFile(filepath.Join(os.Getenv("MA2777_ARCHIVES"), fmt.Sprintf("libarchive-3.8.%d.tar.gz", 7+i)))
		mustOK(t, err)
	}
	exact := 0
	for _, lane := range []string{"shared", "mixed", "unique"} {
		t.Run(lane, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			n := 128
			if lane == "mixed" {
				n = 512
			}
			if lane == "unique" {
				n = 2048
			}
			for i := range n {
				var data []byte
				switch lane {
				case "shared":
					data = src[i%3]
				case "mixed":
					j, p := (i%18)/6, i%6*(1<<20)
					data = make([]byte, 0, (1<<20)+(256<<10))
					data = append(data, src[j][p:p+(1<<20)]...)
					data = append(data, genRandomBytes(int64(3007100+i), 256<<10)...)
				case "unique":
					data = genRandomBytes(int64(3008100+i), 2048)
				}
				mustPutObject(t, s, "b", fmt.Sprintf("k/%06d", i), data, "", nil)
				if i%128 == 127 {
					s.sealSegments()
				}
			}
			base := df89Snap(t, s, "b", "")
			for i := range 16 {
				key := fmt.Sprintf("k/%06d", i*7)
				var data []byte
				switch lane {
				case "shared":
					data = src[(i+1)%3]
				case "mixed":
					p := (i % 6) * (1 << 20)
					data = append([]byte(nil), src[(i+2)%3][p:p+(1<<20)]...)
					data = append(data, genRandomBytes(int64(3009100+i), 256<<10)...)
				default:
					data = genRandomBytes(int64(3010100+i), 2048)
				}
				mustPutObject(t, s, "b", key, data, "", nil)
			}
			target := df89Snap(t, s, "b", "")
			s.sealSegments()
			mustOK(t, s.Close())
			s, e = OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			export := func(kind string) ([32]byte, BundleStats, error) {
				h := sha256.New()
				var st BundleStats
				var e error
				if kind == "full" {
					st, e = s.exportBundle(target, h, false)
				} else {
					st, e = s.exportDeltaMode(base, target, h, false, true)
				}
				return [32]byte(h.Sum(nil)), st, e
			}
			ma3003UseCompact.Store(false)
			for _, kind := range []string{"full", "changes"} {
				ma3003UseCompact.Store(false)
				expected, stats, e := export(kind)
				mustOK(t, e)
				for p := range 6 {
					for o := range 3 {
						arm := (p + o) % 3
						ma3003UseCompact.Store(arm == 1)
						ma3003Chosen.Store(0)
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						w, c := time.Now(), df72CPU()
						got, st, e := export(kind)
						wall, cpu := time.Since(w), df72CPU()-c
						runtime.ReadMemStats(&after)
						mustOK(t, e)
						if got != expected || stats != st {
							t.Fatal("whole bundle changed", lane, kind, arm)
						}
						exact++
						t.Logf("MA3007 lane=%s kind=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d bytes=%d occ=%d unique=%d selected=%d", lane, kind, p, arm, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, st.BundleBytes, st.ChunkOccurrences, st.UniqueChunks, ma3003Chosen.Load())
					}
				}
			}
		})
	}
	t.Logf("MA3007 whole bundles exact=%d", exact)
}
