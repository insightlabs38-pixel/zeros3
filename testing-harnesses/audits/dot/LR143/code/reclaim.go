package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"syscall"
	"time"
)

type byteRun struct{ lo, hi int64 }

func safeInterior(x byteRun) byteRun {
	return byteRun{(x.lo + block - 1) / block * block, x.hi / block * block}
}
func union(in []byteRun) []byteRun {
	slices.SortFunc(in, func(x, y byteRun) int {
		if x.lo < y.lo {
			return -1
		}
		if x.lo > y.lo {
			return 1
		}
		return 0
	})
	var out []byteRun
	for _, x := range in {
		if x.hi <= x.lo {
			continue
		}
		if len(out) > 0 && out[len(out)-1].hi >= x.lo {
			out[len(out)-1].hi = max(out[len(out)-1].hi, x.hi)
		} else {
			out = append(out, x)
		}
	}
	return out
}
func physicalSlot(l layout, i, n int64) byteRun {
	lo, _ := l.offsets(i)
	hi := lo + n
	if l == 0 {
		hi += 8
	}
	return byteRun{lo, hi}
}
func reclaimPlan(l layout, ids []int64, source []byte, merged bool) []byteRun {
	// Merge before clipping only if every byte in the interior is from a
	// retired logical slot. The full slot of a short tail is not invented.
	runs := make([]byteRun, 0, len(ids))
	for _, i := range ids {
		runs = append(runs, physicalSlot(l, i, int64(len(fixture(source, i)))))
	}
	if merged {
		runs = union(runs)
	}
	for j := range runs {
		runs[j] = safeInterior(runs[j])
	}
	return union(runs)
}
func main() {
	if len(os.Args) != 3 {
		panic("usage: reclaim SCRATCH INPUT")
	}
	root, input := os.Args[1], os.Args[2]
	source, e := os.ReadFile(input)
	must(e)
	for _, sh := range []string{"dense", "stripe", "scattered", "bursty"} {
		for rep := range 3 {
			ids := shape(sh, 256, 45071+int64(rep))
			slices.Sort(ids)
			for _, what := range []string{"middle", "scatter", "interleave"} {
				retire := map[int64]bool{}
				var doomed []int64
				r := rand.New(rand.NewSource(2831 + int64(rep)))
				random := r.Perm(len(ids) - 1)
				for j, i := range ids {
					which := j >= 48 && j < 192
					if what == "scatter" {
						which = j < len(random) && random[j] < 120
					}
					if what == "interleave" {
						which = j%2 == 1
					}
					if which {
						retire[i] = true
						doomed = append(doomed, i)
					}
				}
				for arm := range 6 {
					an := (arm + rep) % 6
					l := []layout{0, 512}[an/3]
					mode := []string{"marker", "single", "merged"}[an%3]
					run(root, source, sh, what, rep, l, mode, ids, doomed, retire)
				}
			}
		}
	}
}
func run(root string, source []byte, shape, pattern string, rep int, l layout, mode string, ids, doomed []int64, retire map[int64]bool) {
	f, e := os.CreateTemp(root, "reclaim-")
	must(e)
	path := f.Name()
	defer os.Remove(path)
	buf := make([]byte, page+8)
	for _, i := range ids {
		l.put(f, i, fixture(source, i), buf)
	}
	must(f.Sync())
	before := allocated(f)
	t0 := time.Now()
	var zero [8]byte
	for _, i := range doomed {
		pos, tr := l.offsets(i)
		if l == 0 {
			tr = pos + int64(len(fixture(source, i)))
		}
		pwrite(f, zero[:], tr)
	}
	var runs []byteRun
	var planned int64
	if mode != "marker" {
		runs = reclaimPlan(l, doomed, source, mode == "merged")
		for _, r := range runs {
			for _, i := range ids {
				if !retire[i] {
					n := int64(len(fixture(source, i)))
					v := physicalSlot(l, i, n)
					if r.lo < v.hi && v.lo < r.hi {
						panic("punch crosses survivor data")
					}
					pos, tag := l.offsets(i)
					if l == 0 {
						tag = pos + n
					}
					if r.lo < tag+8 && tag < r.hi {
						panic("punch crosses survivor tag")
					}
				}
			}
			const punchKeep = 0x03 // FALLOC_FL_PUNCH_HOLE | FALLOC_FL_KEEP_SIZE
			if e := syscall.Fallocate(int(f.Fd()), punchKeep, r.lo, r.hi-r.lo); e != nil {
				fmt.Printf("LR143 UNSUPPORTED layout=%d mode=%s shape=%s err=%v\n", l, mode, shape, e)
				must(e)
			}
			planned += r.hi - r.lo
		}
	}
	apply := time.Since(t0)
	must(f.Sync())
	after := allocated(f)
	st, e := f.Stat()
	must(e)
	logical := st.Size()
	must(f.Close())
	f, e = os.OpenFile(path, os.O_RDWR, 0600)
	must(e)
	defer f.Close()
	survivors := sha256.New()
	for _, i := range ids {
		want := fixture(source, i)
		got, _ := l.get(f, i, int64(len(want)), buf)
		if got == retire[i] {
			panic(fmt.Sprint("residency mismatch ", i))
		}
		if got {
			if !bytes.Equal(buf[:len(want)], want) {
				panic("survivor changed")
			}
			survivors.Write(buf[:len(want)])
		}
	}
	// Write the retired stream again and check all payloads. Neither punching
	// nor invalidation can alias the refill address or neighboring old data.
	for _, i := range doomed {
		l.put(f, i, fixture(source, i), buf)
	}
	for _, i := range ids {
		want := fixture(source, i)
		ok, _ := l.get(f, i, int64(len(want)), buf)
		if !ok || !bytes.Equal(buf[:len(want)], want) {
			panic("refill changed")
		}
	}
	must(f.Sync())
	refilled := allocated(f)
	fmt.Printf("LR143 shape=%s pattern=%s rep=%d layout=%d mode=%s retired=%d receipts=%d before=%d after=%d refill=%d logical=%d calls=%d planned=%d apply_ns=%d digest=%x\n", shape, pattern, rep, l, mode, len(doomed), 2*len(ids), before, after, refilled, logical, len(runs), planned, apply.Nanoseconds(), survivors.Sum(nil))
}
