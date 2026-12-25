package main

import (
	"encoding/json"
	"os"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpuPair973() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestBacklogStatsPair973(t *testing.T) {
	root := os.Getenv("ZEROS3_973_PAIR_STORE")
	receipt := os.Getenv("ZEROS3_973_PAIR_RECEIPT")
	if root == "" || receipt == "" {
		t.Fatal("explicit scratch store required")
	}
	data, e := os.ReadFile(receipt)
	if e != nil {
		t.Fatal(e)
	}
	var want []StatsResult
	if e = json.Unmarshal(data, &want); e != nil || len(want) != 4 {
		t.Fatal("receipt", e)
	}
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	scopes := []statsScope{{}, {bucket: "b", prefix: "inside/"}, {bucket: "b", key: "source/A/0"}, {bucket: "b", prefix: "small/"}}
	for n, scope := range scopes {
		for trial := 0; trial < 16; trial++ {
			// A/A controls are separate full stock scans, alternating with A/B
			// in deterministic per-pair order, on the exact same open store.
			for _, pair := range []string{"AB", "AA"} {
				for j := 0; j < 2; j++ {
					alt := pair == "AB" && (trial+j)%2 == 1
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, at := cpuPair973(), time.Now()
					var r StatsResult
					var e error
					if alt {
						r, e = s.computeStats(scope)
					} else {
						r, e = s.computeStatsStock973(scope)
					}
					wall, cpu := time.Since(at), cpuPair973()-cpu
					runtime.ReadMemStats(&b)
					if e != nil || !reflect.DeepEqual(r, want[n]) {
						t.Fatal("exact complete native result", n, e)
					}
					t.Logf("pair973 scope=%d trial=%d pair=%s slot=%d alt=%t cpu_ns=%d wall=%s alloc=%d", n, trial, pair, j, alt, cpu, wall, b.TotalAlloc-a.TotalAlloc)
				}
			}
		}
	}
}
