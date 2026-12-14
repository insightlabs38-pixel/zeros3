package main

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
)

func word(d []byte, w int) uint64 {
	switch w {
	case 1:
		return uint64(d[0])
	case 2:
		return uint64(binary.LittleEndian.Uint16(d))
	case 4:
		return uint64(binary.LittleEndian.Uint32(d))
	case 8:
		return binary.LittleEndian.Uint64(d)
	}
	panic("unsupported width")
}
func wram(d []byte, w, window, lower, upper int, gated bool) int {
	n := min(len(d), upper)
	d = d[:n]
	end := n - w + 1
	if end <= max(lower, window) {
		return n
	}
	var hi uint64
	for i := 0; i < window; i++ {
		hi = max(hi, word(d[i:], w))
	}
	gate := byte(hi >> uint(8*(w-1)))
	for i := max(lower, window); i < end; i++ {
		if gated && d[i+w-1] < gate {
			continue
		}
		if word(d[i:], w) >= hi {
			return i
		}
	}
	return n
}
func oracle() int {
	r := rand.New(rand.NewPCG(861, 3144))
	n := 0
	for i := 0; i < 4096; i++ {
		b := make([]byte, r.IntN(4096)+7)
		for x := range b {
			switch i % 4 {
			case 0:
				b[x] = byte(r.Uint32())
			case 1:
				b[x] = byte(r.Uint32() % 3)
			case 2:
				b[x] = 0xff
			case 3:
				b[x] = byte(x % 17)
			}
		}
		for _, w := range []int{1, 2, 4, 8} {
			k := r.IntN(255) + 1
			a, c := wram(b, w, k, 7, 2048, false), wram(b, w, k, 7, 2048, true)
			if a != c || a <= 0 || a > min(2048, len(b)) {
				panic("gate or tail changes a boundary")
			}
			n++
		}
	}
	return n
}
func read(path string) []byte {
	f, e := os.Open(path)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		panic(e)
	}
	defer g.Close()
	const capBytes = 96 << 20
	b, e := io.ReadAll(io.LimitReader(g, capBytes))
	if e != nil || len(b) == 0 || len(b) == capBytes {
		panic("bad or oversized fixture")
	}
	return b
}
func mean(body []byte, cut func([]byte) int) float64 {
	n, k := len(body), 0
	for len(body) > 0 {
		j := cut(body)
		if j < 1 || j > len(body) {
			panic("invalid chunk")
		}
		body = body[j:]
		k++
	}
	return float64(n) / float64(k)
}

type receipt struct {
	Input, Unique, Chunks, Distinct, P95, Forced int
	Mean, DER                                    float64
}

func replay(paths []string, cut func([]byte) int) receipt {
	var r receipt
	seen := map[[32]byte]bool{}
	var sizes []int
	for _, f := range paths {
		b := read(f)
		for len(b) > 0 {
			l := cut(b)
			if l < 1 || l > len(b) {
				panic("invalid chunk")
			}
			id := sha256.Sum256(b[:l])
			if !seen[id] {
				seen[id] = true
				r.Unique += l
			}
			r.Input += l
			r.Chunks++
			if l == cdcMaxChunkSize {
				r.Forced++
			}
			sizes = append(sizes, l)
			b = b[l:]
		}
	}
	sort.Ints(sizes)
	r.Distinct = len(seen)
	r.P95 = sizes[(len(sizes)-1)*95/100]
	r.DER = float64(r.Input) / float64(r.Unique)
	r.Mean = float64(r.Input) / float64(r.Chunks)
	return r
}
func main() {
	if len(os.Args) != 2 {
		panic("supply fixtures root")
	}
	root := os.Args[1]
	train := read(filepath.Join(root, "lr737/fixture/curl-8.19.0.tar.gz"))
	train = train[:min(len(train), 8<<20)]
	target := mean(train, findCDCBoundary)
	type arm struct {
		name      string
		window, w int
		train     float64
		cut       func([]byte) int
	}
	arms := []arm{{"gear", 0, 0, target, findCDCBoundary}}
	for _, w := range []int{1, 2, 4, 8} {
		best := arm{name: fmt.Sprintf("wram%d", w), w: w}
		err := math.Inf(1)
		for _, window := range []int{8, 16, 32, 64, 128, 256, 512, 1024, 2048, 4096, 6144, 8192, 12288, 16384, 20480, 24576, 28672, 32768, 36864, 40960, 49152, 57344, 65536} {
			fn := func(b []byte) int { return wram(b, w, window, cdcMinChunkSize, cdcMaxChunkSize, true) }
			got := mean(train, fn)
			if abs := math.Abs(got - target); abs < err {
				err = abs
				best.window, best.train, best.cut = window, got, fn
			}
		}
		arms = append(arms, best)
	}
	sets := map[string][]string{}
	for n := 20; n <= 24; n++ {
		sets["curl"] = append(sets["curl"], filepath.Join(root, fmt.Sprintf("lr737/fixture/curl-8.%d.0.tar.gz", n)))
	}
	for n := 7; n <= 9; n++ {
		sets["libarchive"] = append(sets["libarchive"], filepath.Join(root, fmt.Sprintf("lr803/fixture/libarchive-3.8.%d.tar.gz", n)))
	}
	out := map[string]any{"exact_gate_cases": oracle(), "gear_training_mean": target}
	for _, a := range arms {
		out[a.name] = map[string]any{"width": a.w, "window": a.window, "training_mean": a.train, "curl": replay(sets["curl"], a.cut), "libarchive": replay(sets["libarchive"], a.cut)}
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if e := enc.Encode(out); e != nil {
		panic(e)
	}
}
