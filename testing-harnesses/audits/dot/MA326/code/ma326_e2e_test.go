package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma326CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestMA326SignedSyncPairs(t *testing.T) {
	dir := t.TempDir()
	base := genRandomBytes(326, 12<<20)
	edit := bytes.Clone(base)
	for _, at := range []int{1 << 20, 6 << 20} {
		for i := at; i < at+8192; i++ {
			edit[i] ^= byte(i) + 1
		}
	}
	paths := [2]string{filepath.Join(dir, "base"), filepath.Join(dir, "edit")}
	for i, b := range [][]byte{base, edit} {
		if e := os.WriteFile(paths[i], b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	for _, bulk := range []bool{false, true} {
		for mode := 0; mode < 3; mode++ {
			var reference syncStats
			for round := 0; round < 5; round++ {
				for i := 0; i < 3; i++ {
					arm := (round + i) % 3
					t.Run(fmt.Sprintf("bulk%t-mode%d-round%d-arm%d", bulk, mode, round, arm), func(t *testing.T) {
						_, srv, creds, region := newSyncTestServer(t)
						n := newBulkTestNode(t, srv, creds, region, "b", bulkOnlyIf(bulk, nil))
						createSyncTestBucket(t, n.ts, creds, region, "b")
						n.cfg.LocalPath, n.cfg.Key = paths[0], "object"
						if mode > 0 {
							u, e := syncFile(n.cfg)
							if e != nil || u.UploadedBytes != int64(len(base)) || u.FellBackToPlainPut {
								t.Fatal("seed", u, e)
							}
						}
						want := base
						if mode == 2 {
							want = edit
							n.cfg.LocalPath = paths[1]
						}
						reader := ma326SyncStock
						if arm == 1 {
							reader = syncFile
						}
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						cpu := ma326CPU()
						at := time.Now()
						got, e := reader(n.cfg)
						wall := time.Since(at).Nanoseconds()
						cpu = ma326CPU() - cpu
						runtime.ReadMemStats(&b)
						if e != nil || got.FellBackToPlainPut {
							t.Fatal("timed", got, e)
						}
						if round == 0 && i == 0 {
							reference = got
						}
						if !reflect.DeepEqual(got, reference) {
							t.Fatal("statistics", reference, got)
						}
						_, body, e := srv.store.GetObject("b", "object")
						if e != nil || !bytes.Equal(body, want) {
							t.Fatal("committed bytes", e)
						}
						fmt.Printf("MA326 %t %d %d %d %d %d %d %d %d\n", bulk, mode, round, arm, wall, cpu, b.TotalAlloc-a.TotalAlloc, got.UploadedBytes, got.TotalChunks)
					})
				}
			}
		}
	}
}
