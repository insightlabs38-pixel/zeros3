package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"runtime"
	"time"
)

type Phase struct {
	Rows   int
	Leaves []int
}
type group struct {
	mask   uint16
	hashes [][32]byte
}

func value(i int) [32]byte {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(i))
	return sha256.Sum256(b[:])
}
func main() {
	if len(os.Args) != 3 {
		panic("arm/witness")
	}
	arm := os.Args[1]
	raw, e := os.ReadFile(os.Args[2])
	if e != nil {
		panic(e)
	}
	var phases []Phase
	if e = json.Unmarshal(raw, &phases); e != nil {
		panic(e)
	}
	upper := make([][32]byte, 4369)
	for i := range upper {
		upper[i] = value(i)
	}
	runtime.GC()
	var base runtime.MemStats
	runtime.ReadMemStats(&base)
	groups := make(map[int]group)
	var prior []int
	for _, p := range phases {
		start := time.Now()
		if arm == "packed-fresh" {
			groups = make(map[int]group)
			for i := 0; i < len(p.Leaves); {
				id := p.Leaves[i] / 16
				j := i + 1
				for j < len(p.Leaves) && p.Leaves[j]/16 == id {
					j++
				}
				g := group{hashes: make([][32]byte, j-i)}
				for k := i; k < j; k++ {
					g.mask |= 1 << uint(p.Leaves[k]%16)
					g.hashes[k-i] = value(p.Leaves[k])
				}
				groups[id] = g
				i = j
			}
		} else if arm == "packed-reuse-map" {
			for _, id := range prior {
				delete(groups, id/16)
			}
			for i := 0; i < len(p.Leaves); {
				id := p.Leaves[i] / 16
				j := i + 1
				for j < len(p.Leaves) && p.Leaves[j]/16 == id {
					j++
				}
				g := group{hashes: make([][32]byte, j-i)}
				for k := i; k < j; k++ {
					g.mask |= 1 << uint(p.Leaves[k]%16)
					g.hashes[k-i] = value(p.Leaves[k])
				}
				groups[id] = g
				i = j
			}
		} else {
			panic("arm")
		}
		elapsed := time.Since(start)
		n := 0
		for _, g := range groups {
			if bits.OnesCount16(g.mask) != len(g.hashes) {
				panic("group count")
			}
			n += len(g.hashes)
		}
		if n != len(p.Leaves) {
			panic("count")
		}
		for _, id := range p.Leaves {
			g := groups[id/16]
			bit := uint16(1) << uint(id%16)
			if g.mask&bit == 0 || g.hashes[bits.OnesCount16(g.mask&(bit-1))] != value(id) {
				panic("rank digest")
			}
		}
		runtime.GC()
		var now runtime.MemStats
		runtime.ReadMemStats(&now)
		fmt.Printf("%s rows=%d leaves=%d groups=%d heapDelta=%d objDelta=%d totalAllocDelta=%d rebuildNS=%d\n", arm, p.Rows, len(p.Leaves), len(groups), int64(now.HeapAlloc)-int64(base.HeapAlloc), int64(now.HeapObjects)-int64(base.HeapObjects), now.TotalAlloc-base.TotalAlloc, elapsed.Nanoseconds())
		prior = p.Leaves
		runtime.KeepAlive(groups)
		runtime.KeepAlive(upper)
		runtime.KeepAlive(phases)
	}
}
