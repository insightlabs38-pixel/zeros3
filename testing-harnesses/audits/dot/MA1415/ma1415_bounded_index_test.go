package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA1415BoundedIndex(t *testing.T) {
	g1CDCSpecific(t, "layout")
	defer ma1415BoundedRows.Store(false)
	for _, version := range []string{"1", "2"} {
		t.Run("version="+version, func(t *testing.T) {
			t.Setenv("ZEROS3_PACK_FORMAT", version)
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			for _, n := range []int{0, 9, 257, 16384, 98304} {
				t.Run(fmt.Sprintf("records=%d", n), func(t *testing.T) {
					var want [32]byte
					pairs := 7
					if n == 0 || n == 257 {
						pairs = 2
					}
					for pair := range pairs {
						for slot := range 2 {
							mode := (pair + slot) % 2
							ma1415BoundedRows.Store(mode == 1)
							b, e := s.newPackBuilder(tierHot, nil, n)
							mustOK(t, e)
							if b.v2 != (version == "2") {
								t.Fatal("unexpected actual pack version")
							}
							var data [80]byte
							for i := range n {
								binary.LittleEndian.PutUint64(data[:], uint64(i))
								b.Add(sha256.Sum256(data[:]), data[:])
							}
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							started := time.Now()
							path, entries, e := b.Finish()
							dur := time.Since(started)
							runtime.ReadMemStats(&z)
							mustOK(t, e)
							buf, e := os.ReadFile(path)
							mustOK(t, e)
							got := sha256.Sum256(buf)
							if pair == 0 && slot == 0 {
								want = got
							}
							if got != want {
								t.Fatal("physical pack bytes changed", mode, pair)
							}
							p, verified, e := verifyPackFile(path)
							mustOK(t, e)
							if !slices.Equal(entries, verified) || len(p.id) != 64 {
								t.Fatal("pack verification or index mismatch")
							}
							mustOK(t, os.Remove(path))
							t.Logf("MA1415 version=%s records=%d mode=%d pair=%d pack_bytes=%d finish_ns=%d finish_alloc=%d", version, n, mode, pair, len(buf), dur.Nanoseconds(), z.TotalAlloc-a.TotalAlloc)
						}
					}
				})
			}
		})
	}
}
