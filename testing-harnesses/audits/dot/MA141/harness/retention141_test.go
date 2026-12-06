package main

import (
	"fmt"
	"os"
	"runtime"
	"testing"
)

func TestLabRetention141(t *testing.T) {
	k := os.Getenv("LAB141_RETAIN")
	if k == "" {
		t.Skip("select copy-one, view-one, copy-all or view-all")
	}
	sinkRows = nil
	sinkGroups = nil
	runtime.GC()
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	buildRetained141(k)
	runtime.GC()
	runtime.ReadMemStats(&b)
	fmt.Printf("RETAIN141\t%s\t%d\n", k, int64(b.HeapAlloc)-int64(a.HeapAlloc))
	if len(sinkGroups) == 0 && len(sinkRows) == 0 {
		t.Fatal("no retained view")
	}
}
func buildRetained141(k string) {
	rows := rows141(262144)
	f := planCopy
	if k == "view-all" || k == "view-one" {
		f = planView
	}
	batches, tail := f(rows, 64<<20, 4<<20)
	if k == "copy-one" || k == "view-one" {
		sinkRows = batches[0]
	} else {
		sinkGroups, sinkRows = batches, tail
	}
}
