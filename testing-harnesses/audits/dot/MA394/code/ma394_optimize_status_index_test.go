package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA394StatusIndex(t *testing.T) {
	for _, n := range []int{32, 2048, 8192} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			ids := make([][32]byte, n)
			defaultRows := make([]OptimizeChange, n)
			for i := range ids {
				ids[i] = sha256.Sum256([]byte(fmt.Sprint(i)))
				defaultRows[i] = OptimizeChange{SHA: hex.EncodeToString(ids[i][:]), Key: fmt.Sprint(i), Depth: i % 4, To: "delta", From: "pin"}
			}
			repeat := defaultRows[0]
			repeat.Key = "duplicate report row"
			defaultRows = append(defaultRows, repeat)
			idx := make([]int, n)
			for i := range idx {
				idx[i] = i
			}
			rand.New(rand.NewSource(394)).Shuffle(n, func(i, j int) { idx[i], idx[j] = idx[j], idx[i] })
			var want []byte
			for i, scan := range []bool{true, false, false, true, true, false} {
				changes := slices.Clone(defaultRows)
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				now := time.Now()
				apply := rgStatusSetter394(changes)
				if scan {
					apply = func(id [32]byte, status string) {
						hx := hex.EncodeToString(id[:])
						for k := range changes {
							if changes[k].SHA == hx {
								changes[k].Status = status
							}
						}
					}
				}
				for _, k := range idx {
					if k%17 == 0 {
						apply(ids[k], "failed: synthetic")
					}
					apply(ids[k], "done")
				}
				apply([32]byte{}, "missing row must not be added")
				us := time.Since(now).Microseconds()
				runtime.ReadMemStats(&b)
				packed, e := json.Marshal(changes)
				if e != nil {
					t.Fatal(e)
				}
				if i == 0 {
					want = packed
				}
				if !bytes.Equal(want, packed) || changes[n].Status != "done" {
					t.Fatal("status reporting changed", scan, n)
				}
				t.Logf("MA394 rows %d scan %t i %d allocated_B %d elapsed_us %d", n, scan, i, b.TotalAlloc-a.TotalAlloc, us)
			}
		})
	}
}
