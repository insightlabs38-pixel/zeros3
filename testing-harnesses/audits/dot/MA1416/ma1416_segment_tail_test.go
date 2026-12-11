package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA1416SegmentTail(t *testing.T) {
	defer ma1416SealTail.Store(false)
	for _, v1 := range []bool{true, false} {
		for _, n := range []int{50, 4200} {
			t.Run(fmt.Sprintf("v1=%t/n=%d", v1, n), func(t *testing.T) {
				_, root, want := df67SealStore(t, v1, n, 3500)
				if len(segFiles(t, root)) != 1 {
					t.Fatal("input is not a single still-open segment")
				}
				var packSHA [32]byte
				for pair := range 6 {
					for slot := range 2 {
						mode := (slot + pair) % 2
						t.Run(fmt.Sprintf("pair=%d/mode=%d", pair, mode), func(t *testing.T) {
							ma1416SealTail.Store(mode == 1)
							dir := t.TempDir()
							copyTreeT(t, root, dir)
							s, e := OpenStore(dir)
							mustOK(t, e)
							if len(packFiles(t, dir)) != 0 || len(segFiles(t, dir)) != 1 {
								t.Fatal("store reopen did not adopt the active segment")
							}
							s.segs.mu.Lock()
							seg := s.segs.active
							s.segs.mu.Unlock()
							if seg == nil || seg.v2 == v1 || len(seg.entries) < n {
								t.Fatal("input segment shape")
							}
							count := len(seg.entries)
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							started := time.Now()
							s.sealSegments()
							elapsed := time.Since(started)
							runtime.ReadMemStats(&b)
							paths := packFiles(t, dir)
							if len(paths) != 1 || len(segFiles(t, dir)) != 0 {
								t.Fatal("seal did not produce exactly one published pack")
							}
							physical, e := os.ReadFile(paths[0])
							mustOK(t, e)
							x := sha256.Sum256(physical)
							if pair == 0 && slot == 0 {
								packSHA = x
							} else if x != packSHA {
								t.Fatal("pack bytes changed")
							}
							if df67SealedPacks(t, dir) != 1 {
								t.Fatal("sealed pack failed verification")
							}
							mustOK(t, s.Close())
							r, e := OpenStore(dir)
							mustOK(t, e)
							defer r.Close()
							p1cVerify(t, r)
							for i := 0; i < n; i += 137 {
								k := fmt.Sprintf("a%04d", i)
								expected, ok := want[k]
								if !ok {
									t.Fatalf("fixture key %q absent", k)
								}
								_, data, e := r.GetObject("b", k)
								mustOK(t, e)
								if !bytes.Equal(data, expected) {
									t.Fatal("reopened body changed")
								}
							}
							t.Logf("MA1416 v1=%t n=%d mode=%d pair=%d records=%d pack_bytes=%d seal_ns=%d seal_alloc=%d", v1, n, mode, pair, count, len(physical), elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
						})
					}
				}
			})
		}
	}
}
