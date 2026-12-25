package main

import (
	"math/rand"
	"testing"
	"time"
)

func (e *rgEval) projectedPackBytesStock676() (physical, rewrite int64) {
	if e.layoutValid {
		return e.layoutBytes, e.layoutWrite
	}
	g := e.g
	const target = 1 << 20
	var packedCost, looseCost, looseTail int64
	var rawAlready, rawLoose, storedAlready, storedLoose int64
	var doneAlready, doneLoose int64
	var deferredLoose int64
	var batchAlready, batchLoose int
	round := func(n int64) int64 { return ((n + g.block - 1) / g.block) * g.block }
	for _, c := range g.layoutOrder {
		if e.ref[c] == 0 {
			continue
		}
		if g.cpacked[c] {
			rawAlready += g.clen[c] + packRecordHeaderSize
			storedAlready += g.cprice[c]
			if rawAlready >= defaultPackTargetBytes {
				if batchAlready > 0 {
					doneAlready += round(packedCost + packHeaderSize + packFooterSize)
				}
				packedCost, storedAlready = storedAlready, 0
				rawAlready = 0
				batchAlready++
			}
			continue
		}
		rawLoose += g.clen[c] + packRecordHeaderSize
		storedLoose += g.cprice[c]
		if batchLoose == 0 {
			looseCost += round(g.clen[c])
		}
		if rawLoose >= target {
			if batchLoose > 0 {
				doneLoose += round(looseTail + packHeaderSize + packFooterSize)
			}
			looseTail, storedLoose = storedLoose, 0
			rawLoose = 0
			batchLoose++
		}
	}
	if batchAlready > 0 || storedAlready > 0 {
		doneAlready += round(packedCost + storedAlready + packHeaderSize + packFooterSize)
	}
	if batchLoose > 0 {
		doneLoose += round(looseTail + storedLoose + packHeaderSize + packFooterSize)
	} else if storedLoose > 0 {
		file := storedLoose + packHeaderSize + packFooterSize
		price := round(file)
		switch {
		case rawLoose >= target/packMinFraction:
			doneLoose = price
		case g.pol.PackSmall && float64(looseCost-price) > g.pol.MigrationWeight*float64(file):
			doneLoose = price
		default:
			doneLoose, deferredLoose = looseCost, looseCost
		}
	}
	physical = doneAlready + doneLoose + e.meta
	rewrite = doneAlready + doneLoose - deferredLoose
	e.layoutValid, e.layoutBytes, e.layoutWrite = true, physical, rewrite
	return physical, rewrite
}

