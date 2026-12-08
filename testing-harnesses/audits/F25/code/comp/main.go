// f25comp: synthetic shared-component discovery (F25 research tool, standard library only).
// usage: f25comp -list paths.txt -out comp.bin [-avg 128] [-cap bytes] [-minobj 2]
// Splits every object into fine content-defined chunks (gear hash), counts in how many distinct objects each
// chunk occurs, and writes the component: the chunks shared by >= minobj objects, once each, in first-occurrence
// order (runs from one object stay adjacent). With -cap, the most widely shared chunks are kept first.
package main

import (
	"bufio"
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"sort"
)

var gear [256]uint64

func init() {
	x := uint64(0x9e3779b97f4a7c15)
	for i := range gear {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		gear[i] = x
	}
}

func cuts(b []byte, avg int) []int {
	mask := uint64(avg - 1)
	minL, maxL := avg/4, avg*8
	var out []int
	var h uint64
	start := 0
	for i := 0; i < len(b); i++ {
		h = (h << 1) + gear[b[i]]
		n := i + 1 - start
		if (n >= minL && h&mask == 0) || n >= maxL {
			out = append(out, i+1)
			start, h = i+1, 0
		}
	}
	if start < len(b) {
		out = append(out, len(b))
	}
	return out
}

func main() {
	list := flag.String("list", "", "file of paths")
	out := flag.String("out", "comp.bin", "component output")
	avg := flag.Int("avg", 128, "average chunk (power of 2)")
	capB := flag.Int64("cap", 0, "component byte cap (0: none)")
	minObj := flag.Int("minobj", 2, "objects a chunk must occur in")
	flag.Parse()
	f, err := os.Open(*list)
	if err != nil {
		panic(err)
	}
	var paths []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		paths = append(paths, sc.Text())
	}
	type occ struct {
		objs  int
		last  int
		first int64 // global order of first occurrence
		n     int
	}
	seen := map[[32]byte]*occ{}
	type piece struct {
		sum [32]byte
		obj int
		b   []byte
	}
	var order []piece
	var total int64
	for oi, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		total += int64(len(b))
		prev := 0
		for _, c := range cuts(b, *avg) {
			s := sha256.Sum256(b[prev:c])
			o := seen[s]
			if o == nil {
				o = &occ{last: -1, first: int64(len(order)), n: c - prev}
				seen[s] = o
				order = append(order, piece{s, oi, b[prev:c]})
			}
			if o.last != oi {
				o.objs++
				o.last = oi
			}
			prev = c
		}
	}
	var keep []piece
	for _, p := range order {
		if seen[p.sum].objs >= *minObj {
			keep = append(keep, p)
		}
	}
	if *capB > 0 {
		idx := make([]int, len(keep))
		for i := range idx {
			idx[i] = i
		}
		sort.SliceStable(idx, func(a, b int) bool {
			oa, ob := seen[keep[idx[a]].sum], seen[keep[idx[b]].sum]
			return (oa.objs-1)*oa.n > (ob.objs-1)*ob.n
		})
		var sz int64
		sel := map[int]bool{}
		for _, i := range idx {
			if sz+int64(len(keep[i].b)) > *capB {
				continue
			}
			sz += int64(len(keep[i].b))
			sel[i] = true
		}
		var k2 []piece
		for i, p := range keep {
			if sel[i] {
				k2 = append(k2, p)
			}
		}
		keep = k2
	}
	w, err := os.Create(*out)
	if err != nil {
		panic(err)
	}
	bw := bufio.NewWriter(w)
	var cb int64
	for _, p := range keep {
		bw.Write(p.b)
		cb += int64(len(p.b))
	}
	bw.Flush()
	w.Close()
	var shared, sharedRefs int64
	for _, o := range seen {
		if o.objs >= *minObj {
			shared += int64(o.n)
			sharedRefs += int64(o.n) * int64(o.objs)
		}
	}
	fmt.Printf("F25COMP\tobjects=%d\tlogical=%d\tunique_chunks=%d\tshared_bytes=%d\tshared_ref_bytes=%d\tcomponent=%d\tavg=%d\tcap=%d\n", len(paths), total, len(seen), shared, sharedRefs, cb, *avg, *capB)
}
