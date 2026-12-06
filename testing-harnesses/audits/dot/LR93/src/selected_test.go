package main

import (
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestLR93SelectedPerf(t *testing.T) {
	choices := []model193{{"base", coverbase193, selectbase193}, {"selected", coverPackDict, selectNativeDict}}
	for _, d := range corpora193(t) {
		c, m := batch193(d.train)
		read := func(s [32]byte) ([]byte, error) { return m[s], nil }
		for rep := 0; rep < 8; rep++ {
			var got [2]*packDict
			for j := range choices {
				idx := (j + rep) % 2
				mode := choices[idx]
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				now := time.Now()
				got[idx] = mode.choose(c, read, d.budget)
				ns := time.Since(now).Nanoseconds()
				runtime.ReadMemStats(&b)
				fmt.Printf("LR93SELECT %s %d %s %d %d %d\n", d.name, rep, mode.name, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
			if !reflect.DeepEqual(got[0], got[1]) {
				t.Fatalf("engine selector differs on %s", d.name)
			}
		}
	}
}
