package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func ma3656Rows(n int, shape string) []historyPruneVersion {
	x := make([]historyPruneVersion, n)
	for i := range x {
		key := "longkey"
		if shape != "one-key" {
			key = fmt.Sprintf("pré/k-%08d", i/11)
		}
		if shape == "legacy-utf8" && i%127 == 0 {
			key += "\xff"
		}
		x[i] = historyPruneVersion{Bucket: "b", Key: key, VersionID: fmt.Sprintf("%08x-fa11-70ab-a5ff-%012x", i, 3*i)}
		if shape == "malformed-id" && i == 7 {
			x[i].VersionID = "not-a-version-id"
		}
	}
	return x
}
func TestMA3656ExactTyped(t *testing.T) {
	for _, shape := range []string{"one-key", "wide", "legacy-utf8", "malformed-id"} {
		for _, n := range []int{0, 17, 725} {
			rows := ma3656Rows(n, shape)
			orig, e := buildPruneFrames(rows, 521)
			mustOK(t, e)
			index := 0
			mustOK(t, ma3656ReuseTypedFrames(rows, 521, true, func(p journalPruneHistoryPayload, b []byte) error {
				if index >= len(orig) || !bytes.Equal(orig[index], b) {
					t.Fatal("new writer changed frame bytes")
				}
				index++
				a, x := parsePruneHistoryPayload(b)
				c, y := ma3656AcceptTyped(p, b)
				if fmt.Sprint(x) != fmt.Sprint(y) || !reflect.DeepEqual(a, c) {
					t.Fatal("typed acceptance changed normalized fields or error")
				}
				return nil
			}))
			if index != len(orig) {
				t.Fatal("new writer changed frame count")
			}
		}
	}
	t.Log("MA3656 exact: valid, malformed ID and legacy UTF-8 acceptance match the stock parser")
}
func ma3656Digest(h hash.Hash, p journalPruneHistoryPayload) {
	var size [8]byte
	writeLen := func(n int) { binary.LittleEndian.PutUint64(size[:], uint64(n)); h.Write(size[:]) }
	write := func(s string) { writeLen(len(s)); h.Write([]byte(s)) }
	writeLen(len(p.Entries))
	for _, e := range p.Entries {
		write(e.Bucket)
		write(e.Key)
		writeLen(len(e.VersionIDs))
		for _, id := range e.VersionIDs {
			write(id)
		}
	}
}
func TestMA3656ParsePricing(t *testing.T) {
	for _, n := range []int{4096, 65536, 240000} {
		for _, shape := range []string{"one-key", "wide", "legacy-utf8"} {
			t.Run(fmt.Sprintf("%d-%s", n, shape), func(t *testing.T) {
				rows := ma3656Rows(n, shape)
				run := func(m int) ([]byte, int) {
					h := sha256.New()
					count := 0
					mustOK(t, ma3656ReuseTypedFrames(rows, pruneFrameTargetBytes, true, func(p journalPruneHistoryPayload, b []byte) error {
						var q journalPruneHistoryPayload
						var e error
						if m == 1 {
							q, e = ma3656AcceptTyped(p, b)
						} else {
							q, e = parsePruneHistoryPayload(b)
						}
						if e != nil {
							return e
						}
						// Actual apply consumes the same records; don't serialize them
						// again for the benchmark. Digesting dominates neither mode.
						count += len(q.Entries)
						ma3656Digest(h, q)
						return nil
					}))
					return h.Sum(nil), count
				}
				want, wc := run(0)
				rounds := 5
				if os.Getenv("MA3656_RACE") == "1" {
					rounds = 1
				}
				for r := 0; r < rounds; r++ {
					seq := []int{0, 1, 2}
					if r%2 == 1 {
						seq = []int{2, 1, 0}
					}
					for _, m := range seq {
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						ts := time.Now()
						got, c := run(m)
						ns := time.Since(ts).Nanoseconds()
						runtime.ReadMemStats(&b)
						if c != wc || !bytes.Equal(got, want) {
							t.Fatal("parsed consumption proof differs")
						}
						t.Logf("MA3656 price n=%d shape=%s r=%d mode=%d ns=%d alloc=%d entries=%d", n, shape, r, m, ns, b.TotalAlloc-a.TotalAlloc, c)
					}
				}
			})
		}
	}
	t.Log("MA3656 exact: all typed and duplicate parse arms consumed the same ordered records")
}
