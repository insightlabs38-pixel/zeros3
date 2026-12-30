package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type file struct {
	Path, SHA string
	Bytes     int
	Window    int
	Codec     string
}
type src struct {
	Raw, Map file
	Group    int
}
type receipt struct {
	RawFiles, NormalizedFiles []file
	Sources                   []src
	Shared                    [][]file
}
type chunks map[[32]byte]int

func cost(c chunks) int {
	n := 0
	for _, v := range c {
		n += v
	}
	return n
}
func add(c chunks, d chunks) {
	for h, n := range d {
		if old, ok := c[h]; ok && old != n {
			panic("length mismatch")
		}
		c[h] = n
	}
}
func addCost(c chunks, d chunks) int {
	n := 0
	for h, v := range d {
		if _, ok := c[h]; !ok {
			n += v
		}
	}
	return n
}
func main() {
	if len(os.Args) != 3 {
		panic("root manifest")
	}
	b, e := os.ReadFile(os.Args[2])
	if e != nil {
		panic(e)
	}
	var r receipt
	if e = json.Unmarshal(b, &r); e != nil {
		panic(e)
	}
	if len(r.Sources) == 0 || len(r.Sources) > 16 {
		panic("sources")
	}
	sets := map[string]chunks{}
	for _, f := range append(r.RawFiles, r.NormalizedFiles...) {
		b, e := os.ReadFile(filepath.Join(os.Args[1], f.Path))
		if e != nil {
			panic(e)
		}
		if len(b) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
			panic("source identity")
		}
		s := chunks{}
		for off := 0; off < len(b); {
			n := findCDCBoundary(b[off:])
			if n <= 0 || n > len(b)-off {
				panic("boundary")
			}
			h := sha256.Sum256(b[off : off+n])
			s[h] = n
			off += n
		}
		sets[f.Path] = s
	}
	shared := make([]chunks, len(r.Shared))
	for i, files := range r.Shared {
		shared[i] = chunks{}
		for _, f := range files {
			add(shared[i], sets[f.Path])
		}
	}
	allRaw, allNorm := chunks{}, chunks{}
	for _, f := range r.RawFiles {
		add(allRaw, sets[f.Path])
	}
	for _, f := range r.NormalizedFiles {
		add(allNorm, sets[f.Path])
	}
	best, bestMask := cost(allRaw), 0
	for mask := 0; mask < 1<<len(r.Sources); mask++ {
		u := chunks{}
		g := map[int]bool{}
		for i, s := range r.Sources {
			if mask&(1<<i) == 0 {
				add(u, sets[s.Raw.Path])
			} else {
				add(u, sets[s.Map.Path])
				if !g[s.Group] {
					add(u, shared[s.Group])
					g[s.Group] = true
				}
			}
		}
		if c := cost(u); c < best {
			best, bestMask = c, mask
		}
	}
	for _, reverse := range []bool{false, true} {
		u := chunks{}
		g := map[int]bool{}
		mask := 0
		for i := range r.Sources {
			j := i
			if reverse {
				j = len(r.Sources) - 1 - i
			}
			s := r.Sources[j]
			n := chunks{}
			add(n, sets[s.Map.Path])
			if !g[s.Group] {
				add(n, shared[s.Group])
			}
			if addCost(u, n) < addCost(u, sets[s.Raw.Path]) {
				add(u, n)
				g[s.Group] = true
				mask |= 1 << j
			} else {
				add(u, sets[s.Raw.Path])
			}
		}
		fmt.Printf("greedyReverse=%t payload=%d mask=%x\n", reverse, cost(u), mask)
	}
	fmt.Printf("sources=%d raw=%d normalized=%d exactBest=%d mask=%x rawChunks=%d normChunks=%d\n", len(r.Sources), cost(allRaw), cost(allNorm), best, bestMask, len(allRaw), len(allNorm))
	for i, s := range r.Sources {
		fmt.Printf("choice=%d normalized=%t source=%s\n", i, bestMask&(1<<i) != 0, s.Raw.Path)
	}
}
