//go:build linux

package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

const lr6Tile = 64 << 10
const lr6Q = 4 << 10
const lr6Header = 96
const lr6Row = 64
const lr6ReadLimit = 16 << 10

var lr6Sizes = [...]int{4 << 10, 16 << 10, 32 << 10, 64 << 10}

type lr6Frame struct {
	start, n, kind int
	body           []byte
	hash           [32]byte
}

func (f lr6Frame) charge() int { return len(f.body) + lr6Row }

type lr6Choice []lr6Frame

func (c lr6Choice) bytes() int {
	x := 0
	for _, f := range c {
		x += f.charge()
	}
	return x
}

type lr6TileSet [len(lr6Sizes)]lr6Choice

func lr6Choices(t testing.TB, data []byte) []lr6TileSet {
	t.Helper()
	out := make([]lr6TileSet, (len(data)+lr6Tile-1)/lr6Tile)
	enc := newLZRCEncoder()
	var fl bytes.Buffer
	writer, e := flate.NewWriter(&fl, 6)
	if e != nil {
		t.Fatal(e)
	}
	for k := range out {
		start, end := k*lr6Tile, min((k+1)*lr6Tile, len(data))
		for j, sz := range lr6Sizes {
			for off := start; off < end; off += sz {
				raw := data[off:min(off+sz, end)]
				best, kind := raw, 0
				if v, ok := enc.encodeBlock(nil, raw, len(raw)-1); ok && len(v) < len(best) {
					best, kind = v, 1
				}
				fl.Reset()
				writer.Reset(&fl)
				if _, e := writer.Write(raw); e != nil {
					t.Fatal(e)
				}
				if e := writer.Close(); e != nil {
					t.Fatal(e)
				}
				if fl.Len() < len(best) {
					best, kind = fl.Bytes(), 2
				}
				copyBody := bytes.Clone(best)
				out[k][j] = append(out[k][j], lr6Frame{off, len(raw), kind, copyBody, sha256.Sum256(copyBody)})
			}
		}
	}
	return out
}

func lr6Body(f lr6Frame) ([]byte, error) {
	if sha256.Sum256(f.body) != f.hash {
		return nil, fmt.Errorf("frame SHA mismatch")
	}
	switch f.kind {
	case 0:
		return f.body, nil
	case 1:
		var m lzrcModel
		m.reset()
		dst := make([]byte, f.n)
		if e := lzrcDecode(dst, 0, f.body, &m); e != nil {
			return nil, e
		}
		return dst, nil
	case 2:
		r := flate.NewReader(bytes.NewReader(f.body))
		defer r.Close()
		v, e := io.ReadAll(io.LimitReader(r, int64(f.n)+1))
		if e != nil || len(v) != f.n {
			return nil, fmt.Errorf("flate length: %v", e)
		}
		return v, nil
	}
	return nil, fmt.Errorf("unknown fixture codec")
}

func lr6Flatten(ts []lr6TileSet, lane []int) lr6Choice {
	var c lr6Choice
	for i, p := range ts {
		c = append(c, p[lane[i]]...)
	}
	return c
}

func lr6Fixed(ts []lr6TileSet, j int) []int {
	p := make([]int, len(ts))
	for i := range p {
		p[i] = j
	}
	return p
}

func lr6Guarded(ts []lr6TileSet, limit int) []int {
	out := make([]int, len(ts))
	for k, tsc := range ts {
		best := math.MaxInt
		for j, c := range tsc {
			var ok = true
			for _, f := range c {
				if 2*f.charge() > limit {
					ok = false
					break
				}
			}
			if ok && c.bytes() < best {
				best, out[k] = c.bytes(), j
			}
		}
		if best == math.MaxInt {
			panic("no conservative path")
		}
	}
	return out
}
func lr6Local(c lr6Choice, limit int) bool {
	for j, f := range c {
		if f.charge() > limit || j > 0 && f.charge()+c[j-1].charge() > limit {
			return false
		}
	}
	return true
}
func lr6Exact(ts []lr6TileSet, limit int) []int {
	var prev [len(lr6Sizes)]int
	memo := make([][len(lr6Sizes)]int, len(ts))
	for i, tile := range ts {
		var next [len(lr6Sizes)]int
		for j, c := range tile {
			next[j] = math.MaxInt
			if !lr6Local(c, limit) {
				continue
			}
			cost := c.bytes()
			if i == 0 {
				next[j] = cost
				continue
			}
			for k, p := range ts[i-1] {
				if prev[k] != math.MaxInt && p[len(p)-1].charge()+c[0].charge() <= limit && prev[k]+cost < next[j] {
					next[j] = prev[k] + cost
					memo[i][j] = k
				}
			}
		}
		prev = next
	}
	best := 0
	for i, v := range prev {
		if v < prev[best] {
			best = i
		}
	}
	if prev[best] == math.MaxInt {
		panic("no feasible path")
	}
	out := make([]int, len(ts))
	for i := len(ts) - 1; i >= 0; i-- {
		out[i] = best
		best = memo[i][best]
	}
	return out
}

// On a short prefix exhaustive choices are an independent check of DP state.
func lr6Brute(ts []lr6TileSet, limit int) int {
	best := math.MaxInt
	plan := make([]int, len(ts))
	var goAt func(int)
	goAt = func(i int) {
		if i == len(ts) {
			frames := lr6Flatten(ts, plan)
			if lr6Local(frames, limit) {
				best = min(best, frames.bytes())
			}
			return
		}
		for j := range lr6Sizes {
			plan[i] = j
			goAt(i + 1)
		}
	}
	goAt(0)
	return best
}

