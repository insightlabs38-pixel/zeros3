// f42bench (post-freeze): forward-source costs. Interleaved repetitions over all sources; an A/A pair
// (philox64 twice) measures run-to-run noise. Single goroutine unless stated; nothing else runs.
//
//	f42bench <reps>
package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"slices"
	"strconv"
	"sync"
	"time"

	lab "f42lab"
)

type src struct {
	name string
	r    lab.Recipe
	ck   int64
}

const big = int64(1) << 50

func sources() []src {
	pat := make([]byte, 4000)
	for i := range pat {
		pat[i] = byte(i * 7)
	}
	tpl := make([]byte, 64)
	return []src{
		{"const", lab.Recipe{Op: lab.OpConst, B: 7, Size: big}, 0},
		{"periodic4000", lab.Recipe{Op: lab.OpPeriod, Pat: pat, Size: big}, 0},
		{"iramp8", lab.Recipe{Op: lab.OpIRamp, Width: 8, Start: 5, Step: 3, Size: big}, 0},
		{"framp64", lab.Recipe{Op: lab.OpFRamp, Width: 8, FStart: 1.5, FStep: 0.25, Size: big}, 0},
		{"records64", lab.Recipe{Op: lab.OpRecord, Pat: tpl, Fields: []lab.Field{{At: 0, Width: 4, Start: 1, Step: 1}, {At: 4, Width: 8, Start: 1e12, Step: 1000}}, Size: big}, 0},
		{"philox32", lab.Recipe{Op: lab.OpPhilox32, Key: [2]uint64{7, 0}, Size: big}, 0},
		{"philox64", lab.Recipe{Op: lab.OpPhilox64, Key: [2]uint64{7, 0}, Size: big}, 0},
		{"philox64-AA", lab.Recipe{Op: lab.OpPhilox64, Key: [2]uint64{7, 0}, Size: big}, 0},
		{"splitmix", lab.Recipe{Op: lab.OpSplitMix, Start: 9, Size: big}, 0},
		{"pcg64", lab.Recipe{Op: lab.OpPCG64, Hi: 1, Lo: 2, IHi: 3, ILo: 5, Size: big}, 0},
		{"mt19937", lab.Recipe{Op: lab.OpMT19937, Seed: []byte{25}, Size: big}, 0},
		{"mt19937-ck64k", lab.Recipe{Op: lab.OpMT19937, Seed: []byte{25}, Size: big}, 1 << 16},
	}
}

func newSrc(s src) *lab.Source {
	r := s.r
	x, err := lab.NewSource(&r)
	if err != nil {
		panic(s.name)
	}
	x.CkEvery = s.ck
	return x
}

func timeit(f func()) time.Duration {
	t := time.Now()
	f()
	return time.Since(t)
}

func main() {
	reps, _ := strconv.Atoi(os.Args[1])
	res := map[string][]time.Duration{}
	add := func(k string, d time.Duration) { res[k] = append(res[k], d) }
	buf := make([]byte, 64<<20)
	small := make([]byte, 4096)
	for rep := 0; rep < reps; rep++ {
		// SHA-256 comparator on the same buffer size
		add("sha256/64MiB", timeit(func() { sha256.Sum256(buf) }))
		for _, s := range sources() {
			isMT := s.r.Op == lab.OpMT19937
			// init: new source and the first 16 bytes
			add(s.name+"/init+16B", timeit(func() { x := newSrc(s); x.ReadAt(small[:16], 0) }))
			// sequential: 64 MiB whole via 1 MiB reads on one source
			x := newSrc(s)
			add(s.name+"/seq64MiB", timeit(func() {
				for off := int64(0); off < int64(len(buf)); off += 1 << 20 {
					x.ReadAt(buf[off:off+1<<20], off)
				}
			}))
			// cold 4 KiB reads at offsets (fresh source each time); MT only to 2^30 (linear)
			for _, sh := range []int{0, 20, 30, 40} {
				if isMT && sh > 30 {
					continue
				}
				off := int64(1)<<sh + 13 // unaligned
				add(fmt.Sprintf("%s/cold4KiB@2^%d", s.name, sh), timeit(func() { y := newSrc(s); y.ReadAt(small, off) }))
			}
			// warm: a source that has served a read at 2^30 serves 4 KiB reads nearby (forward, then backward)
			if isMT {
				y := newSrc(s)
				y.ReadAt(small, 1<<30)
				add(s.name+"/warm4KiB@2^30+1MiB", timeit(func() { y.ReadAt(small, 1<<30+1<<20) }))
				add(s.name+"/warm4KiB@2^30-1MiB(back)", timeit(func() { y.ReadAt(small, 1<<30-1<<20) }))
				fmt.Fprintf(os.Stderr, "%s checkpoint_bytes_after_2^30=%d\n", s.name, y.CheckpointBytes())
			}
			// 64 small word-boundary ranges (3..61 bytes) at spread offsets on one source
			add(s.name+"/64smallranges", timeit(func() {
				y := newSrc(s)
				for i := int64(0); i < 64; i++ {
					y.ReadAt(small[:3+i%59], i*(1<<16)+i%8)
				}
			}))
			// parallel: 4 goroutines x 16 MiB distinct ranges, own source each (MT: own cursors)
			if !isMT || s.ck > 0 {
				add(s.name+"/par4x16MiB", timeit(func() {
					var wg sync.WaitGroup
					for g := 0; g < 4; g++ {
						wg.Add(1)
						go func(g int) {
							defer wg.Done()
							y := newSrc(s)
							b := buf[g*(16<<20) : (g+1)*(16<<20)]
							for off := 0; off < len(b); off += 1 << 20 {
								y.ReadAt(b[off:off+1<<20], int64(g)*(16<<20)+int64(off))
							}
						}(g)
					}
					wg.Wait()
				}))
			}
		}
	}
	keys := make([]string, 0, len(res))
	for k := range res {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	fmt.Println("measure\treps\tmedian_us\tmin_us\tmax_us\tMB/s_median")
	for _, k := range keys {
		d := res[k]
		slices.Sort(d)
		med := d[len(d)/2]
		mbps := ""
		var by float64
		switch {
		case hasSuffix(k, "64MiB"):
			by = 64 << 20
		case hasSuffix(k, "par4x16MiB"):
			by = 64 << 20
		}
		if by > 0 {
			mbps = fmt.Sprintf("%.0f", by/1e6/med.Seconds())
		}
		fmt.Printf("%s\t%d\t%.1f\t%.1f\t%.1f\t%s\n", k, len(d), us(med), us(d[0]), us(d[len(d)-1]), mbps)
	}
}

func us(d time.Duration) float64 { return float64(d.Nanoseconds()) / 1e3 }
func hasSuffix(s, x string) bool { return len(s) >= len(x) && s[len(s)-len(x):] == x }
