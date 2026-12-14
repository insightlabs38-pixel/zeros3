package main

import (
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA2912CounterOverhead(t *testing.T) {
	fixture := filepath.Join("..", "..", "ma2885", "tmp", "native-authority-groups")
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "counter-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("ext4 required")
	}
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, os.CopyFS(s.agDir(), os.DirFS(fixture)))
	hash := hashTree(t, s.agDir())
	defer ma2912MeasureCounters.Store(false)
	x := &s.auth.ag
	replay := func() error {
		x.mu.Lock()
		defer x.mu.Unlock()
		return s.agReloadLocked()
	}
	snapshot := func() (map[[32]byte]agLoc, map[uint64]int64, int64) {
		x.mu.RLock()
		defer x.mu.RUnlock()
		m := map[[32]byte]agLoc{}
		z := map[uint64]int64{}
		var w int64
		x.each(func(k [32]byte, l agLoc) { m[k] = l })
		for q, g := range x.groups {
			z[q] = g.live
			w += g.frameBytes
		}
		return m, z, w
	}
	mustOK(t, replay())
	want, live, initial := snapshot()
	ma2912MeasureCounters.Store(true)
	mustOK(t, replay())
	got, state, updated := snapshot()
	if len(want) != 24000 || !maps.Equal(want, got) || !maps.Equal(live, state) || initial != 0 || updated != 2304000 {
		t.Fatal("wrong isolated counter arms or group state", len(want), initial, updated)
	}
	for pair := range 7 {
		for order := range 2 {
			enabled := (pair+order)%2 == 1
			arm := "stock"
			if enabled {
				arm = "counted"
			}
			ma2912MeasureCounters.Store(enabled)
			runtime.GC()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			c, w := df72CPU(), time.Now()
			for range 12 {
				mustOK(t, replay())
			}
			cpu, wall := df72CPU()-c, time.Since(w)
			runtime.ReadMemStats(&z)
			t.Logf("MA2912 lane=reload pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
		}
	}
	if hashTree(t, s.agDir()) != hash {
		t.Fatal("reload altered native files")
	}
	t.Logf("MA2912 exact keys=%d frame-bytes=%d tree=%s", len(want), updated, hash)
}
