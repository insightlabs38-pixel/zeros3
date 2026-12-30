package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"time"
)

type Phase struct {
	Rows   int
	Leaves []int
}

func value(i int) [32]byte {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(i))
	return sha256.Sum256(b[:])
}
func main() {
	if len(os.Args) != 3 {
		panic("arm and witness required")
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
	// All input JSON and the identical dense upper-level allocation remain live
	// in every arm. Measure bottom representation against a common pre-arm GC.
	upper := make([][32]byte, 4369)
	for i := range upper {
		upper[i] = value(i)
	}
	runtime.GC()
	var base runtime.MemStats
	runtime.ReadMemStats(&base)
	var dense [][32]byte
	var sparse map[int][32]byte
	var pages map[int]*[16][32]byte
	var prior []int
	if arm == "dense" {
		dense = make([][32]byte, 65536)
	} else if arm == "map" || arm == "compact" {
		sparse = make(map[int][32]byte)
	} else if arm == "pages" {
		pages = make(map[int]*[16][32]byte)
	} else {
		panic("arm")
	}
	for _, p := range phases {
		start := time.Now()
		switch arm {
		case "dense":
			for _, i := range prior {
				dense[i] = [32]byte{}
			}
			for _, i := range p.Leaves {
				dense[i] = value(i)
			}
		case "map":
			for _, i := range prior {
				delete(sparse, i)
			}
			for _, i := range p.Leaves {
				sparse[i] = value(i)
			}
		case "compact":
			sparse = make(map[int][32]byte, len(p.Leaves))
			for _, i := range p.Leaves {
				sparse[i] = value(i)
			}
		case "pages":
			pages = make(map[int]*[16][32]byte)
			for _, i := range p.Leaves {
				page := pages[i/16]
				if page == nil {
					page = new([16][32]byte)
					pages[i/16] = page
				}
				page[i%16] = value(i)
			}
		}
		elapsed := time.Since(start)
		for _, i := range p.Leaves {
			var got [32]byte
			switch arm {
			case "dense":
				got = dense[i]
			case "map", "compact":
				got = sparse[i]
			case "pages":
				got = pages[i/16][i%16]
			}
			if got != value(i) {
				panic("digest")
			}
		}
		runtime.GC()
		var now runtime.MemStats
		runtime.ReadMemStats(&now)
		fmt.Printf("%s rows=%d leaves=%d heapDelta=%d objDelta=%d totalAllocDelta=%d rebuildNS=%d\n", arm, p.Rows, len(p.Leaves), int64(now.HeapAlloc)-int64(base.HeapAlloc), int64(now.HeapObjects)-int64(base.HeapObjects), now.TotalAlloc-base.TotalAlloc, elapsed.Nanoseconds())
		prior = p.Leaves
		runtime.KeepAlive(dense)
		runtime.KeepAlive(sparse)
		runtime.KeepAlive(pages)
		runtime.KeepAlive(upper)
		runtime.KeepAlive(phases)
	}
}
