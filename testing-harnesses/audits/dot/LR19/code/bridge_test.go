package main

import (
	"os"
	"runtime"
	"testing"
)

func TestLR19NativeRetained(t *testing.T) {
	c := lr19Cases[1]
	s, m, _, _ := lr19SetupCase(t, c)
	keep := make([]*repRoot, 420)
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	for i := range keep {
		var e error
		keep[i], e = s.loadRepRootView(m.ManifestUUID, true)
		if e != nil {
			t.Fatal(e)
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&b)
	compact := keep[0].readOnlyDesc != nil
	if compact == (os.Getenv("LR19_FORCE_MAP") == "1") {
		t.Fatal("bridge did not select requested layout")
	}
	t.Logf("LR19LIVENATIVE %t %d %d %d", compact, len(keep), (int64(b.HeapAlloc)-int64(a.HeapAlloc))/int64(len(keep)), (int64(b.HeapObjects)-int64(a.HeapObjects))/int64(len(keep)))
	runtime.KeepAlive(keep)
}