type lr6Metrics struct{ p50, p95, worst, decoded95 int }

func lr6StepBounds(c lr6Choice, o, n int) (int, int) {
	lo := sort.Search(len(c), func(i int) bool { return c[i].start+c[i].n > o })
	hi := sort.Search(len(c), func(i int) bool { return c[i].start >= o+n })
	return lo, hi
}
func lr6Percentile(a map[int]int, count, p int) int {
	ks := make([]int, 0, len(a))
	for k := range a {
		ks = append(ks, k)
	}
	sort.Ints(ks)
	target := (count*p + 99) / 100
	for _, k := range ks {
		target -= a[k]
		if target <= 0 {
			return k
		}
	}
	panic("empty or incomplete histogram")
}
func lr6Measure(c lr6Choice, size, n, stride int) lr6Metrics {
	stat, dec := map[int]int{}, map[int]int{}
	worst, count := 0, 0
	for off := 0; off <= size-n; off += stride {
		lo, hi := lr6StepBounds(c, off, n)
		b, d := lr6Header, 0
		for _, f := range c[lo:hi] {
			b += f.charge()
			d += f.n
		}
		count++
		stat[b]++
		dec[d]++
		worst = max(worst, b)
	}
	return lr6Metrics{lr6Percentile(stat, count, 50), lr6Percentile(stat, count, 95), worst, lr6Percentile(dec, count, 95)}
}
func lr6Check(t testing.TB, c lr6Choice, raw []byte) {
	t.Helper()
	for _, f := range c {
		data, e := lr6Body(f)
		if e != nil || !bytes.Equal(data, raw[f.start:f.start+f.n]) {
			t.Fatalf("frame %d codec %d: %v", f.start, f.kind, e)
		}
	}
	r := rand.New(rand.NewPCG(541, 909))
	probes := []int{0, len(raw) - lr6Q}
	for _, f := range c {
		if at := f.start - 1; at >= 0 && at <= len(raw)-lr6Q {
			probes = append(probes, at)
		}
	}
	for range 128 {
		probes = append(probes, r.IntN(len(raw)-lr6Q+1))
	}
	for _, o := range probes {
		lo, hi := lr6StepBounds(c, o, lr6Q)
		var got []byte
		for _, f := range c[lo:hi] {
			b, e := lr6Body(f)
			if e != nil {
				t.Fatal(e)
			}
			got = append(got, b[max(0, o-f.start):min(f.n, o+lr6Q-f.start)]...)
		}
		if !bytes.Equal(got, raw[o:o+lr6Q]) {
			t.Fatalf("range %d differs", o)
		}
	}
}

func TestLR6NativeBudget(t *testing.T) {
	names := []string{"zeros3-prefix", "control", "compiler-elf", "unicode-tables", "parquet-plain", "timezone-crosscheck"}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			var raw []byte
			if name == "control" {
				r := rand.New(rand.NewPCG(17, 307))
				raw = make([]byte, 4*lr6Tile)
				for i := range raw {
					if i/lr6Tile%2 == 0 {
						raw[i] = byte(r.Uint32())
					} else {
						raw[i] = byte(i % 103)
					}
				}
			} else {
				var e error
				raw, e = os.ReadFile(filepath.Join(os.Getenv("LR6_CORPUS"), name))
				if e != nil {
					t.Fatal(e)
				}
			}
			if len(raw) < lr6Tile {
				t.Fatal("corpus too small")
			}
			start := time.Now()
			ts := lr6Choices(t, raw)
			t.Logf("OPTIONS %s logical=%d sha=%x wall_ms=%.2f", name, len(raw), sha256.Sum256(raw), float64(time.Since(start).Microseconds())/1000)
			kib := func(label string, ps []int) {
				c := lr6Flatten(ts, ps)
				u := lr6Measure(c, len(raw), lr6Q, 1)
				s := lr6Measure(c, len(raw), lr6Q, lr6Q)
				wide := lr6Measure(c, len(raw), lr6Tile, 4096)
				if (label == "guard" || label == "exact") && u.worst > lr6ReadLimit {
					t.Fatalf("cap exceeded: %s %d", label, u.worst)
				}
				lr6Check(t, c, raw)
				var by [len(lr6Sizes)]int
				for _, x := range ps {
					by[x]++
				}
				t.Logf("LAYOUT %s %s archive=%d frames=%d p50=%d p95=%d max=%d aligned_p95=%d decoded_p95=%d wide_p95=%d tiles=%v", name, label, c.bytes()+lr6Header, len(c), u.p50, u.p95, u.worst, s.p95, u.decoded95, wide.p95, by)
			}
			for i, sz := range lr6Sizes {
				kib(fmt.Sprintf("fixed-%d", sz>>10), lr6Fixed(ts, i))
			}
			limit := lr6ReadLimit - lr6Header
			trial := ts[:min(3, len(ts))]
			if a, b := lr6Flatten(trial, lr6Exact(trial, limit)).bytes(), lr6Brute(trial, limit); a != b {
				t.Fatalf("DP cost %d differs from brute-force minimum %d", a, b)
			}
			kib("guard", lr6Guarded(ts, limit))
			kib("exact", lr6Exact(ts, limit))
		})
	}
}
