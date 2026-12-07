package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA452GraphTableHitAtHalfCapacity(t *testing.T) {
	candidate := os.Getenv("MA452_CANDIDATE") == "1"
	for _, n := range []int{8, 256, 65536, 262144} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			id := make([][32]byte, n+1)
			for i := range id {
				var b [8]byte
				binary.LittleEndian.PutUint64(b[:], uint64(i+1))
				id[i] = sha256.Sum256(b[:])
			}
			x := newRCTable(n, true)
			for i := 0; i < n; i++ {
				p := x.slot(id[i])
				if p != i || !x.add(p, 1) {
					t.Fatal("insertion", p, i)
				}
				x.lens[p] = int64(i + 1)
			}
			oldSlots := len(x.slots)
			if !x.add(0, -1) {
				t.Fatal("deactivate")
			}
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			now := time.Now()
			for i := 0; i < n; i++ {
				p := x.slot(id[i])
				if p != i || x.lens[p] != int64(i+1) {
					t.Fatal("find", p, i)
				}
			}
			ns := time.Since(now).Nanoseconds()
			runtime.ReadMemStats(&z)
			after := len(x.slots)
			expect := oldSlots * 2
			if candidate {
				expect = oldSlots
			}
			if after != expect || x.live != n-1 || x.has(id[0]) {
				t.Fatal("hit unexpectedly changed table", oldSlots, after, expect)
			}
			if x.slot(id[n]) != n || len(x.slots) != 2*oldSlots || !x.add(0, 1) || x.live != n {
				t.Fatal("unexpected new entry or reactivation")
			}
			for i := range n {
				ct, size := x.count(id[i])
				if ct != 1 || size != int64(i+1) {
					t.Fatal("grow altered existing entry", i)
				}
			}
			b, e := json.Marshal(map[string]any{"candidate": candidate, "n": n, "before_slots": oldSlots, "after_hits_slots": after, "B_hit_stream": z.TotalAlloc - a.TotalAlloc, "ns_hit_stream": ns})
			if e != nil {
				t.Fatal(e)
			}
			fmt.Printf("MA452 %s\n", b)
		})
	}
}
