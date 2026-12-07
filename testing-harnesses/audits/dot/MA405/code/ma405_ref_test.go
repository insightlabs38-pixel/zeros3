package main

import (
	"runtime"
	"slices"
	"sync"
)

func ma405AuthOriginal(b []byte, k int) []uint64 {
	if len(b) < xdWindow {
		return nil
	}
	// Bottom-k is mergeable: each worker scans the window starts of one slice (reading xdWindow-1 bytes past it) and
	// the slices' sketches are merged, which is exactly the sketch of the whole.
	const slice = 4 << 20
	n := len(b) - xdWindow + 1 // window starts
	parts := (n + slice - 1) / slice
	sks := make([]authSketch, parts)
	var wg sync.WaitGroup
	sem := make(chan struct{}, min(runtime.GOMAXPROCS(0), 4))
	for p := range sks {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			a, e := p*slice, min((p+1)*slice, n)
			sk := authSketch{k: k}
			h := xdWindowHash(b[a:])
			for i := a; ; i++ {
				sk.add(xdMix(h))
				if i+1 >= e {
					break
				}
				h = (h-(uint64(b[i])+1)*xdPow)*xdP + uint64(b[i+xdWindow]) + 1
			}
			sks[p] = sk
		}()
	}
	wg.Wait()
	sk := authSketch{k: k}
	for _, p := range sks {
		for _, v := range p.out {
			sk.add(v)
		}
	}
	return sk.out
}

func (p rsParams) ma405RegionOriginal(b []byte) ([]rsFeat, uint8) {
	if p.gen != nil {
		return p.gen(b)
	}
	n := len(b) - rsWindow + 1
	if n <= 0 {
		return nil, p.MinLevel
	}
	lvl0 := p.level(int64(len(b)))
	const slice = 4 << 20
	parts := (n + slice - 1) / slice
	outs := make([][]rsFeat, parts)
	lvls := make([]uint8, parts)
	var wg sync.WaitGroup
	sem := make(chan struct{}, min(runtime.GOMAXPROCS(0), 4))
	for k := range parts {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			lvls[k] = lvl0
			outs[k] = rsScan(nil, b, k*slice, min((k+1)*slice, n), 0, &lvls[k], 2*p.MaxFeat/parts+64)
		}()
	}
	wg.Wait()
	lvl := slices.Max(lvls)
	return rsNorm(slices.Concat(outs...), lvl), lvl
}
