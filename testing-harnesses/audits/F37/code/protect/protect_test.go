package protect

import (
	"bytes"
	"math/rand/v2"
	"testing"
)

func TestCodesRoundTripAndTolerance(t *testing.T) {
	cases := []struct {
		c   *Code
		tol int
	}{
		{XOR(4), 1}, {XOR(8), 1}, {RS(4, 2), 2}, {RS(8, 3), 3}, {RS(10, 4), 4},
		{LRC(6, 2, 2), 3}, {LRC(12, 2, 2), 3}, {Replication(3), 2},
	}
	r := rand.New(rand.NewPCG(1, 2))
	for _, tc := range cases {
		if got := tc.c.Tolerance(); got != tc.tol {
			t.Fatalf("%s tolerance %d want %d", tc.c.Name, got, tc.tol)
		}
		const L = 997
		data := make([][]byte, tc.c.K)
		for i := range data {
			data[i] = make([]byte, L)
			for j := range data[i] {
				data[i][j] = byte(r.Uint32())
			}
		}
		par := make([][]byte, tc.c.M)
		for i := range par {
			par[i] = make([]byte, L)
		}
		tc.c.Encode(data, par)
		for trial := 0; trial < 200; trial++ {
			shards := make([][]byte, tc.c.N())
			present := make([]bool, tc.c.N())
			for i := range shards {
				src := data
				j := i
				if i >= tc.c.K {
					src, j = par, i-tc.c.K
				}
				shards[i] = append([]byte(nil), src[j]...)
				present[i] = true
			}
			ne := 1 + r.IntN(tc.c.M+1)
			for e := 0; e < ne; e++ {
				x := r.IntN(tc.c.N())
				present[x] = false
				for j := range shards[x] {
					shards[x][j] = 0xEE
				}
			}
			failed := tc.c.Reconstruct(shards, present)
			fail := map[int]bool{}
			for _, f := range failed {
				fail[f] = true
			}
			for i := 0; i < tc.c.K; i++ {
				if !fail[i] && !bytes.Equal(shards[i], data[i]) {
					t.Fatalf("%s: shard %d wrong after reconstruct", tc.c.Name, i)
				}
			}
			erased := 0
			for _, p := range present {
				if !p {
					erased++
				}
			}
			if erased <= tc.tol && len(failed) > 0 {
				t.Fatalf("%s: %d erasures failed %v", tc.c.Name, erased, failed)
			}
		}
	}
}

