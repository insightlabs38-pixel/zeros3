package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA1420IndexHoldout(t *testing.T) {
	for _, ver := range []string{"1", "2"} {
		t.Run("version="+ver, func(t *testing.T) {
			t.Setenv("ZEROS3_PACK_FORMAT", ver)
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			for _, n := range []int{4096, 8192, 16384} {
				for _, size := range []int{80, 4096} {
					t.Run(fmt.Sprintf("records=%d/record_bytes=%d", n, size), func(t *testing.T) {
						data := make([]byte, size)
						sums := make([][32]byte, n)
						for i := range n {
							binary.LittleEndian.PutUint64(data, uint64(i))
							sums[i] = sha256.Sum256(data)
						}
						var want [32]byte
						for pair := range 5 {
							for slot := range 2 {
								mode := (pair + slot) % 2
								var mem0, mem1 runtime.MemStats
								started := time.Now()
								b, e := s.newPackBuilder(tierHot, nil, n)
								mustOK(t, e)
								for i, sum := range sums {
									binary.LittleEndian.PutUint64(data, uint64(i))
									b.Add(sum, data)
								}
								// Drain already submitted body work in both arms without additionally
								// writing the partial producer buffer. This is not the default timing.
								beforeDrain := time.Now()
								b.w.pend.Wait()
								b.w.syncing.Wait()
								afterDrain := time.Now()
								runtime.ReadMemStats(&mem0)
								beforeFinish := time.Now()
								var path string
								if mode == 0 {
									path, _, e = ma1420FinishStock(b)
								} else {
									path, _, e = b.Finish()
								}
								afterFinish := time.Now()
								runtime.ReadMemStats(&mem1)
								mustOK(t, e)
								actual, e := os.ReadFile(path)
								mustOK(t, e)
								sha := sha256.Sum256(actual)
								if pair == 0 && slot == 0 {
									want = sha
								}
								if sha != want {
									t.Fatal("physical file or footer differs")
								}
								_, items, e := verifyPackFile(path)
								mustOK(t, e)
								if len(items) != n {
									t.Fatal("proof/index disagrees")
								}
								mustOK(t, os.Remove(path))
								t.Logf("MA1420 v=%s n=%d w=%d mode=%d pair=%d body_ns=%d drained_ns=%d index_finish_ns=%d build_and_finish_ns=%d index_alloc=%d pack_bytes=%d",
									ver, n, size, mode, pair, beforeDrain.Sub(started).Nanoseconds(), afterDrain.Sub(beforeDrain).Nanoseconds(), afterFinish.Sub(beforeFinish).Nanoseconds(), (afterDrain.Sub(started) + afterFinish.Sub(beforeFinish)).Nanoseconds(), mem1.TotalAlloc-mem0.TotalAlloc, len(actual))
							}
						}
					})
				}
			}
		})
	}
}
