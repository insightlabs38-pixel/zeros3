package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func stockReady807(m map[[2]string]*retireEnt) [][2]string {
	var ready [][2]string
	for k, e := range m {
		if e.swapped {
			ready = append(ready, k)
		}
	}
	return ready
}
func candidateReady807(m map[[2]string]*retireEnt, ready [][2]string) [][2]string {
	for k, e := range m {
		if e.swapped {
			ready = append(ready, k)
		}
	}
	return ready
}
func TestBacklogRetireKeys807(t *testing.T) {
	for _, p := range [][2]int{{0, 0}, {8, 8}, {64, 1}, {64, 8}, {64, 32}, {64, 64}, {128, 8}, {128, 9}, {128, 128}, {4096, 8}, {4096, 9}, {4096, 128}, {4096, 4096}} {
		t.Run(fmt.Sprint(p), func(t *testing.T) {
			m := make(map[[2]string]*retireEnt, p[0])
			for i := 0; i < p[0]; i++ {
				m[[2]string{[]string{"hot", "warm", "cold"}[i%3], fmt.Sprintf("%08d", i)}] = &retireEnt{swapped: i < p[1]}
			}
			want := stockReady807(m)
			slices.SortFunc(want, compareRetirePathKeys)
			var small [8][2]string
			got := candidateReady807(m, small[:0])
			slices.SortFunc(got, compareRetirePathKeys)
			if !slices.Equal(got, want) || len(got) != p[1] {
				t.Fatal("exact ready order")
			}
			if os.Getenv("ZEROS3_807_RACE_SMALL") != "" {
				return
			}
			for rep := 0; rep < 4; rep++ {
				for j := 0; j < 2; j++ {
					mode := (rep + j) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var digest int
					for i := 0; i < 256; i++ {
						var rows [][2]string
						var local [8][2]string
						if mode == 0 {
							rows = stockReady807(m)
						} else {
							rows = candidateReady807(m, local[:0])
						}
						slices.SortFunc(rows, compareRetirePathKeys)
						digest += len(rows)
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					if digest != 256*p[1] {
						t.Fatal("ready count")
					}
					t.Logf("retirekeys807 total=%d ready=%d mode=%d rep=%d alloc=%d allocs=%d wall=%s", p[0], p[1], mode, rep, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, elapsed)
				}
			}
		})
	}
}
func TestBacklogRetireKeysFailure807(t *testing.T) {
	d := t.TempDir()
	var cache packFDCache
	defer cache.close()
	r := retireSet{m: map[[2]string]*retireEnt{}}
	entry := func(group, id string, size int64, ready bool) string {
		path := filepath.Join(d, group+"-"+id)
		r.m[[2]string{group, id}] = &retireEnt{path: path, size: size, swapped: ready}
		return path
	}
	last := entry("warm", "last", 13, true)
	first := entry("cold", "first", 7, true)
	nonready := entry("cold", "unswapped", 9, false)
	fault := entry("hot", "fault", 11, true)
	for _, x := range []string{first, last, nonready} {
		if e := os.WriteFile(x, []byte("local scratch"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	if e := os.Mkdir(fault, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(fault, "witness"), []byte("failure"), 0600); e != nil {
		t.Fatal(e)
	}
	var firstRep MaintReport
	if e := r.unlinkSwapped(&firstRep, &cache); e == nil || firstRep.PacksRetired != 1 || firstRep.BytesReclaimed != 7 || len(r.m) != 3 {
		t.Fatal("first failure/order", e, firstRep)
	}
	if _, e := os.Stat(first); !os.IsNotExist(e) {
		t.Fatal("first ready still exists", e)
	}
	for _, x := range []string{last, nonready, fault} {
		if _, e := os.Stat(x); e != nil {
			t.Fatal("future/unswapped lost", e)
		}
	}
	if e := os.Rename(fault, filepath.Join(d, "witness-dir")); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(fault, []byte("ready"), 0600); e != nil {
		t.Fatal(e)
	}
	var second MaintReport
	if e := r.unlinkSwapped(&second, &cache); e != nil || second.PacksRetired != 2 || second.BytesReclaimed != 24 || len(r.m) != 1 {
		t.Fatal("retry", e, second)
	}
	for _, x := range []string{last, fault} {
		if _, e := os.Stat(x); !os.IsNotExist(e) {
			t.Fatal("retry leftover", e)
		}
	}
	if _, e := os.Stat(nonready); e != nil {
		t.Fatal("unswapped missing", e)
	}
}
