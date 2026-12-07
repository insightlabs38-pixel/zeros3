package main

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA366NativeRepeatImport(t *testing.T) {
	defer func() { ma366Mode = 0 }()
	for _, shape := range []struct{ n, object int }{{192, 8192}, {16, 1 << 20}} {
		bodies := make(map[string][]byte, shape.n)
		for i := 0; i < shape.n; i++ {
			bodies[fmt.Sprintf("payload-%04d", i)] = b5Text(uint64(i+366), shape.object)
		}
		src, snap := bundleFixture(t, bodies)
		path, ex := bundleExportT(t, src, snap, true)
		dst := t.TempDir()
		bundleImportT(t, dst, path)
		want := bundleTreeHash(t, dst)
		for j, mode := range []int{0, 2, 1, 1, 2, 0, 2, 1, 0} {
			ma366Mode = mode
			var before, after runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&before)
			begin := time.Now()
			got, e := importBundleFile(dst, path)
			cost := time.Since(begin)
			runtime.ReadMemStats(&after)
			if e != nil || !got.SnapshotReused || got.ManifestsReused != shape.n || got.ManifestsImported != 0 || got.ChunksReused != ex.UniqueChunks || got.ChunksImported != 0 {
				t.Fatal(shape, mode, e, got)
			}
			if now := bundleTreeHash(t, dst); now != want {
				t.Fatal("idempotent import changed durable tree")
			}
			t.Logf("objects %d object_bytes %d round %d mode %d elapsed_us %d allocated_B %d manifests %d chunks %d", shape.n, shape.object, j, mode, cost.Microseconds(), after.TotalAlloc-before.TotalAlloc, got.ManifestsReused, got.ChunksReused)
		}
		ma366Mode = 0
	}
}
