package forecast

import (
	"math/rand/v2"
	"testing"
)

func reference(e *rgEval) (int64, int64) {
	g := e.g
	round := func(n int64) int64 { return (n + g.block - 1) / g.block * g.block }
	var compact, packed []compactCandidate
	for _, c := range g.layoutOrder {
		if e.ref[c] == 0 {
			continue
		}
		x := compactCandidate{g.clen[c], c}
		if g.cpacked[c] {
			packed = append(packed, x)
		} else {
			compact = append(compact, x)
		}
	}
	charge := func(b []compactCandidate) int64 {
		bytes := int64(packHeaderSize + packFooterSize)
		for _, c := range b {
			bytes += g.cprice[c.slot]
		}
		return bytes
	}
	pb, pt := planPackBatches(packed, defaultPackTargetBytes, defaultPackTargetBytes/packMinFraction)
	if len(pt) > 0 {
		pb = append(pb, pt)
	}
	cb, ct := planPackBatches(compact, 1<<20, (1<<20)/packMinFraction)
	var deferred int64
	if len(ct) > 0 {
		loose := int64(0)
		for _, c := range ct {
			loose += round(c.size)
		}
		wire := charge(ct)
		if g.pol.PackSmall && float64(loose-round(wire)) > g.pol.MigrationWeight*float64(wire) {
			cb = append(cb, ct)
		} else {
			deferred = loose
		}
	}
	total := int64(0)
	for _, p := range pb {
		total += round(charge(p))
	}
	for _, p := range cb {
		total += round(charge(p))
	}
	return total + deferred + e.meta, total
}

func TestMA3130OrderedPackForecast(t *testing.T) {
	rng := rand.New(rand.NewPCG(3130, 858))
	cases, changed := 0, 0
	for i := 0; i < 768; i++ {
		n := rng.IntN(1200)
		g := &rgGraph{block: []int64{1024, 4096, 16384}[i%3], pol: policy{PackSmall: i%2 == 0, MigrationWeight: float64(i%6) / 10}}
		e := &rgEval{g: g, meta: int64(i * 14)}
		for q := 0; q < n; q++ {
			rows := int64(rng.IntN(256<<10) + 512)
			g.clen = append(g.clen, rows)
			g.cprice = append(g.cprice, 96+int64(rng.IntN(int(rows-80))))
			g.cpacked = append(g.cpacked, rng.IntN(5) != 0)
			e.ref = append(e.ref, rng.IntN(5))
			g.layoutOrder = append(g.layoutOrder, int32(q))
		}
		rng.Shuffle(n, func(a, b int) { g.layoutOrder[a], g.layoutOrder[b] = g.layoutOrder[b], g.layoutOrder[a] })
		a, b := reference(e)
		old, _ := e.stockProjected()
		e.layoutValid = false
		got, wr := e.projectedPackBytes()
		if got != a || wr != b {
			t.Fatalf("case %d exact %d,%d got %d,%d", i, a, b, got, wr)
		}
		if old != got {
			changed++
		}
		cases++
	}
	for _, target := range []int64{1 << 20, defaultPackTargetBytes} {
		for _, delta := range []int64{-1, 0, 1} {
			g := &rgGraph{block: 4096}
			e := &rgEval{g: g}
			for i, n := range []int64{target - packRecordHeaderSize, target/packMinFraction - packRecordHeaderSize + delta} {
				g.clen = append(g.clen, n)
				g.cprice = append(g.cprice, int64((i+1)*131072))
				g.cpacked = append(g.cpacked, target == defaultPackTargetBytes)
				g.layoutOrder = append(g.layoutOrder, int32(i))
				e.ref = append(e.ref, 1)
			}
			a, b := reference(e)
			got, wr := e.projectedPackBytes()
			if got != a || wr != b {
				t.Fatalf("exact min boundary %d %d: %d,%d vs %d,%d", target, delta, a, b, got, wr)
			}
			cases++
		}
	}
	if changed == 0 {
		t.Fatal("didn't isolate the tail estimate difference")
	}
	t.Logf("MA3130 exact native ordered packing cases=%d changed_old_estimates=%d", cases, changed)
}
