package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func ma3626Fixture(n int, spread bool) []historyPruneVersion {
	out := make([]historyPruneVersion, n)
	for i := range out {
		k := "hi&<history"
		if spread {
			k = fmt.Sprintf("prefix/é/k%09d", i/7)
		}
		out[i] = historyPruneVersion{Bucket: "b", Key: k, VersionID: fmt.Sprintf("%08x-7d65-724f-a242-%012x", i, i*103)}
	}
	return out
}
func ma3626Digest(h hash.Hash, p []byte) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(len(p)))
	h.Write(b[:])
	h.Write(p)
}
func TestMA3626Exact(t *testing.T) {
	for _, target := range []int{1, 512, 4096, pruneFrameTargetBytes} {
		for _, n := range []int{0, 1, 43, 1000} {
			for _, spread := range []bool{false, true} {
				rows := ma3626Fixture(n, spread)
				expected, e := buildPruneFrames(rows, target)
				mustOK(t, e)
				var got [][]byte
				mustOK(t, ma3626ReusePruneFrames(rows, target, true, func(p []byte) error {
					got = append(got, bytes.Clone(p))
					if _, e := parsePruneHistoryPayload(p); e != nil {
						return e
					}
					return nil
				}))
				if len(got) != len(expected) {
					t.Fatal("frame count changed")
				}
				for i := range got {
					if !bytes.Equal(got[i], expected[i]) {
						t.Fatalf("different frame %d", i)
					}
				}
				if len(got) > 2 {
					calls := 0
					e := ma3626ReusePruneFrames(rows, target, true, func(p []byte) error {
						calls++
						if calls == 2 {
							return io.ErrClosedPipe
						}
						return nil
					})
					if calls != 2 || !errors.Is(e, io.ErrClosedPipe) {
						t.Fatal("visitor swallowed an ordinary output error")
					}
				}
			}
		}
	}
	t.Log("MA3626 exact: schema bytes, order, grouping, and stop on writer failure")
}
func TestMA3626Pricing(t *testing.T) {
	for _, n := range []int{4096, 65536, 240000} {
		for _, spread := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d-%v", n, spread), func(t *testing.T) {
				rows := ma3626Fixture(n, spread)
				var expected []byte
				round := 5
				if os.Getenv("MA3626_RACE") == "1" {
					round = 1
				}
				run := func(mode int, watch bool) (d []byte, frames int, peak uint64) {
					h := sha256.New()
					emit := func(p []byte) error {
						frames++
						ma3626Digest(h, p)
						if watch {
							var m runtime.MemStats
							runtime.ReadMemStats(&m)
							peak = max(peak, m.HeapAlloc)
						}
						return nil
					}
					if mode == 1 {
						mustOK(t, ma3616EmitPruneFrames(rows, pruneFrameTargetBytes, emit))
					} else if mode == 2 || mode == 3 {
						mustOK(t, ma3626ReusePruneFrames(rows, pruneFrameTargetBytes, mode == 3, emit))
					} else {
						got, e := buildPruneFrames(rows, pruneFrameTargetBytes)
						mustOK(t, e)
						for _, p := range got {
							mustOK(t, emit(p))
						}
						runtime.KeepAlive(got)
					}
					return h.Sum(nil), frames, peak
				}
				expected, _, _ = run(0, false)
				for r := 0; r < round; r++ {
					seq := []int{0, 1, 2, 3, 4}
					if r%2 != 0 {
						seq = []int{4, 3, 2, 1, 0}
					}
					for _, mode := range seq {
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						ts := time.Now()
						d, count, _ := run(mode, false)
						ns := time.Since(ts).Nanoseconds()
						runtime.ReadMemStats(&b)
						if !bytes.Equal(d, expected) {
							t.Fatal("ordered frame hash changed")
						}
						t.Logf("MA3626 price n=%d spread=%v r=%d mode=%d ns=%d alloc=%d frames=%d", n, spread, r, mode, ns, b.TotalAlloc-a.TotalAlloc, count)
					}
				}
				if n == 240000 {
					for mode := 0; mode < 4; mode++ {
						runtime.GC()
						var m runtime.MemStats
						runtime.ReadMemStats(&m)
						d, c, peak := run(mode, true)
						if !bytes.Equal(d, expected) {
							t.Fatal("heap-sampled ordered frame hash changed")
						}
						t.Logf("MA3626 emitted n=%d spread=%v mode=%d firstHeap=%d observedHeap=%d frames=%d", n, spread, mode, m.HeapAlloc, peak, c)
					}
				}
			})
		}
	}
	t.Log("MA3626 exact: ordered checksums across all timed and heap-sampled emission passes")
}
