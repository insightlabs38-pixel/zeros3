package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma322CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestMA322SyncPlanPairs(t *testing.T) {
	for _, cell := range [][2]int{{0, 0}, {13, 13}, {128, 5}, {4096, 4096}, {32768, 31}, {131072, 131072}, {131072, 8192}} {
		n, unique := cell[0], cell[1]
		var rows []syncLocalChunk
		live := make([]string, unique)
		for i := range live {
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], uint64(i))
			sum := sha256.Sum256(b[:])
			live[i] = hex.EncodeToString(sum[:])
		}
		for i := 0; i < n; i++ {
			id := (i + i/unique*67) % unique
			rows = append(rows, syncLocalChunk{SHA256: live[id], Length: 32768, Offset: int64(i) * 32768})
		}
		want := buildSyncPlanStock322(rows, int64(n)*32768)
		ll := func(c []syncLocalChunk, total int64) syncPlan { return buildSyncPlanOffsets322(c, total, true) }
		arms := []func([]syncLocalChunk, int64) syncPlan{buildSyncPlanStock322, ll, buildSyncPlanStock322, buildSyncPlan}
		iters := min(4096, max(1, 128000/max(n, 1)))
		for round := 0; round < 7; round++ {
			for j := 0; j < 4; j++ {
				arm := (j + round) % 4
				var got syncPlan
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu := ma322CPU()
				at := time.Now()
				for i := 0; i < iters; i++ {
					got = arms[arm](rows, int64(n)*32768)
				}
				wall := time.Since(at).Nanoseconds() / int64(iters)
				cpu = (ma322CPU() - cpu) / int64(iters)
				runtime.ReadMemStats(&b)
				if arm == 3 {
					if got.offsetBySHA != nil {
						t.Fatal("relay retained file positions")
					}
					got.offsetBySHA = want.offsetBySHA
				}
				if !reflect.DeepEqual(want, got) {
					t.Fatal(n, unique, round, arm)
				}
				fmt.Printf("MA322 %d %d %d %d %d %d %d\n", n, unique, round, arm, wall, cpu, (b.TotalAlloc-a.TotalAlloc)/uint64(iters))
			}
		}
	}
}