func TestBacklogPackRankExact676(t *testing.T) {
	for _, n := range []int{64, 1023, 1024, 1025, 2049, 8193} {
		for _, initial := range []int{0, n / 8, n / 2, n} {
			rng := rand.New(rand.NewSource(int64(n + initial)))
			g := &rgGraph{block: 4096, pol: OptimizePolicy{JointPlacement: true, PackSmall: true, MigrationWeight: 0.5}, layoutOrder: make([]int32, n), cphys: make([]int64, n), cprice: make([]int64, n), clen: make([]int64, n), cpacked: make([]bool, n), cpend: make([]int64, n)}
			if n >= 1024 {
				g.layoutRank = make([]int32, n)
			}
			for i, c := range rng.Perm(n) {
				g.layoutOrder[i] = int32(c)
				if len(g.layoutRank) > 0 {
					g.layoutRank[c] = int32(i)
				}
			}
			for i := 0; i < n; i++ {
				g.clen[i] = int64(1 + rng.Intn(200000))
				g.cprice[i] = 1 + g.clen[i]/int64(1+rng.Intn(4))
				g.cphys[i] = g.cprice[i]
				g.cpacked[i] = rng.Intn(3) == 0
			}
			e := &rgEval{g: g, ref: make([]int32, n), meta: 12345}
			for _, c := range rng.Perm(n)[:initial] {
				e.ref[c] = 1
				e.hold(int32(c))
			}
			compare := func() {
				e.layoutValid = false
				a, b := e.projectedPackBytesStock676()
				e.layoutValid = false
				x, y := e.projectedPackBytes()
				if a != x || b != y {
					t.Fatalf("projection n=%d initial=%d got %d/%d want %d/%d", n, initial, x, y, a, b)
				}
				x2, y2 := e.projectedPackBytes()
				if x != x2 || y != y2 {
					t.Fatal("layout cache")
				}
				if len(e.layoutBits) > 0 {
					count := 0
					for i, c := range g.layoutOrder {
						want := e.ref[c] != 0
						got := e.layoutBits[i>>6]&(uint64(1)<<(i&63)) != 0
						if want != got {
							t.Fatal("active bitmap", i, c)
						}
						if want {
							count++
						}
					}
					if count != e.layoutActive {
						t.Fatal("exact active count", count, e.layoutActive)
					}
				}
			}
			compare()
			// Exercise zero crossings, repeated references, full dense fallback, and return to sparse.
			for j := 0; j < 500; j++ {
				c := rng.Intn(n)
				d := int32(1)
				if e.ref[c] > 0 && rng.Intn(2) == 0 {
					d = -1
				}
				e.addComps(&rgOpt{comps: []int32{int32(c)}}, d)
				compare()
			}
			for c := 0; c < n; c++ {
				if e.ref[c] == 0 {
					e.addComps(&rgOpt{comps: []int32{int32(c)}}, 1)
				}
			}
			compare()
			for c := 0; c < n; c++ {
				for e.ref[c] > 0 {
					e.addComps(&rgOpt{comps: []int32{int32(c)}}, -1)
				}
			}
			compare()
		}
	}
}

func TestBacklogPackRankTiming676(t *testing.T) {
	for _, fraction := range []int{10, 40, 90} {
		n := 4096
		rng := rand.New(rand.NewSource(int64(fraction)))
		g := &rgGraph{block: 4096, pol: OptimizePolicy{JointPlacement: true, PackSmall: true}, layoutOrder: make([]int32, n), layoutRank: make([]int32, n), cphys: make([]int64, n), cprice: make([]int64, n), clen: make([]int64, n), cpacked: make([]bool, n), cpend: make([]int64, n)}
		for i, c := range rng.Perm(n) {
			g.layoutOrder[i] = int32(c)
			g.layoutRank[c] = int32(i)
		}
		for i := 0; i < n; i++ {
			g.clen[i] = int64(1 + rng.Intn(65536))
			g.cprice[i] = g.clen[i]/2 + 1
			g.cpacked[i] = rng.Intn(2) == 0
		}
		e := &rgEval{g: g, ref: make([]int32, n)}
		for _, c := range rng.Perm(n)[:n*fraction/100] {
			e.ref[c] = 1
			e.hold(int32(c))
		}
		wantP, wantW := e.projectedPackBytesStock676()
		e.layoutValid = false
		if x, y := e.projectedPackBytes(); x != wantP || y != wantW {
			t.Fatal("exact pricing")
		}
		for rep := 0; rep < 3; rep++ {
			for j := 0; j < 2; j++ {
				arm := (rep + j) % 2
				at := time.Now()
				var check int64
				for i := 0; i < 12000; i++ {
					e.layoutValid = false
					var p, w int64
					if arm == 0 {
						p, w = e.projectedPackBytesStock676()
					} else {
						p, w = e.projectedPackBytes()
					}
					check += p + w
				}
				if check != (wantP+wantW)*12000 {
					t.Fatal("timed exact projection")
				}
				t.Logf("projection_rank_control active_pct=%d rep=%d arm=%d bitmap=%t wall=%s", fraction, rep, arm, len(e.layoutBits) > 0, time.Since(at))
			}
		}
	}
}
