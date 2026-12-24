// f53gf: exactness and speed of GF(2^8) kernels for protection sets: engine (pinned) vs candidates.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"sort"
	"time"
)

func check() {
	r := rand.New(rand.NewPCG(7, 9))
	cases := 0
	for _, n := range []int{0, 1, 7, 8, 9, 63, 4095, 4096, 4097, 16384, 16391, 70000} {
		src := make([]byte, n)
		for i := range src {
			src[i] = byte(r.Uint32())
		}
		for i := 0; i <= 4; i++ {
			a := make([]byte, n)
			for j := range a {
				a[j] = byte(r.Uint32())
			}
			b := bytes.Clone(a)
			protFold(a, i, src)
			foldPow(b, i, src)
			if !bytes.Equal(a, b) {
				panic(fmt.Sprintf("foldPow n=%d i=%d", n, i))
			}
			cases++
		}
		for k := 1; k <= 16; k++ {
			srcs := make([][]byte, k)
			c := make([]byte, k)
			for t := range srcs {
				srcs[t] = make([]byte, n)
				for j := range srcs[t] {
					srcs[t][j] = byte(r.Uint32())
				}
				c[t] = byte(r.Uint32())
			}
			if k == 3 {
				c[1] = 0
			}
			want, got := make([]byte, n), make([]byte, n)
			for j := range want {
				want[j] = byte(j)
			}
			copy(got, want)
			for t := range srcs {
				protMulAdd(want, srcs[t], c[t])
			}
			mulAddRows(got, srcs, c)
			if !bytes.Equal(want, got) {
				panic(fmt.Sprintf("mulAddRows n=%d k=%d", n, k))
			}
			cases++
		}
	}
	// every coefficient against the multiplication table, one source
	x := make([]byte, 256)
	for i := range x {
		x[i] = byte(i)
	}
	for c := 0; c < 256; c++ {
		got := make([]byte, 256)
		mulAddRows(got, [][]byte{x}, []byte{byte(c)})
		for i := range got {
			if got[i] != gmul(byte(c), byte(i)) {
				panic("coef")
			}
		}
		cases++
	}
	fmt.Fprintf(os.Stderr, "exactness: %d cases equal\n", cases)
}

func med(f func(), bytes int, reps int) float64 {
	it := 1
	for {
		t := time.Now()
		for range it {
			f()
		}
		if time.Since(t) > 20*time.Millisecond {
			break
		}
		it *= 2
	}
	it *= 4
	var v []float64
	for range reps {
		t := time.Now()
		for range it {
			f()
		}
		v = append(v, float64(bytes)*float64(it)/time.Since(t).Seconds()/1e6)
	}
	sort.Float64s(v)
	return v[len(v)/2]
}

func main() {
	reps := flag.Int("reps", 5, "")
	rounds := flag.Int("rounds", 3, "ABBA rounds")
	flag.Parse()
	check()
	r := rand.New(rand.NewPCG(1, 1))
	const run = 256 << 10 // the encoder's read run
	src := make([]byte, run)
	for i := range src {
		src[i] = byte(r.Uint32())
	}
	acc := make([]byte, run)
	enc := json.NewEncoder(os.Stdout)
	emit := func(name, arm string, round int, mbps float64) {
		enc.Encode(map[string]any{"kernel": name, "arm": arm, "round": round, "mb_per_s": mbps})
	}
	const slice = 16 << 10
	for round := range *rounds {
		for _, arm := range []string{"pin", "cand", "cand", "pin"} {
			for i := 1; i <= 3; i++ {
				f := func() { protFold(acc, i, src) }
				if arm == "cand" {
					f = func() { foldPow(acc, i, src) }
				}
				emit(fmt.Sprintf("fold i=%d (256 KiB run)", i), arm, round, med(f, run, *reps))
			}
			for _, k := range []int{4, 8, 16} {
				srcs := make([][]byte, k)
				c := make([]byte, k)
				for t := range srcs {
					srcs[t] = src[t*slice%run:][:slice]
					c[t] = byte(r.IntN(255) + 1)
				}
				dst := make([]byte, slice)
				f := func() {
					for t := range srcs {
						protMulAdd(dst, srcs[t], c[t])
					}
				}
				if arm == "cand" {
					f = func() { mulAddRows(dst, srcs, c) }
				}
				// MB of decoded output per second (one lost column from k sources, 16 KiB slice)
				emit(fmt.Sprintf("decode one column k=%d (output MB/s)", k), arm, round, med(f, slice, *reps))
			}
		}
	}
}
