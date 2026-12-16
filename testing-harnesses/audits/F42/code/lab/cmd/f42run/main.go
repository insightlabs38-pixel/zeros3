// f42run runs the F42 recognition lanes over a corpus directory and writes one TSV row per
// (object, lane, case). Truth is read only to supply lane-1 recipes and lane-2 hints and to
// label rows afterwards; lane 3 sees bytes only.
//
//	f42run lanes <corpus dir> <truth.json> <window bytes>
package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	lab "f42lab"
)

type truth struct {
	Name   string
	Family string
	Cls    string
	Recipe *lab.Recipe
	Hint   *big.Int
	Lane3  bool
	Size   int64
	Note   string
}

func cpu() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func hintBytes(h *big.Int) []byte {
	if h == nil {
		return []byte{0x39, 0x30} // 12345: a fixed hint for objects with none
	}
	b := h.Bytes() // big-endian
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return b
}

func main() {
	if len(os.Args) != 5 || os.Args[1] != "lanes" {
		fmt.Fprintln(os.Stderr, "usage: f42run lanes <dir> <truth.json> <window>")
		os.Exit(2)
	}
	dir := os.Args[2]
	var ts []truth
	tb, err := os.ReadFile(os.Args[3])
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(tb, &ts); err != nil {
		panic(err)
	}
	var window int64
	fmt.Sscan(os.Args[4], &window)
	fmt.Println("name\tfamily\tcls\tlane3_eligible\tsize\tlane\tcase\taccept\tnominated\tscreened\tgenerated\twall_us\tcpu_us\talloc\treason\trecipe_bytes")
	for _, t := range ts {
		f, err := os.Open(filepath.Join(dir, t.Name))
		if err != nil {
			panic(err)
		}
		row := func(lane int, cas string, run func() lab.Result) {
			var m0, m1 runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&m0)
			c0, w0 := cpu(), time.Now()
			res := run()
			w, c := time.Since(w0), cpu()-c0
			runtime.ReadMemStats(&m1)
			rb := 0
			if res.Accept {
				b, err := res.Recipe.Marshal()
				if err != nil {
					panic(err)
				}
				rb = len(b)
				// adoption invariant: the accepted recipe reproduces the object (already checked by VerifyExact)
			}
			fmt.Printf("%s\t%s\t%s\t%v\t%d\t%d\t%s\t%v\t%d\t%d\t%d\t%d\t%d\t%d\t%s\t%d\n", t.Name, t.Family, t.Cls, t.Lane3, t.Size,
				lane, cas, res.Accept, res.Nominated, res.Screened, res.Generated, w.Microseconds(), c.Microseconds(),
				m1.TotalAlloc-m0.TotalAlloc, res.Reason, rb)
		}
		// lane 1: the producer's own recipe, and a wrong recipe for every object
		if t.Recipe != nil {
			r := *t.Recipe
			row(1, "true-recipe", func() lab.Result { return lab.Lane1(f, t.Size, &r) })
			w := *t.Recipe
			switch w.Op {
			case lab.OpMT19937:
				w.Seed = append(append([]byte(nil), w.Seed...), 1) // a different (larger) seed
			case lab.OpPhilox64, lab.OpPhilox32:
				w.Key[0]++
			case lab.OpPCG64:
				w.Lo++
			case lab.OpSplitMix:
				w.Start++
			case lab.OpConst:
				w.B++
			default:
				w.Off++ // procedural: shifted phase
			}
			row(1, "wrong-recipe", func() lab.Result { return lab.Lane1(f, t.Size, &w) })
		} else {
			claim := lab.Catalog[0].Make(12345, t.Size, 0)
			row(1, "claimed-recipe", func() lab.Result { return lab.Lane1(f, t.Size, claim) })
		}
		row(2, "hint", func() lab.Result { return lab.Lane2(f, t.Size, hintBytes(t.Hint), window) })
		row(3, "bytes", func() lab.Result { return lab.Lane3(f, t.Size) })
		f.Close()
	}
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	fmt.Fprintf(os.Stderr, "maxrss_kib=%d\n", ru.Maxrss)
}
