package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"time"
)

type geometry struct{ rows, meta, oldLane, newLane int64 }

var sizes = [7]geometry{
	{0, 100, 160, 0}, {16, 100, 720, 640}, {512, 100, 25600, 20880},
	{16, 65536, 26880, 640}, {16, 262144, 105520, 640},
	{16384, 100, 761856, 679800}, {16384, 262144, 710000, 679800},
}

type ob struct {
	key                    [32]byte
	logical, old, new, cpu int64
}

func objects(n, kind, seed int) []ob {
	r := rand.New(rand.NewPCG(uint64(401+seed), uint64(789+kind)))
	out := make([]ob, n)
	for i := range out {
		x := r.IntN(100)
		var s geometry
		switch {
		case x < 43:
			s = sizes[0]
		case x < 73:
			s = sizes[1]
		case x < 87:
			s = sizes[2]
		case x < 94:
			s = sizes[3]
		case x < 98:
			s = sizes[4]
		case x < 99:
			s = sizes[5]
		default:
			s = sizes[6]
		}
		if kind == 1 && i%8 == 0 {
			s = sizes[4]
		}
		if kind == 2 && i%6 == 0 {
			s = sizes[6]
		}
		if kind == 3 && i%12 == 0 {
			s = sizes[4]
		}
		if kind == 3 && i%12 == 1 {
			s = sizes[5]
		}
		// Binary-dominant holdout. Binary rows have exact compact
		// arrays; 70%, 80%, 90% and 100% are fixed independently of locality.
		bin := r.IntN(10) < 7+kind
		if bin {
			s.oldLane = s.rows * 40
			if s.rows >= 16384 {
				s.oldLane = s.rows*36 + 8*((s.rows+127)/128) + 64
			}
			s.newLane = s.oldLane
		}
		const structCost = 1024
		out[i] = ob{sha256.Sum256([]byte(fmt.Sprintf("LR164-%d-%d", seed, i))), structCost + s.meta + func() int64 {
			if bin {
				return s.oldLane
			}
			return s.rows * 40
		}(), structCost + s.meta + s.oldLane, structCost + s.meta + s.newLane, 400 + s.meta/8 + s.rows*16}
	}
	return out
}
func requests(n, kind, seed int) []int {
	r := rand.New(rand.NewPCG(uint64(104+seed), uint64(3201+kind)))
	z := rand.NewZipf(r, 1.12, 2, uint64(n-1))
	a := make([]int, 1<<16)
	for i := range a {
		q := int(z.Uint64())
		if kind == 1 && i%6 == 0 {
			q = r.IntN(n)
		}
		if kind == 2 && i%5 == 0 {
			q = (i / 5) % n
		}
		if kind == 3 {
			q = (q + ((i * 4 / len(a)) * (n / 4))) % n
		}
		a[i] = q
	}
	return a
}
func run(budget int64, mode int, objs []ob, req []int) (miss, ev, over, bypass, maxReal, missWork, timeNS int64) {
	var sh [8]clockShard[int64]
	var ghost [8][4096]uint64
	for i := range sh {
		sh[i].init(budget / 8)
	}
	var actual int64
	base := time.Now()
	for _, idx := range req {
		o := objs[idx]
		part := o.key[0] & 7
		s := &sh[part]
		if s.getLocked(o.key) != nil {
			continue
		}
		miss++
		missWork += o.cpu
		cost, actualBytes := o.logical, o.old
		switch mode {
		case 1:
			cost = o.old
		case 2, 3:
			cost, actualBytes = o.new, o.new
		}
		if mode == 3 && cost > budget/8/16 {
			nonce := uint64(idx + 1)
			g := &ghost[part][nonce%4096]
			if *g != nonce {
				*g = nonce
				bypass++
				continue
			}
		}
		// The exact CLOCK policy performs byte-based eviction using cost.
		a, ok, _, x := s.insertLocked(o.key, actualBytes, cost, s.gen)
		if x {
			over++
		}
		ev += a
		if ok {
			actual = 0
			for i := range sh {
				for _, v := range sh[i].m {
					actual += v.val
				}
			}
			if actual > maxReal {
				maxReal = actual
			}
			if mode > 0 && actual > budget {
				panic("correct accounting exceeded budget")
			}
		}
	}
	return miss, ev, over, bypass, maxReal, missWork, time.Since(base).Nanoseconds()
}
func main() {
	fmt.Println("scenario,seed,budget,mode,requests,miss,evict,oversize,bypass,peak_real,miss_cost_proxy,ns")
	for k := range 4 {
		for _, seed := range []int{71, 229} {
			objs := objects(4096, k, seed)
			seq := requests(len(objs), k, seed)
			for _, budget := range []int64{4 << 20, 16 << 20, 32 << 20} {
				for mode := range 4 {
					m, e, o, b, h, w, ns := run(budget, mode, objs, seq)
					fmt.Printf("%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d\n", k, seed, budget, mode, len(seq), m, e, o, b, h, w, ns)
				}
			}
		}
	}
}
