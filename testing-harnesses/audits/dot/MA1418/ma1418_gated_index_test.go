package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA1418GatedIndex(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, version := range []string{"1", "2"} {
		t.Run("version="+version, func(t *testing.T) {
			t.Setenv("ZEROS3_PACK_FORMAT", version)
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			for _, n := range []int{0, 9, 4095, 4096, 4097, 16384, 98304} {
				t.Run(fmt.Sprintf("records=%d", n), func(t *testing.T) {
					var want [32]byte
					pairs := 7
					if n < 16384 {
						pairs = 2
					}
					for pair := range pairs {
						for slot := range 2 {
							mode := (pair + slot) % 2
							b, e := s.newPackBuilder(tierHot, nil, n)
							mustOK(t, e)
							if b.v2 != (version == "2") {
								t.Fatal("unexpected actual pack version")
							}
							width := 80
							if n == 4096 {
								width = 4096
							}
							data := make([]byte, width)
							for i := range n {
								binary.LittleEndian.PutUint64(data[:], uint64(i))
								b.Add(sha256.Sum256(data[:]), data[:])
							}
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							started := time.Now()
							var path string
							var entries []packEntry
							if mode == 0 {
								path, entries, e = ma1418FinishStock(b)
							} else {
								path, entries, e = b.Finish()
							}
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
							t.Logf("MA1418 version=%s records=%d mode=%d pair=%d pack_bytes=%d finish_ns=%d finish_alloc=%d", version, n, mode, pair, len(buf), dur.Nanoseconds(), z.TotalAlloc-a.TotalAlloc)
						}
					}
				})
			}
		})
	}
}

func ma1418FinishStock(b *packBuilder) (string, []packEntry, error) {
	fail := func(err error) (string, []packEntry, error) {
		b.Abort()
		return "", nil, err
	}
	if b.limitHit {
		return fail(errMaintStageBudget)
	}
	index := make([]byte, len(b.entries)*packIndexEntrySize)
	for i, e := range b.entries {
		putPackIndexEntry(index[i*packIndexEntrySize:], e)
	}
	b.w.Write(index)
	if err := b.w.Flush(); err != nil {
		return fail(err)
	}
	bodySHA := b.w.Sum()
	b.w.close()
	b.sum = bodySHA
	var ft [packFooterSize]byte
	putPackFooterV(ft[:], uint64(len(b.entries)), b.off, bodySHA, crc32.Checksum(index, packCRC), b.v2)
	if _, err := b.f.Write(ft[:]); err != nil {
		return fail(err)
	}
	fireTestHook(hookPackBeforeSync)
	if err := b.f.Sync(); err != nil {
		return fail(err)
	}
	fireTestHook(hookPackAfterSync)
	b.done = true
	if err := b.f.Close(); err != nil {
		os.Remove(b.path)
		return "", nil, err
	}
	return b.path, b.entries, nil
}
