package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func ma66Heap() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}
func TestMA66FeatureResident(t *testing.T) {
	for _, n := range []int{8192, 96000, 1 << 20} {
		for _, p := range []bool{false, true} {
			data := ma66Data(n, uint64(n+67), p)
			keep := make([][]rsFeat, 256)
			base := ma66Heap()
			cnt := 0
			for i := range keep {
				keep[i], _ = rsDefaultParams().features(data)
				cnt += len(keep[i])
			}
			used := int64(ma66Heap()) - int64(base)
			runtime.KeepAlive(keep)
			runtime.KeepAlive(data)
			if used <= 0 || cnt == 0 {
				t.Fatal("retained resident batch absent")
			}
			t.Logf("MA66LIVEFEATURE len=%d related=%t lists=%d features=%d live_B=%d", n, p, len(keep), cnt, used)
		}
	}
}
func TestMA66IndexResident(t *testing.T) {
	root := os.Getenv("MA66_CAPTURE")
	if root == "" {
		t.Skip("native LR40 capture path only")
	}
	for _, fam := range []string{"df32", "text-wide", "ladder-wide", "group-true"} {
		f, l := ma66Capture(t, filepath.Join(root, fam, "frames"))
		keep := make([]*rsIndex, 8)
		base := ma66Heap()
		for i := range keep {
			keep[i] = newRSIndex(rsDefaultParams(), f, l)
		}
		used := int64(ma66Heap()) - int64(base)
		t.Logf("MA66LIVEINDEX family=%s indexes=%d accounted_B=%d live_B=%d", fam, len(keep), keep[len(keep)-1].Bytes(), used)
		runtime.KeepAlive(keep)
		runtime.KeepAlive(f)
		runtime.KeepAlive(l)
		if used <= 0 {
			t.Fatal("retained index batch absent")
		}
	}
}