// TestEvaluateMatchesPhysical checks the analytical evaluator against a real
// encode + damage + repair on random units, layouts and losses.
func TestEvaluateMatchesPhysical(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 9))
	var nUnrec, nRec int
	defer func() { t.Logf("trials with unrecovered bytes %d, with recovered bytes %d", nUnrec, nRec) }()
	for trial := 0; trial < 300; trial++ {
		nu := 2 + r.IntN(20)
		units := make([]Unit, nu)
		data := make([][]byte, nu)
		order := make([]int, nu)
		for i := range units {
			sz := int64(1 + r.IntN(5000))
			if r.IntN(5) == 0 {
				sz = int64(1 + r.IntN(60000))
			}
			units[i] = Unit{ID: "u", Size: sz, Domain: r.IntN(2)}
			data[i] = make([]byte, sz)
			for j := range data[i] {
				data[i][j] = byte(r.Uint32())
			}
			order[i] = i
		}
		codes := []*Code{XOR(1 + r.IntN(6)), RS(2+r.IntN(5), 1+r.IntN(3)), LRC(4, 2, 1), Replication(2)}
		c := codes[r.IntN(len(codes))]
		var l *Layout
		pd := FixedDomain(2)
		switch r.IntN(4) {
		case 0:
			l = Padded("pad", units, order, c, pd)
		case 1:
			l = Padded("size", units, BySize(units, order), c, pd)
		case 2:
			l = Stream("stream", units, order, c, int64(r.IntN(3))*int64(1+r.IntN(40000)), pd)
		case 3:
			l = Intra("intra", units, order, c, int64(64+r.IntN(4000)), pd)
		}
		ls := &Loss{Domains: map[int]bool{}, Units: map[int][]Interval{}, Parity: map[[2]int][]Interval{}}
		for e := 0; e < 1+r.IntN(4); e++ {
			u := r.IntN(nu)
			switch r.IntN(3) {
			case 0:
				ls.Units[u] = append(ls.Units[u], Interval{0, units[u].Size})
			default:
				a := r.Int64N(units[u].Size)
				ls.Units[u] = append(ls.Units[u], Interval{a, min(units[u].Size, a+1+r.Int64N(4096))})
			}
		}
		if r.IntN(10) == 0 {
			ls.Domains[r.IntN(3)] = true
		}
		if len(l.Stripes) > 0 && r.IntN(4) == 0 {
			si := r.IntN(len(l.Stripes))
			ls.Parity[[2]int{si, l.Stripes[si].Code.K}] = []Interval{{0, l.Stripes[si].Len}}
		}
		out := Evaluate(l, ls)
		// physical: parity from pristine data, then damage, then repair
		read := func(u int, off int64, p []byte) error { copy(p, data[u][off:]); return nil }
		pars := make([][][]byte, len(l.Stripes))
		for si := range l.Stripes {
			p, err := EncodeStripe(&l.Stripes[si], read)
			if err != nil {
				t.Fatal(err)
			}
			pars[si] = p
		}
		dmg := make([][]byte, nu)
		for u := range dmg {
			dmg[u] = append([]byte(nil), data[u]...)
			for _, iv := range ls.unitLost(units[u], u) {
				for j := iv.A; j < iv.B; j++ {
					dmg[u][j] = 0x5A
				}
			}
		}
		readD := func(u int, off int64, p []byte) error { copy(p, dmg[u][off:]); return nil }
		fixed := make([][]byte, nu)
		for u := range fixed {
			fixed[u] = append([]byte(nil), dmg[u]...)
		}
		for si := range l.Stripes {
			lost := ShardLoss(l, si, ls)
			for j := range pars[si] {
				if len(lost[l.Stripes[si].Code.K+j]) > 0 {
					for x := range pars[si][j] {
						pars[si][j][x] ^= 0xA5 // lost parity holds garbage
					}
				}
			}
			_, _, err := RepairStripe(&l.Stripes[si], lost, readD, pars[si], func(u int, off int64, p []byte) error {
				copy(fixed[u][off:], p)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		if len(out.Unrecovered) > 0 {
			nUnrec++
		}
		if out.Recovered > 0 {
			nRec++
		}
		for u := 0; u < nu; u++ {
			unrec := out.Unrecovered[u]
			for j := int64(0); j < units[u].Size; j++ {
				bad := fixed[u][j] != data[u][j]
				predicted := overlaps(unrec, j, j+1)
				if bad && !predicted {
					t.Fatalf("trial %d %s %s: unit %d byte %d wrong but predicted recovered", trial, l.Name, c.Name, u, j)
				}
				if predicted && !bad && dmg[u][j] != data[u][j] {
					t.Fatalf("trial %d %s %s: unit %d byte %d repaired but predicted lost", trial, l.Name, c.Name, u, j)
				}
			}
		}
	}
}

func BenchmarkEncode(b *testing.B) {
	for _, c := range []*Code{XOR(8), RS(8, 2), RS(10, 4), LRC(12, 2, 2)} {
		b.Run(c.Name, func(b *testing.B) {
			const L = 1 << 20
			data := make([][]byte, c.K)
			for i := range data {
				data[i] = make([]byte, L)
				for j := range data[i] {
					data[i][j] = byte(j * (i + 3))
				}
			}
			par := make([][]byte, c.M)
			for i := range par {
				par[i] = make([]byte, L)
			}
			b.SetBytes(int64(c.K) * L)
			for b.Loop() {
				c.Encode(data, par)
			}
		})
	}
}
