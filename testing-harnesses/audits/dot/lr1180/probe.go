package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"time"
)

func read(name string, tar bool) []byte {
	b, e := os.ReadFile(name)
	if e != nil {
		panic(e)
	}
	if !tar {
		return b
	}
	r, e := gzip.NewReader(bytes.NewReader(b))
	if e != nil {
		panic(e)
	}
	defer r.Close()
	b, e = io.ReadAll(r)
	if e != nil {
		panic(e)
	}
	return b
}

func word(b []byte, w int) uint64 {
	switch w {
	case 1:
		return uint64(b[0])
	case 2:
		return uint64(binary.BigEndian.Uint16(b))
	case 4:
		return uint64(binary.BigEndian.Uint32(b))
	case 8:
		return binary.BigEndian.Uint64(b)
	default:
		panic("bad width")
	}
}
func cutWide(b []byte, w, pivot int, gated bool) int {
	stop := min(len(b), cdcMaxChunkSize)
	if pivot+w > stop {
		return stop
	}
	var target uint64
	for i := 0; i <= pivot-w; i++ {
		target = max(target, word(b[i:], w))
	}
	hi := byte(target >> (8 * (w - 1)))
	for i := pivot; i <= stop-w; i += 64 {
		end := min(i+64, stop-w+1)
		if gated {
			maybe := false
			for j := i; j < end; j++ {
				if b[j] >= hi {
					maybe = true
					break
				}
			}
			if !maybe {
				continue
			}
		}
		for j := i; j < end; j++ {
			if word(b[j:], w) >= target {
				return j
			}
		}
	}
	return stop
}

type prof struct {
	Mean        float64
	P95, Chunks int
	Cuts        []int `json:"-"`
}

func profile(b []byte, cut func([]byte) int) prof {
	var s []int
	for i := 0; i < len(b); {
		n := cut(b[i:])
		if n <= 0 || n > len(b)-i {
			panic("wrong boundary")
		}
		s = append(s, n)
		i += n
	}
	sorted := slices.Clone(s)
	slices.Sort(sorted)
	return prof{float64(len(b)) / float64(len(s)), sorted[(len(s)-1)*95/100], len(s), s}
}
func seen(b []byte, p prof) map[[32]byte][][]byte {
	out := make(map[[32]byte][][]byte)
	for _, n := range p.Cuts {
		data := b[:n]
		h := sha256.Sum256(data)
		out[h] = append(out[h], data)
		b = b[n:]
	}
	return out
}
func reuse(b []byte, p prof, old map[[32]byte][][]byte) int {
	total := 0
	for _, n := range p.Cuts {
		available := b[:n]
		h := sha256.Sum256(available)
		for _, o := range old[h] {
			if bytes.Equal(available, o) {
				total += n
				break
			}
		}
		b = b[n:]
	}
	return total
}
func main() {
	if len(os.Args) != 8 {
		panic("need two train, two curl holdouts, two CMake holdouts and mode")
	}
	tar := os.Args[7] == "tar"
	train := [][]byte{read(os.Args[1], tar), read(os.Args[2], tar)}
	var gearMean, gearP95 float64
	for _, a := range train {
		r := profile(a, findCDCBoundary)
		gearMean += r.Mean / 2
		gearP95 += float64(r.P95) / 2
	}
	type variant struct {
		Width, Pivot        int
		TrainMean, TrainP95 float64
	}
	chosen := []variant{{0, 0, gearMean, gearP95}}
	for _, w := range []int{1, 2, 4, 8} {
		best := math.Inf(1)
		var current variant
		for k := 16; k <= 96; k += 4 {
			var mean, p95 float64
			for _, a := range train {
				r := profile(a, func(b []byte) int { return cutWide(b, w, k<<10, true) })
				mean += r.Mean / 2
				p95 += float64(r.P95) / 2
			}
			score := math.Abs(math.Log(mean/gearMean)) + 0.5*math.Abs(math.Log(p95/gearP95))
			if score < best {
				best = score
				current = variant{w, k, mean, p95}
			}
		}
		chosen = append(chosen, current)
	}
	out := json.NewEncoder(os.Stdout)
	for j, family := range []string{"curl", "cmake"} {
		a, b := read(os.Args[3+2*j], tar), read(os.Args[4+2*j], tar)
		for _, x := range chosen {
			cut := findCDCBoundary
			if x.Width != 0 {
				cut = func(b []byte) int { return cutWide(b, x.Width, x.Pivot<<10, true) }
			}
			ap, bp := profile(a, cut), profile(b, cut)
			if x.Width != 0 {
				ungated := func(b []byte) int { return cutWide(b, x.Width, x.Pivot<<10, false) }
				if !slices.Equal(ap.Cuts, profile(a, ungated).Cuts) || !slices.Equal(bp.Cuts, profile(b, ungated).Cuts) {
					panic("not exact to overlap-complete comparator")
				}
			}
			// Run boundaries in isolation; no physical-store or wire timing.
			var elapsed []int64
			for run := 0; run < 5; run++ {
				start := time.Now()
				if g := profile(b, cut); g.Chunks != bp.Chunks {
					panic("nonrepeatable")
				}
				elapsed = append(elapsed, time.Since(start).Nanoseconds())
			}
			slices.Sort(elapsed)
			row := map[string]any{"family": family, "mode": os.Args[7], "variant": x, "old": ap, "new": bp,
				"newBytes": len(b), "newReused": reuse(b, bp, seen(a, ap)), "scanMedianNs": elapsed[2]}
			if e := out.Encode(row); e != nil {
				panic(fmt.Sprint(e))
			}
		}
	}
}
