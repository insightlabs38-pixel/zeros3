package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"math/rand"
	"os"
	"slices"
	"sort"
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
	rates := make([]float64, 5)
	for r := range rates {
		for i := 0; i < 64; i++ {
			protMulAdd(dst, src, c)
		}
		start := cpuNow()
		for i := 0; i < 8192; i++ {
			protMulAdd(dst, src, c)
		}
		elapsed := cpuNow() - start
		if elapsed <= 0 {
			panic("CPU clock")
		}
		rates[r] = float64(len(src)*8192) / elapsed
	}
	sort.Float64s(rates)
	fmt.Printf("coefficient %d calibrated CPU MB/s samples=%v\n", c, []float64{rates[0] / 1e6, rates[1] / 1e6, rates[2] / 1e6, rates[3] / 1e6, rates[4] / 1e6})
	return rates[2]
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
	var sums [5]float64
	var wins [5]int
	cases := 0
	var fullPlan, shortPlan float64
	var totalOptions, shortOptions int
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
			planStart := cpuNow()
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
			fullPlan += cpuNow() - planStart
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
			network := best(func(v costBasis) float64 { return v.net })
			// Practical small shortlist: stock, fastest k, and every basis
			// retaining all available systematic columns. Enumerating only
			// parity combinations is cheap; use exact inverses for all choices.
			fastest := append([]int(nil), avail...)
			sort.Slice(fastest, func(i, j int) bool {
				if rates[fastest[i]] != rates[fastest[j]] {
					return rates[fastest[i]] > rates[fastest[j]]
				}
				return fastest[i] < fastest[j]
			})
			fastest = fastest[:k]
			sort.Ints(fastest)
			startShort := cpuNow()
			var systematic, parities []int
			for _, j := range avail {
				if j < k {
					systematic = append(systematic, j)
				} else {
					parities = append(parities, j)
				}
			}
			var shortSets [][]int
			add := func(use []int) {
				for _, v := range shortSets {
					if slices.Equal(v, use) {
						return
					}
				}
				shortSets = append(shortSets, append([]int(nil), use...))
			}
			add(stock.use)
			add(fastest)
			chooseSets(parities, k-len(systematic), func(ps []int) { use := append(append([]int(nil), systematic...), ps...); add(use) })
			shortlist := stock
			for _, use := range shortSets {
				inv, e := protDecoder(k, use)
				if e != nil {
					continue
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
				if net+cpu < shortlist.joint {
					shortlist = costBasis{use, inv, net, cpu, net + cpu}
				}
			}
			shortPlan += cpuNow() - startShort
			totalOptions += len(candidates)
			shortOptions += len(shortSets)
			arms := []costBasis{stock, network, best(func(v costBasis) float64 { return v.cpu }), best(func(v costBasis) float64 { return v.joint }), shortlist}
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
			fmt.Printf("losses=%v data=%v available_cpu=%.2f alternatives=%d first=%v net=%v cpu=%v joint=%v charge_ms=%.4f/%.4f/%.4f/%.4f/%.4f\n", lost, lostData, fraction, len(candidates), arms[0].use, arms[1].use, arms[2].use, arms[3].use, arms[0].joint*1000, arms[1].joint*1000, arms[2].joint*1000, arms[3].joint*1000, arms[4].joint*1000)
		}
	}
	for i := range sums {
		sums[i] /= float64(cases)
	}
	fmt.Printf("exact cases=%d mean modeled relative first/network/cpu/joint/shortlist=%v wins=%v full_planning_cpu_ms=%.3f shortlist_cpu_ms=%.3f full_options=%d shortlist_options=%d\n", cases, sums, wins, fullPlan*1000, shortPlan*1000, totalOptions, shortOptions)
}
