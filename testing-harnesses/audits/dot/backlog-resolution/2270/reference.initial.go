package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"math/rand"
	"os"
	"syscall"
)

func cpuNow() float64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return float64(r.Utime.Sec+r.Stime.Sec) + float64(r.Utime.Usec+r.Stime.Usec)/1e6
}
func calibrate(src []byte, c byte) float64 {
	dst := make([]byte, len(src))
	start := cpuNow()
	for i := 0; i < 512; i++ {
		protMulAdd(dst, src, c)
	}
	dt := cpuNow() - start
	if dt <= 0 {
		panic("CPU clock")
	}
	return float64(len(src)*512) / dt
}
func chooseSets(v []int, k int, fn func([]int)) {
	var x []int
	var rec func(int)
	rec = func(at int) {
		if len(x) == k {
			fn(append([]int(nil), x...))
			return
		}
		for i := at; i <= len(v)-(k-len(x)); i++ {
			x = append(x, v[i])
			rec(i + 1)
			x = x[:len(x)-1]
		}
	}
	rec(0)
}

type costBasis struct {
	use             []int
	inv             [][]byte
	net, cpu, joint float64
}

func main() {
	const k, m, n = 16, 4, 64 << 10
	paths := os.Args[1:]
	if len(paths) < 2 {
		panic("source and ELF")
	}
	rng := rand.New(rand.NewSource(2270))
	var sums [4]float64
	var wins [4]int
	cases := 0
	for _, p := range paths {
		raw, e := os.ReadFile(p)
		if e != nil || len(raw) < k*n {
			panic("actual corpus")
		}
		cols := make([][]byte, k+m)
		for i := 0; i < k; i++ {
			cols[i] = raw[i*n : (i+1)*n]
		}
		for r := k; r < k+m; r++ {
			cols[r] = make([]byte, n)
			for j := 0; j < k; j++ {
				protMulAdd(cols[r], cols[j], protCoef(k, r, j))
			}
		}
		xorRate, otherRate := calibrate(cols[0], 1), calibrate(cols[1], 7)
		fmt.Printf("actual %s calibration xor_MBps=%.3f nontrivial_MBps=%.3f\n", p, xorRate/1e6, otherRate/1e6)
		for sample := 0; sample < 48; sample++ {
			lostN := sample%4 + 1
			perm := rng.Perm(k + m)
			lost := perm[:lostN]
			bad := map[int]bool{}
			var lostData []int
			for _, j := range lost {
				bad[j] = true
				if j < k {
					lostData = append(lostData, j)
				}
			}
			if len(lostData) == 0 {
				continue
			}
			var avail []int
			rates := make([]float64, k+m)
			for j := 0; j < k+m; j++ {
				rates[j] = []float64{32e6, 64e6, 128e6, 256e6, 1e9}[rng.Intn(5)]
				if !bad[j] {
					avail = append(avail, j)
				}
			}
			// Actual decoder rate scaled by a modeled available CPU fraction, not CPU utilization inference.
			fraction := []float64{.25, .5, 1}[sample%3]
			var candidates []costBasis
			chooseSets(avail, k, func(use []int) {
				inv, e := protDecoder(k, use)
				if e != nil {
					return
				}
				net, cpu := 0.0, 0.0
				for _, j := range use {
					net = math.Max(net, n/rates[j])
				}
				for _, j := range lostData {
					for _, c := range inv[j] {
						if c == 1 {
							cpu += n / xorRate / fraction
						} else if c != 0 {
							cpu += n / otherRate / fraction
						}
					}
				}
				candidates = append(candidates, costBasis{use, inv, net, cpu, net + cpu})
			})
			if len(candidates) == 0 {
				panic("no valid basis")
			}
			stock := candidates[0]
			best := func(metric func(costBasis) float64) costBasis {
				r := candidates[0]
				for _, v := range candidates[1:] {
					if metric(v) < metric(r) {
						r = v
					}
				}
				return r
			}
			arms := []costBasis{stock, best(func(v costBasis) float64 { return v.net }), best(func(v costBasis) float64 { return v.cpu }), best(func(v costBasis) float64 { return v.joint })}
			for i, a := range arms {
				for _, j := range lostData {
					got := make([]byte, n)
					for t, u := range a.use {
						protMulAdd(got, cols[u], a.inv[j][t])
					}
					if !bytes.Equal(got, cols[j]) || sha256.Sum256(got) != sha256.Sum256(cols[j]) {
						panic("exact selected native repair")
					}
				}
				sums[i] += a.joint / stock.joint
				if a.joint < stock.joint*.99 {
					wins[i]++
				}
			}
			cases++
			fmt.Printf("losses=%v data=%v available_cpu=%.2f alternatives=%d first=%v net=%v cpu=%v joint=%v charge_ms=%.4f/%.4f/%.4f/%.4f\n", lost, lostData, fraction, len(candidates), arms[0].use, arms[1].use, arms[2].use, arms[3].use, arms[0].joint*1000, arms[1].joint*1000, arms[2].joint*1000, arms[3].joint*1000)
		}
	}
	for i := range sums {
		sums[i] /= float64(cases)
	}
	fmt.Printf("exact cases=%d mean modeled relative first/network/cpu/joint=%v wins=%v\n", cases, sums, wins)
}
