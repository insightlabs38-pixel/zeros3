package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"runtime"
	"slices"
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

func value(i, v int) [32]byte {
	var b [16]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	binary.LittleEndian.PutUint64(b[8:], uint64(v))
	return sha256.Sum256(b[:])
}

type repr struct {
	arm    string
	dense  [][32]byte
	sparse map[int][32]byte
	packed map[int]group
}

func newRepr(a string) *repr {
	r := &repr{arm: a}
	switch a {
	case "dense":
		r.dense = make([][32]byte, 65536)
	case "map":
		r.sparse = make(map[int][32]byte)
	case "packed":
		r.packed = make(map[int]group)
	default:
		panic(a)
	}
	return r
}
func (r *repr) set(i int, v [32]byte) {
	switch r.arm {
	case "dense":
		r.dense[i] = v
	case "map":
		if v == ([32]byte{}) {
			delete(r.sparse, i)
		} else {
			r.sparse[i] = v
		}
	case "packed":
		p := i / 16
		bit := uint16(1) << uint(i%16)
		g := r.packed[p]
		at := bits.OnesCount16(g.mask & (bit - 1))
		has := g.mask&bit != 0
		if v == ([32]byte{}) {
			if has {
				g.hashes = slices.Delete(g.hashes, at, at+1)
				g.mask &^= bit
			}
			if g.mask == 0 {
				delete(r.packed, p)
			} else {
				r.packed[p] = g
			}
			return
		}
		if has {
			g.hashes[at] = v
		} else {
			g.hashes = slices.Insert(g.hashes, at, v)
			g.mask |= bit
		}
		r.packed[p] = g
	}
}
func (r *repr) get(i int) [32]byte {
	switch r.arm {
	case "dense":
		return r.dense[i]
	case "map":
		return r.sparse[i]
	default:
		g := r.packed[i/16]
		bit := uint16(1) << uint(i%16)
		if g.mask&bit == 0 {
			return [32]byte{}
		}
		return g.hashes[bits.OnesCount16(g.mask&(bit-1))]
	}
}
func main() {
	if len(os.Args) != 3 {
		panic("arm/witness")
	}
	raw, e := os.ReadFile(os.Args[2])
	if e != nil {
		panic(e)
	}
	var phases []Phase
	if e = json.Unmarshal(raw, &phases); e != nil {
		panic(e)
	}
	r := newRepr(os.Args[1])
	var prior [65536]bool
	ref := make([][32]byte, 65536)
	for _, i := range phases[0].Leaves {
		v := value(i, 0)
		r.set(i, v)
		ref[i] = v
		prior[i] = true
	}
	for j, p := range phases[1:] {
		var target [65536]bool
		for _, i := range p.Leaves {
			target[i] = true
		}
		var ids []int
		var vals [][32]byte
		for i := range 65536 {
			if prior[i] != target[i] {
				ids = append(ids, i)
				v := [32]byte{}
				if target[i] {
					v = value(i, j+1)
				}
				vals = append(vals, v)
				ref[i] = v
			}
		}
		// Exact mutation-only timing, inputs and oracle updates outside timing. Eight repeated changed-value updates of active leaves are separate.
		runtime.GC()
		var b, a runtime.MemStats
		runtime.ReadMemStats(&b)
		start := time.Now()
		for k, i := range ids {
			r.set(i, vals[k])
		}
		elapsed := time.Since(start)
		runtime.ReadMemStats(&a)
		for i := range 65536 {
			if r.get(i) != ref[i] {
				panic("exact mutation")
			}
		}
		fmt.Printf("%s phase=%d rows=%d operations=%d ns=%d alloc=%d\n", r.arm, j, p.Rows, len(ids), elapsed.Nanoseconds(), a.TotalAlloc-b.TotalAlloc)
		var updateIDs []int
		for k, i := range p.Leaves {
			if k%8 == 0 {
				updateIDs = append(updateIDs, i)
			}
		}
		v := make([][32]byte, len(updateIDs))
		for k, i := range updateIDs {
			v[k] = value(i, 100+j)
			ref[i] = v[k]
		}
		runtime.GC()
		runtime.ReadMemStats(&b)
		start = time.Now()
		for k, i := range updateIDs {
			r.set(i, v[k])
		}
		elapsed = time.Since(start)
		runtime.ReadMemStats(&a)
		for i := range 65536 {
			if r.get(i) != ref[i] {
				panic("exact update")
			}
		}
		fmt.Printf("%s phase=%d updates=%d ns=%d alloc=%d\n", r.arm, j, len(updateIDs), elapsed.Nanoseconds(), a.TotalAlloc-b.TotalAlloc)
		prior = target
	}
	runtime.KeepAlive(r)
	runtime.KeepAlive(ref)
	runtime.KeepAlive(phases)
}
