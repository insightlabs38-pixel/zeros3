package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"
	"time"
)

type digest [32]byte
type suffix [31]byte
type stock [256]map[digest]struct{}
type exactSlot struct {
	base  []suffix
	tomb  []byte
	delta map[suffix]struct{}
}
type exact [256]exactSlot

func split(d digest) (byte, suffix) {
	return d[0], suffix(d[1:])
}
func full(shard byte, s suffix) (d digest) {
	d[0] = shard
	copy(d[1:], s[:])
	return
}
func (a *exactSlot) index(s suffix) (int, bool) {
	return slices.BinarySearchFunc(a.base, s, func(a, b suffix) int { return bytes.Compare(a[:], b[:]) })
}
func (a *exactSlot) push(s suffix) {
	i, ok := a.index(s)
	if ok {
		a.tomb[i/8] &^= 1 << uint(i%8)
		return
	}
	if a.delta == nil {
		a.delta = map[suffix]struct{}{}
	}
	a.delta[s] = struct{}{}
}
func (a *exactSlot) drop(s suffix) {
	i, ok := a.index(s)
	if ok {
		a.tomb[i/8] |= 1 << uint(i%8)
	}
	delete(a.delta, s)
}
func (a *exactSlot) has(s suffix) bool {
	i, ok := a.index(s)
	if ok {
		return a.tomb[i/8]&(1<<uint(i%8)) == 0
	}
	_, ok = a.delta[s]
	return ok
}
func newStock(seeds []digest) *stock {
	a := new(stock)
	for _, d := range seeds {
		if a[d[0]] == nil {
			a[d[0]] = map[digest]struct{}{}
		}
		a[d[0]][d] = struct{}{}
	}
	return a
}
func newExact(seeds []digest) *exact {
	a := new(exact)
	var n [256]int
	for _, d := range seeds {
		n[d[0]]++
	}
	for i, c := range n {
		a[i].base = make([]suffix, 0, c)
		a[i].tomb = make([]byte, (c+7)/8)
	}
	for _, d := range seeds {
		z, k := split(d)
		a[z].base = append(a[z].base, k)
	}
	for i := range a {
		slices.SortFunc(a[i].base, func(a, b suffix) int { return bytes.Compare(a[:], b[:]) })
	}
	return a
}

type change struct{ old, new digest }
type trial struct {
	keys  []digest
	moves []change
	live  map[digest]struct{}
}

func fixture(n, pct int) trial {
	r := rand.New(rand.NewPCG(uint64(n), uint64(pct)+91))
	key := func(i int) digest {
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], uint64(i))
		return sha256.Sum256(b[:])
	}
	t := trial{keys: make([]digest, n), live: make(map[digest]struct{}, n)}
	for i := range t.keys {
		d := key(i)
		t.keys[i] = d
		if i%12 != 0 {
			t.live[d] = struct{}{}
		}
	}
	for i, j := range r.Perm(n)[:n*pct/1000] {
		old, next := t.keys[j], key(n+i)
		t.moves = append(t.moves, change{old, next})
		delete(t.live, old)
		if i%17 != 0 {
			t.live[next] = struct{}{}
		}
		// Test pending repeat and exact base revival.
		if i%19 == 0 {
			t.moves = append(t.moves, change{next, old}, change{old, next})
		}
	}
	return t
}

var sink uint64

func applyOld(a *stock, changes []change) {
	for _, c := range changes {
		delete(a[c.old[0]], c.old)
		if a[c.new[0]] == nil {
			a[c.new[0]] = map[digest]struct{}{}
		}
		a[c.new[0]][c.new] = struct{}{}
	}
}
func applyNew(a *exact, changes []change) {
	for _, c := range changes {
		z, k := split(c.old)
		a[z].drop(k)
		z, k = split(c.new)
		a[z].push(k)
	}
}

// Compare the set and a commutative sum both: timing includes live membership,
// excludes sort of the resulting candidate slice (the caller still has to sort).
func scanOld(a *stock, live map[digest]struct{}, out map[digest]struct{}) (n, sum uint64) {
	for _, shard := range a {
		for d := range shard {
			if _, ok := live[d]; !ok {
				n++
				sum += binary.LittleEndian.Uint64(d[:8])
				if out != nil {
					out[d] = struct{}{}
				}
			}
		}
	}
	return
}
func scanNew(a *exact, live map[digest]struct{}, out map[digest]struct{}) (n, sum uint64) {
	for i := range a {
		x := &a[i]
		use := func(k suffix) {
			d := full(byte(i), k)
			if _, ok := live[d]; !ok {
				n++
				sum += binary.LittleEndian.Uint64(d[:8])
				if out != nil {
					out[d] = struct{}{}
				}
			}
		}
		for j, k := range x.base {
			if x.tomb[j/8]&(1<<uint(j%8)) == 0 {
				use(k)
			}
		}
		for k := range x.delta {
			use(k)
		}
	}
	return
}
func TestMA2974ExactInventory(t *testing.T) {
	if runtime.GOMAXPROCS(0) != 2 {
		t.Fatal("pin GOMAXPROCS=2")
	}
	for _, n := range []int{20000, 112000} {
		for _, pct := range []int{1, 20, 200} {
			t.Run(fmt.Sprintf("%d/%dpermille", n, pct), func(t *testing.T) {
				f := fixture(n, pct)
				old, newer := newStock(f.keys), newExact(f.keys)
				applyOld(old, f.moves)
				applyNew(newer, f.moves)
				a, b := map[digest]struct{}{}, map[digest]struct{}{}
				x, y := scanOld(old, f.live, a)
				u, v := scanNew(newer, f.live, b)
				if x != u || y != v || len(a) != len(b) {
					t.Fatal("inventory candidates changed")
				}
				for d := range a {
					if _, ok := b[d]; !ok {
						t.Fatal("distinct candidate changed")
					}
				}
				for _, d := range f.keys {
					z, k := split(d)
					_, ok := old[z][d]
					if newer[z].has(k) != ok {
						t.Fatal("base membership changed")
					}
				}
				for _, c := range f.moves {
					z, k := split(c.new)
					_, ok := old[z][c.new]
					if newer[z].has(k) != ok {
						t.Fatal("pending membership changed")
					}
				}
				old, newer, a, b = nil, nil, nil, nil
				for p := 0; p < 7; p++ {
					for o := 0; o < 3; o++ {
						m := (p + o) % 3
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						ct := time.Now()
						if m == 1 {
							newer = newExact(f.keys)
							applyNew(newer, f.moves)
						} else {
							old = newStock(f.keys)
							applyOld(old, f.moves)
						}
						construct := time.Since(ct)
						runtime.GC()
						runtime.ReadMemStats(&after)
						st := time.Now()
						for i := 0; i < 10; i++ {
							var c, d uint64
							if m == 1 {
								c, d = scanNew(newer, f.live, nil)
							} else {
								c, d = scanOld(old, f.live, nil)
							}
							if c != x || d != y {
								t.Fatal("timed candidate drift")
							}
							sink += c + d
						}
						dt := time.Since(st)
						runtime.KeepAlive(old)
						runtime.KeepAlive(newer)
						runtime.KeepAlive(f)
						t.Logf("MA2974 n=%d permille=%d pair=%d arm=%d heap=%d build=%d scan=%d count=%d", n, pct, p, m, int64(after.HeapAlloc)-int64(before.HeapAlloc), construct.Nanoseconds(), dt.Nanoseconds(), x)
						old, newer = nil, nil
					}
				}
			})
		}
	}
	t.Log("MA2974 complete exact=6")
}
